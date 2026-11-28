#!/bin/sh
set -eu

export CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off
exec go build -trimpath -buildvcs=false \
    -ldflags="-X github.com/defos-ai/commander-browser-agent.Version=${VERSION:-}" \
    -o "${1:-/out/commander-browser-agent}" ./cmd
