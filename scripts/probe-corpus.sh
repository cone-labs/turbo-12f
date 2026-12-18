#!/usr/bin/env bash
# Runs the release explorer's probes against built apps that a person already judged fine, and fails on any finding.
# Usage: scripts/probe-corpus.sh <app dir>...   (each: a git checkout with package.json, e2e:serve and openspec/changes/*/design.md)
# Needs node, npm and Playwright's Chromium (set T12_PLAYWRIGHT_DIR to a folder whose node_modules has @playwright/test).
set -uo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
pw="${T12_PLAYWRIGHT_DIR:?set T12_PLAYWRIGHT_DIR}"
port="${T12_CORPUS_PORT:-8787}"
bad=0
for app in "$@"; do
  name="$(basename "$app")"
  screens="$(cd "$app" && node -e '
    const fs=require("fs"),p=require("path");const out=[];
    const base="openspec/changes";
    for (const d of fs.existsSync(base)?fs.readdirSync(base):[]) {
      const f=p.join(base,d,"design.md"); if(!fs.existsSync(f)) continue;
      for (const m of fs.readFileSync(f,"utf8").matchAll(/^### ([a-z0-9-]+): (.+)$/gm)) out.push({id:m[1],title:m[2].trim()});
    }
    process.stdout.write(JSON.stringify(out));')"
  echo "== $name screens=$screens"
  (cd "$app" && { [ -d node_modules ] || npm ci --no-audit --no-fund >/dev/null 2>&1; } && npx vite build >/dev/null 2>&1) || { echo "BUILD FAILED $name"; bad=1; continue; }
  (cd "$app" && exec npx wrangler dev --local --port "$port" --ip 127.0.0.1 >"/tmp/corpus-$name.log" 2>&1) &
  srv=$!
  for _ in $(seq 1 60); do curl -s -o /dev/null "http://127.0.0.1:$port/" && break; sleep 1; done
  for probe in controls idle-game reach; do
    file="$(mktemp "$pw/.t12-corpus-XXXXXX.mjs")"
    cat "$root/assets/probes/lib.mjs" "$root/assets/probes/$probe.mjs" >"$file"
    out="$(cd "$pw" && APP="http://127.0.0.1:$port" SHOTS="$(mktemp -d)" T12_SCREENS="$screens" T12_PROBE_SETTLE_MS=500 T12_PROBE_IDLE_MS=4000 node "$file" 2>&1)"
    rm -f "$file"
    if grep -q "^FINDING " <<<"$out"; then bad=1; grep "^FINDING " <<<"$out" | cut -c1-300 | sed "s/^/  $probe: /"; else echo "  $probe: $(tail -1 <<<"$out" | cut -c1-160)"; fi
  done
  pkill -P "$srv" 2>/dev/null; kill "$srv" 2>/dev/null; pkill -f "wrangler dev --local --port $port" 2>/dev/null; pkill -f workerd 2>/dev/null
  wait "$srv" 2>/dev/null
done
exit $bad
