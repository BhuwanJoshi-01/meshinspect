"""Postgres job queue for the worker daemon.

Jobs are claimed with FOR UPDATE SKIP LOCKED so several worker processes
can share one queue without ever picking up the same job twice.
"""

from __future__ import annotations

from dataclasses import dataclass

import psycopg
from psycopg.types.json import Json

CLAIM_SQL = """
UPDATE analysis_jobs
SET status = 'running',
    worker_id = %(worker_id)s,
    claimed_at = now(),
    started_at = now()
WHERE id = (
    SELECT id
    FROM analysis_jobs
    WHERE status = 'queued'
    ORDER BY created_at
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING id, mesh_id
"""

MESH_SQL = """
SELECT storage_path, filename, format
FROM meshes
WHERE id = %(mesh_id)s
"""


@dataclass(frozen=True)
class ClaimedJob:
    job_id: str
    mesh_id: str


@dataclass(frozen=True)
class StoredMesh:
    storage_path: str
    filename: str
    format: str


CLAIM_COMPARISON_SQL = """
UPDATE comparisons
SET status = 'running',
    worker_id = %(worker_id)s,
    claimed_at = now(),
    started_at = now()
WHERE id = (
    SELECT id
    FROM comparisons
    WHERE status = 'queued'
    ORDER BY created_at
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING id, mesh_a, mesh_b
"""


@dataclass(frozen=True)
class ClaimedComparison:
    comparison_id: str
    mesh_a: str
    mesh_b: str


def claim_comparison(conn: psycopg.Connection, worker_id: str) -> ClaimedComparison | None:
    with conn.transaction():
        row = conn.execute(CLAIM_COMPARISON_SQL, {"worker_id": worker_id}).fetchone()
    if row is None:
        return None
    return ClaimedComparison(
        comparison_id=str(row[0]),
        mesh_a=str(row[1]),
        mesh_b=str(row[2]),
    )


def store_comparison(conn: psycopg.Connection, comparison_id: str, result: dict) -> None:
    with conn.transaction():
        conn.execute(
            """
            UPDATE comparisons
            SET status = 'succeeded', finished_at = now(), result = %(result)s
            WHERE id = %(comparison_id)s
            """,
            {"comparison_id": comparison_id, "result": Json(result)},
        )


def mark_comparison_failed(conn: psycopg.Connection, comparison_id: str, message: str) -> None:
    with conn.transaction():
        conn.execute(
            """
            UPDATE comparisons
            SET status = 'failed', finished_at = now(), error = %(error)s
            WHERE id = %(comparison_id)s
            """,
            {"comparison_id": comparison_id, "error": message[:2000]},
        )


def claim_job(conn: psycopg.Connection, worker_id: str) -> ClaimedJob | None:
    with conn.transaction():
        row = conn.execute(CLAIM_SQL, {"worker_id": worker_id}).fetchone()
    if row is None:
        return None
    return ClaimedJob(job_id=str(row[0]), mesh_id=str(row[1]))


def load_mesh(conn: psycopg.Connection, mesh_id: str) -> StoredMesh | None:
    # Every statement runs inside its own transaction: psycopg3 leaves an
    # implicit transaction open after a bare execute, and a nested
    # transaction() context then never commits.
    with conn.transaction():
        row = conn.execute(MESH_SQL, {"mesh_id": mesh_id}).fetchone()
    if row is None:
        return None
    return StoredMesh(storage_path=str(row[0]), filename=str(row[1]), format=str(row[2]))


def is_cancelled(conn: psycopg.Connection, job_id: str) -> bool:
    with conn.transaction():
        row = conn.execute(
            "SELECT status FROM analysis_jobs WHERE id = %(job_id)s",
            {"job_id": job_id},
        ).fetchone()
    return row is not None and row[0] == "cancelled"


def mark_succeeded(conn: psycopg.Connection, job_id: str) -> None:
    with conn.transaction():
        conn.execute(
            """
            UPDATE analysis_jobs
            SET status = 'succeeded', finished_at = now()
            WHERE id = %(job_id)s
            """,
            {"job_id": job_id},
        )


def mark_failed(conn: psycopg.Connection, job_id: str, message: str) -> None:
    with conn.transaction():
        conn.execute(
            """
            UPDATE analysis_jobs
            SET status = 'failed', finished_at = now(), error = %(error)s
            WHERE id = %(job_id)s
            """,
            {"job_id": job_id, "error": message[:2000]},
        )


def store_analysis(
    conn: psycopg.Connection,
    job_id: str,
    mesh_id: str,
    engine_version: str,
    result_dict: dict,
) -> None:
    with conn.transaction():
        conn.execute(
            """
            INSERT INTO analyses (mesh_id, job_id, engine_version, stats, issues, duration_ms, finished_at)
            VALUES (%(mesh_id)s, %(job_id)s, %(engine_version)s,
                    %(stats)s, %(issues)s, %(duration_ms)s, now())
            """,
            {
                "mesh_id": mesh_id,
                "job_id": job_id,
                "engine_version": engine_version,
                "stats": Json(result_dict["stats"]),
                "issues": Json(result_dict["issues"]),
                "duration_ms": result_dict["durationMs"],
            },
        )