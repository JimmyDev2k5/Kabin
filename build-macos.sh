#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
[[ "$(uname -s)" == Darwin ]] || { echo "macOS only" >&2; exit 1; }
# Match the Go deployment target and the bundle's minimum system version.
export CGO_CFLAGS="${CGO_CFLAGS:-} -mmacosx-version-min=13.0"
export CGO_LDFLAGS="${CGO_LDFLAGS:-} -mmacosx-version-min=13.0"
export PATH="$PATH:$(go env GOPATH)/bin"
# Use the checked-in bindings. Regenerate them separately for Go API changes.
if [[ ! -x frontend/node_modules/.bin/vite ]]; then
    (cd frontend && npm ci)
fi
(cd frontend && npm run build)
mkdir -p build/bin
go build -trimpath -ldflags="-s -w" -o build/bin/kabin-browser-host ./cmd/kabin-browser-host
codesign --force --sign - build/bin/kabin-browser-host
codesign --verify --strict build/bin/kabin-browser-host
wails build -tags bundledhost -s -skipbindings -m -nosyncgomod
codesign --verify --strict --deep build/bin/kabin.app
