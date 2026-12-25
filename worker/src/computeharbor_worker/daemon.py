from __future__ import annotations

import argparse
import contextlib
import os
import signal
import sys
import threading
import time
from collections.abc import Callable
from pathlib import Path
from typing import Any

from computeharbor_worker.batch_inference import (
    BatchCursorManifest,
    BatchInferenceRunner,
    _load_prompts,
)
from computeharbor_worker.client import ControlPlaneClient, ControlPlaneError
from computeharbor_worker.gpu_probe import GpuTelemetryProbe
from computeharbor_worker.models import LoRAConfig
from computeharbor_worker.preemption import MetadataPreemptionWatcher, MetadataProvider
from computeharbor_worker.storage import CheckpointStore, LocalMirrorObjectStore
from computeharbor_worker.trainer import LoRATrainer, RunResult


def _node_heartbeat_loop(
    client: ControlPlaneClient,
    node_id: str,
    interval_sec: float,
    stop_event: threading.Event,
) -> None:
    """Refresh node liveness until stop_event is signaled."""
    while not stop_event.wait(interval_sec):
        try:
            client.heartbeat_node(node_id)
        except (ControlPlaneError, OSError):
            if stop_event.is_set():
                return


def _start_node_registration(
    client: ControlPlaneClient,
    worker_node_id: str,
    node_gpus: list[dict[str, Any]],
    *,
    node_labels: dict[str, str] | None,
    node_shared: bool,
    node_heartbeat_sec: float,
) -> tuple[threading.Event, threading.Thread | None]:
    """Register node inventory and start its liveness heartbeat thread."""
    node_stop = threading.Event()
    node_org = "" if node_shared else client.org_id
    try:
        client.register_node(
            worker_node_id,
            node_gpus,
            org_id=node_org or None,
            labels=node_labels,
        )
    except (ControlPlaneError, OSError) as exc:
        print(
            f"computeharbor-worker: node registration failed: {exc}",
            file=sys.stderr,
        )
        return node_stop, None
    node_thread = threading.Thread(
        target=_node_heartbeat_loop,
        args=(client, worker_node_id, node_heartbeat_sec, node_stop),
        name=f"node-hb-{worker_node_id}",
        daemon=True,
    )
    node_thread.start()
    return node_stop, node_thread


def _heartbeat_loop(
    client: ControlPlaneClient,
    job_id: str,
    worker_node_id: str,
    interval_sec: float,
    stop_event: threading.Event,
    telemetry_fn: Callable[[], dict[str, Any] | None] | None = None,
) -> None:
    """Send periodic worker heartbeats until stop_event is signaled."""
    while not stop_event.wait(interval_sec):
        try:
            telemetry = telemetry_fn() if telemetry_fn is not None else None
            client.heartbeat(job_id, worker_node_id, telemetry=telemetry)
        except (ControlPlaneError, OSError):
            if stop_event.is_set():
                return


