#!/usr/bin/env bash
# One-command local factory setup with realistic mock data for UI & feature testing.
#
#   scripts/dev.sh                start local Postgres + shim, seed t12_dev if empty, launch t12-ui + Vite HMR
#   scripts/dev.sh --reset        drop & recreate t12_dev + scratch repos, re-seed fresh, then start
#   scripts/dev.sh --seed-only    ensure DB, build, seed (respects --reset), print logins, and exit
#   scripts/dev.sh --no-vite      serve the embedded SPA directly from t12-ui (no Vite dev server)
#   scripts/dev.sh --rebuild-ui   rebuild internal/ui/web/dist before compiling t12-ui (use with --no-vite)
#   scripts/dev.sh --stop         stop dev-managed Docker Postgres container and shim if running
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
shim_pidfile="$dev_home/shim.pid"
backend_file="$dev_home/pg-backend"

api_port="${T12_DEV_API_PORT:-8796}"
web_port="${T12_DEV_WEB_PORT:-5198}"
docker_pg_port="${T12_DEV_PG_PORT:-54338}"
docker_shim_port="${T12_DEV_SHIM_PORT:-54339}"
docker_container="t12-dev-pg"
docker_volume="t12-dev-pgdata"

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

find_pg_bin() {
  local dir
  if command -v initdb >/dev/null 2>&1; then
    dirname "$(command -v initdb)"
    return 0
  fi
  if command -v pg_config >/dev/null 2>&1 && dir="$(pg_config --bindir 2>/dev/null)" && [ -x "$dir/initdb" ]; then
    printf '%s\n' "$dir"
    return 0
  fi
  for dir in $(ls -d /usr/lib/postgresql/*/bin /opt/homebrew/opt/postgresql@*/bin /usr/local/opt/postgresql@*/bin 2>/dev/null | sort -rV); do
    if [ -x "$dir/initdb" ]; then
      printf '%s\n' "$dir"
      return 0
    fi
  done
  return 1
}

stop_docker_shim() {
  if [ -f "$shim_pidfile" ]; then
    local pid
    pid="$(cat "$shim_pidfile")"
    if kill -0 "$pid" 2>/dev/null && ps -p "$pid" -o args= 2>/dev/null | grep -q t12-neon-local; then
      say "stopping dev shim (pid $pid)"
      kill "$pid" 2>/dev/null || true
    fi
    rm -f "$shim_pidfile"
  fi
}

if [ "$stop_only" = 1 ]; then
  stop_docker_shim
  if command -v docker >/dev/null 2>&1 && docker ps -q --filter "name=^/${docker_container}$" 2>/dev/null | grep -q .; then
    say "stopping Docker container $docker_container"
    docker stop "$docker_container" >/dev/null
  fi
  if [ -f "$backend_file" ] && [ "$(cat "$backend_file")" = "test-db" ]; then
    say "host Postgres is managed by scripts/test-db.sh (run 'scripts/test-db.sh stop' if you also want to stop it)"
  fi
  exit 0
fi

mkdir -p "$dev_home" "$home" "$bin"
chmod 700 "$dev_home" "$home"

pg_port=""
shim_port=""
pgbin=""

if pgbin="$(find_pg_bin)" && [ -x "$pgbin/pg_ctl" ] && [ -x "$pgbin/psql" ]; then
  pg_port="${T12_TEST_PG_PORT:-54328}"
  shim_port="${T12_TEST_SHIM_PORT:-54329}"
  "$root/scripts/test-db.sh" start >/dev/null
  printf 'test-db\n' >"$backend_file"

  admin_url="postgres://$pg_user:$pg_pass@127.0.0.1:$pg_port/postgres"
  if [ "$reset" = 1 ]; then
    say "resetting database $db_name"
    "$pgbin/psql" -X -q "$admin_url" -v ON_ERROR_STOP=1 \
      -c "DROP DATABASE IF EXISTS $db_name WITH (FORCE)" \
      -c "CREATE DATABASE $db_name" >/dev/null
  elif [ "$("$pgbin/psql" -X -qAt "$admin_url" -c "SELECT 1 FROM pg_database WHERE datname = '$db_name'")" != "1" ]; then
    say "creating database $db_name"
    "$pgbin/psql" -X -q "$admin_url" -v ON_ERROR_STOP=1 -c "CREATE DATABASE $db_name" >/dev/null
  fi
