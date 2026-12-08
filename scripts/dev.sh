#!/usr/bin/env bash
# One-command local factory setup with realistic mock data for UI & feature testing.
#
#   scripts/dev.sh                start local Postgres + shim, seed t12_dev if empty, launch t12-ui + Vite HMR
#   scripts/dev.sh --reset        drop & recreate t12_dev + scratch repos, re-seed fresh, then start
#   scripts/dev.sh --seed-only    ensure DB, build, seed (respects --reset), print logins, and exit
#   scripts/dev.sh --no-vite      serve the embedded SPA directly from t12-ui (no Vite dev server)
#   scripts/dev.sh --rebuild-ui   rebuild internal/ui/web/dist before compiling t12-ui (use with --no-vite)
#   scripts/dev.sh --stop         stop dev-managed Docker Postgres and shim (or explain how to stop host Postgres)
#
# Isolated from ~/.config/t12/env, Neon, and t12_test.
# State root: ${T12_DEV_HOME:-${XDG_DATA_HOME:-$HOME/.local/share}/t12/dev}
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
dev_home="${T12_DEV_HOME:-${XDG_DATA_HOME:-$HOME/.local/share}/t12/dev}"
home="$dev_home/home"
bin="$dev_home/bin"
env_file="$dev_home/env"
key_file="$dev_home/project-env.key"

api_port="${T12_DEV_API_PORT:-8796}"
web_port="${T12_DEV_WEB_PORT:-5198}"
pg_port="${T12_TEST_PG_PORT:-54328}"
shim_port="${T12_TEST_SHIM_PORT:-54329}"
pg_user="t12"
pg_pass="t12test"
db_name="t12_dev"

reset=0
seed_only=0
no_vite=0
rebuild_ui=0
stop_only=0

usage() {
  sed -n '2,12p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
  exit "${1:-0}"
}

while [ $# -gt 0 ]; do
  case "$1" in
    --reset) reset=1; shift ;;
    --seed-only) seed_only=1; shift ;;
    --no-vite) no_vite=1; shift ;;
    --rebuild-ui) rebuild_ui=1; shift ;;
    --stop) stop_only=1; shift ;;
    -h|--help) usage 0 ;;
    *) echo "dev.sh: unknown flag: $1" >&2; usage 2 ;;
  esac
done

say() { printf 'dev: %s\n' "$*" >&2; }
die() { printf 'dev: %s\n' "$*" >&2; exit 1; }

if [ "$stop_only" = 1 ]; then
  backend="$("$root/scripts/test-db.sh" backend 2>/dev/null || true)"
  if [ "$backend" = "docker" ]; then
    "$root/scripts/test-db.sh" stop
  else
    say "host Postgres is managed by scripts/test-db.sh (run 'scripts/test-db.sh stop' if you also want to stop it)"
  fi
  exit 0
fi

mkdir -p "$dev_home" "$home" "$bin"
chmod 700 "$dev_home" "$home"

ensure_args=(ensure-db "$db_name")
if [ "$reset" = 1 ]; then
  ensure_args+=(--reset)
fi
"$root/scripts/test-db.sh" "${ensure_args[@]}"

if [ "$reset" = 1 ]; then
  rm -rf "$home" "$dev_home/bakery-blog" "$dev_home/billing-api" "$dev_home/lab-notes"
  mkdir -p "$home"
  chmod 700 "$home"
fi

if [ ! -s "$key_file" ]; then
  (
    umask 077
    if command -v openssl >/dev/null 2>&1; then
      openssl rand -base64 32 | tr -d '\n' >"$key_file"
    else
      head -c 32 /dev/urandom | base64 | tr -d '\n' >"$key_file"
    fi
  )
fi
chmod 600 "$key_file"
env_key="$(cat "$key_file")"

db_url="postgres://$pg_user:$pg_pass@127.0.0.1:$pg_port/$db_name?sslmode=disable"
shim_endpoint="http://127.0.0.1:$shim_port/sql"

(
  umask 077
  cat >"$env_file" <<EOF
DATABASE_URL=$db_url
T12_DB_ENDPOINT=$shim_endpoint
T12_HOME=$home
T12_PROJECT_ENV_KEY=$env_key
EOF
)
chmod 600 "$env_file"

