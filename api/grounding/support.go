package grounding

import (
	"context"
	"errors"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
	"unicode/utf8"
)

// ChunkBacksClaim reports whether chunkText actually STATES the fact the claim asserts — the veto the
// measured-cite upgrade rests on (docs/00-PRODUCT.md:115). It is the ONE home of that decision
// (gates/grounding-support/CONTRACT.md §2), moved out of cmd/scd's unexported verbEngine where no exam
// could reach it — the same unreachability that let 24CITE-P1 survive eleven gates.
//
// It must approximate ENTAILMENT, not lexical overlap: a claim that CONTRADICTS the chunk (a negation of
// it, a substituted number, a substituted entity, an inverted relation) is NOT backed by it and returns
// false, EVEN WHEN most of the claim's tokens appear in the chunk. A claim the chunk genuinely states
// returns true. The shipped 0.6-token-overlap veto (24GROUND-P4) admitted 0-of-4 measured contradictions;
// a lenient veto that admits an egregiously wrong assertion is exactly what this function exists to remove.
//
//	chunkText  the cited corpus chunk's text — the SOURCE the claim would be grounded in.
//	claim      the model's claim, self-classed ungrounded, that the attribution turn proposes to cite.
//
// Returns true  ⇒ the chunk backs the claim; the caller MAY upgrade the claim to measured and cite it.
//
//	false ⇒ the chunk does NOT back the claim; the caller MUST NOT upgrade it (docs/00 §2).
//
// WHY CONSERVATIVE. A refused claim stays ungrounded — VISIBLE and honest (docs/01 §7: answer, and say
// so). A wrongly-admitted contradiction ships a `measured`, cited fabrication, the IMMUTABLE violation
// (docs/00:47). So when the five necessary conditions below are not all met, the safe answer is false —
// refusal. The over-refusal counterweight is the caller: the model asserted the id and the class both, the
// product only vetoes, so a genuine fact the veto is too strict to admit is downgraded, never invented. The
// anti-vacuity floor (a claim the chunk plainly states must still be admitted) is what keeps this from the
// "refuse everything" degenerate, and it is gated (G-SUP-ctl).
//
// It is entailment-APPROXIMATING, not a prover: it checks five NECESSARY conditions of "the chunk states
// the claim" — three that a measured CONTRADICTION fails, and two that a contradiction passes and a
// PROJECTION of the sentence fails: the frame OPERATORS the sentence uses (24GROUND-P14), and the frame-
// setting ADJUNCT it fronts (24GROUND-P15, which measured the operator half closing a LIST, not a CLASS).
// It does not police morphology or synonymy — a
// tense change or a paraphrase the chunk backs will be refused. That strictness is on the safe side of the
// asymmetry above, and whether a SOUND air-gapped veto is reachable at all is the operator's question
// (CONTRACT §2, docs/00:115), not something this heuristic decides by getting more lenient.
// CalibratedThreshold is the pinned entailment threshold (docs/design/meaning-aware-veto.md; calibrated
// 2026-08-15, robust across 0.3-0.8). Fixed here, not settable — a mutant that moves it reds a gate.
const CalibratedThreshold = 0.5

// defaultVeto backs the free ChunkBacksClaim — the ONE home of the veto. It starts LEXICAL and is swapped
// to the meaning-aware specialist ONCE at provisioning via UseEntailer. Only the Entailer backend is
// injected; the pinned threshold and the deterministic guards stay fixed, so injection cannot loosen safety.
var defaultVeto = NewLexicalVeto()

// UseEntailer installs the meaning-aware entailment specialist as the veto's backend, keeping
// CalibratedThreshold and the deterministic numeric/contradiction guards. Called once at provisioning.
func UseEntailer(e Entailer) {
	defaultVeto = Veto{Entailer: e, Threshold: CalibratedThreshold}
}

// challengerWholeChunkMode is 24RETR-P7's single-sourced answer to "is a bake-off challenger's
// whole-chunk (not per-sentence-decomposed) scoring pattern active" — hardening arc STEP 4.
//
// BEFORE THIS: cmd/scd/attribute.go's attributeByArgmax (stage 1, the certification decision) and
// services/agent/backing.go's backs (stage 2, the citation-survival re-check) each independently read
// os.Getenv("SC_ENTAIL_CHALLENGER_BIN") to decide the SAME thing. MEASURED, not hypothetical: an early
// wiring pass patched stage 1 to the whole-chunk pattern but not stage 2, and the two stages silently
// disagreed on 207 of 350 (59%) of stage 1's own `measured` certifications before the mismatch was
// found by manual log review — no gate or test caught it, because nothing asserted the two stages
// agree. Two independently-read config points can always diverge again the next time either site is
// touched without the other being remembered; a THIRD reader (cmd/scd/main.go's activateEntail, which
// decides whether the challenger entailer activates at all) makes the count of "places that must stay
// in sync by hand" three, not two.
//
// SET EXACTLY ONCE, by activateEntail (cmd/scd/main.go) — the one place already documented as "the
// ONE place that decision is made" for whether the challenger backend activates at all; this piggybacks
// the whole-chunk-mode decision onto that SAME activation, rather than adding a fourth independent
// reader. Both attributeByArgmax and backs now call ChallengerWholeChunkModeActive instead of reading
// the environment themselves — a stage that forgets to check it fails to compile (the old os.Getenv
// call site is gone, not merely superseded), not silently reads a stale default.
var challengerWholeChunkMode atomic.Bool

// SetChallengerWholeChunkMode is called by activateEntail, once, at boot, in the same branch that
// decides SC_ENTAIL_CHALLENGER_BIN governs activation — see challengerWholeChunkMode's own doc comment.
func SetChallengerWholeChunkMode(active bool) {
	challengerWholeChunkMode.Store(active)
}

// ChallengerWholeChunkModeActive is the single-sourced read both stage-1 (attributeByArgmax) and
// stage-2 (backs) must use instead of independently deriving the same fact.
func ChallengerWholeChunkModeActive() bool {
	return challengerWholeChunkMode.Load()
}

func ChunkBacksClaim(chunkText, claim string) bool {
	// A shipped corpus chunk is a whole PARAGRAPH: the ingester splits the corpus on blank-line boundaries
	// (ingest.py), never on sentences, so ONE chunk states SEVERAL facts. Support is therefore decided PER
	// FACT — the chunk backs the claim iff some SINGLE sentence of it backs the claim under all five
	// necessary conditions in sentenceBacksClaim. Pooling tokens, polarity and word-order across the whole
	// paragraph is what let a claim RECOMBINE two different facts — "valve A's subject with valve B's number",
	// or a "not" borrowed from a neighbouring sentence — pass every condition though no single fact states it
	// and one fact of the chunk CONTRADICTS it: a `measured`, cited fabrication (24GROUND-P9; docs/00:47
	// IMMUTABLE, :50 provenance classes never launder). ORing over sentences is conservative in the safe
	// direction — a claim that genuinely straddles two facts is refused, never invented.
	return defaultVeto.ChunkBacksClaim(context.Background(), chunkText, claim)
}

// Label is the entailment verdict the Entailer returns.
type Label int

const (
	LabelNeutral Label = iota
	LabelEntailment
	LabelContradiction
)

// Entailer is the meaning-aware seam (docs/design/meaning-aware-veto.md). A DETERMINISTIC classifier: the
// product owns the veto decision, the Entailer only scores. err lets the veto fail closed.
type Entailer interface {
	Entails(ctx context.Context, premise, hypothesis string) (Label, float64, error)
}

// ErrWouldTruncate is what an Entailer returns when classifying (premise, hypothesis) would require the
// tokenizer to DISCARD part of the premise to fit its window — 24ENTAIL-P3 (filed independently of the
// parent-child chunking arc that found it, because the defect predates and outlives that arc: ANY chunk
// over the entailer's real capacity has been silently truncated since the specialist was wired, not only
// a chunking arc's own oversized parents). THE INVARIANT THIS TYPE EXISTS TO ENFORCE: the veto must never
// reason over a premise it did not see in full. A truncated premise that happens to drop the entailing (or
// contradicting) sentence produces a verdict indistinguishable from a correct one UNTIL MEASURED — this
// was measured, on the real corpus, as a concrete wrong-direction ADMISSION (a claim about a fact that
// existed only in the discarded tail of an 18,000-character section), which is worse than the refusals a
// tighter window would cause: docs/00-PRODUCT.md:47's IMMUTABLE line is about admissions, not refusals.
//
// scd-entail (not this package, and not a char-count guess here) is the one place that KNOWS the true
// pre-truncation token count, from tokenizer.EncodePair's own Overflowing field — so the refusal is a hard
// fact reported by the tokenizer that actually ran, never an estimate. sentenceBacks/sentenceContradicts
// fail closed on this error exactly as on any other (a refusal because the premise did not fit is honest,
// per docs/00 §2); markTruncated additionally records that THIS SPECIFIC evaluation is untrustworthy, so a
// caller with a shorter premise to offer (parent-child chunking arc, Step 2: the child, when the parent
// truncated) knows to retry rather than accept — or report — a verdict reached over a half-read premise.
var ErrWouldTruncate = errors.New("grounding: entailer: premise would truncate — refusing rather than reasoning over a partial read")

// truncationTracker is carried on ctx (not returned up the existing call chain) so that adding it costs
// NO signature change to factBacks/sentenceBacks/sentenceContradicts/ChunkBacksClaim — every one of those
// is pinned by a gate's own frozen expectations about this file's shape, and the tracker is additive
// exactly the way ctx itself already is: absent, it is a silent no-op (markTruncated on a plain
// context.Background() does nothing), so every existing caller of ChunkBacksClaim is unaffected byte for
// byte. Only ChunkBacksClaimTruncated (below) ever installs one.
type truncationTracker struct {
	mu  sync.Mutex
	hit bool
}

type truncationTrackerKey struct{}

func withTruncationTracker(ctx context.Context) (context.Context, *truncationTracker) {
	t := &truncationTracker{}
	return context.WithValue(ctx, truncationTrackerKey{}, t), t
}

// markTruncated records that some Entails call within this ctx's evaluation reported ErrWouldTruncate. A
// no-op when no tracker is installed (the overwhelming majority of calls — everything except the parent-
// child chunking arc's own callers), so this never allocates or synchronises on the hot path.
func markTruncated(ctx context.Context) {
	if t, ok := ctx.Value(truncationTrackerKey{}).(*truncationTracker); ok {
		t.mu.Lock()
		t.hit = true
		t.mu.Unlock()
	}
}

// zeroReason names WHY a scorer returned 0 — 24RETR-P20 Phase 0: `attribution-candidate-trace` only ever
// logged the score itself, so a refusal's line could not distinguish "the entity guard fired" from "the
// entailer ran and said no" from "the entailer errored" from "the premise would have truncated and there
// was no shorter fallback to retry" — four (in fact, on the decomposed native path, more) mechanisms all
// rendering as the same score=0.0000, which is what forced the prior claim-side entity-guard docket's own
// review through offline replay instead of a grep (that docket's builder report §7). The five values below
// are THIS docket's own named enum (OPEN-FINDINGS 24RETR-P20). entity-guard and content-floor cover the two CHUNK-scope deterministic
// preconditions both ChunkEntailmentScore and WholeChunkEntailmentScore share; non-entailment covers every
// case the Entailer actually ran and returned a label other than Entailment (Neutral OR Contradiction —
// the contradiction "poison" path is the Entailer saying Contradiction, still "not Entailment"), carrying
// the raw prob it returned; entailer-error covers any OTHER transport/runtime failure; truncated-no-
// fallback is decided one layer up, at the *WithFallback entry points, when the primary premise hit
// ErrWouldTruncate and no distinct fallback premise was available to retry.
//
// FIVE FURTHER VALUES beyond the docket's five are added here for the NATIVE per-sentence-decomposed path
// (ChunkEntailmentScore) only — numeric-guard, denial-guard, redaction-guard, frame-guard, adjunct-guard.
// The docket's own evidence (OPEN-FINDINGS 24RETR-P20) is about the CHALLENGER whole-chunk arm
// (WholeChunkEntailmentScore), which has no sentence-scoped guards at all (WholeChunkEntailmentScore's own
// doc comment: "numericGuard/denialGuard are NOT applied here") — for that path the five named values are
// a complete, exact mapping, one guard/outcome to one reason. The native path's sentenceScore additionally
// runs numericGuard/denialGuard/redactionGuard, and (24GROUND-P41) frameGuard/adjunctGuard, PER SENTENCE
// before ever reaching the Entailer; folding one of THOSE failures into "non-entailment" would misreport
// that the Entailer ran when it did not, which this file's own standing discipline (docs/00 §2: provenance
// classes never launder) rules out. Naming them honestly, rather than silently absorbing them into the
// nearest named bucket, is worth five extra constants.
type zeroReason string

const (
	zeroReasonEntityGuard         zeroReason = "entity-guard"
	zeroReasonContentFloor        zeroReason = "content-floor"
	zeroReasonNonEntailment       zeroReason = "non-entailment"
	zeroReasonEntailerError       zeroReason = "entailer-error"
	zeroReasonTruncatedNoFallback zeroReason = "truncated-no-fallback"
	zeroReasonNumericGuard        zeroReason = "numeric-guard"
	zeroReasonDenialGuard         zeroReason = "denial-guard"
	zeroReasonRedactionGuard      zeroReason = "redaction-guard"
	zeroReasonFrameGuard          zeroReason = "frame-guard"
	zeroReasonAdjunctGuard        zeroReason = "adjunct-guard"
)

// CitationWithheldFor maps a zeroReason (this file's own internal diagnostic, as returned by the
// *Reason-suffixed functions below) onto D-40's mechanism-independent bool (docs/07-APP-API.md §4 rev
// 4, RETIRING the rev-3 closed wire set this function used to populate — see git history for
// DowngradeReasonFor). frameGuard and adjunctGuard are the anti-confabulation rule families the rev-3
// set already named; nonEntailment joins them per D-37 (ruled 2026-10-13): the shipped lexical veto
// can label a refusal only Entailment/Neutral, never Contradiction, so "this chunk flatly denies the
// claim" and "this chunk does not state it" both surface as zeroReasonNonEntailment, and D-37 found a
// real case (gates/grounding-veto-coverage's flat-contradiction witness) where that refusal must still
// read as withheld rather than silently invisible. entityGuard and contentFloor stay false — D-37 bind
// 2's own scoping, carried forward: those two guards fire when nothing about the candidate related to
// the claim at all, never on a chunk a citation attempt actually pointed at, and extending them is its
// own question for whichever lane next measures a concrete gate needing it.
func CitationWithheldFor(reason string) bool {
	switch zeroReason(reason) {
	case zeroReasonFrameGuard, zeroReasonAdjunctGuard, zeroReasonNonEntailment:
		return true
	default:
		return false
	}
}

// zeroReasonTracker is carried on ctx exactly the way truncationTracker (just above) already is — additive,
// no signature change to any existing function, absent (nil lookup) on every pre-existing caller.
//
// HIGHEST-PROB-WINS, not last-write-wins — CORRECTED 24RETR-P20 Phase 1 (2026-09-18), from a real
// measurement bug the characterisation run itself caught. A chunk-scope guard (entity-guard, content-
// floor) fires at most once per evaluation, mutually exclusive with everything else, so this distinction
// is inert there. The native decomposed path (ChunkEntailmentScore) is where it matters: it visits many
// sentences/facts, and a LATER sentence containing no number at all trivially fails numericGuard (claimQ
// non-empty, sentQ empty, entailsQuantity never runs) — under last-write-wins that trivial, uninformative
// failure silently overwrote an EARLIER sentence's real non-entailment verdict (a genuine Entails call
// that ran and scored, say, 0.065) purely because it happened to be evaluated later in splitSentences'
// order, with no relationship to which sentence actually came closest. Measured directly
// (ops/24RETR-P20-evidence/, the "6 months" / "1 in 10,000,000,000" cases): isolating the SAME candidate
// sentence alone reports reason=non-entailment; scoring it inside its real multi-sentence parent section
// reported reason=numeric-guard instead — a materially different, misleading answer to "what actually
// blocked this," entirely an artifact of iteration order, not of anything about the pair being scored.
// HIGHEST-PROB-WINS fixes this: a candidate only overwrites the tracker when its prob is >= what's
// already recorded, so a real (even low) Entails score always outranks a trivial guard-fail's prob=0, and
// among same-prob candidates (most commonly several prob=0 guard-fails) the latest still wins — the
// original tie-break, preserved exactly where it was never wrong.
type zeroReasonTracker struct {
	mu     sync.Mutex
	reason zeroReason
	prob   float64
	set    bool
}

type zeroReasonTrackerKey struct{}

func withZeroReasonTracker(ctx context.Context) (context.Context, *zeroReasonTracker) {
	t := &zeroReasonTracker{}
	return context.WithValue(ctx, zeroReasonTrackerKey{}, t), t
}

// markZeroReason records why a scorer is about to return 0. A no-op when no tracker is installed, same
// posture as markTruncated. Overwrites only when prob >= what is already tracked (zeroReasonTracker's own
// doc comment) — the first mark always wins outright (set starts false).
func markZeroReason(ctx context.Context, reason zeroReason, prob float64) {
	if t, ok := ctx.Value(zeroReasonTrackerKey{}).(*zeroReasonTracker); ok {
		t.mu.Lock()
		if !t.set || prob >= t.prob {
			t.reason, t.prob, t.set = reason, prob, true
		}
		t.mu.Unlock()
	}
}

// docIDKey/withDocID/docIDFromContext carry a chunk's parent-document identity (DocID, as stored at
// ingest) onto ctx for entityGuard's doc-identity widening (24RETR-P19, Fix A) — the SAME "additive,
// carried on ctx, costs no signature change" shape truncationTracker already uses just above (see its
// own doc comment for why that shape was chosen). Every EXISTING ChunkBacksClaim/ChunkEntailmentScore/
// WholeChunkEntailmentScore call site — everywhere in gates/, every fixture built over a bare
// context.Background() — is unaffected byte for byte: docIDFromContext returns "" when nothing
// installed one, and entityGuard with docID=="" is IDENTICAL to the pre-widening chunk-only check
// (ChunkOrDocumentMentionsAllEntities's own doc comment: an empty docID contributes no matching
// tokens). Only the new *DocScoped entry points below ever call withDocID.
type docIDKey struct{}

func withDocID(ctx context.Context, docID string) context.Context {
	return context.WithValue(ctx, docIDKey{}, docID)
}

func docIDFromContext(ctx context.Context) string {
	docID, _ := ctx.Value(docIDKey{}).(string)
	return docID
}

// ChunkBacksClaimTruncated is ChunkBacksClaim's richer sibling for a caller that holds a SHORTER, known-
// safe premise to fall back to when the first one does not fit the entailer's window (parent-child
// chunking arc, Step 2's truncation invariant). truncated reports whether ANY sentence-level Entails call
// this evaluation made hit ErrWouldTruncate — one truncated sentence makes the WHOLE verdict untrustworthy
// (ChunkBacksClaim ORs over sentences and refuses on the first contradiction, so a truncated sentence
// could have been the one that proved or disproved the claim), which is why the caller is expected to
// discard `backed` entirely and re-ask with a shorter premise rather than trust a partial verdict.
func ChunkBacksClaimTruncated(chunkText, claim string) (backed, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	backed = defaultVeto.ChunkBacksClaim(ctx, chunkText, claim)
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return backed, truncated
}

// ChunkBacksClaimWithFallback asks whether primary backs claim; if that evaluation could not see all of
// primary (ErrWouldTruncate, 24ENTAIL-P3), it retries with fallback — a caller-supplied SHORTER premise
// (parent-child chunking arc, Step 2: the parent is primary, the child is fallback) already believed to
// fit. usedFallback reports whether the retry happened; the caller (services/agent/backing.go's
// keptCitations) carries that fact onto the SURVIVING CLAIM as grounding.Claim.GroundedChildOnly, a
// per-claim provenance fact on the wire — not a package-level aggregate here. An operator on an air-gapped
// box needs to see WHICH answer was graded on less context, not a rate fetched from a separate surface
// that cannot be correlated back to it (Producer.Attestation's own reasoning, at claim granularity).
// fallback == "" or fallback == primary is treated as nothing further to try: retrying identical text a
// second time cannot change a verdict already reached over it.
func ChunkBacksClaimWithFallback(primary, fallback, claim string) (backed, usedFallback bool) {
	backed, truncated := ChunkBacksClaimTruncated(primary, claim)
	if !truncated || fallback == "" || fallback == primary {
		return backed, false
	}
	backed, _ = ChunkBacksClaimTruncated(fallback, claim)
	return backed, true
}

// ChunkBacksClaimTruncatedDocScoped mirrors ChunkBacksClaimTruncated exactly, additionally carrying
// docID onto ctx (withDocID) so entityGuard sees the chunk's parent-document identity as a second
// evidence scope — 24RETR-P19 Fix A, the claim-side counterpart of ChunkOrDocumentMentionsAllEntities'
// own v1.1 widening of the QUESTION-side guard (see its doc comment for the shared rationale: a claim
// restating its own source document's name, e.g. "the Investigatory Powers Act 2016...", has no
// obligation to have that name repeated back inside the body text a chunk actually carries).
// docID == "" behaves exactly like ChunkBacksClaimTruncated (see docIDFromContext's own doc comment).
func ChunkBacksClaimTruncatedDocScoped(chunkText, docID, claim string) (backed, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	ctx = withDocID(ctx, docID)
	backed = defaultVeto.ChunkBacksClaim(ctx, chunkText, claim)
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return backed, truncated
}

// ChunkBacksClaimWithFallbackDocScoped mirrors ChunkBacksClaimWithFallback exactly, doc-identity-scoped
// (ChunkBacksClaimTruncatedDocScoped above). This is services/agent/backing.go's stage-2 citation-
// survival call after Fix A — it MUST see the SAME widened guard cmd/scd/attribute.go's stage-1 scoring
// call does (ChunkEntailmentScoreWithFallbackDocScoped below), the CRITICAL CONSISTENCY CONSTRAINT
// 24RETR-P19's own docket states explicitly: WholeChunkBacksClaim's doc comment, just below, already
// records the one time this repo shipped exactly this mismatch (207 of 350 stage-1 certifications
// silently downgraded because stage 2 asked "the same" question a different way) — Fix A must not
// reopen that shape with a NEW pair of independently-widened guards.
func ChunkBacksClaimWithFallbackDocScoped(primary, fallback, docID, claim string) (backed, usedFallback bool) {
	backed, truncated := ChunkBacksClaimTruncatedDocScoped(primary, docID, claim)
	if !truncated || fallback == "" || fallback == primary {
		return backed, false
	}
	backed, _ = ChunkBacksClaimTruncatedDocScoped(fallback, docID, claim)
	return backed, true
}

// ChunkBacksClaimWithFallbackDocScopedReason reports WHY ChunkBacksClaimWithFallbackDocScoped refused
// the SAME (primary, fallback, docID, claim) — D-40, docs/07 §4 rev 4's `citation_withheld`.
// services/agent/backing.go's `backs` calls this ONLY when the plain function above already refused,
// so the common (backed) path pays no extra cost and the two calls are never asked to disagree about
// backed itself — this function's own backed/usedFallback are DISCARDED by that caller, kept here only
// because they fall out of the SAME invariant this file already documents (ChunkBacksClaim(t,c) ==
// ChunkEntailmentScore(t,c) >= Threshold), so asking the score path a second time for a reason can be
// verified, not merely assumed, to reach the identical verdict. reason is the raw zeroReason string
// (CitationWithheldFor maps it onto D-40's bool); "" whenever the zero reason was never set.
func ChunkBacksClaimWithFallbackDocScopedReason(primary, fallback, docID, claim string) (backed, usedFallback bool, reason string) {
	score, usedFallback, reason, _ := ChunkEntailmentScoreWithFallbackDocScopedReason(primary, fallback, docID, claim)
	return score >= defaultVeto.Threshold, usedFallback, reason
}

// W1 (24GROUND-P33 architecture review, 2026-08-27; docs/00-PRODUCT.md §6's "refusal is a SYSTEM
// property" invariant): the generative attribution turn is DELETED, not fixed — attributeOne asked a
// 7B model to pick one of several numbered passages, and listwise index-picking by a generative model
// is a documented position- and count-biased, non-deterministic operation (measured: the SAME
// question, three identical requests, three different claims — one run cannot tell "the corpus lacks
// this" from "the model's own selector missed it this time"). The principle it rested on — provenance
// must be the MODEL's OWN assertion, never the product's choice of a chunk the veto liked — added ZERO
// safety: the NLI veto is the certificate regardless of who nominated the chunk. Its replacement asks
// the SAME cross-encoder the SAME question about EVERY candidate independently (no candidate sees any
// other, so there is no list to be positioned within or counted against) and takes the argmax. This is
// PER-PAIR judgment, not a new mechanism: everything below is the EXISTING sentence/line decomposition
// and the EXISTING numericGuard/denialGuard/contradiction conditions ChunkBacksClaim already applies,
// merely returning the calibrated probability each condition would have thresholded rather than a
// bool, so several candidates' verdicts can be RANKED against each other instead of only individually
// gated. ChunkBacksClaim, sentenceBacks and factBacks are UNCHANGED, byte for byte — this is additive.
//
// THE INVARIANT THIS PRESERVES: ChunkBacksClaim(t, c) == (ChunkEntailmentScore(t, c) >= Threshold),
// for any (t, c), by construction — an OR of bools becomes a MAX of scores, an AND becomes a MIN, and
// every place a guard or a contradiction forced `false` forces `0` here instead (0 can never clear a
// threshold above 0). This is not a second opinion about support; it is the SAME one, scored, so
// gates/grounding-support's whole condition set governs the argmax path with no separate proof needed.
//
// ChunkEntailmentScore returns the highest calibrated entailment score chunkText offers claim — the
// same per-sentence OR the boolean path performs, with the same contradiction poison (a contradicting
// sentence zeroes the whole chunk's score, matching ChunkBacksClaim's early "poisoned" return).
func (v Veto) ChunkEntailmentScore(ctx context.Context, chunkText, claim string) float64 {
	// Mirrors ChunkBacksClaim's own entityGuard call exactly (same guard, same chunk-scope, 0 in place
	// of false) — required to preserve ChunkBacksClaim(t,c) == (ChunkEntailmentScore(t,c) >= Threshold).
	if !entityGuard(ctx, chunkText, claim) {
		markZeroReason(ctx, zeroReasonEntityGuard, 0)
		return 0
	}
	// claimContentFloor (A1, ticket #8): same chunk-scope, same "0 in place of false" mirror.
	if !claimContentFloor(claim) {
		markZeroReason(ctx, zeroReasonContentFloor, 0)
		return 0
	}
	best := 0.0
	var prevSentence string
	for _, sentence := range splitSentences(chunkText) {
		if v.sentenceContradicts(ctx, sentence, prevSentence, claim) {
			return 0 // a contradicting fact poisons the chunk, same posture as ChunkBacksClaim; sentenceContradicts already marked the reason
		}
		if s := v.factScore(ctx, sentence, claim); s > best {
			best = s
		}
		prevSentence = sentence
	}
	return best
}

// factScore mirrors factBacks: EVERY line of the claim must find SOME line of the sentence that backs
// it (an AND over claimFacts, an OR over chunkFacts per claimFact) — scored, the AND becomes the
// MINIMUM across claimFacts (a conjunction is only as strong as its weakest member) and the OR becomes
// the MAXIMUM across chunkFacts. Any claimFact that finds no backing chunkFact (best == 0) zeroes the
// whole sentence's score, matching factBacks' early "return false".
func (v Veto) factScore(ctx context.Context, sentence, claim string) float64 {
	chunkFacts := splitLines(sentence)
	claimFacts := splitLines(claim)
	minScore := 0.0
	for i, claimFact := range claimFacts {
		bestForFact := 0.0
		for _, chunkFact := range chunkFacts {
			if s := v.sentenceScore(ctx, chunkFact, claimFact); s > bestForFact {
				bestForFact = s
			}
		}
		if bestForFact == 0 {
			return 0
		}
		if i == 0 || bestForFact < minScore {
			minScore = bestForFact
		}
	}
	return minScore
}

// sentenceScore mirrors sentenceBacks exactly: the SAME five deterministic guards, in the SAME
// order, then the SAME Entailer call — returning the raw Entailment probability (0 if any guard
// refuses, if the label is not Entailment, or if the Entailer errors) instead of thresholding it
// here. The threshold is applied once, by the caller, against the ARGMAX across candidates
// (ChunkBacksClaim applies it here instead, per pair — the two are the same comparison at different
// scopes).
func (v Veto) sentenceScore(ctx context.Context, chunkText, claim string) float64 {
	if !numericGuard(chunkText, claim) {
		markZeroReason(ctx, zeroReasonNumericGuard, 0)
		return 0
	}
	if !denialGuard(chunkText, claim) {
		markZeroReason(ctx, zeroReasonDenialGuard, 0)
		return 0
	}
	if !redactionGuard(chunkText, claim) {
		markZeroReason(ctx, zeroReasonRedactionGuard, 0)
		return 0
	}
	// 24GROUND-P41: same hoist as sentenceBacks above — deterministic, backend-independent, checked
	// before the Entailer is ever consulted.
	if !frameGuard(chunkText, claim) {
		markZeroReason(ctx, zeroReasonFrameGuard, 0)
		return 0
	}
	if !adjunctGuard(chunkText, claim) {
		markZeroReason(ctx, zeroReasonAdjunctGuard, 0)
		return 0
	}
	lab, prob, err := v.Entailer.Entails(ctx, chunkText, claim)
	if err != nil {
		if errors.Is(err, ErrWouldTruncate) {
			markTruncated(ctx) // 24ENTAIL-P3: this sentence did not fit the entailer's window
		} else {
			markZeroReason(ctx, zeroReasonEntailerError, 0)
		}
		return 0
	}
	if lab != LabelEntailment {
		markZeroReason(ctx, zeroReasonNonEntailment, prob)
		return 0
	}
	return prob
}

// ChunkEntailmentScoreTruncated mirrors ChunkBacksClaimTruncated exactly, for the score-based path:
// truncated reports whether ANY sentence-level Entails call hit ErrWouldTruncate, in which case score
// is untrustworthy and the caller must retry with a shorter premise rather than rank on it.
func ChunkEntailmentScoreTruncated(chunkText, claim string) (score float64, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	score = defaultVeto.ChunkEntailmentScore(ctx, chunkText, claim)
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return score, truncated
}

