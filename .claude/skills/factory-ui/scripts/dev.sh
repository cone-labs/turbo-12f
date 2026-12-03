#!/usr/bin/env bash
# Delegate to the repo's one-command local dev launcher (local Postgres + mock data + t12-ui + Vite HMR).
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
exec "$root/scripts/dev.sh" "$@"
