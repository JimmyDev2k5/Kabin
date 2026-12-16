#!/bin/bash
set -euo pipefail
[[ "$(uname -s)" == Darwin ]] || { echo "macOS only" >&2; exit 1; }
cd "$(dirname "$0")/.."
umask 077
support="$HOME/Library/Application Support"
host="$support/Kabin/browser-host/kabin-browser-host"
manifest="$support/Google/Chrome/NativeMessagingHosts/com.kabin.browser_use.json"
mkdir -p "$(dirname "$host")" "$(dirname "$manifest")"

node - "$host" "$manifest" <<'NODE'
const fs = require("node:fs");
const { createHash } = require("node:crypto");
const { execFileSync } = require("node:child_process");
const [host, manifest] = process.argv.slice(2);
if (fs.existsSync(manifest) && JSON.parse(fs.readFileSync(manifest)).path !== host) {
  throw Error("Kabin host name already registered to a different installation");
}
const { key } = require("./chrome-extension/manifest.json");
const id = createHash("sha256").update(Buffer.from(key, "base64")).digest("hex")
  .slice(0, 32).replace(/./g, n => String.fromCharCode(97 + parseInt(n, 16)));
execFileSync("go", ["build", "-o", host, "./cmd/kabin-browser-host"], { stdio: "inherit" });
const config = {
  name: "com.kabin.browser_use", type: "stdio", description: "Kabin Chrome Browser Use",
  path: host, allowed_origins: [`chrome-extension://${id}/`]
};
fs.writeFileSync(manifest, JSON.stringify(config, null, 2));
console.log("Kabin browser host ready for extension", id);
NODE
