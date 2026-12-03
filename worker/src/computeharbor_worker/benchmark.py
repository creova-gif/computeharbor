"""Reproducible per-SKU benchmark harness for ComputeHarbor.

Drives the fixed LoRA workload against a running control plane, optionally
injecting a SIGTERM preemption mid-run, and emits a JSON report with
steps/sec, step-time distribution, checkpoint flush latency, and recovery
latency. Reports can be converted into cost ``profiles-file`` entries via
``--profile-out`` so measured data feeds back into fleet ranking.
"""

from __future__ import annotations

import argparse
import json
import math
import os
import signal
import socket
import subprocess
import sys
import tempfile
import time
from collections.abc import Callable
from pathlib import Path
from typing import Any

from computeharbor_worker.client import ControlPlaneClient, ControlPlaneError

BENCHMARK_ID = "computeharbor-lora-v1"


def _percentile(values: list[float], pct: float) -> float:
    """Nearest-rank percentile: index = ceil(pct/100 * n) - 1."""
    if not values:
        return 0.0
    ordered = sorted(values)
    idx = min(len(ordered) - 1, max(0, math.ceil(pct / 100.0 * len(ordered)) - 1))
    return ordered[idx]


def _mean(values: list[float]) -> float:
    return sum(values) / len(values) if values else 0.0


def _spawn_daemon(
    *,
    python: str,
    control_plane_url: str,
    org_id: str,
    api_key: str | None,
    job_id: str,
    node_id: str,
    checkpoint_dir: Path,
    remote_dir: Path,
    target_steps: int,
    heartbeat_interval: float,
    step_delay: float,
    ready_file: Path | None,
    summary_out: Path,
    node_gpus: list[dict[str, Any]],
    node_heartbeat_sec: float,
    gpu_telemetry: bool,
) -> subprocess.Popen[str]:
    cmd = [
        python,
        "-m",
        "computeharbor_worker.daemon",
        "--control-plane-url",
        control_plane_url,
        "--org-id",
        org_id,
        "--job-id",
        job_id,
        "--worker-node-id",
        node_id,
        "--checkpoint-dir",
        str(checkpoint_dir),
        "--remote-store-dir",
        str(remote_dir),
        "--target-steps",
        str(target_steps),
        "--heartbeat-interval-sec",
        str(heartbeat_interval),
        "--step-delay-sec",
        str(step_delay),
        "--summary-out",
        str(summary_out),
        "--node-gpus",
        ",".join(f"{g['gpu']}:{g['count']}" for g in node_gpus),
        "--node-heartbeat-sec",
        str(node_heartbeat_sec),
    ]
    if api_key:
        cmd += ["--api-key", api_key]
    if ready_file is not None:
        cmd += ["--ready-file", str(ready_file)]
    if gpu_telemetry:
        cmd += ["--gpu-telemetry"]
    env = os.environ.copy()
    worker_src = str(Path(__file__).resolve().parents[1])
    existing = env.get("PYTHONPATH", "")
    env["PYTHONPATH"] = f"{worker_src}:{existing}" if existing else worker_src
    return subprocess.Popen(
        cmd, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, text=True
    )


def _poll_job(
    client: ControlPlaneClient,
    job_id: str,
    *,
    interval_sec: float,
    deadline_sec: float,
    should_stop: Callable[[], bool] | None = None,
) -> tuple[list[float], list[str], dict[str, Any] | None]:
    """Poll a job until deadline/stop; returns step-time samples, status
    transitions (``old->new@elapsed``), and the last lease snapshot."""
    samples: list[float] = []
    transitions: list[str] = []
    last_status = ""
    start = time.monotonic()
    last: dict[str, Any] | None = None
    while time.monotonic() - start < deadline_sec:
        if should_stop is not None and should_stop():
            break
        try:
            last = client.get_job(job_id)
        except (ControlPlaneError, OSError):
            time.sleep(interval_sec)
            continue
        status = str(last.get("status", ""))
        if status != last_status:
            if last_status:
                transitions.append(f"{last_status}->{status}")
            last_status = status
        tel = last.get("telemetry")
        if isinstance(tel, dict):
            st = tel.get("step_time_ms")
            if isinstance(st, (int, float)) and st > 0:
                samples.append(float(st))
        if status in {"COMPLETED", "FAILED", "CANCELLED"}:
            break
        time.sleep(interval_sec)
    return samples, transitions, last


