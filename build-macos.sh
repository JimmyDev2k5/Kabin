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
agent="$host/Contents/Helpers/Kabin Computer Use.app"
mkdir -p "$agent/Contents/MacOS" "$agent/Contents/Resources"
cp build/darwin/ComputerUse.plist "$agent/Contents/Info.plist"
cp "$host/Contents/Resources/iconfile.icns" "$agent/Contents/Resources/"
digest=$(go run ./cmd/kabin-computer-use --digest "$host/Contents/MacOS/kabin")
[[ ${#digest} == 64 ]]
go build -trimpath -ldflags="-s -w -X kabin/internal/computeruse/helper.HostDigest=$digest" \
  -o "$agent/Contents/MacOS/Kabin Computer Use" ./cmd/kabin-computer-use
# Only the helper may ask macOS for Accessibility, including during UI tests.
host_imports=$(nm -u "$host/Contents/MacOS/kabin")
agent_imports=$(nm -u "$agent/Contents/MacOS/Kabin Computer Use")
if [[ "$host_imports" == *"_AXIsProcessTrustedWithOptions"* || "$agent_imports" != *"_AXIsProcessTrustedWithOptions"* ]]; then
    echo "Only Kabin Computer Use should link the Accessibility prompt." >&2
    exit 1
fi
# Keep the same Developer ID and bundle identifiers across distribution builds.
identity="${KABIN_MAC_SIGN_IDENTITY:--}"
codesign --force --options runtime --sign "$identity" "$agent"
codesign --force --options runtime --sign "$identity" "$host"
codesign --verify --strict --deep "$host"
"$host/Contents/MacOS/kabin" --computer-use-permissions
