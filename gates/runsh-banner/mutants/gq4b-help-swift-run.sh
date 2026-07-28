#!/usr/bin/env sh
# MUTANT (G-Q4-b) — the same overturn-by-stealth as gq4b-repoint-xcode, relocated into the block that
# `run.sh --help` prints (`:46` — `sed -n '2,30p' "$0"`). If the ruling is only enforced over printf
# lines, it is enforced over the half of the file the author of a "documentation" change would not touch.
#
# Deliberately carries NO `cd` target, so G-Q4-a cannot claim the red: this is G-Q4-b's alone.
#
# G-Q4-b must go RED.
set -eu

perl -pi -e "s{^#   Usage:}{#   Launch the operator app:  swift run\n#\n#   Usage:}" scripts/run.sh

if ! bash scripts/run.sh --help 2>/dev/null | grep -qF 'Launch the operator app:  swift run'; then
    echo "gq4b-help-swift-run: mutation did not apply — run.sh --help does not print the instruction" >&2
    exit 1
fi
exit 0