def _run_iteration(
    *,
    client: ControlPlaneClient,
    args: argparse.Namespace,
    iteration: int,
    work_dir: Path,
    node_id: str,
    node_gpus: list[dict[str, Any]],
) -> dict[str, Any]:
    gpu_slug = args.gpu.replace("nvidia-", "").replace("-", "")
    job_id = f"bench-{gpu_slug}-{iteration}-{int(time.time())}"
    # The daemon assigns itself on startup (explicit node id); pre-assigning
    # here would 409 against the RUNNING lease.
    client.submit_job(
        job_id=job_id,
        gpu=args.gpu,
        target_steps=args.target_steps,
        max_preemptions=args.max_preemptions,
    )

    ckpt_dir = work_dir / f"ckpt-{iteration}"
    remote_dir = work_dir / f"remote-{iteration}"
    ckpt_dir.mkdir(parents=True, exist_ok=True)
    remote_dir.mkdir(parents=True, exist_ok=True)

    run: dict[str, Any] = {
        "job_id": job_id,
        "preempt_at_step": args.preempt_at_step,
        "step_time_samples": [],
        "status_transitions": [],
        "flush_latency_ms": [],
        "attempts_completed_steps": [],
        "recovery_ms": None,
        "preemption_count": 0,
        "observed_active_sec": 0.0,
        "steps_per_sec": 0.0,
        "completed": False,
    }

    t0 = time.monotonic()
    attempt = 0
    sigterm_at: float | None = None
    recovering = False
    while attempt < 2:
        attempt += 1
        ready = work_dir / f"ready-{iteration}-{attempt}.txt"
        summary = work_dir / f"summary-{iteration}-{attempt}.json"
        proc = _spawn_daemon(
            python=sys.executable,
            control_plane_url=args.control_plane_url,
            org_id=args.org_id,
            api_key=args.api_key,
            job_id=job_id,
            node_id=node_id if attempt == 1 else f"{node_id}-r{attempt}",
            checkpoint_dir=ckpt_dir,
            remote_dir=remote_dir,
            target_steps=args.target_steps,
            heartbeat_interval=args.heartbeat_interval,
            step_delay=args.step_delay,
            ready_file=ready if attempt == 1 else None,
            summary_out=summary,
            node_gpus=node_gpus if attempt == 1 else [],
            node_heartbeat_sec=args.node_heartbeat_sec,
            gpu_telemetry=args.gpu_telemetry,
        )

        preempted = False
        deadline = time.monotonic() + args.run_timeout_sec
        while proc.poll() is None and time.monotonic() < deadline:
            try:
                lease = client.get_job(job_id)
            except (ControlPlaneError, OSError):
                lease = None
            if lease is not None:
                tel = lease.get("telemetry")
                if isinstance(tel, dict):
                    st = tel.get("step_time_ms")
                    if isinstance(st, (int, float)) and st > 0:
                        run["step_time_samples"].append(float(st))
                status = str(lease.get("status", ""))
                if attempt == 2 and recovering and status == "RUNNING" and sigterm_at is not None:
                    run["recovery_ms"] = (time.monotonic() - sigterm_at) * 1000.0
                    recovering = False
                if (
                    attempt == 1
                    and args.preempt_at_step
                    and not preempted
                    and status == "RUNNING"
                    and ready.exists()
                ):
                    # current_step only advances on checkpoint commits; live
                    # progress is telemetry.step.
                    cur = lease.get("current_step", 0)
                    tel_step = tel.get("step") if isinstance(tel, dict) else None
                    if isinstance(tel_step, (int, float)) and tel_step > cur:
                        cur = int(tel_step)
                    if cur >= args.preempt_at_step:
                        sigterm_at = time.monotonic()
                        proc.send_signal(signal.SIGTERM)
                        preempted = True
                        recovering = True
            time.sleep(args.poll_interval)

        try:
            _, stderr = proc.communicate(timeout=15.0)
        except subprocess.TimeoutExpired:
            proc.kill()
            _, stderr = proc.communicate()
        if proc.returncode != 0:
            tail = (stderr or "")[-400:]
            run["error"] = f"daemon attempt {attempt} exited {proc.returncode}: {tail}"
            break

        if summary.exists():
            try:
                summary_data = json.loads(summary.read_text(encoding="utf-8"))
            except (OSError, json.JSONDecodeError):
                summary_data = None
            if isinstance(summary_data, dict):
                fd = summary_data.get("flush_duration_ms")
                if isinstance(fd, (int, float)) and fd > 0:
                    run["flush_latency_ms"].append(float(fd))
                cs = summary_data.get("completed_step")
                if isinstance(cs, int):
                    run["attempts_completed_steps"].append(cs)

        # Drain remaining telemetry after exit.
        samples, transitions, last = _poll_job(
            client, job_id, interval_sec=args.poll_interval, deadline_sec=2.0
        )
        run["step_time_samples"].extend(samples)
        run["status_transitions"].extend(transitions)
        if last is not None:
            run["preemption_count"] = int(last.get("preemption_count", 0))
            run["observed_active_sec"] = float(last.get("observed_active_sec", 0.0))
            ckpt = last.get("latest_checkpoint")
            if isinstance(ckpt, dict):
                fl = ckpt.get("flush_latency_ms")
                if isinstance(fl, (int, float)) and fl > 0:
                    run["flush_latency_ms"].append(float(fl))
            if last.get("status") == "COMPLETED":
                run["completed"] = True
                break
        if attempt == 1 and not preempted:
            break

    wall = time.monotonic() - t0
    samples = run["step_time_samples"]
    if samples:
        run["step_time_ms"] = {
            "mean": round(_mean(samples), 3),
            "p50": round(_percentile(samples, 50), 3),
            "p95": round(_percentile(samples, 95), 3),
            "samples": len(samples),
        }
        if run["observed_active_sec"] > 0:
            run["steps_per_sec"] = round(args.target_steps / run["observed_active_sec"], 4)
    del run["step_time_samples"]
    run["wall_sec"] = round(wall, 3)
    return run


