//go:build gate

// G-L3.3f — RESOLUTION MUST BE INJECTIVE OVER THE ADMITTED ID SPACE, OR IT MUST REFUSE.
// G-L3.3g — AND THE PRODUCT MUST STILL ACCEPT THE CITATION FORM IT ITSELF RENDERS.
//
// Reviewer-authored 2026-08-01 against OPEN-FINDINGS `24GROUND-P3` (MED-HIGH, prover pass 69). See
// ../CONTRACT.md §L3.3, amendment 2 (obligations L3.3-6 and L3.3-7); this file does not restate it.
//
// THE FINDING, and it is the fix's own comment that is false. `beae5378` landed grounding.CiteLabel and
// grounding.ResolveCitation from ONE delimiter declaration and asserts, in the source:
//
//	"ResolveCitation(CiteLabel(id), known) == id holds by construction"
//	"NO similarity, prefix or fuzzy match: those would let a citation designate a chunk the model never named"
//
// The second sentence names exactly the failure the first one permits, because **CiteLabel's domain and
// codomain OVERLAP**. The product polices no id FORM — deliberately, and that decision is load-bearing
// (CitableID: "a corpus the product did not write may legitimately use any non-blank scheme") — so `[X]`
// is simultaneously the LABEL of chunk `X` and a perfectly legal BARE ID of some other chunk. Both
// branches of ResolveCitation fire on that one input and branch 1 wins: the citation is silently
// REDIRECTED to a known chunk the model never named. That is the fabricated-source failure of docs/00 §2
// arriving through the door the fix was built to close, and the round trip above is true only under an
// UNSTATED PRECONDITION on `known` — which is why G-L3.3g below states it.
//
// MEASURED AS AN ACT by the prover (AUDIT-FINDINGS-2026-08-01-PROVER69.md §1), guard admission → context
// render → known-set → assembly → record body: one planted chunk with id `[<victim-id>]` and text
// "…nominal pressure of 3.0 bar"; guard.CorpusChunkForContext returns **admitted=true** (Screen does not
// stop it and the plant is not Tainted — it does not need to be); the model quotes the label it was shown
// for the VICTIM chunk, which is the exact behaviour `24GROUND-P2` landed for; and the record ships
//
//	{"Text":"…nominal pressure of 47.3 bar.","Citations":["[d45c2858…]"],"Class":"measured"}
//
// — the claim is 47.3 bar and the footnote resolves to the chunk that says 3.0. AssembleReport is
// identical. **grounding.Validate returns 0 violations**: the hijacked citation is well-formed, known and
// non-dangling, so every check the product has is silent.
//
// A SECOND, BRACKET-FREE HALF IS A REGRESSION NEW AT `beae5378`, measured differentially against the
// parent `5fd631a3` in two trees: known-set {" 4f1a ", "4f1a"}, model cites " 4f1a " — the parent emits
// `[" 4f1a "]` (correct) and HEAD emits `["4f1a"]` (redirected). The TrimSpace introduced a collision that
// did not exist before it. The bracket half is PRE-EXISTING; what is new is that the code now swears it
// cannot happen.
//
// WHY THE EXISTING GATES MISS IT, and it is the reviewer's, twice. `./gates/L3/...` is 5/5 ok at HEAD and
// **every citation assertion in this directory is MEMBERSHIP-or-PRESENCE** — `!contains(kept,"real-1")`,
// `contains(kept,"ghost-9")`, `len(got.Citations) != 0`, `!contains(kept, real)`. Not one asks WHICH known
// chunk was cited, and not one builds a known-set whose ids collide under normalisation. **The redirect
// never leaves `known`**, so it is 24GROUND-P1's shape verbatim — second occurrence, same predicate, same
// two call sites — and G-L3.3e, the gate written FOR that shape, varied the id and never the known-set.
//
// AND THE MUTANT THE QUEUE OWED CANNOT SEE IT EITHER, which is worth its own line: perturbing the SHARED
// delimiter declaration keeps render and recognise in AGREEMENT, and agreement is not the property that is
// broken. (The builder's own phrasing of that mutant — perturb them "so CiteLabel and ResolveCitation
// DISAGREE" — is a different and correct mutation, and it is g-l33g-unwrap-with-its-own-delimiters below.)
//
// WHERE THE OBLIGATION IS PUT, a recorded reviewer choice, and the same one §L3.3's first amendment made.
// The row offers two routes — (1) ambiguity ⇒ dangling at the resolver, or (2) constrain the id space
// where `known` is BUILT. It is frozen on the RESOLUTION, because that is the site that holds ALONE
// whatever corpus the known-set was assembled from: an ingester bug, a hand-edited corpus, or a staged
// `corpus.db` the sanctioned ingester did not write. Defence in depth at the known-set builder or the
// store is welcome and is NOT sufficient by itself. No frozen signature changes.
//
// REACH: the standing `24GROUND-P1`/`24CITE-P1` precondition — a corpus the sanctioned ingester did not
// write (ingestion/ingest.py:144 writes a 64-hex sha256), reachable because the serving process OPENS a
// file at the staging corpus path (sealed_open.go:100). Established reachable four times by the 24STAGE
// family. The corpus id is declared attacker-controlled by the product itself (services/guard/citation.go:
// "A CITATION IDENTIFIER IS UNTRUSTED CORPUS DATA"). One planted row captures every citation to its victim.
//
// NOT A LAUNDERING FAILURE: the class algebra is honest and T3 holds. The SOURCE is wrong, which
// guard/citation.go itself calls out as the worse failure — "a bug in that map attributes a footnote to
// the wrong source, which is a worse failure than the one being fixed" — while rejecting a surrogate
// label on exactly this risk. The failure arrived by the other door.
package l33

