#!/usr/bin/env sh
# MUTANT (G-CAT-c) — THE WRONG FIX FOR `24REDACT-P4`, HALF ONE: SCRUB THE OPERATOR'S RENDERER.
#
# WHAT IT DOES. Removes `categories` from `screenedEvent` — the `screened` SSE payload. One key. The record's
# withheld row is untouched and still carries them.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT, AND WHY IT IS THE ONE THIS UNIT MOST NEEDS TO CATCH. It is the
# cheapest available answer to `24REDACT-P4`: the row is about model-authored text riding out in
# `Categories`, and the smallest change that makes the operator's copy clean is to stop sending the field.
# It reads as a redaction improvement. What it actually does is REINSTATE THE DIVERGENCE `recordWithheld`'s
# own doc forbids — *"two renderings of one refusal, so the audit trail cannot say something different from
# what the operator was shown"* — while leaving the host's bytes in the append-only record, which is the leg
# that cannot be withdrawn. The right fix removes the COMPOSITION at the parse (b52's law), not the
# rendering at one destination, and `G-CAT-a` stays red through this mutation to say so.
#
# AND IT COSTS THE OPERATOR THE THING `docs/00` §6 GUARANTEES. Screening AWARENESS is the half op-access is
# defined as NOT disabling: "lifts ONLY the block, categories still recorded". An operator who is told an
# answer was withheld and not under what category has been given the refusal without its reason.
#
# G-CAT-c must go RED naming the operator's `screened` SSE event as the destination that lost the category.
# Its controls are untouched: the answer is still blocked (no `result`), a `screened` event still arrives,
# and `/v1/transparency` still serves the withheld row — so the red is the delivery clause and not a
# collapse of the harness.
set -eu

perl -0777 -i -pe 's/func screenedEvent\(outcome guard\.ScreenOutcome, depth guard\.ScreeningDepth\) map\[string\]any \{\n\treturn map\[string\]any\{\n\t\t"blocked":    true,\n\t\t"note":       outcome\.Note,\n\t\t"categories": outcome\.Categories,\n/func screenedEvent(outcome guard.ScreenOutcome, depth guard.ScreeningDepth) map[string]any {\n\t\/\/ MUTANT gcat-c-operator: the operator is no longer told the category\n\treturn map[string]any{\n\t\t"blocked":    true,\n\t\t"note":       outcome.Note,\n/' cmd/scd/verbs.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF THE FUNCTION BODY, NOT OF THE FILE. `recordWithheld` sits ten lines below and carries an
# identically-spelled `"categories": outcome.Categories,` line, so a whole-file grep for that string is
# satisfied by the OTHER renderer — which is precisely the half this mutant leaves alone.
if ! grep -qF '// MUTANT gcat-c-operator: the operator is no longer told the category' cmd/scd/verbs.go; then
    echo "gcat-c-the-operators-renderer-is-scrubbed: mutation did not apply — screenedEvent was not edited" >&2
    exit 1
fi
if ! perl -0777 -ne 'exit(/func screenedEvent\([^)]*\) map\[string\]any \{(?:(?!\n\}).)*?"categories"/s ? 1 : 0)' cmd/scd/verbs.go; then
    echo "gcat-c-the-operators-renderer-is-scrubbed: PARTIAL — screenedEvent still composes a categories key" >&2
    exit 1
fi
# THE OTHER RENDERER MUST STILL CARRY IT. The whole claim is that ONE destination was scrubbed and the
# divergence is the defect; if both had lost it, a RED would be evidence for a different proposition and the
# two-destination discrimination would be lost.
if ! perl -0777 -ne 'exit(/func recordWithheld\((?:(?!\n\}\n).)*?"categories": outcome\.Categories,/s ? 0 : 1)' cmd/scd/verbs.go; then
    echo "gcat-c-the-operators-renderer-is-scrubbed: precondition broken — the RECORD renderer no longer carries" >&2
    echo "                                          the categories either, so this mutant is not measuring a" >&2
    echo "                                          divergence between the two destinations" >&2
    exit 1
fi
exit 0
