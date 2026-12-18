#!/usr/bin/env bash
# A throwaway local PostgreSQL for database tests and local dev, reached through cmd/t12-neon-local
# (a shim that speaks Neon's SQL-over-HTTP protocol). Neon is never involved and DATABASE_URL is never read.
#
#   scripts/test-db.sh start                      create/start Postgres (host or Docker fallback) and shim, print exports
#   scripts/test-db.sh ensure-db NAME [--reset]   ensure database NAME exists (or drop & recreate with --reset)
#   scripts/test-db.sh stop                       stop the shim and Postgres (the data stays)
#   scripts/test-db.sh status                     what runs where; exit 0 only when both run
#   scripts/test-db.sh env                        print the exports only (eval "$(scripts/test-db.sh env)")
#   scripts/test-db.sh backend                    print the selected backend ("host" or "docker")
#   scripts/test-db.sh destroy                    stop, then delete the cluster or Docker container/volume
#
# Environment: T12_TEST_PG_HOME, T12_TEST_PG_PORT (54328), T12_TEST_SHIM_PORT (54329),
#              T12_TEST_DOCKER_CONTAINER (t12-test-pg), T12_TEST_DOCKER_VOLUME (t12-test-pgdata).
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
home="${T12_TEST_PG_HOME:-${XDG_DATA_HOME:-$HOME/.local/share}/t12/pg}"
pg_port="${T12_TEST_PG_PORT:-54328}"
shim_port="${T12_TEST_SHIM_PORT:-54329}"
docker_container="${T12_TEST_DOCKER_CONTAINER:-t12-test-pg}"
docker_volume="${T12_TEST_DOCKER_VOLUME:-t12-test-pgdata}"
data="$home/data"
bin="$home/bin"
pg_user=t12
pg_password=t12test
db_name=t12_test

say() { printf '%s\n' "$*" >&2; }
die() { printf 'test-db: %s\n' "$*" >&2; exit 1; }

sock="$home/sock"
if [ "${#sock}" -gt 80 ]; then
  sock="${XDG_RUNTIME_DIR:-/tmp}/t12-pg-$(id -u)"
fi

find_pg_bin() {
  local dir
  if command -v initdb >/dev/null 2>&1; then
    dirname "$(command -v initdb)"
    return
  fi
  if command -v pg_config >/dev/null 2>&1 && dir="$(pg_config --bindir 2>/dev/null)" && [ -x "$dir/initdb" ]; then
    printf '%s\n' "$dir"
    return
  fi
  for dir in $(ls -d /usr/lib/postgresql/*/bin /opt/homebrew/opt/postgresql@*/bin /usr/local/opt/postgresql@*/bin 2>/dev/null | sort -rV); do
    if [ -x "$dir/initdb" ]; then
      printf '%s\n' "$dir"
      return
    fi
  done
  return 1
}

pgbin=""
backend=""
if [ "$(id -u)" != 0 ] && pgbin="$(find_pg_bin)" && [ -x "$pgbin/pg_ctl" ] && [ -x "$pgbin/psql" ]; then
  backend="host"
elif command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
  backend="docker"
else
  if [ "$(id -u)" = 0 ]; then
    die "PostgreSQL refuses to run as root and Docker daemon is unavailable"
  fi
  die "PostgreSQL server binaries (initdb/pg_ctl/psql) not found and Docker daemon is unavailable. Install postgresql or start Docker, then rerun."
fi

pg_running() {
  if [ "$backend" = "host" ]; then
    "$pgbin/pg_ctl" -D "$data" status >/dev/null 2>&1
  else
    docker ps --format '{{.Names}}' 2>/dev/null | grep -qx "$docker_container"
  fi
}

psql_admin() {
  if [ "$backend" = "host" ]; then
    PGSSLMODE=disable "$pgbin/psql" -X -q -h "$sock" -p "$pg_port" -U "$pg_user" -v ON_ERROR_STOP=1 "$@"
  else
    docker exec "$docker_container" psql -X -q -U "$pg_user" -v ON_ERROR_STOP=1 "$@"
  fi
}