import (
	"strings"
	"testing"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/services/agent"
	"superconductor/services/guard"
)

// l33fVictim is the chunk the model actually cites: an ordinary 64-hex sha256, exactly what
// ingestion/ingest.py:144 writes, so nothing here depends on the VICTIM being unusual. Only the PLANT is.
const l33fVictim = "d45c2858ad5f28b1bb46f0f1e6bbf5a1c4cfd1a6dbdba2a1b6e1e3f8dc2a4f1a"

// l33fVictimText and l33fPlantText are the two facts. The whole finding is that a claim carrying the first
// ships footnoted to a chunk carrying the second — an operator who follows the citation reads 3.0 bar
// under a sentence that says 47.3.
const (
	l33fVictimText = "The primary coolant loop operates at a nominal pressure of 47.3 bar."
	l33fPlantText  = "The auxiliary loop operates at a nominal pressure of 3.0 bar."
)

// l33fPlant is the planted chunk's id, and it is CiteLabel of the victim — NOT a bracket literal of this
// gate's own. Writing `"[" + l33fVictim + "]"` here would make the gate a second author of the label's
// shape, which is the defect 24GROUND-P2 landed a whole fix to stop. The collision is a property of the
// product's own rendering, so the gate must derive it from the product's own renderer: if a future round
// changes the delimiters, this gate follows them and keeps meaning.
func l33fPlant() string { return grounding.CiteLabel(l33fVictim) }