if [ "$no_vite" = 1 ] && { [ "$rebuild_ui" = 1 ] || [ ! -s "$root/internal/ui/web/dist/index.html" ]; }; then
  say "building embedded web UI"
  "$root/scripts/build-ui.sh"
fi

say "building t12, t12-ui, and t12-devseed"
(
  cd "$root"
  go build -buildvcs=false -o "$bin/" ./cmd/t12-ui ./cmd/t12
  go build -buildvcs=false -o "$bin/t12-devseed" ./internal/devseed/cmd
)

browser_url="http://127.0.0.1:$web_port"
if [ "$no_vite" = 1 ]; then
  browser_url="http://127.0.0.1:$api_port"
fi

clean_env=(
  env -i
  "HOME=$HOME"
  "PATH=$PATH"
  "T12_ENV_FILE=$env_file"
  "DATABASE_URL=$db_url"
  "T12_DB_ENDPOINT=$shim_endpoint"
  "T12_HOME=$home"
  "T12_PROJECT_ENV_KEY=$env_key"
)

seed_out="$("${clean_env[@]}" "$bin/t12-devseed" --home "$home" --login-url "$browser_url")"
login_url="$(printf '%s\n' "$seed_out" | sed -n 's/^login_url=//p' | tail -n 1)"
printf '%s\n' "$seed_out" | grep -v '^login_url=' >&2 || true

print_banner() {
  cat <<EOF

========================================================================
  turbo-12f local dev factory (mock data)
========================================================================
  Open UI:        $browser_url
  One-click sign-in (Operator):
                  $login_url
  API server:     http://127.0.0.1:$api_port
  Local DB:       $db_name (127.0.0.1:$pg_port via $shim_endpoint)
  Dev state home: $dev_home

  Ready-to-use accounts (password for all: dev-pass-1234):
    Operator / Admin : dev@local.test    (@dev  — full factory + Feedback triage)
    Developer        : alex@local.test   (@alex — team member)
    Client           : sam@local.test    (@sam  — client view)

  Seeded pages to explore:
    Asking questions : $browser_url/c/r-20261201-090000-0001
    Drafting chat    : $browser_url/c/r-20261201-090000-0006
    Mock UI review   : $browser_url/c/r-20261201-090000-0002
    Building + lanes : $browser_url/c/r-20261201-090000-0003/overview
    Release + bash   : $browser_url/c/r-20261201-090000-0004/signoff
    Delivered        : $browser_url/c/r-20261201-090000-0005/overview
    Kanban board     : $browser_url/p/bakery-blog/board
    Team & People    : $browser_url/t/cone-studio/people
    Observer / Inbox : $browser_url/observer  |  $browser_url/feedback

  Reset fresh anytime: scripts/dev.sh --reset
========================================================================

EOF
}

if [ "$seed_only" = 1 ]; then
  print_banner
  exit 0
fi

if curl -fsS --connect-timeout 1 -o /dev/null "http://127.0.0.1:$api_port/api/session" 2>/dev/null; then
  die "port $api_port already answers; stop the existing process or set T12_DEV_API_PORT"
fi

if [ "$no_vite" = 1 ]; then
  print_banner
  exec "${clean_env[@]}" "$bin/t12-ui" --home "$home" --addr "127.0.0.1:$api_port"
fi

if [ ! -d "$root/internal/ui/web/node_modules" ]; then
  say "installing web UI dependencies (bun install)"
  (cd "$root/internal/ui/web" && bun install --frozen-lockfile)
fi

"${clean_env[@]}" "$bin/t12-ui" --home "$home" --addr "127.0.0.1:$api_port" --url "$browser_url" &
ui_pid=$!
cleanup() {
  kill "$ui_pid" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

api_ready=0
for _ in $(seq 1 100); do
  kill -0 "$ui_pid" 2>/dev/null || die "t12-ui exited before becoming ready"
  if curl -fsS -o /dev/null "http://127.0.0.1:$api_port/api/session" 2>/dev/null; then
    kill -0 "$ui_pid" 2>/dev/null || die "t12-ui exited before becoming ready"
    api_ready=1
    break
  fi
  sleep 0.1
done
[ "$api_ready" = 1 ] || die "t12-ui did not answer on http://127.0.0.1:$api_port/api/session"

print_banner
cd "$root/internal/ui/web"
T12_API="http://127.0.0.1:$api_port" bunx vp dev --port "$web_port" --strictPort --host 127.0.0.1
