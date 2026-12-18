#!/bin/bash
# Build the Windows x64 release from a Wails development environment.
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PATH:$(go env GOPATH)/bin"
if [[ ! -x frontend/node_modules/.bin/vite ]]; then
    (cd frontend && npm ci)
fi
(cd frontend && npm run build)
mkdir -p build/bin
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-w -s -H windowsgui" -o build/bin/kabin-browser-host.exe ./cmd/kabin-browser-host
agent="build/bin/Kabin Computer Use.exe"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-w -s -H windowsgui" -o "$agent" ./cmd/kabin-computer-use
digest=$(shasum -a 256 "$agent" | cut -d' ' -f1)
wails build -ldflags "-X kabin/internal/computeruse/helper.AgentDigest=$digest" -platform windows/amd64 -tags bundledhost -s -skipbindings -nosyncgomod -o kabin.exe
