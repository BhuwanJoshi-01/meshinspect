"""MeshInspect analysis engine entry point.

Milestone 1 ships the skeleton: a self-check that proves the pinned
dependencies load and a stub of the worker loop. Milestone 2 replaces the
stub with the real Postgres claim loop (UPDATE ... FOR UPDATE SKIP LOCKED).

Run the self-check with:

    .venv/bin/python main.py
"""

from __future__ import annotations

import sys


def self_check() -> int:
    """Import the analysis dependencies and print what the engine found."""
    import numpy
    import trimesh

    print(f"python  {sys.version.split()[0]}")
    print(f"numpy   {numpy.__version__}")
    print(f"trimesh {trimesh.__version__}")

    # A closed cube exercises the core trimesh paths the analyzers rely on.
    cube = trimesh.creation.box(extents=(1.0, 1.0, 1.0))
    print(f"check   box is_watertight={cube.is_watertight} body_count={cube.body_count}")
    return 0


def main() -> int:
    self_check()
    # Milestone 2: claim queued analysis jobs and run the analyzers here.
    print("worker loop: not implemented yet (milestone 2)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())