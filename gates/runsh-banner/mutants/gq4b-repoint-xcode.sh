#!/usr/bin/env sh
# MUTANT (G-Q4-b) — the CHEAPEST-GREEN fix, which is the first thing acceptance must certify against:
# repoint the dead line at the Xcode scheme instead of deleting it. `superConductor.xcodeproj` exists, so
# G-Q4-a is satisfied and only G-Q4-b stands between the tree and an instruction whose measured result is
# a shell that reports "The appliance isn't running" (24BUNDLE-P1: ENABLE_APP_SANDBOX=YES, Wire.swift
# walks up from a CWD the sandbox puts inside the container).
#
# This is the mutant that makes the reviewer's DELETE-not-repoint ruling durable: overturning it has to go
# through CONTRACT.md's change log, not through a quiet printf edit.
#
# G-Q4-b must go RED.
set -eu

perl -pi -e "s{^printf '  log}{printf '  open superConductor.xcodeproj  (then Run)\\\\n'\nprintf '  log}" scripts/run.sh

if ! grep -qF "printf '  open superConductor.xcodeproj" scripts/run.sh; then
    echo "gq4b-repoint-xcode: mutation did not apply — no xcodeproj instruction in scripts/run.sh" >&2
    exit 1
fi
# The premise: this really is the cheapest-green fix, i.e. the path it names EXISTS, so G-Q4-a cannot be
# the thing that catches it. If the project ever really is gone, re-derive this mutant.
if [ ! -e superConductor.xcodeproj ]; then
    echo "gq4b-repoint-xcode: superConductor.xcodeproj is absent — G-Q4-a would catch this, not G-Q4-b" >&2
    exit 1
fi
exit 0