def run_worker_daemon(
    *,
    client: ControlPlaneClient,
    job_id: str,
    worker_node_id: str,
    checkpoint_dir: Path | str,
    target_steps: int,
    heartbeat_interval_sec: float = 0.5,
    step_delay_sec: float = 0.0,
    ready_file: Path | None = None,
    remote_store: CheckpointStore | None = None,
    config: LoRAConfig | None = None,
    metadata_provider: MetadataProvider | None = None,
    metadata_url: str | None = None,
    metadata_poll_sec: float = 0.5,
    max_checkpoints: int = 5,
    api_key: str | None = None,
    gpu_telemetry: bool = False,
    node_gpus: list[dict[str, Any]] | None = None,
    node_labels: dict[str, str] | None = None,
    node_shared: bool = False,
    node_heartbeat_sec: float = 15.0,
    skip_assign: bool = False,
) -> RunResult:
    """Assign this worker to a job, stream heartbeats, train, and commit checkpoints."""
    if api_key is not None:
        client.api_key = api_key
    ckpt_dir = Path(checkpoint_dir)

    node_stop = threading.Event()
    node_thread: threading.Thread | None = None
    if node_gpus:
        node_stop, node_thread = _start_node_registration(
            client,
            worker_node_id,
            node_gpus,
            node_labels=node_labels,
            node_shared=node_shared,
            node_heartbeat_sec=node_heartbeat_sec,
        )

    if not skip_assign:
        client.assign_worker(job_id, worker_node_id)

    trainer = LoRATrainer(
        job_id=job_id,
        config=config or LoRAConfig(),
        checkpoint_dir=ckpt_dir,
        remote_store=remote_store,
        max_checkpoints=max_checkpoints,
    )

    gpu_probe = GpuTelemetryProbe() if gpu_telemetry else None

    def _telemetry() -> dict[str, Any]:
        snap = trainer.telemetry_snapshot()
        if gpu_probe is not None:
            gpu = gpu_probe.query()
            if gpu is not None:
                snap.update(gpu)
        return snap

    stop_event = threading.Event()
    hb_thread = threading.Thread(
        target=_heartbeat_loop,
        args=(client, job_id, worker_node_id, heartbeat_interval_sec, stop_event, _telemetry),
        name=f"heartbeat-{job_id}-{worker_node_id}",
        daemon=True,
    )
    hb_thread.start()

    watcher: MetadataPreemptionWatcher | None = None
    if metadata_provider is not None:
        watcher = MetadataPreemptionWatcher(
            provider=metadata_provider,
            metadata_url=metadata_url,
            poll_interval_sec=metadata_poll_sec,
            on_preempt=lambda: os.kill(os.getpid(), signal.SIGTERM),
        )
        watcher.start()

    try:
        result = trainer.train(
            target_steps=target_steps,
            step_delay_sec=step_delay_sec,
            ready_file=ready_file,
        )
    finally:
        if watcher is not None:
            watcher.stop()
        stop_event.set()
        node_stop.set()
        hb_thread.join(timeout=max(1.0, heartbeat_interval_sec * 2.0))
        if node_thread is not None:
            node_thread.join(timeout=max(1.0, node_heartbeat_sec * 2.0))

    if result.summary.preempted:
        client.notify_sigterm(job_id)

    safetensors_name = str(result.summary.checkpoint_metadata.get("safetensors_filename", ""))
    epoch = (
        result.manifest.epoch
        if result.manifest is not None
        else result.summary.completed_step // 10
    )
    loss = result.summary.loss_history[-1] if result.summary.loss_history else 0.0
    client.commit_checkpoint(
        job_id=job_id,
        step=result.summary.completed_step,
        epoch=epoch,
        loss=loss,
        safetensors_uri=f"file://{ckpt_dir / safetensors_name}",
        manifest_uri=f"file://{ckpt_dir / 'latest.json'}",
        flush_latency_ms=int(round(result.summary.flush_duration_ms)),
    )
    return result


def _inference_params(params: dict[str, Any] | None) -> dict[str, Any]:
    """Extract batch_inference params with worker-side defaults."""
    p = params or {}
    return {
        "prompts_file": str(p.get("prompts_file") or ""),
        "batch_size": int(p.get("batch_size") or 8),
        "seed": int(p.get("seed") or 42),
        "record_delay_sec": float(p.get("record_delay_sec") or 0.0),
        "checkpoint_interval_records": int(p.get("checkpoint_interval_records") or 100),
        "spot_hourly_usd": float(p.get("spot_hourly_usd") or 0.24),
    }


