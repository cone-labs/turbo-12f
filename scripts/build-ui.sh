#!/usr/bin/env bash
set -euo pipefail

WEB="$(cd "$(dirname "$0")/../internal/ui/web" && pwd)"
cd "$WEB"
bun install --frozen-lockfile
bun run build
test -s dist/index.html
touch dist/.gitkeep
