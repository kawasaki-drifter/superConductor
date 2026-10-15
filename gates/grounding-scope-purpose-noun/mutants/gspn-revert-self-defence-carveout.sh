#!/usr/bin/env sh
# MUTANT for gates/grounding-scope-purpose-noun (G-SPN, CONTRACT.md §6 item 1): deletes the SPN-1
# "self-defence" purpose-noun carve-out entirely, reverting dropsScopeAdjunct to the pre-fix behaviour
# where "for self-defence" is an ordinary scope adjunct a claim must retain.
#
# THE DEFECT (pre-fix, SPN-1's own finding): "for self-defence" states WHAT the activity is for, not a
# restricting condition — a claim that drops the whole purpose-noun phrase ("L22A2 is used by dog
# handlers.") is wrongly REFUSED for not retaining vocabulary that elaborates purpose, not scope.
#
# NOTE ON CONTRACT §6 ITEM 1's OWN PREDICTION — measured wrong, at acceptance, before this mutant was
# written: that item predicted a mutant widening the carve-out to fire unconditionally (deleting only the
# internal scopeAdjunctPurposeNounExempt guard, not the whole carve-out) would flip G-SPN-ctl-exclusively
# to ADMITTED. Applying that narrower mutation directly and running both this unit's gate and
# gates/grounding-fronted-redundancy shows otherwise: G-SPN-ctl-exclusively stays REFUSED (via
# non-entailment on "exclusively", independent of dropsScopeAdjunct) under that mutation, while
# gates/grounding-fronted-redundancy's own ctl_dropped flips REFUSED -> ADMITTED instead — SPN-2's named
# regression, reproduced, but in a SIBLING gate package that scripts/mutants.sh's --apply-all cannot
# target from this unit's own mutants/ directory (gate_pkg is derived from the mutant's own parent
# directory, by design — see scripts/mutants.sh apply_one). That narrower mutation is therefore not
# written as a script here: a mutant that cannot flip anything in THIS package's own gate would read
# VACUOUS under --apply-all, which is a true but useless signal for proving SPN-2's guard. SPN-2's
# protection is instead certified by CONTRACT §6 item 2's own required regression re-run (plain, unmutated,
# against gates/grounding-fronted-redundancy's real test file) — see REVIEW-r341 for the reviewer's own
# direct measurement of both effects. This script instead certifies the BASE property every unit owes:
# deleting the fix reopens the finding it exists to fix.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/api/grounding/support.go"

if ! grep -qF 'clean[i+n] == "self-defence" &&' "${f}"; then
  echo "mutant gspn-revert-self-defence-carveout: the carve-out condition not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" <<'PYEOF'
import re
import sys
path = sys.argv[1]
src = open(path).read()
pattern = re.compile(
    r'if clean\[i\] == "for" && i\+n < len\(clean\) && clean\[i\+n\] == "self-defence" &&\s*'
    r'scopeAdjunctPurposeNounExempt\(fields, clean, i, claimSet\) \{'
)
new_src, n = pattern.subn(
    'if false { // mutant gspn-revert-self-defence-carveout: carve-out deleted',
    src, count=1,
)
if n != 1:
    print("mutant gspn-revert-self-defence-carveout: exact carve-out condition not matched — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
open(path, "w").write(new_src)
PYEOF

if ! grep -qF 'if false { // mutant gspn-revert-self-defence-carveout' "${f}"; then
  echo "mutant gspn-revert-self-defence-carveout: the neutralised condition was not written — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: the SPN-1 self-defence purpose-noun carve-out is now unreachable (if false)"