def run_batch_inference_daemon(
    *,
    client: ControlPlaneClient,
    job_id: str,
    worker_node_id: str,
    checkpoint_dir: Path | str,
    target_records: int,
    workload_params: dict[str, Any] | None = None,
    heartbeat_interval_sec: float = 0.5,
    ready_file: Path | None = None,
    api_key: str | None = None,
    gpu_telemetry: bool = False,
    node_gpus: list[dict[str, Any]] | None = None,
    node_labels: dict[str, str] | None = None,
    node_shared: bool = False,
    node_heartbeat_sec: float = 15.0,
    metadata_provider: MetadataProvider | None = None,
    metadata_url: str | None = None,
    metadata_poll_sec: float = 0.5,
    skip_assign: bool = False,
) -> BatchCursorManifest:
    """Run a batch_inference job lease end-to-end.

    target_records is the job's target_steps: the number of inference
    records to produce. Progress is reported via heartbeats (step =
    records processed) and periodic checkpoint commits; the runner's own
    cursor manifest provides crash/preemption resume within the same
    checkpoint_dir.
    """
    if api_key is not None:
        client.api_key = api_key
    if target_records <= 0:
        raise ValueError(f"target_records must be positive, got {target_records}")
    params = _inference_params(workload_params)
    ckpt_dir = Path(checkpoint_dir)

    node_stop = threading.Event()
    node_thread: threading.Thread | None = None
    if node_gpus:
        node_stop, node_thread = _start_node_registration(
            client,
            worker_node_id,
            node_gpus,
            node_labels=node_labels,
            node_shared=node_shared,
            node_heartbeat_sec=node_heartbeat_sec,
        )

    if not skip_assign:
        client.assign_worker(job_id, worker_node_id)

    if params["prompts_file"]:
        prompts = _load_prompts(params["prompts_file"], 0)
        if len(prompts) != target_records:
            raise ValueError(
                f"prompts file has {len(prompts)} records but job target is {target_records}"
            )
    else:
        prompts = [f"prompt-{i:04d}" for i in range(target_records)]

    runner = BatchInferenceRunner(
        job_id=job_id,
        checkpoint_dir=ckpt_dir,
        seed=params["seed"],
        batch_size=params["batch_size"],
        spot_hourly_usd=params["spot_hourly_usd"],
    )

    progress = {"step": 0, "elapsed_sec": 0.0, "run_start": 0.0}
    commit_lock = threading.Lock()
    committed_step = 0
    interval = max(1, params["checkpoint_interval_records"])

    def _on_progress(processed: int) -> None:
        nonlocal committed_step
        progress["step"] = processed
        if processed >= target_records:
            return
        if processed - committed_step < interval:
            return
        with commit_lock:
            if processed - committed_step < interval:
                return
            committed_step = processed
        with contextlib.suppress(ControlPlaneError, OSError):
            client.commit_checkpoint(
                job_id=job_id,
                step=processed,
                epoch=0,
                loss=0.0,
                safetensors_uri=f"file://{ckpt_dir / 'output.jsonl'}",
                manifest_uri=f"file://{ckpt_dir / 'batch_cursor.manifest.json'}",
                flush_latency_ms=0,
            )

    gpu_probe = GpuTelemetryProbe() if gpu_telemetry else None

    def _telemetry() -> dict[str, Any]:
        step = progress["step"]
        elapsed = (
            time.perf_counter() - progress["run_start"]
            if progress["run_start"]
            else progress["elapsed_sec"]
        )
        snap: dict[str, Any] = {"step": step, "train_elapsed_sec": elapsed}
        if step > 0 and elapsed > 0:
            snap["step_time_ms"] = round(elapsed * 1000.0 / step, 3)
        if gpu_probe is not None:
            gpu = gpu_probe.query()
            if gpu is not None:
                snap.update(gpu)
        return snap

    stop_event = threading.Event()
    hb_thread = threading.Thread(
        target=_heartbeat_loop,
        args=(client, job_id, worker_node_id, heartbeat_interval_sec, stop_event, _telemetry),
        name=f"heartbeat-{job_id}-{worker_node_id}",
        daemon=True,
    )
    hb_thread.start()

    watcher: MetadataPreemptionWatcher | None = None
    if metadata_provider is not None:
        watcher = MetadataPreemptionWatcher(
            provider=metadata_provider,
            metadata_url=metadata_url,
            poll_interval_sec=metadata_poll_sec,
            on_preempt=lambda: os.kill(os.getpid(), signal.SIGTERM),
        )
        watcher.start()

    run_start = time.perf_counter()
    progress["run_start"] = run_start
    try:
        manifest = runner.run(
            prompts,
            record_delay_sec=params["record_delay_sec"],
            ready_file=ready_file,
            on_progress=_on_progress,
        )
        progress["elapsed_sec"] = (time.perf_counter() - run_start)
    finally:
        progress["elapsed_sec"] = max(progress["elapsed_sec"], time.perf_counter() - run_start)
        if watcher is not None:
            watcher.stop()
        stop_event.set()
        node_stop.set()
        hb_thread.join(timeout=max(1.0, heartbeat_interval_sec * 2.0))
        if node_thread is not None:
            node_thread.join(timeout=max(1.0, node_heartbeat_sec * 2.0))

    if manifest.preempted:
        client.notify_sigterm(job_id)
        # The lease is now CHECKPOINTING; commit cursor progress so it
        # transitions to MIGRATING for resume. Without this the job wedges
        # in CHECKPOINTING (the lease reaper only handles RUNNING).
        with contextlib.suppress(ControlPlaneError, OSError):
            client.commit_checkpoint(
                job_id=job_id,
                step=manifest.processed_count,
                epoch=0,
                loss=0.0,
                safetensors_uri=f"file://{ckpt_dir / 'output.jsonl'}",
                manifest_uri=f"file://{ckpt_dir / 'batch_cursor.manifest.json'}",
                flush_latency_ms=int(round(manifest.flush_duration_ms)),
            )
        return manifest

    client.commit_checkpoint(
        job_id=job_id,
        step=target_records,
        epoch=0,
        loss=0.0,
        safetensors_uri=f"file://{ckpt_dir / 'output.jsonl'}",
        manifest_uri=f"file://{ckpt_dir / 'batch_cursor.manifest.json'}",
        flush_latency_ms=int(round(manifest.flush_duration_ms)),
    )
    return manifest


