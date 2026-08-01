#!/usr/bin/env sh
# MUTANT (G-KSP-b) — 24SPILL-P7 ARM B AS IT SHIPPED: `Retrieve`'s OWN SCAN TAKES THE LOCATOR COLUMNS
# STRAIGHT INTO ITS INT FIELDS, AND `database/sql` FORMATS THE CELL.
#
# WHAT IT DOES. Removes the `intCell` indirection from the main scan and scans the three locator columns
# directly into `c.Locator.{Start,End,Page}` — three `int`s. Nothing else changes: same SELECT, same
# columns, same error wrapping, same acceptance (`intCell.Scan` deliberately mirrors `convertAssign`'s).
#
# WHY THAT IS A LEAK AND NOT A STYLE CHANGE. `database/sql`'s convertAssign composes THE OFFENDING COLUMN
# VALUE into a Scan error with `%q` whenever the destination is numeric, and formats nothing at all when the
# destination implements `sql.Scanner`. SQLite's declared types are affinities and not constraints, so an
# INTEGER-declared locator column holds whatever ingestion wrote to it. The error then reads
# `sql: Scan error on column index 5, name "loc_start": converting driver.Value type string ("…") to a int`
# — with the corpus cell inside the parentheses.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is what this frame contained until 2026-08-01, and the pressure to
# write it again is the ordinary one: a named type with a `Scan` method, three temporaries and three
# conversions, standing where `&c.Locator.Start` would do. It reads as an obvious simplification in any
# review that has not read `convertAssign` — which is precisely how the class was missed the first time.
# **The withholding one frame down is not violated by it, and that is what makes it invisible**: b51's
# `corpusReadError` still hides the chunk's identity everywhere it appears, and this frame fails BEFORE
# `chunkSources` is ever called, so there is no withholding on the path at all.
#
# WHERE IT COMES TO REST. `cmd/scd` logs the errors of this path whole (`verbs_prod.go:144`) and
# `cmd/superd` hands `cmd/scd` fd 1 and fd 2 pointing at `runDir/target.log` — plaintext, mode 0644, on the
# volume that carries the sealed store and OUTSIDE it, surviving a completed and honest zeroize.
#
# G-KSP-b must go RED, naming the three `corpus_chunk` locator columns. The per-source frame is untouched,
# so `corpus_chunk_source.loc_*` must stay CLEAN in the same matrix — the class has two frames and each is
# mutated on its own, because a gate green on a disjunction cannot say which arm it took (b50). The
# anti-vacuity clauses are untouched: the same 10 columns are discovered, the same 8 are poisoned, and the
# ordinary ask still returns chunks before anything is injected.
set -eu

perl -0777 -i -pe 's/\t\tvar start, end, page intCell\n\t\tif err := rows\.Scan\(&c\.ID, &c\.DocID, &c\.Text, &c\.Provenance, &c\.InjectionTag,\n\t\t\t&start, &end, &page, &c\.IngestID, &c\.IngestTime\); err != nil \{\n\t\t\treturn nil, fmt\.Errorf\("knowledge: retrieve scan: %w", err\)\n\t\t\}\n\t\tc\.Locator\.Start, c\.Locator\.End, c\.Locator\.Page = int\(start\), int\(end\), int\(page\)\n/\t\t\/\/ MUTANT gksp-b-main: the locator columns scanned straight into their int fields\n\t\tif err := rows.Scan(&c.ID, &c.DocID, &c.Text, &c.Provenance, &c.InjectionTag,\n\t\t\t&c.Locator.Start, &c.Locator.End, &c.Locator.Page, &c.IngestID, &c.IngestTime); err != nil {\n\t\t\treturn nil, fmt.Errorf("knowledge: retrieve scan: %w", err)\n\t\t}\n/' services/knowledge/store.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF EXECUTABLE LINES. `intCell`'s doc comment explains this defect at length and quotes the
# mechanism, so a grep for the words is satisfied by the fix's own account of what it replaced
# (`docs/04` #5) — the same way the sibling mutant's guard was measured failing at r49.
if ! perl -0777 -ne 'exit(/^\t+&c\.Locator\.Start, &c\.Locator\.End, &c\.Locator\.Page, &c\.IngestID, &c\.IngestTime\); err != nil \{/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gksp-b-the-main-scan-takes-the-cell-into-an-int: mutation did not apply — the main scan does not take" >&2
    echo "                                                the locator columns into int destinations" >&2
    exit 1
fi
if ! grep -qF '// MUTANT gksp-b-main: the locator columns scanned straight into their int fields' services/knowledge/store.go; then
    echo "gksp-b-the-main-scan-takes-the-cell-into-an-int: PARTIAL — the marker is absent, so Retrieve's main" >&2
    echo "                                                scan was not the thing edited" >&2
    exit 1
fi
# EXACTLY ONE FRAME MUST HAVE CHANGED. Both frames declare `var start, end, page intCell`; if this count is
# not 1 the mutation hit the wrong frame, or both, and the per-source arm would no longer be the untouched
# control this mutant's claim depends on.
n=$(grep -c 'var start, end, page intCell' services/knowledge/store.go || true)
if [ "$n" != "1" ]; then
    echo "gksp-b-the-main-scan-takes-the-cell-into-an-int: PARTIAL — $n frame(s) still scan through intCell," >&2
    echo "                                                expected exactly 1 (the per-source frame, untouched)" >&2
    exit 1
fi
# THE MECHANISM MUST SURVIVE. The claim is that ONE frame regressed while the fix is in place and working
# on the other; if `intCell` had gone entirely, a RED would be evidence for a different and easier
# proposition.
if ! grep -qF 'func (c *intCell) Scan(src any) error' services/knowledge/store.go; then
    echo "gksp-b-the-main-scan-takes-the-cell-into-an-int: precondition broken — intCell's Scan is gone, so the" >&2
    echo "                                                per-source frame is not the working control this" >&2
    echo "                                                mutant is measured against" >&2
    exit 1
fi
if ! grep -qF 'func corpusReadFailure(op, identity string, cause error) error' services/knowledge/store.go; then
    echo "gksp-b-the-main-scan-takes-the-cell-into-an-int: precondition broken — b51's identity withholding is" >&2
    echo "                                                gone, and this mutant claims the leak happens WITH it" >&2
    echo "                                                in place" >&2
    exit 1
fi
exit 0
