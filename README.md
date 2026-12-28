# Flux

Next-Generation Incremental Container Engine.

Flux is a language-agnostic container platform focused on
incremental builds, content-addressed storage, intelligent
change detection and minimal application update transfers.

## Core Principles

- Build once, reuse everywhere.
- Immutable content-addressed objects.
- Incremental image versions.
- Dependency-aware build caching.
- Verified incremental distribution.
- Secure container execution.

## Architecture

- CLI: Developer interface.
- Daemon: Core management service.
- Builder: Incremental build orchestration.
- Store: Content-addressed object storage.
- Manifest: Immutable image metadata.
- Runtime: Container lifecycle integration.

## Development

Requirements:
- Go
- Linux
- Git

Build:

    make build

Test:

    make test

Run daemon:

    ./bin/fluxd

Check daemon:

    ./bin/flux ping