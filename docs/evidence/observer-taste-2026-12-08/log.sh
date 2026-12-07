#!/usr/bin/env bash
# Append one row to a decision trail (show-me-your-work format): log.sh <logfile> <phase> <decision> <why> <evidence> <result>
set -euo pipefail
file=$1; shift
[ $# -eq 5 ] || { echo "usage: log.sh <logfile> <phase> <decision> <why> <evidence> <result>" >&2; exit 2; }
clean() { printf '%s' "$1" | tr '\t\r\n' '   ' | sed -E "s/^([=+@\"-])/'\1/"; }
[ -s "$file" ] || printf 'ts\tphase\tdecision\twhy\tevidence\tresult\n' > "$file"
printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$(clean "$1")" "$(clean "$2")" "$(clean "$3")" "$(clean "$4")" "$(clean "$5")" >> "$file"
