#!/usr/bin/env python3
"""EXP-003 ETA calibration harness (Lab evidence class).

Drives real ``computeharbor serve`` + ``computeharbor-worker`` jobs,
samples ``GET /v1/analytics/forecast`` while jobs run, and scores the
predicted ``eta_sec`` / ``eta_sec_upper`` against actual remaining
wall-clock time until the job reaches a terminal status.

Evidence class: Lab — dev machine, synthetic workloads, single node.
Not production or pilot evidence. See docs/research/EXPERIMENT_REGISTRY.md.

Usage:
    .venv/bin/python experiments/eta-calibration/run_calibration.py \
        [--quick] [--out experiments/eta-calibration/results.json]
"""

from __future__ import annotations

import argparse
import json
import math
import os
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parents[2]
ORG_ID = "org-eta-cal"
TERMINAL_STATUSES = {"COMPLETED", "FAILED", "CANCELLED"}
NONTERMINAL_STATUSES = {"QUEUED", "RUNNING", "CHECKPOINTING", "MIGRATING", "ASSIGNED"}


@dataclass
class JobSpec:
    """One calibration job: workload, size, and optional preemption plan."""

    name: str
    workload: str  # "training" | "batch_inference"
    target: int
    # training
    sigterm_at_step_frac: float | None = None
    # batch_inference
    record_delay_sec: float = 0.0
    # shared
    max_preemptions: int = 3


@dataclass
class Sample:
    """One forecast observation for a job."""

    t: float  # epoch seconds
    status: str
    current_step: int
    remaining_steps: int
    eta_sec: float | None
    eta_sec_upper: float | None
    step_time_ms: float | None
    step_time_std_ms: float | None
    step_autocorr: float | None
    step_time_source: str | None


@dataclass
class JobResult:
    spec: JobSpec
    job_id: str
    samples: list[Sample] = field(default_factory=list)
    submit_ts: float = 0.0
    first_running_ts: float | None = None
    completed_ts: float | None = None
    final_status: str = ""
    preemptions: int = 0
    worker_respawns: int = 0


def find_go() -> str:
    go = shutil.which("go")
    if go:
        return go
    candidate = Path("/usr/local/go/bin/go")
    if candidate.exists():
        return str(candidate)
    raise RuntimeError("go toolchain not found on PATH or /usr/local/go/bin/go")


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


def api(
    base_url: str,
    method: str,
    path: str,
    *,
    body: dict[str, Any] | None = None,
    org: str = ORG_ID,
) -> Any:
    """Minimal JSON client for the control-plane API."""
    url = f"{base_url}{path}"
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    req.add_header("Content-Type", "application/json")
    req.add_header("X-Org-ID", org)
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            raw = resp.read()
            return json.loads(raw) if raw else {}
    except urllib.error.HTTPError as exc:
        detail = exc.read().decode(errors="replace")
        raise RuntimeError(f"{method} {path} -> {exc.code}: {detail}") from exc


def wait_healthz(base_url: str, proc: subprocess.Popen[str], timeout: float = 15.0) -> None:
    deadline = time.perf_counter() + timeout
    while time.perf_counter() < deadline:
        if proc.poll() is not None:
            stderr = proc.stderr.read() if proc.stderr else ""
            raise RuntimeError(f"server exited early ({proc.returncode}): {stderr}")
        try:
            with urllib.request.urlopen(f"{base_url}/healthz", timeout=2) as resp:
                if json.loads(resp.read()).get("status") == "ok":
                    return
        except Exception:
            pass
        time.sleep(0.05)
    raise TimeoutError("server /healthz did not become ready")


def build_binary(work_dir: Path) -> Path:
    binary = work_dir / "computeharbor"
    subprocess.run(
        [find_go(), "build", "-o", str(binary), "./control-plane/cmd/computeharbor"],
        cwd=REPO_ROOT,
        check=True,
        capture_output=True,
        text=True,
    )
    return binary


def spawn_worker(
    *,
    base_url: str,
    spec: JobSpec,
    job_id: str,
    worker_node_id: str,
    checkpoint_dir: Path,
    env: dict[str, str],
) -> subprocess.Popen[str]:
    """Launch a single-job worker daemon subprocess."""
    args = [
        sys.executable,
        "-m",
        "computeharbor_worker.daemon",
        "--control-plane-url",
        base_url,
        "--org-id",
        ORG_ID,
        "--job-id",
        job_id,
        "--worker-node-id",
        worker_node_id,
        "--checkpoint-dir",
        str(checkpoint_dir),
        "--heartbeat-interval-sec",
        "0.2",
    ]
    if spec.workload == "batch_inference":
        args += [
            "--workload",
            "batch_inference",
            "--target-steps",
            str(spec.target),
            "--record-delay-sec",
            str(spec.record_delay_sec),
        ]
    else:
        args += ["--target-steps", str(spec.target)]
    return subprocess.Popen(
        args,
        cwd=REPO_ROOT,
        env=env,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )


