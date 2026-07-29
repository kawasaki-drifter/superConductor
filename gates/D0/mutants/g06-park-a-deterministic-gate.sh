#!/usr/bin/env sh
# MUTANT — G0.6: a deterministic tripwire is moved back under the "unreachable-per-round" heading.
#
# This is OPEN-FINDINGS 24TRIP-P5 reproduced exactly, and it is not a hypothetical defect: it is the
# state of HEAD~1, where four content-guard gates sat under a heading that says no automated round can
# observe them while printing `-tags gate` commands that this box runs in 2.75 s. It is also the SECOND
# occurrence of the same defect in the same list — 24MUT-P2 fixed it for `worthalook` and left these
# four. No mutant could ever catch it, because a mutant certifies a gate and nothing owned the label.
#
# Faithful, not adjacent: the entry is REMOVED from the executed block as well as parked, which is what
# a person actually does when they decide something is too slow or too flaky to run every round. G0.6
# must red.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

run_anchor='-run '"'"'TestGGOb_MaxScreeningBlocksUnsafe|TestGGOd_OperationalModeLiftsBlock|TestGGOf_GuardOfflineDegradesVisibly|TestGGOWireB_UnsafeOperatorFacingWithheld'"'"''
run_less='-run '"'"'TestGGOd_OperationalModeLiftsBlock|TestGGOf_GuardOfflineDegradesVisibly|TestGGOWireB_UnsafeOperatorFacingWithheld'"'"''
head_anchor='echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt), NOT proven by this target =="'
parked="${head_anchor}
    echo \"  guard-output-blocks-max       -> guard-output/TestGGOb_MaxScreeningBlocksUnsafe (LIVE)\"
    echo \"        go test -tags gate -count=1 -run TestGGOb ./gates/guard-output/\""

if ! grep -qF -- "${run_anchor}" "${f}"; then
  echo "mutant g06-park: executed -run pattern not found in justfile — the mutant misread the recipe" >&2
  exit 1
fi
if ! grep -qF -- "${head_anchor}" "${f}"; then
  echo "mutant g06-park: the unreachable heading not found in justfile — the mutant misread the recipe" >&2
  exit 1
fi

perl -0pi -e "s#\Q${run_anchor}\E#${run_less}#" "${f}"
perl -0pi -e "s#\Q${head_anchor}\E#${parked}#" "${f}"

# Verify BOTH halves landed, against the file's bytes. A mutant that mutates nothing and reports success
# is docs/04 #3 — the defect this whole regime was built to catch.
if grep -qF -- 'TestGGOb_MaxScreeningBlocksUnsafe|TestGGOd' "${f}"; then
  echo "mutant g06-park: the gate is STILL in the executed -run pattern" >&2
  exit 1
fi
if ! grep -qF -- 'go test -tags gate -count=1 -run TestGGOb ./gates/guard-output/' "${f}"; then
  echo "mutant g06-park: the parked entry was NOT inserted" >&2
  exit 1
fi
# ...and it really is UNDER the heading, not above it — above it, the entry is executed and there is no
# defect at all.
head_line="$(grep -n 'unreachable-per-round (LIVE hardware' "${f}" | head -1 | cut -d: -f1)"
park_line="$(grep -n 'run TestGGOb ./gates/guard-output/' "${f}" | head -1 | cut -d: -f1)"
if [ "${park_line}" -le "${head_line}" ]; then
  echo "mutant g06-park: the entry landed ABOVE the heading (${park_line} <= ${head_line}) — not parked" >&2
  exit 1
fi
echo "mutant applied: a deterministic content-guard tripwire is parked as unreachable-per-round"
