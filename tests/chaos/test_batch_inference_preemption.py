from __future__ import annotations

import hashlib
import json
import os
import signal
import subprocess
import sys
import time
from pathlib import Path
from typing import Any


def _worker_env() -> dict[str, str]:
    env = os.environ.copy()
    worker_src = str(Path(__file__).resolve().parents[2] / "worker" / "src")
    existing_py = env.get("PYTHONPATH", "")
    env["PYTHONPATH"] = f"{worker_src}:{existing_py}" if existing_py else worker_src
    return env


def _run_inference(
    work_dir: Path,
    ckpt_dir: Path,
    *,
    num_prompts: int,
    record_delay_sec: float = 0.0,
    ready_file: Path | None = None,
) -> subprocess.CompletedProcess[str]:
    cmd = [
        sys.executable,
        "-m",
        "computeharbor_worker.batch_inference",
        "--job-id",
        "chaos-inference",
        "--checkpoint-dir",
        str(ckpt_dir),
        "--num-prompts",
        str(num_prompts),
        "--batch-size",
        "4",
        "--record-delay-sec",
        str(record_delay_sec),
    ]
    if ready_file is not None:
        cmd += ["--ready-file", str(ready_file)]
    return subprocess.run(
        cmd,
        env=_worker_env(),
        capture_output=True,
        text=True,
        timeout=120,
    )


def _manifest(ckpt_dir: Path) -> dict[str, Any]:
    data: dict[str, Any] = json.loads(
        (ckpt_dir / "batch_cursor.manifest.json").read_text(encoding="utf-8")
    )
    return data


def _wait_for_file(path: Path, timeout_sec: float = 10.0) -> None:
    deadline = time.perf_counter() + timeout_sec
    while time.perf_counter() < deadline:
        if path.is_file():
            return
        time.sleep(0.005)
    raise TimeoutError(f"Timed out waiting for {path}")


def run_batch_inference_sigterm_trial(
    work_dir: Path,
    *,
    num_prompts: int = 60,
    preemptions: int = 2,
    record_delay_sec: float = 0.01,
) -> dict[str, Any]:
    """SIGTERM a batch-inference worker mid-run, resume, and verify the
    final output is byte-identical to an uninterrupted baseline — i.e. the
    cursor manifest resumes without duplicating or skipping records."""
    env = _worker_env()

    # Uninterrupted baseline.
    base_dir = work_dir / "baseline_ckpt"
    base = _run_inference(work_dir, base_dir, num_prompts=num_prompts)
    if base.returncode != 0:
        raise RuntimeError(f"baseline inference failed: {base.stderr}")
    baseline_bytes = (base_dir / "output.jsonl").read_bytes()
    baseline_sha = hashlib.sha256(baseline_bytes).hexdigest()

    # Chaos run: preempt, resume repeatedly until complete.
    chaos_dir = work_dir / "chaos_ckpt"
    recovery_latencies_ms: list[float] = []
    preempted_counts: list[int] = []

    for cycle in range(1, preemptions + 1):
        ready_file = work_dir / f"ready_{cycle}.txt"
        cmd = [
            sys.executable,
            "-m",
            "computeharbor_worker.batch_inference",
            "--job-id",
            "chaos-inference",
            "--checkpoint-dir",
            str(chaos_dir),
            "--num-prompts",
            str(num_prompts),
            "--batch-size",
            "4",
            "--record-delay-sec",
            str(record_delay_sec),
            "--ready-file",
            str(ready_file),
        ]
        proc = subprocess.Popen(
            cmd, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True
        )
        _wait_for_file(ready_file)
        # Let it process a few more records past the first flush point.
        time.sleep(record_delay_sec * 6)

        t_sig = time.perf_counter()
        os.kill(proc.pid, signal.SIGTERM)
        _, stderr = proc.communicate(timeout=30.0)
        recovery_ms = (time.perf_counter() - t_sig) * 1000.0
        if proc.returncode != 0:
            raise RuntimeError(f"cycle {cycle} inference worker failed: {stderr}")

        manifest = _manifest(chaos_dir)
        if not manifest["preempted"]:
            raise AssertionError(f"cycle {cycle} finished before SIGTERM arrived")
        if manifest["processed_count"] >= num_prompts:
            raise AssertionError(
                f"cycle {cycle} already complete at SIGTERM; raise delay or lower prompts"
            )
        preempted_counts.append(manifest["processed_count"])
        recovery_latencies_ms.append(round(recovery_ms, 3))

    # Final resume to completion.
    final = _run_inference(
        work_dir, chaos_dir, num_prompts=num_prompts, record_delay_sec=0.0
    )
    if final.returncode != 0:
        raise RuntimeError(f"final inference resume failed: {final.stderr}")

    chaos_bytes = (chaos_dir / "output.jsonl").read_bytes()
    chaos_sha = hashlib.sha256(chaos_bytes).hexdigest()
    manifest = _manifest(chaos_dir)

    # Dedup check: exactly num_prompts lines, indices 0..n-1 unique and ordered.
    lines = chaos_bytes.decode("utf-8").splitlines()
    indices = [json.loads(line)["index"] for line in lines]
    dedup_ok = indices == list(range(num_prompts))

    return {
        "num_prompts": num_prompts,
        "preemptions_injected": preemptions,
        "preempted_at_counts": preempted_counts,
        "output_sha256_parity": chaos_sha == baseline_sha,
        "dedup_indices_exact": dedup_ok,
        "line_count": len(lines),
        "recovery_latencies_ms": recovery_latencies_ms,
        "max_recovery_ms": max(recovery_latencies_ms),
        "meets_30s_sla": max(recovery_latencies_ms) < 30_000.0,
        "final_processed_count": manifest["processed_count"],
        "baseline_sha256": baseline_sha,
        "chaos_sha256": chaos_sha,
    }


def test_batch_inference_sigterm_resume_parity(tmp_path: Path) -> None:
    report = run_batch_inference_sigterm_trial(tmp_path)
    assert report["preemptions_injected"] == 2
    assert report["output_sha256_parity"] is True
    assert report["dedup_indices_exact"] is True
    assert report["line_count"] == report["num_prompts"]
    assert report["final_processed_count"] == report["num_prompts"]
    assert report["meets_30s_sla"] is True
    # Preemptions must have landed mid-run at increasing cursors.
    assert report["preempted_at_counts"][0] < report["preempted_at_counts"][1]


if __name__ == "__main__":
    with __import__("tempfile").TemporaryDirectory(prefix="ch_inf_") as tmp:
        report = run_batch_inference_sigterm_trial(Path(tmp))
        print(json.dumps(report, indent=2))
