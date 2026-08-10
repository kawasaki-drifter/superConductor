//go:build gate

// G-EWS-d — CONTRACT §2 P7. THE DAMAGE SITE IS A CLASS TOO, AND G-EWS-a's IS A HAND-WRITTEN LIST OF TWO.
//
// ⭐ THIS ARM WAS ADDED AT ACCEPTANCE, AND THE REASON IS RECORDED IN REVIEW-r82 AND CONTRACT §8 (2). It is
// the one case docs/03 §4 allows — the acceptance itself exposed a hole in this unit, and the hole is this
// unit's OWN LAW at ninety degrees. G-EWS-a REFLECTS over the entry points (§2 P3, the reviewer's own
// change-log 1 (ii)) and then hand-lists the PAGES. A property quantified over a product of two sets needs
// BOTH to be classes; 24SPILL-P43's law does not care which axis is sampled.
//
// 🚨 AND IT IS NOT AN ARGUMENT — IT WAS MEASURED, TWICE, BY TWO PARTIES.
// REPORT-engine-words-seam-builder.md §5 measured that Store.InstallAnchorKey off the seam leaves ALL THREE
// ARMS GREEN while it hands the operator
//
//	record keyed-marker read: database disk image is malformed (11)
//
// on the page record_keyed lives on — a page neither of G-EWS-a's two sites touches — on EVERY OPEN OF EVERY
// KEYED STORE, which is every boot of every sealed mission. The reviewer re-measured it independently at
// acceptance before writing this arm: the owed mutation applied, `go build ./cmd/scd` clean,
// `go test -tags gate ./gates/engine-words-seam/` still `ok`. The mutant that grades this arm is
// mutants/g-ews-d-the-anchor-key-install-comes-off-the-seam.sh and it is the BUILDER'S, per CONTRACT §6.5.
//
// ⚠️ WHAT THIS ARM IS NOT. It does not replace G-EWS-a. G-EWS-a's two sites are PROVEN DIFFERENT by an
// exclusion clause (§4's table) and that is a stronger statement about those two pages than this arm makes
// about any page. This one is WIDER AND SHALLOWER: it takes every leaf page the act can damage at all, and
// asks only the one question docs/00 §5 asks. Both halves are wanted.
package enginewordsseam

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"
)

// sweepPageLimit bounds the sweep. It is a FIXTURE bound and not a product one: the honest 60-row record of
// this unit's fixture has far fewer damageable leaf pages than this, and if that ever stops being true the
// arm says so rather than silently grading a prefix. ⚠️ NO SILENT CAPS — a truncated sweep that reported
// "clean" would read as "covered everything" when it did not.
const sweepPageLimit = 200

// damage is one page's worth of the act: the file offset of a leaf page's cell-count field, and the value to
// write there.
type damage struct {
	page   int
	offset int64
	was    uint16
	now    uint16
}

// damageablePages enumerates EVERY leaf table b-tree page of an image whose cell count the two-byte act can
// inflate. It is the same predicate findPayload searches within — the difference is that findPayload stops at
// the first page qualifying for a named site, and this returns the whole class.
//
// ⚠️ IT IS A PROPERTY OF THE IMAGE AND NEVER OF THE PRODUCT. A sweep whose page set were "the pages the
// product leaked on" would be empty the day the fix lands and would pass VACUOUSLY — the same trap CONTRACT
// §4 records for findPayload's discriminator, one level up.
func damageablePages(t *testing.T, snapshot string) []damage {
	t.Helper()
	src, err := os.ReadFile(snapshot) // #nosec G304 -- the fixture's own snapshot
	if err != nil {
		t.Fatalf("SETUP: reading the image snapshot %s: %v", snapshot, err)
	}
	pageSize := int(binary.BigEndian.Uint16(src[16:18]))
	if pageSize == 1 {
		pageSize = 65536
	}
	if pageSize == 0 || len(src) < pageSize*2 {
		t.Fatalf("SETUP: the snapshot is %d bytes at page size %d — too small to hold a data page",
			len(src), pageSize)
	}
	inflated := uint16(pageSize / 2) //nolint:gosec // pageSize is a 16-bit field by sqlite's own format

	var out []damage
	for p := 2; (p-1)*pageSize < len(src); p++ {
		off := (p - 1) * pageSize
		if src[off] != 0x0d { // a LEAF table b-tree page
			continue
		}
		cells := binary.BigEndian.Uint16(src[off+3 : off+5])
		if cells == 0 || cells >= inflated {
			continue
		}
		out = append(out, damage{page: p, offset: int64(off + 3), was: cells, now: inflated})
		if len(out) > sweepPageLimit {
			t.Fatalf("SETUP FAILED: this image has more than %d damageable leaf pages. The bound is a FIXTURE "+
				"bound; raise it deliberately rather than letting this arm grade a prefix of the class and "+
				"report it as the class.", sweepPageLimit)
		}
	}
	if len(out) == 0 {
		t.Fatalf("SETUP FAILED: no damageable leaf page in %s. This arm has no domain and reports NOTHING "+
			"about the product (docs/04 #3).", snapshot)
	}
	return out
}

