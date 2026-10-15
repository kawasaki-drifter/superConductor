#!/usr/bin/env sh
# MUTANT (G-CLD-revert-fix) — CONTRACT §6 item 1. Deletes the mechanism (b) carve-out
# (secondDisjunctByFullName's call site inside dropsFrontedAdjunct, api/grounding/support.go) the builder
# added for 24GROUND-P48. Without it, dropsFrontedAdjunct falls through to its final loop (does any `lead`
# token survive into the claim), which re-trips for a claim naming only the coordination's SECOND member —
# exactly the defect G-CLD-second is filed against.
#
# Verified against CODE, never comments: the anchor is the exact if-block the builder's fix added
# (ac3148ae1 -- api/grounding/support.go). REPAIRED this round (24GROUND-P52/CLD-3): the CLD-3 companion
# fix (ddb6c40b7) prepended `leadDenotesEntity(sentence[:i]) && ` to this same line, so the anchor now
# matches the WHOLE condition including that precondition -- this mutant still deletes the entire
# mechanism (b) carve-out (both the original call and CLD-3's precondition on it), which is the correct
# effect for item 1 (G-CLD-second must go RED again). The narrower deletion -- CLD-3's precondition only,
# leaving the bare secondDisjunctByFullName call -- is a separate mutant, item 4
# (gcld-revert-cld3-precondition.sh).
#
# PREDICTED EFFECT: G-CLD-second goes RED (refused again, as CONTRACT §1/§3 measured at HEAD before the
# fix). G-CLD-ctl-first/G-CLD-ctl-either stay green: neither claim's content depends on mechanism (b) —
# ctl-first and ctl-either both carry "susat", which leadNamesOwnAcronym (mechanism, D-32) alone already
# admits, unaffected by this revert. G-CLD-ctl-wrong-target-first/-second and G-CLD-ctl-right-target-first
# stay green: the wrong-target rows were ALREADY correctly refused before this fix existed (measured in
# CONTRACT §0/§3 at authoring) — before the fix, dropsFrontedAdjunct's own final loop refuses them
# directly; after the fix, the real entailer refuses them instead (CONTRACT §3's own note that this unit's
# split is measured to require the real backend) — either way REFUSED, so reverting mechanism (b) changes
# which stage refuses them, not whether they are refused. ctl-right-target-first names ACOG/L129A1, a
# different sentence/pairing entirely, untouched by this function either way.
set -eu
s=api/grounding/support.go

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    text = f.read()

anchor = (
    "\t// G-CLD (24GROUND-P48 mechanism (b)): the comma can ALSO fall inside entity1's own name while a\n"
    "\t// SECOND coordinated entity follows it — \"Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS\n"
    "\t// Lightweight Day Sights (LDS) - for use with the SA80.\" A claim stating that SECOND entity by its\n"
    "\t// own full designation (no acronym substitution at all — leadNamesOwnAcronym's shape, above, does not\n"
    "\t// apply, since the claim names the OTHER list member) has not dropped `lead` either: `lead` is never a\n"
    "\t// fronted adjunct here, it is the FIRST coordinated item's own name, and whether a claim about a\n"
    "\t// DIFFERENT item repeats it has no bearing on whether anything was dropped.\n"
    "\t// CLD-3 (24GROUND-P52): secondDisjunctByFullName presupposes `lead` denotes the first coordinated\n"
    "\t// entity's own name, the same precondition FRA-3 already established for mainClauseRenamesLead below.\n"
    "\t// Without it, a genuine fronted adjunct (\"In early trials,\") is mistaken for that entity's name, and a\n"
    "\t// claim naming only the second coordinated member wrongly keeps admitting regardless of the frame.\n"
    "\tif leadDenotesEntity(sentence[:i]) && secondDisjunctByFullName(sentence[i+1:], claimSet) {\n"
    "\t\treturn false\n"
    "\t}\n"
)
n = text.count(anchor)
if n != 1:
    sys.stderr.write(
        "gcld-revert-fix: expected the mechanism (b) block exactly once in " + path +
        "; found " + str(n) + ".\n        The fix has been reshaped — re-author this mutant.\n"
    )
    sys.exit(1)

replacement = "\t// MUTANT gcld-revert-fix: mechanism (b) carve-out deleted\n"
text = text.replace(anchor, replacement, 1)

with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gcld-revert-fix: mechanism (b) carve-out deleted' "${s}"; then
    echo "gcld-revert-fix: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if leadDenotesEntity(sentence\[:i\]) && secondDisjunctByFullName(sentence\[i+1:\], claimSet) {' "${s}"; then
    echo "gcld-revert-fix: the original call site survived." >&2
    exit 1
fi
