#!/usr/bin/env sh
# MUTANT (G-CELL-c) — THE DEFECT BOTH CENSUSES IN THIS UNIT CLEAR BY NAME: AN IN-PACKAGE `sql.Scanner`
# THAT HANDS THE CELL BACK TO `database/sql`.
#
# WHAT IT DOES. `intCell.Scan`'s `case string:` branch — the branch this driver actually takes, because
# modernc/sqlite delivers a TEXT cell as a `driver.Value` of type `string` — stops calling the bespoke
# `parse` and delegates to `sql.NullInt64` instead. Six lines. `intCell` is still a `sql.Scanner`, still
# declared in `services/knowledge`, still named at every one of its call sites, still converts every
# well-formed cell to exactly the same integer, and `parse` is still there for the `[]byte` and default
# branches. Nothing about the shape of the code says anything is wrong.
#
# WHY IT IS A REAL, SHIPPABLE CHANGE AND NOT A PLANTED BUG. "Stop hand-rolling integer parsing; let
# `database/sql` do the conversion it already knows how to do" is an ordinary, well-motivated cleanup — it
# deletes a bespoke `strconv` path in favour of the standard library, which is the direction a reviewer
# normally pushes. Anyone making it would check that `intCell` still implements `sql.Scanner` (it does) and
# that the class rule still holds (`24SPILL-P8`: *"a string or a `sql.Scanner`"* — it does).
#
# ⚠️ AND THE RULE IS FALSE IN EXACTLY THIS DIRECTION, WHICH `G-CELL-b`'s MEASUREMENT PRINTS EVERY RUN:
# `sql.NullInt64`, `sql.NullInt32`, `sql.NullBool` and `sql.NullFloat64` all implement `sql.Scanner` and
# all compose the cell verbatim into their Scan error. ⭐ A MEASUREMENT OF ONE IMPLEMENTATION IS NOT A
# MEASUREMENT OF AN INTERFACE.
#
# ⚠️ THE HALF THAT MAKES THIS UNIT NEED A THIRD GATE: `G-CELL-a` STAYS GREEN THROUGH THIS MUTATION, AND SO
# DOES `G-CELL-b`'s VERDICT ON EVERY DESTINATION THIS TOUCHES. Both are censuses over the destination's
# TYPE, and the type has not changed: `intCell` is a `Scan`-carrying named type in the package before and
# after, so both censuses clear it, before and after. Only a gate that POISONS THE CELL AND READS WHAT
# COMES BACK can see the difference. That is this gate, and this mutant is the whole argument for it.
#
# G-CELL-c must go RED, naming the corpus locator columns (`loc_start`/`loc_end`/`loc_page`) and the record
# columns carried by `intCell` as DISCLOSED, via `Retrieve` and `VerifyRecord`.
set -eu

perl -0777 -i -pe 's/\tcase string:\n\t\treturn c\.parse\(v\)\n/\tcase string:\n\t\t\/\/ MUTANT gcell-c: let database\/sql do the conversion instead of hand-rolling it.\n\t\tvar n64 sql.NullInt64\n\t\tif err := n64.Scan(v); err != nil {\n\t\t\treturn err\n\t\t}\n\t\t*c = intCell(n64.Int64)\n\t\treturn nil\n/' services/knowledge/store.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF EXECUTABLE LINES, ANCHORED. `intCell`'s doc comment, `corpusReadError`'s and this unit's
# CONTRACT all discuss `sql.NullInt64` and delegation at length; an unanchored grep for the words is
# satisfied by the EXPLANATION of the defect rather than by the defect (`docs/04` #5, `H-r55-1`).
if ! perl -0777 -ne 'exit(/^\t\tvar n64 sql\.NullInt64$/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-c-a-scanner-that-delegates-to-database-sql: mutation did not apply — intCell's string branch" >&2
    echo "                                                 does not delegate" >&2
    exit 1
fi
if ! perl -0777 -ne 'exit(/^\t\t\*c = intCell\(n64\.Int64\)$/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-c-a-scanner-that-delegates-to-database-sql: PARTIAL — the delegation was inserted but the" >&2
    echo "                                                 value is never assigned, so a WELL-FORMED cell now" >&2
    echo "                                                 reads as zero and the product is broken rather" >&2
    echo "                                                 than plausibly refactored" >&2
    exit 1
fi
if perl -0777 -ne 'exit(/^\tcase string:\n\t\treturn c\.parse\(v\)$/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-c-a-scanner-that-delegates-to-database-sql: PARTIAL — the original parse call is still the" >&2
    echo "                                                 string branch, so both paths are present and the" >&2
    echo "                                                 mutation proves nothing" >&2
    exit 1
fi
# THE PRECONDITION THE MUTANT'S WHOLE ARGUMENT RESTS ON: intCell must still BE a sql.Scanner declared in
# this package, because the claim is that the censuses clear it before and after. If Scan had gone, a RED
# would be evidence for a far easier proposition (a destination that stopped being a Scanner at all).
if ! grep -qF 'func (c *intCell) Scan(src any) error' services/knowledge/store.go; then
    echo "gcell-c-a-scanner-that-delegates-to-database-sql: precondition broken — intCell no longer carries a" >&2
    echo "                                                 Scan method, so it is not the in-package" >&2
    echo "                                                 sql.Scanner the censuses clear" >&2
    exit 1
fi
# And the withholding message must still be IN THE FILE, unreached. The defect is a reachability change,
# not a deletion: if the fix's text were gone too, this would be the ordinary "delete the fix" mutant and
# would say nothing about a census that clears a name.
if ! grep -qF 'this stored cell is not an integer' services/knowledge/store.go; then
    echo "gcell-c-a-scanner-that-delegates-to-database-sql: PARTIAL — the withholding message was removed as" >&2
    echo "                                                 well, which makes this a deletion mutant rather" >&2
    echo "                                                 than the unreachable-fix one it claims to be" >&2
    exit 1
fi
exit 0