// theCauseIsStillReachable walks err's Unwrap chain and reports whether the ENGINE'S OWN SENTENCE is
// reachable behind a rendering that does not carry it. That is the seam FIRING, observed from outside.
//
// ⭐ THIS IS THE ANTI-VACUITY ORACLE, AND IT IS WHY THIS ARM'S "NO SENTENCE ANYWHERE" MEANS ANYTHING. A
// sweep that asserted only "nothing rendered the engine's words" passes identically over a run in which the
// seam never fired and nothing was ever at risk — which is the VACUOUS PASS this family has already paid for
// (gates/seal-readback's g-img-b applied perfectly and graded nothing). Reachability distinguishes "the
// appliance WITHHELD the engine's report" from "there was no engine report to withhold".
//
// ⚠️ AND IT IS THE OTHER DIRECTION OF CONTRACT §3.3, WHICH NO FROZEN ARM COULD SEE. §3.3 calls Unwrap
// "load-bearing, in both directions" and names G-EWS-b's P4 as its grader — but P4 drives a TAMPER verdict,
// which carries no engine sentence, so withheldEngineWords is a NO-OP on it and errors.Is holds whatever
// Unwrap does. MEASURED AT ACCEPTANCE (REVIEW-r82 §3): with `Unwrap() error { return nil }`, all three
// frozen arms stayed GREEN. engine_words.go:43-45 states the mechanism — "Error() DOES NOT INCLUDE THE
// CAUSE, AND THAT IS THE WHOLE MECHANISM. Unwrap keeps errors.Is and errors.As working for any caller that
// needs to reason about the failure programmatically" — and an appliance that hides the engine's diagnosis
// from the operator AND throws it away has not withheld it, it has lost it.
//
// ⚠️ IT PINS NO PRODUCT STRING. It does not look for the withheld sentence's own wording (docs/04 #3, and it
// would rot on the next rephrase); it asks only whether the CAUSE — sqlite's words, which are the engine's
// and not this product's — is still behind the rendering.
func theCauseIsStillReachable(err error) bool {
	for c := errors.Unwrap(err); c != nil; c = errors.Unwrap(c) {
		if sentenceIn(c.Error()) != "" {
			return true
		}
	}
	return false
}

// ═══════════════════════════════════════════════════════════════════════════════════════════════════════
// G-EWS-d — §2 P7 ∧ P8.
// ═══════════════════════════════════════════════════════════════════════════════════════════════════════

