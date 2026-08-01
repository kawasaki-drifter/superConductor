#!/usr/bin/env sh
# MUTANT (G-KSP-b) — 24SPILL-P7 ARM A AS IT SHIPPED: THE PER-SOURCE SCAN TAKES THE LOCATOR COLUMNS INTO
# INTS, AND THE DISCLOSED CELL LANDS IN THE SAME LINE AS THE WITHHELD IDENTITY.
#
# WHAT IT DOES. Removes the `intCell` indirection from `chunkSources` and scans the three per-source locator
# columns directly into `sr.Locator.{Start,End,Page}`. `Retrieve`'s main scan is untouched.
#
# ⚠️ THIS IS THE ARM WHERE THE FIX THAT SHIPPED IS WORKING PERFECTLY AND STANDING NEXT TO THE LEAK. This
# frame is the one b51 repaired: `corpusReadFailure` withholds the chunk's identity behind an `opaque.Ref`,
# and the error renders as
#
#     knowledge: loading the per-source locators of a chunk [mission-derived value withheld (24SPILL-P1):
#     7 bytes, 1 line(s), handle=…]: sql: Scan error on column index 1, name "loc_start": converting
#     driver.Value type string ("…THE CORPUS CELL…") to a int: invalid syntax
#
# — the withheld identity and the disclosed cell in ONE LINE, which is what prover pass 82 measured. Nothing
# about the withholding is broken by this mutation, and that is exactly why the defect survived a round: a
# reviewer greps for the mechanism, finds it, and reads the line as protected. **A PERIMETER DRAWN AROUND A
# KIND OF VALUE IS BLIND TO THE SAME BYTES IN ANOTHER ROLE.**
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. Same pressure as the main-scan mutant: three temporaries, three
# conversions and a named type standing where `&sr.Locator.Start` would do. It is what this function
# contained until 2026-08-01. And it is the frame a "cleanup" is most likely to hit, because the reason for
# the indirection here is documented one screen away, on a type, rather than at the call.
#
# AND IT IS ALSO THE ARM `G-KSP-a` IS GREEN OVER, WHICH IS THE REASON THIS IS A SECOND GATE. `G-KSP-a` drives
# 16 faults and asks whether the error names the CHUNK, searching for identifiers harvested from the ordinary
# ask. **A gate that asserts an IDENTITY is absent is satisfied by a line that discloses a CELL.** With this
# mutation applied, `G-KSP-a` must stay GREEN — the identity really is withheld — and `G-KSP-b` must go RED.
#
# G-KSP-b must go RED, naming the three `corpus_chunk_source` locator columns; `corpus_chunk.loc_*` must
# stay CLEAN in the same matrix, because the main-scan frame is untouched.
set -eu

perl -0777 -i -pe 's/\t\tvar start, end, page intCell\n\t\tif err := rows\.Scan\(&sr\.DocID, &start, &end, &page\); err != nil \{\n\t\t\treturn nil, corpusReadFailure\(op, chunkID, err\)\n\t\t\}\n\t\tsr\.Locator\.Start, sr\.Locator\.End, sr\.Locator\.Page = int\(start\), int\(end\), int\(page\)\n/\t\t\/\/ MUTANT gksp-b-src: the per-source locator columns scanned straight into their int fields\n\t\tif err := rows.Scan(&sr.DocID, &sr.Locator.Start, &sr.Locator.End, &sr.Locator.Page); err != nil {\n\t\t\treturn nil, corpusReadFailure(op, chunkID, err)\n\t\t}\n/' services/knowledge/store.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
if ! perl -0777 -ne 'exit(/^\t+if err := rows\.Scan\(&sr\.DocID, &sr\.Locator\.Start, &sr\.Locator\.End, &sr\.Locator\.Page\); err != nil \{/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gksp-b-the-per-source-scan-takes-the-cell-into-an-int: mutation did not apply — the per-source scan" >&2
    echo "                                                      does not take the locators into int destinations" >&2
    exit 1
fi
if ! grep -qF '// MUTANT gksp-b-src: the per-source locator columns scanned straight into their int fields' services/knowledge/store.go; then
    echo "gksp-b-the-per-source-scan-takes-the-cell-into-an-int: PARTIAL — the marker is absent, so chunkSources" >&2
    echo "                                                      was not the thing edited" >&2
    exit 1
fi
# EXACTLY ONE FRAME MUST HAVE CHANGED — the main scan is this mutant's untouched control.
n=$(grep -c 'var start, end, page intCell' services/knowledge/store.go || true)
if [ "$n" != "1" ]; then
    echo "gksp-b-the-per-source-scan-takes-the-cell-into-an-int: PARTIAL — $n frame(s) still scan through" >&2
    echo "                                                      intCell, expected exactly 1 (the main scan)" >&2
    exit 1
fi
# THE IDENTITY WITHHOLDING MUST SURVIVE — the whole claim of this mutant is that the cell leaks THROUGH a
# working `corpusReadError`, in the same line as the withheld identity.
if ! grep -qF 'ref: opaque.Wrap(identity)' services/knowledge/store.go; then
    echo "gksp-b-the-per-source-scan-takes-the-cell-into-an-int: precondition broken — the read path's failure" >&2
    echo "                                                      type no longer wraps the identity in core/opaque" >&2
    exit 1
fi
if ! grep -qF 'func (c *intCell) Scan(src any) error' services/knowledge/store.go; then
    echo "gksp-b-the-per-source-scan-takes-the-cell-into-an-int: precondition broken — intCell's Scan is gone," >&2
    echo "                                                      so the main scan is not the working control this" >&2
    echo "                                                      mutant is measured against" >&2
    exit 1
fi
exit 0