elif command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
  pg_port="$docker_pg_port"
  shim_port="$docker_shim_port"
  printf 'docker\n' >"$backend_file"

  if ! docker ps -a --format '{{.Names}}' | grep -qx "$docker_container"; then
    say "starting Docker PostgreSQL container $docker_container on 127.0.0.1:$pg_port"
    docker run -d --name "$docker_container" \
      -e "POSTGRES_USER=$pg_user" \
      -e "POSTGRES_PASSWORD=$pg_pass" \
      -e "POSTGRES_DB=$db_name" \
      -p "127.0.0.1:$pg_port:5432" \
      -v "$docker_volume:/var/lib/postgresql/data" \
      postgres:17-alpine -c fsync=off -c synchronous_commit=off -c full_page_writes=off >/dev/null
  elif ! docker ps --format '{{.Names}}' | grep -qx "$docker_container"; then
    say "starting existing container $docker_container"
    docker start "$docker_container" >/dev/null
  fi

  ready=0
  for _ in $(seq 1 60); do
    if docker exec "$docker_container" pg_isready -U "$pg_user" -d postgres >/dev/null 2>&1; then
      ready=1
      break
    fi
    sleep 0.25
  done
  [ "$ready" = 1 ] || die "Docker container $docker_container did not become ready"

  if [ "$reset" = 1 ]; then
    say "resetting database $db_name in $docker_container"
    docker exec "$docker_container" psql -X -q -U "$pg_user" -d postgres -v ON_ERROR_STOP=1 \
      -c "DROP DATABASE IF EXISTS $db_name WITH (FORCE)" \
      -c "CREATE DATABASE $db_name" >/dev/null
  elif [ "$(docker exec "$docker_container" psql -X -qAt -U "$pg_user" -d postgres -c "SELECT 1 FROM pg_database WHERE datname = '$db_name'")" != "1" ]; then
    say "creating database $db_name in $docker_container"
    docker exec "$docker_container" psql -X -q -U "$pg_user" -d postgres -v ON_ERROR_STOP=1 \
      -c "CREATE DATABASE $db_name" >/dev/null
  fi

  shim_exe="$bin/t12-neon-local"
  if [ ! -x "$shim_exe" ] || [ -n "$(find "$root/cmd/t12-neon-local" "$root/internal/db/neonlocal" "$root/internal/db/pgwire" -name '*.go' -newer "$shim_exe" -print -quit)" ]; then
    say "building t12-neon-local"
    (cd "$root" && go build -buildvcs=false -o "$shim_exe" ./cmd/t12-neon-local)
  fi
  if ! curl -fsS -o /dev/null "http://127.0.0.1:$shim_port/healthz" 2>/dev/null; then
    say "starting dev shim on 127.0.0.1:$shim_port"
    nohup setsid "$shim_exe" -listen "127.0.0.1:$shim_port" -pg-addr "127.0.0.1:$pg_port" \
      >"$dev_home/shim.log" 2>&1 </dev/null &
    echo $! >"$shim_pidfile"
    shim_ok=0
    for _ in $(seq 1 60); do
      if curl -fsS -o /dev/null "http://127.0.0.1:$shim_port/healthz" 2>/dev/null; then
        shim_ok=1
        break
      fi
      sleep 0.1
    done
    [ "$shim_ok" = 1 ] || die "dev shim did not start (see $dev_home/shim.log)"
  fi
else
  die "PostgreSQL server binaries (initdb/pg_ctl/psql) not found and Docker daemon is unavailable. Install postgresql or start Docker, then rerun."
fi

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

db_url="postgres://$pg_user:$pg_pass@127.0.0.1:$pg_port/$db_name"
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

run_clean() {
  env -i HOME="$HOME" PATH="$PATH" \
    T12_ENV_FILE="$env_file" \
    DATABASE_URL="$db_url" \
    T12_DB_ENDPOINT="$shim_endpoint" \
    T12_HOME="$home" \
    T12_PROJECT_ENV_KEY="$env_key" \
    "$@"
}

seed_out="$(run_clean "$bin/t12-devseed" --home "$home" --login-url "$browser_url")"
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

if [ "$no_vite" = 1 ]; then
  print_banner
  exec env -i HOME="$HOME" PATH="$PATH" \
    T12_ENV_FILE="$env_file" \
    DATABASE_URL="$db_url" \
    T12_DB_ENDPOINT="$shim_endpoint" \
    T12_HOME="$home" \
    T12_PROJECT_ENV_KEY="$env_key" \
    "$bin/t12-ui" --home "$home" --addr "127.0.0.1:$api_port"
fi

if [ ! -d "$root/internal/ui/web/node_modules" ]; then
  say "installing web UI dependencies (bun install)"
  (cd "$root/internal/ui/web" && bun install --frozen-lockfile)
fi

run_clean "$bin/t12-ui" --home "$home" --addr "127.0.0.1:$api_port" &
ui_pid=$!
cleanup() {
  kill "$ui_pid" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

api_ready=0
for _ in $(seq 1 100); do
  if curl -fsS -o /dev/null "http://127.0.0.1:$api_port/api/session" 2>/dev/null; then
    api_ready=1
    break
  fi
  kill -0 "$ui_pid" 2>/dev/null || die "t12-ui exited before becoming ready"
  sleep 0.1
done
[ "$api_ready" = 1 ] || die "t12-ui did not answer on http://127.0.0.1:$api_port/api/session"

print_banner
cd "$root/internal/ui/web"
T12_API="http://127.0.0.1:$api_port" bunx vp dev --port "$web_port" --strictPort --host 127.0.0.1