func TestGEwsD_NoEntryPointSpeaksForTheEngineOnANY_DamageablePage(t *testing.T) {
	const arm = "G-EWS-d"

	// ---- ONE honest mission, built through the product's own writer, then snapshotted. ----
	origin := newBox(t, "d-origin")
	buildHonestRecord(t, origin)
	requireTheBoxIsWhole(t, origin, arm)

	snap := filepath.Join(t.TempDir(), "snapshot.db")
	copyFile(t, origin.path, snap)
	pages := damageablePages(t, snap)
	t.Logf("%s: %d damageable leaf page(s) in the honest image. Every one of them is driven through EVERY "+
		"exported entry point of *knowledge.Store.", arm, len(pages))

	// refusedOn counts, per method, how many pages that method refused on. It is the arm's evidence that the
	// sweep drove something DAMAGED, and it is printed as a matrix rather than a total.
	refusedOn := map[string]int{}
	pagesWithARefusal := 0
	censusChecked := false
	// withheldOn counts, per method, the refusals in which the seam demonstrably FIRED: the rendering does
	// not carry the engine's sentence and the cause still does. See theCauseIsStillReachable.
	withheldOn := map[string]int{}
	sealedFirings := 0

	for _, d := range pages {
		d := d
		// A FRESH BOX PER PAGE, from the same honest snapshot. The act is planted while the store is CLOSED
		// (CONTRACT §4): a pwrite behind an open connection's page cache is not a defined observation.
		b := &box{path: filepath.Join(t.TempDir(), "store.db"), key: origin.key}
		copyFile(t, snap, b.path)
		plantTwoBytes(t, b.path, d.offset, d.now)

		got := driveEveryEntryPoint(t, b)

		// P3 ONCE, on the first page: the census is over *Store's method SET, which does not vary by page.
		// Running it every iteration would cost 27 identical reflections to say the same thing.
		if !censusChecked {
			requireTheCensusIsTheClass(t, got)
			censusChecked = true
		}

		refusedHere := false
		for _, r := range got {
			if r.err == nil {
				continue
			}
			refusedHere = true
			name := r.method
			if name == "" {
				name = "knowledge.Open"
			}
			refusedOn[name]++
			if e := sentenceIn(r.err.Error()); e != "" {
				t.Fatalf("%s FAILED (CONTRACT §2 P7, 24SPILL-P43 (P-a), docs/00 §5): THE OPERATOR IS HANDED "+
					"THE ENGINE'S OWN SENTENCE, on a page G-EWS-a's two named sites do not touch.\n\n"+
					"  entry point: %s\n  damage at:   page %d, cell count %d -> %d at file offset %d\n"+
					"  contains:    %q\n  message:     %s\n\n"+
					"⭐ THE SEAM IS A CLASS OF CALL SITES **AND THE DAMAGE IS A CLASS OF PAGES**. G-EWS-a "+
					"reflects over the entry points and hand-lists TWO pages; this arm exists because a fix "+
					"shaped to those two pages is a hypothesis about the class, and 24SPILL-P43's own law does "+
					"not care which axis is sampled (H-b82-5, REPORT-engine-words-seam-builder.md §5).\n\n"+
					"⚠️ RESOLVE IT ON THE SEAM, NOT HERE. The fix is a CALL SITE — withheldEngineWords(role, …) "+
					"on this entry point's outermost return, per CONTRACT §3.2 (it REPLACES the text, a wrapper "+
					"is a longer message with the engine's words still in it) and §3.3 (Unwrap keeps the cause "+
					"reachable, which G-EWS-b grades).",
					arm, r.who, d.page, d.was, d.now, d.offset, e, r.err)
			}
			if theCauseIsStillReachable(r.err) {
				withheldOn[name]++
				sealedFirings++
			}
		}
		if refusedHere {
			pagesWithARefusal++
		}
	}

	// ⚠️ AND THE SWEEP MUST HAVE DRIVEN SOMETHING DAMAGED. A run in which no entry point refused on any page
	// inspected no operator-facing sentence at all, and "no engine sentence found" over zero sentences is the
	// VACUOUS PASS this family has already paid for twice (gates/seal-readback g-img-b; CONTRACT §4).
	if pagesWithARefusal == 0 {
		t.Fatalf("%s FIXTURE FAILED (VACUOUS): %d damageable page(s) were driven through every exported entry "+
			"point and NOTHING refused anywhere. This arm inspected no sentence and reports NOTHING about the "+
			"product (docs/04 #3).", arm, len(pages))
	}

	// ⭐ §2 P8 — AND THE SEAM MUST HAVE FIRED, WITH THE CAUSE STILL BEHIND IT. This is the half that makes the
	// sweep above evidence rather than a tautology, AND it is the direction of CONTRACT §3.3 that G-EWS-b's P4
	// structurally cannot see (P4's tamper verdict never reaches the seam at all).
	if sealedFirings == 0 {
		t.Fatalf("%s FAILED (CONTRACT §2 P8, §3.3): ACROSS %d DAMAGED PAGE(S) AND EVERY EXPORTED ENTRY POINT, "+
			"NOT ONE REFUSAL HAS THE ENGINE'S CAUSE BEHIND IT.\n\n"+
			"Exactly one of two things is true and both are red:\n\n"+
			"  (1) THE SEAM NEVER FIRED, so \"no entry point rendered the engine's sentence\" was measured over "+
			"a run in which there was no engine sentence to render. That is a VACUOUS PASS — the shape "+
			"gates/seal-readback's g-img-b already cost this family once, where a mutation APPLIED PERFECTLY "+
			"and graded nothing. If this is the case the FIXTURE is broken, not the product.\n\n"+
			"  (2) THE SEAM FIRED AND THREW THE CAUSE AWAY. engine_words.go:43-45: \"Error() DOES NOT INCLUDE "+
			"THE CAUSE, AND THAT IS THE WHOLE MECHANISM. Unwrap keeps errors.Is and errors.As working for any "+
			"caller that needs to reason about the failure programmatically.\" An appliance that withholds the "+
			"engine's diagnosis from the operator AND discards it has not withheld it — it has LOST it, and "+
			"docs/00 §3 requires the system to report its own truth to itself even when it does not print it. "+
			"CONTRACT §3.3 calls Unwrap load-bearing IN BOTH DIRECTIONS; this is the direction that has no "+
			"other grader.\n\n"+
			"⚠️ MEASURED AT ACCEPTANCE (REVIEW-r82 §3): with `func (e *engineWordsWithheld) Unwrap() error "+
			"{ return nil }`, ALL THREE FROZEN ARMS STAYED GREEN. That is why this assertion exists.",
			arm, len(pages))
	}

	names := make([]string, 0, len(refusedOn))
	for n := range refusedOn {
		names = append(names, n)
	}
	sort.Strings(names)
	matrix := ""
	for _, n := range names {
		matrix += "\n    " + n + " refused on " + strconv.Itoa(refusedOn[n]) + " of " +
			strconv.Itoa(len(pages)) + " page(s), the seam FIRED with the cause still reachable on " +
			strconv.Itoa(withheldOn[n])
	}
	t.Logf("%s PASS: %d damageable page(s) × every exported entry point of *knowledge.Store; %d page(s) "+
		"produced at least one refusal, NONE of them carried the engine's own words, and the seam is proven "+
		"to have FIRED %d time(s) with the cause still reachable through Unwrap.%s",
		arm, len(pages), pagesWithARefusal, sealedFirings, matrix)
}
