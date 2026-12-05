"""Diagnostic analyzers.

Each analyzer takes a loaded trimesh mesh and returns a list of issues in
the shared MeshIssue shape. Analyzers never repair the mesh; they only
report what they find.
"""