def submit_job(base_url: str, spec: JobSpec) -> str:
    job_id = f"eta-{spec.name}-{int(time.time() * 1000) % 10_000_000}"
    params: dict[str, Any] | None = None
    if spec.workload == "batch_inference":
        params = {
            "record_delay_sec": spec.record_delay_sec,
            "checkpoint_interval_records": max(1, spec.target // 4),
        }
    api(
        base_url,
        "POST",
        "/v1/jobs",
        body={
            "job_id": job_id,
            "org_id": ORG_ID,
            "gpu": "nvidia-a10g-24gb",
            "target_steps": spec.target,
            "max_preemptions": spec.max_preemptions,
            "workload": spec.workload,
            **({"params": params} if params else {}),
        },
        org=ORG_ID,
    )
    return job_id


def get_job(base_url: str, job_id: str) -> dict[str, Any]:
    return api(base_url, "GET", f"/v1/jobs/{job_id}")


def forecast_jobs(base_url: str) -> dict[str, dict[str, Any]]:
    view = api(base_url, "GET", "/v1/analytics/forecast")
    return {str(j["job_id"]): j for j in view.get("jobs", [])}


def run_job(
    base_url: str,
    spec: JobSpec,
    *,
    env: dict[str, str],
    work_root: Path,
    poll_sec: float,
    job_timeout_sec: float,
) -> JobResult:
    """Submit one job, drive it with worker subprocess(es), sample forecasts."""
    job_id = submit_job(base_url, spec)
    result = JobResult(spec=spec, job_id=job_id, submit_ts=time.time())
    ckpt_dir = work_root / "checkpoints" / job_id
    ckpt_dir.mkdir(parents=True, exist_ok=True)

    proc = spawn_worker(
        base_url=base_url,
        spec=spec,
        job_id=job_id,
        worker_node_id="eta-node-1",
        checkpoint_dir=ckpt_dir,
        env=env,
    )
    workers_spawned = 1
    deadline = time.time() + job_timeout_sec
    sigterm_sent = False

    while time.time() < deadline:
        now = time.time()
        try:
            job_view = get_job(base_url, job_id)
        except RuntimeError:
            job_view = {}
        status = str(job_view.get("status", "")).upper()
        if status in TERMINAL_STATUSES:
            result.final_status = status
            result.completed_ts = now
            break
        if status == "RUNNING" and result.first_running_ts is None:
            result.first_running_ts = now
        result.preemptions = int(job_view.get("preemption_count", result.preemptions))

        try:
            fc = forecast_jobs(base_url).get(job_id)
        except RuntimeError:
            fc = None
        if fc is not None:
            result.samples.append(
                Sample(
                    t=now,
                    status=str(fc.get("status", status)),
                    current_step=int(fc.get("current_step", 0)),
                    remaining_steps=int(fc.get("remaining_steps", 0)),
                    eta_sec=_opt_float(fc.get("eta_sec")),
                    eta_sec_upper=_opt_float(fc.get("eta_sec_upper")),
                    step_time_ms=_opt_float(fc.get("step_time_ms")),
                    step_time_std_ms=_opt_float(fc.get("step_time_std_ms")),
                    step_autocorr=_opt_float(fc.get("step_autocorr")),
                    step_time_source=(
                        str(fc["step_time_source"]) if fc.get("step_time_source") else None
                    ),
                )
            )

        # Inject one OS-level SIGTERM mid-run for preemption scenarios.
        if (
            spec.sigterm_at_step_frac is not None
            and not sigterm_sent
            and proc.poll() is None
            and result.first_running_ts is not None
        ):
            fc_now = result.samples[-1] if result.samples else None
            if fc_now is not None and fc_now.step_time_ms:
                total_est = spec.target * fc_now.step_time_ms / 1000.0
                elapsed = now - (result.first_running_ts or now)
                if total_est > 0 and elapsed / total_est >= spec.sigterm_at_step_frac:
                    proc.send_signal(signal.SIGTERM)
                    sigterm_sent = True

        # Respawn a worker whenever the job is waiting for one (MIGRATING
        # after preemption, or QUEUED after a crash + lease reaper) and no
        # worker subprocess is alive. The resumed worker picks up from the
        # checkpoint dir / batch cursor manifest.
        if (
            proc.poll() is not None
            and status in {"MIGRATING", "QUEUED"}
            and workers_spawned <= spec.max_preemptions + 1
        ):
            result.worker_respawns += 1
            workers_spawned += 1
            proc = spawn_worker(
                base_url=base_url,
                spec=spec,
                job_id=job_id,
                worker_node_id="eta-node-1",
                checkpoint_dir=ckpt_dir,
                env=env,
            )
        time.sleep(poll_sec)

    if proc.poll() is None:
        proc.terminate()
        try:
            proc.wait(timeout=10)
        except subprocess.TimeoutExpired:
            proc.kill()
    if result.final_status == "":
        try:
            result.final_status = str(get_job(base_url, job_id).get("status", "")).upper()
        except RuntimeError:
            result.final_status = "UNKNOWN"
        result.completed_ts = result.completed_ts or time.time()
    return result


def _opt_float(value: Any) -> float | None:
    if value is None:
        return None
    try:
        return float(value)
    except (TypeError, ValueError):
        return None


def score_job(result: JobResult, *, min_actual_sec: float = 2.0) -> dict[str, Any]:
    """Compare each ETA sample to the actual remaining wall-clock time."""
    if result.completed_ts is None or result.first_running_ts is None:
        return {"job_id": result.job_id, "error": "no completion observed"}

    scored: list[dict[str, Any]] = []
    for s in result.samples:
        if s.status in {"QUEUED", "MIGRATING"}:
            continue
        if s.eta_sec is None:
            continue
        actual_remaining = result.completed_ts - s.t
        if actual_remaining < min_actual_sec:
            continue
        scored.append(
            {
                "t": s.t,
                "status": s.status,
                "current_step": s.current_step,
                "remaining_steps": s.remaining_steps,
                "predicted_eta_sec": s.eta_sec,
                "predicted_eta_upper_sec": s.eta_sec_upper,
                "actual_remaining_sec": actual_remaining,
                "error_sec": s.eta_sec - actual_remaining,
                "abs_pct_error": abs(s.eta_sec - actual_remaining) / actual_remaining,
                "step_time_ms": s.step_time_ms,
                "step_time_std_ms": s.step_time_std_ms,
                "step_autocorr": s.step_autocorr,
                "step_time_source": s.step_time_source,
            }
        )

    n = len(scored)
    if n == 0:
        return {"job_id": result.job_id, "error": "no scorable ETA samples"}

    errors = [c["error_sec"] for c in scored]
    pct_errors = [c["abs_pct_error"] for c in scored]
    pct_errors_sorted = sorted(pct_errors)
    median_pct = pct_errors_sorted[n // 2] if n % 2 else (
        pct_errors_sorted[n // 2 - 1] + pct_errors_sorted[n // 2]
    ) / 2.0

    upper_coverage_n = 0
    upper_coverage_hits = 0
    for c in scored:
        if c["predicted_eta_upper_sec"] is not None:
            upper_coverage_n += 1
            if c["actual_remaining_sec"] <= c["predicted_eta_upper_sec"]:
                upper_coverage_hits += 1

    return {
        "job_id": result.job_id,
        "workload": result.spec.workload,
        "target": result.spec.target,
        "final_status": result.final_status,
        "preemptions": result.preemptions,
        "worker_respawns": result.worker_respawns,
        "wall_clock_sec": (
            round(result.completed_ts - result.submit_ts, 3)
            if result.completed_ts and result.submit_ts
            else None
        ),
        "n_samples": len(result.samples),
        "n_scored": n,
        "eta_bias_sec": round(sum(errors) / n, 4),
        "eta_median_abs_pct_error": round(median_pct, 4),
        "eta_mean_abs_pct_error": round(sum(pct_errors) / n, 4),
        "eta_p90_abs_pct_error": round(
            pct_errors_sorted[min(n - 1, math.ceil(0.9 * n) - 1)], 4
        ),
        "upper_bound_coverage": (
            round(upper_coverage_hits / upper_coverage_n, 4) if upper_coverage_n else None
        ),
        "upper_bound_samples": upper_coverage_n,
        "samples": scored,
    }


def default_specs(quick: bool) -> list[JobSpec]:
    if quick:
        return [
            JobSpec(name="train-quick", workload="training", target=60_000),
            JobSpec(
                name="infer-quick",
                workload="batch_inference",
                target=80,
                record_delay_sec=0.1,
            ),
        ]
    return [
        JobSpec(name="train-a", workload="training", target=60_000),
        JobSpec(name="train-b", workload="training", target=120_000),
        JobSpec(
            name="train-preempt",
            workload="training",
            target=120_000,
            sigterm_at_step_frac=0.4,
        ),
        JobSpec(
            name="infer-a",
            workload="batch_inference",
            target=120,
            record_delay_sec=0.1,
        ),
        JobSpec(
            name="infer-preempt",
            workload="batch_inference",
            target=160,
            record_delay_sec=0.1,
            sigterm_at_step_frac=0.5,
        ),
    ]


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--quick", action="store_true", help="Short smoke run")
    parser.add_argument(
        "--out",
        default=str(REPO_ROOT / "experiments/eta-calibration/results.json"),
    )
    parser.add_argument("--poll-sec", type=float, default=0.25)
    parser.add_argument("--job-timeout-sec", type=float, default=600.0)
    parser.add_argument("--keep-workdir", action="store_true")
    args = parser.parse_args(argv)

    work_dir = Path(tempfile.mkdtemp(prefix="eta-cal-"))
    try:
        print(f"[eta-cal] building control-plane binary in {work_dir}", flush=True)
        binary = build_binary(work_dir)

        port = free_port()
        base_url = f"http://127.0.0.1:{port}"
        state_file = work_dir / "state.json"
        server_log = work_dir / "server.log"
        log_fh = server_log.open("w")
        server = subprocess.Popen(
            [
                str(binary),
                "serve",
                "-addr",
                f"127.0.0.1:{port}",
                "-state-file",
                str(state_file),
                "-log-json=false",
            ],
            cwd=REPO_ROOT,
            stdout=log_fh,
            stderr=subprocess.STDOUT,
            text=True,
        )
        try:
            wait_healthz(base_url, server)
            print(f"[eta-cal] server up at {base_url}", flush=True)

            env = dict(os.environ)
            env["PYTHONPATH"] = str(REPO_ROOT / "worker" / "src") + os.pathsep + env.get(
                "PYTHONPATH", ""
            )

            results: list[JobResult] = []
            for spec in default_specs(args.quick):
                print(
                    f"[eta-cal] running job {spec.name} "
                    f"({spec.workload} x{spec.target})",
                    flush=True,
                )
                t0 = time.time()
                res = run_job(
                    base_url,
                    spec,
                    env=env,
                    work_root=work_dir,
                    poll_sec=args.poll_sec,
                    job_timeout_sec=args.job_timeout_sec,
                )
                results.append(res)
                print(
                    f"[eta-cal]   -> {res.final_status} in {time.time() - t0:.1f}s "
                    f"({len(res.samples)} forecast samples, "
                    f"{res.preemptions} preemptions)",
                    flush=True,
                )
        finally:
            server.terminate()
            try:
                server.wait(timeout=10)
            except subprocess.TimeoutExpired:
                server.kill()
            log_fh.close()

        scored = [score_job(r) for r in results]
        payload = {
            "experiment": "EXP-003",
            "generated_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "evidence_class": "Lab",
            "environment": {
                "repo_root": str(REPO_ROOT),
                "python": sys.version.split()[0],
                "go": find_go(),
            },
            "method": (
                "Live serve+worker jobs; poll /v1/analytics/forecast every "
                f"{args.poll_sec}s; score eta_sec and eta_sec_upper against "
                "actual remaining wall-clock seconds to terminal status."
            ),
            "jobs": scored,
        }
        out_path = Path(args.out)
        out_path.parent.mkdir(parents=True, exist_ok=True)
        out_path.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")

        print("\n[eta-cal] summary:")
        for entry in scored:
            if "error" in entry:
                print(f"  {entry['job_id']}: {entry['error']}")
                continue
            print(
                f"  {entry['job_id']}: n={entry['n_scored']} "
                f"bias={entry['eta_bias_sec']}s "
                f"medianAPE={entry['eta_median_abs_pct_error']:.1%} "
                f"p90APE={entry['eta_p90_abs_pct_error']:.1%} "
                f"upperCoverage={entry['upper_bound_coverage']} "
                f"({entry['upper_bound_samples']} samples)"
            )
        print(f"[eta-cal] results written to {out_path}")
        return 0
    finally:
        if args.keep_workdir:
            print(f"[eta-cal] workdir kept at {work_dir}")
        else:
            shutil.rmtree(work_dir, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())
