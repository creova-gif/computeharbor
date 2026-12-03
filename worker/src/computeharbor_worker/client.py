from __future__ import annotations

import json
import os
import time
import urllib.error
import urllib.request
from datetime import UTC, datetime
from typing import Any

_TRANSIENT_STATUS_CODES = frozenset({429, 500, 502, 503, 504})


def _is_transient_http_status(status_code: int) -> bool:
    return status_code in _TRANSIENT_STATUS_CODES or 500 <= status_code < 600


def _parse_retry_after(exc: urllib.error.HTTPError) -> float | None:
    if exc.headers is None:
        return None
    raw = exc.headers.get("Retry-After")
    if raw is None:
        return None
    try:
        delay = float(str(raw).strip())
    except ValueError:
        return None
    return max(0.0, delay)


class ControlPlaneError(RuntimeError):
    """Raised when the ComputeHarbor control plane returns an HTTP error."""

    def __init__(self, status_code: int, message: str) -> None:
        self.status_code = status_code
        self.message = message
        super().__init__(f"Control plane HTTP {status_code}: {message}")


class ControlPlaneClient:
    """Stdlib HTTP/JSON client for the ComputeHarbor Go control plane."""

    def __init__(
        self,
        base_url: str,
        org_id: str,
        timeout_sec: float = 5.0,
        max_retries: int = 3,
        backoff_base_sec: float = 0.05,
        api_key: str | None = None,
    ) -> None:
        if max_retries < 0:
            raise ValueError("max_retries must be >= 0")
        if backoff_base_sec < 0:
            raise ValueError("backoff_base_sec must be >= 0")
        self.base_url = base_url.rstrip("/")
        self.org_id = org_id
        self.timeout_sec = timeout_sec
        self.max_retries = max_retries
        self.backoff_base_sec = backoff_base_sec
        self.api_key: str | None = (
            api_key if api_key is not None else os.environ.get("COMPUTEHARBOR_API_KEY")
        )
        self.last_request_id: str | None = None

    def _request(
        self,
        method: str,
        path: str,
        *,
        payload: dict[str, Any] | None = None,
        include_org_header: bool = True,
        request_id: str | None = None,
    ) -> Any:
        url = f"{self.base_url}{path}"
        data: bytes | None = None
        headers: dict[str, str] = {"Accept": "application/json"}
        if self.api_key:
            headers["Authorization"] = f"Bearer {self.api_key}"
        if include_org_header:
            headers["X-Org-ID"] = self.org_id
        if request_id:
            headers["X-Request-ID"] = request_id
        if payload is not None:
            data = json.dumps(payload).encode("utf-8")
            headers["Content-Type"] = "application/json"

        raw = ""
        for attempt in range(self.max_retries + 1):
            req = urllib.request.Request(url, data=data, headers=headers, method=method)
            try:
                with urllib.request.urlopen(req, timeout=self.timeout_sec) as resp:
                    self.last_request_id = (
                        resp.headers.get("X-Request-ID") if resp.headers is not None else None
                    )
                    raw = resp.read().decode("utf-8")
                break
            except urllib.error.HTTPError as exc:
                if exc.headers is not None:
                    err_request_id = exc.headers.get("X-Request-ID")
                    if err_request_id is not None:
                        self.last_request_id = err_request_id
                err_body = exc.read().decode("utf-8", errors="replace")
                try:
                    parsed = json.loads(err_body)
                    msg = (
                        str(parsed.get("error", err_body))
                        if isinstance(parsed, dict)
                        else err_body
                    )
                except json.JSONDecodeError:
                    msg = err_body

                if not _is_transient_http_status(exc.code) or attempt >= self.max_retries:
                    raise ControlPlaneError(exc.code, msg) from exc

                retry_after = _parse_retry_after(exc)
                delay = (
                    retry_after
                    if retry_after is not None
                    else self.backoff_base_sec * (2**attempt)
                )
                if delay > 0:
                    time.sleep(delay)
            except urllib.error.URLError:
                if attempt >= self.max_retries:
                    raise
                delay = self.backoff_base_sec * (2**attempt)
                if delay > 0:
                    time.sleep(delay)

        if not raw:
            return {}
        decoded = json.loads(raw)
        if not isinstance(decoded, (dict, list)):
            raise TypeError(
                f"Expected JSON object or array response from {path}, got {type(decoded).__name__}"
            )
        return decoded

    def _request_obj(
        self,
        method: str,
        path: str,
        *,
        payload: dict[str, Any] | None = None,
        include_org_header: bool = True,
        request_id: str | None = None,
    ) -> dict[str, Any]:
        resp = self._request(
            method,
            path,
            payload=payload,
            include_org_header=include_org_header,
            request_id=request_id,
        )
        if not isinstance(resp, dict):
            raise TypeError(f"Expected JSON object response from {path}")
        return resp

    def healthz(self) -> dict[str, Any]:
        """Check control plane liveness via GET /healthz."""
        return self._request_obj("GET", "/healthz", include_org_header=False)

    def readyz(self) -> dict[str, Any]:
        """Check control plane readiness via GET /readyz."""
        return self._request_obj("GET", "/readyz", include_org_header=False)

    def submit_job(
        self,
        job_id: str,
        gpu: str,
        target_steps: int,
        max_preemptions: int,
        *,
        workload: str = "training",
        params: dict[str, Any] | None = None,
    ) -> dict[str, Any]:
        """Submit a new job lease to the control plane.

        workload is "training" (default LoRA fine-tune) or
        "batch_inference" (target_steps is the record count). params is an
        optional workload-specific JSON object.
        """
        payload: dict[str, Any] = {
            "job_id": job_id,
            "org_id": self.org_id,
            "gpu": gpu,
            "target_steps": target_steps,
            "max_preemptions": max_preemptions,
        }
        if workload != "training":
            payload["workload"] = workload
        if params:
            payload["params"] = params
        return self._request_obj(
            "POST",
            "/v1/jobs",
            payload=payload,
            include_org_header=False,
        )

    def assign_worker(self, job_id: str, worker_node_id: str) -> dict[str, Any]:
        """Assign a worker node to a queued or migrating job."""
        return self._request_obj(
            "POST",
            f"/v1/jobs/{job_id}/assign",
            payload={"worker_node_id": worker_node_id},
        )

    def auto_assign_worker(self, job_id: str) -> dict[str, Any]:
        """Ask the control plane to place a queued/migrating job on the best node."""
        return self._request_obj(
            "POST",
            f"/v1/jobs/{job_id}/assign",
            payload={"worker_node_id": ""},
        )

    def list_jobs(
        self,
        *,
        status: str | None = None,
        limit: int | None = None,
    ) -> list[dict[str, Any]]:
        """List job leases visible to this org via GET /v1/jobs."""
        query: list[str] = []
        if status:
            query.append(f"status={status}")
        if limit is not None:
            query.append(f"limit={limit}")
        path = "/v1/jobs" + (f"?{'&'.join(query)}" if query else "")
        resp = self._request("GET", path)
        if not isinstance(resp, list):
            raise TypeError(f"Expected JSON array from {path}, got {type(resp).__name__}")
        return resp

    def heartbeat(
        self,
        job_id: str,
        worker_node_id: str,
        telemetry: dict[str, Any] | None = None,
    ) -> dict[str, Any]:
        """Report a worker heartbeat for an active job lease."""
        payload: dict[str, Any] = {"worker_node_id": worker_node_id}
        if telemetry is not None:
            payload["telemetry"] = telemetry
        return self._request_obj(
            "POST",
            f"/v1/jobs/{job_id}/heartbeat",
            payload=payload,
        )

    def notify_sigterm(self, job_id: str) -> dict[str, Any]:
        """Notify the control plane that the active worker received SIGTERM."""
        return self._request_obj("POST", f"/v1/jobs/{job_id}/sigterm")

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
        """Commit a flushed checkpoint reference for a job."""
        flushed_at = datetime.now(UTC).isoformat().replace("+00:00", "Z")
        return self._request_obj(
            "POST",
            f"/v1/jobs/{job_id}/checkpoint",
            payload={
                "step": step,
                "epoch": epoch,
                "loss": loss,
                "safetensors_uri": safetensors_uri,
                "manifest_uri": manifest_uri,
                "flushed_at": flushed_at,
                "flush_latency_ms": int(round(flush_latency_ms)),
            },
        )

    def get_job(self, job_id: str) -> dict[str, Any]:
        """Fetch current lease state for a job."""
        return self._request_obj("GET", f"/v1/jobs/{job_id}")

    def schedule(
        self,
        *,
        min_vram_gb: int,
        gpu_count: int,
        active_hours: float,
        fee_fraction: float = 0.12,
        exclude_gpus: list[str] | None = None,
    ) -> dict[str, Any]:
        """Select the best eligible spot GPU pool via POST /v1/schedule."""
        payload: dict[str, Any] = {
            "min_vram_gb": min_vram_gb,
            "gpu_count": gpu_count,
            "active_hours": active_hours,
            "fee_fraction": fee_fraction,
        }
        if exclude_gpus is not None:
            payload["exclude_gpus"] = exclude_gpus
        return self._request_obj(
            "POST",
            "/v1/schedule",
            payload=payload,
            include_org_header=False,
        )

    def register_node(
        self,
        node_id: str,
        gpus: list[dict[str, Any]],
        *,
        org_id: str | None = None,
        labels: dict[str, str] | None = None,
    ) -> dict[str, Any]:
        """Register or refresh this node's advertised GPU inventory via POST /v1/nodes."""
        payload: dict[str, Any] = {"node_id": node_id, "gpus": gpus}
        if org_id is not None:
            payload["org_id"] = org_id
        if labels is not None:
            payload["labels"] = labels
        return self._request_obj("POST", "/v1/nodes", payload=payload)

    def heartbeat_node(self, node_id: str) -> dict[str, Any]:
        """Refresh a registered node's liveness via POST /v1/nodes/{id}/heartbeat."""
        return self._request_obj("POST", f"/v1/nodes/{node_id}/heartbeat")

    def list_nodes(self) -> list[dict[str, Any]]:
        """List fleet nodes visible to this org via GET /v1/nodes."""
        resp = self._request("GET", "/v1/nodes")
        if not isinstance(resp, list):
            raise TypeError(f"Expected JSON array from /v1/nodes, got {type(resp).__name__}")
        return resp

    def barrier(
        self,
        job_id: str,
        *,
        world_size: int,
        rank: int,
        step: int,
    ) -> dict[str, Any]:
        """Coordinate a distributed ring-barrier step via POST /v1/jobs/{id}/barrier."""
        return self._request_obj(
            "POST",
            f"/v1/jobs/{job_id}/barrier",
            payload={
                "world_size": world_size,
                "rank": rank,
                "step": step,
            },
        )