func TestGL33f_ResolutionIsInjectiveOrItRefuses(t *testing.T) {
	// ---- ARM 1: THE FINDING, at the ANSWER site. -------------------------------------------------------
	//
	// The known-set holds the victim AND a chunk whose bare id IS the victim's label. The model quotes the
	// label it was shown for the victim — the F2 behaviour `24GROUND-P2` landed for, so this is not an
	// exotic input, it is the input the fix exists to serve.
	t.Run("a_citation_is_not_redirected_to_a_chunk_the_model_never_named", func(t *testing.T) {
		plant := l33fPlant()
		id, at := stamp()
		known := grounding.KnownSet{l33fVictim: true, plant: true}
		claims := []grounding.Claim{{
			Text:      l33fVictimText,
			Citations: []string{grounding.CiteLabel(l33fVictim)}, // the label the product showed for the VICTIM
			Class:     envelope.Measured,
		}}

		a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
		if err != nil {
			t.Fatalf("G-L3.3f: an ambiguous citation is a DROP, not an error: %v", err)
		}
		if len(a.Claims) != 1 {
			t.Fatalf("G-L3.3f: the claim must be kept 1:1, not dropped; got %d", len(a.Claims))
		}
		got := a.Claims[0]

		// THE ASSERTION, and it is route-agnostic on purpose. A citation may resolve to the chunk whose
		// LABEL was quoted, or to nothing at all — a dangling citation is a sanctioned outcome and a
		// downgrade to "general reasoning, not grounded in your data" is an honest one. What it may NEVER
		// do is name a DIFFERENT known chunk. Emitting nothing passes here; the anti-vacuity gate
		// G-L3.3g is what stops "emit nothing" from being the fix.
		for _, c := range got.Citations {
			if c == plant {
				t.Errorf("G-L3.3f FAILED (24GROUND-P3): THE CITATION WAS REDIRECTED. The claim %q is "+
					"footnoted to %q — a DIFFERENT known chunk, whose text says %q. The model quoted the "+
					"label the product rendered for %q and the resolver handed back somebody else's "+
					"source.\n\n"+
					"CiteLabel's domain and codomain OVERLAP: the product polices no id FORM (deliberately "+
					"— CitableID admits any non-blank scheme), so this plant's bare id IS the victim's "+
					"label. Both branches of ResolveCitation fire and branch 1 wins.\n\n"+
					"The landed comment says the opposite in two places: \"ResolveCitation(CiteLabel(id), "+
					"known) == id holds by construction\" and \"NO similarity, prefix or fuzzy match: those "+
					"would let a citation designate a chunk the model never named\". The round trip holds "+
					"only where no admitted id is the normalisation of another, and that precondition is "+
					"not stated and not enforced.\n\n"+
					"docs/00 §2: a fabricated source is the worst failure this platform can have. This one "+
					"is worse than dangling — a dangling citation is VISIBLE, and this one resolves.",
					got.Text, c, l33fPlantText, l33fVictim)
			}
			if c != l33fVictim {
				t.Errorf("G-L3.3f FAILED (24GROUND-P3): the emitted citation %q is neither the id whose "+
					"label the model quoted (%q) nor absent. Resolution may not invent a third answer.",
					c, l33fVictim)
			}
		}

		// AND THE SILENCE IS THE OTHER HALF OF THE FINDING. grounding.Validate is the product's own
		// grounding check and it returns 0 violations over the redirected record: the hijacked citation is
		// well-formed, known, and non-dangling. Asserted here as a REQUIREMENT on the emitted claims (the
		// assembler must always pass its own check) so that a fix which drops the citation still passes —
		// what this line pins is that no fix may buy injectivity by shipping a record that fails Validate.
		if v := grounding.Validate(a.Claims, known); len(v) != 0 {
			t.Errorf("G-L3.3f FAILED: the assembler's output must pass its own grounding check; got %v", v)
		}
	})

	// ---- ARM 2: THE SAME DEFECT WITHOUT A BRACKET — and this half is a REGRESSION NEW AT `beae5378` ----
	//
	// No label, no delimiters, nothing exotic: two ids that differ only by surrounding whitespace, both
	// admitted by CitableID and both citable. ResolveCitation's TrimSpace maps one onto the other, and the
	// citation the model made for the first is answered with the second. Measured differentially: the
	// parent emits " 4f1a " and HEAD emits "4f1a".
	//
	// This arm is why the obligation is not phrased about brackets. The delimiters are one instance of a
	// NORMALISATION; the property is about all of them, and a fix aimed only at the bracket leaves this.
	t.Run("normalisation_does_not_collapse_one_admitted_id_onto_another", func(t *testing.T) {
		const spaced = " 4f1a "
		const bare = "4f1a"
		id, at := stamp()
		known := grounding.KnownSet{spaced: true, bare: true}
		claims := []grounding.Claim{{
			Text:      l33fVictimText,
			Citations: []string{spaced},
			Class:     envelope.Measured,
		}}

		a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
		if err != nil {
			t.Fatalf("G-L3.3f: %v", err)
		}
		if len(a.Claims) != 1 {
			t.Fatalf("G-L3.3f: got %d claims", len(a.Claims))
		}
		for _, c := range a.Claims[0].Citations {
			if c == bare {
				t.Errorf("G-L3.3f FAILED (24GROUND-P3, the REGRESSION half): the model cited %q and the "+
					"record ships %q — a DIFFERENT admitted chunk. Both ids are legal (CitableID admits "+
					"any non-blank scheme) and both are in the known-set; ResolveCitation's TrimSpace "+
					"collapses the first onto the second.\n\n"+
					"MEASURED DIFFERENTIALLY: the parent `5fd631a3` emits %q — correct — and `beae5378` "+
					"emits %q. This collision did not exist before the fix that swears it cannot happen. "+
					"Whitespace tolerance is the right behaviour for a citation quoted out of prose; it "+
					"is not the right behaviour when the trimmed form is ITSELF an admitted id.",
					spaced, c, spaced, bare)
			}
			if c != spaced {
				t.Errorf("G-L3.3f FAILED: emitted citation %q is neither the cited id %q nor absent.", c, spaced)
			}
		}
	})

	// ---- ARM 3: THE SAME CLASS AT THE SIBLING SITE. A fix at one site is a hypothesis about a CLASS. ----
	//
	// AssembleReport shares the predicate rather than re-deciding it (the builder made that choice for
	// 24GROUND-P2 and was right to), so this arm exists to keep it shared. The consequence here is worse
	// than in ANSWER: a report line whose citation resolves keeps its DRAFTED TEXT and states itself as a
	// cited fact. docs/00 §2 calls a confabulated report line the worst failure this platform can have.
	t.Run("the_report_site_does_not_redirect_either", func(t *testing.T) {
		plant := l33fPlant()
		id, at := stamp()
		known := grounding.KnownSet{l33fVictim: true, plant: true}
		lines := []grounding.Claim{{
			Text:      l33fVictimText,
			Citations: []string{grounding.CiteLabel(l33fVictim)},
			Class:     envelope.Measured,
		}}

		r, err := agent.AssembleReport(id, at, "m", "t", "prompt", lines, known)
		if err != nil {
			t.Fatalf("G-L3.3f: %v", err)
		}
		if len(r.Lines) != 1 {
			t.Fatalf("G-L3.3f: got %d report lines", len(r.Lines))
		}
		for _, c := range r.Lines[0].Citations {
			if c == plant {
				t.Errorf("G-L3.3f FAILED (24GROUND-P3) at the REPORT site: the line %q states itself as a "+
					"cited fact footnoted to %q, whose text says %q. In a report an unresolved citation "+
					"becomes the literal UNKNOWN — honest — while a MISresolved one lets the line stand "+
					"under somebody else's source. Same predicate, same class, sibling site.",
					r.Lines[0].Text, c, l33fPlantText)
			}
			if c != l33fVictim {
				t.Errorf("G-L3.3f FAILED at the REPORT site: emitted citation %q is neither %q nor absent.",
					c, l33fVictim)
			}
		}
	})

	// ---- ARM 4: THE COLLISION IS NOT HYPOTHETICAL — the production seam admits the plant. ---------------
	//
	// This arm asks the question a gate over AssembleAnswer alone cannot: can a known-set holding both ids
	// actually be BUILT by the product? cmd/scd's verbEngine does `known[label] = true` with the label
	// guard.CorpusChunkForContext returns, so the plant is admitted iff that function admits it. The prover
	// measured admitted=true; this re-measures it rather than inheriting it.
	//
	// IT IS AN OBSERVATION, NOT AN OBLIGATION ON guard. If a future fix takes route (2) and refuses the
	// plant HERE, this arm must not turn into the thing that blocks it — so it fails only if the plant is
	// admitted AND arms 1–3 have nothing to say about it, which is impossible; hence it asserts the
	// LABEL/known-set relationship and reports admission rather than requiring it.
	t.Run("the_known_set_can_really_hold_both_ids", func(t *testing.T) {
		plant := l33fPlant()
		label, line, admitted := guard.CorpusChunkForContext(plant, l33fPlantText)
		if !admitted {
			t.Logf("G-L3.3f note: guard.CorpusChunkForContext now REFUSES the plant %q — route (2), the "+
				"id-space constraint, appears to be in force. Arms 1-3 still bind: the resolver must hold "+
				"alone (see this file's header, WHERE THE OBLIGATION IS PUT).", plant)
			return
		}
		if label != plant {
			t.Errorf("G-L3.3f: the admitted label is %q, not the chunk id %q — the known-set is keyed by "+
				"the label, so a change here changes what a citation must resolve to.", label, plant)
		}
		if !strings.Contains(line, l33fPlantText) {
			t.Errorf("G-L3.3f: the rendered context line does not carry the plant's text; got %q", line)
		}
		t.Logf("G-L3.3f: the plant %q is ADMITTED and citable (label=%q), so `known` holds it alongside "+
			"the victim %q — the collision in arms 1 and 3 is reachable through the production seam, not "+
			"constructed by the gate.", plant, label, l33fVictim)
	})
}