def _gpu_capacity(node_gpus: list[dict[str, Any]]) -> dict[str, int]:
    """Map advertised GPU type -> unit count for pool capacity checks."""
    capacity: dict[str, int] = {}
    for entry in node_gpus:
        gpu = str(entry.get("gpu", ""))
        count = int(entry.get("count", 0))
        if gpu and count > 0:
            capacity[gpu] = capacity.get(gpu, 0) + count
    return capacity


def run_worker_pool(
    *,
    client: ControlPlaneClient,
    worker_node_id: str,
    checkpoint_dir: Path | str,
    node_gpus: list[dict[str, Any]],
    node_labels: dict[str, str] | None = None,
    node_shared: bool = False,
    node_heartbeat_sec: float = 15.0,
    poll_interval_sec: float = 5.0,
    heartbeat_interval_sec: float = 0.5,
    step_delay_sec: float = 0.0,
    remote_store: CheckpointStore | None = None,
    config: LoRAConfig | None = None,
    gpu_telemetry: bool = False,
    max_checkpoints: int = 5,
    api_key: str | None = None,
    stop_event: threading.Event | None = None,
) -> None:
    """Register this node, then claim and run jobs until stopped.

    Each poll cycle asks the control plane to auto-assign QUEUED/MIGRATING
    jobs it could host (cost-aware placement decides the winner), then adopts
    any RUNNING job assigned to this node that it isn't already executing.
    """
    if api_key is not None:
        client.api_key = api_key
    stop = stop_event if stop_event is not None else threading.Event()
    capacity = _gpu_capacity(node_gpus)
    ckpt_root = Path(checkpoint_dir)

    node_stop, _node_thread = _start_node_registration(
        client,
        worker_node_id,
        node_gpus,
        node_labels=node_labels,
        node_shared=node_shared,
        node_heartbeat_sec=node_heartbeat_sec,
    )

    state_lock = threading.Lock()
    running: dict[str, str] = {}  # job_id -> gpu type
    in_use: dict[str, int] = {}

    def _release(job_id: str, gpu: str) -> None:
        with state_lock:
            running.pop(job_id, None)
            remaining = in_use.get(gpu, 0) - 1
            if remaining > 0:
                in_use[gpu] = remaining
            else:
                in_use.pop(gpu, None)

    def _launch(job: dict[str, Any]) -> None:
        job_id = str(job.get("job_id", ""))
        gpu = str(job.get("gpu", ""))
        if not job_id or gpu not in capacity:
            return
        with state_lock:
            if job_id in running or in_use.get(gpu, 0) >= capacity[gpu]:
                return
            running[job_id] = gpu
            in_use[gpu] = in_use.get(gpu, 0) + 1

        def _run() -> None:
            try:
                workload = str(job.get("workload") or "training")
                params = job.get("params") if isinstance(job.get("params"), dict) else {}
                if workload == "batch_inference":
                    run_batch_inference_daemon(
                        client=client,
                        job_id=job_id,
                        worker_node_id=worker_node_id,
                        checkpoint_dir=ckpt_root / job_id,
                        target_records=int(job.get("target_steps") or 30),
                        workload_params=params,
                        heartbeat_interval_sec=heartbeat_interval_sec,
                        gpu_telemetry=gpu_telemetry,
                        node_gpus=node_gpus,
                        node_labels=node_labels,
                        node_shared=node_shared,
                        node_heartbeat_sec=node_heartbeat_sec,
                        skip_assign=True,
                    )
                    return
                target = int(job.get("target_steps") or 30)
                run_worker_daemon(
                    client=client,
                    job_id=job_id,
                    worker_node_id=worker_node_id,
                    checkpoint_dir=ckpt_root / job_id,
                    target_steps=target,
                    heartbeat_interval_sec=heartbeat_interval_sec,
                    step_delay_sec=step_delay_sec,
                    remote_store=remote_store,
                    config=config,
                    max_checkpoints=max_checkpoints,
                    gpu_telemetry=gpu_telemetry,
                    skip_assign=True,
                )
            except (ControlPlaneError, OSError) as exc:
                print(
                    f"computeharbor-worker: job {job_id} failed: {exc}",
                    file=sys.stderr,
                )
            except Exception as exc:  # keep the pool alive on job errors
                print(
                    f"computeharbor-worker: job {job_id} crashed: {exc}",
                    file=sys.stderr,
                )
            finally:
                _release(job_id, gpu)

        threading.Thread(
            target=_run,
            name=f"pool-job-{job_id}",
            daemon=True,
        ).start()

    def _scan() -> None:
        for status in ("QUEUED", "MIGRATING"):
            try:
                pending = client.list_jobs(status=status)
            except (ControlPlaneError, OSError, TypeError) as exc:
                print(
                    f"computeharbor-worker: list_jobs({status}) failed: {exc}",
                    file=sys.stderr,
                )
                continue
            for job in pending:
                job_id = str(job.get("job_id", ""))
                if not job_id or str(job.get("gpu", "")) not in capacity:
                    continue
                with contextlib.suppress(ControlPlaneError, OSError):
                    client.auto_assign_worker(job_id)
        try:
            active = client.list_jobs(status="RUNNING")
        except (ControlPlaneError, OSError, TypeError) as exc:
            print(
                f"computeharbor-worker: list_jobs(RUNNING) failed: {exc}",
                file=sys.stderr,
            )
            return
        for job in active:
            if str(job.get("worker_node_id", "")) == worker_node_id:
                _launch(job)

    try:
        while not stop.is_set():
            _scan()
            stop.wait(poll_interval_sec)
    finally:
        node_stop.set()


