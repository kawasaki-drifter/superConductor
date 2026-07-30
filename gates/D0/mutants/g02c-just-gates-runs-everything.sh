#!/usr/bin/env sh
# MUTANT (G0.2c) — `just gates` runs the WHOLE MODULE, so the builder's own tests decide done.
#
# This is the one property gates/ exists for, and the defect is one edit to one recipe line:
# `./gates/...` -> `./...`. Nothing announces itself — the recipe still says `go test -tags gate`,
# the run still goes green, and every `*_test.go` the builder wrote is now part of the verdict.
# It is the SAME failure as `gate/` (singular), which defeated G0.2a's first version in eleven
# minutes, arriving through the runner instead of through the path: the exam stops being the
# thing that decides and becomes one input among many. G0.2c is the only observer of it.
#
# Verified against CODE, not comments: the count is anchored to a leading-whitespace recipe body
# line, so a comment elsewhere in the justfile that merely quotes the target cannot satisfy it.
set -eu

before="$(grep -cE '^[[:space:]]+go test -tags gate -count=1 -p 1 \./gates/\.\.\.$' justfile)"
if [ "${before}" -ne 1 ]; then
    echo "g02c-just-gates-runs-everything: expected exactly 1 recipe-body line running" >&2
    echo "                                 './gates/...' in justfile, found ${before}." >&2
    echo "                                 The gates recipe has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's{^(\s+go test -tags gate -count=1 -p 1 )\./gates/\.\.\.$}{$1./...}' justfile

if grep -qE '^[[:space:]]+go test -tags gate -count=1 -p 1 \./gates/\.\.\.$' justfile; then
    echo "g02c-just-gates-runs-everything: the gates-only target survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qE '^[[:space:]]+go test -tags gate -count=1 -p 1 \./\.\.\.$' justfile; then
    echo "g02c-just-gates-runs-everything: the widened target is not present — mutation did not land" >&2
    exit 1
fi
exit 0
