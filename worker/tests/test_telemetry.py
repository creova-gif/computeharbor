from __future__ import annotations

import subprocess
from pathlib import Path
from typing import Any

from computeharbor_worker.client import ControlPlaneClient
from computeharbor_worker.gpu_probe import GpuTelemetryProbe
from computeharbor_worker.models import LoRAConfig
from computeharbor_worker.trainer import LoRATrainer


def test_trainer_telemetry_snapshot(tmp_path: Path) -> None:
    trainer = LoRATrainer(
        job_id="job-tel",
        config=LoRAConfig(),
        checkpoint_dir=tmp_path,
    )
    snap = trainer.telemetry_snapshot()
    assert snap["step"] == 0
    assert snap["train_elapsed_sec"] == 0.0

    trainer.train(target_steps=5, step_delay_sec=0.001)
    snap = trainer.telemetry_snapshot()
    assert snap["step"] == 5
    assert snap["step_time_ms"] > 0
    assert snap["train_elapsed_sec"] > 0
    assert snap["checkpoint_bytes"] > 0
    assert "loss" in snap


def test_gpu_probe_parses_nvidia_smi(monkeypatch: Any) -> None:
    def fake_run(*args: Any, **kwargs: Any) -> subprocess.CompletedProcess[str]:
        return subprocess.CompletedProcess(
            args=list(args[0]) if args else [],
            returncode=0,
            stdout="87, 1234, 40960\n",
            stderr="",
        )

    monkeypatch.setattr(subprocess, "run", fake_run)
    probe = GpuTelemetryProbe()
    metrics = probe.query()
    assert metrics == {
        "gpu_util_pct": 87.0,
        "gpu_mem_used_mb": 1234.0,
        "gpu_mem_total_mb": 40960.0,
    }


def test_gpu_probe_returns_none_without_nvidia_smi(monkeypatch: Any) -> None:
    def fake_run(*args: Any, **kwargs: Any) -> subprocess.CompletedProcess[str]:
        raise FileNotFoundError("nvidia-smi")

    monkeypatch.setattr(subprocess, "run", fake_run)
    assert GpuTelemetryProbe().query() is None


def test_gpu_probe_returns_none_on_bad_output(monkeypatch: Any) -> None:
    def fake_run(*args: Any, **kwargs: Any) -> subprocess.CompletedProcess[str]:
        return subprocess.CompletedProcess(
            args=[], returncode=0, stdout="not-a-gpu-line\n", stderr=""
        )

    monkeypatch.setattr(subprocess, "run", fake_run)
    assert GpuTelemetryProbe().query() is None


def test_heartbeat_sends_telemetry_payload() -> None:
    client = ControlPlaneClient(base_url="http://cp.test", org_id="org-1")
    captured: dict[str, Any] = {}

    def fake_request(method: str, path: str, **kwargs: Any) -> dict[str, Any]:
        captured["method"] = method
        captured["path"] = path
        captured["payload"] = kwargs.get("payload")
        return {}

    client._request = fake_request  # type: ignore[method-assign]
    telemetry = {"step": 3, "train_elapsed_sec": 1.5}
    client.heartbeat("job-1", "w1", telemetry=telemetry)

    assert captured["path"] == "/v1/jobs/job-1/heartbeat"
    assert captured["payload"] == {
        "worker_node_id": "w1",
        "telemetry": telemetry,
    }

    client.heartbeat("job-1", "w1")
    assert captured["payload"] == {"worker_node_id": "w1"}
