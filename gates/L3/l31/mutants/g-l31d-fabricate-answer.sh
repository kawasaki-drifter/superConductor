#!/bin/sh
# MUTANT (G-L3.1d) — the loop FABRICATES the final answer instead of returning the model's.
#
# docs/00 §2: never a silent guess. The loop's job on a Final is to return the model's EXACT words;
# a loop that hardcodes, templates, or rewrites the answer is the disease this platform exists to
# prevent. This mutant replaces the returned final with a constant — the exact attack the reviewer's
# CONTRACT named as G-L3.1d's anchor mutant. It must go RED.
#
# Verified against CODE: the constant must now be returned in place of s.Final. Run from the repo root.
set -eu
f=services/agent/loop.go

perl -pi -e 's/return s\.Final, nil/return "the agent has completed the task", nil/' "$f"

if ! grep -q 'return "the agent has completed the task", nil' "$f"; then
    echo "g-l31d: the final answer was not replaced with a constant — mutation did not apply" >&2
    exit 1
fi
exit 0
