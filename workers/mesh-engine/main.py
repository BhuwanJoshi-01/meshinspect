"""MeshInspect analysis engine entry point.

Modes:
  python main.py           run the worker loop (claim jobs until killed)
  python main.py --once    claim and process at most one job, then exit
  python main.py --check   dependency self-check only

The worker claims queued jobs from postgres with FOR UPDATE SKIP LOCKED,
loads each mesh with trimesh, runs the analyzers and stores the result.
"""

from __future__ import annotations

import argparse
import os
import signal
import sys
import time
import traceback
from collections.abc import Callable
from datetime import UTC, datetime

import psycopg
import trimesh

from mesh_engine import __version__
from mesh_engine.analyzers import compare, complexity, geometry, normals, topology
from mesh_engine.models import AnalysisResult
from mesh_engine.queue import (
    claim_comparison,
    claim_job,
    is_cancelled,
    load_mesh,
    mark_comparison_failed,
    mark_failed,
    mark_succeeded,
    store_analysis,
    store_comparison,
)

DEFAULT_POLL_SECONDS = 2.0
DEFAULT_MAX_TRIANGLES = 5_000_000
DEFAULT_JOB_TIMEOUT_SECONDS = 300.0


class JobTimeout(Exception):
    """Raised by the alarm signal when a job runs too long."""


def _on_alarm(_signum: int, _frame: object) -> None:
    raise JobTimeout("analysis exceeded its time limit")


def analyze_mesh(
    mesh: trimesh.Trimesh,
    max_triangles: int,
    mesh_path: str | None = None,
    mesh_format: str | None = None,
) -> AnalysisResult:
    """Run every analyzer over a mesh and package the result."""
    if len(mesh.faces) > max_triangles:
        raise ValueError(
            f"mesh has {len(mesh.faces):,} faces, above the {max_triangles:,} triangle limit"
        )
    started = time.monotonic()
    raw_mesh = None
    if mesh_path is not None:
        # unprocessed copy for duplicate detection; freed before returning
        raw_mesh = trimesh.load(mesh_path, process=False, force="mesh")
    issues = (
        topology.analyze(mesh)
        + geometry.analyze(mesh, raw_mesh, mesh_format)
        + normals.analyze(mesh)
        + complexity.analyze(mesh)
    )
    del raw_mesh
    stats = complexity.build_stats(mesh)
    return AnalysisResult(
        engine_version=__version__,
        stats=stats,
        issues=issues,
        duration_ms=int((time.monotonic() - started) * 1000),
        finished_at=datetime.now(UTC).isoformat(),
    )


def _safe_mark(
    conn: psycopg.Connection,
    mark: Callable[[psycopg.Connection, str, str], None],
    row_id: str,
    message: str,
) -> None:
    """Mark a row failed without letting a broken mark kill the worker."""
    try:
        mark(conn, row_id, message)
    except Exception:  # noqa: BLE001 - logging the failure is all we can do
        traceback.print_exc()


def process_job(conn: psycopg.Connection, worker_id: str) -> str | None:
    """Claim one job (if any) and run it to completion. Returns the job id."""
    job = claim_job(conn, worker_id)
    if job is None:
        return None

    timeout = float(os.environ.get("MI_JOB_TIMEOUT_SECONDS", DEFAULT_JOB_TIMEOUT_SECONDS))
    try:
        signal.setitimer(signal.ITIMER_REAL, timeout)
        mesh_row = load_mesh(conn, job.mesh_id)
        if mesh_row is None:
            mark_failed(conn, job.job_id, "mesh row disappeared before the worker could load it")
            return job.job_id

        max_triangles = int(os.environ.get("MI_MAX_TRIANGLES", DEFAULT_MAX_TRIANGLES))
        mesh = trimesh.load(mesh_row.storage_path, force="mesh")
        if mesh is None or len(mesh.faces) == 0:
            mark_failed(conn, job.job_id, "file contains no faces")
            return job.job_id

        if is_cancelled(conn, job.job_id):
            return job.job_id

        result = analyze_mesh(mesh, max_triangles, mesh_row.storage_path, mesh_row.format)

        if is_cancelled(conn, job.job_id):
            return job.job_id
        store_analysis(conn, job.job_id, job.mesh_id, __version__, result.to_dict())
        mark_succeeded(conn, job.job_id)
    except JobTimeout as exc:
        _safe_mark(conn, mark_failed, job.job_id, str(exc))
    except Exception as exc:  # noqa: BLE001 - the worker must survive bad meshes
        traceback.print_exc()
        _safe_mark(conn, mark_failed, job.job_id, f"{type(exc).__name__}: {exc}")
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
    return job.job_id


