# Development Guide for example-go

## Prerequisites

- Go 1.27 or newer
- GNU Make
- Optional: Docker and Docker Compose

## Setup

```bash
make init
```

This downloads the Go module dependencies declared in `go.mod`.

## Build

```bash
make build
```

The binary is written to `bin/example-go`.

## Run

```bash
make run
```

## Test

```bash
make test
```

## Lint and format

```bash
make fmt
make lint
```

`make fmt` formats packages with `go fmt ./...`. `make lint` runs `go vet ./...`,
`gofmt`, and `golangci-lint`. The repository ships a `.pre-commit-config.yaml`
configuration; `make init` installs hooks when `prek` is available.

## Project layout

- `main.go`: executable entry point.
- `cmd/`: Cobra commands and configuration initialization.
- `internal/`: private application packages.
- `docs/`: usage, development, and troubleshooting guides.
