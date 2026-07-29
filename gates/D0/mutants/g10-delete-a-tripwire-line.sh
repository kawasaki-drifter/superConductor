#!/usr/bin/env sh
# MUTANT — G0.10: a tripwire observation is DELETED from the recipe.
#
# This is OPEN-FINDINGS 24TRIP-P7 reproduced exactly, on the exact line the prover used: the
# `no-unauthenticated-file-read` observation — PROMPT-PROVE §3 tripwire #5, `24SEC-1`'s traversal
# template. Measured in a /tmp clone at `a34a769`: with those three physical lines gone, `just tripwire`
# exited 0, the word "unauthenticated" did not appear in its output at all, the final line still read
# `deterministic subset GREEN — every line above printed its own OBSERVED count`, and
# `go test -tags gate ./gates/D0/` was ok with G0.6/G0.7/G0.8/G0.9 all green.
#
# Why it is a real defect and not theatre: `gates/STORE` keeps the test and its certified-RED mutant, so
# `just gates` and `just mutants` are unaffected. The gate survives; its status as a per-round tripwire
# does not; and before G0.10 nothing anywhere said so. That is the whole finding — a §3 property leaves
# the round by an edit that no mechanism objects to.
#
# FAITHFUL, NOT ADJACENT. The whole observation goes, the way a person deletes something they think is
# slow or redundant. A mutation that corrupted the line instead would be caught by G0.7, which already
# judges the lines that are PRESENT — and catching it there would prove nothing about membership.
#
# Anchors go through the ENVIRONMENT, not through shell interpolation into the perl program: perl would
# interpolate `${ran}`-shaped text out of an anchor before it became a pattern. Measured on
# g07-observer-accepts-a-shortfall's first run.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

observation='    obs --label "no-unauthenticated-file-read" --want 1 \
        --run '"'"'TestGStoreI_TraversalTagFailsClosed'"'"' --pkg ./gates/STORE/ \
        --teeth '"'"'gstorei-revert-traversal-guard'"'"'
'

if ! grep -qF -- 'obs --label "no-unauthenticated-file-read" --want 1' "${f}"; then
  echo "mutant g10-delete-line: the tripwire #5 observation was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${observation}" perl -0pi -e 's|\Q$ENV{A}\E||' "${f}"

# Verify against the file's BYTES. A mutant that mutates nothing and reports success is docs/04 #3 —
# and one of the first ten mutants written here did exactly that, inside the mechanism built to catch
# names pointing at nothing.
if grep -qF -- 'no-unauthenticated-file-read' "${f}"; then
  echo "mutant g10-delete-line: the observation is STILL in the recipe — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- 'obs --label "record-append-only (surface)"' "${f}"; then
  echo "mutant g10-delete-line: the deletion took neighbouring observations with it — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: PROMPT-PROVE §3 tripwire #5 is deleted from the tripwire index"
