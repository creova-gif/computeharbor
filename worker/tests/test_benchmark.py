from __future__ import annotations

import json
from typing import Any

import pytest
from computeharbor_worker.benchmark import (
    _aggregate,
    _percentile,
    _profile_entry,
)


def test_percentile() -> None:
    assert _percentile([], 50) == 0.0
    assert _percentile([1.0], 50) == 1.0
    assert _percentile([10.0, 20.0, 30.0, 40.0], 50) == 20.0
    assert _percentile([10.0, 20.0, 30.0, 40.0], 95) == 40.0


def _run(**overrides: Any) -> dict[str, Any]:
    base: dict[str, Any] = {
        "job_id": "j1",
        "completed": True,
        "steps_per_sec": 2.0,
        "step_time_ms": {"mean": 500.0, "p50": 490.0, "p95": 600.0, "samples": 30},
        "flush_latency_ms": [12.0, 14.0],
        "recovery_ms": 250.0,
        "preemption_count": 1,
        "observed_active_sec": 15.0,
        "wall_sec": 20.0,
        "status_transitions": [],
        "attempts_completed_steps": [15, 30],
        "preempt_at_step": 15,
    }
    base.update(overrides)
    return base


def test_aggregate() -> None:
    runs = [_run(), _run(job_id="j2", recovery_ms=None, preemption_count=0, steps_per_sec=1.5)]
    summary = _aggregate(runs)
    assert summary["runs"] == 2
    assert summary["completed"] == 2
    assert summary["success_rate"] == 1.0
    assert summary["steps_per_sec_mean"] == pytest.approx(1.75)
    assert summary["step_time_ms_mean"] == pytest.approx(500.0)
    assert summary["flush_latency_ms_mean"] == pytest.approx(13.0)
    assert summary["recovery_ms_mean"] == pytest.approx(250.0)
    assert summary["preemptions_total"] == 1
    assert summary["preemptions_per_hour"] > 0


def test_aggregate_partial_failure() -> None:
    runs = [_run(), _run(completed=False, job_id="j2")]
    summary = _aggregate(runs)
    assert summary["success_rate"] == 0.5


def test_profile_entry() -> None:
    class Args:
        gpu = "nvidia-a100-80gb"
        provider = "gcp"
        region = "us-central1"

    entry = _profile_entry(Args(), _aggregate([_run()]))  # type: ignore[arg-type]
    assert entry["gpu"] == "nvidia-a100-80gb"
    assert entry["provider"] == "gcp"
    assert entry["region"] == "us-central1"
    assert entry["samples"] == 1
    assert entry["recovery_seconds"] == pytest.approx(0.25)
    assert entry["availability"] == 1.0
    assert entry["preemption_rate_h"] == 0.0
    assert entry["steps_per_sec"] == pytest.approx(2.0)


def test_profile_entry_json_serializable() -> None:
    class Args:
        gpu = "nvidia-l4-24gb"
        provider = "aws"
        region = "us-east-1"

    entry = _profile_entry(Args(), _aggregate([_run()]))  # type: ignore[arg-type]
    json.dumps({"profiles": [entry]})
