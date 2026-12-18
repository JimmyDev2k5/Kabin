#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/../.."
[[ "$(uname -s)" == Darwin ]] || { echo 'Requires macOS' >&2; exit 1; }
case "${1:-}" in
  build) exec bash ./build-macos.sh ;;
  run|chat)
    codesign --verify --strict --deep build/release/kabin.app
    if [[ "$1" == chat ]]; then
      exec build/release/kabin.app/Contents/MacOS/kabin --computer-use-chat-test
    fi
    exec build/release/kabin.app/Contents/MacOS/kabin --computer-use-test
    ;;
  *) echo "Usage: $0 build|run|chat" >&2; exit 2 ;;
esac
