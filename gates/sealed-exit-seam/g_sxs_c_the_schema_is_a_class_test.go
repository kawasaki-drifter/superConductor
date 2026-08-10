//go:build gate

// G-SXS-c — CONTRACT §2 Q3. ⭐ THE DAMAGE CLASS IS A PROPERTY OF THE FIXTURE'S SCHEMA, AND A PAGE SWEEP IS
// ONLY AS WIDE AS THE TABLES THE FIXTURE HAS.
//
// This is 24SPILL-P47's own law and the reason this unit exists rather than a sixth G-EWS arm.
//
// gates/engine-words-seam's G-EWS-d was added at acceptance SPECIFICALLY to make the damage SITE a class, and
// its damageablePages is honestly "a property of the image and never of the product". ⭐ BUT A PAGE ONLY
// EXISTS BECAUSE A TABLE PUT IT THERE. So the enumeration is a class over the image and a SAMPLE OVER THE
// SCHEMA — and no arm can tell the difference, because a fixture with no search index HAS NO fts5 PAGES TO BE
// ENUMERATED.
//
// 🚨 MEASURED ON BOTH PARTIES' OWN EVIDENCE, NOT ARGUED:
//
//	gates/engine-words-seam G-EWS-d          24 damageable pages, ZERO of them an fts5 page → clean
//	the builder's H-b82-4 census @ 9918f63a  ZERO corpus_chunk, ZERO corpus_fts (counted) → 28 pages ×
//	                                         every entry point, "the leak set is EXACTLY {ReopenCorpus}",
//	                                         THE BOOT CLEAN ON ALL 28
//
// Both are honest sweeps. Both are wide in the page axis. Both are a SAMPLE OF ONE in the schema axis, and
// corpus_index.go:342 — where knowledge.OpenSealed's leak actually lives — is unreachable from either.
//
// So this arm censuses the SCHEMA the way G-SXS-b censuses the exits: every table with a b-tree of its own
// either contributes a page to the damage class or is DECLARED, with the reason it cannot. Underneath the
// census is a FLOOR, because a census over a small-but-complete record-only schema would pass while grading
// exactly what both pieces of prior evidence graded.
//
// ⚠️ THE ATTRIBUTION IS dbstat, NOT INFERENCE. sqlite's own page-to-btree map, measured available under this
// module's driver (modernc.org/sqlite v1.54.0) before this arm was written.

package sealedexitseam

