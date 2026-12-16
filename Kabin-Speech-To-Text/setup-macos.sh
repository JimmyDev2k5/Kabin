#!/bin/bash
set -euo pipefail
[[ "$(uname -s)" == Darwin ]] || { echo "macOS only" >&2; exit 1; }
cd "$(dirname "$0")"
base="$HOME/Library/Application Support/Kabin"
runtime="$base/Kabin-Speech-To-Text"
model="$base/stt-models/PhoWhisper-small-ct2"
bin="$runtime/.venv/bin"
if [[ ! -x "$bin/python" ]]; then
    python="${PYTHON:-python3.12}"
    "$python" -m venv "$runtime/.venv"
fi
"$bin/python" -m pip install -r requirements.txt
if [[ ! -f "$model/model.bin" ]]; then
    "$bin/python" -m pip install 'transformers>=4.40,<5' torch
    mkdir -p "$base/stt-models"
    stage=$(mktemp -d "$base/stt-models/conversion.XXXXXX")
    trap 'rm -rf "$stage"' EXIT
    "$bin/ct2-transformers-converter" --model vinai/PhoWhisper-small \
        --output_dir "$stage/model" --quantization int8 \
        --copy_files tokenizer.json preprocessor_config.json
    test -s "$stage/model/model.bin"
    mkdir -p "$model"
    cp -R "$stage/model/." "$model/"
fi
cp stt_engine.py stt_server.py "$runtime/"
echo "Kabin Speech-to-Text ready at $runtime"
