#!/usr/bin/env sh
# MUTANT (G-RTR-a) — A NEW WAY TO END THE STATE IS WIRED, AND NO ACT IN THE TABLE REACHES IT.
#
# ⭐⭐ THIS IS THE ARM'S WHOLE REASON TO EXIST, AND IT IS NOT HYPOTHETICAL — IT IS THE BUILDER'S OWN HOLE 2.
# `REPORT-24REC-P13` argues that the structural fix for this finding is what `24SPILL-P29` got: an
# operator-invoked mode that gives the box a THIRD act it can actually perform. The builder then says,
# correctly, that it could not build one, because it would be a NEW CLEARING SEAM and `rtrActs` is `gates/`.
# This mutant is that seam arriving anyway.
#
# WHY `cmd/scd/repair.go` AND NOT A NEW FILE. Because that is where it would actually be written. This file
# IS the precedent the builder cites: `24SPILL-P29`'s operator-invoked commitment repair, the act added to a
# box whose refusal named two remedies and neither returned the mission. A record repair is the same shape
# with the same reasoning, so it lands beside it — and the file is not one `rtrActs` maps any act to.
#
# WHAT IS ADDED. One method and one call to `attestRecord`, the shape a record-repair mode takes on its first
# commit. `G-RTR-b` cannot see it: that arm drives what the appliance SAYS, and a channel naming a new act in
# words no phrase set knows reads as naming nothing — which reds, but for the wrong reason and only once
# somebody writes the sentence. Only the CENSUS can see a retraction path that exists BEFORE anybody writes a
# sentence about it, which is the order these things actually happen in.
#
# WHY THE METHOD IS UNCALLED, AND WHY THAT IS THE STRONGER MUTANT. The arm censuses CALL SITES OF THE CLEARING
# WRITER, not what runs — deliberately, and for the same reason `G-RFR-a` censuses readers regardless of build
# tag. An uncalled repair mode is the exact state a half-finished operator facility is in when it is
# committed, and it must be caught THEN, not after somebody wires it to a flag. Go compiles an unused method,
# so the appliance ships with it — which this script asserts by BUILDING, not by arguing.
#
# ⚠️ A RED HERE IS THE HANDSHAKE, NOT A BUG REPORT (`CONTRACT.md` §7). The arm's own message says the fix is
# NOT to widen it: the reviewer adds the act to `rtrActs` with the phrases the appliance uses and the file of
# the seam, and `G-RTR-b` drives it. The builder cannot, because the table is `gates/`.
#
# 🚨 THE REVIEWER'S OWN ERROR, RECORDED HERE BECAUSE THE NEXT PERSON WILL MAKE IT. The first version of this
# mutant wrote a NEW file, `cmd/scd/record_recover.go`. The runner reported "the mutation changed nothing —
# a mutant bug, not a passing gate", and it was right: it detects change with `git diff HEAD`, and an
# UNTRACKED path is invisible to that. A mutant that creates a file is a NO-OP as far as this runner can see,
# however much source it wrote. Mutate a TRACKED file.
#
# ANCHOR: `repair.go`'s import block head and its LAST function's signature — structure, not prose
# (`REVIEW-r89`'s law: a mutant anchored on a sentence rots every time the sentence is edited, and this file
# is thirty lines of prose above ten of code). Its only dependency on `main.go` is `attestRecord`'s signature.
#
# EXPECTED RED: G-RTR-a — "1 seam(s) CLEAR the record fault and no act in rtrActs reaches them:
# repair.go:… in recoverRecord calls attestRecord".
set -eu
f=cmd/scd/repair.go

if grep -rqF -- 'recoverRecord' cmd/scd/; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: cmd/scd already contains 'recoverRecord', so this" >&2
    echo "    mutant cannot tell its own insertion from the product's. Re-author it under another name." >&2
    exit 1
fi
# The seam only exists if the clearing writer it calls does. Anchored on the SIGNATURE, not on prose.
n="$(grep -cF -- 'func (s *server) attestRecord(ctx context.Context, st *knowledge.Store) {' cmd/scd/main.go || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: attestRecord's signature is not what this mutant" >&2
    echo "    calls (found ${n}). The inserted seam would not compile — re-author it." >&2
    exit 1
fi
# repair.go must be a file this table maps NO act to, or the inserted seam would be claimed and the arm
# would be right to stay green. rtrActs maps main.go and provision_ingest.go.
case "${f}" in
    cmd/scd/main.go|cmd/scd/provision_ingest.go)
        echo "g-rtr-a-a-new-retraction-path-nobody-named: ${f} is a file rtrActs already maps an act to." >&2
        exit 1
        ;;
esac
n="$(grep -cF -- 'func repairMissionDEK(sealedPath, keyFile, missionID string, seCustody bool) ([]byte, error) {' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: ${f} does not end in the function this mutant appends" >&2
    echo "    after (found ${n}). Re-author the anchor." >&2
    exit 1
fi
if grep -qF -- '"context"' "${f}"; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: ${f} already imports context; this mutant adds it and" >&2
    echo "    would produce a duplicate import. Re-author." >&2
    exit 1
fi

# ⚠️ ONE LINE, AND NOT /x — the patterns carry literal spaces that /x would discard. The import goes in
# first; then the method is APPENDED, so no existing line in this file is touched.
perl -0pi -e 's{import \(\n\t"fmt"\n}{import (\n\t"context"\n\t"fmt"\n}s;' "${f}"
cat >> "${f}" <<'EOF'

// recoverRecord re-asks the record question over a store the operator has put right, so that a repair made
// underneath a running appliance is seen without a restart (24SPILL-P29's shape, for the record fault).
func (s *server) recoverRecord(ctx context.Context, st *knowledge.Store) {
	s.attestRecord(ctx, st)
}
EOF

# VERIFY AGAINST CODE. The census keys on a CALL SITE of the clearing writer, so it is the CALL that is
# checked — a mutant that wrote only a comment or only a signature would be a name pointing at nothing,
# which is `docs/04` #3 committed inside the mechanism built to catch it.
if ! grep -qF -- 's.attestRecord(ctx, st)' "${f}"; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: the new clearing seam was NOT written to ${f}." >&2
    exit 1
fi
if ! grep -qF -- 'func (s *server) recoverRecord(ctx context.Context, st *knowledge.Store) {' "${f}"; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: the enclosing function was NOT written to ${f}." >&2
    exit 1
fi
# AND IT MUST COMPILE. "The appliance ships with it" is the mutant's claim about a real defect; a seam that
# does not build is a broken tree, not a shippable one, and the red would be about the wrong thing.
if ! go build -o /dev/null ./cmd/scd; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: cmd/scd does not BUILD with the new seam. An unbuildable" >&2
    echo "    mutation is not the defect this mutant is about." >&2
    exit 1
fi