def _aggregate(runs: list[dict[str, Any]]) -> dict[str, Any]:
    completed = [r for r in runs if r.get("completed")]
    step_times: list[float] = []
    flushes: list[float] = []
    recoveries: list[float] = []
    steps_per_sec: list[float] = []
    preemptions = 0
    for r in runs:
        st = r.get("step_time_ms")
        if isinstance(st, dict):
            m = st.get("mean")
            if isinstance(m, (int, float)):
                step_times.append(float(m))
        for f in r.get("flush_latency_ms", []):
            flushes.append(float(f))
        if r.get("recovery_ms") is not None:
            recoveries.append(float(r["recovery_ms"]))
        if r.get("steps_per_sec"):
            steps_per_sec.append(float(r["steps_per_sec"]))
        preemptions += int(r.get("preemption_count", 0))
    total_wall_h = sum(float(r.get("wall_sec", 0.0)) for r in runs) / 3600.0
    return {
        "runs": len(runs),
        "completed": len(completed),
        "success_rate": round(len(completed) / len(runs), 4) if runs else 0.0,
        "steps_per_sec_mean": round(_mean(steps_per_sec), 4),
        "step_time_ms_mean": round(_mean(step_times), 3),
        "flush_latency_ms_mean": round(_mean(flushes), 3),
        "recovery_ms_p50": round(_percentile(recoveries, 50), 1),
        "recovery_ms_mean": round(_mean(recoveries), 1),
        "preemptions_total": preemptions,
        "preemptions_per_hour": round(preemptions / total_wall_h, 4) if total_wall_h > 0 else 0.0,
    }


