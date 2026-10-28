FROM mcr.microsoft.com/devcontainers/go:2.3-1.27-trixie@sha256:8f1c83128e4bce9d745b1dc0f28f8c027e303d3886e2434966ff135296c41770

RUN curl -sSf https://atlasgo.sh | ATLAS_VERSION=v1.3.0 sh -s -- --community

RUN apt-get update \
    && export DEBIAN_FRONTEND=noninteractive \
    && apt-get install --yes --no-install-recommends fish postgresql-client \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*
