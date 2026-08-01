#!/usr/bin/env sh
# MUTANT (G-CELL-a) — THE CLASS'S NEXT MEMBER ARRIVES: A CORPUS COLUMN THAT READS NATURALLY AS A FLAG,
# SCANNED INTO A `*bool`.
#
# WHAT IT DOES. The per-source read gains one derived column — `loc_page > 0 AS is_paginated` — `SourceRef`
# gains a `HasPage bool`, and the scan takes the new column into it. Three lines, valid SQL against the
# schema that exists today, and the product still works: the ordinary ask still returns chunks and their
# citations.
#
# WHY IT IS A REAL, SHIPPABLE CHANGE AND NOT A PLANTED BUG. `24SPILL-P8` names this exact arrival in
# advance: *"a corpus column that reads naturally as a flag — `is_redacted`, `ocr_verified`, `has_table` —
# scanned into a `*bool` is a member a builder consulting `intCell`'s comment would CORRECTLY clear, because
# a bool is not numeric"*. A caller wanting to know whether a source has a page anchor without inspecting
# the locator is an ordinary request, and the author would read the frozen class rule — *"whenever the
# destination is NUMERIC"* — and correctly conclude that a bool needs no withholding.
#
# AND THE RULE IS FALSE, WHICH THIS GATE'S OWN MEASUREMENT PRINTS EVERY RUN. `*bool` does not go through
# `convertAssign`'s reflection branch; it goes through `driver.Bool.ConvertValue`, which composes the cell
# with `%v`. The stated rule names one composer and there are two. Measured by the prover against this
# driver: `sql: Scan error … sql/driver: couldn't convert "SECRET-CELL-VALUE-…" into type bool` — the cell,
# disclosed, from a destination the rule clears.
#
# ⚠️ AND THE HALF THAT MAKES THIS UNIT WORTH ITS OWN DIRECTORY: `gates/knowledge-spill` `G-KSP-b` STAYS
# GREEN THROUGH THIS MUTATION. That gate poisons the columns of today's schema and asks what the error
# discloses; the new destination reads a DERIVED value (`loc_page > 0`), which SQLite evaluates to an
# integer whatever the underlying cell holds, so no poisoned cell can reach the bool and the effect gate is
# honest and silent. **A gate cannot fail on a member of a class that has no instance yet.** This gate is
# over the RULE, and it fails on the destination the day it appears — which is the day the silent failure
# would otherwise begin.
#
# G-CELL-a must go RED, naming `chunkSources`'s new destination as OFF THE SAFE SIDE (`bool`). The
# measurement half is untouched (`*string` and `sql.Scanner` still clean, something still discloses), and
# the census still finds the corpus read path.
set -eu

perl -0777 -i -pe 's/\t\t`SELECT doc_id, loc_start, loc_end, loc_page\n\t\t   FROM corpus_chunk_source WHERE chunk_id = \? ORDER BY seq`, chunkID\)/\t\t`SELECT doc_id, loc_start, loc_end, loc_page, loc_page > 0 AS is_paginated\n\t\t   FROM corpus_chunk_source WHERE chunk_id = ? ORDER BY seq`, chunkID) \/\/ MUTANT gcell-a/' services/knowledge/store.go

perl -0777 -i -pe 's/\t\tif err := rows\.Scan\(&sr\.DocID, &start, &end, &page\); err != nil \{/\t\tif err := rows.Scan(&sr.DocID, &start, &end, &page, &sr.HasPage); err != nil { \/\/ MUTANT gcell-a/' services/knowledge/store.go

perl -0777 -i -pe 's/type SourceRef struct \{\n\tDocID   string\n\tLocator Locator\n\}/type SourceRef struct {\n\tDocID   string\n\tLocator Locator\n\t\/\/ MUTANT gcell-a: does this source carry a page anchor? Read straight off the query.\n\tHasPage bool\n}/' services/knowledge/store.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF EXECUTABLE LINES. `intCell`'s doc comment and this unit's contract both discuss bool
# destinations at length; a grep for the words is satisfied by an explanation of the defect rather than by
# the defect (`docs/04` #5).
if ! perl -0777 -ne 'exit(/^\t+if err := rows\.Scan\(&sr\.DocID, &start, &end, &page, &sr\.HasPage\); err != nil \{/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-a-a-column-that-reads-as-a-flag: mutation did not apply — the per-source scan has no bool" >&2
    echo "                                      destination" >&2
    exit 1
fi
if ! perl -0777 -ne 'exit(/^\tHasPage bool$/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-a-a-column-that-reads-as-a-flag: PARTIAL — the field was not added, so the scan will not" >&2
    echo "                                      compile and the gate would red on a build error rather than" >&2
    echo "                                      on the census" >&2
    exit 1
fi
if ! grep -qF 'loc_page > 0 AS is_paginated' services/knowledge/store.go; then
    echo "gcell-a-a-column-that-reads-as-a-flag: PARTIAL — the column was not added to the query, so the scan" >&2
    echo "                                      fails at RUNTIME (column count) and the product is broken" >&2
    echo "                                      rather than plausibly extended" >&2
    exit 1
fi
# THE FIX THIS UNIT'S SIBLING SHIPPED MUST SURVIVE. The claim is that a NEW destination arrives outside the
# frozen rule while the rule's own call sites are all still correct; if intCell had gone, a RED would be
# evidence for a much easier proposition.
if ! grep -qF 'func (c *intCell) Scan(src any) error' services/knowledge/store.go; then
    echo "gcell-a-a-column-that-reads-as-a-flag: precondition broken — intCell's Scan is gone, so the existing" >&2
    echo "                                      locator destinations are no longer the safe control this" >&2
    echo "                                      mutant is measured against" >&2
    exit 1
fi
exit 0
