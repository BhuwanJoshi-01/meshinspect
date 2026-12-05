# MeshInspect analysis engine: Python + pinned analysis dependencies.

FROM ghcr.io/astral-sh/uv:python3.13-bookworm-slim

WORKDIR /app

# Install dependencies first so the layer caches independently of source.
COPY pyproject.toml ./
RUN uv pip install --system --no-cache -r pyproject.toml

COPY . .

RUN useradd --disabled-password --gecos '' --uid 10002 engine \
  && chown -R engine:engine /app
USER engine

CMD ["python", "main.py"]