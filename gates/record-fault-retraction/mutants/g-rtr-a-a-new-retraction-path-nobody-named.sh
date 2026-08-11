#!/usr/bin/env sh
# MUTANT (G-RTR-a) — A NEW WAY TO END THE STATE IS WIRED, AND NO ACT IN THE TABLE REACHES IT.
#
# ⭐⭐ THIS IS THE ARM'S WHOLE REASON TO EXIST, AND IT IS NOT HYPOTHETICAL — IT IS THE BUILDER'S OWN HOLE 2.
# `REPORT-24REC-P13` argues that the structural fix for this finding is what `24SPILL-P29` got: an
# operator-invoked mode that gives the box a THIRD act it can actually perform (`services/knowledge/
# seal_repair.go`, `-repair-commitment`). The builder then says, correctly, that it could not build one
# because it would be a NEW CLEARING SEAM and `rtrActs` is `gates/`. This mutant is that seam arriving anyway.
#
# WHAT IS ADDED. One file, one method, one call to `attestRecord` — the shape a record-repair mode takes on
# its first commit. `G-RTR-b` cannot see it: that arm drives what the appliance SAYS, and a channel naming a
# new act in words no phrase set knows reads as naming nothing (which reds, but for the wrong reason and only
# once the sentence changes). Only the CENSUS can see a retraction path that exists before anybody writes a
# sentence about it — which is the order these things actually happen in.
#
# WHY THE METHOD IS UNCALLED, AND WHY THAT IS THE STRONGER MUTANT. The arm censuses CALL SITES OF THE CLEARING
# WRITER, not what runs — deliberately, and for the same reason `G-RFR-a` censuses readers regardless of build
# tag. An uncalled repair mode is the exact state a half-finished operator facility is in when it is
# committed, and it must be caught THEN. Go compiles an unused method, so the appliance ships with it.
#
# ⚠️ A RED HERE IS THE HANDSHAKE, NOT A BUG REPORT (`CONTRACT.md` §7). The arm's own message says the fix is
# NOT to widen it: the reviewer adds the act to `rtrActs` with the phrases the appliance uses and the file of
# the seam, and `G-RTR-b` drives it. The builder cannot, because the table is `gates/`.
#
# ANCHOR: a NEW FILE, so nothing in `cmd/scd/main.go` is touched and this mutant cannot rot against a reword
# of the sentences the other seven grade. Its only dependency on the product is `attestRecord`'s signature.
#
# EXPECTED RED: G-RTR-a — "1 seam(s) CLEAR the record fault and no act in rtrActs reaches them:
# record_recover.go:… in recoverRecord calls attestRecord".
set -eu
f=cmd/scd/record_recover.go

if [ -e "${f}" ]; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: ${f} already exists, so this mutant cannot tell its" >&2
    echo "    own insertion from the product's. Re-author it under another name." >&2
    exit 1
fi
if grep -rqF -- 'recoverRecord' cmd/scd/; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: cmd/scd already contains 'recoverRecord'. Re-author." >&2
    exit 1
fi
# The seam only exists if the clearing writer it calls does. Anchored on the SIGNATURE, not on prose.
n="$(grep -cF -- 'func (s *server) attestRecord(ctx context.Context, st *knowledge.Store) {' cmd/scd/main.go || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: attestRecord's signature is not what this mutant" >&2
    echo "    calls (found ${n}). The inserted seam would not compile — re-author it." >&2
    exit 1
fi

cat > "${f}" <<'EOF'
package main

import (
	"context"

	"superconductor/services/knowledge"
)

// recoverRecord re-asks the record question over a store the operator has put right, so that a repair made
// underneath a running appliance is seen without a restart.
func (s *server) recoverRecord(ctx context.Context, st *knowledge.Store) {
	s.attestRecord(ctx, st)
}
EOF

# VERIFY AGAINST CODE. The census keys on a CALL SITE of the clearing writer, so it is the call that is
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
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-a-a-new-retraction-path-nobody-named: ${f} does not parse after the mutation." >&2
    exit 1
fi
