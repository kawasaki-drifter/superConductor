#!/usr/bin/env sh
# MUTANT — G0.11: a tripwire keeps its name and changes what it observes.
#
# OPEN-FINDINGS 24TRIP-P10 reproduced exactly, on the line the prover measured: the `record-append-only
# (EFFECT)` observation — `PROMPT-PROVE` §3 #4, the very tripwire whose disappearance was 24TRIP-P6's
# originating measurement — repointed from `TestG22g_RecordRefusesRawDML` to its own surface-level
# neighbour `TestG22a_RecordIsAppendOnly`. ONE token. Measured in a /tmp clone at `dbc5c77`:
#
#   just tripwire            exit 0, "record-append-only (EFFECT) … green (1/1 EXECUTED this round)"
#   gates/D0                 ok 97.804s — G0.6/G0.7/G0.8/G0.9/G0.10 all GREEN
#
# Two index lines then select the same test; the EFFECT half of the append-only record is never run and
# its teeth are still named. With the consequence attached — a build tag on the now-unobserved gate and
# the certified mutation applied to `services/knowledge/store.go` — a raw UPDATE against the record
# SUCCEEDS while every mechanism reports green.
#
# WHY THIS LINE AND NOT TRIPWIRE #5. Repointing `no-unauthenticated-file-read` reds `gates/D0` already,
# but by ACCIDENT: `g10-delete-a-tripwire-line.sh` anchors on that line's three physical lines including
# its `--run` value, so the edit ROTS that mutant and `--apply-all` reports FAILED TO APPLY. Certifying
# G0.11 there would certify the anchor placement of another mutant.
#
# FAITHFUL, NOT ADJACENT. The realistic arrival is the LAZY GREEN — a line reds because a test was
# renamed or split, and repointing it at the still-green neighbour is indistinguishable from the correct
# repair in every mechanism and at a glance in the output.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor="        --run 'TestG22g_RecordRefusesRawDML' --pkg ./gates/L2.2/ \\"
broken="        --run 'TestG22a_RecordIsAppendOnly' --pkg ./gates/L2.2/ \\"

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-repoint-run: the §3 #4 EFFECT selection was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

# Verify against the file's BYTES, not against this script's intent. A mutant that mutates nothing and
# reports success is docs/04 #3, and one of the first ten mutants written here did exactly that.
if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-repoint-run: the line still selects TestG22g_ — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g11-repoint-run: the repointed selection was not written" >&2
  exit 1
fi
# The label must SURVIVE — the whole finding is that the line keeps its name. A mutation that also
# removed the label would be caught by G0.10 as a deletion and would certify the wrong gate.
if ! grep -qF -- 'obs --label "record-append-only (EFFECT)" --want 1' "${f}"; then
  echo "mutant g11-repoint-run: the label went with it — that is a deletion (G0.10), not a repoint" >&2
  exit 1
fi
echo "mutant applied: PROMPT-PROVE §3 #4 (EFFECT) now observes the surface-level test, under its own name"