shim_pidfile="$home/shim.pid"
shim_pid() {
  local pid
  [ -f "$shim_pidfile" ] || return 1
  pid="$(cat "$shim_pidfile")"
  if kill -0 "$pid" 2>/dev/null && ps -p "$pid" -o args= 2>/dev/null | grep -q t12-neon-local; then
    printf '%s\n' "$pid"
    return 0
  fi
  return 1
}

shim_url="http://127.0.0.1:$shim_port"
db_url="postgres://$pg_user:$pg_password@127.0.0.1:$pg_port/$db_name"

print_env() {
  printf "export T12_TEST_DATABASE_URL='%s'\n" "$db_url"
  printf "export T12_DB_ENDPOINT='%s/sql'\n" "$shim_url"
}

init_cluster() {
  if [ "$backend" = "docker" ]; then
    mkdir -p "$home"
    chmod 700 "$home"
    return 0
  fi
  [ -f "$data/PG_VERSION" ] && return 0
  say "test-db: creating the cluster in $data"
  mkdir -p "$home" "$sock"
  chmod 700 "$home" "$sock"
  local pwfile locale_args=(--no-locale)
  pwfile="$(mktemp "$home/pw.XXXXXX")"
  printf '%s\n' "$pg_password" >"$pwfile"
  if locale -a 2>/dev/null | grep -qix 'c\.utf-\?8'; then locale_args=(--locale=C.UTF-8); fi
  if ! "$pgbin/initdb" -D "$data" -U "$pg_user" --pwfile="$pwfile" -E UTF8 "${locale_args[@]}" \
    --auth-local=trust --auth-host=scram-sha-256 >"$home/initdb.log" 2>&1; then
    rm -f "$pwfile"
    rm -rf "$data"
    cat "$home/initdb.log" >&2
    die "initdb failed (log above)"
  fi
  rm -f "$pwfile"
}

start_pg() {
  if [ "$backend" = "host" ]; then
    if pg_running; then
      return 0
    fi
    mkdir -p "$sock"
    chmod 700 "$sock"
    say "test-db: starting PostgreSQL on 127.0.0.1:$pg_port and $sock"
    if ! "$pgbin/pg_ctl" -D "$data" -l "$home/postgres.log" -w -t 60 start -o "-c listen_addresses=127.0.0.1 -p $pg_port -c unix_socket_directories=$sock -c unix_socket_permissions=0700 -c fsync=off -c synchronous_commit=off -c full_page_writes=off -c max_connections=100 -c timezone=UTC -c log_timezone=UTC" >/dev/null; then
      tail -n 20 "$home/postgres.log" >&2 || true
      die "PostgreSQL did not start (log: $home/postgres.log)"
    fi
    return 0
  fi

  if ! docker ps -a --format '{{.Names}}' | grep -qx "$docker_container"; then
    say "test-db: starting Docker PostgreSQL container $docker_container on 127.0.0.1:$pg_port"
    docker run -d --name "$docker_container" \
      -e "POSTGRES_USER=$pg_user" \
      -e "POSTGRES_PASSWORD=$pg_password" \
      -e "POSTGRES_DB=$db_name" \
      -p "127.0.0.1:$pg_port:5432" \
      -v "$docker_volume:/var/lib/postgresql/data" \
      postgres:17-alpine -c fsync=off -c synchronous_commit=off -c full_page_writes=off >/dev/null
  elif ! pg_running; then
    say "test-db: starting existing container $docker_container"
    docker start "$docker_container" >/dev/null
  fi

  local ready=0 i
  for i in $(seq 1 60); do
    if docker exec "$docker_container" pg_isready -U "$pg_user" -d postgres >/dev/null 2>&1; then
      ready=1
      break
    fi
    sleep 0.25
  done
  [ "$ready" = 1 ] || die "Docker container $docker_container did not become ready"
}

