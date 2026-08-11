#!/usr/bin/env sh
# MUTANT (G-PRF-c, CONTRACT §4 §6) — 🚨 THE SURFACE THIS WHOLE UNIT READS ITS VERDICT FROM SERVES ONE ROW.
#
# `/v1/transparency` queries with `Limit: 1` instead of `knowledge.MaxLimit`. The store is whole, the record
# attests, every boot is healthy, the status code is 200 — and the mission's own history is four rows short on
# the wire.
#
# ⭐ WHY THIS IS THE MUTANT `G-PRF-c` OWES. `G-PRF-c` is the CONTROL arm: *an undamaged mission is unaffected,
# across a restart.* Its whole content is that the seeded rows are served, and served again after the box is
# made to ask its record afresh — which is what makes a red anywhere else in this unit attributable to the
# damage rather than to the seeding, the canary encoding, the restart, or the neutral working directory
# (`CONTRACT.md` §6). A truncating audit surface falsifies exactly that sentence, and nothing else in this unit
# is written to notice it as its own defect.
#
# ⭐⭐ AND IT IS THE DEFECT THE VERDICT MATERIAL IS CHOSEN AGAINST. `CONTRACT.md` §4: *"the SURVIVAL of the
# mission is read at the delivery surface … so 'the mission came back' is an observation of the mission's own
# content on the wire and not an arithmetic coincidence about a count."* This mutation is the box answering 200
# over a mission that is not all there — which is `gates/seal-repair` §2 P3's paid-for law (*a recovery graded
# by whether the box opens is not graded at all*) in its smallest form. An arm that read only the status code
# stays GREEN over it; every arm in this unit reads the canaries, so this one reds.
#
# WHY A REAL PERSON SHIPS THIS: it is a one-token pagination default on a JSON list route, of the kind added
# when a surface gets slow, and every other route, every verb, the record's own verifier and the whole seal
# path are untouched. `Query` is NEWEST-FIRST, so the response is not empty and not obviously wrong — it is a
# perfectly well-formed audit trail with the history quietly cut off.
#
# WHAT IT COSTS: `docs/00` §3 — the appliance's own transparency surface, reporting a truth that is missing
# four fifths of itself, with a 200.
set -eu
f=cmd/scd/main.go

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'entries, err := s.store.Load().Query(r.Context(), knowledge.Query{Limit: knowledge.MaxLimit})' "${f}")" -ne 1 ]; then
    echo "g-prf-c-the-audit-surface-truncates: handleTransparency's query — the read this unit takes every" >&2
    echo "    verdict from — is not in ${f} exactly once. Re-author this mutant against the surface as it is." >&2
    exit 1
fi

perl -0777 -i -pe 's/\Qentries, err := s.store.Load().Query(r.Context(), knowledge.Query{Limit: knowledge.MaxLimit})\E/entries, err := s.store.Load().Query(r.Context(), knowledge.Query{Limit: 1}) \/\/ MUTANT g-prf-c-the-audit-surface-truncates/' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if grep -qF 'entries, err := s.store.Load().Query(r.Context(), knowledge.Query{Limit: knowledge.MaxLimit})' "${f}"; then
    echo "g-prf-c-the-audit-surface-truncates: THE MUTATION DID NOT APPLY — the transparency read still asks" >&2
    echo "    for MaxLimit (docs/04 #3: a mutant that mutates nothing and reports success)." >&2
    exit 1
fi
if [ "$(grep -cF 'knowledge.Query{Limit: 1}) // MUTANT g-prf-c-the-audit-surface-truncates' "${f}")" -ne 1 ]; then
    echo "g-prf-c-the-audit-surface-truncates: the truncated read is not in ${f} exactly once." >&2
    exit 1
fi
# AND THE ROUTE MUST STILL BE THE ONE THE ARM READS, or the mutation has moved the surface instead of
# truncating it.
if ! grep -qF 'mux.HandleFunc("/v1/transparency", s.product(s.recordBacked(s.handleTransparency)))' "${f}"; then
    echo "g-prf-c-the-audit-surface-truncates: /v1/transparency is no longer served by handleTransparency" >&2
    echo "    behind recordBacked, so this mutant is no longer about the surface this unit measures." >&2
    exit 1
fi
if ! go build ./cmd/scd/ >/dev/null 2>&1; then
    echo "g-prf-c-the-audit-surface-truncates: the mutated binary DOES NOT COMPILE." >&2
    exit 1
fi
