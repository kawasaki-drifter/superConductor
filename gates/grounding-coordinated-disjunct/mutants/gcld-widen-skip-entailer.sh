#!/usr/bin/env sh
# MUTANT (G-CLD-widen-skip-entailer) — CONTRACT §6 item 2 / §1 corollary CLD-2. Simulates the exact wrong
# fix shape CLD-2 warns against: "a fix that satisfies the admit row below by admitting any claim that
# merely MENTIONS a list member's own words, regardless of which predicate or target it is paired with."
#
# The SHIPPED fix only clears dropsFrontedAdjunct's own objection (secondDisjunctByFullName returning
# true means "lead was not dropped, keep going") — the real Entailer.Entails call downstream (CONTRACT
# §3: this unit's admit/refuse split is MEASURED to require the real backend) is still what judges
# whether the claim's predicate/target pairing is correct. This mutant removes that downstream check for
# any sentence secondDisjunctByFullName recognises: it short-circuits straight to ADMIT once the
# coordinated-list match fires, the same way a careless implementation of "the claim names a list member"
# could have been wired as "the claim is correct" instead of "the claim was not dropped, ask the model."
#
# Verified against CODE, never comments: the anchor is sentenceBacks' own adjunctGuard-then-Entails call
# sequence (api/grounding/support.go) — the exact two lines every sibling real-backend gate (G-FRA, G-BKP,
# G-FPR) already depends on being unmolested.
#
# PREDICTED EFFECT: G-CLD-ctl-wrong-target-first/G-CLD-ctl-wrong-target-second go RED (wrongly admitted —
# both claims name a coordinated-list member of the SUSAT/SpecterOS sentence by full designation, paired
# with the WRONG target, and this mutant admits on that recognition alone). G-CLD-second/G-CLD-ctl-first/
# G-CLD-ctl-either stay green: all three are already correctly admitted today, so short-circuiting to
# ADMIT changes nothing about their verdict. G-CLD-ctl-right-target-first stays green for the same
# reason — it is already correctly admitted, untouched either way.
set -eu
s=api/grounding/support.go

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    text = f.read()

anchor = (
    "\tif !adjunctGuard(chunkText, claim) {\n"
    "\t\treturn false\n"
    "\t}\n"
    "\tlab, prob, err := v.Entailer.Entails(ctx, chunkText, claim)\n"
    "\tif err != nil {\n"
    "\t\tif errors.Is(err, ErrWouldTruncate) {\n"
    "\t\t\tmarkTruncated(ctx) // 24ENTAIL-P3: this sentence did not fit the entailer's window\n"
    "\t\t}\n"
    "\t\treturn false\n"
    "\t}\n"
    "\treturn lab == LabelEntailment && prob >= v.Threshold\n"
    "}\n"
)
n = text.count(anchor)
if n != 1:
    sys.stderr.write(
        "gcld-widen-skip-entailer: expected sentenceBacks' adjunctGuard/Entails sequence exactly once in " +
        path + "; found " + str(n) + ".\n        The fix has been reshaped — re-author this mutant.\n"
    )
    sys.exit(1)

replacement = (
    "\tif !adjunctGuard(chunkText, claim) {\n"
    "\t\treturn false\n"
    "\t}\n"
    "\t// MUTANT gcld-widen-skip-entailer: admit on bare list-member recognition, regardless of\n"
    "\t// predicate/target — skips the real semantic check CLD-2 requires.\n"
    "\tif i := strings.Index(chunkText, \",\"); i > 0 {\n"
    "\t\tif secondDisjunctByFullName(chunkText[i+1:], assertedSet(contentTokens(claim))) {\n"
    "\t\t\treturn true\n"
    "\t\t}\n"
    "\t}\n"
    "\tlab, prob, err := v.Entailer.Entails(ctx, chunkText, claim)\n"
    "\tif err != nil {\n"
    "\t\tif errors.Is(err, ErrWouldTruncate) {\n"
    "\t\t\tmarkTruncated(ctx) // 24ENTAIL-P3: this sentence did not fit the entailer's window\n"
    "\t\t}\n"
    "\t\treturn false\n"
    "\t}\n"
    "\treturn lab == LabelEntailment && prob >= v.Threshold\n"
    "}\n"
)
text = text.replace(anchor, replacement, 1)

with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gcld-widen-skip-entailer: admit on bare list-member recognition' "${s}"; then
    echo "gcld-widen-skip-entailer: mutation did not apply." >&2
    exit 1
fi
