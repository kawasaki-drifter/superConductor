#!/usr/bin/env sh
# MUTANT (G-CLD-revert-cld3-precondition) — CONTRACT §6 item 4 / §1 corollary CLD-3. Deletes ONLY the
# `leadDenotesEntity(sentence[:i]) && ` precondition the builder added for 24GROUND-P52, restoring a bare
# `secondDisjunctByFullName(sentence[i+1:], claimSet)` call with no gate on what `lead` actually is.
#
# This is narrower than gcld-revert-fix (item 1, which deletes the WHOLE mechanism (b) carve-out): this
# mutant leaves secondDisjunctByFullName's own call site in place and strips only the new precondition,
# so it isolates CLD-3's own companion fix from mechanism (b) itself.
#
# Verified against CODE, never comments: the anchor is the exact combined condition CLD-3's fix produced
# (ddb6c40b7 -- api/grounding/support.go:2756).
#
# PREDICTED EFFECT: G-CLD-ctl-fronted-adjunct-then-coord's two rows go RED (wrongly ADMITTED again, as
# CONTRACT §3 measured at this amendment before the fix) — a genuine fronted adjunct ("In early trials,")
# is mistaken for a coordinated entity's own name once more. G-CLD-second stays green: its own `lead`
# ("Sight Unit Small Arms") was never gated OUT by leadDenotesEntity in the first place
# (leadDenotesEntity("Sight Unit Small Arms") is true — it does not open with a frontedFramePrepositions
# entry), so removing the precondition changes nothing about whether secondDisjunctByFullName fires for
# that row. Every other arm (G-CLD-ctl-first/-either/-wrong-target-first/-wrong-target-second/
# -right-target-first) carries no comma-then-coordinated-acronym-pair shape that secondDisjunctByFullName
# recognises at all (CONTRACT §3), so none of them are reachable by this call site either way.
set -eu
s=api/grounding/support.go

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    text = f.read()

anchor = (
    "\tif leadDenotesEntity(sentence[:i]) && secondDisjunctByFullName(sentence[i+1:], claimSet) {\n"
    "\t\treturn false\n"
    "\t}\n"
)
n = text.count(anchor)
if n != 1:
    sys.stderr.write(
        "gcld-revert-cld3-precondition: expected the combined CLD-3 condition exactly once in " + path +
        "; found " + str(n) + ".\n        The fix has been reshaped — re-author this mutant.\n"
    )
    sys.exit(1)

replacement = (
    "\t// MUTANT gcld-revert-cld3-precondition: leadDenotesEntity precondition deleted\n"
    "\tif secondDisjunctByFullName(sentence[i+1:], claimSet) {\n"
    "\t\treturn false\n"
    "\t}\n"
)
text = text.replace(anchor, replacement, 1)

with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gcld-revert-cld3-precondition: leadDenotesEntity precondition deleted' "${s}"; then
    echo "gcld-revert-cld3-precondition: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if leadDenotesEntity(sentence\[:i\]) && secondDisjunctByFullName(sentence\[i+1:\], claimSet) {' "${s}"; then
    echo "gcld-revert-cld3-precondition: the precondition survived." >&2
    exit 1
fi