def _parse_node_gpus(spec: str) -> list[dict[str, Any]]:
    """Parse 'gpu:count,gpu:count' into register_node GPU entries."""
    gpus: list[dict[str, Any]] = []
    for part in spec.split(","):
        part = part.strip()
        if not part:
            continue
        gpu, sep, count_str = part.rpartition(":")
        if not sep or not gpu.strip() or not count_str.strip().isdigit():
            raise ValueError(
                f"invalid --node-gpus entry {part!r}: expected 'gpu_type:count'"
            )
        gpus.append({"gpu": gpu.strip(), "count": int(count_str.strip())})
    if not gpus:
        raise ValueError("--node-gpus produced no GPU entries")
    return gpus


def _parse_node_labels(spec: str) -> dict[str, str]:
    """Parse 'key=value,key=value' into a labels dict for node registration."""
    labels: dict[str, str] = {}
    for part in spec.split(","):
        part = part.strip()
        if not part:
            continue
        key, sep, value = part.partition("=")
        if not sep or not key.strip() or not value.strip():
            raise ValueError(f"invalid --node-labels entry {part!r}: expected 'key=value'")
        labels[key.strip()] = value.strip()
    return labels


def main(argv: list[str] | None = None) -> int:
    """CLI entrypoint for running the ComputeHarbor spot worker daemon."""
    parser = argparse.ArgumentParser(description="ComputeHarbor Spot LoRA Worker Daemon")
    parser.add_argument("--control-plane-url", required=True)
    parser.add_argument("--org-id", required=True)
    parser.add_argument("--job-id", default="")
    parser.add_argument(
        "--pool",
        action="store_true",
        default=os.environ.get("COMPUTEHARBOR_POOL") == "1",
        help=(
            "Run as a persistent worker pool: register --node-gpus, then claim "
            "and execute jobs the control plane auto-assigns to this node"
        ),
    )
    parser.add_argument(
        "--pool-poll-sec",
        type=float,
        default=5.0,
        help="Seconds between pool queue scans (default 5s)",
    )
    parser.add_argument("--worker-node-id", required=True)
    parser.add_argument("--checkpoint-dir", required=True)
    parser.add_argument(
        "--target-steps",
        type=int,
        default=30,
        help="Training steps, or inference record count when --workload=batch_inference",
    )
    parser.add_argument(
        "--workload",
        choices=["training", "batch_inference"],
        default="training",
        help="Job workload kind for single-job mode (pool mode reads it from the lease)",
    )
    parser.add_argument("--prompts-file", default="")
    parser.add_argument("--batch-size", type=int, default=8)
    parser.add_argument("--seed", type=int, default=42)
    parser.add_argument("--record-delay-sec", type=float, default=0.0)
    parser.add_argument("--checkpoint-interval-records", type=int, default=100)
    parser.add_argument("--spot-hourly-usd", type=float, default=0.24)
    parser.add_argument("--heartbeat-interval-sec", type=float, default=0.5)
    parser.add_argument("--step-delay-sec", type=float, default=0.0)
    parser.add_argument("--ready-file", default="")
    parser.add_argument("--summary-out", default="")
    parser.add_argument("--remote-store-dir", default="")
    parser.add_argument("--metadata-provider", choices=["gcp", "aws"], default=None)
    parser.add_argument("--metadata-url", default=None)
    parser.add_argument("--metadata-poll-sec", type=float, default=0.5)
    parser.add_argument("--max-checkpoints", type=int, default=5)
    parser.add_argument("--api-key", default=None)
    parser.add_argument(
        "--gpu-telemetry",
        action="store_true",
        default=os.environ.get("COMPUTEHARBOR_GPU_TELEMETRY") == "1",
        help="Report GPU utilization/memory metrics via nvidia-smi in heartbeats",
    )
    parser.add_argument(
        "--node-gpus",
        default=os.environ.get("COMPUTEHARBOR_NODE_GPUS", ""),
        help="Advertise node GPU inventory as 'gpu_type:count,...' (e.g. nvidia-a100-80gb:2)",
    )
    parser.add_argument(
        "--node-labels",
        default=os.environ.get("COMPUTEHARBOR_NODE_LABELS", ""),
        help=(
            "Node pool labels as 'key=value,...' "
            "(e.g. provider=aws,region=us-east-1) for per-pool telemetry attribution"
        ),
    )
    parser.add_argument(
        "--shared-node",
        action="store_true",
        default=os.environ.get("COMPUTEHARBOR_SHARED_NODE") == "1",
        help="Register the node as shared fleet capacity instead of org-owned",
    )
    parser.add_argument(
        "--node-heartbeat-sec",
        type=float,
        default=15.0,
        help="Interval for node liveness heartbeats (default 15s; control plane TTL is 90s)",
    )
    args = parser.parse_args(argv)

    remote_store: CheckpointStore | None = (
        LocalMirrorObjectStore(Path(args.remote_store_dir)) if args.remote_store_dir else None
    )
    client = ControlPlaneClient(
        base_url=args.control_plane_url,
        org_id=args.org_id,
        api_key=args.api_key,
    )
    ready_path = Path(args.ready_file) if args.ready_file else None
    try:
        node_gpus = _parse_node_gpus(args.node_gpus) if args.node_gpus else None
        node_labels = _parse_node_labels(args.node_labels) if args.node_labels else None
    except ValueError as exc:
        parser.error(str(exc))

    if args.pool:
        if not node_gpus:
            parser.error("--pool requires --node-gpus (or COMPUTEHARBOR_NODE_GPUS)")
        stop_event = threading.Event()

        def _handle_signal(signum: int, _frame: Any) -> None:
            print(
                f"computeharbor-worker: received signal {signum}, draining pool",
                file=sys.stderr,
            )
            stop_event.set()

        signal.signal(signal.SIGINT, _handle_signal)
        signal.signal(signal.SIGTERM, _handle_signal)
        with contextlib.suppress(KeyboardInterrupt):
            run_worker_pool(
                client=client,
                worker_node_id=args.worker_node_id,
                checkpoint_dir=Path(args.checkpoint_dir),
                node_gpus=node_gpus,
                node_labels=node_labels,
                node_shared=args.shared_node,
                node_heartbeat_sec=args.node_heartbeat_sec,
                poll_interval_sec=args.pool_poll_sec,
                heartbeat_interval_sec=args.heartbeat_interval_sec,
                step_delay_sec=args.step_delay_sec,
                remote_store=remote_store,
                max_checkpoints=args.max_checkpoints,
                gpu_telemetry=args.gpu_telemetry,
                api_key=args.api_key,
                stop_event=stop_event,
            )
        return 0

    if not args.job_id:
        parser.error("--job-id is required unless --pool is set")

    if args.workload == "batch_inference":
        manifest = run_batch_inference_daemon(
            client=client,
            job_id=args.job_id,
            worker_node_id=args.worker_node_id,
            checkpoint_dir=Path(args.checkpoint_dir),
            target_records=args.target_steps,
            workload_params={
                "prompts_file": args.prompts_file,
                "batch_size": args.batch_size,
                "seed": args.seed,
                "record_delay_sec": args.record_delay_sec,
                "checkpoint_interval_records": args.checkpoint_interval_records,
                "spot_hourly_usd": args.spot_hourly_usd,
            },
            heartbeat_interval_sec=args.heartbeat_interval_sec,
            ready_file=ready_path,
            metadata_provider=args.metadata_provider,
            metadata_url=args.metadata_url,
            metadata_poll_sec=args.metadata_poll_sec,
            gpu_telemetry=args.gpu_telemetry,
            node_gpus=node_gpus,
            node_labels=node_labels,
            node_shared=args.shared_node,
            node_heartbeat_sec=args.node_heartbeat_sec,
        )
        output_json = manifest.model_dump_json(indent=2)
        if args.summary_out:
            Path(args.summary_out).write_text(output_json, encoding="utf-8")
        else:
            sys.stdout.write(output_json + "\n")
        return 0

    result = run_worker_daemon(
        client=client,
        job_id=args.job_id,
        worker_node_id=args.worker_node_id,
        checkpoint_dir=Path(args.checkpoint_dir),
        target_steps=args.target_steps,
        heartbeat_interval_sec=args.heartbeat_interval_sec,
        step_delay_sec=args.step_delay_sec,
        ready_file=ready_path,
        remote_store=remote_store,
        metadata_provider=args.metadata_provider,
        metadata_url=args.metadata_url,
        metadata_poll_sec=args.metadata_poll_sec,
        max_checkpoints=args.max_checkpoints,
        gpu_telemetry=args.gpu_telemetry,
        node_gpus=node_gpus,
        node_labels=node_labels,
        node_shared=args.shared_node,
        node_heartbeat_sec=args.node_heartbeat_sec,
    )
    output_json = result.summary.model_dump_json(indent=2)
    if args.summary_out:
        Path(args.summary_out).write_text(output_json, encoding="utf-8")
    else:
        sys.stdout.write(output_json + "\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