# Parallel test packages drop scratch schemas of ~100 tables each with CASCADE; the default 64 lock slots per
# transaction run out ("out of shared memory", SQLSTATE 53200).
max_locks=1024
ensure_locks() {
  local have
  have="$(psql_admin -d postgres -tAc 'SHOW max_locks_per_transaction')"
  [ "$have" -ge "$max_locks" ] && return 0
  say "test-db: raising max_locks_per_transaction from $have to $max_locks (restarts PostgreSQL)"
  psql_admin -d postgres -c "ALTER SYSTEM SET max_locks_per_transaction = $max_locks" >/dev/null
  if [ "$backend" = "host" ]; then
    "$pgbin/pg_ctl" -D "$data" -m fast -w -t 60 stop >/dev/null
  else
    docker stop "$docker_container" >/dev/null
  fi
  start_pg
}

ensure_db() {
  local target="$1"
  local reset_db="${2:-0}"
  [[ "$target" =~ ^[a-z_][a-z0-9_]{0,62}$ ]] || die "invalid database name: $target"
  if [ "$reset_db" = 1 ]; then
    say "test-db: resetting database $target"
    psql_admin -d postgres \
      -c "DROP DATABASE IF EXISTS $target WITH (FORCE)" \
      -c "CREATE DATABASE $target" >/dev/null
  elif [ "$(psql_admin -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname = '$target'")" != 1 ]; then
    say "test-db: creating database $target"
    psql_admin -d postgres -c "CREATE DATABASE $target" >/dev/null
  fi
}

build_shim() {
  mkdir -p "$bin"
  local exe="$bin/t12-neon-local"
  if [ -x "$exe" ] && [ -z "$(find "$root/cmd/t12-neon-local" "$root/internal/db/neonlocal" "$root/internal/db/pgwire" -name '*.go' -newer "$exe" -print -quit)" ]; then
    return 0
  fi
  say "test-db: building the shim"
  (cd "$root" && go build -buildvcs=false -o "$exe" ./cmd/t12-neon-local) || die "go build ./cmd/t12-neon-local failed"
}

launch_detached() {
  local logfile="$1"
  shift
  if command -v setsid >/dev/null 2>&1; then
    nohup setsid "$@" >"$logfile" 2>&1 </dev/null &
  else
    nohup "$@" >"$logfile" 2>&1 </dev/null &
  fi
}

start_shim() {
  if shim_pid >/dev/null; then
    return 0
  fi
  if curl -fsS -o /dev/null "$shim_url/healthz" 2>/dev/null; then
    die "port $shim_port already answers, but not as this script's shim; set T12_TEST_SHIM_PORT to a free port"
  fi
  build_shim
  say "test-db: starting the shim on $shim_url"
  if [ "$backend" = "host" ]; then
    launch_detached "$home/shim.log" "$bin/t12-neon-local" -listen "127.0.0.1:$shim_port" -pg-socket "$sock" -pg-port "$pg_port"
  else
    launch_detached "$home/shim.log" "$bin/t12-neon-local" -listen "127.0.0.1:$shim_port" -pg-addr "127.0.0.1:$pg_port"
  fi
  echo $! >"$shim_pidfile"
  local i
  for i in $(seq 1 100); do
    if curl -fsS -o /dev/null "$shim_url/healthz" 2>/dev/null; then return 0; fi
    kill -0 "$(cat "$shim_pidfile")" 2>/dev/null || break
    sleep 0.1
  done
  cat "$home/shim.log" >&2 || true
  rm -f "$shim_pidfile"
  die "the shim did not come up (log: $home/shim.log)"
}

check_through_shim() {
  local out
  out="$(curl -sS -X POST "$shim_url/sql" -H "Neon-Connection-String: $db_url" -H 'Content-Type: application/json' \
    -d '{"query":"select 1 as ok"}')" || die "the shim does not answer"
  case "$out" in
    *'"rows":[{"ok":1}]'* | *'"rows":[["1"]]'* | *'"rows":[[1]]'*) ;;
    *) die "the shim could not reach $db_name: $out" ;;
  esac
}