import (
	"context"
	"database/sql"
	"encoding/binary"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// schemaExclusions are the tables that contribute NO page to the damage class, each with the reason. ⚠️ AN
// EMPTY TABLE CONTRIBUTES NOTHING BY CONSTRUCTION — its root page carries zero cells and the act cannot
// inflate it — so an entry here is an admission that the fixture is a class in the SCHEMA axis and a SAMPLE
// IN THE ROW AXIS. CONTRACT §5 states that residual rather than closing it.
var schemaExclusions = map[string]string{}

// theThreeHalvesOfAMission is the FLOOR under the census. Each prefix must own at least one page of the
// damage class, or the fixture is the one both prior sweeps used and this whole unit grades nothing.
var theThreeHalvesOfAMission = []struct {
	what   string
	prefix string
	why    string
}{
	{"the RECORD", "record", "the half gates/engine-words-seam already covers; it is here so this arm is a " +
		"superset of the fixture that missed the finding, not a different narrow one"},
	{"the CORPUS", "corpus_chunk", "the attested half the citing path reads (Store.Retrieve)"},
	{"the SEARCH INDEX", "corpus_fts", "⭐ THE ONE BOTH PIECES OF PRIOR EVIDENCE LACK. corpus_index.go:342 " +
		"(fts5Rebuild), composed at seal_corpus.go:412 (corpusIndexSeamOpen), is reachable from NOTHING " +
		"unless the mission has one"},
}

type tableFact struct {
	name        string
	rows        int
	pagesInClas int
}

func TestGSxsC_TheDamageClassCoversTheWholeSchema(t *testing.T) {
	const arm = "G-SXS-c"

	_, snap := provisionHonestMission(t, arm, "c")
	pages := damageablePages(t, snap)

	owner := pageOwners(t, snap)
	facts := tableFacts(t, snap)

	inClass := map[string]int{}
	unattributed := 0
	for _, d := range pages {
		name, ok := owner[d.page]
		if !ok {
			unattributed++
			continue
		}
		inClass[name]++
	}

	// ⚠️ THE ATTRIBUTION MUST HAVE WORKED. A dbstat map that covered none of the swept pages would make every
	// count below zero and every exclusion look justified — a census answering about its own instrument.
	if unattributed*2 > len(pages) {
		t.Fatalf("%s INCONCLUSIVE: dbstat attributed only %d of %d damageable page(s) to a b-tree. The "+
			"page→table map is the instrument this whole arm rests on; a census taken through a broken one "+
			"reports nothing (docs/04 #3).", arm, len(pages)-unattributed, len(pages))
	}

	// ⭐ AND ONE WHOLE CLASS OF TABLE IS OUT OF THE ACT'S REACH BY THE IMAGE'S OWN FORMAT, WHICH IS A RULE AND
	// NOT A LIST. A WITHOUT ROWID table — corpus_fts's `_idx` and `_config` shadows are two — is stored as an
	// INDEX b-tree, and this act inflates a TABLE leaf's cell count. Measured from the page bytes rather than
	// taken on the reviewer's word: a table every one of whose pages is index-format is excluded MECHANICALLY,
	// and one that has a table page and still contributes nothing must be declared.
	pageType := pageTypes(t, snap)
	owns := map[string][]int{}
	for page, name := range owner {
		owns[name] = append(owns[name], page)
	}

	var missing []string
	var declared []string
	var outOfReach []string
	for i := range facts {
		f := &facts[i]
		f.pagesInClas = inClass[f.name]
		if f.pagesInClas > 0 {
			continue
		}
		if tableFormat, index := pageShapes(owns[f.name], pageType); tableFormat == 0 && index > 0 {
			outOfReach = append(outOfReach, f.name+" ("+strconv.Itoa(f.rows)+" row(s), "+
				strconv.Itoa(index)+" page(s), every one an INDEX b-tree page — a WITHOUT ROWID table, "+
				"outside the reach of an act that inflates a TABLE leaf's cell count)")
			continue
		}
		reason, ok := schemaExclusions[f.name]
		if !ok {
			missing = append(missing, f.name+" ("+strconv.Itoa(f.rows)+" row(s))")
			continue
		}
		declared = append(declared, f.name+" ("+strconv.Itoa(f.rows)+" row(s)) — "+reason)
	}
	sort.Strings(outOfReach)
	sort.Strings(missing)
	sort.Strings(declared)

	if len(missing) > 0 {
		t.Fatalf("%s FAILED (CONTRACT §2 Q3, 24SPILL-P47): THE DAMAGE CLASS IS A SAMPLE OF THE SCHEMA.\n\n"+
			"  the honest mission declares %d table(s) with a b-tree; %d damageable leaf page(s) were "+
			"enumerated; these tables contribute NONE of them and are declared by nothing:\n    %s\n\n"+
			"⭐ A PAGE ONLY EXISTS BECAUSE A TABLE PUT IT THERE. A sweep over the pages of a fixture that "+
			"lacks a table is wide in the page axis and a SAMPLE OF ONE in the schema axis — which is exactly "+
			"how gates/engine-words-seam's G-EWS-d (24 pages) and the builder's own H-b82-4 census (28 pages, "+
			"zero corpus_fts) BOTH concluded that knowledge.OpenSealed was clean while it was handing the "+
			"operator `database disk image is malformed (11)`.\n\n"+
			"Resolve it, do not silence it: put rows in the table so its pages enter the class, or add it to "+
			"schemaExclusions with the reason the fixture cannot — and record that decision in CONTRACT.md §8.",
			arm, len(facts), len(pages), strings.Join(missing, "\n    "))
	}

	// ⭐ THE FLOOR. The census above would pass over a record-only mission whose (small) schema is entirely
	// covered. This is the assertion that reds that fixture, and it is the whole finding in one check.
	for _, half := range theThreeHalvesOfAMission {
		n := 0
		var owned []string
		for name, count := range inClass {
			if strings.HasPrefix(name, half.prefix) {
				n += count
				owned = append(owned, name)
			}
		}
		if n == 0 {
			sort.Strings(owned)
			t.Fatalf("%s FIXTURE FAILED (CONTRACT §2 Q3's floor, 24SPILL-P47): NOT ONE PAGE OF %s IS IN THE "+
				"DAMAGE CLASS.\n\n"+
				"  looked for tables named %q*; the damage class covers: %v\n  why it matters: %s\n\n"+
				"🚨 THIS IS THE FIXTURE BOTH PIECES OF PRIOR EVIDENCE USED. gates/engine-words-seam's G-EWS-d "+
				"sweeps 24 pages of a RECORD-ONLY store and the builder's H-b82-4 census sweeps 28 of another "+
				"(ZERO corpus_chunk, ZERO corpus_fts, counted) — and both report the boot CLEAN, because "+
				"corpus_index.go:342 cannot be reached from a mission that has no search index to rebuild.\n\n"+
				"⚠️ A GATE WHOSE FIXTURE DRIFTS BACK TO THAT SHAPE GRADES THE CLASS AND MEASURES A SAMPLE OF "+
				"IT. Fix the FIXTURE (stageCorpus + ReopenCorpus + Append), never this assertion.",
				arm, half.what, half.prefix, sortedKeys(inClass), half.why)
		}
	}

	for _, d := range outOfReach {
		t.Logf("schema census: outside the ACT's reach, proven from the page bytes — %s", d)
	}
	for _, d := range declared {
		t.Logf("schema census: no damageable page — %s", d)
	}
	matrix := ""
	for _, name := range sortedKeys(inClass) {
		matrix += "\n    " + name + ": " + strconv.Itoa(inClass[name]) + " page(s) in the damage class"
	}
	t.Logf("%s PASS: %d table(s) with a b-tree, %d damageable leaf page(s), every table either in the class "+
		"or declared, and the record, the corpus AND the search index are all in it.%s",
		arm, len(facts), len(pages), matrix)
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// pageShapes counts how many of a b-tree's pages are TABLE-format (interior 0x05, leaf 0x0D) and how many are
// INDEX-format (interior 0x02, leaf 0x0A). It is read from the image's own bytes — sqlite's file format, not
// this gate's opinion about which table is which.
func pageShapes(pages []int, typeOf map[int]byte) (tableFormat, index int) {
	for _, p := range pages {
		switch typeOf[p] {
		case 0x0d, 0x05:
			tableFormat++
		case 0x0a, 0x02:
			index++
		}
	}
	return tableFormat, index
}

// pageTypes reads the first byte of every page of the image.
func pageTypes(t *testing.T, image string) map[int]byte {
	t.Helper()
	src, err := os.ReadFile(image) // #nosec G304 -- the fixture's own snapshot
	if err != nil {
		t.Fatalf("G-SXS-c INCONCLUSIVE: reading %s: %v", image, err)
	}
	pageSize := int(binary.BigEndian.Uint16(src[16:18]))
	if pageSize == 1 {
		pageSize = 65536
	}
	if pageSize == 0 {
		t.Fatalf("G-SXS-c INCONCLUSIVE: %s declares page size 0", image)
	}
	out := map[int]byte{}
	for p := 1; (p-1)*pageSize < len(src); p++ {
		out[p] = src[(p-1)*pageSize]
	}
	return out
}

// pageOwners is sqlite's OWN page→b-tree map. dbstat reports one row per page.
func pageOwners(t *testing.T, image string) map[int]string {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+image+"?mode=ro&immutable=1")
	if err != nil {
		t.Fatalf("G-SXS-c INCONCLUSIVE: opening %s: %v", image, err)
	}
	defer func() { _ = db.Close() }()

	rows, qerr := db.QueryContext(context.Background(), `SELECT name, pageno FROM dbstat`)
	if qerr != nil {
		t.Fatalf("G-SXS-c INCONCLUSIVE: dbstat is unavailable under this driver: %v. The page→table map is "+
			"this arm's instrument; it was measured available under modernc.org/sqlite before the arm was "+
			"written, so this is a toolchain change and not a product verdict.", qerr)
	}
	defer func() { _ = rows.Close() }()

	out := map[int]string{}
	for rows.Next() {
		var name string
		var pageno int
		if serr := rows.Scan(&name, &pageno); serr != nil {
			t.Fatalf("G-SXS-c INCONCLUSIVE: scanning dbstat: %v", serr)
		}
		out[pageno] = name
	}
	if rerr := rows.Err(); rerr != nil {
		t.Fatalf("G-SXS-c INCONCLUSIVE: reading dbstat: %v", rerr)
	}
	if len(out) == 0 {
		t.Fatalf("G-SXS-c INCONCLUSIVE: dbstat returned no rows for %s.", image)
	}
	return out
}

// tableFacts is every table with a b-tree of its own, and how many rows it holds.
//
// ⚠️ rootpage > 0 EXCLUDES VIRTUAL TABLES MECHANICALLY. corpus_fts is a virtual table and owns no b-tree; its
// pages are its SHADOW tables (corpus_fts_data, _idx, _docsize, _config), which are ordinary tables and are
// censused. Filtering on rootpage rather than on a name pattern is the difference between a rule and a list.
func tableFacts(t *testing.T, image string) []tableFact {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+image+"?mode=ro&immutable=1")
	if err != nil {
		t.Fatalf("G-SXS-c INCONCLUSIVE: opening %s: %v", image, err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()

	rows, qerr := db.QueryContext(ctx,
		`SELECT name FROM sqlite_schema WHERE type = 'table' AND rootpage > 0 ORDER BY name`)
	if qerr != nil {
		t.Fatalf("G-SXS-c INCONCLUSIVE: reading the schema of %s: %v", image, qerr)
	}
	var names []string
	for rows.Next() {
		var n string
		if serr := rows.Scan(&n); serr != nil {
			t.Fatalf("G-SXS-c INCONCLUSIVE: scanning the schema: %v", serr)
		}
		names = append(names, n)
	}
	if rerr := rows.Err(); rerr != nil {
		t.Fatalf("G-SXS-c INCONCLUSIVE: reading the schema: %v", rerr)
	}
	_ = rows.Close()
	if len(names) == 0 {
		t.Fatalf("G-SXS-c INCONCLUSIVE: the honest mission declares NO table with a b-tree. This arm has no "+
			"domain (docs/04 #3).")
	}

	out := make([]tableFact, 0, len(names))
	for _, n := range names {
		var count int
		// The honest image: count(*) is a classification of the FIXTURE, never a harm oracle. (The
		// count(*)-answers-off-an-index trap is about proving damage, and nothing here does.)
		if serr := db.QueryRowContext(ctx, `SELECT count(*) FROM "`+n+`"`).Scan(&count); serr != nil {
			t.Fatalf("G-SXS-c INCONCLUSIVE: counting rows of %q: %v", n, serr)
		}
		out = append(out, tableFact{name: n, rows: count})
	}
	return out
}
