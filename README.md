<div align="center">

# User Service

User profiles and personal data.

[![CI](https://github.com/dz-market/svc-user/actions/workflows/ci.yml/badge.svg)](https://github.com/dz-market/svc-user/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/codecov/c/github/dz-market/svc-user/main)](https://app.codecov.io/gh/dz-market/svc-user)
[![Go version](https://img.shields.io/github/go-mod/go-version/dz-market/svc-user)](go.mod)
[![Release](https://img.shields.io/github/v/release/dz-market/svc-user)](https://github.com/dz-market/svc-user/releases)
[![License](https://img.shields.io/github/license/dz-market/svc-user)](LICENSE)

</div>

## Run

Requires Docker Compose and Task.
Clone [infra](https://github.com/dz-market/infra) alongside this repository and follow its [setup instructions](https://github.com/dz-market/infra#getting-started).

Run from the root of this repository.

```bash
task --dir ../infra up -- auth user
```

## Development

Requires Go. See the [infra README](https://github.com/dz-market/infra#local-development) for local environment and routing setup.

```bash
task --dir ../infra up -- --exclude user
cp .env.example .env # adjust connection settings
go run ./cmd/service
```

Infra applies migrations from the image.
Run `task migrate:up` for new migrations missing from the image.