#!/usr/bin/env sh
# MUTANT (G-RFT-b) — a THIRD detector is wired to the publish site and no arm grades the error it
# publishes on.
#
# ⭐ THIS MUTANT ADDS CODE, AND IT HAS TO. G-RFT-b's property is NEGATIVE — *there is no ungraded
# publisher* — and 24MUT's law says a mutant for a negative property must ADD the thing, because the
# absence IS the shipped state and there is nothing to delete. Deleting a caller here would only make the
# census smaller and the arm would report INCONCLUSIVE (`missing`), which is a different verdict.
#
# THE STORY, AND IT IS THE ONE THE ARM'S OWN HEADER PREDICTS. `attestRecord` runs at store-install seams,
# so somebody adds the per-read verifier that TODO-24REC-P4-P5-builder.md §5 considered and rejected, or a
# health-check probe, or a zeroize preflight. Wiring it to `publishRecordFault` is the obviously right
# thing to do — that is the ONE place a verdict becomes published state, and its own comment says so. The
# new function publishes on `err != nil`, because that is the shorter code and because the guard twelve
# lines up is not visible from where it is being written. Nothing reds: G-RFT-a's matrix drives two
# detectors and knows nothing about a third, G-RFT-c drives the boot and the ingest seam and not this
# path, and the appliance ships with 24REC-P10 reinstated at a site the exam has never looked at.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS: the QUANTIFIER. CONTRACT.md §1 says the DETECTOR axis
# is *enumerated from the package, never hand-listed* (24SPILL-P43's law), and this arm is the enumeration.
# Its whole job is to red when the package grows a publisher the matrix does not drive.
#
# ⚠️ THE FUNCTION ADDED BELOW IS DELIBERATELY THE REJECTED DESIGN, publishing on `err != nil`, so that a
# reader of the RED sees the defect and not merely a name. It is never called — an uncalled method still
# compiles, and the census is over CALLS TO the publish site, which is what makes an unwired detector
# visible before it is wired rather than after.
#
# Verified against CODE: the anchor is the DECLARATION of publishRecordFault and of attestRecord, both
# matched as code (the `func (s *server)` receiver and the paren). The appended block is checked for by
# its own call expression after the edit, never by its comment.
set -eu
f=cmd/scd/main.go

if [ "$(grep -c 'func (s \*server) publishRecordFault(detected string, err error) {' "${f}")" -ne 1 ]; then
    echo "g-rft-b-a-third-detector-joins-the-publish-site-ungraded: publishRecordFault's declaration is" >&2
    echo "                                                         not in ${f} in the shape this mutant" >&2
    echo "                                                         appends beside. Re-author." >&2
    exit 1
fi
if [ "$(grep -c 's.publishRecordFault(' "${f}")" -ne 2 ]; then
    echo "g-rft-b-a-third-detector-joins-the-publish-site-ungraded: expected exactly 2 callers of the" >&2
    echo "                                                         publish site before this mutation;" >&2
    echo "                                                         found $(grep -c 's.publishRecordFault(' "${f}"). The census has" >&2
    echo "                                                         moved — re-author." >&2
    exit 1
fi

cat >> "${f}" <<'MUTANT_EOF'

// MUTANT (g-rft-b): the per-read verifier TODO-24REC-P4-P5-builder.md §5 rejected, wired to the one
// publish site — and publishing on `err != nil`, which is 24REC-P10 reinstated at a third detector.
func (s *server) attestRecordOnEveryRead(ctx context.Context, st *knowledge.Store) {
	if st == nil {
		return
	}
	if err := st.VerifyRecord(ctx); err != nil {
		s.publishRecordFault("a per-read verifier walked the record before serving it", err)
	}
}
MUTANT_EOF

if [ "$(grep -c 's.publishRecordFault(' "${f}")" -ne 3 ]; then
    echo "g-rft-b-a-third-detector-joins-the-publish-site-ungraded: the third caller is not in ${f} after" >&2
    echo "                                                         the append — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'func (s \*server) attestRecordOnEveryRead(ctx context.Context, st \*knowledge.Store) {' "${f}"; then
    echo "g-rft-b-a-third-detector-joins-the-publish-site-ungraded: the added declaration is not there —" >&2
    echo "                                                         the append landed somewhere else." >&2
    exit 1
fi
exit 0
