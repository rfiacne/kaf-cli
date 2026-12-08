# Canonical task entrypoint for AI coding agents (ohmygo)

set shell := ["bash", "-euo", "pipefail", "-c"]

default:
  @just --list

# Format in place (gofmt + goimports via golangci-lint v2 formatters).
fmt:
  golangci-lint fmt ./...

# Read-only format check; used by gate and CI.
fmt-check:
  @test -z "$(gofmt -l .)" || { echo "gofmt needed for:"; gofmt -l .; exit 1; }

vet:
  go vet ./...

lint:
  golangci-lint run ./...

test:
  go test -race -shuffle=on ./...

vuln:
  govulncheck ./...

# Fails when go.mod / go.sum are not tidy (go mod tidy -diff needs Go 1.23+).
tidy-check:
  go mod tidy -diff

cover:
  go test -race -covermode=atomic -coverprofile=coverage.out ./...
  go tool cover -func=coverage.out

# Adjust ./cmd/ohmygo to the actual main package path.
build:
  go build -trimpath -o dist/ohmygo ./cmd/ohmygo

# The GUI (MyGo) is its own Go module under gui/, so the ./... targets above do
# not reach it. It needs Go 1.27, which is why these are not part of gate / CI
# (CI installs the Go version named by the root go.mod).

# Run the GUI with live reload.
gui-dev:
  cd gui && go tool mygo dev

# Package the desktop app into gui/build.
gui-build:
  cd gui && go tool mygo build

gui-test:
  cd gui && go test -race -shuffle=on ./...

gui-lint:
  cd gui && go vet ./... && golangci-lint run ./...

# Everything CI runs, in order. Read-only: nothing is rewritten here.
gate: fmt-check vet lint test vuln tidy-check build
