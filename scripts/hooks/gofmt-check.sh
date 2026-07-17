#!/usr/bin/env bash
# Fail if any of OUR Go files is not gofmt-clean. gofmt -l exits 0 even when it lists files,
# so the emptiness of its output is the real signal.
#
# gates/ is excluded: it is reviewer-authored and frozen (docs/03-METHOD.md §2) — the build
# loop may not modify it, so it cannot be responsible for its formatting.
set -uo pipefail

mapfile -t files < <(find . -name '*.go' \
  -not -path './gates/*' -not -path './.git/*' -not -path './vendor/*')

if [ "${#files[@]}" -eq 0 ]; then
  exit 0
fi

unformatted="$(gofmt -l "${files[@]}")"
if [ -n "${unformatted}" ]; then
  echo "gofmt: not formatted:"
  echo "${unformatted}"
  echo "fix with: gofmt -w ."
  exit 1
fi
