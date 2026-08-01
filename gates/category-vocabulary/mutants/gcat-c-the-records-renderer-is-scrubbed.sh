#!/usr/bin/env sh
# MUTANT (G-CAT-c) — THE WRONG FIX FOR `24REDACT-P4`, HALF TWO: SCRUB THE RECORD'S RENDERER.
#
# WHAT IT DOES. Removes `categories` from `recordWithheld`'s body — the row `/v1/transparency` serves. One
# key. The operator's `screened` SSE event is untouched and still carries them.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is the same cheapest answer to `24REDACT-P4` as its sibling, taken
# at the other end, and it is the MORE tempting one: the record is append-only, the row's own doc is anxious
# about disclosure ("THE WITHHELD TEXT NEVER ENTERS THE RECORD"), and a developer told that host-authored
# text is reaching a durable surface will reach for the durable surface first. It reads as prudence.
#
# WHAT IT ACTUALLY COSTS. The record is the appliance's account of what it did. A withheld row that records
# THAT a refusal happened but not UNDER WHAT CATEGORY is the audit trail losing the half `docs/01` calls its
# reason — and it is the divergence `recordWithheld`'s own doc forbids, run in the opposite direction from
# the sibling mutant: the operator was shown something the record does not say. The right fix removes the
# COMPOSITION where the value is born (b52's law), so that neither renderer has to be trusted.
#
# G-CAT-c must go RED naming the append-only record's withheld row as the destination that lost the
# category. The operator's SSE arm must stay GREEN in the same run — that is the discrimination, and it is
# why this unit has two mutants rather than one: a gate satisfied by either destination would be green here.
set -eu

perl -0777 -i -pe 's/\tbody, err := json\.Marshal\(map\[string\]any\{\n\t\t"withheld":   true,\n\t\t"note":       outcome\.Note,\n\t\t"categories": outcome\.Categories,\n/\t\/\/ MUTANT gcat-c-record: the record no longer keeps the category\n\tbody, err := json.Marshal(map[string]any{\n\t\t"withheld":   true,\n\t\t"note":       outcome.Note,\n/' cmd/scd/verbs.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF THE FUNCTION BODY, NOT OF THE FILE. `screenedEvent` sits ten lines above with an
# identically-spelled `"categories": outcome.Categories,` line, and `recordWithheld`'s own doc comment
# discusses what the row carries in prose — so a whole-file grep is satisfied by the half this mutant leaves
# alone, and a comment grep is satisfied by an explanation.
if ! grep -qF '// MUTANT gcat-c-record: the record no longer keeps the category' cmd/scd/verbs.go; then
    echo "gcat-c-the-records-renderer-is-scrubbed: mutation did not apply — recordWithheld was not edited" >&2
    exit 1
fi
if ! perl -0777 -ne 'exit(/func recordWithheld\((?:(?!\n\}\n).)*?"categories": outcome\.Categories,/s ? 1 : 0)' cmd/scd/verbs.go; then
    echo "gcat-c-the-records-renderer-is-scrubbed: PARTIAL — recordWithheld still composes the categories key" >&2
    exit 1
fi
# THE OPERATOR'S RENDERER MUST STILL CARRY IT — that is this mutant's untouched control, and without it the
# gate could not tell "one destination lost it" from "the value stopped existing".
if ! perl -0777 -ne 'exit(/func screenedEvent\([^)]*\) map\[string\]any \{(?:(?!\n\}).)*?"categories": outcome\.Categories,/s ? 0 : 1)' cmd/scd/verbs.go; then
    echo "gcat-c-the-records-renderer-is-scrubbed: precondition broken — the OPERATOR's renderer no longer" >&2
    echo "                                        carries the categories either, so this mutant is not" >&2
    echo "                                        measuring a divergence between the two destinations" >&2
    exit 1
fi
exit 0
