# Prepared: `docs/00-PRODUCT.md` decision-log row — the content guard becomes `granite3-guardian:8b`

Staged by the operator's session hand on his word in chat (2026-10-13 08:35: "go with Granite Guardian 8b").
This does NOT touch `docs/00-PRODUCT.md`. It is applied on the operator's word AFTER ledger row `24GUARD-P2`
is accepted, because the row below says "Proven" and nothing is proven yet.

## Why a row is needed

The 2026-07-27 row ("Content-refusal/redaction mechanism ratified") names the guard model:
*"Guard model: `llama-guard3:1b` via the `guard` capability"* and says *"categories still recorded"*.
The model changes, and one call to the new guard returns no category.

## Row to append to the decision log (fill the bracketed parts from the accepted gate, do not guess them)

| [date applied] | **Content guard model changed: `granite3-guardian:8b` replaces `llama-guard3:1b`.** Operator
decision (Dave, in chat, 2026-10-13 08:35) on licence grounds: the Llama 3.2 Community License's Acceptable
Use Policy prohibits military use; Granite Guardian is Apache-2.0 with no separate use policy and is already
named for the `guard` role in `01-ARCHITECTURE.md` §2. The mechanism ratified 2026-07-27 is unchanged —
placement, depth graduated by tier and destination, op-access lifts only the block, fail-degraded-and-visible.
What changes: the guard is asked whether the assembled answer is harmful (risk `harm`) and answers yes or no;
[one call names no category — state here what the accepted adapter records in place of categories]. Measured
before the decision on 320 texts (`ops/24MBOM-P2-guard-candidates-evidence/`): 10/10 known-bad caught, 0/10
clean flagged, 0/200 real answers and 0/100 corpus passages flagged, against 4/200 and 13/100 for the old
guard. Proven: [gate ids from `24GUARD-P2`'s acceptance]. Pinned by digest in the loadout:
`c8d7d5c76685d5fcb6f85421ff676c12fe7c7614cbe8139ff4158cf95bbd53c8`. |