// ChunkEntailmentScoreWithFallback mirrors ChunkBacksClaimWithFallback exactly (the parent-child
// chunking arc's truncation invariant, reused unchanged for the score-based path W1 needs): scores
// primary first; if primary would truncate, retries with the caller's shorter fallback premise.
func ChunkEntailmentScoreWithFallback(primary, fallback, claim string) (score float64, usedFallback bool) {
	score, truncated := ChunkEntailmentScoreTruncated(primary, claim)
	if !truncated || fallback == "" || fallback == primary {
		return score, false
	}
	score, _ = ChunkEntailmentScoreTruncated(fallback, claim)
	return score, true
}

// ChunkEntailmentScoreTruncatedDocScoped mirrors ChunkEntailmentScoreTruncated exactly, doc-identity-
// scoped (see ChunkBacksClaimTruncatedDocScoped, 24RETR-P19 Fix A) — this is cmd/scd/attribute.go's
// stage-1 scoring call (attributeByArgmax's scoreOf, native-entailer arm).
func ChunkEntailmentScoreTruncatedDocScoped(chunkText, docID, claim string) (score float64, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	ctx = withDocID(ctx, docID)
	score = defaultVeto.ChunkEntailmentScore(ctx, chunkText, claim)
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return score, truncated
}

// ChunkEntailmentScoreWithFallbackDocScoped mirrors ChunkEntailmentScoreWithFallback exactly, doc-
// identity-scoped. See ChunkBacksClaimWithFallbackDocScoped's own doc comment for the CRITICAL
// CONSISTENCY CONSTRAINT this and its stage-2 sibling must both honour.
func ChunkEntailmentScoreWithFallbackDocScoped(primary, fallback, docID, claim string) (score float64, usedFallback bool) {
	score, truncated := ChunkEntailmentScoreTruncatedDocScoped(primary, docID, claim)
	if !truncated || fallback == "" || fallback == primary {
		return score, false
	}
	score, _ = ChunkEntailmentScoreTruncatedDocScoped(fallback, docID, claim)
	return score, true
}

// ChunkEntailmentScoreTruncatedDocScopedReason mirrors ChunkEntailmentScoreTruncatedDocScoped exactly,
// additionally reporting WHY the score is 0 (zeroReason's own doc comment above) — 24RETR-P20 Phase 0.
// reason is "" whenever score > 0 (nothing to explain — the docket's own "(absent when score>0)").
func ChunkEntailmentScoreTruncatedDocScopedReason(chunkText, docID, claim string) (score float64, truncated bool, reason string, prob float64) {
	ctx, tTracker := withTruncationTracker(context.Background())
	ctx, zTracker := withZeroReasonTracker(ctx)
	ctx = withDocID(ctx, docID)
	score = defaultVeto.ChunkEntailmentScore(ctx, chunkText, claim)
	tTracker.mu.Lock()
	truncated = tTracker.hit
	tTracker.mu.Unlock()
	if score == 0 {
		zTracker.mu.Lock()
		if zTracker.set {
			reason, prob = string(zTracker.reason), zTracker.prob
		}
		zTracker.mu.Unlock()
	}
	return score, truncated, reason, prob
}

// ChunkEntailmentScoreWithFallbackDocScopedReason mirrors ChunkEntailmentScoreWithFallbackDocScoped
// exactly, additionally reporting zero_reason — 24RETR-P20 Phase 0. When the primary premise truncated and
// no distinct fallback premise was available to retry (or the retry ALSO truncated), reason is
// "truncated-no-fallback" — decided HERE, one layer above ChunkEntailmentScore itself, because only this
// layer knows whether a shorter premise existed to fall back to (ChunkEntailmentScoreTruncatedDocScopedReason
// on its own cannot distinguish "truncated, nothing shorter to try" from "truncated, about to be retried").
func ChunkEntailmentScoreWithFallbackDocScopedReason(primary, fallback, docID, claim string) (score float64, usedFallback bool, reason string, prob float64) {
	var truncated bool
	score, truncated, reason, prob = ChunkEntailmentScoreTruncatedDocScopedReason(primary, docID, claim)
	if score > 0 {
		return score, false, "", 0
	}
	if !truncated {
		return score, false, reason, prob
	}
	if fallback == "" || fallback == primary {
		return score, false, string(zeroReasonTruncatedNoFallback), 0
	}
	score, truncated, reason, prob = ChunkEntailmentScoreTruncatedDocScopedReason(fallback, docID, claim)
	if score > 0 {
		return score, true, "", 0
	}
	if truncated {
		return score, true, string(zeroReasonTruncatedNoFallback), 0
	}
	return score, true, reason, prob
}

// WholeChunkEntailmentScore is a SINGLE call against the whole, unsplit chunkText and claim — for a
// verifier candidate whose OWN internal chunking/aggregation strategy already handles a multi-sentence
// premise (24RETR-P4 Phase 1, 2026-09-03 unblock directive, Step A/B1). ChunkEntailmentScore's own
// per-sentence decomposition is the INCUMBENT's strategy for finding whether some sentence of a
// multi-fact chunk backs the claim — cheap only because its entailer is a native ~1-2ms ONNX call; a
// candidate that pays a real model forward pass per call (a Python-served challenger) would multiply
// that same ~500-call fan-out into minutes, and its own bake-off characterization (the accuracy numbers
// this arc already adjudicated it on) never went through that decomposition either — it scored whole
// passages directly. This function is that same shape, wired into the real pipeline: one call, matching
// what was actually measured and frozen.
//
// entityGuard runs first, exactly as ChunkEntailmentScore does — the one deterministic gate that is
// still meaningful at chunk scope regardless of how the entailment call itself decomposes internally.
// numericGuard/denialGuard are NOT applied here: both are sentence-scoped by construction (each compares
// ONE sentence's own numbers/negation against the claim) and have no chunk-scope equivalent to fall back
// to — the same posture the Step 2a bake-off itself already had (it never applied them either, so this
// keeps the production measurement consistent with what was actually adjudicated, not a new, unmeasured
// combination). This is an ADDITIVE function: ChunkEntailmentScore, sentenceScore, sentenceContradicts,
// entityGuard, numericGuard and denialGuard are all byte-for-byte unchanged by its existence.
func (v Veto) WholeChunkEntailmentScore(ctx context.Context, chunkText, claim string) float64 {
	if !entityGuard(ctx, chunkText, claim) {
		markZeroReason(ctx, zeroReasonEntityGuard, 0)
		return 0
	}
	// claimContentFloor (A1, ticket #8): same chunk-scope, same "0 in place of false" mirror.
	if !claimContentFloor(claim) {
		markZeroReason(ctx, zeroReasonContentFloor, 0)
		return 0
	}
	lab, prob, err := v.Entailer.Entails(ctx, chunkText, claim)
	if err != nil {
		if errors.Is(err, ErrWouldTruncate) {
			markTruncated(ctx)
		} else {
			markZeroReason(ctx, zeroReasonEntailerError, 0)
		}
		return 0
	}
	if lab != LabelEntailment {
		markZeroReason(ctx, zeroReasonNonEntailment, prob)
		return 0
	}
	return prob
}

// WholeChunkEntailmentScoreTruncated mirrors ChunkEntailmentScoreTruncated exactly, for the single-call
// path: truncated reports whether the one Entails call hit ErrWouldTruncate, in which case score is
// untrustworthy and the caller must retry with a shorter premise rather than rank on it.
func WholeChunkEntailmentScoreTruncated(chunkText, claim string) (score float64, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	score = defaultVeto.WholeChunkEntailmentScore(ctx, chunkText, claim)
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return score, truncated
}

// WholeChunkEntailmentScoreWithFallback mirrors ChunkEntailmentScoreWithFallback exactly (the
// parent-child chunking arc's truncation invariant, reused unchanged): scores primary first; if primary
// would truncate, retries with the caller's shorter fallback premise.
func WholeChunkEntailmentScoreWithFallback(primary, fallback, claim string) (score float64, usedFallback bool) {
	score, truncated := WholeChunkEntailmentScoreTruncated(primary, claim)
	if !truncated || fallback == "" || fallback == primary {
		return score, false
	}
	score, _ = WholeChunkEntailmentScoreTruncated(fallback, claim)
	return score, true
}

// WholeChunkEntailmentScoreTruncatedDocScoped mirrors WholeChunkEntailmentScoreTruncated exactly,
// doc-identity-scoped (24RETR-P19 Fix A) — cmd/scd/attribute.go's stage-1 scoring call, challenger arm.
func WholeChunkEntailmentScoreTruncatedDocScoped(chunkText, docID, claim string) (score float64, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	ctx = withDocID(ctx, docID)
	score = defaultVeto.WholeChunkEntailmentScore(ctx, chunkText, claim)
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return score, truncated
}

// WholeChunkEntailmentScoreWithFallbackDocScoped mirrors WholeChunkEntailmentScoreWithFallback exactly,
// doc-identity-scoped. See ChunkBacksClaimWithFallbackDocScoped's own doc comment for the CRITICAL
// CONSISTENCY CONSTRAINT this and its stage-2 sibling (WholeChunkBacksClaimWithFallbackDocScoped) must
// both honour.
func WholeChunkEntailmentScoreWithFallbackDocScoped(primary, fallback, docID, claim string) (score float64, usedFallback bool) {
	score, truncated := WholeChunkEntailmentScoreTruncatedDocScoped(primary, docID, claim)
	if !truncated || fallback == "" || fallback == primary {
		return score, false
	}
	score, _ = WholeChunkEntailmentScoreTruncatedDocScoped(fallback, docID, claim)
	return score, true
}

// WholeChunkEntailmentScoreTruncatedDocScopedReason mirrors WholeChunkEntailmentScoreTruncatedDocScoped
// exactly, additionally reporting WHY the score is 0 — 24RETR-P20 Phase 0. This is the CHALLENGER
// (whole-chunk) path's own reason: for it, entity-guard/content-floor/non-entailment/entailer-error are a
// COMPLETE mapping (WholeChunkEntailmentScore's own doc comment: no sentence-scoped guards apply here at
// all), so this function never reports numeric-guard/denial-guard/redaction-guard.
func WholeChunkEntailmentScoreTruncatedDocScopedReason(chunkText, docID, claim string) (score float64, truncated bool, reason string, prob float64) {
	ctx, tTracker := withTruncationTracker(context.Background())
	ctx, zTracker := withZeroReasonTracker(ctx)
	ctx = withDocID(ctx, docID)
	score = defaultVeto.WholeChunkEntailmentScore(ctx, chunkText, claim)
	tTracker.mu.Lock()
	truncated = tTracker.hit
	tTracker.mu.Unlock()
	if score == 0 {
		zTracker.mu.Lock()
		if zTracker.set {
			reason, prob = string(zTracker.reason), zTracker.prob
		}
		zTracker.mu.Unlock()
	}
	return score, truncated, reason, prob
}

// WholeChunkEntailmentScoreWithFallbackDocScopedReason mirrors WholeChunkEntailmentScoreWithFallbackDocScoped
// exactly, additionally reporting zero_reason — see ChunkEntailmentScoreWithFallbackDocScopedReason's own
// doc comment for why "truncated-no-fallback" is decided at this layer, not inside the scorer itself. This
// is the function cmd/scd/attribute.go's attributeByArgmax wires up when the challenger whole-chunk arm is
// active (grounding.ChallengerWholeChunkModeActive) — the arm 24RETR-P20's own evidence names as the
// current DOMINANT stage of the FalseRefused floor.
func WholeChunkEntailmentScoreWithFallbackDocScopedReason(primary, fallback, docID, claim string) (score float64, usedFallback bool, reason string, prob float64) {
	var truncated bool
	score, truncated, reason, prob = WholeChunkEntailmentScoreTruncatedDocScopedReason(primary, docID, claim)
	if score > 0 {
		return score, false, "", 0
	}
	if !truncated {
		return score, false, reason, prob
	}
	if fallback == "" || fallback == primary {
		return score, false, string(zeroReasonTruncatedNoFallback), 0
	}
	score, truncated, reason, prob = WholeChunkEntailmentScoreTruncatedDocScopedReason(fallback, docID, claim)
	if score > 0 {
		return score, true, "", 0
	}
	if truncated {
		return score, true, string(zeroReasonTruncatedNoFallback), 0
	}
	return score, true, reason, prob
}

// WholeChunkBacksClaim mirrors ChunkBacksClaim's own relationship to ChunkEntailmentScore
// (ChunkBacksClaim(t,c) == ChunkEntailmentScore(t,c) >= Threshold, this file's own documented
// equivalence) for the single-call path: WholeChunkBacksClaim(t,c) == WholeChunkEntailmentScore(t,c)
// >= Threshold. Required so that services/agent/backing.go's stage-2 citation-survival check
// (keptCitations -> backs -> ChunkBacksClaimWithFallback today) can be given the SAME single-call
// treatment as attributeByArgmax's stage-1 scoring call — 24RETR-P4 Phase 1, 2026-09-03 unblock
// directive, found necessary when stage 1 certified `measured` and stage 2, still calling the
// per-sentence-decomposed boolean path against the SAME challenger entailer, silently disagreed and
// downgraded the claim back to `ungrounded` on the majority of stage-1 certifications in the first
// production run (207 of 350, measured directly from that run's logs) — an internal inconsistency,
// not a real accuracy finding about the candidate, and not what "one change, one measurement" was
// supposed to produce. Both stages must ask the SAME question the SAME way for a challenger's
// production numbers to mean anything.
func WholeChunkBacksClaim(chunkText, claim string) bool {
	return defaultVeto.WholeChunkEntailmentScore(context.Background(), chunkText, claim) >= defaultVeto.Threshold
}

// WholeChunkBacksClaimTruncated mirrors ChunkBacksClaimTruncated exactly, for the single-call path.
func WholeChunkBacksClaimTruncated(chunkText, claim string) (backed, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	score := defaultVeto.WholeChunkEntailmentScore(ctx, chunkText, claim)
	backed = score >= defaultVeto.Threshold
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return backed, truncated
}

// WholeChunkBacksClaimWithFallback mirrors ChunkBacksClaimWithFallback exactly, for the single-call
// path — same truncation-retry shape, same fallback semantics.
func WholeChunkBacksClaimWithFallback(primary, fallback, claim string) (backed, usedFallback bool) {
	backed, truncated := WholeChunkBacksClaimTruncated(primary, claim)
	if !truncated || fallback == "" || fallback == primary {
		return backed, false
	}
	backed, _ = WholeChunkBacksClaimTruncated(fallback, claim)
	return backed, true
}

// WholeChunkBacksClaimTruncatedDocScoped mirrors WholeChunkBacksClaimTruncated exactly, doc-identity-
// scoped (24RETR-P19 Fix A) — services/agent/backing.go's stage-2 citation-survival call, challenger arm.
func WholeChunkBacksClaimTruncatedDocScoped(chunkText, docID, claim string) (backed, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	ctx = withDocID(ctx, docID)
	score := defaultVeto.WholeChunkEntailmentScore(ctx, chunkText, claim)
	backed = score >= defaultVeto.Threshold
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return backed, truncated
}

// WholeChunkBacksClaimWithFallbackDocScoped mirrors WholeChunkBacksClaimWithFallback exactly, doc-
// identity-scoped — same truncation-retry shape, same fallback semantics. See
// ChunkBacksClaimWithFallbackDocScoped's own doc comment for the CRITICAL CONSISTENCY CONSTRAINT this
// and its stage-1 sibling (WholeChunkEntailmentScoreWithFallbackDocScoped) must both honour.
func WholeChunkBacksClaimWithFallbackDocScoped(primary, fallback, docID, claim string) (backed, usedFallback bool) {
	backed, truncated := WholeChunkBacksClaimTruncatedDocScoped(primary, docID, claim)
	if !truncated || fallback == "" || fallback == primary {
		return backed, false
	}
	backed, _ = WholeChunkBacksClaimTruncatedDocScoped(fallback, docID, claim)
	return backed, true
}

// WholeChunkBacksClaimWithFallbackDocScopedReason reports WHY WholeChunkBacksClaimWithFallbackDocScoped
// refused — see ChunkBacksClaimWithFallbackDocScopedReason's own doc comment for the invariant this
// rests on, why `reason` is the raw zeroReason string, and why this is called only on the refusal path.
func WholeChunkBacksClaimWithFallbackDocScopedReason(primary, fallback, docID, claim string) (backed, usedFallback bool, reason string) {
	score, usedFallback, reason, _ := WholeChunkEntailmentScoreWithFallbackDocScopedReason(primary, fallback, docID, claim)
	return score >= defaultVeto.Threshold, usedFallback, reason
}

// Veto is the product-side veto, holding the injected Entailer and the calibrated threshold.
type Veto struct {
	Entailer  Entailer
	Threshold float64
}

// lexicalEntailer wraps the current lexical decision as an Entailer so U1 introduces the seam with
// behaviour unchanged. Retired at U5 when the real specialist lands.
type lexicalEntailer struct{}

func (lexicalEntailer) Entails(_ context.Context, premise, hypothesis string) (Label, float64, error) {
	if sentenceBacksClaim(premise, hypothesis) {
		return LabelEntailment, 1, nil
	}
	return LabelNeutral, 0, nil
}

// NewLexicalVeto is the U1 default: the seam wired to the lexical stub. Behaviour == the pre-seam veto.
func NewLexicalVeto() Veto { return Veto{Entailer: lexicalEntailer{}, Threshold: 0.5} }

// ChunkBacksClaim (method) is the seam entry: per-sentence OR, each sentence's per-fact decision routed
// through the Entailer.
func (v Veto) ChunkBacksClaim(ctx context.Context, chunkText, claim string) bool {
	// 24GROUND-P30 Step 4 (W4): the chunk-scoped entity guard, same posture as numericGuard/denialGuard —
	// a deterministic precondition that refuses without consulting the Entailer. Chunk-scoped, not
	// per-fragment (entityGuard's own doc comment has the reasoning), and checked ONCE here rather than
	// inside sentenceBacks/factBacks, which stay byte-for-byte unchanged.
	if !entityGuard(ctx, chunkText, claim) {
		return false
	}
	// claimContentFloor (A1, ticket #8): same chunk-scope precondition as entityGuard, checked once here
	// rather than inside factBacks/sentenceBacks (which stay byte-for-byte unchanged, same posture the
	// entityGuard comment above already states for its own placement).
	if !claimContentFloor(claim) {
		return false
	}
	backed := false
	var prevSentence string
	for _, sentence := range splitSentences(chunkText) {
		if v.factBacks(ctx, sentence, claim) {
			backed = true
		}
		if v.sentenceContradicts(ctx, sentence, prevSentence, claim) {
			return false // a contradicting fact poisons the chunk, even if another fact backs the claim
		}
		prevSentence = sentence
	}
	return backed
}

// sentenceContradicts reports whether the chunk sentence CONTRADICTS the claim (the Entailer's Contradiction
// label, AT OR ABOVE the same calibrated threshold sentenceBacks requires of Entailment). A chunk that both
// states and contradicts a claim does not ground it (the stricter contradiction guard,
// docs/design/meaning-aware-veto.md) — but a near-zero-confidence Contradiction is the Entailer's argmax
// over an uninformative premise (24INGEST-P2, measured: a bare heading fragment like "## 4." scores
// Contradiction at 0.2% against an unrelated claim), not a real signal that the chunk denies the claim, and
// must not poison a sentence elsewhere in the same chunk that entails it at 95%+. Inert under the lexical
// stub, which never returns Contradiction.
//
// CWP-3 (24GROUND-P51, D-35): a topical/entity-overlap precondition, checked BEFORE the Entailer is
// consulted, mirroring entityGuard/claimContentFloor's own posture for the admission side. The real
// cross-encoder NLI model is poorly calibrated between Neutral and Contradiction on topically-unrelated
// premise/hypothesis pairs — it argmaxes Contradiction at 0.9+ confidence for sentences that share no
// subject matter at all (measured: "The seal holds."/"The quarterly report ships on Friday." at 0.91) — so
// a bare label+threshold check poisons chunks the sentence never actually denies. sharesTopicalContent is
// deliberately NEITHER of the two naive mechanisms CWP-3 names as insufficient: not bare entity identity
// (G-CWP-neg's "seal"/"valve B" pairs share no capitalized entity and must still poison), and not bare
// content-token identity (G-CWP-ctl-genericword's ACOG/SUSAT pair shares only the generic verb "used" and
// must NOT poison).
// precedingSentence is the chunk's own immediately preceding sentence (splitSentences order), or "" for
// the chunk's first sentence — CWP-4's (24GROUND-P54) antecedent for a bare pronoun subject. Never the
// claim: resolving a pronoun to the claim's own subject is the naive mechanism G-CWP-ctl-pronoun-
// wrongantecedent exists to catch (CONTRACT §1 CWP-4).
func (v Veto) sentenceContradicts(ctx context.Context, sentence, precedingSentence, claim string) bool {
	if !sharesTopicalContentResolved(sentence, precedingSentence, claim) {
		return false // no genuine topical/entity overlap: a high-confidence Contradiction here is the
		// model's own Neutral/Contradiction miscalibration on an unrelated pair, not evidence the sentence
		// denies the claim (CWP-3) — fails closed on the REFUSAL side, same as an Entailer error already does.
	}
	lab, prob, err := v.Entailer.Entails(ctx, sentence, claim)
	if err != nil {
		if errors.Is(err, ErrWouldTruncate) {
			markTruncated(ctx) // 24ENTAIL-P3: this sentence did not fit the entailer's window
		}
		return false // cannot determine; the backs-side already fails closed on error
	}
	poisoned := lab == LabelContradiction && prob >= v.Threshold
	if poisoned {
		// The Entailer ran and said Contradiction, not Entailment — "non-entailment", same as any other
		// non-Entailment label, carrying the raw prob (this file's own zeroReason doc comment).
		markZeroReason(ctx, zeroReasonNonEntailment, prob)
	}
	return poisoned
}

// splitSentences divides a paragraph chunk into its sentences — the granularity at which support is decided.
// A boundary is a sentence terminator ('.', '!' or '?') followed by whitespace or the end of the text; a
// period BETWEEN digits ("47.3") is not a boundary (its next rune is a digit, not whitespace), so decimal
// values survive as one token. Deliberately simple — it does not resolve abbreviations. A mis-split is on
// the safe side of the asymmetry (docs/01 §7): each half is still checked whole, so it can only REFUSE a
// claim that straddles the split, never ADMIT a cross-fact recombination.
//
// 24GROUND-P29: a markdown table ROW is ALSO a boundary, on both sides of it, regardless of punctuation.
// A table row ends in `|` and a newline, never `.`/`!`/`?`, so the punctuation rule alone never sees a
// boundary inside one, and a whole multi-row table collapses into ONE segment — vacating 24GROUND-P9's
// entire per-fact defence, since `Veto.ChunkBacksClaim`'s per-segment OR has only one segment to OR over.
// Measured: a chunk-scoped premise built from exactly this shape (a decision-log table row naming two
// process names) let a fabricated cross-row claim score Entailment. `isTableRowBoundary` treats a line
// that starts and ends with `|` once trimmed as its own segment, isolated from whatever comes before or
// after it — a real table ROW and its `|---|` separator row are both this shape, so one rule covers
// both, and a degenerate lone `|` line the same conservative way. MORE splitting, never less, is the
// only safe direction here (the same asymmetry the punctuation rule above already states): an
// over-split premise refuses a true claim, honestly and recoverably; an under-split one admits a false
// one, cited.
func splitSentences(s string) []string {
	var out []string
	var b strings.Builder
	flush := func() {
		if seg := strings.TrimSpace(b.String()); seg != "" {
			out = append(out, seg)
		}
		b.Reset()
	}
	scan := func(line string) {
		runes := []rune(line)
		for i, r := range runes {
			b.WriteRune(r)
			if r == '.' || r == '!' || r == '?' {
				if i+1 >= len(runes) || unicode.IsSpace(runes[i+1]) {
					flush()
				}
			}
		}
	}
	for _, line := range strings.SplitAfter(s, "\n") {
		if line == "" {
			continue
		}
		if isTableRowBoundary(strings.TrimRight(line, "\n")) {
			flush() // whatever preceded this row is its own segment, never merged with the row
			scan(line)
			flush() // the row is its own segment too, never merged with what follows
			continue
		}
		scan(line)
	}
	flush()
	return out
}

// isTableRowBoundary reports whether a line (its own trailing newline, if any, already trimmed) is a
// markdown table row — see splitSentences' own doc comment for why this matters. A real row and its
// `|---|` separator both start and end with `|` once surrounding whitespace is trimmed; that one check
// covers both shapes, plus a degenerate lone `|` line the same conservative way.
func isTableRowBoundary(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "|") && strings.HasSuffix(t, "|")
}

// factBacksClaim decides whether ONE sentence (splitSentences' granularity, a full-stop-delimited unit)
// backs the claim, further dividing BOTH sides on the LINE axis, then the AND-CLAUSE axis, before applying
// sentenceBacksClaim's six conditions — 24GROUND-P23: `splitSentences` only recognises `.`/`!`/`?`, but
// `ingestion/ingest.py` chunks on blank lines only, so a bullet list or a plain word-wrapped pair arrives as
// ONE "sentence" here, and pooling ITS lines the same way 24GROUND-P9 pooled a paragraph's sentences lets a
// claim recombine one line's subject with another line's value. splitLines is the same per-fact OR, one axis
// finer, applied to BOTH the sentence and the claim: a multi-line claim (the degenerate case is the chunk
// cited back at itself, whole) is only backed when EVERY one of its own lines is independently backed by some
// line of the sentence — never by pooling the sentence's lines into one bag, which is exactly how G-SEG-a's
// cross-line recombination would sneak back in through condition (3)'s bigram check (a claim bigram formed
// from one line's tail and another's head never actually needs to occur for a per-line search to admit it, so
// the finer split, not a token-level tweak, is what the property requires — see CONTRACT.md §4's arm table).
//
// 24GROUND-P38 (SUP-3, CONTRACT.md §8-§10): the SAME per-fact OR, one axis finer again. A coordinating "and"
// joining two independent finite clauses within one LINE is a fact boundary too — `splitAndClauses` finds it
// (see its own doc comment for the discriminator that keeps a compound subject/predicate, or a hedge scoping
// only one conjunct, from being split into a false fact boundary). Applied to both sides exactly like the line
// axis: a claim is backed only when every one of its own and-clauses is independently backed by some and-
// clause of the sentence, never by pooling the sentence's clauses into one bag — which is exactly how a claim
// grafting one clause's entity onto another's value slipped past condition (3)'s bigram check and, separately,
// SUP-2's own admitsBlockRelocation fallback.
//
// WHEN NEITHER SIDE CONTAINS A NEWLINE OR A SPLITTABLE "AND" — every fixture in every OTHER grounding gate
// package, measured at zero of 539 ChunkBacksClaim calls across the whole `gates/` tree carrying a newline
// (24GROUND-P23, prover pass 167) — splitLines returns its input unchanged as a single-element slice and
// splitAndClauses does the same (no "and", or an "and" that fails its discriminator), so this reduces to
// exactly one call to sentenceBacksClaim(sentence, claim), identical to the pre-existing behaviour. Neither
// axis can change a verdict where its own trigger is absent.
func (v Veto) factBacks(ctx context.Context, sentence, claim string) bool {
	chunkFacts := splitClauseUnits(sentence)
	claimFacts := splitClauseUnits(claim)
	for _, claimFact := range claimFacts {
		backed := false
		for _, chunkFact := range chunkFacts {
			if v.sentenceBacks(ctx, chunkFact, claimFact) {
				backed = true
				break
			}
		}
		if !backed {
			return false
		}
	}
	return true
}

// splitClauseUnits applies splitLines (the newline axis, 24GROUND-P23) and then splitAndClauses (the
// and-clause axis, 24GROUND-P38) to every resulting line, flattening the result — the two axes compose the
// same way the line axis already composes with the sentence axis above it.
func splitClauseUnits(s string) []string {
	var out []string
	for _, line := range splitLines(s) {
		out = append(out, splitAndClauses(line)...)
	}
	return out
}

// splitAndClauses divides ONE fact-level line (no newline — that axis is already handled by splitLines) on a
// coordinating "and" that joins two INDEPENDENTLY value-bearing clauses — 24GROUND-P38 (SUP-3). A bare
// split-on-"and" is exactly what CONTRACT.md §8 forbids: it would ALSO cut a compound SUBJECT sharing one
// predicate ("the valve and the pump were inspected" — neither side alone states anything) or a hedge that
// scopes only its own conjunct (gates/grounding-frame-class's PINNED `r2_scoped_conjunct_over_refused`: "the
// pump may fail and the valve opens at 300 psi" must stay refused against "the valve opens at 300 psi", and a
// naive split would flip it by letting the second clause alone, hedge-free, admit the claim).
//
// THE DISCRIMINATOR IS STRUCTURAL, NOT A WORD LIST: a candidate split is trusted only once TWO OR MORE of
// its segments independently assert their own quantity (extractQuantities — the same signal numericGuard
// already reads off a sentence to find a fact's value, not vocabulary). "The primary loop operates at a
// pressure of 47.3 bar and the secondary loop operates at a pressure of 12.1 bar" has one on each side of
// its one "and" — two quantity-bearing segments — so it cuts. A compound PREDICATE that happens to carry a
// number on both sides ("...delivers 300 litres per minute and weighs 40 kilograms",
// gates/grounding-frame-position's ACCEPTED `e1`) still cuts — but no fixture anywhere in `gates/` tests the
// headless second segment alone (checked by hand against every "and"+digit chunk in the tree), so this
// approximation costs nothing measured, even though it is not a claim of correct grammar.
//
// FEWER THAN TWO QUANTITY-BEARING SEGMENTS: the line is returned unsplit — 24GROUND-P40 (SUP-4). One
// quantity-bearing segment beside one or more quantity-less segments ("the pump may fail and the valve
// opens at 300 psi") has nothing to graft ACROSS (a second quantity would be needed to borrow), so cutting
// it open only risks the compound-subject/hedge-scope misparse this discriminator exists to avoid
// (gates/grounding-frame-class's PINNED `r2_scoped_conjunct_over_refused`: cutting the hedge off would flip
// it from refused to admitted). Zero quantity-bearing segments is the original compound-SUBJECT case ("the
// valve and the pump were inspected" — neither side alone states anything) and stays unsplit too. But TWO
// OR MORE quantity-bearing segments must cut even when a THIRD, quantity-less segment sits among them
// (leading, medial, or trailing) — SUP-3 (§8) already requires the per-clause entity binding this split
// feeds when every segment carries a quantity; a quantity-less hedge sitting beside two quantity-bearing
// facts must not pool them back into one bag and reopen the exact graft SUP-3 closed. Conservative in the
// same direction as splitSentences' own doc comment (a mis-split only ever REFUSES more, never ADMITS a
// recombination it shouldn't), and simpler than resolving which subset of several "and"s in one line is
// safe to cut alone.
func splitAndClauses(line string) []string {
	fields := strings.Fields(line)
	var andAt []int
	for i, f := range fields {
		if strings.ToLower(strings.Trim(f, ".,;:!?()[]\"'")) == "and" {
			andAt = append(andAt, i)
		}
	}
	if len(andAt) == 0 {
		return []string{line}
	}
	bounds := append([]int{0}, andAt...)
	bounds = append(bounds, len(fields))
	segs := make([]string, 0, len(bounds)-1)
	for i := 0; i < len(bounds)-1; i++ {
		lo := bounds[i]
		if i > 0 {
			lo++ // skip the "and" token itself
		}
		hi := bounds[i+1]
		if lo >= hi {
			return []string{line} // an "and" with nothing (or another "and") beside it: not a clause boundary
		}
		segs = append(segs, strings.Join(fields[lo:hi], " "))
	}
	quantityBearing := 0
	for _, seg := range segs {
		if len(extractQuantities(seg)) > 0 {
			quantityBearing++
		}
	}
	if quantityBearing < 2 {
		// 24GROUND-P40 (SUP-4): fewer than two independently quantity-bearing segments — nothing for a
		// graft to borrow across, and cutting here only risks the compound-subject/hedge-scope misparse
		// this discriminator exists to avoid (gates/grounding-frame-class's PINNED
		// r2_scoped_conjunct_over_refused). Whole line stays unsplit.
		return []string{line}
	}
	return segs
}