def _profile_entry(args: argparse.Namespace, summary: dict[str, Any]) -> dict[str, Any]:
    return {
        "gpu": args.gpu,
        "provider": args.provider,
        "region": args.region,
        "samples": int(summary["completed"]),
        "recovery_seconds": round(float(summary["recovery_ms_mean"]) / 1000.0, 3),
        "availability": float(summary["success_rate"]),
        # Preemptions here are injected by --preempt-at-step, not organic spot
        # evictions, so they cannot estimate a pool's true preemption rate.
        # Leave 0 so the cost ranker keeps the catalog value.
        "preemption_rate_h": 0.0,
        "steps_per_sec": float(summary["steps_per_sec_mean"]),
    }


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="ComputeHarbor per-SKU benchmark harness (fixed LoRA workload)",
    )
    parser.add_argument("--control-plane-url", required=True)
    parser.add_argument("--org-id", required=True)
    parser.add_argument("--api-key", default=os.environ.get("COMPUTEHARBOR_API_KEY"))
    parser.add_argument("--gpu", required=True, help="GPU SKU, e.g. nvidia-a100-80gb")
    parser.add_argument(
        "--provider", default="", help="Cloud provider label for the report/profile"
    )
    parser.add_argument("--region", default="", help="Region label for the report/profile")
    parser.add_argument("--node-id", default="")
    parser.add_argument(
        "--node-count", type=int, default=1, help="GPU units advertised by the node"
    )
    parser.add_argument("--iterations", type=int, default=3)
    parser.add_argument("--target-steps", type=int, default=30)
    parser.add_argument("--max-preemptions", type=int, default=3)
    parser.add_argument(
        "--preempt-at-step",
        type=int,
        default=0,
        help="SIGTERM the daemon once current_step reaches this (0 disables)",
    )
    parser.add_argument("--step-delay", type=float, default=0.0)
    parser.add_argument("--heartbeat-interval", type=float, default=0.1)
    parser.add_argument("--poll-interval", type=float, default=0.2)
    parser.add_argument("--node-heartbeat-sec", type=float, default=15.0)
    parser.add_argument("--run-timeout-sec", type=float, default=300.0)
    parser.add_argument("--ready-timeout-sec", type=float, default=30.0)
    parser.add_argument("--gpu-telemetry", action="store_true")
    parser.add_argument("--work-dir", default="")
    parser.add_argument("--out", default="", help="Report JSON path (default: stdout)")
    parser.add_argument(
        "--profile-out",
        default="",
        help="Also write a {\"profiles\": [...]} file loadable via -profiles-file",
    )
    args = parser.parse_args(argv)

    if args.iterations < 1:
        parser.error("--iterations must be >= 1")
    if args.node_count < 1:
        parser.error("--node-count must be >= 1")
    if args.preempt_at_step < 0 or args.preempt_at_step >= args.target_steps:
        parser.error("--preempt-at-step must be in [0, target_steps)")

    client = ControlPlaneClient(
        base_url=args.control_plane_url,
        org_id=args.org_id,
        api_key=args.api_key,
    )
    node_id = args.node_id or f"bench-{socket.gethostname()}"
    node_gpus = [{"gpu": args.gpu, "count": args.node_count}]
    client.register_node(
        node_id,
        node_gpus,
        org_id=args.org_id,
        labels={"benchmark": BENCHMARK_ID, "provider": args.provider, "region": args.region},
    )

    work_root = Path(args.work_dir) if args.work_dir else Path(tempfile.mkdtemp(prefix="ch-bench-"))
    work_root.mkdir(parents=True, exist_ok=True)

    runs = [
        _run_iteration(
            client=client,
            args=args,
            iteration=i,
            work_dir=work_root / f"iter-{i}",
            node_id=node_id,
            node_gpus=node_gpus,
        )
        for i in range(args.iterations)
    ]
    summary = _aggregate(runs)
    report = {
        "benchmark": BENCHMARK_ID,
        "gpu": args.gpu,
        "provider": args.provider,
        "region": args.region,
        "target_steps": args.target_steps,
        "preempt_at_step": args.preempt_at_step,
        "generated_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "runs": runs,
        "summary": summary,
        "profile": _profile_entry(args, summary),
    }
    payload = json.dumps(report, indent=2) + "\n"
    if args.out:
        Path(args.out).write_text(payload, encoding="utf-8")
    else:
        sys.stdout.write(payload)
    if args.profile_out:
        entry = report["profile"]
        if not entry["provider"] or not entry["region"]:
            print(
                "computeharbor-benchmark: warning: --provider/--region empty; "
                "profile entry will not match any catalog pool",
                file=sys.stderr,
            )
        Path(args.profile_out).write_text(
            json.dumps({"profiles": [entry]}, indent=2) + "\n", encoding="utf-8"
        )
    return 0 if summary["completed"] == summary["runs"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
