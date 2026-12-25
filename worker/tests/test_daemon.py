"""Tests for worker daemon CLI helpers."""

import threading
import time
from pathlib import Path
from typing import Any

import pytest
from computeharbor_worker import daemon as daemon_module
from computeharbor_worker.batch_inference import BatchCursorManifest
from computeharbor_worker.client import ControlPlaneClient
from computeharbor_worker.daemon import (
    _gpu_capacity,
    _parse_node_labels,
    run_batch_inference_daemon,
    run_worker_pool,
)


def test_parse_node_labels_basic() -> None:
    assert _parse_node_labels("provider=aws,region=us-east-1") == {
        "provider": "aws",
        "region": "us-east-1",
    }


def test_parse_node_labels_trims_and_ignores_empty() -> None:
    assert _parse_node_labels(" provider = aws ,, region=us-west-2 ") == {
        "provider": "aws",
        "region": "us-west-2",
    }


def test_parse_node_labels_rejects_malformed() -> None:
    with pytest.raises(ValueError, match="key=value"):
        _parse_node_labels("provider")
    with pytest.raises(ValueError, match="key=value"):
        _parse_node_labels("=aws")
    with pytest.raises(ValueError, match="key=value"):
        _parse_node_labels("provider=")


def test_gpu_capacity_aggregates_counts() -> None:
    assert _gpu_capacity(
        [
            {"gpu": "nvidia-a100-80gb", "count": 2},
            {"gpu": "nvidia-l4-24gb", "count": 1},
            {"gpu": "", "count": 4},
            {"gpu": "nvidia-a100-80gb", "count": 1},
        ]
    ) == {"nvidia-a100-80gb": 3, "nvidia-l4-24gb": 1}


class _PoolFakeClient(ControlPlaneClient):
    """In-memory control plane stub for pool-mode tests."""

    def __init__(self, jobs_by_status: dict[str, list[dict[str, Any]]]) -> None:
        self.org_id = "org-1"
        self.api_key: str | None = None
        self.jobs_by_status = jobs_by_status
        self.calls: list[tuple[str, Any]] = []

    def register_node(
        self,
        node_id: str,
        gpus: list[dict[str, Any]],
        *,
        org_id: str | None = None,
        labels: dict[str, str] | None = None,
    ) -> dict[str, Any]:
        self.calls.append(("register", node_id))
        return {}

    def heartbeat_node(self, node_id: str) -> dict[str, Any]:
        return {}

    def list_jobs(
        self,
        *,
        status: str | None = None,
        limit: int | None = None,
    ) -> list[dict[str, Any]]:
        self.calls.append(("list", status))
        return list(self.jobs_by_status.get(status or "", []))

    def auto_assign_worker(self, job_id: str) -> dict[str, Any]:
        self.calls.append(("auto_assign", job_id))
        return {}


def test_pool_triggers_autoassign_and_runs_assigned_job(
    monkeypatch: pytest.MonkeyPatch, tmp_path: Path
) -> None:
    client = _PoolFakeClient(
        {
            "QUEUED": [
                {
                    "job_id": "job-1",
                    "gpu": "nvidia-a100-80gb",
                    "status": "QUEUED",
                    "target_steps": 7,
                }
            ],
            "MIGRATING": [],
            "RUNNING": [
                {
                    "job_id": "job-1",
                    "gpu": "nvidia-a100-80gb",
                    "status": "RUNNING",
                    "worker_node_id": "node-1",
                    "target_steps": 7,
                }
            ],
        }
    )
    ran: list[dict[str, Any]] = []

    def fake_run_worker_daemon(**kwargs: Any) -> Any:
        # Mirror reality: a finished job leaves RUNNING so it isn't re-adopted.
        client.jobs_by_status["RUNNING"] = []
        ran.append(kwargs)
        return None

    monkeypatch.setattr(daemon_module, "run_worker_daemon", fake_run_worker_daemon)

    stop = threading.Event()
    pool_thread = threading.Thread(
        target=run_worker_pool,
        kwargs={
            "client": client,
            "worker_node_id": "node-1",
            "checkpoint_dir": tmp_path,
            "node_gpus": [{"gpu": "nvidia-a100-80gb", "count": 1}],
            "poll_interval_sec": 0.01,
            "node_heartbeat_sec": 3600.0,
            "stop_event": stop,
        },
        daemon=True,
    )
    pool_thread.start()
    deadline = time.monotonic() + 5.0
    while not ran and time.monotonic() < deadline:
        time.sleep(0.01)
    stop.set()
    pool_thread.join(timeout=5.0)

    assert ("auto_assign", "job-1") in client.calls
    assert len(ran) == 1
    assert ran[0]["job_id"] == "job-1"
    assert ran[0]["skip_assign"] is True
    assert ran[0]["target_steps"] == 7
    assert ran[0]["checkpoint_dir"] == tmp_path / "job-1"


def test_pool_ignores_jobs_for_unadvertised_gpus(
    monkeypatch: pytest.MonkeyPatch, tmp_path: Path
) -> None:
    client = _PoolFakeClient(
        {
            "QUEUED": [
                {"job_id": "job-x", "gpu": "nvidia-h200-141gb", "status": "QUEUED"}
            ],
            "MIGRATING": [],
            "RUNNING": [],
        }
    )
    ran: list[dict[str, Any]] = []
    monkeypatch.setattr(
        daemon_module,
        "run_worker_daemon",
        lambda **kwargs: ran.append(kwargs),
    )

    stop = threading.Event()
    pool_thread = threading.Thread(
        target=run_worker_pool,
        kwargs={
            "client": client,
            "worker_node_id": "node-1",
            "checkpoint_dir": tmp_path,
            "node_gpus": [{"gpu": "nvidia-a100-80gb", "count": 1}],
            "poll_interval_sec": 0.01,
            "node_heartbeat_sec": 3600.0,
            "stop_event": stop,
        },
        daemon=True,
    )
    pool_thread.start()
    time.sleep(0.15)
    stop.set()
    pool_thread.join(timeout=5.0)

    assert ("auto_assign", "job-x") not in client.calls
    assert ran == []


