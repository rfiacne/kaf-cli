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

# Build the CLI into dist/ (git-ignored). The recipe used to point at
# ./cmd/ohmygo, left over from the scaffold, a directory that never existed.
build:
  go build -trimpath -o dist/kaf-cli ./cmd/cli

# The GUI (MyGo) is its own Go module under gui/, so the ./... targets above do
# not reach it, and it needs Go 1.27 while the root module names an older one.
# That is why these four are not part of gate; CI runs them in a separate job
# that installs the Go version named by gui/go.mod.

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

# Everything CI runs, in order. Nothing is rewritten except the last step:
# build writes binaries into dist/, which .gitignore keeps out of the repo.
gate: fmt-check vet lint test vuln tidy-check build
