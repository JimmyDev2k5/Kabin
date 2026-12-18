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
host=build/bin/kabin.app
agent="build/.computer-use/darwin/app.app"
test -s "$host.sig"
# Only the helper may ask macOS for Accessibility, including during UI tests.
host_imports=$(nm -u "$host/Contents/MacOS/kabin")
agent_imports=$(nm -u "$agent/Contents/MacOS/Kabin Computer Use")
if [[ "$host_imports" == *"_AXIsProcessTrustedWithOptions"* || "$agent_imports" != *"_AXIsProcessTrustedWithOptions"* ]]; then
    echo "Only Kabin Computer Use should link the Accessibility prompt." >&2
    exit 1
fi
codesign --verify --strict "$agent"
codesign --verify --strict --deep "$host"
# Wails dev replaces its executable in build/bin and removes it on exit.
# Keep a separate signed release for switching between the two builds.
mkdir -p build/release
stage=$(mktemp -d build/release/.kabin.XXXXXX)
ditto "$host" "$stage/kabin.app"
cp "$host.sig" "$stage/kabin.app.sig"
codesign --verify --strict --deep "$stage/kabin.app"
if [[ -e build/release/kabin.app ]]; then
    mv build/release/kabin.app "$stage/previous.app"
fi
mv "$stage/kabin.app" build/release/kabin.app
mv "$stage/kabin.app.sig" build/release/kabin.app.sig
# Only the previous generated release is inside this private staging directory.
rm -rf -- "$stage"
echo "Distribute build/release/kabin.app together with build/release/kabin.app.sig"
