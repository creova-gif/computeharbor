"""Opt-in GPU telemetry probing via nvidia-smi.

Workers only query GPU metrics when explicitly enabled (``--gpu-telemetry``
flag or ``COMPUTEHARBOR_GPU_TELEMETRY=1``). All failures degrade silently to
``None`` so telemetry never blocks training.
"""

from __future__ import annotations

import subprocess
import time
from typing import Any


class GpuTelemetryProbe:
    """Cached nvidia-smi query for GPU utilization and memory metrics."""

    _QUERY = (
        "nvidia-smi",
        "--query-gpu=utilization.gpu,memory.used,memory.total",
        "--format=csv,noheader,nounits",
    )

    def __init__(self, timeout_sec: float = 1.5, cache_ttl_sec: float = 2.0) -> None:
        self._timeout_sec = timeout_sec
        self._cache_ttl_sec = cache_ttl_sec
        self._cached: dict[str, float] | None = None
        self._cached_at: float = 0.0

    def query(self) -> dict[str, float] | None:
        """Return GPU metrics for the first GPU, or None if unavailable."""
        now = time.monotonic()
        if self._cached is not None and now - self._cached_at < self._cache_ttl_sec:
            return self._cached

        metrics = self._query_once()
        if metrics is not None:
            self._cached = metrics
            self._cached_at = now
        return metrics

    def _query_once(self) -> dict[str, float] | None:
        try:
            proc = subprocess.run(  # noqa: S603 - fixed argv, no shell
                self._QUERY,
                capture_output=True,
                text=True,
                timeout=self._timeout_sec,
                check=False,
            )
        except (OSError, subprocess.TimeoutExpired):
            return None
        if proc.returncode != 0 or not proc.stdout.strip():
            return None

        first_line = proc.stdout.strip().splitlines()[0]
        parts = [p.strip() for p in first_line.split(",")]
        if len(parts) < 3:
            return None
        try:
            util_pct, mem_used_mb, mem_total_mb = (float(p) for p in parts[:3])
        except ValueError:
            return None

        metrics: dict[str, Any] = {
            "gpu_util_pct": util_pct,
            "gpu_mem_used_mb": mem_used_mb,
            "gpu_mem_total_mb": mem_total_mb,
        }
        return {k: v for k, v in metrics.items() if v == v}  # drop NaN