def test_pool_routes_batch_inference_workload(
    monkeypatch: pytest.MonkeyPatch, tmp_path: Path
) -> None:
    client = _PoolFakeClient(
        {
            "QUEUED": [],
            "MIGRATING": [],
            "RUNNING": [
                {
                    "job_id": "job-inf-1",
                    "gpu": "nvidia-a100-80gb",
                    "status": "RUNNING",
                    "worker_node_id": "node-1",
                    "target_steps": 500,
                    "workload": "batch_inference",
                    "params": {"batch_size": 16, "seed": 7},
                }
            ],
        }
    )
    ran: list[dict[str, Any]] = []

    def fake_run_batch(**kwargs: Any) -> Any:
        client.jobs_by_status["RUNNING"] = []
        ran.append(kwargs)
        return None

    monkeypatch.setattr(daemon_module, "run_batch_inference_daemon", fake_run_batch)

    stop = threading.Event()
    pool_thread = threading.Thread(
        target=run_worker_pool,
        kwargs={
            "client": client,
            "worker_node_id": "node-1",
            "checkpoint_dir": tmp_path,
            "node_gpus": [{"gpu": "nvidia-a100-80gb", "count": 1}],
            "poll_interval_sec": 0.01,
            "node_heartbeat_sec": 3600.0,
            "stop_event": stop,
        },
        daemon=True,
    )
    pool_thread.start()
    deadline = time.monotonic() + 5.0
    while not ran and time.monotonic() < deadline:
        time.sleep(0.01)
    stop.set()
    pool_thread.join(timeout=5.0)

    assert len(ran) == 1
    assert ran[0]["job_id"] == "job-inf-1"
    assert ran[0]["target_records"] == 500
    assert ran[0]["workload_params"] == {"batch_size": 16, "seed": 7}
    assert ran[0]["skip_assign"] is True


def test_inference_params_defaults_and_overrides() -> None:
    defaults = daemon_module._inference_params(None)
    assert defaults["batch_size"] == 8
    assert defaults["seed"] == 42
    assert defaults["prompts_file"] == ""

    custom = daemon_module._inference_params(
        {"batch_size": "32", "seed": 1, "prompts_file": "/data/p.jsonl"}
    )
    assert custom["batch_size"] == 32
    assert custom["seed"] == 1
    assert custom["prompts_file"] == "/data/p.jsonl"


class _BatchDaemonFakeClient(ControlPlaneClient):
    """In-memory control plane stub for batch-inference daemon tests."""

    def __init__(self) -> None:
        self.org_id = "org-1"
        self.api_key: str | None = None
        self.calls: list[tuple[str, Any]] = []

    def heartbeat(
        self,
        job_id: str,
        worker_node_id: str,
        telemetry: dict[str, Any] | None = None,
    ) -> dict[str, Any]:
        self.calls.append(("heartbeat", job_id))
        return {}

    def notify_sigterm(self, job_id: str) -> dict[str, Any]:
        self.calls.append(("notify_sigterm", job_id))
        return {"status": "CHECKPOINTING"}

    def commit_checkpoint(
        self,
        job_id: str,
        step: int,
        epoch: int,
        loss: float,
        safetensors_uri: str,
        manifest_uri: str,
        flush_latency_ms: int | float,
    ) -> dict[str, Any]:
        self.calls.append(("commit_checkpoint", {"job_id": job_id, "step": step}))
        return {"status": "MIGRATING"}


def test_batch_inference_daemon_preempted_commits_cursor_progress(
    monkeypatch: pytest.MonkeyPatch, tmp_path: Path
) -> None:
    """Regression: a preempted batch_inference daemon must commit cursor
    progress after notify_sigterm so the lease leaves CHECKPOINTING and
    becomes MIGRATING (the lease reaper only handles RUNNING)."""
    client = _BatchDaemonFakeClient()
    processed = 37
    manifest = BatchCursorManifest(
        job_id="job-inf-pre",
        processed_count=processed,
        total_records=100,
        output_sha256="a" * 64,
        preempted=True,
        numpy_rng_state_json="{}",
        flush_duration_ms=1.5,
    )

    class _FakeRunner:
        def __init__(self, **kwargs: Any) -> None:
            pass

        def run(self, *args: Any, **kwargs: Any) -> BatchCursorManifest:
            return manifest

    monkeypatch.setattr(daemon_module, "BatchInferenceRunner", _FakeRunner)

    result = run_batch_inference_daemon(
        client=client,
        job_id="job-inf-pre",
        worker_node_id="node-1",
        checkpoint_dir=tmp_path,
        target_records=100,
        workload_params={"record_delay_sec": 0.0},
        heartbeat_interval_sec=0.01,
        skip_assign=True,
    )

    assert result.preempted is True
    names = [name for name, _ in client.calls]
    assert "notify_sigterm" in names
    assert "commit_checkpoint" in names
    # notify_sigterm (RUNNING->CHECKPOINTING) must precede the commit that
    # transitions CHECKPOINTING->MIGRATING.
    assert names.index("notify_sigterm") < names.index("commit_checkpoint")
    commit = next(arg for name, arg in client.calls if name == "commit_checkpoint")
    assert commit["step"] == processed