def process_comparison(conn: psycopg.Connection, worker_id: str) -> str | None:
    """Claim one comparison (if any) and run it. Returns its id."""
    comp = claim_comparison(conn, worker_id)
    if comp is None:
        return None

    timeout = float(os.environ.get("MI_JOB_TIMEOUT_SECONDS", DEFAULT_JOB_TIMEOUT_SECONDS))
    try:
        signal.setitimer(signal.ITIMER_REAL, timeout)
        mesh_a_row = load_mesh(conn, comp.mesh_a)
        mesh_b_row = load_mesh(conn, comp.mesh_b)
        if mesh_a_row is None or mesh_b_row is None:
            mark_comparison_failed(conn, comp.comparison_id, "mesh row disappeared")
            return comp.comparison_id

        max_triangles = int(os.environ.get("MI_MAX_TRIANGLES", DEFAULT_MAX_TRIANGLES))
        mesh_a = trimesh.load(mesh_a_row.storage_path, force="mesh")
        mesh_b = trimesh.load(mesh_b_row.storage_path, force="mesh")
        if mesh_a is None or mesh_b is None:
            mark_comparison_failed(conn, comp.comparison_id, "mesh file unreadable")
            return comp.comparison_id

        result = compare.compare(mesh_a, mesh_b)
        store_comparison(conn, comp.comparison_id, result)
    except JobTimeout as exc:
        _safe_mark(conn, mark_comparison_failed, comp.comparison_id, str(exc))
    except Exception as exc:  # noqa: BLE001 - the worker must survive bad meshes
        traceback.print_exc()
        _safe_mark(conn, mark_comparison_failed, comp.comparison_id, f"{type(exc).__name__}: {exc}")
    finally:
        signal.setitimer(signal.ITIMER_REAL, 0)
    return comp.comparison_id


def run_loop(conn: psycopg.Connection, worker_id: str, poll: float) -> None:
    while True:
        job_id = process_job(conn, worker_id)
        comparison_id = process_comparison(conn, worker_id)
        if job_id is None and comparison_id is None:
            time.sleep(poll)


def self_check() -> int:
    import numpy

    print(f"python  {sys.version.split()[0]}")
    print(f"numpy   {numpy.__version__}")
    print(f"trimesh {trimesh.__version__}")

    cube = trimesh.creation.box(extents=(1.0, 1.0, 1.0))
    issues = topology.analyze(cube)
    print(f"check   box is_watertight={cube.is_watertight} body_count={cube.body_count} issues={len(issues)}")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description="MeshInspect analysis engine worker")
    parser.add_argument("--once", action="store_true", help="process at most one job, then exit")
    parser.add_argument("--check", action="store_true", help="run the dependency self-check only")
    args = parser.parse_args()

    if args.check:
        return self_check()

    # job timeouts arrive as SIGALRM in the worker's main thread
    signal.signal(signal.SIGALRM, _on_alarm)

    dsn = os.environ.get("MI_DATABASE_URL")
    if not dsn:
        print("MI_DATABASE_URL is not set; nothing to do", file=sys.stderr)
        return 2

    worker_id = os.environ.get("MI_WORKER_ID", f"worker-{os.getpid()}")
    poll = float(os.environ.get("MI_POLL_SECONDS", DEFAULT_POLL_SECONDS))

    with psycopg.connect(dsn) as conn:
        if args.once:
            job_id = process_job(conn, worker_id)
            comparison_id = process_comparison(conn, worker_id)
            processed = job_id is not None or comparison_id is not None
            print("processed" if processed else "queue empty")
            return 0
        run_loop(conn, worker_id, poll)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())