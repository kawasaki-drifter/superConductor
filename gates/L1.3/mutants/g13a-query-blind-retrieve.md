# mutant: g13a-query-blind-retrieve (24RET-P1 teeth)

Revert retrieveKnown to ignore the query-aware seam and fuse the boot snapshot at equal rank (the 24RET-P1
bug): set e.retrieve=nil path or FuseRRF(all cands). Against the provisioned grounding corpus, the coolant
question then grounds against a query-blind slice → the answer returns class=ungrounded ("not in the corpus")
→ tightened G1.3a FAILS (it requires measured|inferred). Restoring the query-aware store.Retrieve(Text:query)
→ class=measured, cited to coolant-spec.txt → green. Proven live on the box 2026-07-26: query-blind = ungrounded,
query-aware = measured. This is why 23-F2's tightening is the gate for 24RET-P1 — they close together.
