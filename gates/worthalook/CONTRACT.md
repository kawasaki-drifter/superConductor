# `gates/worthalook` — the Tier-2 "worth a look" list, WIRED: the frozen contract

*Reviewer-authored FIRST, frozen against the docs before the endpoint exists. Scope + v2 checked
2026-07-27: this is IN base scope (docs/02 L3.5 "Proactivity Tier 2 — the pulled, ranked 'worth a look'
list; deterministic salience; each entry carries why it surfaced. Tier 3 is not built."; L5.2 "Ask ...
Carries the Tier-2 worth a look list: never pops, never alarms"). v2 built the ranker (worthalook.go);
v3's services/agent/salience.Rank already implements the deterministic ordering over generic record
envelopes. The unit is built; this wires it to a RUNTIME pull surface.*

## The contract (docs/01 §2.4, quoted)

- **PULLED, never pushed.** "A **pulled**, never-pushed 'worth a look' list ... The list has NO way to raise
  an interrupt. It changes only when read." ⇒ a GET pull endpoint. NOT streamed into an Ask answer, NOT a
  push. The operator asks for it; it never asks for the operator.
- **DETERMINISTIC salience.** "deterministic salience ordering" — the order is a pure function of the
  entries' own content (salience.Rank: recency-primary, ID tie-break), never a model ranking. Same record →
  same order.
- **EACH ENTRY CARRIES WHY.** "each entry carrying *why* it surfaced." An entry with no reason is a Tier-3
  alarm wearing a Tier-2 badge (salience.Surfaced.Why is non-empty by construction).
- **Top-K is L5.2's cut.** Rank orders ALL candidates; the presentation threshold (how many the operator
  sees) is the endpoint's concern, bounded.

## The frozen assertions

| id | assertion |
|---|---|
| **G-WAL-a** | GET /v1/worthalook is an authenticated read: no/blank token ⇒ 401; a valid token ⇒ 200 + a JSON list. |
| **G-WAL-b** | the list is drawn from the RECORD (store.Query) and each entry carries a non-empty `why` (never a bare id list). An empty record ⇒ `[]`, never `null`, never a fabricated entry. |
| **G-WAL-c** | the order is DETERMINISTIC + content-derived: the same record yields the identical order across calls; newest-first, ID tie-break (salience.Rank's guarantee, observed at the wire). |
| **G-WAL-d** | it is PULL-ONLY: the endpoint is GET (a POST/side-effecting verb is refused 405). The list has no push/interrupt channel — reading it is the only way its contents surface. |
| **G-WAL-e** | top-K is bounded: the endpoint never returns more than the presentation cap, even when the record holds more. |

## Holes (recorded)
- **Source = the whole record, ranked by recency.** v2 fed the list from an analytics/correlation layer
  (re-id/anomaly/absence) that is OUT of base scope (docs/00: perception/CV/tracking deferred). v3 ranks the
  GENERIC record instead — the honest base-product source. When a domain analytics pack exists, its signals
  become additional candidates; the ranker is unchanged.
- **`why` from the record's own fields.** salience.whySurfaced derives the reason from the envelope's own
  fields (recency/kind), not a model — deterministic, no fabrication.

## Change log
| Date | Change | Reason |
|---|---|---|
| 2026-07-27 | created | wire the built Tier-2 ranker to a pull surface (scope + v2 verified) |
