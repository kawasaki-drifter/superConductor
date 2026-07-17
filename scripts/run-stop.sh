#!/usr/bin/env bash
# Stop everything `just run` started and remove .run/. A stop that leaks a process is a fake
# control (docs/02-DELIVERABLES.md §4.1, docs/04 appliance track).
set -uo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "${root}"

pidfile="${root}/.run/pids"
if [ -f "${pidfile}" ]; then
  # Signal each pid.
  while read -r pid; do
    [ -n "${pid}" ] || continue
    kill "${pid}" 2>/dev/null
  done < "${pidfile}"

  # Wait for each to actually exit (up to ~5s each), then SIGKILL any straggler.
  while read -r pid; do
    [ -n "${pid}" ] || continue
    for _ in $(seq 1 50); do
      if ! kill -0 "${pid}" 2>/dev/null; then
        break
      fi
      sleep 0.1
    done
    if kill -0 "${pid}" 2>/dev/null; then
      kill -9 "${pid}" 2>/dev/null
    fi
  done < "${pidfile}"
fi

rm -rf "${root}/.run"
