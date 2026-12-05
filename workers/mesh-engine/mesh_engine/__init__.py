"""MeshInspect analysis engine.

Loads meshes with trimesh and runs the diagnostic analyzers against them.
The worker daemon (main.py) claims jobs from postgres; the analyzers in
this package are pure functions over a trimesh mesh.
"""

__version__ = "0.1.0"