# A3 — cross-store routing: design note (proposal, not implementation)

Per DIRECTIVE: half a page, after A4's verdict. Ticket #7's own measured defect: a contextless mission
follow-up ("expand on the answer") retrieved into the appliance self-knowledge store and presented six
`measured` claims, undistinguished from mission grounding — because `queryAwareRetrieve`
(`cmd/scd/verbs_prod.go:207-214`) runs the appliance funnel **unconditionally, on every question**, and
simply concatenates its results into the same candidate pool the mission funnel contributes to. There is
no gate today; `storeAppliance`-tagged chunks compete for every rerank on equal footing with mission
chunks, weak mission retrieval included. This proposes the gate; it does not build it.

## How "appliance-directed" is determined

Reuse the shipped, measured machinery, not a new mechanism: `ExtractQuestionEntitiesFromCorpus`'s own
doc-identity path already answers "does this question name a specific document's identity" for mission
doc-scoping (C1). The appliance store's own identity is a small, FIXED, closed set — 10 known files
(`scripts/build-self-knowledge.sh`: `docs/00-PRODUCT.md` … `08-MODEL-BOUNDARY.md`, `README.md`) — so the
SAME `docIdentityTokens` matching already used for mission doc-scoping, run against this one fixed list
instead of the retrieved pool, is directly applicable: a question tokenizes the same way
(`docIdentityTokens(question)`), and if any token matches a token from the appliance's own 10-file
identity set, the question is appliance-directed. This needs no new corpus-scale census, no new corpus-
vocabulary harvesting — the appliance's own "vocabulary" IS its file list, known at compile/package time,
not something to be learned from retrieval the way mission entity vocabulary is. A small, curated set of
self-referential terms ("this appliance", "yourself", "your own architecture/design", "how do you work")
would need to be named alongside the file-identity match, the same closed-list-with-a-stated-cost
trade-off `frameOperators`/`scopeAdjunctHeads` already accept elsewhere in this codebase — not
speculative, but a real, acknowledged maintenance surface, named here rather than hidden.

## What happens to mixed questions

Per ticket #7's own governing invariant — "mission asks never silently ground in appliance docs" — the
gate should be **opt-in, not opt-out**: the appliance funnel runs ONLY when the detector above fires;
silence (no appliance-directed signal) means appliance-OFF, the safe default, because the measured failure
was silent leakage on a question with NO appliance signal at all (a bare "expand on the answer"). A
question that DOES carry an appliance-directed signal AND separately references mission content (e.g.
"does your own architecture doc agree with what the mission's report says about X") is not specially
detected as "mixed" — it simply passes the SAME single gate the appliance-directed signal already triggers,
and both funnels run exactly as they do today; `CitationStores` (already wire-shipped, docs/07 §... self-
knowledge corpus arc step 3) still tells the operator which store backs which claim. The gate's job is
narrower than "classify every question's intent" — it only needs to catch the FALSE-NEGATIVE-safe case
(no signal → mission-only) that ticket #7 measured failing twice; it does not need to arbitrate contested
or ambiguous mixed intent, which the existing per-claim store tagging already discloses correctly once
either funnel is allowed to run.

**Reviewer rules before code.** Not implemented, not scoped further here.
