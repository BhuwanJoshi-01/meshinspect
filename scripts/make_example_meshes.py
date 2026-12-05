"""Generate the synthetic test meshes in examples/meshes.

Run from the repository root:

    workers/mesh-engine/.venv/bin/python scripts/make_example_meshes.py

The meshes have known properties (watertight, open, disconnected) so the
engine tests and manual checks can rely on them.
"""

from __future__ import annotations

from pathlib import Path

import numpy as np
import trimesh

OUT_DIR = Path(__file__).resolve().parents[1] / "examples" / "meshes"

CUBE_VERTICES = np.array(
    [
        [0.0, 0.0, 0.0],
        [1.0, 0.0, 0.0],
        [1.0, 1.0, 0.0],
        [0.0, 1.0, 0.0],
        [0.0, 0.0, 1.0],
        [1.0, 0.0, 1.0],
        [1.0, 1.0, 1.0],
        [0.0, 1.0, 1.0],
    ]
)
CUBE_FACES = np.array(
    [
        [0, 2, 1], [0, 3, 2],
        [1, 6, 5], [1, 2, 6],
        [0, 4, 7], [0, 7, 3],
        [2, 7, 6], [2, 3, 7],
        [0, 1, 5], [0, 5, 4],
        [4, 5, 6], [4, 6, 7],
    ]
)


def write(mesh: trimesh.Trimesh, name: str) -> None:
    path = OUT_DIR / name
    mesh.export(path)
    print(f"wrote {path.name}: {len(mesh.faces)} faces, watertight={mesh.is_watertight}")


def main() -> None:
    OUT_DIR.mkdir(parents=True, exist_ok=True)

    write(trimesh.Trimesh(vertices=CUBE_VERTICES, faces=CUBE_FACES, process=False), "closed-cube.stl")
    write(
        trimesh.Trimesh(vertices=CUBE_VERTICES, faces=CUBE_FACES[:10], process=False),
        "open-cube.stl",
    )
    shifted = CUBE_VERTICES + np.array([3.0, 0.0, 0.0])
    write(
        trimesh.Trimesh(
            vertices=np.vstack([CUBE_VERTICES, shifted]),
            faces=np.vstack([CUBE_FACES, CUBE_FACES + len(CUBE_VERTICES)]),
            process=False,
        ),
        "two-cubes.stl",
    )


if __name__ == "__main__":
    main()