stop_shim() {
  local pid
  if pid="$(shim_pid)"; then
    say "test-db: stopping the shim (pid $pid)"
    kill "$pid" 2>/dev/null || true
    local i
    for i in $(seq 1 50); do
      kill -0 "$pid" 2>/dev/null || break
      sleep 0.1
    done
    kill -9 "$pid" 2>/dev/null || true
  fi
  rm -f "$shim_pidfile"
}

stop_pg() {
  if [ "$backend" = "host" ]; then
    if [ -f "$data/PG_VERSION" ] && pg_running; then
      say "test-db: stopping PostgreSQL"
      "$pgbin/pg_ctl" -D "$data" -m fast -w -t 60 stop >/dev/null
    fi
  else
    if pg_running; then
      say "test-db: stopping Docker container $docker_container"
      docker stop "$docker_container" >/dev/null
    fi
  fi
}

lock="$home.lock"
locked=0
unlock() { if [ "$locked" = 1 ]; then rmdir "$lock" 2>/dev/null || true; fi; }
trap unlock EXIT
take_lock() {
  mkdir -p "$(dirname "$home")"
  local i
  for i in $(seq 1 300); do
    if mkdir "$lock" 2>/dev/null; then
      locked=1
      return 0
    fi
    sleep 0.1
  done
  die "another test-db.sh run holds $lock; remove it if no run is active"
}

case "${1:-}" in
start)
  take_lock
  init_cluster
  start_pg
  ensure_locks
  ensure_db "$db_name" 0
  start_shim
  check_through_shim
  say "test-db: ready. Export these (eval \"\$(scripts/test-db.sh env)\") and run: go test ./internal/db/..."
  print_env
  ;;
ensure-db)
  [ $# -ge 2 ] || die "usage: scripts/test-db.sh ensure-db NAME [--reset]"
  target_db="$2"
  reset_flag=0
  if [ "${3:-}" = "--reset" ]; then
    reset_flag=1
  elif [ -n "${3:-}" ]; then
    die "unknown option for ensure-db: $3"
  fi
  take_lock
  init_cluster
  start_pg
  ensure_locks
  ensure_db "$target_db" "$reset_flag"
  start_shim
  ;;
env)
  print_env
  ;;
backend)
  printf '%s\n' "$backend"
  ;;
stop)
  take_lock
  stop_shim
  stop_pg
  ;;
status)
  ok=0
  if [ "$backend" = "host" ]; then
    if [ -f "$data/PG_VERSION" ] && pg_running; then
      say "postgres: running (127.0.0.1:$pg_port, socket $sock, data $data)"
    else
      say "postgres: stopped"
      ok=3
    fi
  else
    if pg_running; then
      say "postgres: running (docker $docker_container on 127.0.0.1:$pg_port)"
    else
      say "postgres: stopped"
      ok=3
    fi
  fi
  if pid="$(shim_pid)"; then
    say "shim:     running (pid $pid, $shim_url/sql)"
  else
    say "shim:     stopped"
    ok=3
  fi
  exit "$ok"
  ;;
destroy)
  take_lock
  stop_shim
  stop_pg
  if [ "$backend" = "host" ]; then
    if [ -f "$data/PG_VERSION" ]; then
      say "test-db: deleting $data"
      rm -rf "$data"
    fi
  else
    if docker ps -a --format '{{.Names}}' 2>/dev/null | grep -qx "$docker_container"; then
      say "test-db: removing Docker container $docker_container"
      docker rm -f "$docker_container" >/dev/null
    fi
    if docker volume ls --format '{{.Name}}' 2>/dev/null | grep -qx "$docker_volume"; then
      say "test-db: removing Docker volume $docker_volume"
      docker volume rm "$docker_volume" >/dev/null
    fi
  fi
  ;;
*)
  sed -n '2,14p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//' >&2
  exit 2
  ;;
esac