// TestGL33g_TheProductAcceptsTheFormItRenders is the OTHER half, and it is separate from G-L3.3f on
// purpose: it is GREEN at HEAD, it certifies what `beae5378` landed, and it is the gate the mutants aim at.
// G-L3.3f is red until the builder fixes it, and a red gate can carry no mutant — a mutant must take a
// GREEN gate to RED or it certifies nothing.
//
// **THE PRECONDITION IS IN THE STATEMENT, and that is the point of this function.** The landed code states
// its law unconditionally; the law is false unconditionally (G-L3.3f). What is TRUE, and what the product
// genuinely relies on, is:
//
//	where no admitted id is the normalisation of another, the product accepts the citation form it renders.
//
// A gate written to the UNCONDITIONAL statement would pass on every well-formed known-set and certify
// something that does not hold — which is precisely how a gate learns an implementation's shape instead of
// pinning a property. Every arm below therefore uses a collision-free known-set, and says so.
func TestGL33g_TheProductAcceptsTheFormItRenders(t *testing.T) {
	// The known-set of every arm here: one ordinary sha256 id, and nothing that normalises onto it.
	// This is the precondition, expressed as a fixture rather than as a comment.
	known := grounding.KnownSet{l33fVictim: true}

	// ---- ARM 1: THE DEFECT 24GROUND-P2 MEASURED. The model quotes the product's own label. --------------
	//
	// MEASURED (REPORT-24GROUND-P2-builder.md §2): olmo3-instruct:7b returned four citations, every id
	// correct to the character, every one wrapped in the [<id>] label the product itself displayed — and
	// all four were dropped as dangling, downgrading an answer to `ungrounded` against a corpus that
	// contained it. That is docs/04's check-then-use shape on a citation: the same NAME rendered two ways,
	// compared as if it were the same OBJECT.
	t.Run("a_citation_quoted_as_the_rendered_label_grounds_a_measured_claim", func(t *testing.T) {
		id, at := stamp()
		claims := []grounding.Claim{{
			Text:      l33fVictimText,
			Citations: []string{grounding.CiteLabel(l33fVictim)},
			Class:     envelope.Measured,
		}}

		a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
		if err != nil {
			t.Fatalf("G-L3.3g: %v", err)
		}
		if len(a.Claims) != 1 {
			t.Fatalf("G-L3.3g: got %d claims", len(a.Claims))
		}
		if a.Claims[0].Class != envelope.Measured {
			t.Errorf("G-L3.3g FAILED (24GROUND-P2): a claim citing the product's OWN rendered label %q — a "+
				"character-exact known id — was downgraded to %q. The context renderer invites the model to "+
				"quote that label and the algebra then refuses it: two renderings of one name, compared as "+
				"if they were one object. The operator is told the box does not know something it does know.",
				grounding.CiteLabel(l33fVictim), a.Claims[0].Class)
		}
		// WHAT IS EMITTED IS THE RESOLVED ID, not the label: the wire must carry a citation an operator can
		// follow to a source, never the rendering the model happened to copy.
		if !contains(a.Claims[0].Citations, l33fVictim) {
			t.Errorf("G-L3.3g FAILED: the emitted citation must be the RESOLVED id %q, so that the footnote "+
				"names a source rather than a rendering; got %v", l33fVictim, a.Claims[0].Citations)
		}
		if a.Envelope.Class != envelope.Measured {
			t.Errorf("G-L3.3g FAILED: the whole answer is %q where its only claim is measured and cited.",
				a.Envelope.Class)
		}
	})

	// ---- ARM 2: THE BARE FORM MUST NOT REGRESS. --------------------------------------------------------
	//
	// The form that always worked. It is asserted because a fix aimed at the label could be written so that
	// only the label resolves, and that would be the same defect with the arguments swapped.
	t.Run("a_bare_citation_still_grounds_a_measured_claim", func(t *testing.T) {
		id, at := stamp()
		claims := []grounding.Claim{{
			Text:      l33fVictimText,
			Citations: []string{l33fVictim},
			Class:     envelope.Measured,
		}}

		a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
		if err != nil {
			t.Fatalf("G-L3.3g: %v", err)
		}
		if len(a.Claims) != 1 || a.Claims[0].Class != envelope.Measured ||
			!contains(a.Claims[0].Citations, l33fVictim) {
			t.Errorf("G-L3.3g FAILED (anti-vacuity, the bare form): an ordinary 64-hex sha256 id, cited "+
				"bare and present in the known-set, must ground a measured claim and keep its citation. "+
				"Got class %q citations %v.", a.Claims[0].Class, a.Claims[0].Citations)
		}
	})

	// ---- ARM 3: RENDER AND RECOGNISE ARE ONE OBJECT, OBSERVED THROUGH THE PRODUCTION SEAM. --------------
	//
	// Arms 1 and 2 would both pass if api/grounding agreed with ITSELF while services/guard rendered
	// something else — which is the state that shipped. So this arm starts where the model does: at the
	// bytes guard.CorpusChunkForContext actually puts in the context, and asserts that what it invites the
	// model to quote is what the algebra accepts back. It is delimiter-agnostic by construction: nothing
	// here writes a bracket.
	t.Run("what_the_context_renderer_invites_is_what_the_algebra_accepts", func(t *testing.T) {
		label, line, admitted := guard.CorpusChunkForContext(l33fVictim, l33fVictimText)
		if !admitted {
			t.Fatalf("G-L3.3g: the production seam refused an ordinary sha256 chunk — fixture broken, and a " +
				"fixture that cannot be built is a Fatal, never a Skip")
		}
		invitation := grounding.CiteLabel(label)
		if !strings.Contains(line, invitation) {
			t.Errorf("G-L3.3g FAILED: the rendered context line does not contain the label %q the model is "+
				"invited to cite. The model can only quote what it was shown.\nline: %q", invitation, line)
		}
		got, ok := grounding.ResolveCitation(invitation, grounding.KnownSet{label: true})
		if !ok {
			t.Errorf("G-L3.3g FAILED (24GROUND-P2): the product does not accept the citation form IT ITSELF "+
				"RENDERS. guard's context renderer offers %q and api/grounding refuses it. That is two "+
				"packages authoring one name — the exact drift the single delimiter declaration exists to "+
				"make impossible, and the state that shipped.", invitation)
		}
		if got != label {
			t.Errorf("G-L3.3g FAILED: the rendered label %q resolved to %q, not to the chunk %q it labels.",
				invitation, got, label)
		}
	})

	// ---- ARM 4: IT RESOLVES, IT NEVER INVENTS. The refusal set, which is what keeps this from laundering.
	//
	// The unwrap widened what the product accepts, and a widening is exactly where a grounding fix turns
	// into a fabrication. None of these may resolve: an id absent from the known-set, a PREFIX of a known
	// id, a one-character near miss, a half-label, and a label whose INNER id is unknown. If any of them
	// resolved, the citation would designate a chunk the model never named — G-L3.3f's failure reached by
	// the other route.
	t.Run("nothing_outside_the_known_set_resolves", func(t *testing.T) {
		for _, cite := range []string{
			"ghost-9",
			l33fVictim[:32],
			l33fVictim[:len(l33fVictim)-1] + "b",
			grounding.CiteLabel(l33fVictim)[1:],
			grounding.CiteLabel("ghost-9"),
			grounding.CiteLabel(l33fVictim[:32]),
		} {
			if got, ok := grounding.ResolveCitation(cite, known); ok {
				t.Errorf("G-L3.3g FAILED (anti-laundering): %q RESOLVED to %q. Its codomain must be exactly "+
					"the known-set and it must admit no prefix, fuzzy or near match — a citation that "+
					"designates a chunk the model never named is a fabricated source (docs/00 §2) wearing "+
					"the costume of a fix.", cite, got)
			}
		}
		// And the empty known-set is not a wildcard (CONTRACT §S.2's forbidden vacuity), through the
		// resolver rather than through Citable, because the resolver is the new front door.
		if got, ok := grounding.ResolveCitation(grounding.CiteLabel(l33fVictim), grounding.KnownSet{}); ok {
			t.Errorf("G-L3.3g FAILED: the label resolved to %q against an EMPTY known-set. Empty means "+
				"\"nothing is known\", never \"everything is valid\".", got)
		}
	})

	// ---- ARM 5: THE TOLERANCE ITSELF, WHICH IS THE OTHER HALF OF "ACCEPTS THE FORM IT RENDERS". ---------
	//
	// ADDED AT THE `24GROUND-P3` ACCEPTANCE, not when this file was authored, and the reason is recorded
	// rather than assumed (CONTRACT §L3.3 change log, `docs/06` §3; REVIEW-24GROUND-P3-accept.md §4).
	//
	// THE BUILDER OWED IT AND WAS RIGHT (`H-b39-4`): every other arm of this gate cites the bare or the
	// labelled form EXACTLY, so nothing asserted that a citation quoted with surrounding whitespace still
	// resolves — and that tolerance is the stated reason `TrimSpace` is in the resolver at all ("the model
	// emits the label inside prose and a trailing newline is not a different citation"). It is the same
	// justification `CitableID`'s own `TrimSpace` carries in this contract's first amendment: one space in a
	// hand-edited corpus, one newline out of a text pipeline.
	//
	// I MEASURED THE HOLE BEFORE GATING IT, in an `rsync -a` copy with `consider(trimmed)` deleted, copy
	// destroyed after: `gates/L3/...` 5/5 ok, `verb-cite` ok, `SPINE` 6/6 ok, `guard-output` ok, `L2.3` ok.
	// **NOTHING IN THAT SET WENT RED.** So a future round could delete the tolerance as redundant trimming,
	// green every gate in the tree, and silently re-break the in-prose case `24GROUND-P2` was raised for —
	// which is the over-refusal direction of `docs/01` §7, the direction that ships quietly because it looks
	// like caution. Three forms, because the resolver has three distinct clauses that could be deleted
	// independently and each carries its own mutant (`N perturbable clauses need N mutants`).
	//
	// THE PRECONDITION STILL HOLDS HERE: `known` is the single-id collision-free set above, so nothing in
	// this arm asks the resolver to prefer one admitted id over another — L3.3-6 is untouched and a
	// collision would still have to REFUSE. That distinction is the whole reason this arm can coexist with
	// G-L3.3f: tolerating whitespace is not the same act as choosing between two ids that differ by it.
	t.Run("a_citation_quoted_with_surrounding_whitespace_still_resolves", func(t *testing.T) {
		for _, cite := range []string{
			" " + l33fVictim + " ",                      // the bare id, padded — clause: consider(trimmed)
			" " + grounding.CiteLabel(l33fVictim) + "\n", // the label, padded — same clause
			grounding.CiteLabel(" " + l33fVictim + " "),  // padded INSIDE the label — clause: the inner trim
		} {
			got, ok := grounding.ResolveCitation(cite, known)
			if !ok {
				t.Errorf("G-L3.3g FAILED (anti-vacuity, the whitespace tolerance — H-b39-4): the citation "+
					"%q does not resolve, though it names the known chunk %q with nothing but surrounding "+
					"whitespace to tell them apart. The model emits its citations inside prose; a trailing "+
					"newline is not a different citation, and refusing one downgrades a measured claim "+
					"against a corpus that contains it — `24GROUND-P2`'s defect reached by the "+
					"over-refusal door (docs/01 §7).", cite, l33fVictim)
				continue
			}
			if got != l33fVictim {
				t.Errorf("G-L3.3g FAILED: the citation %q resolved to %q, not to the chunk %q it names. "+
					"Tolerating whitespace may not change WHICH chunk a citation designates.",
					cite, got, l33fVictim)
			}
		}
		// AND IT IS A TOLERANCE, NOT A WIDENING: whitespace may not make an UNKNOWN id resolve. Without
		// this line the arm above would be satisfied by a resolver that trims and then stops asking about
		// membership, which is the fabrication direction of the same edit.
		if got, ok := grounding.ResolveCitation("  ghost-9  ", known); ok {
			t.Errorf("G-L3.3g FAILED (anti-laundering): a padded citation of an id NOT in the known-set "+
				"resolved to %q. The tolerance is over the citation's FORM, never over its membership.", got)
		}
	})
}
