# MBOM-ATTESTATION — per-model teacher-lineage attestation ledger

**ATTESTATION LEDGER — feeds a future signed MBOM; is NOT the sign-off. Sign-off is a reserved operator
act (`ops/conductor/ADDENDUM.md` §2 item 6).**

Ruled mechanism: `ops/conductor/DECISIONS-LOG.md` D-10 (delegated, 2026-09-20), closing `24LINEAGE-P1`'s
property-vs-proxy gap (`24LINEAGE-P5` item 5) — `scripts/lineage.sh` is a NAME denylist and cannot see an
excluded-taught model wearing a clean name (the Olmo 3 finding). This file is the row-per-rostered-model
ledger a census arm cross-references: a clean `ollama_tag`/`model` JSON binding with no matching
`ATTESTED:` row here is reported `un-attested` (`gates/lineage-census/CONTRACT.md` §9, `G-LIN-i`, gated
2026-09-20, gate-first, sitting `.pending-builder-fix` until the arm is built).

**The census checks presence and shape (an `ATTESTED: <name>` marker exists), never content — the same
split this project already trusts for `PROSPECTIVE:` citations (`gates/citation-routing`). A row's
CONTENT being true is a human read, sourced and dated below so that read is checkable.**

**Do NOT add a row for an excluded model.** `DENY` (`scripts/lineage.sh`) already catches excluded-family
bindings as violations; attesting one would be a false attestation, not a closure. A model with an
excluded distillation teacher stays OUT of this file until it either clears re-sighting or is removed
from every binding — its absence here is the mechanism working, not a gap to fill.

## Rows

`ATTESTED: gpt-oss:20b` — origin: OpenAI (US), Apache-2.0. Teacher-lineage: no Chinese-origin teacher
indicated in public model-card materials; primary roster model, `docs/01` §2.2a. Sighted: `docs/00` §6
2026-09-19 row (full-lineage rule authored against this roster). By: operator. Date: 2026-09-19.

`ATTESTED: gemma4:26b` — origin: Google (US), Apache-2.0 (a deliberate change from Gemma 3's custom
licence, confirmed across Google/Wikipedia/HF/llm-stats). Teacher-lineage: "built from Gemini 3 research"
per the documented Gemma 2/3 distilled-from-Gemini precedent; no Chinese-origin teacher indicated.
**Caveat carried from the sighting (`ops/conductor/AWAITING-OPERATOR.md` D-1): strong indicators sighted,
not the official Gemma 4 technical-report post-training-teacher line verbatim — confirm that before the
MBOM sign-off claims it; roster only Google's official checkpoint, not a third-party HF distill.** Sighted:
D-1, `ops/conductor/AWAITING-OPERATOR.md` (operator session, 2026-09-20). By: operator. Date: 2026-09-20.

## Change log

| date | change | reason |
|---|---|---|
| 2026-09-20 | created, two rows (`gpt-oss:20b`, `gemma4:26b`) | D-10's ruled mechanism; reviewer lane, per D-10's "any conductor lane may add a row when a model is rostered or its lineage is freshly sighted" |