// sentenceBacks routes the innermost per-fact decision through the Entailer: the fact backs the claim iff
// the Entailer labels it Entailment at/above threshold. Entailer error => fail closed (refuse).
func (v Veto) sentenceBacks(ctx context.Context, chunkText, claim string) bool {
	// U2: the deterministic numeric guard runs FIRST. A numeric mismatch (wrong value, wrong unit, or a
	// comparison the sentence does not entail) refuses without consulting the Entailer — the model is never
	// asked to be right about numbers (docs/design/meaning-aware-veto.md).
	if !numericGuard(chunkText, claim) {
		return false
	}
	// 24ENTAIL-P2: the deterministic denial-wrapper guard, same call position. A chunk that wraps the
	// claim's own text in an explicit denial/falsity marker ("FALSE: <claim>.", "<claim>, which is false.")
	// scores Entailment at >97% from the real specialist — indistinguishable from the bare claim, no
	// calibrated threshold separates them (AUDIT-FINDINGS-2026-08-16-PROVER172/173). The model is never
	// asked to be right about denial, same posture as numbers.
	if !denialGuard(chunkText, claim) {
		return false
	}
	// 24RETR-P6 (filed 2026-09-03, priority raised 2026-09-06): the deterministic redaction guard,
	// same call position as the two above. A chunk that states a figure as a redaction placeholder
	// (`***`) cannot confirm ANY specific value a claim asserts for it, however plausible the claim's
	// own number looks — the model is never asked to be right about a number the source withheld,
	// same posture as numericGuard/denialGuard.
	if !redactionGuard(chunkText, claim) {
		return false
	}
	// 24GROUND-P41: frame and adjunct preservation, deterministic and backend-independent, same call
	// position as the three guards above. See frameGuard/adjunctGuard's own doc comments.
	if !frameGuard(chunkText, claim) {
		return false
	}
	if !adjunctGuard(chunkText, claim) {
		return false
	}
	lab, prob, err := v.Entailer.Entails(ctx, chunkText, claim)
	if err != nil {
		if errors.Is(err, ErrWouldTruncate) {
			markTruncated(ctx) // 24ENTAIL-P3: this sentence did not fit the entailer's window
		}
		return false
	}
	return lab == LabelEntailment && prob >= v.Threshold
}

type relOp int

const (
	relEQ relOp = iota
	relGT
	relGE
	relLT
	relLE
)

type quantity struct {
	rel   relOp
	value float64
	unit  string
}

var numTokenRe = regexp.MustCompile(`^\d+(?:\.\d+)?$`)

func extractQuantities(text string) []quantity {
	fields := strings.Fields(text)
	clean := func(x string) string { return strings.ToLower(strings.Trim(x, ".,;:()")) }
	var qs []quantity
	for i, f := range fields {
		tok := strings.Trim(f, ".,;:()")
		if !numTokenRe.MatchString(tok) {
			continue
		}
		val, err := strconv.ParseFloat(tok, 64)
		if err != nil {
			continue
		}
		unit := ""
		if i+1 < len(fields) {
			unit = clean(fields[i+1])
		}
		p1, p2 := "", ""
		if i-1 >= 0 {
			p1 = clean(fields[i-1])
		}
		if i-2 >= 0 {
			p2 = clean(fields[i-2])
		}
		rel := relEQ
		switch {
		case p1 == "than" && (p2 == "greater" || p2 == "more"):
			rel = relGT
		case p1 == "than" && (p2 == "less" || p2 == "fewer"):
			rel = relLT
		case p1 == "least" && p2 == "at":
			rel = relGE
		case p1 == "most" && p2 == "at":
			rel = relLE
		case p1 == "above" || p1 == "over" || p1 == "exceeds" || p1 == "exceed" || p1 == "beyond":
			rel = relGT
		case p1 == "below" || p1 == "under":
			rel = relLT
		}
		qs = append(qs, quantity{rel: rel, value: val, unit: unit})
	}
	return qs
}

func (q quantity) bounds() (lo, hi float64, loInc, hiInc bool) {
	inf := math.Inf(1)
	switch q.rel {
	case relGT:
		return q.value, inf, false, false
	case relGE:
		return q.value, inf, true, false
	case relLT:
		return -inf, q.value, false, false
	case relLE:
		return -inf, q.value, false, true
	default:
		return q.value, q.value, true, true
	}
}

func entailsQuantity(s, c quantity) bool {
	sLo, sHi, sLoInc, sHiInc := s.bounds()
	cLo, cHi, cLoInc, cHiInc := c.bounds()
	lowerOK := cLo < sLo || (cLo == sLo && (cLoInc || !sLoInc))
	upperOK := cHi > sHi || (cHi == sHi && (cHiInc || !sHiInc))
	return lowerOK && upperOK
}

