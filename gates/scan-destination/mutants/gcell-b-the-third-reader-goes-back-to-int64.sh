#!/usr/bin/env sh
# MUTANT (G-CELL-b) — THE THIRD READER OF `record.seq` GOES BACK INTO A `*int64`.
#
# WHAT IT DOES. One word, in `Store.Query`'s row loop: `var seq intCell` becomes `var seq int64`. Nothing
# else moves — `seq` is only ever used as `%d` in the unmarshal error, so the product compiles, the record
# reads, `/v1/transparency` serves envelopes, and every other gate in the tree is untouched.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT AND NOT A PLANTED BUG. **It is not hypothetical: it is what the tree
# shipped until `da262d3c`, yesterday.** `85ccaf3b` routed the record path's stored cells through `intCell`
# at `walkChainFrom`, `carryRecord` and both anchor reads — and stopped at the file boundary. This reader
# lives in `store.go`, not `record_chain.go`, and it stayed a `*int64` through a fix, a report and a review
# that each believed the class had been swept. ⭐ A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS, AND A
# SWEEP THAT STOPS AT A FILE BOUNDARY TESTS IT ON PART OF THE CLASS. The mutation is the sweep stopping one
# file short, which is the ordinary way this defect arrives.
#
# WHAT THE GATE MUST SAY. `G-CELL-b` must go RED naming `Query` (`store.go`), the stored column `seq`, the
# destination `&seq`, and the type `int64` — with the error text `database/sql` composed in THIS run's own
# measurement beside it. Not "int64 is on a list": the matrix in part 1 must have measured `int64`
# disclosing, this run, through the product's driver.
#
# ⚠️ AND THE HALF THAT MAKES THE WIDENING LOAD-BEARING — MEASURE IT, DO NOT TAKE IT ON TRUST. `G-CELL-a`
# STAYS GREEN THROUGH THIS MUTATION. Its census asks its question only of functions whose own SQL names a
# CORPUS table; `Store.Query` selects from `record`, so `G-CELL-a` never sees this destination in either
# state. That is the whole reason `G-CELL-b` exists (§8, `REPORT-TRACKB-SEAL-S1.md`), and it is why this
# mutant is recorded against `b` and not against the unit generally: run it against `G-CELL-a` and the unit
# reports clean over a disclosed cell.
#
# ⚠️ WHY THIS IS NOT A `sql.Scanner` MUTATION. `gcell-c-a-scanner-that-delegates-to-database-sql` already
# covers the delegating-Scanner shape by EFFECT. This one covers the plainer and more common arrival: a
# destination that was never routed at all. They are different defects, and neither reds the other's gate.
set -eu

# THE ANCHOR IS THE DECLARATION, NOT THE COMMENT ABOVE IT. `store.go` carries ~25 lines of prose about this
# exact line; a pattern that could be satisfied by that prose would be `docs/04` #5 (H-r55-1: 421 of 574
# recorded mutants use an unanchored grep, and a comment satisfies it).
perl -0777 -i -pe 's/^\t\tvar seq intCell$/\t\tvar seq int64 \/\/ MUTANT gcell-b: the sweep stopped at the file boundary/m' services/knowledge/store.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
if ! perl -0777 -ne 'exit(/^\t\tvar seq int64 \/\/ MUTANT gcell-b/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-b-the-third-reader-goes-back-to-int64: mutation did not apply — Store.Query's row loop has" >&2
    echo "                                            no \`var seq int64\` declaration. The product line has" >&2
    echo "                                            moved (ROT), and this mutant certifies nothing." >&2
    exit 1
fi
if perl -0777 -ne 'exit(/^\t\tvar seq intCell$/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-b-the-third-reader-goes-back-to-int64: PARTIAL — a \`var seq intCell\` declaration is STILL" >&2
    echo "                                            present in store.go, so a second reader was added" >&2
    echo "                                            after this mutant was recorded and only one of them" >&2
    echo "                                            was mutated. Re-derive the anchor." >&2
    exit 1
fi
# PRECONDITION. The mutation must be the ONLY thing off the safe side. If `intCell` itself had gone, a RED
# would be evidence for a far easier proposition (the whole withholding mechanism deleted), and the census
# would be red about the locator destinations too — which is not what this mutant claims.
if ! grep -qF 'func (c *intCell) Scan(src any) error' services/knowledge/store.go; then
    echo "gcell-b-the-third-reader-goes-back-to-int64: precondition broken — intCell's Scan is gone, so this" >&2
    echo "                                            mutant is no longer the single-destination change it" >&2
    echo "                                            claims to be" >&2
    exit 1
fi
# AND THE OTHER TWO READERS OF THE SAME COLUMN MUST SURVIVE, for the same reason: the claim is that ONE
# member of the class is missed by a sweep, not that the sweep never happened.
if ! grep -qF 'var seq, timeNS intCell' services/knowledge/record_chain.go; then
    echo "gcell-b-the-third-reader-goes-back-to-int64: precondition broken — walkChainFrom's routed" >&2
    echo "                                            destinations are gone, so the surviving readers are no" >&2
    echo "                                            longer the control this mutant is measured against" >&2
    exit 1
fi
exit 0