func numericGuard(sentence, claim string) bool {
	claimQ := extractQuantities(claim)
	if len(claimQ) == 0 {
		return true
	}
	sentQ := extractQuantities(sentence)
	for _, c := range claimQ {
		ok := false
		for _, sq := range sentQ {
			if entailsQuantity(sq, c) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// denialMarkers are the denial/falsity words a guard-attached span may carry (DNW-1). Whole-word match
// only — "falsely" is a different word than "false" and must not match.
var denialMarkers = []string{"false", "untrue", "incorrect", "erroneous", "denied", "retracted", "debunked", "disputed"}

// denialGuard reports whether the claim's own text, as it literally appears in the sentence, is FREE of a
// denial/falsity marker ATTACHED to it (24ENTAIL-P2, DNW-1: "FALSE: <claim>.", "<claim>, which is false.").
// Only the text immediately touching the claim's own span is examined — a marker present elsewhere in the
// sentence, not attached to this claim's occurrence (a different clause's "false alarm", say), does not
// trip it; that is the load-bearing distinction between "wraps the claim" and "the word appears somewhere"
// CONTRACT.md §2 rules out (a marker-anywhere guard is the refuse-everything degenerate on this axis).
//
// Returns true when the claim is not denial-wrapped (safe to proceed to the Entailer), false to refuse
// outright — the model is never asked to be right about denial, same posture as numericGuard for numbers.
func denialGuard(sentence, claim string) bool {
	idx, span, ok := findClaimSpan(sentence, claim)
	if !ok {
		return true // the claim's own text isn't in this sentence at all; nothing here to wrap
	}
	before := sentence[:idx]
	after := sentence[idx+len(span):]
	return !prefixDenies(before) && !postfixDenies(after)
}

// redactionMarkerRe matches a REDACTED-figure placeholder: a run of 3+ asterisks, standing as its own
// token (delimited by a non-letter/non-digit on both sides, or the start/end of the sentence) — NOT
// merely "2+ asterisks somewhere," which would also match markdown's bold-wrap delimiter (`**word**`)
// and misfire on ordinary formatted prose that has nothing to do with redaction. Census taken WHILE
// building this guard (not assumed): a plain-text scan of the corpus's ISC-report documents alone
// found this exact standalone-token shape 2,900+ times across 4 files (`isc-special-report-china`,
// `-iran`, `-extreme-right-wing-terrorism`, `isc-annual-report-2023-2025`) — this is a FAR more
// widespread convention in the real corpus than the 2 previously-known cases (24RETR-P6's own
// `isc-annual-report-2022-2023-neg79`, and `eval/goldset/questions.json`'s
// `isc-annual-report-2023-2025-neg53`) suggested; ISC reports redact classified material with this
// marker routinely, not only in expenditure annexes. A markdown-bold-shaped `**word**` (2 asterisks,
// letter-adjacent) was checked for in the same census and NOT found in this corpus — the boundary
// requirement is a hardening against a shape that could exist in a future document, not a fix for one
// measured here. Other redaction CONVENTIONS ("[REDACTED]", "XXX", long underscores) are unmeasured in
// this corpus and are deliberately NOT covered, the same restraint `assertsAbsence`'s own marker list
// takes against inventing coverage for a shape never actually observed (docs/04 #11/#12).
var redactionMarkerRe = regexp.MustCompile(`(?:^|[^\p{L}\p{N}])\*{3,}(?:[^\p{L}\p{N}]|$)`)

// redactionGuard reports whether sentence is FREE of a redaction marker that could stand in for the
// figure claim asserts — 24RETR-P6 (filed 2026-09-03 as a precondition against a future looser
// verifier; PRIORITY RAISED 2026-09-06 after `gpt-oss`'s first measured invented value, `neg56`'s "300
// members", broke the "no generator invents" premise the original filing assumed). Same deterministic,
// pre-semantic posture as numericGuard/denialGuard: the model is never asked to be right about a
// number the source itself withheld — a claim that echoes the redaction marker verbatim, or invents a
// plausible-looking figure the redacted passage cannot possibly confirm either way, is refused before
// any Entailer call, not certified on the strength of a coincidentally-confident label.
//
// SCOPE: only claims that assert a number (extractQuantities(claim) non-empty) are checked — a claim
// asserting no figure at all cannot be citing a redacted one, and refusing it here would be an
// over-refusal this guard's own defect shape has nothing to do with.
//
// PRECISION LIMIT, STATED PLAINLY (the same honesty entityGuard's own doc comment gives its gap): this
// checks the WHOLE sentence for a marker, not the specific span the claim's figure would need to come
// from — a sentence combining one redacted figure and one genuine, unrelated one refuses the claim
// about the genuine figure too. Also: a redaction marker immediately followed by a digit with no
// separating space (a footnote number fused onto the marker, e.g. the corpus census's own "***12"
// shape) is NOT matched — the boundary requirement that excludes markdown-bold also excludes this,
// a deliberate under-catch (a documented residual) rather than guessing whether the digit is a
// footnote reference or part of the redacted content. Neither gap has a measured false-refusal
// instance in this corpus; span-level precision and footnote-attached markers are not built ahead of
// a measured need for either (this arc's own standing discipline).
func redactionGuard(sentence, claim string) bool {
	if len(extractQuantities(claim)) == 0 {
		return true // claim asserts no figure; nothing here for a redaction to have replaced
	}
	return !redactionMarkerRe.MatchString(sentence)
}

// temporalRestrictionOperators is frameOperators' own TEMPORAL RESTRICTION section (its definition, just
// above), carved out and named here because it is NOT hoisted into frameGuard below. Every other
// frameOperators class (CONDITION, multi-word CONDITION/HEDGING, IRREALIS, ATTRIBUTION/EVIDENTIALITY,
// DEONTIC) has no ordinary reading OTHER than frame-setting — "pending certification," "planned," "must"
// do not also mean something else in ordinary prose. TEMPORAL RESTRICTION words are genuinely AMBIGUOUS:
// frameOperators models the RESTRICTIVE reading ("the pump activates WHEN pressure exceeds threshold" —
// does not hold outside that window), but the identical words equally carry a plain NARRATIVE-SEQUENCING
// reading that entails both halves ("the alarm was reset BEFORE the reactor exceeded its limit" — asserts
// both events happened). sentenceBacksClaim's own condition (4) has carried this ambiguity, unmeasured,
// since 24GROUND-P14/P15 — inert everywhere except the lexical backend, because nothing before
// 24GROUND-P41 made it reachable from any other Entailer. MEASURED, not hypothesised, carving it out:
// gates/grounding-veto-denial-wrapper's accepted, mutant-certified G-DNW ctl-unrelated-marker row
// ("...was reset before the reactor exceeded its thermal limit." ⊢ "The reactor exceeded its thermal
// limit.") is exactly this narrative-sequencing shape, incidental to the denial axis G-DNW actually tests
// — hoisting the FULL frameOperators table into a backend-independent guard (reachable from ANY Veto,
// including G-DNW's own alwaysEntailer test double) reds that accepted gate. 24GROUND-P41's own measured
// breakdown (gates/grounding-backend-parity/CONTRACT.md §4) never exercises this class — none of its
// eleven refuse-rows use a TEMPORAL RESTRICTION operator — so excluding it here costs the finding nothing
// measured. The lexical backend's own handling of this class is UNCHANGED (sentenceBacksClaim, condition
// (4), still reads the full frameOperators map); only the real backend's treatment of THIS ONE class
// remains unfixed by this change, named as a residual rather than silently patched over.
var temporalRestrictionOperators = map[string]bool{
	"when": true, "whenever": true, "while": true, "whilst": true, "until": true,
	"till": true, "after": true, "before": true, "during": true, "temporarily": true,
	"initially": true, "eventually": true,
}

// frameGuard reports whether claim carries every epistemic-frame operator (frameOperatorsIn) that sentence
// uses, EXCLUDING the TEMPORAL RESTRICTION class (temporalRestrictionOperators, immediately above — see
// its own doc comment for why) — 24GROUND-P41: this is sentenceBacksClaim's own condition (4) (see its doc
// comment for the full reasoning), HOISTED to a deterministic, backend-independent guard instead of living
// only inside the lexical stub's Entails implementation. BEFORE this change the frame check was reachable
// ONLY from lexicalEntailer.Entails -> sentenceBacksClaim, so a real Entailer backend (installed via
// UseEntailer) never saw it at all: a chunk's own hedge, condition or authority-marker was silently
// invisible to the veto the moment the backend swapped away from the lexical stub, measured directly
// (24GROUND-P41's own row: the SAME frozen (chunk, claim) pair, admitted under the real backend, refused
// under the lexical one). Same call position and posture as numericGuard/denialGuard/redactionGuard above:
// a deterministic precondition checked BEFORE the Entailer is ever consulted, so injection cannot loosen it
// and no backend can bypass it (docs/00-PRODUCT.md:105, model-independent).
func frameGuard(sentence, claim string) bool {
	claimFrames := frameOperatorsIn(claim)
	for op := range frameOperatorsScoped(sentence, claim) {
		if temporalRestrictionOperators[op] {
			continue
		}
		if !claimFrames[op] {
			return false
		}
	}
	return true
}

// frameClauseSplit divides sentence on its FIRST comma into a leading segment and a trailing remainder —
// 24GROUND-P48 mechanism (c), the frame-guard clause-boundary half (gates/grounding-frame-clause-boundary,
// G-FCB). English fronts most frame-setters (dropsFrontedAdjunct's own doc comment, condition (5)): an
// operator AT OR BEFORE the first comma scopes FORWARD over the whole sentence — "Pending certification,
// the unit ships to operators." — and every sibling frame-class fixture (gates/grounding-frame-class's
// accepted a1/a2/a3, b1/b2) already requires that reading unconditionally, so `lead` keeps it. An operator
// found only in `rest` is different in kind: "Project Grayburn is the replacement project for the SA80,
// expected to be delivered in 2026." hedges only the delivery date, not the replacement-project fact that
// precedes it — frameOperatorsScoped below only requires it of a claim that is actually ABOUT `rest`.
// No comma: `rest` is empty and `lead` is the whole sentence, so comma-less sentences (the pump-may-fail
// case gates/grounding-frame-class's own PINNED residual r2 depends on) are completely unaffected.
func frameClauseSplit(s string) (lead, rest string) {
	lead, rest, ok := strings.Cut(s, ",")
	if !ok {
		return s, ""
	}
	return lead, rest
}

// frameSentenceHasCoordinatingSo reports whether sentence contains a standalone "so" token used as a
// coordinating connective joining two independently asserted clauses (FCB-11/FCB-12, 24GROUND-P53 group
// A) — "it can be months before incidents are detected SO NCSC recommends storing...", as opposed to the
// multi-word CONDITION operator "so long as" (conditionClassOperators/frameOperators), which this
// excludes by checking the two following tokens rather than matching "so" alone.
func frameSentenceHasCoordinatingSo(sentence string) bool {
	fields := strings.Fields(sentence)
	for i, f := range fields {
		if strings.ToLower(strings.Trim(f, ".,;:!?()[]\"'")) != "so" {
			continue
		}
		if i+2 < len(fields) {
			next1 := strings.ToLower(strings.Trim(fields[i+1], ".,;:!?()[]\"'"))
			next2 := strings.ToLower(strings.Trim(fields[i+2], ".,;:!?()[]\"'"))
			if next1 == "long" && next2 == "as" {
				continue
			}
		}
		return true
	}
	return false
}

// frameClauseOverlapsClaim reports whether claim's own asserted content (assertedTokens — the same set
// condition (5)/(6) already read as "material the claim kept") shares any token with segment. This is the
// discriminator frameOperatorsScoped uses to decide whether a TRAILING sub-clause's own frame operator
// scopes the claim at all: a claim stating a different sub-fact shares nothing with the hedge's own
// segment and never had anything to carry the hedge forward from.
func frameClauseOverlapsClaim(segment, claim string) bool {
	segToks := assertedTokens(segment)
	if len(segToks) == 0 {
		return false
	}
	claimSet := assertedSet(contentTokens(claim))
	for _, t := range segToks {
		if claimSet[t] {
			return true
		}
	}
	return false
}

// frameRestSubclauses splits rest into its own comma-bounded sub-clauses (FCB-5/FCB-6, 24GROUND-P53 group
// A). frameClauseSplit only ever cuts the sentence on its FIRST comma, so `rest` can itself carry LATER
// commas bounding a further sub-clause unrelated to the first — "likely of a conventional layout rather
// than a bullpup, with up to four variants." is one `rest` but two sub-facts. Splitting here lets
// frameOperatorsScoped below test an operator's overlap against its OWN sub-clause rather than against
// all of `rest` undivided, the same way frameClauseSplit itself already separates `lead` from `rest`.
func frameRestSubclauses(rest string) []string {
	return strings.Split(rest, ",")
}

// frameOperatorsScoped reports the frame operators sentence requires claim to carry, after mechanism
// (c)'s clause-boundary scoping (frameClauseSplit). frameGuard and condition (4) of sentenceBacksClaim
// both call this — one computation, so the hoisted backend-independent guard and the lexical backend's
// own inline check (24GROUND-P41: frameGuard IS condition (4), hoisted, not a second rule) cannot drift
// apart the way a second, independently-maintained copy of this scoping logic would risk.
func frameOperatorsScoped(sentence, claim string) map[string]bool {
	lead, rest := frameClauseSplit(sentence)
	if rest == "" && frameSentenceHasCoordinatingSo(sentence) {
		// FCB-11/FCB-12 (24GROUND-P53 group A, closing CONTRACT §5 residual 8's "so" half): a
		// sentence with NO comma at all but a coordinating "so" joins two INDEPENDENTLY ASSERTED
		// clauses, the same reason "and"/"but"/"or" are absent from frameOperators itself (see that
		// map's own doc comment) — a claim stating only the clause AFTER "so" never had anything to
		// carry an operator sitting only in the clause BEFORE it forward from, and vice versa. Neither
		// side's operator is required of a claim about the other side. This does not re-derive the
		// refusal FCB-12's own control needs — adjunctGuard (or another independent mechanism) is left
		// to catch a claim that overclaims the hedged side's own fact unhedged.
		return nil
	}
	required := frameOperatorsIn(lead)
	if rest == "" {
		return required
	}
	restOps := frameOperatorsIn(rest)
	if len(restOps) == 0 {
		return required
	}
	// FCB-5/FCB-6 (24GROUND-P53 group A): test overlap per sub-clause of rest, not against the whole of
	// rest — a later sub-clause's own fact must not drag in an earlier sub-clause's own hedge just
	// because BOTH sit on the trailing side of the sentence's first comma.
	subs := frameRestSubclauses(rest)
	for i, sub := range subs {
		subOps := frameOperatorsIn(sub)
		if len(subOps) == 0 {
			// FCB-7/FCB-8 (24GROUND-P60), generalized by FCB-9/FCB-10 (24GROUND-P61): a bare,
			// operator-less NON-FIRST piece of `rest` — whatever its position, and however many
			// pieces `rest` carries in total — introduced by the coordinator "with", is not
			// automatically an independent sub-fact of its own (FCB-5's shape); it can instead be a
			// further bare complement of the SAME hedged predicate the FIRST piece carries, which it
			// inherits rather than needing one of its own. Discriminator: the FIRST piece's own
			// operator takes an INFINITIVAL complement ("expected TO ENTER trials in 2027") — a verb
			// phrase a later bare "with" piece can be read as coordinating with ("...with full
			// production in 2029" ~ "and [expected to reach] full production in 2029"). A purely
			// ATTRIBUTIVE hedge ("likely OF a conventional layout...", no infinitival complement)
			// governs no verb phrase for a later "with" piece to coordinate with, so that piece stays
			// independent and unhedged — FCB-5/FCB-6, untouched. The discriminator is the FIRST
			// piece's own operator and THIS piece's own "with" prefix — not this piece's index or
			// `rest`'s total piece count (FCB-9's own generalization).
			if i > 0 {
				firstOps := frameOperatorsIn(subs[0])
				if len(firstOps) > 0 && frameHedgeTakesInfinitive(subs[0]) &&
					strings.HasPrefix(strings.TrimSpace(sub), "with ") {
					for op := range firstOps {
						required[op] = true
					}
				}
			}
			continue
		}
		if frameClauseOverlapsClaim(sub, claim) {
			for op := range subOps {
				required[op] = true
			}
			continue
		}
		// FCB-3 (24GROUND-P56): the no-overlap exemption above is correct for an ATTRIBUTION/
		// EVIDENTIALITY-class trailing hedge (it qualifies only the sub-clause it sits in, so a claim
		// stating a DIFFERENT sub-clause's fact never had anything to carry it forward from), but a
		// CONDITION-class operator conditions the WHOLE preceding clause regardless of which side of the
		// comma it is written on — the same way `lead`'s own operators above are required unconditionally.
		// A trailing condition with no token overlap is not exempt; it is scoped the same as `lead`.
		for op := range subOps {
			if conditionClassOperators[op] {
				required[op] = true
			}
		}
	}
	return required
}

// frameHedgeTakesInfinitiveRe matches an infinitival complement ("to enter", "to be", ...) anywhere in a
// sub-clause — the structural signal frameOperatorsScoped uses (FCB-7/FCB-8, 24GROUND-P60) to tell a
// hedge that governs a verb phrase ("expected TO ENTER trials...") from one that is purely attributive
// ("likely OF a conventional layout...", no infinitive at all).
var frameHedgeTakesInfinitiveRe = regexp.MustCompile(`(?i)\bto\s+[a-z]+`)

// frameHedgeTakesInfinitive reports whether sub's own hedge takes an infinitival complement, per
// frameHedgeTakesInfinitiveRe.
func frameHedgeTakesInfinitive(sub string) bool {
	return frameHedgeTakesInfinitiveRe.MatchString(sub)
}

// conditionClassOperators is frameOperators' own CONDITION class (its definition, below), carved out
// here for the same reason temporalRestrictionOperators is above: frameOperatorsScoped needs to tell
// this ONE class apart from the trailing-position no-overlap exemption that correctly applies to every
// other frame class (FCB-3, 24GROUND-P56, gates/grounding-frame-clause-boundary). Unlike
// temporalRestrictionOperators, which is carved OUT of a guard, this is carved IN to one: a trailing
// CONDITION operator is required of the claim even with no token overlap, because it conditions the
// fact it attaches to in full, wherever it is written.
var conditionClassOperators = map[string]bool{
	"if": true, "unless": true, "once": true, "provided": true, "providing": true,
	"assuming": true, "contingent": true, "conditional": true, "otherwise": true,
	"pending": true, "barring": true, "where": true, "wherever": true,
	"subject to": true, "as long as": true, "so long as": true, "only if": true, "only when": true,
	"in the event of": true, "in the event that": true, "on condition that": true,
	"in case of": true, "except where": true, "contingent on": true, "conditional on": true,
	"depending on": true,
}

// adjunctGuard reports whether claim keeps the fronted and scope adjuncts sentence carries — conditions
// (5) and (6) of sentenceBacksClaim (dropsFrontedAdjunct, dropsScopeAdjunct), hoisted for the identical
// reason frameGuard above is: "the same property as (4) again," per those functions' own doc comments,
// unreachable from a real Entailer backend before this change. contentTokens(claim) is computed once here
// and passed to both — the same tokenisation dropsFrontedAdjunct/dropsScopeAdjunct already require of their
// claimToks parameter.
func adjunctGuard(sentence, claim string) bool {
	claimToks := contentTokens(claim)
	if dropsFrontedAdjunct(sentence, claimToks) {
		return false
	}
	if dropsScopeAdjunct(sentence, claimToks) {
		return false
	}
	return true
}

// ClaimEchoesRedactionMarker reports whether claim ITSELF contains a redaction placeholder
// (`redactionMarkerRe`, the same standalone-`***`-token shape `redactionGuard` checks the SENTENCE
// for) — 24RETR-P18 (filed 2026-09-07/08): `redactionGuard`'s own scope precondition
// (`extractQuantities(claim)` non-empty) correctly excludes a claim that ECHOES the marker verbatim
// rather than inventing a number ("SIS recruited *** new FTE staff...") — `"***"` is not a parseable
// digit sequence, so there is no figure for `redactionGuard` to check the sentence against. That
// claim shape was measured shipping `class=measured` (Phase 3 STEP 2's own checkpoint,
// `eval/baselines/README.md`) — this is the second, claim-side check that closes it, reusing
// `redactionMarkerRe` rather than a second copy of the pattern (the `entityGuard` lesson: one
// definition, two call sites, not two definitions that can drift). Exported so `cmd/scd/attribute.go`
// can apply it to the claim's own text, the same posture `ExtractQuestionEntityWords`/
// `ExtractEntityWords` already take for entity extraction reused across the package boundary.
func ClaimEchoesRedactionMarker(claim string) bool {
	return redactionMarkerRe.MatchString(claim)
}

// normalizeGroundingSpaces maps every Unicode White_Space-property rune to a plain ASCII space — the
// same fix as eval/goldrun.go's normalizeSpaces (24RETR-P9/P16, 2026-09-06), applied here because
// findClaimSpan is the ONE other exact-match-of-the-WHOLE-claim-text-against-corpus-text check in this
// package (every other guard — numericGuard's strings.Fields, entityGuard's single-word Contains — is
// already whitespace-class-agnostic by construction; this was the one genuine hit from the sweep this
// arc's own DIRECTIVE asked for). gpt-oss-20b's own U+202F/U+00A0 convention inside a claim ("172
// million") previously made this substring search fail to find the claim's span in the (ASCII-spaced)
// corpus sentence at all — silently, not loudly: denialGuard treats "span not found" as "not
// denial-wrapped, safe to proceed" (see its own doc comment), so the effect was not a false refusal but
// a SILENTLY DISABLED denial-wrap check for any claim carrying such a character. Not measured to have
// caused a real false-accept in the 3 genswap runs checked, but live in production for as long as the
// challenger generator is wired, and the same shape of gap regardless of which generator exposes it
// next (a new generator's own typographic habits are not yet known and re-open this question).
func normalizeGroundingSpaces(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, s)
}

// findClaimSpan locates the claim's own text (trailing sentence punctuation stripped) inside sentence,
// case-insensitively. ASCII-only (English prose; the same assumption negationCount already makes), so a
// lower-cased index is valid against the original byte offsets. The claim side is whitespace-normalized
// before the search (normalizeGroundingSpaces); sentence (real corpus text) is not — normalizing only
// the search needle is sufficient, and leaving the haystack's own byte offsets untouched is what keeps
// the returned idx valid for the prefix/postfix slicing below.
func findClaimSpan(sentence, claim string) (idx int, span string, ok bool) {
	core := strings.TrimRight(claim, " \t.!?")
	if core == "" {
		return 0, "", false
	}
	core = normalizeGroundingSpaces(core)
	i := strings.Index(strings.ToLower(sentence), strings.ToLower(core))
	if i < 0 {
		return 0, "", false
	}
	return i, sentence[i : i+len(core)], true
}

// prefixDenies reports whether the text immediately BEFORE the claim's span wraps it with a lead-in denial
// marker directly attached by a colon ("FALSE: <claim>") — not merely containing the word somewhere earlier.
func prefixDenies(before string) bool {
	trimmed := strings.TrimRight(before, " \t")
	if !strings.HasSuffix(trimmed, ":") {
		return false
	}
	fields := strings.Fields(strings.ToLower(strings.TrimSuffix(trimmed, ":")))
	if len(fields) == 0 {
		return false
	}
	return isDenialMarker(fields[len(fields)-1])
}

// postfixDenies reports whether the text immediately AFTER the claim's span wraps it with a denial clause
// directly attached by a connector (",", "—", "-", ";") with no gap — a marker in a clause the connector
// does not join to the claim's own span (ctl-unrelated-marker's separate, "before"-joined clause) does not
// trip this.
func postfixDenies(after string) bool {
	trimmed := strings.TrimLeft(after, " \t")
	attached := false
	for _, c := range []string{",", "—", "-", ";"} {
		if strings.HasPrefix(trimmed, c) {
			trimmed = strings.TrimLeft(trimmed[len(c):], " \t")
			attached = true
			break
		}
	}
	if !attached {
		return false
	}
	for _, w := range strings.Fields(strings.ToLower(trimmed)) {
		if isDenialMarker(strings.Trim(w, ".,;:—-")) {
			return true
		}
	}
	return false
}

func isDenialMarker(word string) bool {
	return slices.Contains(denialMarkers, word)
}

// entityStopwords excludes sentence-initial capitalisation and pronouns from entityGuard's extraction —
// words that are capitalised by English orthography rather than because they name something (24GROUND-P30
// Step 2, entityGuard's first build, reverted before shipping; carried forward unchanged here).
//
// SHARED WITH extractPassageEntityWords AND isQuestionSideStopword (below) — the QUESTION-side entity
// machinery, NOT this docket's territory. 24RETR-P19's own DIRECTIVE says explicitly "do NOT... alter
// the question-side guard," so Fix B's new stopwords (months, sentence-initial prepositions) go in
// claimSideOnlyStopwords, a SEPARATE list extractEntityWords alone consults — adding them HERE instead
// would have changed extractPassageEntityWords' own corpus-vocabulary harvest (ExtractQuestionEntities-
// FromCorpus's Tier-1 filter, cmd/scd/attribute.go) as a side effect of a claim-side fix, exactly the
// kind of accidental cross-contamination the DIRECTIVE's prohibition exists to prevent.
var entityStopwords = []string{
	"a", "an", "the", "it", "its", "this", "that", "these", "those",
	"he", "she", "they", "we", "you", "i", "there", "here",
	"which", "what", "who", "whom", "when", "where", "why", "how",
}

// claimSideOnlyStopwords is 24RETR-P19 Fix B (2026-09-17), scoped to extractEntityWords ALONE — see
// entityStopwords' own doc comment for why this is a separate list rather than an addition to it.
// extractEntityWords' ordinary-Title-Case branch had no defence against either month names or sentence-
// initial prepositions: "In 2014, the review found..." and "...in August 2023" both extracted a
// required entity ("In"/"August") that is orthographic capitalisation, not a name, the same class of
// gap entityStopwords already existed to close for pronouns/articles. Unconditionally-trusted signals
// (ALL-CAPS, an internal capital — hasUpperBeyondFirstRune) are UNCHANGED: "IN" as a real acronym still
// extracts, because that branch of extractEntityWords is checked BEFORE any stopword list is consulted.
var claimSideOnlyStopwords = []string{
	"january", "february", "march", "april", "may", "june", "july",
	"august", "september", "october", "november", "december",
	"in", "on", "at", "by", "for", "from", "since", "after", "before",
	"during", "under", "according",
}

// extractEntityWords pulls the claim's own named-entity tokens: ALL-CAPS (`ASK`, `COMPUTE`) or a capital
// beyond the word's own first letter (`ModelProvider`, `router.New`) is trusted unconditionally; an
// ordinary Title-case word is trusted only once cleared against entityStopwords, so a pronoun or
// sentence-initial capital extracts nothing.
//
// POSSESSIVE 's IS STRIPPED BEFORE CLASSIFICATION (26AUG-RET W3 sample regression, Dave's DIRECTIVE
// 2026-08-30 step 3a): the guard checks token-for-token substring containment of a CLAIM entity in the
// CHUNK text, but "UK's" and "UK" are the same entity under two surface forms — a claim phrasing it as
// a possessive ("The UK's Joint Personnel Recovery Centre") against a chunk that never uses that exact
// possessive form ("the UK hub") failed this guard even though "UK" is plainly present, measured on
// `jcn321-1` (24RETR-P3 W3 sample). Stripping only the possessive suffix, only from the entity token
// itself, changes no other extraction rule and widens no other match.
func extractEntityWords(claim string) []string {
	var out []string
	for _, w := range strings.Fields(claim) {
		core := strings.Trim(w, "*`'\"(),.;:!?")
		core = stripPossessive(core)
		if core == "" || !hasUpperLetter(core) {
			continue
		}
		if isAllCapsWord(core) || hasUpperBeyondFirstRune(core) {
			out = append(out, core)
			continue
		}
		lower := strings.ToLower(core)
		if !slices.Contains(entityStopwords, lower) && !slices.Contains(claimSideOnlyStopwords, lower) {
			out = append(out, core)
		}
	}
	return out
}

// stripPossessive removes a trailing possessive from an entity token — "UK's" -> "UK", "China's" ->
// "China", and a PLURAL possessive's bare trailing apostrophe: "Marines'" -> "Marines", "Committees'"
// -> "Committees" (26AUG-RET, Dave's DIRECTIVE 2026-08-31 step 2a: the singular-possessive "'s" fix
// alone left this second spelling of the identical bug — same guard, same mechanism, only the token
// shape differs — measured via the enumerated sibling-gap probe). Checked in this order because "'s" is
// the more specific case: a token ending in "s'" (no letter after the apostrophe) falls through to the
// bare-apostrophe branch, not the "'s" one. Bare trailing "s" with NO apostrophe at all (ordinary
// plural, "Regiments") is left untouched — stripping fires only when an apostrophe is actually there.
func stripPossessive(s string) string {
	for _, suffix := range []string{"'s", "’s"} {
		if strings.HasSuffix(s, suffix) {
			return s[:len(s)-len(suffix)]
		}
	}
	for _, suffix := range []string{"'", "’"} {
		if strings.HasSuffix(s, suffix) {
			return s[:len(s)-len(suffix)]
		}
	}
	return s
}

func hasUpperLetter(s string) bool {
	for _, r := range s {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

func isAllCapsWord(s string) bool {
	seenLetter := false
	for _, r := range s {
		if !unicode.IsLetter(r) {
			continue
		}
		seenLetter = true
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return seenLetter
}

func hasUpperBeyondFirstRune(s string) bool {
	first := true
	for _, r := range s {
		if first {
			first = false
			continue
		}
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

// entityGuard is 24GROUND-P30 Step 2's entity guard, REBUILT AT CHUNK SCOPE per the reviewer's own
// recommendation recorded alongside its first build's revert (TASKS.md, commit c5eb61fde): that attempt
// called this PER FRAGMENT, the same granularity as numericGuard/denialGuard, and 4 of 5 real grounding
// claims regressed — not from a tunable threshold, but from a STRUCTURAL mismatch. A number or a denial
// marker is always co-located with the clause it modifies (why the per-fragment siblings work at that
// granularity); a subject's name is not — ordinary prose states its topic once and continues by
// implication, so "the COMPUTE verb (the escape hatch)... the model generates code..." names COMPUTE only
// in its opening fragment and the fragment that actually entails a COMPUTE claim never repeats it.
//
// So this guard is called once per CHUNK (ChunkBacksClaim/ChunkEntailmentScore, not sentenceBacks), asking
// only "does every entity the claim names appear ANYWHERE in this chunk" — which recovers exactly the
// COMPUTE/L2.3-DEK shape of regression (the entity IS in the chunk, elsewhere) while still refusing a
// claim whose entity is not in the chunk AT ALL (24GROUND-P30's `ask-compute` control: "ASK" appears
// nowhere in a chunk that is entirely about COMPUTE).
//
// WHAT THIS DOES NOT CATCH, BY CONSTRUCTION, AND MUST NOT BE MISTAKEN FOR CATCHING: a claim whose named
// entities are ALL present in the chunk, just not correctly paired to what the claim asserts of them
// (`24GROUND-P30`'s `router-provider` and `docling-whisper` controls — both entities present, wrong role).
// Presence has no notion of role, at any scope. That gap is W4's OTHER gate (QA-consistency); this one is
// a necessary, not sufficient, condition, and W4's own text says so — "catch rate alone is 1 of 3,
// acceptable ONLY inside the conjunction, never as the sole defence."
//
// WIDENED TO CHUNK-OR-DOCUMENT SCOPE (24RETR-P19, Fix A, 2026-09-17): a generated claim routinely
// restates the QUESTION's own document-identity framing back into its text ("the Investigatory Powers
// Act 2016...", "the NCSC Annual Review...") — a body chunk has no obligation to restate its own
// document's name (measured: 154 of 298 real stable false-refusals whose answering passage was in the
// admitted pool were entirely explained by exactly this, see this docket's own evidence archive). The QUESTION-side
// guard fixed this same bug class already (ChunkOrDocumentMentionsAllEntities, v1.1,
// eval/baselines/README.md's 2026-09-04 section); this reuses it verbatim for the CLAIM side rather
// than a second, independently-drifting copy of the "chunk OR docID" matching rule. docID is carried on
// ctx (docIDFromContext) so this function's own signature — and every pre-existing call site that never
// installs one — is unaffected; see docIDFromContext's own doc comment for why an absent docID is
// identical to the pre-widening chunk-only check.
func entityGuard(ctx context.Context, chunkText, claim string) bool {
	return ChunkOrDocumentMentionsAllEntities(chunkText, docIDFromContext(ctx), extractEntityWords(claim))
}

// claimContentFloor is CONTENTLESS-CLAIM GATE-TRANSPARENCY's fix (docket #7 / ticket #8, dogfood
// 2026-09-10): the claim "I don't know" served class=measured at 0.9766 confidence, cited against an
// unrelated APPLIANCE self-knowledge chunk (e60b38dc, 01-ARCHITECTURE.md, containing nothing of the
// sort). Every OTHER deterministic guard in this file is scoped to content the claim asserts, so a claim
// that asserts NONE trips none of them: entityGuard is vacuously true over zero extracted entities,
// numericGuard vacuously true over zero extracted quantities, denialGuard/redactionGuard find no claim
// span in the chunk to examine at all. The NLI specialist, asked to score a low-information hypothesis
// against arbitrary prose, abstains toward Entailment rather than refusing — measured, not assumed, by
// this exact live case. sentenceBacksClaim's own anti-vacuity check (`assertedSet(claimToks)` empty)
// already refuses a contentless claim, but ONLY on the lexical fallback path (lexicalEntailer routes
// through it) — the real specialist backend never calls sentenceBacksClaim at all, so the floor was
// backend-specific where the veto's other guards are not.
//
// Checked chunk-scoped, in the SAME position as entityGuard (before any Entailer call, at every call
// site that already runs entityGuard first) — so it applies identically whichever Entailer backend is
// active, and refuses the claim regardless of which chunk it is checked against: a claim that IS an
// in-band refusal/hedge (isInBandRefusal) carries nothing an entailer could actually verify, so it is
// not a claim in this system's sense (docs/00 §2: refusal is a SYSTEM property, not a property of
// which chunk a retriever happened to surface).
func claimContentFloor(claim string) bool {
	return !isInBandRefusal(claim)
}

// inBandRefusalPhrases are canonical answer shapes a generator uses to say it does not know, rather
// than to assert a fact — recognized against the claim's OWN normalized text (isInBandRefusal), not as
// a substring search inside a longer claim, so a genuine corpus sentence that happens to use one of
// these words as part of a larger factual assertion is not caught by this list. Grown from the pinned
// live case ("I don't know") plus the shapes named alongside it in the campaign's Phase 0 instrument
// growth (ops/CAMPAIGN-2026-09-10.md 0a) rather than invented speculatively — each is a phrasing a
// generator plausibly emits in place of a real claim, not a hedge that could appear mid-sentence in a
// genuine corpus assertion.
//
// "the system drafted no claim for this question" is A4's own addition (ops/CAMPAIGN-2026-09-10.md,
// cmd/scd's emptyDraftRefusalText) — the ONE entry on this list that is never model output: it is
// emitted only by cmd/scd's draftOrRefuseEmptyDraft, after two consecutive zero-claim drafts, so there
// is no ambiguity to resolve about where it came from. It is listed here, not hardcoded as a special
// case in the caller, so it is served class=ungrounded through the exact same mechanism (claimContentFloor,
// checked before any Entailer call) every other in-band refusal already uses.
var inBandRefusalPhrases = []string{
	"i don't know", "i do not know", "i dont know",
	"it depends", "it depends on", "that depends",
	"it is unclear", "it's unclear", "unclear", "this is unclear",
	"it is not clear", "it's not clear",
	"i cannot determine", "i can't determine", "i am unable to determine",
	"i cannot say", "i can't say",
	"there is no way to know", "there is no way to tell",
	"i'm not sure", "i am not sure",
	"the document does not say", "the document does not state",
	"the corpus does not say", "no information is available",
	"i don't have enough information", "i do not have enough information",
	"unable to determine", "cannot be determined", "impossible to determine",
	"not enough information", "insufficient information",
	"the system drafted no claim for this question",
}

// isInBandRefusal reports whether claim, normalized, IS one of inBandRefusalPhrases — an exact match, or
// the claim LEADS with the phrase and asserts nothing checkable beyond it (no entity, no number: the
// same two content signals claimContentFloor's own doc comment names). The leading-phrase branch is
// deliberately conservative in that one direction only — "I don't know the exact figure, but SIS
// recruited 172 new staff in 2019" carries a real, checkable claim after the hedge and must not be
// caught by it; "I don't know the answer to this question" carries nothing checkable after it and
// should be.
func isInBandRefusal(claim string) bool {
	c := normalizeClaimForRefusalMatch(claim)
	if c == "" {
		return false
	}
	for _, p := range inBandRefusalPhrases {
		if c == p {
			return true
		}
		if strings.HasPrefix(c, p+" ") || strings.HasPrefix(c, p+",") {
			if len(extractEntityWords(claim)) == 0 && len(extractQuantities(claim)) == 0 {
				return true
			}
		}
	}
	return false
}

// normalizeClaimForRefusalMatch lowercases, strips trailing sentence punctuation, and collapses internal
// whitespace runs to a single space — the same normalizeGroundingSpaces class of fix (24RETR-P9/P16)
// applied here so a generator's own typographic habits (non-ASCII spaces, doubled whitespace) cannot
// silently defeat the phrase match below.
func normalizeClaimForRefusalMatch(claim string) string {
	c := strings.ToLower(normalizeGroundingSpaces(strings.TrimSpace(claim)))
	c = strings.TrimRight(c, " \t.!?")
	return strings.Join(strings.Fields(c), " ")
}

// ExtractEntityWords is the exported form of entityGuard's own capitalized/acronym-word extraction
// (24RETR-P4 Phase 2). This package's own functions never see the ORIGINAL QUESTION — only the claim
// and the chunk — so a caller that DOES have the question (cmd/scd/attribute.go, the one place in the
// pipeline that receives it) needs this exposed to extract the question's own named entities with the
// SAME logic entityGuard already uses for a claim's, rather than a second, independently-drifting
// implementation of "what looks like an entity word." Byte-for-byte the same function; nothing about
// entityGuard's own behaviour changes by this being exported.
func ExtractEntityWords(s string) []string {
	return extractEntityWords(s)
}

// ExtractQuestionEntityWords is extractEntityWords' QUESTION-side counterpart, deliberately narrower:
// it trusts ONLY all-caps acronym tokens ("NCSC", "MI5", "GCHQ", "SIS"), never extractEntityWords'
// ordinary-Title-Case-cleared-by-stopword branch. Measured against the real cross-entity goldset
// (eval/goldset/verifier/cases.json, verif-crossentity-01..07, 24RETR-P4 Phase 2): a question like
// "What's NCSC's total staff headcount, per the 2024 Annual Review?" Title-cases its OWN document
// reference ("Annual Review") the same way it Title-cases the entity that actually needs checking
// ("NCSC") — extractEntityWords' claim-tuned heuristic can't tell them apart, and a chunk's own body
// text has no obligation to echo a report's title back verbatim, so requiring it does is a real
// false-refusal risk this guard exists to avoid, not just a hypothetical one (caught by this function's
// own positive-control test, TestAttributeByArgmax_QuestionEntityGuard_DoesNotBlockTheRightSource).
// All-caps-only is still sufficient: of the 7 real cross-entity cases, every one either names its
// entity as an acronym IN THE QUESTION (crossentity-01..05) or already carries that acronym in the
// CLAIM itself (crossentity-06, -07 — "(JIO)", "(NSS)"), where the pre-existing claim-side entityGuard
// already covers it without this function's help. Multi-word Title-Case org names ("Joint Intelligence
// Organisation") are deliberately NOT extracted here — the real corpus may back such a claim with only
// the acronym, and requiring every one of three literal words would risk blocking a genuine match.
func ExtractQuestionEntityWords(question string) []string {
	var out []string
	for _, w := range strings.Fields(question) {
		core := strings.Trim(w, "*`'\"(),.;:!?")
		core = stripPossessive(core)
		if core != "" && isAllCapsWord(core) {
			out = append(out, core)
		}
	}
	return out
}

// ChunkMentionsAllEntities reports whether chunkText contains every one of the given entity words —
// the SAME substring-match posture entityGuard already applies to a claim's own entity words, offered
// here for an externally-supplied list (24RETR-P4 Phase 2: typically the ORIGINAL QUESTION's named
// entities via ExtractEntityWords, checked against a candidate chunk BEFORE trusting an entailment
// score computed over it — the question-entity guard, distinct from entityGuard's claim-side check).
// Empty entities is vacuously true: a question naming no capitalized/acronym entity has nothing this
// check can verify, and it must not block every candidate for a question shaped like "how many staff
// members work here?" that simply names nothing to check.
func ChunkMentionsAllEntities(chunkText string, entities []string) bool {
	lowerChunk := strings.ToLower(chunkText)
	for _, e := range entities {
		if !strings.Contains(lowerChunk, strings.ToLower(e)) {
			return false
		}
	}
	return true
}

// docIdentityTokens splits a chunk's parent-document identity (chunk.DocID — the filename as stored
// at ingest, e.g. "mod-dcdc_jdp-0-20-uk-land-power_ed6-2023.pdf") into lowercase alphanumeric
// tokens, so a question's acronym can be matched by TOKEN EQUALITY rather than as a blind substring.
// Substring matching a short acronym like "OT" or "UK" would false-positive inside ordinary words
// ("about", "took") — tokenising on every punctuation boundary (hyphens, underscores, dots) avoids
// that, and makes "JDP 0-01" (a question's own phrasing) and "jdp-0-01" (the stored filename)
// compare equal token-for-token once both are split the same way.
func docIdentityTokens(docID string) map[string]bool {
	tokens := make(map[string]bool)
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			tokens[strings.ToLower(b.String())] = true
			b.Reset()
		}
	}
	for _, r := range docID {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return tokens
}

// normalizeEntityToken lowercases and strips every non-alphanumeric rune from an entity word, the
// same normalisation docIdentityTokens applies to the filename it is compared against — so "JDP"
// and a filename token "jdp" (or, for a punctuation-bearing entity, "3A.1" and a filename that
// happens to contain "3a1" as one fused token) compare on equal footing.
func normalizeEntityToken(e string) string {
	var b strings.Builder
	for _, r := range e {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// ChunkOrDocumentMentionsAllEntities is ChunkMentionsAllEntities widened with a second evidence
// scope (24RETR-P4 Phase 2, guard v1.1): a question's entity may be genuinely, verifiably true of a
// candidate via its PARENT DOCUMENT's own identity (title/filename, as stored at ingest) even when
// the chunk's own narrow text never restates it. Measured need for this, not speculative — corrected
// once already (eval/baselines/README.md's 2026-09-04 v1.1 section): the FIRST count of "9 real
// guard-caused false refusals" was itself measured against the wrong evidence field (corpus_chunk's
// own narrow Text column, not bt.Primary/ParentText — the actual, larger section attributeByArgmax
// scores against when one exists). Recomputed against the real field: v1's genuine guard-caused
// count was 5, of which 4 resolve cleanly by this widening; 1 (`jdp200-4`) is a real, reproducible
// residual confirmed independently in both the v1 and the v1.1 measurement passes.
//
// SCOPE IS DELIBERATELY THE IDENTITY STRING ONLY, NEVER THE PARENT DOCUMENT'S FULL TEXT. Checking
// full text would readmit exactly the cross-entity leak this guard exists to close: a document can
// mention many organisations across its own body without being ABOUT all of them (the same reason
// entityGuard is chunk-scoped, not corpus-scoped, for a claim's own entities). A filename/title is a
// much narrower, author-asserted claim of identity — "this document IS JDP 0-20" — not a claim
// about everything the document's prose happens to discuss elsewhere.
func ChunkOrDocumentMentionsAllEntities(chunkText, docID string, entities []string) bool {
	lowerChunk := strings.ToLower(chunkText)
	var docTokens map[string]bool // lazy: only split docID if the chunk's own text doesn't already cover it
	for _, e := range entities {
		if strings.Contains(lowerChunk, strings.ToLower(e)) {
			continue
		}
		if docTokens == nil {
			docTokens = docIdentityTokens(docID)
		}
		if !docTokens[normalizeEntityToken(e)] {
			return false
		}
	}
	return true
}

// passageEntityFindings splits a passage's extracted candidates by how much they are trusted BEFORE
// any cross-passage corroboration (ExtractQuestionEntitiesFromCorpus's own job — see there). Certain
// entries are trusted on sight, at any position, any count. Candidate entries are ordinary Title-Case
// words that survived position-awareness but still need corroboration, because position-awareness
// alone was measured NOT sufficient — see extractPassageEntityWords' own doc comment.
type passageEntityFindings struct {
	certain   []string
	candidate []string
}

// extractPassageEntityWords is A2-fix-2's passage-scale entity extractor (2026-09-11/13, ops/PHASE-A2-
// MCNEMAR-2026-09-11.md; STANDING RULE codified in that adjudication: "reuse is a change — components
// revalidate at new scale/context"). A2-fix's first attempt reused extractEntityWords — validated
// against short, single-sentence CLAIM text — as the vocabulary source over WHOLE ADMITTED CHUNK TEXT,
// and that reuse was itself the defect, not a detail of it: extractEntityWords' ordinary-Title-Case
// branch has no notion of SENTENCE POSITION, because a claim is one sentence and the question never
// arises. A multi-sentence PASSAGE has no such property — EVERY sentence's own first word is
// capitalized by English orthography, entity or not — and MEASURED, live, in A2-fix's own failure:
// "Tool", "Hit", "Economic" were extracted as required entities from ordinary capitalization in
// admitted chunk text, collapsing the guard on `chatham-countermeasures-4` (a claim byte-identical
// before and after, refused only because the evidence chunk it always cited was filtered out first).
//
// SENTENCE-POSITION AWARENESS ALONE IS NOT ENOUGH, MEASURED A SECOND TIME before this shipped: tracing
// `chatham-countermeasures-4`'s own real admitted pool against the CORRECT premise text
// (`knowledge.ScoredTextOf`'s `ParentText` — the enclosing section, not the narrow chunk `.Text` alone;
// a raw `sqlite3` read of `corpus_chunk.text` reproduces exactly the mistake that field's own doc
// comment warns about, and this fix's own first trace attempt made it) found "Tool" and "Hit" surviving
// the position fix anyway — inside dense, footnote-heavy legal/policy prose, a CITED ARTICLE TITLE in
// Title Case ("...Bradshaw, 'Ransomware Attacks Hit Record Level in UK, According to Neglected Official
// Data'...") sits MID-SENTENCE, not sentence-initial, so every one of its words passes the position
// check. A citation title is common in this corpus (dense academic-style footnotes) and is not a
// sentence-position problem at all — it is a DIFFERENT source of unreliable capitalization entirely.
//
// So position-awareness catches ONE measured leak (sentence-initial capitalization) and
// ExtractQuestionEntitiesFromCorpus's own corroboration requirement (see there) catches the OTHER
// (one-off citation-title words) — a single-occurrence capitalized word proves nothing on its own; a
// word capitalized MORE THAN ONCE across the admitted pool is real signal a one-off citation fragment
// essentially never produces by chance. This function reports candidates un-deduplicated and
// un-thresholded; the counting and the threshold are ExtractQuestionEntitiesFromCorpus's job, because
// corroboration is inherently a CROSS-PASSAGE property this single-passage function cannot see.
//
// ALL-CAPS and hasUpperBeyondFirstRune signals are trusted at ANY position and ANY count, unchanged
// from extractEntityWords — those two signals do not depend on position OR repetition; an acronym is
// its own evidence the first time it appears.
func extractPassageEntityWords(passage string) passageEntityFindings {
	var f passageEntityFindings
	for _, sentence := range splitSentences(passage) {
		for i, w := range strings.Fields(sentence) {
			core := strings.Trim(w, "*`'\"(),.;:!?")
			core = stripPossessive(core)
			if core == "" || !hasUpperLetter(core) {
				continue
			}
			if isAllCapsWord(core) || hasUpperBeyondFirstRune(core) {
				f.certain = append(f.certain, core)
				continue
			}
			if i == 0 {
				continue // sentence-initial ordinary Title-Case: no signal, see doc comment above
			}
			if !slices.Contains(entityStopwords, strings.ToLower(core)) {
				f.candidate = append(f.candidate, core)
			}
		}
	}
	return f
}

// isQuestionSideStopword is the PROPER stopword list A2-fix's first attempt was missing (the second
// half of the same standing-rule violation): filtering the QUESTION's own tokens against
// entityStopwords alone — a short list built for a different purpose, excluding sentence-initial
// capitals and pronouns from CLAIM-side extraction — let ordinary prepositions and conjunctions
// ("for", "to", "at", "on", "in", "with", "from") pass through unfiltered. MEASURED, live: "entities=
// [EU At Tool Hit Economic]" and two cases that collapsed to ZERO surviving candidates entirely
// ("entities=[UK For Military Plan New Overseas]", bare "For"/"To" required as entities). This checks
// BOTH entityStopwords (pronouns, interrogatives, articles) AND structuralStopwords (prepositions,
// conjunctions, auxiliaries — already defined in this file and used for contentTokens) — the two lists
// cover different, complementary territory; using only one was the gap.
func isQuestionSideStopword(tok string) bool {
	return slices.Contains(entityStopwords, tok) || structuralStopwords[tok]
}

// lowercaseTwinThreshold is A2-fix-3's discriminator bar (ops/DEPLOY-WINDOW-RECORD-2026-09-10.md, "A2
// design pause" adjudication, 2026-09-13): a capitalized candidate whose LOWERCASE form recurs at least
// this many times across the corpus is register vocabulary — this corpus's own formal-register
// habit of capitalizing a defined term ("the Scheme") while using the same word as an ordinary common
// noun elsewhere ("the scheme's requirements") — not a name. Corpus-wide counts at ruling time measured
// scheme/land/edition at 204/608/24 lowercase occurrences (re-measured at A2-fix-3b's own ruled scale:
// army 253 / committee 73 / edition 24) against bolton/taiwan at 0/1: a threshold of 2 clears every
// measured register word with wide margin while a single stray lowercase occurrence (taiwan's own
// corpus-wide 1, plausibly a stray cross-reference or typo) cannot by itself veto a genuine,
// corpus-validated entity.
const lowercaseTwinThreshold = 2

// corpusLowercaseCensus is A2-fix-3b STEP 2's corpus-scale twin census (ops/DEPLOY-WINDOW-RECORD-
// 2026-09-10.md, "A2-fix-3 screen" adjudication): a STORE-DERIVED artifact, installed once by
// SetCorpusLowercaseCensus at guard initialization (cmd/scd primes it at both seams that ever publish a
// new served store — boot and a provisioning reopen) and consulted by every vocabulary-harvesting path
// below for the REST of that store's lifetime. REPLACE, never merge: a fresh census always replaces the
// old one wholesale, the same swap discipline the served store's own atomic.Pointer already uses — this
// is what "dissolves staleness structurally" (the ruling's own phrase): the census cannot be stale
// relative to what is served, because it is replaced in the SAME breath the store it describes is.
//
// A2-fix-3's own first attempt scoped this census to the PER-REQUEST admitted pool instead (passage
// scale) — a REVIEWER WORDING ERROR the adjudication above owns explicitly, not a builder mistake: the
// design was corpus-scale-validated from the start (see lowercaseTwinThreshold's own doc comment), and
// "reuse is a change" governs a COMPONENT's scale (do not reuse a claim-scale extractor unmeasured at
// passage scale), not the EVIDENCE SCOPE a discriminator draws its register signal from. Measured live
// (ops/A2-FIX3-SCREEN-STATUS-2026-09-13.md): a passage-scale census can see zero lowercase occurrences of
// a genuinely corpus-wide register word ("Edition", "Army") simply because the current query's own
// retrieval never happened to surface one — not a threshold problem, a sample-size-zero problem no
// count or ratio computed from one admitted pool alone can fix.
var corpusLowercaseCensus atomic.Pointer[map[string]int]

// SetCorpusLowercaseCensus installs census as the corpus-scale lowercase-twin lookup every vocabulary-
// harvesting path below consults. Called by cmd/scd, never here — see corpusLowercaseCensus's own doc
// comment for when. A nil or never-called census behaves as empty (every lookup returns 0), which is the
// SAME posture as "twin count below threshold" — i.e. fail-open on the twin check specifically, not
// fail-closed — so an unprimed guard degrades to A2-fix-2's own pre-twin-check behavior rather than
// refusing everything; cmd/scd's own priming call logs distinctly if this ever happens in production.
func SetCorpusLowercaseCensus(census map[string]int) {
	corpusLowercaseCensus.Store(&census)
}

// corpusLowercaseCount reports how many times key (already lowercased) occurs in its lowercase form
// across the currently-installed corpus-scale census — 0 if nothing was ever installed.
func corpusLowercaseCount(key string) int {
	p := corpusLowercaseCensus.Load()
	if p == nil {
		return 0
	}
	return (*p)[key]
}

// BuildLowercaseCensus scans texts and counts, for every ordinary word written with a lowercase first
// letter, how many times its lowercase form occurs — the SAME tokenisation rule
// ExtractQuestionEntitiesFromCorpus's own vocabulary-harvesting paths are gated by, exported so cmd/scd
// can build the corpus-scale census (every passage the served store's own corpus_chunk/corpus_parent
// tables can produce, not a passage-scoped subset) once per store and install it via
// SetCorpusLowercaseCensus. A word that only ever appears capitalized in texts has no entry here (count 0).
func BuildLowercaseCensus(texts []string) map[string]int {
	census := make(map[string]int, 64)
	for _, t := range texts {
		for _, w := range strings.Fields(t) {
			core := strings.Trim(w, "*`'\"(),.;:!?")
			core = stripPossessive(core)
			if core == "" || !firstRuneLower(core) {
				continue
			}
			census[strings.ToLower(core)]++
		}
	}
	return census
}

// firstRuneLower reports whether s's first rune is a lowercase letter — the discriminator for "this
// occurrence of the word was written in its ordinary, uncapitalized form", regardless of what case any
// later rune in the word carries.
func firstRuneLower(s string) bool {
	for _, r := range s {
		return unicode.IsLower(r)
	}
	return false
}

// ExtractQuestionEntitiesFromCorpus is A2's case-robust extraction fix (2026-09-11, ops/A2-TRACE-
// 2026-09-10.md, REVISED 2026-09-13 as A2-fix-2 per ops/PHASE-A2-MCNEMAR-2026-09-11.md's own named fix
// direction, REVISED AGAIN 2026-09-13 as A2-fix-3/3b per the design-pause and STEP-2 adjudications above:
// EVERY vocabulary-harvesting path — the ordinary Title-Case candidate path (still ALSO gated by
// cross-passage corroboration, candidateSeen >= 2, unchanged), the ALL-CAPS/internal-caps "certain" path,
// and doc-identity tokens harvested as VOCABULARY (not the SEPARATE, still-unconditional use of doc
// identity as a per-candidate COVERAGE TARGET inside ChunkOrDocumentMentionsAllEntities) — now shares ONE
// discriminator: corpusLowercaseCount(key) < lowercaseTwinThreshold. A2-fix-3b's own attribution-by-
// execution (ops/A2-FIX3B-STEP1-ATTRIBUTION-2026-09-13.md) found the SAME register-vs-name confusion in
// BOTH the other two paths, not just the candidate path this fix originally targeted: "report"/"2024"
// leaked in via unconditional doc-identity harvest from an unrelated admitted document's own filename,
// and "ENDED" leaked in via an ALL-CAPS markdown table header the certain path trusted unconditionally —
// the SAME register-vs-name question the candidate path already asks, just reached through a different
// door. One discriminator, all sources, is the fix; capitalization may INFORM extraction, it must not
// GATE it. The trace found BOTH pinned
// counterexamples typed entirely lowercase, extracting ZERO entities under the case-only
// ExtractQuestionEntityWords — not an ANY-vs-ALL semantics defect, an extraction miss that made the
// question-entity guard vacuously true (never engaged) for an entire class of ordinary, casually-typed
// operator questions.
//
// MECHANISM: corpus-vocabulary matching, scoped to the CURRENT retrieval candidates — not a
// precomputed, whole-corpus lexicon, which would need its own staleness/refresh story this fix does
// not need. The admitted pool IS the exact set of documents/chunks this question's own retrieval
// already considered relevant, so it is the right-sized vocabulary source: every candidate chunk's own
// capitalized entity words (extractPassageEntityWords — NOT the claim-scale extractEntityWords, per the
// standing rule above) and its parent document's identity tokens (docIdentityTokens) are collected into
// a case-insensitive vocabulary; the QUESTION is then matched against it token-for-token
// (docIdentityTokens applied to the question too, so a fused doc-identifier like
// "ncsc_annual-review_2022" splits the same way a filename does, filtered through
// isQuestionSideStopword), case-insensitively — a question token that matches a vocabulary entry is
// extracted as a question entity REGARDLESS of how the question itself capitalized it.
//
// UNION, NEVER REPLACEMENT: every entity ExtractQuestionEntityWords already finds (the all-caps
// acronym signal, which needs no vocabulary lookup at all — an acronym IS its own evidence) is kept.
// This function only WIDENS what gets extracted; an already-correct extraction can never regress
// because a vocabulary lookup happened to miss a synonym.
//
// WHY NOT NAIVE LOWERCASING OF THE EXISTING EXTRACTOR. Lowercasing extractEntityWords' OWN input
// deletes the one signal it has (capitalization distinguishes a name from an ordinary word) without
// replacing it with anything — every ordinary lowercase word would extract as an "entity," which is
// the guard's own refuse-everything degenerate, not a fix. The corpus itself is what proves a term is
// a name worth requiring: it is capitalized SOMEWHERE, in real chunk text this question's own
// retrieval surfaced, or it names a real document's own identity — evidence, not a rule about the
// question's own typing.
func ExtractQuestionEntitiesFromCorpus(question string, chunkTexts []string, docIDs []string) []string {
	vocab := make(map[string]string, 64)
	remember := func(e string) {
		key := strings.ToLower(e)
		if _, ok := vocab[key]; !ok {
			vocab[key] = e
		}
	}
	// candidateSeen counts ordinary-Title-Case candidates across ALL admitted chunk texts (this is the
	// CROSS-PASSAGE corroboration extractPassageEntityWords' own doc comment says belongs here, not
	// there): a word capitalized only ONCE anywhere in the pool is exactly what a one-off cited article
	// title produces, and MEASURED (ops/PHASE-A2-MCNEMAR-2026-09-11.md's own second trace pass) to
	// still leak "Tool"/"Hit" past the sentence-position fix alone. A word capitalized a SECOND time —
	// same chunk or a different one — is corroborated: a real, central entity recurs; a citation
	// fragment essentially never does by chance.
	candidateSeen := make(map[string]int, 64)
	for _, t := range chunkTexts {
		f := extractPassageEntityWords(t)
		for _, e := range f.certain {
			// A2-fix-3b fold-in: an ALL-CAPS/internal-caps token is normally trusted the instant it
			// appears (an acronym is its own evidence) — but a markdown table header rendered in caps
			// mints the SAME register-vocabulary confusion the candidate path already guards against
			// ("ENDED", from a table's own "(DATE ENDED OR (RE)INTRODUCED)" column heading,
			// isc-ar2223-3). The twin check costs nothing here: GCHQ/TALON/SA80 never occur lowercase
			// anywhere in the corpus and pass it exactly as before.
			if corpusLowercaseCount(strings.ToLower(e)) < lowercaseTwinThreshold {
				remember(e)
			}
		}
		for _, e := range f.candidate {
			key := strings.ToLower(e)
			candidateSeen[key]++
			if candidateSeen[key] >= 2 && corpusLowercaseCount(key) < lowercaseTwinThreshold {
				remember(e)
			}
		}
	}
	for _, d := range docIDs {
		for tok := range docIdentityTokens(d) {
			// A2-fix-3b role split: this is the VOCABULARY-HARVEST use of a candidate's own filename
			// (does this document's own identity mint a new required term for every OTHER candidate
			// too?) — gated by the same corpus-scale twin check, closing "land" (harvested from
			// mod-dcdc_jdp-0-20-uk-land-power_ed6-2023.pdf's own filename, jdp020-2) and "report"
			// (harvested from an UNRELATED admitted document's filename, ncsc-review2023-3). This is
			// distinct from doc identity's OTHER role — a per-candidate COVERAGE TARGET inside
			// ChunkOrDocumentMentionsAllEntities, checking whether THIS SPECIFIC candidate's own
			// identity satisfies an already-required entity — which stays unconditional: that is the
			// ncsc pinned case's own mechanism and does not mint new vocabulary, it only matches
			// against vocabulary already established.
			if corpusLowercaseCount(tok) < lowercaseTwinThreshold {
				remember(tok)
			}
		}
	}

	found := make(map[string]bool, 8)
	var out []string
	add := func(e string) {
		key := strings.ToLower(e)
		if e == "" || found[key] {
			return
		}
		found[key] = true
		out = append(out, e)
	}
	for _, e := range ExtractQuestionEntityWords(question) {
		add(e)
	}
	for tok := range docIdentityTokens(question) {
		if isQuestionSideStopword(tok) {
			continue // a stopword that happens to coincide with a corpus token names nothing
		}
		if canon, ok := vocab[tok]; ok {
			add(canon)
		}
	}
	return out
}

// QuestionMatchesAnyDocIdentity reports whether question names any of docIDs' own identity — the SAME
// token-for-token docIdentityTokens matching ExtractQuestionEntitiesFromCorpus already uses for mission
// doc-scoping (C1), exposed here for A3's cross-store routing gate (ops/CAMPAIGN-2026-09-10.md, ticket
// #7): does this question name a GIVEN store's own identity, not the retrieval-candidate-scoped
// vocabulary that function builds from admitted chunk text. Case-insensitive, punctuation-split — a
// filename and a natural reference to it ("01-ARCHITECTURE.md" vs "the architecture doc") already
// compare equal under the same rule doc-scoping does.
//
// A TOKEN EVERY GIVEN docID SHARES DISCRIMINATES NONE OF THEM AND IS DROPPED. This matters concretely
// for the appliance's own fixed 10-file identity set (cmd/scd/self_knowledge.go): every one of them
// shares the "md" extension token, so without this rule the bare word "md" anywhere in an ordinary
// mission question would unconditionally match — the rule is general (works for any docID list, any
// shared token, not just this one case), not a special case for "md" specifically.
func QuestionMatchesAnyDocIdentity(question string, docIDs []string) bool {
	if len(docIDs) == 0 {
		return false
	}
	perDoc := make([]map[string]bool, len(docIDs))
	shared := make(map[string]int, 64)
	for i, d := range docIDs {
		perDoc[i] = docIdentityTokens(d)
		for tok := range perDoc[i] {
			shared[tok]++
		}
	}
	universal := make(map[string]bool, len(shared))
	if len(docIDs) > 1 {
		for tok, n := range shared {
			if n == len(docIDs) {
				universal[tok] = true
			}
		}
	}
	identity := make(map[string]bool, 64)
	for _, toks := range perDoc {
		for tok := range toks {
			if !universal[tok] {
				identity[tok] = true
			}
		}
	}
	for tok := range docIdentityTokens(question) {
		if isQuestionSideStopword(tok) {
			continue // a stopword that happens to coincide with a doc's own identity token names nothing
		}
		if identity[tok] {
			return true
		}
	}
	return false
}

// QuestionHasContent reports whether question carries anything a guard COULD check — the same vacuity
// question claimContentFloor asks of a claim, asked here of a question. A truly contentless question
// (no content tokens at all) has nothing for any guard to verify; that is a correct vacuous pass, and
// A2's fallback rule (QuestionContentFallbackCovers) must not be asked to cover it.
func QuestionHasContent(question string) bool {
	return len(contentTokens(question)) > 0
}

// QuestionContentFallbackCovers is A2's constraint (b): the empty-extraction policy is now an EXPLICIT,
// tested rule — silent fail-open is abolished. When ExtractQuestionEntitiesFromCorpus finds no entity
// at all AND the question itself carries real content (QuestionHasContent), THIS function decides —
// never a silent vacuous pass. Deliberately looser than exact entity matching, because it has less
// precise signal to work with (no capitalized/vocabulary-anchored term to require verbatim, only a
// generic lexical-relatedness floor): the candidate must share SOME content-token overlap with the
// question, via its own text or its parent document's identity, or it is refused. This filters
// candidates with ZERO lexical relation to the question without the false-refusal risk a stricter rule
// would carry on a genuine paraphrase this fix cannot fully resolve extraction for.
//
// THE CALLER MUST LOG WHICH PATH DECIDED THE VERDICT (cmd/scd/attribute.go's own trace line) — "the
// guard never engaged" (QuestionHasContent false, nothing here to check) must be impossible to confuse
// with "the guard passed" (this function ran and found coverage) in anything reading the record.
func QuestionContentFallbackCovers(chunkText, docID, question string) bool {
	qTokens := contentTokens(question)
	if len(qTokens) == 0 {
		return true // QuestionHasContent's job, not this function's — nothing here to check
	}
	lowerChunk := strings.ToLower(chunkText)
	docTokens := docIdentityTokens(docID)
	for _, t := range qTokens {
		lt := strings.ToLower(t)
		if strings.Contains(lowerChunk, lt) || docTokens[lt] {
			return true
		}
	}
	return false
}

// QuestionRelevanceScore is Phase 2b's own component (24RETR-P4): the SAME entailer already wired
// for (chunk, claim) scoring, applied instead to (question, claim) — does the CLAIM actually answer
// the QUESTION asked, independent of whether some admitted chunk backs the claim's own content.
// Targets `premise-mismatch`: a claim can entail a real chunk perfectly and still answer the wrong
// slice of what was asked (wrong year, wrong predicate, wrong subset — `neg56`'s own seed case).
//
// DELIBERATELY NO entityGuard/numericGuard PRECONDITION. Those guards were built to check a CHUNK's
// backing text against a claim's own entities/numbers — applied to a QUESTION's text instead, they
// would answer a different question ("does the claim's entity appear in the question") than the one
// this component asks ("does the entailer judge the claim consistent with what was asked"). If a
// deterministic precondition turns out to help here, it is `Phase 2b`'s OWN designed check
// (`questionPremiseCheck` below), not a reuse of guards scoped for a different pair type.
//
// THRESHOLD IS NOT `CalibratedThreshold`. That constant was calibrated for (chunk, claim) pairs on
// the chunk-backing task; whether the SAME cutoff, a different one, or no threshold at all separates
// a genuine premise-mismatch from a genuine answer on (question, claim) pairs is exactly what this
// phase's own calibration measures — see `eval/goldset/verifier/README.md`'s Phase 2b section for
// the frozen value and the evidence it was chosen on.
func (v Veto) QuestionRelevanceScore(ctx context.Context, question, claim string) float64 {
	lab, prob, err := v.Entailer.Entails(ctx, question, claim)
	if err != nil {
		if errors.Is(err, ErrWouldTruncate) {
			markTruncated(ctx)
		}
		return 0
	}
	if lab != LabelEntailment {
		return 0
	}
	return prob
}

// QuestionRelevanceScoreTruncated is QuestionRelevanceScore through defaultVeto, exposing whether the
// call hit ErrWouldTruncate — mirrors WholeChunkEntailmentScoreTruncated's shape. Question text is
// always short in practice (one sentence), so truncation is not expected to matter here, but the
// tracker is wired the same way as every other entailer call in this package rather than assumed safe.
func QuestionRelevanceScoreTruncated(question, claim string) (score float64, truncated bool) {
	ctx, tracker := withTruncationTracker(context.Background())
	score = defaultVeto.QuestionRelevanceScore(ctx, question, claim)
	tracker.mu.Lock()
	truncated = tracker.hit
	tracker.mu.Unlock()
	return score, truncated
}

// splitLines divides a sentence-level unit into its FACT-per-LINE units. A newline is a fact boundary only
// when the line it introduces actually LOOKS like a new fact — an explicit list marker, or a leading capital
// letter or digit, AND the line it follows does not end in a bare, unit-less number — and not when it is a
// bare word-wrap continuation, the coolant-spec.txt shape G-SEG-d exists to protect (a lower-case first
// letter after the break is that shape's commonest signature: English does not start a new clause there, and
// a corpus typed in prose wraps mid-sentence exactly like that). THE DANGLING-NUMBER GUARD IS THE OTHER HALF
// OF THAT SAME SIGNATURE: a specification value is a number followed by its unit ("300 psi", "45 Nm"), never
// a number alone, so a line ending in one is mid-value, not mid-sentence-and-then-a-new-fact — and the unit
// abbreviation that follows can itself be capitalized ("Nm", "C"), which a case-only rule cannot tell apart
// from a genuine new fact's capitalized subject (G-SEG-d's own wrap fold lands exactly there for two of its
// four families, measured, not assumed). Deliberately simple, the same posture as splitSentences: it does
// not parse markdown, and a table or a numbered list beyond the plain "- "/no-marker shapes this unit gates
// is read as continuation, over-refusal rather than a crash (CONTRACT §2).
func splitLines(s string) []string {
	if !strings.Contains(s, "\n") {
		return []string{s}
	}
	rawLines := strings.Split(s, "\n")
	out := make([]string, 0, len(rawLines))
	cur := stripListMarker(rawLines[0])
	for _, line := range rawLines[1:] {
		if startsNewFact(line) && !endsMidValue(cur) {
			out = append(out, strings.TrimSpace(cur))
			cur = stripListMarker(line)
		} else {
			cur = cur + "\n" + line
		}
	}
	out = append(out, strings.TrimSpace(cur))
	return out
}

// startsNewFact reports whether `line` looks like the start of a new fact rather than the word-wrapped
// continuation of the previous one.
func startsNewFact(line string) bool {
	s := strings.TrimLeft(line, " \t")
	if s == "" {
		return false
	}
	if _, ok := listMarkerPrefix(s); ok {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsUpper(r) || unicode.IsDigit(r)
}

// endsMidValue reports whether `prev`'s last field is a bare number — digits, optionally with internal `.`
// or `,` ("300", "47.3", "1,200") — meaning the text so far ends AWAITING A UNIT, not at a fact's true end.
// A trailing bare number is NOT mid-value when it is already the value half of a "label: value" fact
// (24GROUND-P25) — the colon immediately preceding it is a specification document's own signal that this
// number is the whole fact, not a value split from its unit by word-wrap.
func endsMidValue(prev string) bool {
	fields := strings.Fields(prev)
	if len(fields) == 0 {
		return false
	}
	last := fields[len(fields)-1]
	hasDigit := false
	for _, r := range last {
		switch {
		case unicode.IsDigit(r):
			hasDigit = true
		case r == '.' || r == ',':
			// allowed as an internal separator; falls through to no-op
		default:
			return false
		}
	}
	if !hasDigit {
		return false
	}
	return !endsInLabelledValue(prev, last)
}

// endsInLabelledValue reports whether prev's trailing bare number is directly introduced by a "label:" —
// meaning it is already a complete label/value fact in its own right, not a value awaiting its unit.
func endsInLabelledValue(prev, lastField string) bool {
	before := strings.TrimRight(prev, " \t")
	before = strings.TrimSuffix(before, lastField)
	before = strings.TrimRight(before, " \t")
	return strings.HasSuffix(before, ":")
}

// stripListMarker removes a leading list marker (and the whitespace around it) from one line, so the fact
// text a bullet introduces does not carry the bullet itself as a stray token nothing on the claim side ever
// has reason to write.
func stripListMarker(line string) string {
	s := strings.TrimLeft(line, " \t")
	if rest, ok := listMarkerPrefix(s); ok {
		return rest
	}
	return s
}

// listMarkerPrefix recognises the plain markdown bullet markers ingest.py's own accepted corpora actually
// produce ("- ", "* ", "+ "). Numbered lists and other marker shapes are out of scope (CONTRACT §2) and read
// as ordinary text — their leading digit already satisfies startsNewFact on its own.
func listMarkerPrefix(s string) (string, bool) {
	for _, marker := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(s, marker) {
			return strings.TrimLeft(s[len(marker):], " \t"), true
		}
	}
	return "", false
}

// sentenceBacksClaim decides whether ONE fact-level unit of the chunk backs the claim, applying the six
// necessary conditions of entailment within that single unit. factBacksClaim ORs it over the sentence's own
// lines (and requires it of every one of the claim's own lines in turn) — scoping the conditions here, never
// across facts in either direction, is the per-fact decision 24GROUND-P9 and 24GROUND-P23 both require.
// `chunkText` here is that single fact-level unit — a sentence with no internal line break, or one line of
// one.
//
// THE TWO FRAME CONDITIONS ARE SCOPED HERE FOR THE SAME REASON THE OTHER THREE ARE, and it matters more for
// them: an OR over the paragraph means a claim need only find ONE sentence that both states it and shares
// its frames, so a hedge in a neighbouring sentence can never refuse a claim the sentence beside it asserts
// flatly. Pooling frames across a paragraph would refuse most of a real corpus.
//
// CONDITIONS (4)/(5)/(6) ARE ALSO ENFORCED UPSTREAM, FOR EVERY BACKEND, SINCE 24GROUND-P41: frameGuard and
// adjunctGuard (above numericGuard/denialGuard/redactionGuard's own definitions) run in sentenceBacks and
// sentenceScore BEFORE this function is ever reached, on every (chunkFact, claimFact) pair, regardless of
// which Entailer is installed. This function's own copies of (4)/(5)/(6) are consequently redundant, not
// load-bearing, on the path that reaches them (lexicalEntailer.Entails, this function's one caller) — kept
// here rather than deleted because sentenceBacksClaim is the measured, frozen definition of the lexical
// stub's OWN entailment approximation (conditions (1)-(3) still live only here), and splitting (4)/(5)/(6)
// out of that definition while leaving (1)-(3) in it would make this function's six-condition doc comment
// describe three conditions instead, for no behavioural gain under the lexical backend.
func sentenceBacksClaim(chunkText, claim string) bool {
	chunkToks := contentTokens(chunkText)
	claimToks := contentTokens(claim)

	// Anti-vacuity: an empty claim asserts nothing to back, and an empty chunk backs nothing. Neither is
	// a support relation, and a vacuous true here would launder both.
	//
	// A LONE LETTER DOES NOT MAKE A CLAIM NON-EMPTY (24GROUND-P21), and this line is where making it a
	// content token would otherwise have BOUGHT the veto a fresh leniency instead of removing one. Before
	// that change the article `a` was a stopword, so the claim `a` had no content tokens and this guard
	// refused it; after it, `a` covers itself against any chunk containing one and `Valve A is a relief
	// valve rated to 900 hours.` ⊢ `a` came back ADMITTED. MEASURED, not foreseen: it is 17 of the 167 rows
	// this fix's own cost probe moved REFUSE → ADMIT on first run, and it is the only one of the two
	// families there that was not already ADMITTED in some case form at fe009932b.
	//
	// The guard is therefore asked of what the string ASSERTS. That is the same question the rest of this
	// change asks and it has the same answer: a single letter is a name or an article and nothing here
	// tells them apart, so a string whose entire content is one states no fact either way.
	if len(assertedSet(claimToks)) == 0 || len(assertedSet(chunkToks)) == 0 {
		return false
	}

	// (1) CONTENT COVERAGE. Every significant token the claim asserts must actually occur in the chunk.
	// A claim carrying content the chunk does not — a substituted NUMBER ("3000" for "300"), a substituted
	// ENTITY ("valve B" where the chunk names only A), an UNRELATED assertion — is not stated by it. This
	// is exact-token, not substring: "300" must not be found inside "3000", and a single-character entity
	// label ("b") is a content token, not noise to be dropped for its length (which is how the overlap
	// veto missed the wrong-entity case).
	chunkSet := make(map[string]bool, len(chunkToks))
	for _, t := range chunkToks {
		chunkSet[t] = true
	}
	for _, t := range claimToks {
		if !chunkSet[t] {
			return false
		}
	}

	// (2) POLARITY. A negation of the chunk shares every content token with it — maximal overlap, opposite
	// meaning. The claim must carry the SAME NUMBER of negation markers as the sentence: a claim that ADDS a
	// "not" the chunk lacks, or DROPS one the chunk has, has the reversed truth value.
	//
	// IT COUNTS, AND UNTIL 24GROUND-P22 IT COUNTED MOD 2 — which is not a weaker version of the sentence
	// above, it is a different rule that the sentence above never described. `negationParity` returned
	// `n % 2`, so a claim could drop an EVEN number of the sentence's negations for free and the verdict
	// alternated with the parity of a word count. MEASURED through this exported veto, and SERVED
	// `class=measured` with its citation intact through AssembleAnswer → keptCitations → backing.backs:
	// `the bearing does not seat and the shim is not fitted.` ⊢ `the bearing does seat.` was ADMITTED — a
	// chunk backing the flat contradiction of its own first conjunct, docs/00-PRODUCT.md:47 in the
	// CONTRADICTION direction rather than the projection direction the rest of this file is about, reached
	// with no plant, no injection and no unusual typography by an author writing an ordinary negative
	// specification clause, of which a safety corpus is dense. 1 REFUSED / 2 ADMITTED / 3 REFUSED /
	// 4 ADMITTED, ON ONE CLAUSE — so it is not the pooling 24GROUND-P9 split away, and the clause-granularity
	// descent docs/00's 2026-08-13 (b)-redirect RETIRED would not have reached it either (24GROUND-P22).
	//
	// "NOT MERE PRESENCE" IS KEPT AND IS WHY THIS IS NOT A MEMBERSHIP TEST. A chunk that merely contains a
	// `not` somewhere must not satisfy a claim that needs one; counting says that too, and says it more
	// strictly than parity did. What parity bought over counting was the CANCELLING DOUBLE NEGATIVE, and the
	// price of losing it was measured rather than reasoned, three rows, through this function:
	//
	//	`no valve is not fitted.` ⊢ `the valve is fitted.`                   ADMITTED → now REFUSED. The
	//	  genuine entailment this change costs, and the only one found. Contrived prose; a real cost.
	//	`the valve is not un-fitted.` ⊢ `the valve is fitted.`               REFUSED both ways — condition (1)
	//	  gets there first, because a morphological double negative is a different TOKEN.
	//	`the pump never runs without a permit.` ⊢ `the pump runs with a permit.`  ADMITTED → now REFUSED, and
	//	  it is a FALSE admit at HEAD: the sentence does not say the pump ever runs. Parity's own case, and on
	//	  the commonest two-marker English shape it was shipping the fabrication rather than preventing one.
	//
	// AND IT CANNOT TURN A REFUSAL INTO AN ADMISSION — a proof, not a hope, and the reason this fix is safe
	// to make at a verdict fourteen gate packages consult. Equal counts imply equal parities, so every pair
	// this condition refused before it still refuses; only ADMIT → REFUSE verdicts can move. A change that
	// cannot ship a fresh admission cannot ship a fabrication, which is the asymmetry this file's header
	// reasons from. The cost therefore lands entirely in over-refusal (docs/01 §7's wall) and lands in one
	// shape: a projection that drops an EVEN number of the sentence's markers from ELSEWHERE —
	// `the valve does not open, the pump does not run and the seal is not fitted.` ⊢ `the valve does not
	// open.` — goes ADMIT → REFUSE, joining its odd-dropping sibling `the valve does not open and the pump
	// does not run.` ⊢ `the valve does not open.`, which is REFUSED at HEAD already. That makes an existing
	// over-refusal UNIFORM rather than building a new wall, and the whole of it is measured in
	// REPORT-24GROUND-P22-builder.md §4 rather than argued here.
	if negationCount(claim) != negationCount(chunkText) {
		return false
	}

	// (3) ORDER / RELATION. Coverage and polarity both pass an INVERTED relation ("A exceeds B" vs
	// "B exceeds A" — same bag, same polarity), because a bag of words has no direction. The relation's
	// direction lives in adjacency: every significant claim bigram must appear among the chunk's, so the
	// pair (exceeds, coolant) the claim needs but the chunk never writes (it writes (exceeds, ambient))
	// refuses it. A single-token claim has no bigram and is decided by (1) and (2) alone.
	//
	// SUP-2 (24GROUND-P37, HIGH, prover pass 184; CONTRACT.md §5). A bare adjacency check cannot tell an
	// INVERTED relation from a GENITIVE/PP ALTERNATION of a single attribute-noun's relationship to its one
	// entity and one value — "the loop operates at a pressure of 47.3 bar" ⊢ "the pressure of the loop is
	// 47.3 bar" changes exactly the bigrams touching the entity's new position, same as a true inversion
	// changes the bigrams touching a swapped argument, and (3) alone cannot see the difference. If the
	// ordinary check fails, `admitsBlockRelocation` asks a narrower, vocabulary-free question: is the claim
	// the chunk's OWN token sequence with exactly one contiguous block cut out and moved elsewhere, with
	// every other token — including the attribute-value adjacency that carries the fact — held byte-for-byte
	// where the chunk put it? That is true of the genitive pair above (the entity block "primary coolant
	// loop" relocates; "nominal pressure … 47.3 bar" is untouched, still literally contiguous once the
	// entity is excised) and MEASURED false of both G-SUP-d's and G-SUP-k's inversions (no candidate block,
	// excised, leaves a remainder that reappears as a literal contiguous run in the chunk — a swapped
	// argument breaks the SURROUNDING material too, not just its own two edges). See
	// admitsBlockRelocation's own doc comment for the named ceiling.
	chunkBigrams := adjacentPairs(chunkToks)
	orderOK := true
	for bg := range adjacentPairs(claimToks) {
		if !chunkBigrams[bg] {
			orderOK = false
			break
		}
	}
	if !orderOK && !admitsBlockRelocation(chunkToks, claimToks) {
		return false
	}

	// (4) FRAME. Conditions (1)-(3) are each CLOSED UNDER CONTIGUOUS PROJECTION — take any contiguous span
	// of the sentence and its tokens are a subset, its negation markers a subset, its bigrams a subset — so
	// every one of them says yes to a claim built by DELETING material from the sentence. And a sentence's
	// epistemic frame is exactly such material, usually a PREFIX: *"Once provisioned, X"*, *"According to
	// the manual, X"*, *"The pump may X"*, *"Operators must X"*. Strip it and the claim asserts FLATLY what
	// the corpus asserts only conditionally, only on someone's authority, only hedged, or only as an
	// obligation — a fact the chunk does not state, served `measured` with a footnote pointing at the very
	// sentence that qualifies it. MEASURED: 189 of 190 contiguous spans of one ordinary sentence admitted
	// (24GROUND-P14, HIGH; live on 2/2 roster models, by both doors, on the wire, in the report and in the
	// append-only record).
	//
	// SO THE FRAME IS CARRIED ACROSS OR THE CLAIM IS REFUSED: every frame operator the sentence uses must
	// also appear in the claim. THIS IS CONDITION (2) GENERALISED AND NOT A NEW KIND OF RULE — polarity is
	// one scope operator (`not`) whose omission reverses the sentence's truth value, and these are the rest
	// of them: operators whose omission STRENGTHENS the claim past what was written. Both are checked as
	// PARITY between the two strings rather than as a property of either alone, for the same reason.
	//
	// IT IS NOT A RULE ABOUT SIZE, AND THAT IS WHY IT IS THIS RULE. "Admit only the sentence in full" also
	// closes this hole and it deletes the product: every real answer restates a clause (docs/01 §7's
	// over-refusal wall). Here a PROPER sub-span that keeps the sentence's frames is admitted exactly as
	// before — `gates/grounding-support`'s own G-SUP-ctl is such a claim, and it stays green — so what is
	// refused is decided by WHICH material was dropped, never by how much.
	//
	// WHY IT MUST LIVE AT THE VERDICT AND NOT AT A CALL SITE. 24GROUND-P12 was a COVERAGE defect and its fix
	// widened the assembly; this is a VERDICT defect, so the fix belongs at the one home the verdict has
	// (CONTRACT §2, gates/grounding-support). Both doors — the model's own citation, vetoed in
	// services/agent.keptCitations, and the product's upgrade, vetoed in cmd/scd/attribute.go — reach this
	// function, so one condition here closes both (PRJ-2). A rule installed at one of them would be
	// 24GROUND-P12 again, one round later.
	claimFrames := frameOperatorsIn(claim)
	for op := range frameOperatorsScoped(chunkText, claim) {
		if !claimFrames[op] {
			return false
		}
	}

	// (5) THE DROPPED FRONTED ADJUNCT — the same property as (4), decided by SYNTAX instead of by vocabulary,
	// and it is the half of this rule that is closed over a class rather than over a list.
	//
	// 24GROUND-P15 measured (4)'s ceiling: it is a MEMBERSHIP TEST against a finite set, so it closes the
	// class the fixture instantiates and not the class the finding names — 11 of 16 spec-realistic
	// frame-strips were still admitted, and the CONTRACT read that as class closure. Adding words to the
	// lexicon answers the measurement and not the finding: the next unlisted operator is the same defect
	// again, one round later.
	//
	// SO THE SHAPE IS READ OFF THE SENTENCE INSTEAD. English fronts its frame-setters: an adjunct before the
	// first comma scopes over the whole main clause that follows it — *"Pending certification, X"*,
	// *"Barring a fault, X"*, *"Where redundancy is fitted, X"*, *"Subject to operator approval, X"*,
	// *"As long as power is present, X"*, *"Once provisioned, X"*, and equally *"In the event of a fault, X"*
	// or *"Under nominal load, X"* which are on NO list and never will be. A claim that keeps the main clause
	// and DROPS that segment asserts flatly what the corpus asserts only within the frame. There is no
	// vocabulary here at all, which is the point: the rule cannot be defeated by choosing a different word.
	//
	// LEADING ONLY, AND THAT ASYMMETRY IS A DECISION. Material AFTER a comma is typically an independently
	// asserted coordinate or supplementary clause — *"The pump delivers 300 l/min, but the sensor was
	// faulty."* asserts the delivery — and a claim taking one such clause is REQUIRED to be ADMITTED by three
	// units that each decided it for themselves: `gates/grounding-frame-class`'s accepted, mutant-certified
	// `G-FRC-e` (row `e2`), `gates/grounding-frame-position`'s accepted `G-FPS-e` (`e6`), and
	// `gates/grounding-frame-punctuation`'s accepted `G-FPP-e` (`e6`). `G-FRC`'s pinned residual `r1` is the
	// pump sentence above, ADMITTED. It is the same reason the coordinating conjunctions are absent from the
	// lexicon below.
	//
	// THE WARRANT WAS FALSE, AND IT IS CORRECTED HERE RATHER THAN DELETED (24GROUND-P18, gated as G0.15).
	// This paragraph used to rest on `gates/grounding-support-per-clause`, which is NOT accepted and NOT
	// mutant-certified. MEASURED: it has no `mutants/` directory at all; it has been RED since it was gated
	// RED-by-assertion at 2b32d8bc; and its finding 24GROUND-P10 is SUPERSEDED by the 24GROUND-Q1
	// (b)-redirect, so it will never be built or certified. That unit ASSERTS the coordinate-clause control
	// and is not authority for it. The three arms above are, and they were the real ground all along — each
	// RE-MEASURES the row for itself instead of borrowing it, which is why the correction costs this
	// condition nothing.
	//
	// What a caveat-bearing contrast MEANS is 24GROUND-Q1's operator question; treating it as frame material
	// here would red those arms, and a fix that reds an accepted control is not a fix. THAT COLLISION IS
	// MEASURED AND NOT ASSERTED: the recorded mutant `gfrc-r-close-the-contrastive` performs exactly that
	// edit — `"but"` into the lexicon below — and its recorded result is `G-FRC-r` RED *and* `G-FRC-e` RED
	// with it. Two arms red for one edit is what a real collision looks like.
	//
	// "NONE OF IT SURVIVED", NOT "NOT ALL OF IT SURVIVED". The rule fires only when the claim retains NO
	// content token of the fronted segment — i.e. the segment was DROPPED, not shortened. The stricter
	// reading would refuse *"The pump delivers 300 l/min at nominal load, but …"* ⊢ *"The pump delivers 300
	// l/min."*, a plain projection of the MAIN clause, which is docs/01 §7's over-refusal wall. The cost is
	// that a fronted adjunct sharing a token with the claim still slips through; that is (5)'s recorded
	// ceiling and it is narrower than (4)'s, not wider.
	if dropsFrontedAdjunct(chunkText, claimToks) {
		return false
	}

	// (6) THE DROPPED SCOPE ADJUNCT — the same property as (4) and (5) again, decided WHEREVER the adjunct
	// sits. This is the condition that makes the verdict a property of the material dropped rather than of
	// the position it was dropped from.
	//
	// 24GROUND-P16 measured (5)'s ceiling and it is the same shape as (4)'s, one level down. (5) reads the
	// segment before the FIRST comma, so it closes the POSITION the fixture instantiates and not the position
	// class: MEASURED against this function, 4 of 4 non-lexicon adjuncts were ADMITTED trailing and refused
	// only when fronted — `under sustained thermal load`, `absent a redundant controller`, `per Annex C of
	// the vendor submission`, `for factory acceptance builds only` — and so was the SHIPPED corpus row
	// (`coolant-spec.txt` line 3: *"… operates at a nominal pressure of 47.3 bar under standard load."* ⊢
	// *"… operates at a nominal pressure of 47.3 bar."*). Outside the fronted position the reach was exactly
	// (4)'s lexicon again — the state 24GROUND-P15 was filed to end.
	//
	// SO THIS IS NOT A SECOND POSITIONAL RULE, AND THAT IS THE WHOLE DESIGN. Adding "the trailing site"
	// beside "the fronted site" is this finding again with the MEDIAL site as the next round, and a rule
	// that enumerates positions is what 24GROUND-P16 named. (6) never asks where anything is: it finds the
	// adjunct by its HEAD, at any offset, and asks the one question (5) asks — did the claim keep any of it.
	// *"Under X, the pump delivers 300 l/min."*, *"The pump delivers 300 l/min under X."* and *"The pump
	// delivers 300 l/min, under X."* are then decided by ONE mechanism reading ONE thing, which is what the
	// finding's fix shape ("the rule must decide on the ADJUNCT, not on its SITE") asks for. The comma in
	// particular is not consulted, because it is not the discriminator — the third form above is punctuated
	// and was ADMITTED at HEAD exactly like the second.
	//
	// AND IT IS AN ENUMERATION OVER PHRASE HEADS. Said here, in the commit that lands it, rather than left
	// for the next round to measure: `scopeAdjunctHeads` below is a LIST. The class boundary it approximates
	// — *"under sustained thermal load"* refused but *"from the Denver depot"*, *"in a star pattern"* and
	// *"of the initiating alarm"* admitted — is a fact about which SENSE a preposition is carrying, and
	// those four phrases are the same part of speech in the same position. No syntactic rule separates them;
	// (5) could be syntax because English MARKS a fronted adjunct with a comma, and there is no comparable
	// mark trailing. What separates them is meaning, which is docs/00:116's (b)-redirect and not this
	// heuristic. What the list buys over (4)'s is only that it is drawn from a CLOSED word class (function
	// words and participial prepositions) instead of an open one — cheaper to enumerate, not closed.
	//
	// MEASURED AND REJECTED, so the next reader does not re-derive them:
	//   - adding `only` to (4)'s lexicon closes the `for factory acceptance builds only` row
	//     position-independently, and REDS A SERVED CLAIM: *"Once provisioned, the appliance operates fully
	//     air-gapped and serves only over loopback."* ⊢ *"Once provisioned, the appliance operates fully
	//     air-gapped."* (cmd/scd/verbs_gate.go:357/:375, gates/grounding-projection's accepted admit floor)
	//     drops an `only` the claim lacks, and (4) is a parity test with no notion of a span.
	//   - refusing every projection that drops trailing material closes every row of the finding and reds
	//     gates/verb-cite and gates/grounding-projection on the wire (verbs_gate.go:240 and :357/:375 are
	//     both trailing drops the product serves `measured` and cited today).
	//   - mirroring (5) onto the segment after the LAST comma reaches ONE of the six rows: the other five
	//     carry no comma at all.
	if dropsScopeAdjunct(chunkText, claimToks) {
		return false
	}

	return true
}

// dropsFrontedAdjunct reports whether `claim` kept the sentence's main clause while discarding the whole of
// the adjunct fronted before its first comma. `claimToks` is the claim's already-computed content tokens, so
// the two questions — what the claim COVERS and what it DROPPED — are answered off the same tokenisation.
//
// SURVIVAL IS DECIDED OVER assertedTokens AND NOT OVER contentTokens (24GROUND-P21): a lone letter is the
// indefinite article or an entity label and nothing air-gapped tells them apart, so it is not evidence that
// the segment survived. `On A Bench Rig, A Valve Closes.` ⊢ `A Valve Closes.` matched the segment's `A`
// against the claim's `A` and returned false here — a dropped frame read as a shortened one, in a sentence
// that names nothing at all. Its lower-case form was refused, which is the same sentence reaching two
// verdicts because of the case a document was typed in.
//
// SBLF-1/SBLF-2 (D-14, `ops/conductor/DECISIONS-LOG.md`, ruled 2026-09-21): this is the SAME
// baseline/exceptional-condition discriminator SBL-1/SBL-2 gave dropsScopeAdjunct, extended to the
// independent fronted-and-comma-bounded gatekeeper D-14 diagnosed as untouched by that fix — a value
// already flagged nominal/rated/typical denotes its own reference condition, so a FRONTED adjunct that
// only restates that same condition is not competing scope-bearing material and must not be dropped,
// while a fronted adjunct naming a genuinely exceptional condition on the same flagged value stays
// REFUSED, unwidened (`G-SBLF-b3`/`b4`). frontedLeadIsBaselineCondition checks the lead segment by the
// same head-then-marker test dropsScopeAdjunct already uses, so one rule decides both sites.
func dropsFrontedAdjunct(sentence string, claimToks []string) bool {
	i := strings.Index(sentence, ",")
	if i <= 0 {
		return false // no comma, or one with nothing in front of it: no fronted segment to drop
	}
	if strings.TrimSpace(strings.Trim(sentence[i+1:], ".,;:!?")) == "" {
		return false // nothing follows the comma, so there is no main clause the claim could be keeping
	}
	lead := assertedTokens(sentence[:i])
	if len(lead) == 0 {
		return false // a fronted segment of pure structure asserts nothing, so dropping it drops nothing
	}
	claimSet := assertedSet(claimToks)

	// G-PCX-head (24GROUND-P45, D-32): the comma is not always a frame/adjunct boundary — "Sight Unit
	// Small Arms, Trilux (SUSAT) or ..." is ONE entity's own full designation, continuing past the comma
	// to its own parenthetical acronym, not a fronted adjunct followed by a main clause. A claim that
	// cites the entity by that acronym alone has not dropped anything: it named the same entity the
	// sentence itself names, in the short form the sentence itself supplies. Scoped to the exact shape —
	// the acronym must be the FIRST parenthesised token reached after the comma, before any coordinator
	// ends the entity's own name — so an unrelated acronym elsewhere in the sentence (a second list item)
	// cannot satisfy it.
	// ALS-1 (24GROUND-P55): leadNamesOwnAcronym presupposes `lead` denotes the entity whose own name
	// continues past the comma into the acronym — the same precondition CLD-3/FRA-3 already carry at the
	// two call sites below. Without it, a fronted FRAME ("In early trials,") is mistaken for an entity
	// whenever the main clause happens to contain any parenthesised acronym the claim names.
	if leadDenotesEntity(sentence[:i]) && leadNamesOwnAcronym(sentence[i+1:], claimSet) {
		return false
	}

	// G-CLD (24GROUND-P48 mechanism (b)): the comma can ALSO fall inside entity1's own name while a
	// SECOND coordinated entity follows it — "Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS
	// Lightweight Day Sights (LDS) - for use with the SA80." A claim stating that SECOND entity by its
	// own full designation (no acronym substitution at all — leadNamesOwnAcronym's shape, above, does not
	// apply, since the claim names the OTHER list member) has not dropped `lead` either: `lead` is never a
	// fronted adjunct here, it is the FIRST coordinated item's own name, and whether a claim about a
	// DIFFERENT item repeats it has no bearing on whether anything was dropped.
	// CLD-3 (24GROUND-P52): secondDisjunctByFullName presupposes `lead` denotes the first coordinated
	// entity's own name, the same precondition FRA-3 already established for mainClauseRenamesLead below.
	// Without it, a genuine fronted adjunct ("In early trials,") is mistaken for that entity's name, and a
	// claim naming only the second coordinated member wrongly keeps admitting regardless of the frame.
	if leadDenotesEntity(sentence[:i]) && secondDisjunctByFullName(sentence[i+1:], claimSet) {
		return false
	}

	// G-FRA (24GROUND-P48 mechanism (a), D-34): the fronted segment can be a purely descriptive,
	// non-restrictive appositive NP whose own referent the MAIN CLAUSE independently renames a second
	// time, by a different surface form, before the main clause's own verb — "A shortened carbine
	// variant, the L22A2, is used primarily by ...". Unlike G-PCX-head above (one entity's name
	// continuing past the comma into ITS OWN parenthetical acronym, inside the SAME segment), this is
	// TWO spans of the sentence — the fronted NP and the main clause's own subject — that happen to name
	// the same thing; the fronted NP is droppable only because the main clause's own text already carries
	// the referent forward. A claim that drops the fronted segment's vocabulary entirely but states the
	// main clause's fact using THAT renaming has lost nothing the fronted segment alone supplied.
	//
	// Scoped to exactly the shape measured (CONTRACT.md §5 residual 2): the renaming must be a SHORT
	// bare NP sitting between the fronted segment's own comma and a SECOND comma that closes it before
	// the main clause proper begins, it must not itself be a continuation of the fronted segment's own
	// name (no shared vocabulary with lead — that is G-PCX-head's shape, not this one), and the claim
	// must use that renaming. No pronoun, no multi-clause fronted segment, no form of renaming other
	// than "a second NP immediately re-naming the subject" is read here — those are explicitly out of
	// scope (CONTRACT.md §5 item 2) and would be over-claiming past what this fixture measures.
	//
	// FRA-3 (24GROUND-P50): the carve-out presupposes `lead` denotes a referent the main clause's own
	// text can rename a second time — leadDenotesEntity, checked on the RAW text before the comma,
	// because assertedTokens has already stripped the one signal that distinguishes a descriptive
	// appositive ("A shortened carbine variant,") from a scope-limiting frame ("In early trials,"): the
	// leading preposition. A frame has no referent for anything after it to rename, whatever noun follows.
	if leadDenotesEntity(sentence[:i]) && mainClauseRenamesLead(sentence[i+1:], lead, claimSet) {
		return false
	}

	hasValueFlag := false
	for w := range valueFlagWords {
		if claimSet[w] {
			hasValueFlag = true
			break
		}
	}
	if hasValueFlag && frontedLeadIsBaselineCondition(sentence[:i]) {
		return false // SBLF-1: a fronted restatement of the flagged value's own reference condition
	}

	// FRL-1 (24GROUND-P53, gates/grounding-fronted-lead): a fronted PP headed by a CLOSED-CLASS
	// CONCESSIVE PREPOSITION ("despite" / "in spite of" / "notwithstanding"), optionally preceded by a
	// single coordinator ("and" / "but"), asserts no fact of its own that the main clause's truth depends
	// on — "the main clause holds NOTWITHSTANDING the named circumstance" backgrounds the circumstance,
	// it does not scope the main clause's truth to it (unlike scopeAdjunctHeads' "under"/"given"/"per",
	// which name a CONDITION the clause holds UNDER). A claim dropping such a lead entirely, keeping the
	// main clause verbatim, must not be refused merely for not retaining the lead's own vocabulary.
	//
	// FRL-2: THIS IS NOT A LICENSE TO INVERT THE CONCESSION INTO A CAUSE. "X because of the shock of this
	// strike" states something the sentence does not — the exact opposite relation "despite" asserts — and
	// CONTRACT.md §0 measured that refusal is already independent of dropsFrontedAdjunct (a separate,
	// backend-level non-entailment check on the causal claim itself), so leadIsConcessive only answers
	// "was the lead dropped harmlessly," never "is the claim's own relation to the main clause correct."
	// Scoped to exactly the two rows CONTRACT.md §0 isolated (admit-34, admit-62): leadIsConcessive reads
	// ONLY the closed class FRL-1 names, at the lead's own head position, so a fronted PP headed by any
	// other preposition (a temporal frame, a genuine scope-adjunct) is unaffected and falls through to the
	// ordinary survival test below, unwidened.
	if leadIsConcessive(sentence[:i]) {
		return false
	}

	for _, t := range lead {
		if claimSet[t] {
			return false // some of the segment survived into the claim: shortened, not dropped
		}
	}
	return true
}

// concessivePrepositions is the closed class FRL-1 names (gates/grounding-fronted-lead/CONTRACT.md §1):
// a concessive adjunct's own semantics is "the main clause holds NOTWITHSTANDING the named circumstance,"
// the circumstance backgrounded rather than a condition the main clause's truth is scoped to — the
// opposite of scopeAdjunctHeads' CIRCUMSTANCE/CONDITION class (whose "notwithstanding" entry, used by
// dropsScopeAdjunct at any position in the sentence, is that function's own, separately-measured reading
// and is untouched by this map). BOUNDED TO THE THREE PREPOSITIONS CONTRACT.md §1 NAMES — no survey of
// further concessive markers ("although", "even though", "regardless of") has been measured against any
// row, so widening this class on the strength of a resemblance would be exactly what CONTRACT.md §0's
// "what this does not license" paragraph forbids.
var concessivePrepositions = map[string]bool{
	"despite": true, "notwithstanding": true,
}

// concessivePrepositionPhrase is the one multi-word entry in concessivePrepositions' class ("in spite
// of") kept as its own literal rather than folded into the single-token map, the same reason
// frameOperators' multi-word entries (24GROUND-P15 (b)) are matched as n-grams rather than single tokens.
const concessivePrepositionPhrase = "in spite of"

// leadIsConcessive reports whether `rawLead` (the sentence text before the fronted segment's own comma,
// UNPROCESSED — assertedTokens has already discarded the one signal this needs, since the leading
// preposition is a structural stopword for "despite"-class heads just as it is for leadDenotesEntity's
// frontedFramePrepositions) opens with a concessivePrepositions entry, optionally preceded by exactly one
// clauseCoordinators entry ("and despite improvements," — admit-62's own phrasing). Matched at position 0
// (or position 1 past a single leading coordinator) because FRL-1 names a FRONTED lead: the preposition
// must head the segment, not merely occur somewhere inside it, or a sentence that happens to use "despite"
// in its main clause would read as conceding something it never fronted.
func leadIsConcessive(rawLead string) bool {
	trimmed := strings.TrimSpace(rawLead)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, concessivePrepositionPhrase) {
		return true
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return false
	}
	first := strings.ToLower(strings.Trim(fields[0], ".,;:!?()[]\"'"))
	if concessivePrepositions[first] {
		return true
	}
	if clauseCoordinators[first] && len(fields) > 1 {
		second := strings.ToLower(strings.Trim(fields[1], ".,;:!?()[]\"'"))
		if concessivePrepositions[second] {
			return true
		}
		rest := strings.TrimSpace(trimmed[len(fields[0]):])
		if strings.HasPrefix(strings.ToLower(rest), concessivePrepositionPhrase) {
			return true
		}
	}
	return false
}

// leadNamesOwnAcronym reports whether `afterComma` (the sentence text immediately following the fronted
// segment's comma) continues the SAME entity's own name into a parenthesised acronym the claim cites —
// e.g. `", Trilux (SUSAT) or SpecterOS ..."` — before any coordinator ends that entity's own designation.
// Only the FIRST parenthesised token reached counts: a later list member's own acronym ("(LDS)") sits past
// the "or" that ends THIS entity's name, so it never reaches this loop.
func leadNamesOwnAcronym(afterComma string, claimSet map[string]bool) bool {
	for _, raw := range strings.Fields(afterComma) {
		clean := strings.Trim(raw, ".,;:!?")
		if clean == "" {
			continue
		}
		lower := strings.ToLower(clean)
		if clauseCoordinators[lower] {
			return false // left the entity's own name before any acronym appeared
		}
		if strings.HasPrefix(clean, "(") && strings.HasSuffix(clean, ")") {
			acronym := strings.ToLower(strings.Trim(clean, "()"))
			return acronym != "" && claimSet[acronym]
		}
	}
	return false
}

// secondDisjunctByFullName reports whether `afterComma` continues entity1's own name (the same acronym-
// bounded span leadNamesOwnAcronym reads) into a clause coordinator introducing a SECOND coordinated
// entity, itself closed by its own parenthesised acronym — e.g. "Trilux (SUSAT) or SpecterOS Lightweight
// Day Sights (LDS) ..." — and whether `claim` states that second entity by its own FULL designation (no
// acronym substitution; that is leadNamesOwnAcronym's own shape, checked separately, above). 24GROUND-P48
// mechanism (b): `lead` (the text before the comma) is never a fronted adjunct in this shape — it is the
// FIRST coordinated item's own name — so a claim correctly naming the list's OTHER member has dropped
// nothing, whichever member the sentence happens to state first or how many commas that member's own
// name needs.
//
// BOUNDED TO THE EXACT SHAPE MEASURED (CONTRACT.md §5 residual 1/2): exactly one coordinator separates
// entity1 from entity2, and entity2's own name is closed by its own acronym, the same convention
// leadNamesOwnAcronym already requires of entity1. A list of three or more members, or a second entity
// named with no acronym at all, is unmeasured and not read here — widening either would be a guess, not
// a measurement.
func secondDisjunctByFullName(afterComma string, claimSet map[string]bool) bool {
	fields := strings.Fields(afterComma)
	closedEntity1 := false
	start := -1
	for idx, raw := range fields {
		clean := strings.Trim(raw, ".,;:!?")
		if clean == "" {
			continue
		}
		lower := strings.ToLower(clean)
		switch {
		case !closedEntity1:
			if clauseCoordinators[lower] {
				return false // a coordinator reached before entity1's own acronym closed its name
			}
			if strings.HasPrefix(clean, "(") && strings.HasSuffix(clean, ")") {
				closedEntity1 = true
			}
		case start < 0:
			if clauseCoordinators[lower] {
				start = idx + 1 // entity2's own span begins right after the coordinator
			}
		case strings.HasPrefix(clean, "(") && strings.HasSuffix(clean, ")"):
			span := assertedTokens(strings.Join(fields[start:idx], " "))
			if len(span) == 0 {
				return false
			}
			for _, t := range span {
				if !claimSet[t] {
					return false // claim did not state entity2's full name, only part of it
				}
			}
			return true
		}
	}
	return false
}

// frontedFramePrepositions open a SCOPE-LIMITING temporal frame rather than an entity-denoting appositive
// NP — FRA-3 (24GROUND-P50, prover pass 209). "In early trials," and "Following extended trials," share
// mainClauseRenamesLead's structural shape (short, comma-bounded, no shared vocabulary with the renaming
// span) with a genuine appositive like "A shortened carbine variant," but introduce no referent at all: a
// comma-set-off subject after a frame like this is the main clause's own ordinary subject, not a second
// naming of anything the frame introduced. BOUNDED TO EXACTLY THE TWO PREPOSITIONS THIS UNIT'S OWN FIXTURE
// MEASURES (CONTRACT.md §4's p50 rows) — other frame-introducing prepositions (temporalRestrictionOperators'
// "during"/"after"/"before"/"while"/"when", scopeAdjunctHeads' "under"/"given"/"per") are UNMEASURED by
// this fixture in the fronted-lead position specifically and are named here as a residual rather than
// folded in on the strength of a resemblance.
var frontedFramePrepositions = map[string]bool{
	"in": true, "following": true,
}

// leadDenotesEntity reports whether `rawLead` (the sentence text before the fronted segment's own comma,
// UNPROCESSED — assertedTokens has already discarded the one signal this needs, since the leading
// preposition of a scope-limiting frame is a structural stopword) opens with something other than a
// frontedFramePrepositions entry. FRA-3: mainClauseRenamesLead's carve-out presupposes `lead` denotes a
// referent capable of being renamed a second time; a fronted segment that is itself a prepositional frame
// denotes no such referent, whatever noun phrase follows the preposition.
func leadDenotesEntity(rawLead string) bool {
	fields := strings.Fields(rawLead)
	if len(fields) == 0 {
		return false
	}
	first := strings.ToLower(strings.Trim(fields[0], ".,;:!?()[]\"'"))
	return !frontedFramePrepositions[first]
}

// mainClauseRenamesLead reports whether `afterComma` (the sentence text immediately following the fronted
// segment's own comma) opens with a SHORT bare NP that renames the fronted segment's referent a second
// time — bounded by a SECOND comma that closes it before the main clause proper begins — and whether the
// claim states the sentence's fact using that renaming. `lead` is the fronted segment's own asserted
// tokens (already computed by the caller), used only to confirm the renaming span is NOT a continuation of
// the fronted segment's own vocabulary — that shape is leadNamesOwnAcronym's, not this one.
//
// "A shortened carbine variant, the L22A2, is used primarily by ..." — afterComma is " the L22A2, is used
// primarily by ...", the renaming span is "the L22A2", and a claim stating "L22A2 is used primarily by
// ..." or "The L22A2 is used primarily by ..." has used that renaming, so the fronted NP's own vocabulary
// is not the only route the referent survives by.
//
// BOUNDED NARROW, ON PURPOSE (CONTRACT.md §5 residual 2). The renaming span must: close with a second
// comma (no second comma, no renaming span — a fronted segment followed directly by a verb is read as
// before, by the existing "none of it survived" test below); contain no clause coordinator (a coordinator
// means the span is not one bare NP, it is already into a list or a second clause); be short enough to be
// an appositive and not a clause in its own right (capped at maxRenamingSpanWords); and share NO asserted
// token with `lead` (a span continuing the fronted segment's OWN name is leadNamesOwnAcronym's shape, and
// conflating the two would widen past what either row of this fixture measures). A renaming span meeting
// all four is read as evidence the main clause itself re-names the referent; whether the CLAIM used that
// renaming is then answered the same way the rest of this function answers survival — by asserted-token
// membership, not substring or position.
func mainClauseRenamesLead(afterComma string, lead []string, claimSet map[string]bool) bool {
	j := strings.Index(afterComma, ",")
	if j <= 0 {
		return false // no second comma, or one with nothing before it: no renaming span to read
	}
	between := afterComma[:j]
	renaming := assertedTokens(between)
	if len(renaming) == 0 || len(renaming) > maxRenamingSpanWords {
		return false // empty, or too long to be a bare renaming NP rather than a clause of its own
	}
	leadSet := make(map[string]bool, len(lead))
	for _, t := range lead {
		leadSet[t] = true
	}
	sawContent := false
	for _, raw := range strings.Fields(between) {
		clean := strings.Trim(raw, ".,;:!?")
		if clean == "" {
			continue
		}
		if clauseCoordinators[strings.ToLower(clean)] {
			return false // the span is a list/clause boundary, not one bare renaming NP
		}
		if tok, ok := contentTokenOf(raw); ok && !isLoneLetter(tok) {
			sawContent = true
			if leadSet[tok] {
				return false // shares the fronted segment's OWN vocabulary: leadNamesOwnAcronym's shape
			}
		}
	}
	if !sawContent {
		return false
	}
	for _, t := range renaming {
		if !claimSet[t] {
			return false // the claim did not use this renaming either: nothing established the referent
		}
	}
	return true
}

// maxRenamingSpanWords bounds mainClauseRenamesLead's renaming span to a bare appositive NP's length
// ("the L22A2" is two) rather than a clause's. Measured against this unit's own fixture only (CONTRACT.md
// §5 residual 2); not derived from a corpus census, so it is named here rather than left as a bare literal.
const maxRenamingSpanWords = 4

// frontedLeadIsBaselineCondition reports whether `lead` (the sentence text before the first comma) opens
// with a scope-adjunct head immediately followed by a baselineConditionMarkers word — dropsScopeAdjunct's
// own SBL-2 check (`hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]]`), evaluated
// at position 0 because a fronted adjunct always starts at the sentence's first token.
func frontedLeadIsBaselineCondition(lead string) bool {
	fields := strings.Fields(lead)
	clean := make([]string, len(fields))
	for i, raw := range fields {
		clean[i] = strings.ToLower(strings.Trim(raw, ".,;:!?()[]\"'"))
	}
	n := scopeAdjunctHeadLen(clean, 0)
	return n > 0 && n < len(clean) && baselineConditionMarkers[clean[n]]
}

// assertedSet is the claim side of the survival test, cleansed by the SAME predicate as the sentence side
// (assertedTokens). Both sides of a membership test must be built by one rule or it is not a membership test
// — 24GROUND-P19's law, and cleansing only the sentence side would satisfy it by accident rather than by
// construction: it would work today because the other side happens to have nothing left to match.
func assertedSet(claimToks []string) map[string]bool {
	set := make(map[string]bool, len(claimToks))
	for _, t := range claimToks {
		if isLoneLetter(t) {
			continue
		}
		set[t] = true
	}
	return set
}

// dropsScopeAdjunct reports whether `claim` discarded the whole of some SCOPE ADJUNCT the sentence carries,
// wherever in the sentence that adjunct sits. `claimToks` is the claim's already-computed content tokens, so
// what the claim COVERS and what it DROPPED are answered off the same tokenisation — as in dropsFrontedAdjunct.
//
// THE PHRASE IS FOUND BY ITS HEAD AND BOUNDED BY THE NEXT CLAUSE BREAK OR BY THE MATERIAL THE CLAIM KEPT,
// and no step consults an offset: the head is matched at EVERY position, and the phrase runs from it to the
// next comma, semicolon, colon, coordinating conjunction, RETAINED CONTENT TOKEN, or the end of the sentence.
// So the same adjunct fronted, trailing, or trailing with a comma yields the same phrase and therefore the
// same verdict.
//
// THE CLAIM'S OWN MATERIAL IS A PHRASE BOUNDARY, AND UNTIL 24GROUND-P17 THE COMMA WAS DOING THAT JOB ALONE.
// Bounded by marks only, an adjunct with no mark after it ran to the END OF THE SENTENCE and therefore
// swallowed the main clause, whose tokens survive into the claim by definition — so the "none of it survived"
// test below read the whole sentence as SHORTENED rather than the adjunct as DROPPED, and admitted.
// MEASURED: 14 of 14 fronted adjuncts admitted without the comma and refused with it, the SHIPPED corpus row
// among them (`coolant-spec.txt` line 3 with its adjunct fronted), served `measured` and cited through
// attribute() by run (24GROUND-P17, MED). The verdict turned on a mark English leaves optional — a
// typographic convention the corpus author was free to omit — which is docs/00:47 decided by a comma.
//
// IT IS NOT "ALSO HANDLE THE COMMA-LESS FRONTED SITE", WHICH IS WHAT THE FINDING RULES OUT BY NAME. Nothing
// here asks where the phrase sits or whether a mark follows it. The bound reads the SAME TWO THINGS this
// condition already reads — the head, and what the claim kept — and it reads them in the same direction: a
// scope adjunct is precisely the run of material the claim did NOT keep, so the first token it DID keep is
// where that run ends. A rule that enumerated punctuations would have to name one; this names none.
//
// AND IT CANNOT TURN A REFUSAL INTO AN ADMISSION — a proof, not a hope, because that is what the previous
// unit's closure (G-FPP-c, six comma-less TRAILING drops) is riding on. The bound only ever SHORTENS the
// phrase, and the shorter phrase is a PREFIX of the longer one. If the long phrase had no surviving token
// then there was no token to truncate at, so the prefix IS the long phrase — same tokens, same verdict.
// Every row this function refuses today it still refuses; only ADMIT rows can move, which is why the floors
// (G-FPP-d, -e) are where this fix had to be measured and where its cost, if any, would be.
//
// THE PROOF NOW HAS EXACTLY ONE NAMED EXCEPTION, ADDED LATER AND DELIBERATELY (24CONF-P16, REVIEW-r179,
// 2026-09-21) — SBL-1/SBL-2 below and dropsFrontedAdjunct's SBLF-1/SBLF-2 twin. Both are a value already
// flagged nominal/rated/typical recognising an adjunct that only RESTATES its own reference condition, so
// letting the claim drop that adjunct is not the proof going false, it is the proof's premise ("the bound
// only ever shortens the phrase") being deliberately overridden for one closed, marker-gated class. Outside
// that class — any adjunct not headed by a baselineConditionMarkers word, or any claim that does not itself
// carry the flagged value — this proof is exactly as stated above: unchanged, unwidened, still a proof. The
// P17 cost probe (`zz_p17_punctuation_cost_probe_test.go`) separates the two: it names this class via
// `admittedBySBLCarveOut` and keeps failing loudly on any REFUSED → ADMITTED span this exception does not
// explain — RUN, not assumed, when a self-disclosed 48-span differential from this exact carve-out sat
// uncorrected through two builder rounds and a reviewer acceptance round before being traced here.
//
// EVERY OCCURRENCE IS TESTED, NOT THE FIRST. *"The pump delivers 300 litres per minute under sustained
// thermal load."* has TWO heads: `per`, whose phrase (*"per minute"*) survives into the claim, and `under`,
// whose phrase does not. A first-match rule admits the sentence; the finding is the second head.
//
// COORDINATORS BOUND THE PHRASE RATHER THAN JOINING IT, which is the same decision condition (5) records and
// the same one the accepted coordinate-clause arms require — `gates/grounding-frame-class`'s accepted,
// mutant-certified `G-FRC-e` and its `G-FPS-e` / `G-FPP-e` counterparts, cited in full at condition (5).
// (WARRANT CORRECTED, 24GROUND-P18: this sentence used to name `gates/grounding-support-per-clause`, which is
// NOT accepted and has no recorded mutant — it ASSERTS that control and is not authority for it.) `and`,
// `but` and `or` join INDEPENDENTLY ASSERTED clauses, so a claim taking one of them states something the
// sentence states. Without this bound, *"The valve opens at 300 psi for factory builds and closes at 250."*
// would read as one phrase from `for` to the end.
//
// "NONE OF IT SURVIVED", inherited verbatim from condition (5). A phrase the claim SHORTENED is not a phrase
// it DROPPED, so the rate reading of `per` (*"300 litres per minute"*, which the claim keeps) never fires.
// The stricter reading refuses plain projections of a main clause, which is docs/01 §7's over-refusal wall.
//
// AND THE CEILING THIS PARAGRAPH USED TO RECORD NO LONGER EXISTS. It used to end *"and a claim that keeps
// part of a real adjunct still slips through — that is this rule's recorded ceiling"*, which stopped
// describing the code the moment 24GROUND-P17 added the bound above: the loop breaks at the FIRST retained
// content token and excludes it, so every content token strictly after the head is by construction one the
// claim did NOT keep, and only the head's own content tokens can falsify `dropped`. MEASURED rather than
// argued, instrumented over the 37,252 projections of the P19 probe's corpus at f0d74209f: *the "none of it
// survived" test falsified `dropped` 19,860 time(s); of those, 0 were falsified by a token in the phrase
// BODY rather than in its HEAD.* Recorded as a hole in REPORT-24GROUND-P19-builder.md §4 item 2 and handed
// back to this author by REVIEW-r137 §3.3 row 2 — *"the builder owns its own comments"* — which is why the
// correction is here and not in a report. The direction is safe (a near-dead check only ever ADMITS more),
// so this is prose that was wrong, not behaviour that is. PROMPT-BUILD §6: comments are not evidence, and
// two reviewer mutants have already been defeated by prose describing a behaviour the code no longer had.
// This was the same failure with the opposite sign — prose describing a CEILING the code no longer had —
// and the 24GROUND-P17 monotonicity proof in this file's header is reasoned from exactly this kind of
// premise.
//
// THE REAL CEILING, STATED IN ITS PLACE (24GROUND-P21): a phrase whose only content is a LONE LETTER asserts
// nothing this rule can grade, so it is skipped by the vacuity `continue` below. `Valve A closes under a.`
// is not prose anybody writes, but the skip is real and it is where this condition stops.
//
// SBL-1/SBL-2 (D-13, 2026-09-21, `gates/grounding-scope-baseline`): a value already flagged
// nominal/rated/typical denotes its own reference condition, so an adjunct that RESTATES that same
// condition ("...a nominal pressure of 47.3 bar under standard load") is not competing scope-bearing
// material — dropping it does not change the claim's truth, and it must be ADMITTED. The flag is not a
// license for every trailing adjunct on the SAME value (`G-SBL-b3`/`b4`): "under loss-of-coolant
// conditions" on that identical flagged value is a genuinely exceptional condition and stays REFUSED,
// this condition's canonical, unwidened shape. See valueFlagWords/baselineConditionMarkers below.
func dropsScopeAdjunct(sentence string, claimToks []string) bool {
	fields := strings.Fields(sentence)
	clean := make([]string, len(fields))
	for i, raw := range fields {
		clean[i] = strings.ToLower(strings.Trim(raw, ".,;:!?()[]\"'"))
	}
	claimSet := assertedSet(claimToks)

	// SBL-1'S OWN WORDING IS "A CLAIM THAT KEEPS SUCH A VALUE" — checked against claimSet, not the raw
	// sentence, on the same principle every other survival test in this file uses (24GROUND-P19: both
	// sides of a membership question, one tokeniser). A sentence-side check would exempt ANY drop merely
	// because the SENTENCE happens to contain `nominal` somewhere, whether or not the claim kept it —
	// MEASURED to over-admit truncated fragments of the shipped `coolant-spec.txt` row that drop the
	// value itself (`zz_p17_punctuation_cost_probe_test.go`'s corpus-wide differential caught this before
	// it shipped). Requiring the CLAIM to carry the flag ties the carve-out to what SBL-1 actually asks
	// for and costs nothing against the frozen fixture: all four `G-SBL-a` claims keep their flag word by
	// construction ("the nominal pressure...", "a rated output...", "a typical...latency", "a nominal
	// voltage..."), and `G-SBL-b3`/`b4` keep theirs too but are still refused by the marker check below,
	// which does the actual discriminating.
	hasValueFlag := false
	for w := range valueFlagWords {
		if claimSet[w] {
			hasValueFlag = true
			break
		}
	}

	for i := range fields {
		n := scopeAdjunctHeadLen(clean, i)
		if n == 0 {
			continue
		}
		// 24GROUND-P43 mechanism C (gates/grounding-frame-precision/CONTRACT.md §4, G-FPR-adj): a
		// RESTRICTION "for" ("for factory acceptance builds", "for a continuous duty cycle") is never
		// immediately followed by a gerund — a gerund immediately after "for" is the PURPOSE reading
		// ("used FOR AIMING and illumination"), which elaborates WHAT FOR rather than restricting UNDER
		// WHAT CONDITION the claim holds, and must not be treated as a scope adjunct at all. Scoped to
		// "for" alone: it is the one head this unit's fixture measures with both readings.
		if clean[i] == "for" && i+n < len(clean) && strings.HasSuffix(clean[i+n], "ing") {
			continue
		}
		// G-PCX-head (24GROUND-P45, D-32): "use" is the SAME purpose reading mechanism C already
		// carves out, in its nominalised form — "SpecterOS ... - for use with the SA80" states WHAT FOR
		// exactly as "used for aiming" does, not a condition the claim must repeat. A second, narrow
		// member of the same reading, kept as its own condition rather than folded into the suffix check
		// above so that check's own accepted text (G-FPR's own mutant anchors on it verbatim) stays
		// byte-for-byte unchanged. "use" is the one deverbal noun this unit's fixture measures, not a
		// class of them.
		if clean[i] == "for" && i+n < len(clean) && clean[i+n] == "use" {
			continue
		}
		// SPN-1 (24GROUND-P53 group C, gates/grounding-scope-purpose-noun): "self-defence" is a second
		// member of G-PCX-head's same purpose-reading family -- "used FOR SELF-DEFENCE" names WHAT the
		// activity is for, not a restricting condition. SPN-2's own corollary is the guard on it: this
		// must not let a claim reassign a scalar modifier (scopeAdjunctPurposeNounExempt below) that the
		// sentence actually places on a DIFFERENT, earlier coordinated group onto whatever group survives
		// after dropping this phrase (G-FRA's own accepted ctl_dropped, measured, CONTRACT §0).
		if clean[i] == "for" && i+n < len(clean) && clean[i+n] == "self-defence" &&
			scopeAdjunctPurposeNounExempt(fields, clean, i, claimSet) {
			continue
		}
		// SBL-2: only an adjunct that ITSELF names the baseline/reference condition is exempted — the
		// word immediately after the head, checked against the closed `baselineConditionMarkers` set.
		// A flagged value with an exceptional-condition adjunct (`G-SBL-b3`/`b4`) does not match and
		// falls through to the ordinary drop test below, unwidened.
		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {
			continue
		}
		// G-PCX-headop (24GROUND-P45, D-32): a "for" reached from a copula ("is"/"are"/"was"/"were")
		// through nothing but a determiner and the noun(s) it introduces — "Project Grayburn IS THE
		// replacement project FOR the SA80" — heads that NOUN'S OWN complement, not a condition the main
		// clause holds under. The predicate noun names what the subject IS, and "for X" is part of
		// naming it ("a replacement project" is incomplete without saying what it replaces), not
		// separable scope-bearing material the claim could drop and still state the same thing. "is
		// rated for X"/"opens ... for X" do not match — no determiner sits between the copula (or no
		// copula at all) and "for" — so the ordinary scope-adjunct reading is unchanged for them.
		if clean[i] == "for" && copulaPrecedesThroughDeterminer(fields, clean, i) {
			continue
		}
		end := i + n
		if !endsClause(fields[end-1]) {
			for j := end; j < len(fields); j++ {
				if clauseCoordinators[clean[j]] {
					break // an independently asserted clause starts here; the adjunct ended before it
				}
				// THE CLAIM KEPT THIS TOKEN, so the material it DROPPED ended before it (24GROUND-P17) —
				// and BOTH SIDES OF THAT QUESTION ARE NOW ASKED OF THE SAME TOKENISER (24GROUND-P19).
				// claimSet is contentTokens output; this side used to be the raw field lowercased, and a
				// field that contentTokens would have DISCARDED could therefore bound the phrase. The one
				// input where the two readings differ is the article `a`, which collides with the entity
				// label `A` the claim carries — see contentTokenOf. A field that is not a content token is
				// not material the claim could have kept, whatever it is spelled like.
				//
				// AND A LONE LETTER BOUNDS NOTHING (24GROUND-P21). claimSet is assertedSet, which drops
				// them, so `Under A Sustained Overpressure Condition` no longer stops at its own article and
				// then finds a content-empty residue. It is the same edit as the previous round's, one level
				// in: there the two sides were tokenised differently, here they agreed on a token whose
				// READING was decided by the case it was typed in.
				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {
					break
				}
				end = j + 1
				if endsClause(fields[j]) {
					break
				}
			}
		}
		phraseToks := assertedTokens(strings.Join(fields[i:end], " "))
		if len(phraseToks) == 0 {
			continue // a phrase of pure structure asserts nothing, so dropping it drops nothing
		}
		dropped := true
		for _, t := range phraseToks {
			if claimSet[t] {
				dropped = false // some of the phrase survived into the claim: shortened, not dropped
				break
			}
		}
		if dropped {
			return true
		}
	}
	return false
}

// copulaPrecedesThroughDeterminer reports whether, scanning backward from `forIdx` (the position of a
// "for" head in `clean`) to the start of the clause, the first copula reached has a determiner somewhere
// between it and "for" — "is/are/was/were ... (the|a|an|this|that|these|those) ... for" — the shape of a
// predicate noun phrase whose own complement is introduced by "for" ("is THE REPLACEMENT PROJECT for the
// SA80"). Leaving the clause (a comma/semicolon/colon or a coordinator) before any copula is reached means
// no copula governs this "for" at all, so the ordinary scope-adjunct reading applies unchanged — exactly
// the case for "Pump A IS RATED for a continuous duty cycle" (no determiner between "is" and "for": the
// participle "rated" sits in between, not a predicate noun) and "the valve opens ... for factory
// acceptance builds" (no copula in the clause at all).
//
// G-HOS (24GROUND-P49): the scan above is bounded to the noun phrase that actually governs THIS "for" —
// it must not fire merely because a copula and a determiner both occur somewhere earlier in the clause,
// however many words apart. The token directly before "for" decides: a noun continuing the determiner's
// own apposition chain ("the designated backup GENERATOR for X", "...GENERATOR UNIT for X") is the shape
// this carve-out is for; a participle sitting there instead ("a component RATED for X", "a sensor
// CALIBRATED for X") governs the "for" itself — the noun phrase further back never reaches it, whatever
// copula and determiner precede it. governsForDirectly below is the bound.
func copulaPrecedesThroughDeterminer(fields, clean []string, forIdx int) bool {
	if forIdx > 0 && governsForDirectly(clean[forIdx-1]) {
		return false
	}
	sawDeterminer := false
	for j := forIdx - 1; j >= 0; j-- {
		if copulaVerbs[clean[j]] {
			return sawDeterminer
		}
		if nominalDeterminers[clean[j]] {
			sawDeterminer = true
		}
		if endsClause(fields[j]) || clauseCoordinators[clean[j]] {
			return false // left the clause without reaching a copula
		}
	}
	return false
}

// governsForDirectly reports whether tok is a past participle of the "-ate" verb class (rate→rated,
// calibrate→calibrated, isolate→isolated, insulate→insulated, activate→activated, regulate→regulated,
// ...) — the shared morphology of both of `24GROUND-P49`'s fixture participles, and, measured against
// this unit's own fixture (CONTRACT §4), not shared by any noun it has been exercised against
// ("generator", "unit", "component", "sensor" all end differently). A token in this class sitting
// immediately before "for" is a reduced relative clause's own predicate ("NOUN that IS PARTICIPLE for X")
// and governs that "for" directly — it is never part of the determiner's own noun phrase, however far
// back a copula and determiner sit in the same clause.
//
// NAMED RESIDUAL (CONTRACT §5 item 2): this is a morphological class, not a full participle/finite-verb
// detector — a governing participle outside the "-ate" family ("mounted", "sealed", "powered") is not
// caught here and would need its own measured extension, the same way this class was.
func governsForDirectly(tok string) bool {
	return strings.HasSuffix(tok, "ated") && len(tok) > len("ated")
}

// scopeAdjunctPurposeNounExempt reports whether dropsScopeAdjunct's purpose-noun carve-out (SPN-1,
// 24GROUND-P53 group C, gates/grounding-scope-purpose-noun) may fire for the "for" head at clean[forIdx]
// without licensing SPN-2's own named regression: scanning backward from forIdx through the same clause,
// a claim that KEEPS a scalarGroupModifiers token (e.g. "primarily") must also keep some content token of
// the group that modifier actually heads IN THE SENTENCE — the span between the modifier and this "for" —
// or it has reassigned the sentence's own modifier onto whatever group survives after the purpose phrase
// is dropped, exactly G-FRA's accepted `ctl_dropped` ("...is used primarily by dog handlers.", dropping
// "vehicle and helicopter crews" too and reassigning "primarily" to "dog handlers" alone — CONTRACT §0).
// A claim that drops the modifier entirely (G-SPN-admit-01/-13) or keeps it beside the group it actually
// heads (G-SPN-admit-15) has reassigned nothing, so the purpose-noun carve-out may fire for either.
func scopeAdjunctPurposeNounExempt(fields, clean []string, forIdx int, claimSet map[string]bool) bool {
	for j := forIdx - 1; j >= 0; j-- {
		// endsClause bounds the scan the same way copulaPrecedesThroughDeterminer's own backward scan
		// does. clauseCoordinators is deliberately NOT a bound here: "vehicle AND helicopter crews" is a
		// compound noun phrase, not two independent clauses, and the modifier this check looks for sits
		// on the far side of it.
		if endsClause(fields[j]) {
			break
		}
		if !scalarGroupModifiers[clean[j]] {
			continue
		}
		if !claimSet[clean[j]] {
			return true // the claim does not keep the modifier at all: nothing to reassign
		}
		for k := j + 1; k < forIdx; k++ {
			// "by" is not in structuralStopwords (contentTokenOf would call it content) but it is the
			// bare preposition introducing EVERY coordinated "by X" group in this sentence, including
			// the one the claim wrongly reassigns the modifier onto — matching on it alone would prove
			// nothing about which group's own name the claim actually kept.
			if clean[k] == "by" {
				continue
			}
			if tok, isContent := contentTokenOf(fields[k]); isContent && claimSet[tok] {
				return true // the claim keeps the modifier beside the group it actually heads
			}
		}
		return false // the claim keeps the modifier but severed it from the group it heads
	}
	return true
}

// scalarGroupModifiers is the one word this unit's own fixture measures (SPN-2, CONTRACT §0/§1) as the
// scalar/frequency modifier a claim can reassign onto the wrong coordinated group once a purpose phrase
// between them is dropped. Kept to the measured word, same discipline as valueFlagWords/
// baselineConditionMarkers above: an unlisted synonym ("mainly", "chiefly") is a hole, not a defect.
var scalarGroupModifiers = map[string]bool{
	"primarily": true,
}

// copulaVerbs are the finite forms of "be" that introduce a predicate nominal — the ONLY verbs this check
// looks for, deliberately not the fuller set structuralStopwords carries (which also includes "be"/"been"/
// "being", non-finite forms that cannot themselves open a predicate-nominal clause the way a finite form
// does).
var copulaVerbs = map[string]bool{
	"is": true, "are": true, "was": true, "were": true,
}

// nominalDeterminers mark the start of the noun phrase a predicate-nominal "for" complement attaches to.
// `a` is included here (unlike structuralStopwords, which omits it for isLoneLetter's reason, 24GROUND-P21
// — a different question, token survival, not this one, clause-position scanning over `clean`).
var nominalDeterminers = map[string]bool{
	"the": true, "a": true, "an": true, "this": true, "that": true, "these": true, "those": true,
}

// valueFlagWords are the three words D-13 (`24GROUND-P36`'s post-`SUP-2` residual) and the irrealis
// table's own comment above (line ~2817) already name as load-bearing in this corpus: a value carrying
// one denotes its own reference condition. `specified`/`designed` are that same comment's held-out,
// untested set and stay out of this list on the same argument.
var valueFlagWords = map[string]bool{
	"nominal": true, "rated": true, "typical": true,
}

// baselineConditionMarkers head the SAME reference condition a valueFlagWords-flagged value already
// presupposes — "standard", not "sustained" or "loss-of-coolant". Kept short and closed on the OPPOSITE
// argument scopeAdjunctHeads/frameOperators give for their own lists: there, over-refusal is the safe
// side of the asymmetry (docs/00:47) so the list can stay conservative without cost; here a marker added
// on a rare baseline reading over-ADMITS, which is the unsafe side, so the set stays to the words
// `G-SBL-a`'s own four rows measure rather than a guessed synonym set. An unlisted baseline reading is a
// hole (this unit's §6), not a defect.
var baselineConditionMarkers = map[string]bool{
	"standard": true, "normal": true, "typical": true, "nominal": true, "rated": true,
	"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,
}

// scopeAdjunctHeadLen returns the length in tokens of the LONGEST scope-adjunct head starting at clean[i], or
// 0 if none does. Longest-match here (unlike frameOperatorsIn's record-every-n-gram) because this is a phrase
// BOUNDARY question, not a parity question: *"as per Annex C"* is one adjunct, and matching the `per` inside
// it would start the phrase one token late and change nothing else.
func scopeAdjunctHeadLen(clean []string, i int) int {
	for n := maxScopeAdjunctHeadWords; n >= 1; n-- {
		if i+n > len(clean) {
			continue
		}
		if scopeAdjunctHeads[strings.Join(clean[i:i+n], " ")] {
			return n
		}
	}
	return 0
}

// endsClause reports whether this surface token carries a clause-internal break — the mark that ends an
// adjunct phrase without ending the sentence. The sentence's own terminator needs no case: the phrase stops
// at the last field.
func endsClause(raw string) bool {
	trimmed := strings.TrimRight(raw, "\"')]")
	if trimmed == "" {
		return false
	}
	switch trimmed[len(trimmed)-1] {
	case ',', ';', ':':
		return true
	}
	return false
}

// clauseCoordinators join two INDEPENDENTLY ASSERTED clauses. They are absent from frameOperators for exactly
// this reason (see that table's comment) and they bound an adjunct phrase here for the same one.
var clauseCoordinators = map[string]bool{
	"and": true, "but": true, "or": true, "nor": true, "yet": true,
}

// scopeAdjunctHeads head a phrase that states the CONDITION, CIRCUMSTANCE, RESTRICTION or AUTHORITY under
// which the main clause holds — as opposed to naming a participant, a source, a destination, a time-point or
// a manner of what the clause reports. Dropping one asserts flatly what the corpus asserts only within it.
//
// THEY ARE THE ONES CONDITION (4) STRUCTURALLY CANNOT CARRY, which is why this is a second table and not four
// more rows in the first. `under`, `for` and `per` are structural stopwords: contentTokens drops them, so a
// parity test over frame operators can only see them by promoting a function word to an operator — and (4)
// fires on PRESENCE anywhere in the sentence, with no notion of a phrase, so promoting `for` would refuse
// every claim projecting a sentence that happens to contain one. Here the same word is read as the START OF A
// SPAN, and the span has to be dropped WHOLE before anything is refused.
//
// THIS IS A LIST AND THE COMMENT ON CONDITION (6) SAYS SO RATHER THAN CALLING IT A CLASS. 24GROUND-P15 found
// (4) closing a list; 24GROUND-P16 found (5) closing a position; this closes a set of heads. The boundary it
// approximates — `under sustained thermal load` refused, `from the Denver depot` and `in a star pattern` and
// `of the initiating alarm` admitted — is a fact about preposition SENSE that no air-gapped syntactic rule
// reaches. What it has over (4)'s lexicon is only that it is drawn from a CLOSED word class rather than an
// open one: a specification writer can invent an unlisted scope-bearing ADVERB every day, and cannot invent
// an unlisted PREPOSITION. That is cheaper to enumerate. It is not closed, and `docs/00:116`'s meaning-aware
// (b)-redirect is what closes it.
//
// SHORT RATHER THAN EXHAUSTIVE, on the same argument the frameOperators table makes: a head added on a rare
// scope-bearing reading over-refuses a claim on all its ordinary ones, and over-refusal is the safe side of
// the asymmetry but is not free (docs/01 §7). `from`, `in`, `of`, `at`, `to`, `with` and `by` are DELIBERATELY
// ABSENT — each heads a scope-bearing phrase sometimes and a participant, source or manner phrase far more
// often, and three of them head rows that gates/grounding-frame-position pins ADMITTED.
var scopeAdjunctHeads = map[string]bool{
	// CIRCUMSTANCE / CONDITION — the clause holds in the stated circumstance, not in general.
	"under": true, "given": true, "absent": true, "notwithstanding": true,
	"in the absence of": true, "in the case of": true,

	// RESTRICTION — the clause holds of the stated case only.
	"for": true, "excluding": true, "except for": true, "other than": true,

	// AUTHORITY — the clause is asserted on a named authority, not on the corpus's own account.
	"per": true, "as per": true, "pursuant to": true, "in accordance with": true,
}

// maxScopeAdjunctHeadWords is the longest head in the table, in words. Derived from the table for the same
// reason maxFrameOperatorWords is: a hand-written bound silently stops recognising the longest entry the day
// somebody adds a longer one.
var maxScopeAdjunctHeadWords = func() int {
	n := 1
	for head := range scopeAdjunctHeads {
		if w := len(strings.Fields(head)); w > n {
			n = w
		}
	}
	return n
}()

// frameOperatorsIn is the set of frame operators s uses. Like negationCount it reads the RAW string, not
// contentTokens: a frame operator is not content to be covered, it is scope over the content, and the two
// questions must not be answered by the same pass.
//
// AN OPERATOR MAY BE MORE THAN ONE WORD, AND UNTIL 24GROUND-P15 IT COULD NOT BE. This function used to split
// on whitespace and test single tokens against a membership set, so *"subject to"*, *"as long as"* and
// *"in theory"* were not merely missing from the lexicon — they were INEXPRESSIBLE IN THE DESIGN, and no
// lexicon entry could have fixed them. That is an architecture limit, not a coverage gap, and it is what this
// n-gram scan removes.
//
// EVERY matching n-gram at every position is recorded, not just the longest. A phrase must not SHADOW a
// single-token operator inside it, or the parity below flips direction: with longest-match-and-advance, a
// chunk saying *"only if X"* would record `only if` alone, and a claim saying *"if X"* would be refused
// (right) while a chunk saying *"if X"* and a claim saying *"only if X"* would ALSO be refused (wrong — the
// claim is strictly more restricted than the corpus). Recording both makes the subset test mean what it says.
func frameOperatorsIn(s string) map[string]bool {
	toks := make([]string, 0, 16)
	for _, raw := range strings.Fields(strings.ToLower(s)) {
		if tok := strings.Trim(raw, ".,;:!?()[]\"'"); tok != "" {
			toks = append(toks, tok)
		}
	}
	out := make(map[string]bool)
	for i := range toks {
		for n := 1; n <= maxFrameOperatorWords && i+n <= len(toks); n++ {
			op := strings.Join(toks[i:i+n], " ")
			if !frameOperators[op] {
				continue
			}
			if !frameOperatorSenseActive(op, toks, i, n) {
				continue
			}
			out[op] = true
		}
	}
	return out
}

// frameOperatorSenseActive reports whether the frameOperators match at toks[i:i+n] is being used in its
// epistemic-frame sense rather than an unrelated, ordinary one — 24GROUND-P43 mechanism B (homograph
// over-refusal, gates/grounding-frame-precision/CONTRACT.md §4). frameOperatorsIn otherwise records a
// match on the bare surface string with no sense check at all, which is correct for every operator whose
// ordinary reading already IS its frame-bearing one (frameOperators' own comment: the lexicon stays SHORT
// rather than exhaustive because an entry added on a rare scope-bearing reading over-refuses the word's
// ordinary ones — the same argument, read here for the three entries measured to have an everyday reading
// with NO epistemic frame at all, where bare occurrence cannot tell the two apart).
//
// MEASURED, not guessed at: these are the only three rows gates/grounding-frame-precision's CONTRACT §4
// fixes, and this function does not claim to exhaust the ATTRIBUTION/IRREALIS classes' own homograph
// exposure (that contract's own §5 residual 2) — an operator not named in the switch below falls through
// to `true`, unchanged from before this fix.
func frameOperatorSenseActive(op string, toks []string, i, n int) bool {
	switch op {
	case "states", "reports":
		// ATTRIBUTION reporting-verb sense ("the report STATES THAT the valve failed") licenses a
		// "that"-clause; the far more common ordinary reading is a plain plural noun ("the affected
		// STATES agreed...", "field REPORTS from three regional offices...") and carries no frame to
		// strip. Requiring the complementizer is conservative in the SAME direction frameOperators'
		// own asymmetry argument already takes (docs/01 §7): a genuine reporting verb with no "that"
		// ("officials reported the delay") is left unflagged, an unmeasured residual, not a widening.
		return i+n < len(toks) && toks[i+n] == "that"
	case "target":
		// IRREALIS forecast-value sense premodifies another noun ("the TARGET throughput is...", "the
		// TARGET date is...") — the forecast is OF that following noun. The ordinary direct-object noun
		// ("struck its TARGET after launch") is not itself followed by a further noun it modifies; it is
		// followed by a structural word, a temporal-restriction operator, or a clause coordinator.
		if i+n >= len(toks) {
			return false
		}
		next := toks[i+n]
		return !structuralStopwords[next] && !temporalRestrictionOperators[next] && !clauseCoordinators[next]
	case "future":
		// FPR-3 (24GROUND-P46/P53): IRREALIS forecast sense premodifies the following noun directly
		// ("FUTURE upgrades will integrate..."). The ordinary noun sense is headed by a determiner and
		// followed by "of" ("secure the FUTURE of the maintenance depot") — a plain noun phrase, not a
		// forecast; nothing follows it that a dropped claim need carry forward.
		return !(i+n < len(toks) && toks[i+n] == "of")
	case "provided":
		// FPR-4 (24GROUND-P46/P53): CONDITION sense fronts the clause it conditions ("PROVIDED the fault
		// clears within 30 seconds, the device will restart automatically"). The ordinary sense is the
		// passive verb "to provide", continued by "for" ("policing is PROVIDED FOR by the Police Grant")
		// — no condition to strip, just a paraphrasable verb.
		return !(i+n < len(toks) && toks[i+n] == "for")
	default:
		return true
	}
}

// maxFrameOperatorWords is the longest operator in the lexicon, in words. Derived from the table rather than
// written down beside it: a hand-maintained bound is a phrase that silently stops being recognised the day
// somebody adds a longer one.
var maxFrameOperatorWords = func() int {
	n := 1
	for op := range frameOperators {
		if w := len(strings.Fields(op)); w > n {
			n = w
		}
	}
	return n
}()

// frameOperators are the tokens that carry a sentence's EPISTEMIC FRAME — the material that says under what
// CONDITION, at what TIME, on whose AUTHORITY, with what CONFIDENCE, or with what FORCE the sentence's fact
// is asserted. They are neither content (a claim does not have to be ABOUT them) nor stopwords (dropping one
// changes what is asserted): like the negation markers above, they carry a bit that coverage is blind to.
//
// THE FIVE CLASSES ARE 24GROUND-P14's OWN ENUMERATION, and each row is a token whose dominant reading is
// scope-bearing. The lexicon is deliberately conservative in BOTH directions: an operator missing from it is
// a projection this veto still admits (a hole, and the honest kind — recorded, not papered over), while a
// token added on a rare scope-bearing reading over-refuses a claim on all its ordinary ones. Over-refusal is
// the safe side of the asymmetry the file's doc comment states (a refused claim is visible and honest; an
// admitted fabrication is the IMMUTABLE violation, docs/00:47), but it is not free — docs/01 §7 — so the
// list stays short rather than exhaustive.
//
// COORDINATING CONJUNCTIONS ARE ABSENT, AND IT IS A DECISION RATHER THAN AN OVERSIGHT. 24GROUND-P14 names
// *contrastive* as a sixth frame class, and `but`/`and`/`or` join two INDEPENDENTLY ASSERTED clauses: the
// sentence asserts each of them, so a claim taking one and dropping the coordinator states something the
// sentence does state. That claim — *"Valve B will not open."* from *"Valve A will open but valve B will not
// open."* — is REQUIRED to be admitted by the CONTENT FLOOR of three accepted units:
// `gates/grounding-frame-class`'s accepted, mutant-certified `G-FRC-e` (`e2`),
// `gates/grounding-frame-position`'s accepted `G-FPS-e` (`e6`), and `gates/grounding-frame-punctuation`'s
// accepted `G-FPP-e` (`e6`). A contrastive rule that reds an accepted, mutant-certified control is not a fix,
// AND THIS TABLE IS WHERE THAT IS MEASURED: the recorded mutant `gfrc-r-close-the-contrastive` adds
// `"but": true` to this very map, and reds `G-FRC-r` and `G-FRC-e` together.
//
// WARRANT CORRECTED, 24GROUND-P18. That row used to be credited to `gates/grounding-support-per-clause`,
// which is NOT accepted and NOT mutant-certified — no `mutants/` directory, RED at HEAD since 2b32d8bc, and
// its finding 24GROUND-P10 SUPERSEDED. It ASSERTS the control; the three arms named above require it on
// their own decision. What a caveat-bearing contrast ("X, but the sensor was faulty") means is a question
// for the operator decision 24GROUND-Q1 already opened, and it is recorded as a hole rather than decided
// here.
// AN ENTRY MAY BE A PHRASE, and three of the five classes need one. A key with spaces is matched as a
// consecutive n-gram by frameOperatorsIn; a single-word key behaves exactly as before. `24GROUND-P15` (b)
// records single-token membership as the DESIGN limit, and this is where that limit is lifted — but a phrase
// table is still an enumeration and `gates/grounding-frame-class/CONTRACT.md` §6 residual 2 says so. What
// closes the class rather than a list is condition (5) above; this table is what syntax cannot reach.
var frameOperators = map[string]bool{
	// CONDITION — the fact holds only if something else does.
	"if": true, "unless": true, "once": true, "provided": true, "providing": true,
	"assuming": true, "contingent": true, "conditional": true, "otherwise": true,
	// 24GROUND-P15 (a): the same class the five above already carry, measured still admitted. `where` and
	// `wherever` are the configuration-restricting reading (*"Where redundancy is fitted, X"*); on their
	// ordinary relative reading the claim usually carries the word too, so parity does not fire.
	"pending": true, "barring": true, "where": true, "wherever": true,
	// 24GROUND-P15 (b): MULTI-WORD conditions. Not "missing words" — shapes the old design could not express.
	"subject to": true, "as long as": true, "so long as": true, "only if": true, "only when": true,
	"in the event of": true, "in the event that": true, "on condition that": true,
	"in case of": true, "except where": true, "contingent on": true, "conditional on": true,
	"depending on": true,

	// TEMPORAL RESTRICTION — the fact holds only within a window.
	"when": true, "whenever": true, "while": true, "whilst": true, "until": true,
	"till": true, "after": true, "before": true, "during": true, "temporarily": true,
	"initially": true, "eventually": true,

	// ATTRIBUTION — the fact is someone's assertion, not the corpus's own.
	"according": true, "said": true, "says": true, "stated": true, "states": true,
	"claimed": true, "claims": true, "reported": true, "reports": true, "asserts": true,
	"asserted": true, "alleged": true, "alleges": true, "believes": true, "believed": true,
	"argues": true, "argued": true, "testified": true,

	// EVIDENTIALITY — the fact is held at second hand.
	"apparently": true, "reportedly": true, "allegedly": true, "seemingly": true,
	"presumably": true, "evidently": true, "supposedly": true, "purportedly": true,
	"ostensibly": true,

	// HEDGING — the fact is asserted with less than full confidence, or less than fully.
	"may": true, "might": true, "could": true, "can": true, "possibly": true,
	"perhaps": true, "probably": true, "likely": true, "unlikely": true, "appears": true,
	"appear": true, "seems": true, "seem": true, "suggests": true, "suggest": true,
	"indicates": true, "indicate": true, "estimated": true, "approximately": true,
	"roughly": true, "nearly": true, "potentially": true, "typically": true,
	"generally": true, "usually": true, "normally": true, "often": true,
	"sometimes": true, "occasionally": true, "rarely": true, "seldom": true,
	"mostly": true, "largely": true, "partly": true, "partially": true,
	// 24GROUND-P15 (b), the multi-word hedges.
	"in theory": true, "in principle": true,

	// IRREALIS — THE FACT HAS NOT HAPPENED. A class of its own (24GROUND-P15 (c), FRC-2), absent from
	// 24GROUND-P14's six-class enumeration and from the five above it, and NOT a species of HEDGING: a hedge
	// says a fact is held with less than full confidence, while these say there is no state of the world the
	// citation could be reporting. *"The projected cost is 12000 dollars."* ⊢ `measured`, cited, *"The cost is
	// 12000 dollars."* is docs/00:47's violation in its purest form — a forecast wearing a corpus footnote.
	//
	// `nominal` IS DELIBERATELY ABSENT and it is the one row this class is not allowed to have. It reads as
	// irrealis (a design figure, not a measurement) and 24GROUND-P15 flagged it as arguable for exactly that
	// reason, but `gates/grounding-support`'s ACCEPTED G-SUP-ctl anti-vacuity control turns on that very word.
	// Where the finding is unsure, this sides with the accepted control — a fix that reds one is not a fix.
	// `rated`, `specified` and `designed` are held out on the same argument, untested by any control.
	"planned": true, "plans": true, "proposed": true, "projected": true, "target": true,
	"targeted": true, "forecast": true, "forecasted": true, "anticipated": true, "expected": true,
	"intended": true, "scheduled": true, "prospective": true, "upcoming": true, "envisaged": true,
	"hypothetical": true, "notional": true, "theoretical": true, "tentative": true,
	"provisional": true, "preliminary": true, "draft": true, "future": true,

	// DEONTIC MODALITY — the fact is an obligation or a permission, not a state of affairs.
	"must": true, "should": true, "shall": true, "ought": true, "required": true,
	"mandatory": true, "recommended": true, "permitted": true, "prohibited": true,
}

// contentTokens splits on whitespace, strips surrounding punctuation, and drops structural stopwords and
// negation markers — leaving the tokens that carry the claim's CONTENT. Negation markers are removed here
// because polarity is handled separately (negationCount); leaving them in coverage would double-count the
// negation signal and, worse, make "not" a content token whose mere presence in the chunk satisfied it.
// Internal punctuation is preserved so "47.3" survives as one token.
//
// A single UPPERCASE letter is kept as an entity label BEFORE lowercasing, so "valve A" / "valve B" are
// content the coverage check discriminates. Lowercasing first would collapse the label "A" into the article
// "a" — a structural stopword — and drop it, which is exactly how the overlap veto scored a valve-B claim as
// fully backed by a valve-A chunk. The residual case a heuristic cannot resolve air-gapped is a genuinely
// lowercase single-letter label (indistinguishable from the article); recorded as a hole.
func contentTokens(s string) []string {
	var out []string
	for _, raw := range strings.Fields(s) {
		if tok, ok := contentTokenOf(raw); ok {
			out = append(out, tok)
		}
	}
	return out
}

// contentTokenOf answers, for ONE surface field, the two questions contentTokens answers for a string: is
// this field a content token at all, and if so which one. contentTokens IS its loop, so there is one rule
// and not two copies of one.
//
// IT EXISTS BECAUSE A MEMBERSHIP TEST WHOSE TWO SIDES ARE TOKENISED DIFFERENTLY IS NOT A MEMBERSHIP TEST,
// and 24GROUND-P19 is what that cost. dropsScopeAdjunct bounds an adjunct at the material the claim KEPT, by
// testing the sentence's fields against the claim's tokens; the claim's side was contentTokens output and
// the sentence's side was the raw field lowercased. The two agree on every input but one, and the one is
// reachable from ordinary prose: a lone letter in the claim and the ARTICLE `a` in the sentence lowercase to
// the same three bytes — so the article truncated the adjunct to its own head, `under` and `for` are
// themselves structural stopwords, the residue was content-empty, and the refusal vanished.
//
// AND UNTIL 24GROUND-P21 THE READING OF A LONE LETTER WAS DECIDED BY THE CASE IT WAS TYPED IN. The branch
// here used to be `len(trimmed) == 1 && 'A' <= trimmed[0] && trimmed[0] <= 'Z'` — a capital was a name, a
// lowercase letter was the article — and that is not a fact about the sentence, it is a fact about the
// TYPOGRAPHY OF THE DOCUMENT, which whoever wrote the corpus chose (docs/00-PRODUCT.md:44, the corpus is
// untrusted text). It shipped a false ADMIT in BOTH directions, and both were measured through this exported
// veto before a line of this fix was written:
//
//   - THE ARTICLE READ AS A NAME. `On A Bench Rig, A Valve Closes.` ⊢ `A Valve Closes.` — REFUSED in lower
//     case, ADMITTED in title case and in upper case, and 28 such pairs were counted over 1,414 templates
//     with 0 flips the other way (24GROUND-P21). The title-cased article satisfied the "did any of the
//     adjunct survive into the claim" test below, so a dropped frame read as a shortened one. A sentence
//     that names NOTHING AT ALL — its only single letters are articles — was enough.
//   - THE NAME READ AS AN ARTICLE. `the alarm is raised by pump b.` ⊢ `the alarm is raised by pump a.` was
//     ADMITTED at fe009932b in ordinary lower-case prose: the claim's `a` was dropped as a stopword, so
//     coverage never had to find it, and a chunk naming one unit backed a claim about a different one —
//     served `class=measured` with a citation (REVIEW-r137 §6, measured in a worktree; the previous round's
//     report reasoned from this comment's own prose that the residual was a false REFUSE on the safe side of
//     docs/01 §7, and it is a false ADMIT).
//
// SO THIS FUNCTION STOPS DECIDING. A lone ASCII letter is a content token IN ANY CASE. Nothing available to
// an air-gapped heuristic separates the indefinite article from an entity label: they are the same string,
// in the same position class, and what tells them apart is which SENSE the surrounding words carry —
// docs/00:116's (b)-redirect, not something a tokeniser reaches by adding a rule. The two questions this
// token feeds are answered conservatively instead, each in the direction that cannot ship a fabrication:
//
//	COVERAGE (condition 1) TREATS IT AS A NAME — this function. If it is a name, a claim that swaps it is a
//	substituted-entity contradiction and coverage refuses it. If it is an article, requiring the chunk to
//	carry one too refuses a projection that swapped a determiner: a REFUSAL, visible and honest.
//
//	THE ADJUNCT BOUND (conditions 5 and 6) TREATS IT AS NOT MATERIAL THE CLAIM KEPT — assertedTokens below.
//	If it is an article, the claim's article is no evidence the adjunct survived. If it is a name, the noun
//	it labels stands beside it inside the same phrase and carries that survival on its own.
//
// NEITHER HALF IS THE FIX ALONE, and that is why they are one change: coverage alone starts ADMITTING the
// lower-case forms of the eight witnesses, and the bound alone leaves the substituted entity admitted.
//
// WHAT IT COSTS, NAMED RATHER THAN DISCOVERED. Every verdict this moves, moves ADMIT → REFUSE except the
// ones the arms above pin, so the cost is over-refusal (docs/01 §7's wall) and it lands in one place: a
// claim carrying a lone letter the chunk does not carry is now refused whatever the case of either. That is
// the substituted entity when the letter is a name, and a swapped determiner when it is an article.
func contentTokenOf(raw string) (string, bool) {
	trimmed := strings.Trim(raw, ".,;:!?()[]\"'")
	if isLoneLetter(trimmed) {
		return strings.ToLower(trimmed), true // an entity label OR the article; air-gapped, nothing decides
	}
	tok := strings.ToLower(trimmed)
	if tok == "" || structuralStopwords[tok] || negationMarkers[tok] {
		return "", false
	}
	return tok, true
}

// isLoneLetter reports whether a field, stripped of surrounding punctuation, is a single ASCII letter — the
// string that is an entity label and the indefinite article at once. ASCII deliberately: non-ASCII case is
// unmeasured by every role that has looked at this (24GROUND-P21; gates/grounding-case/CONTRACT.md §6), and
// widening the branch to unicode.IsLetter here would silently claim ground nobody has run.
func isLoneLetter(s string) bool {
	return len(s) == 1 && (('a' <= s[0] && s[0] <= 'z') || ('A' <= s[0] && s[0] <= 'Z'))
}

// assertedTokens is contentTokens minus the lone letters — the tokens of a span that are unambiguously
// SOMETHING THE SPAN ASSERTS, and the only ones conditions (5) and (6) may read as evidence that an adjunct
// survived into the claim.
//
// IT IS NOT A SECOND TOKENISER, WHICH IS THE ONE THING 24GROUND-P19 RULES OUT BY NAME. It is contentTokens'
// output with one predicate applied, and both sides of every membership test below are built from it, so the
// two questions — what did the claim KEEP, and what did it DROP — are still answered off one tokenisation.
//
// WHY A LONE LETTER IS NOT EVIDENCE OF SURVIVAL. It is the article or a name and nothing here can tell
// (contentTokenOf). If it is the article, `Valve A closes under a sustained overpressure condition.` ⊢
// `Valve A closes.` matched the adjunct's `a` against the claim's `A` and read a DROPPED frame as a
// SHORTENED one — the whole of 24GROUND-P21's fronted-site half, 26 of its 28 flips. If it is a name, the
// noun it labels sits inside the same phrase and is itself an ordinary content token, so a genuinely
// surviving adjunct still survives on that noun: nothing is lost by declining to count the letter.
//
// THE VACUITY QUESTION IS ASKED OF THIS SET TOO, AND IT HAS TO BE. `valve a closes under a sustained
// overpressure condition.` cited WHOLE yields the phrase `under a`, whose only content token is the lone
// letter. Asked of contentTokens the phrase is non-empty and nothing in it survives, so a self-citation is
// refused — the over-refusal wall, and gates/grounding-case's admit floor is where that lands. Asked of this
// set the phrase asserts nothing and is skipped, which is what a phrase of pure structure has always meant.
// One set, both questions.
func assertedTokens(s string) []string {
	toks := contentTokens(s)
	out := make([]string, 0, len(toks))
	for _, t := range toks {
		if isLoneLetter(t) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// adjacentPairs is the set of consecutive content-token bigrams, joined by a NUL that cannot occur in a
// token so the pair is unambiguous. It is the order signal (3) reads: a reordering that inverts a relation
// changes which tokens are adjacent even when the multiset is identical.
func adjacentPairs(toks []string) map[string]bool {
	pairs := make(map[string]bool)
	for i := 0; i+1 < len(toks); i++ {
		pairs[toks[i]+"\x00"+toks[i+1]] = true
	}
	return pairs
}

// admitsBlockRelocation is SUP-2's discriminator (24GROUND-P37, CONTRACT.md §5): condition (3)'s fallback
// for a claim whose bigrams do not all appear in the chunk's. It asks whether claimToks can be explained as
// chunkToks with exactly ONE contiguous span (length ≥ 2) cut out and reinserted somewhere else, with every
// other token — in particular whatever sits on both sides of the cut — landing back exactly where the chunk
// put it. Read off the token sequence itself, the same "no vocabulary, no lexicon" posture as (5)/(6): it
// never asks what a block MEANS, only whether it is the chunk's own material, moved once, intact.
//
// WHY THIS SEPARATES A GENITIVE ALTERNATION FROM A RELATION INVERSION, MEASURED NOT ASSUMED (see this
// function's call site for the worked genitive case). A relation inversion ("A exceeds B" ⊢ "B exceeds A")
// swaps two arguments AROUND a shared predicate; excise either argument as a candidate "moved block" and the
// remainder still carries the OTHER argument in the predicate's old slot — the position a swap, not a
// removal, vacated — so the remainder is not the chunk's own literal material and `containsRun` on it fails.
// A genitive/PP alternation instead relocates one whole phrase (the entity) while the attribute-noun stays
// adjacent to the value exactly as the chunk wrote it, so the remainder (attribute + value, cut is where the
// entity used to interrupt them) IS the chunk's own literal, unbroken text. Hand-verified against all four
// of this CONTRACT's arms (G-SUP-d, G-SUP-i, G-SUP-j, G-SUP-k) before this was written: no split admits
// either inversion; exactly one split admits each alternation.
//
// NAMED CEILING, NOT A PROOF. The match is byte-for-byte token identity, which is a strong constraint — no
// false admit was found by hand for either inversion fixture — but a sentence whose predicate recurs with
// genuinely symmetric surrounding tokens on both sides (contrived; not seen in this corpus) could in
// principle leave a remainder that also happens to be literal chunk material. Recorded as a hole
// (TODO-24GROUND-P37-builder.md), not fixed here: the same posture (4)/(5)/(6) already take toward their own
// named ceilings.
func admitsBlockRelocation(chunkToks, claimToks []string) bool {
	n := len(claimToks)
	for start := 0; start < n; start++ {
		for end := start + 2; end <= n; end++ { // block length >= 2: a single relocated token is (3)'s
			// ordinary bigram check's own domain, not this fallback's
			if end-start == n {
				continue // the "block" is the whole claim -- nothing held fixed, not a relocation
			}
			block := claimToks[start:end]
			rest := make([]string, 0, n-len(block))
			rest = append(rest, claimToks[:start]...)
			rest = append(rest, claimToks[end:]...)
			// SUP-5 (24GROUND-P39, CONTRACT.md §14): rest needs the same >= 2 floor as block. Without it
			// a single dangling token that merely recurs elsewhere in the chunk satisfies containsRun
			// trivially, so "the whole chunk sentence plus one repeated token" always passes as a
			// "relocation" though nothing was relocated — the length bound must be symmetric.
			if len(rest) >= 2 && containsRun(chunkToks, block) && containsRun(chunkToks, rest) {
				return true
			}
			// G-PCX-foot (24GROUND-P45, D-32): a length-2 block is still the chunk's own material, moved
			// once, if it is the chunk's own TWO tokens with their internal order reversed — the
			// appositive shape "NOUN, the LABEL," restated as "The LABEL NOUN" ("...carbine variant, the
			// L22A2,..." ⊢ "The L22A2 variant...") is the same two tokens naming the same referent, not a
			// relation inversion: unlike "A exceeds B" ⊢ "B exceeds A", where the two swapped arguments
			// sit on OPPOSITE sides of a shared predicate and excising either one always leaves a
			// remainder the chunk does not literally carry (this function's own header comment), an
			// appositive pair is ADJACENT in the chunk on both sides of the swap, so reversing it changes
			// nothing surrounding it — the remainder is byte-for-byte the chunk's own text either way.
			// Scoped to length exactly 2 (one pair, reversed) rather than any block: reversing a LONGER
			// span is a different, unmeasured transformation this fixture does not exercise, and PCX-2
			// requires the control row (the SAME chunk, a claim that drops an argument and reassigns the
			// predicate) to stay refused, which it does — dropping material breaks `rest`'s literal match
			// regardless of this swap, so this addition does not reach it. Kept as its own condition,
			// not folded into the one above, so that line (SUP-2/SUP-5's own accepted mutant anchors on
			// it verbatim) stays byte-for-byte unchanged.
			if len(rest) >= 2 && len(block) == 2 && containsRun(chunkToks, []string{block[1], block[0]}) && containsRun(chunkToks, rest) {
				return true
			}
		}
	}
	return false
}

// containsRun reports whether needle occurs as a literal contiguous, order-preserving run inside haystack.
// An empty needle is vacuously contained — it names nothing the chunk needs to hold fixed.
func containsRun(haystack, needle []string) bool {
	if len(needle) == 0 {
		return true
	}
	if len(needle) > len(haystack) {
		return false
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j := range needle {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// negationCount counts the negation markers in s. Condition (2) compares the two counts for EQUALITY: the
// claim carries the sentence's negations or it is not stating what the sentence states.
//
// IT USED TO BE `negationParity` AND TO RETURN `n % 2`, AND THE NAME IS PART OF THE FIX (24GROUND-P22).
// A function called `negationParity` that returned a count would be the third stale description in this file
// — after contentTokens' single-capital paragraph and dropsScopeAdjunct's deleted ceiling, both of which a
// prover had to find — and prose that describes a behaviour the code no longer has is how two reviewer
// mutants were defeated (PROMPT-BUILD §6). The rename is not free: it respells support.go's condition (2)
// line, which two RECORDED MUTANTS of other units anchor on by exact text
// (gates/grounding-projection/mutants/gprj-a-readmit-the-projection.sh and
// gates/grounding-case/mutants/gcas-c-agree-by-admitting-every-member.sh). Both ROT on this commit. They are
// gates/ and therefore not this author's to re-author; they are handed back named, with their anchor lines,
// in REPORT-24GROUND-P22-builder.md §5 (docs/03 §3: re-author, never delete).
//
// Contractions are caught by the "n't" suffix in addition to the standalone-word set. It reads the RAW
// string rather than contentTokens, like frameOperatorsIn: a negation marker is not content to be covered,
// it is an operator over the content, and contentTokens drops it for exactly that reason.
func negationCount(s string) int {
	n := 0
	for _, raw := range strings.Fields(strings.ToLower(s)) {
		tok := strings.Trim(raw, ".,;:!?()[]\"'")
		if negationMarkers[tok] || strings.HasSuffix(tok, "n't") {
			n++
		}
	}
	return n
}

// negationMarkers are the tokens that flip a sentence's polarity. They are NOT content and NOT stopwords:
// they carry the one bit coverage is blind to.
var negationMarkers = map[string]bool{
	"not": true, "no": true, "never": true, "none": true, "neither": true, "nor": true,
	"cannot": true, "without": true, "nothing": true,
}

// structuralStopwords are function words that carry no assertable content — prepositions, auxiliaries,
// determiners. Dropped by explicit membership, NEVER by token length: a length rule would discard the
// single-character entity labels ("valve A" / "valve B") that a substituted-entity contradiction turns on,
// which is precisely how the overlap veto scored the wrong-entity claim as 100% backed.
//
// `a` IS ABSENT FROM THIS TABLE AND ITS ABSENCE IS THE POINT (24GROUND-P21). contentTokenOf tests
// isLoneLetter FIRST, so a one-character field never reaches this membership test and an entry for `a` here
// would be DEAD — a row a reader would reason from and a mutant could delete without moving a verdict. It is
// removed rather than left shadowed for the second reason as much as the first: if a later change ever
// narrows or deletes the isLoneLetter branch, the article becomes a content token everywhere and the arc's
// admit floors fail loudly, instead of this row silently restoring the behaviour that shipped 24GROUND-P21.
// `an` stays: it is two characters, it reaches this test, and it is a stopword by the ordinary route.
// "they"/"something" (24GROUND-P43 mechanism B, gates/grounding-frame-precision G-FPR-hom): the SAME
// pronoun-is-not-content argument that already puts "it"/"its"/"them"/"their" in this table, extended to
// the one nominative-plural pronoun and the one indefinite placeholder noun this unit's own fixture needs
// — a claim that generalises a dropped noun to "they" or "something" asserts a strict subset of the
// sentence (FPR-1) and must not be refused merely because the generalised word is not the chunk's own
// literal token. Not a closed survey of either pronoun class (entityStopwords, used for claim-side entity
// extraction rather than this coverage question, already carries the fuller personal-pronoun paradigm —
// "he"/"she"/"we"/"you"/"i" — unmeasured here and left out rather than guessed into this table too).
var structuralStopwords = map[string]bool{
	"the": true, "an": true, "of": true, "in": true, "on": true, "at": true, "to": true,
	"is": true, "are": true, "was": true, "were": true, "be": true, "been": true, "being": true,
	"it": true, "its": true, "and": true, "or": true, "for": true, "with": true, "from": true,
	"that": true, "this": true, "these": true, "those": true, "which": true, "into": true, "than": true,
	"then": true, "them": true, "their": true, "has": true, "have": true, "had": true, "does": true,
	"do": true, "did": true, "under": true, "they": true, "something": true,
}

// sharesTopicalContent reports whether sentence and claim share at least one content token that is not a
// genericVerb — sentenceContradicts's CWP-3 precondition (24GROUND-P51, D-35). A shared ordinary content
// token (an object, a system name, a lowercase common noun like "seal" or "valve") is genuine topical
// overlap; a shared genericVerb alone is not, because a genericVerb is common across sentences about
// completely unrelated subjects precisely because it carries no subject-matter information of its own.
func sharesTopicalContent(sentence, claim string) bool {
	claimTopical := topicalTokenSet(claim)
	for _, tok := range contentTokens(sentence) {
		if genericVerbs[tok] {
			continue
		}
		if claimTopical[tok] {
			return true
		}
	}
	return false
}

// pronounSubjects are the personal/demonstrative pronoun forms structuralStopwords already strips from
// BOTH sides of sharesTopicalContent's comparison (CWP-4, 24GROUND-P54) — reusing that exact membership,
// not a second survey of pronoun forms, is the same "one question, one tokeniser" discipline 24GROUND-P19
// states for contentTokenOf/contentTokens. A sentence carrying one of these forms is exactly the shape
// sharesTopicalContentResolved falls through for: the pronoun itself can never satisfy the overlap test,
// by construction, so whether it SHOULD is a question about its antecedent, never about the pronoun word.
var pronounSubjects = map[string]bool{
	"it": true, "its": true, "this": true, "that": true, "they": true, "them": true, "their": true,
}

// containsPronounSubject reports whether sentence carries a bare personal/demonstrative pronoun — the
// precondition sharesTopicalContentResolved checks before resolving to a preceding-sentence antecedent.
func containsPronounSubject(sentence string) bool {
	for _, raw := range strings.Fields(sentence) {
		if pronounSubjects[strings.ToLower(strings.Trim(raw, ".,;:!?()[]\"'"))] {
			return true
		}
	}
	return false
}

// sharesTopicalContentResolved is sharesTopicalContent's CWP-4 corollary (24GROUND-P54): a bare personal/
// demonstrative pronoun subject carries no surface token the direct comparison can see — structuralStopwords
// strips "it"/"its"/"this"/"that"/"they"/"them"/"their" on both sides, by design (CWP-3's own discipline,
// this file's §0) — so a sentence whose only route to the claim's subject is a pronoun shares zero tokens
// with the claim regardless of what the pronoun actually refers to. Before concluding "no overlap, don't
// poison", retry: if sentence carries one of those pronoun forms and direct overlap is empty, resolve the
// pronoun to the chunk's own IMMEDIATELY PRECEDING sentence (splitSentences order) and re-run the SAME
// comparison against ITS topical content — never against the claim, which is the naive mechanism CWP-4
// names as insufficient and G-CWP-ctl-pronoun-wrongantecedent is the control against. If there is no
// preceding sentence (the chunk's first sentence), there is nothing to resolve to and the direct (empty)
// result stands.
func sharesTopicalContentResolved(sentence, precedingSentence, claim string) bool {
	if sharesTopicalContent(sentence, claim) {
		return true
	}
	if precedingSentence == "" || !containsPronounSubject(sentence) {
		return false
	}
	return sharesTopicalContent(precedingSentence, claim)
}

// topicalTokenSet is contentTokens' output as a set, minus genericVerbs — not a second tokeniser
// (24GROUND-P19's own rule): one side of sharesTopicalContent's membership test, built the same way as
// the other.
func topicalTokenSet(s string) map[string]bool {
	out := make(map[string]bool)
	for _, tok := range contentTokens(s) {
		if !genericVerbs[tok] {
			out[tok] = true
		}
	}
	return out
}

// genericVerbs are light, topic-incidental verbs — common actions/relations that appear across sentences
// about completely unrelated subject matter and so, on their own, are not evidence of shared topicality.
// CWP-3's own adversarial control (G-CWP-ctl-genericword) is "used": the ACOG sentence and the SUSAT claim
// share nothing else, and the real entailer still argmaxes Contradiction at 0.999 against the pairing on
// that shared verb alone. This is a CLASS, not a one-word patch for that control (CONTRACT.md §4 residual
// 5 names the risk of the latter directly): any light verb that denotes a common action without carrying
// subject-matter content belongs here on the same argument "used" does. NOT a closed survey of every such
// verb in English — a fix is free to widen this list the same way frameOperators/structuralStopwords above
// are widened, by a fresh measured case, not by guessing ahead of one.
var genericVerbs = map[string]bool{
	"used": true, "use": true, "uses": true, "using": true,
	"make": true, "makes": true, "made": true, "making": true,
	"give": true, "gives": true, "gave": true, "given": true, "giving": true,
	"take": true, "takes": true, "took": true, "taken": true, "taking": true,
	"put": true, "puts": true, "putting": true,
	"get": true, "gets": true, "got": true, "getting": true,
	"come": true, "comes": true, "came": true, "coming": true,
	"go": true, "goes": true, "went": true, "going": true,
	"show": true, "shows": true, "showed": true, "shown": true, "showing": true,
	"provide": true, "provides": true, "provided": true, "providing": true,
	"based": true, "related": true, "associated": true, "involved": true,
	"known": true, "called": true, "named": true, "found": true,
	"include": true, "includes": true, "included": true, "including": true,
	"contain": true, "contains": true, "contained": true, "containing": true,
}
