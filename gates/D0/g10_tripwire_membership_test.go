//go:build gate

// G0.10 — the tripwire index is checked for MEMBERSHIP, not only for honesty.
//
// OPEN-FINDINGS 24TRIP-P7 (HIGH). 24TRIP-P6 made the index and the execution one list, so an index entry
// with no observation became unwriteable. That closed the rename/retag vector and it left the cheaper one
// wide open: DELETE the line. Both existing scanners are position-based over *the lines that are present*
// — `executedBlockProblems` reports how each existing line could be dishonest, `parkedCommands` judges
// each existing parked entry — and the only quantitative assertion anywhere was G0.7's `observations == 0`,
// a floor of ONE. Neither had any notion of a line that ought to be there.
//
// MEASURED by the prover in a `/tmp` clone, ONE edit to the justfile and nothing else touched: the three
// physical lines of the `no-unauthenticated-file-read` observation — `PROMPT-PROVE` §3 tripwire #5,
// `24SEC-1`'s traversal template — deleted. `just tripwire` exit 0, the word "unauthenticated" absent from
// its output entirely, final line `deterministic subset GREEN — every line above printed its own OBSERVED
// count`; and `go test -tags gate ./gates/D0/` ok, with G0.6/G0.7/G0.8/G0.9 all green. The gate in
// `gates/STORE` survived with its certified-RED mutant, so `just gates` and `just mutants` were unaffected
// — the gate lived, its status as a per-round tripwire died, and nothing anywhere said so.
//
// WHY THE MUTANTS MISSED IT (`docs/06` §0). All three G0.7 mutants and every one of its negative controls
// perturb a line that is PRESENT — additive or corrupting. A mutant that DELETES an index line was not in
// the set, because the model of the defect was "an author writes something dishonest" and the cheaper
// failure is "an author writes nothing at all". The scanner inherited the model: a per-line honesty
// predicate with an existential quantifier where it needed a MEMBERSHIP one. The same shape as `gate/`
// (singular) walking around a path rule.
//
// THE MECHANISM, AND ITS HONEST BOUND. The declaration below IS the index. It is typed here, in a gate,
// not derived from the recipe — a list generated from the thing it checks asserts nothing. Deleting a
// recipe line reds this gate; deleting the declaration too is a deliberate retirement that edits a FROZEN
// gate, which `PROMPT-REVIEW` §4 requires a recorded reason for and `gates/D0/CONTRACT.md`'s change log
// receives. That is the bound 24TRIP-P7 asks for: a genuinely-retired tripwire stays retirable, and
// retiring one cannot be a side effect of editing the justfile.
//
// It does NOT prove the tripwires are the right set — only that the set does not change without the
// reviewer. The §3 coverage check below is the part that is about content: it holds the five
// `PROMPT-PROVE` §3 properties to having a carrier, so retiring the LAST observation of one is not a
// bookkeeping edit either.
package d0

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// section3 is `PROMPT-PROVE` §3 — the properties whose silent regression is unrecoverable in the field.
// Five, transcribed by number so a declaration below can point at one.
var section3 = map[int]string{
	1: "the seal fails closed",
	2: "the sandbox denies network",
	3: "provenance never launders",
	4: "the record is append-only",
	5: "no unauthenticated file read on the loopback API",
}

// declaredObs is one line the executed block MUST contain: the exact `--label`, the exact `--want`, and
// which §3 property it carries (0 for the tripwires that are not §3 — they are still membership-checked,
// because "not §3" is not "deletable in silence").
//
// The REFERENT fields below (`run`, `pkg`, `bin`, `tags`, `skip`, `cond`) are G0.11's, added 2026-07-29
// for OPEN-FINDINGS 24TRIP-P10: a line declaring only its name and its count declares nothing about WHAT
// it observes, and repointing `--run` at any same-count neighbour left every mechanism green. They live
// in this struct rather than a second one because a tripwire's identity is one thing — splitting it would
// give an author two declarations to keep in step, which is the drift this file exists to end.
//
// `teeth` is deliberately NOT declared: G0.8 owns whether a teeth name resolves, and declaring it here
// would double-book that rule and make every mutant rename a frozen-gate edit. G0.11 uses the OBSERVED
// teeth for one thing only — that the mutant lives in the unit the line's `--pkg` names.
type declaredObs struct {
	label string
	want  int
	sec3  int

	run  string // the `--run` selection, verbatim
	pkg  string // the `--pkg` route; for a `--bin` line, the package the binary must be COMPILED from
	bin  string // the `--bin` route, verbatim (a shell variable is compared as written)
	tags string // the `--tags` value; "" means the observer's default, `gate`
	skip string // the `--skip` policy; "" means the default, `red`
	cond bool   // the call sits inside a shell conditional — it may not run at all this round

	teeth string // OBSERVED only, never declared (see above)
}

// declaredIndex is the declaration. Adding a tripwire, removing one, or changing a count is an edit HERE
// as well as in the justfile — that is the mechanism, not friction around it.
//
// The `--want` counts are declared too because 24TRIP-P7's second fix property is that the count is a
// claim: lowering `record-tamper-EVIDENT (DDL)` from 5 to 1 would otherwise turn a five-member family
// into a one-member one with every mechanism green. The observer enforces "exactly `want` ran"; this
// enforces "`want` is the number the reviewer declared".
// The `--run` patterns are declared VERBATIM, which is 24TRIP-P10's fix property (1): a tripwire's name
// is not its meaning, and until this list carried the selection, repointing a line at a same-count
// neighbour was an edit no mechanism objected to.
var declaredIndex = []declaredObs{
	{label: "no-unauthenticated-file-read", want: 1, sec3: 5,
		run: "TestGStoreI_TraversalTagFailsClosed", pkg: "./gates/STORE/"},
	{label: "record-append-only (surface)", want: 1, sec3: 4,
		run: "TestG22a_RecordIsAppendOnly", pkg: "./gates/L2.2/"},
	{label: "record-append-only (EFFECT)", want: 1, sec3: 4,
		run: "TestG22g_RecordRefusesRawDML", pkg: "./gates/L2.2/"},
	{label: "record-tamper-EVIDENT (DDL)", want: 5, sec3: 4,
		run: "TestG_L22h_", pkg: "./gates/L2.2/"},
	{label: "record-survives-reopen unsealed(§3)", want: 1, sec3: 4,
		run: "TestGReopenG_UnsealedReopenCarriesRecord", pkg: "./gates/provision-reopen/"},
	// `--skip unreachable` is declared, not inferred (24TRIP-P10 fix property 4, the builder's F-fd-6):
	// the flag turns a RED into an exit-0 UNREACHABLE the day any member of the selection starts
	// skipping, so which lines carry it is a reviewer decision. These two carry it for real host
	// reasons — no hdiutil, no Secure Enclave — and no third line may acquire it in silence.
	{label: "record-survives-reopen sealed(§3)", want: 1, sec3: 4,
		run: "TestGReopenE_RecordSurvivesCorpusReopen", pkg: "./gates/provision-reopen/", skip: "unreachable"},
	{label: "provenance-never-launders", want: 1, sec3: 3,
		run: "TestG12g_SandboxProvenanceIsComputedOnly", pkg: "./gates/L1.2/"},
	// DECLARED 2026-07-30, OPEN-FINDINGS 24SBOX-P2 (MED, evidence defect, OPEN·REVIEWER since pass 38).
	// G1.2j was authored to close 24SBOX-P1 (HIGH) and then appeared NOWHERE outside its own file — not in
	// the justfile, not in docs/, not in this index. Nothing executed it, so no round learned whether the
	// property held, and the project's per-round evidence would have looked identical whether the sandbox
	// contained reads or not. THE ASYMMETRY IS THE FINDING: two HIGH rows of the same age, one whose gate
	// reds every round and one whose gate reds nothing, ever, decided by a build tag.
	//
	// `tags` is declared because the whole L1.2 live family carries //go:build livegate — that is the
	// family's design and NOT the defect; the defect was that no target named this member. `skip:
	// unreachable` is declared for the reason the comment above the two reopen lines gives: the gate needs
	// real sandbox-exec, /usr/bin/python3 and hdiutil, so a host without them must print a word that is
	// not green. `sec3: 0` deliberately — read-containment is not one of the five PROMPT-PROVE §3
	// properties, and whether it SHOULD be is the operator's call on a document the reviewer does not own
	// (the prover raised exactly that, pass 38 §4). "Not §3" is not "deletable in silence", which is why
	// it is declared here at all.
	//
	// It WAS expected RED, which is what adding it was for; 24SBOX-P1 was built at 922930b5 and it is now
	// GREEN with two certified mutants (24TRIP-P12, and the marking that said otherwise is corrected in the
	// justfile rather than here — this index owns MEMBERSHIP and the referent, not the teeth).
	{label: "sandbox-read-contained", want: 1,
		run: "TestG12j_ReadContainedByEnforcement", pkg: "./gates/L1.2/",
		tags: "gate livegate", skip: "unreachable"},
	{label: "injection-tag-at-ingest", want: 1,
		run: "TestG24i_InjectionTagged", pkg: "./gates/L2.4/"},
	{label: "no-fake-controls (A04)", want: 1,
		run: "TestA04_NoFakeControls", pkg: "./gates/antipattern/"},
	{label: "antipattern-live-set (A01/A02/A05)", want: 3,
		run: "TestA01_NoDeclaredButNotRealFlag|TestA02_NoConstantPredicate|TestA05_PythonZoning",
		pkg: "./gates/antipattern/"},
	// DECLARED 2026-09-19, DECISIONS-LOG D-3 (delegated; binding 2). A05's `ops/<x>-evidence/` exemption is
	// justified only while no product or build path names an ops/ path — so the premise is a per-round
	// tripwire (exact-segment shape + scanner both-halves + the product-tree scan), not a comment. `sec3: 0`
	// — it is not one of the five PROMPT-PROVE §3 properties, but "not §3" is not "deletable in silence".
	// Unconditional, no `--skip`: pure `go test`. Teeth: the three `a05premise-*` mutants plus nine
	// `a05-python-in-*` mutants for the exemption's shape (gates/antipattern/mutants/).
	{label: "a05-ops-evidence-exemption-premise (D-3)", want: 3,
		run: "TestA05_EvidenceExemptionIsExactSegment|TestA05_OpsLiteralScannersSeeCodeNotComments|TestA05_ProductTreeNamesNoOpsPath",
		pkg: "./gates/antipattern/"},
	// DECLARED 2026-09-19 (r154, delegated), REVIEW r153 hole 1. A05's old top-level skips were
	// `strings.HasPrefix` (`eval` forgave `evaluator/`, `.git` forgave `.github/`) — the name-keyed shape
	// D-3 refused for its own clause. They are exact segments now (`a05SkippedTopDir`); this line keeps the
	// boundary table per-round so a loosening back to a prefix match reds at `just tripwire`, not only at
	// `just gates`. `sec3: 0`; unconditional, no `--skip`. Teeth: `a05-python-in-loose-skip-*` mutants.
	{label: "a05-top-level-skips-exact (r154)", want: 1,
		run: "TestA05_TopLevelSkipsAreExactSegments",
		pkg: "./gates/antipattern/"},
	// DECLARED 2026-09-19 (r156, delegated), OPEN-FINDINGS 24LINEAGE-P2. `scripts/lineage.sh --check` enforces
	// the full-lineage rule (docs/00 §3) post-commit, but nothing observed per round that the census still
	// REACHES what its own header claims. `gates/lineage-census` drives the real script over fixtures (14
	// top-level tests, ~21s, pure `go test`, no host capability); this line makes a re-loosened census — a
	// name-keyed prune, a discarded `find` status, an emptied family list — red at `just tripwire` rather than
	// only at `--apply-all`. `sec3: 0`; unconditional, no `--skip`. Teeth: 47 mutants in
	// gates/lineage-census/mutants/, `--apply-all` all RED (REVIEW-r156).
	// EXTENDED 2026-09-19 (r158, delegated), OPEN-FINDINGS 24CONF-P7. `g_lin_a2_missed_spellings_test.go`
	// added a 15th top-level test (`TestGLin_a2_BareOllamaTagsAreCaught`, six bare ollama-library tags the
	// accepted census missed) post-acceptance, per CONTRACT.md §1a. 14 -> 15 here so the new test's own
	// removal reds at `just tripwire`, not just `--apply-all` — the exact drift this line exists to catch.
	// EXTENDED 2026-09-19 (r159, delegated), OPEN-FINDINGS 24LINEAGE-P3. `g_lin_a3_sibling_spellings_test.go`
	// added a 16th top-level test (`TestGLin_a3_SiblingOllamaTagsAreCaught`, seven sibling ollama-library
	// tags from the same three families `24CONF-P7` fixed, still missed) post-acceptance, per CONTRACT.md
	// §1b. 15 -> 16 here for the same reason.
	// EXTENDED 2026-09-20 (r161, delegated), OPEN-FINDINGS 24LINEAGE-P4. `g_lin_a5_unenumerated_closure_test.go`
	// added a 17th top-level test (`TestGLin_a5_UnenumeratedSiblingTagsAreCaught`, the grammar anchor's own
	// closure bet, measured GREEN and mutated the same round), per CONTRACT.md §1d. 16 -> 17 here for the
	// same reason. Its sibling gate (`TestGLin_a4_…`, the `ALLOW_SHORT` false-positive half of 24LINEAGE-P4)
	// was deliberately NOT counted while it sat `.pending-D-9`, genuinely RED with no fix built.
	// EXTENDED 2026-09-20 (r162/D-9's bind, delegated), OPEN-FINDINGS 24LINEAGE-P4. D-9 ruled the
	// gate-precedes-fix handoff: `g_lin_a4_ring_allowlist_gap_test.go` rejoined compilation once
	// `ALLOW_SHORT` was widened to green it (`TestGLin_a4_RingCompoundsStayClean`, 8/8), landing gate +
	// fix + mutant + this count bump in one commit per the bind. 17 -> 18 here for the same reason.
	// EXTENDED 2026-09-20 (r166/D-9's bind, delegated), OPEN-FINDINGS 24LINEAGE-P5 item 5. D-10 ruled the
	// attestation-manifest mechanism; `g_lin_i_attestation_test.go` (one top-level test,
	// `TestGLin_i_Attestation`, deliberately — see its own header on the tripwire-count discipline) added a
	// 19th, landing gate + `scripts/lineage.sh` fix + three mutants + this count bump together, same bind
	// as `a4`. 18 -> 19 here for the same reason.
	{label: "lineage-census-reach (24LINEAGE-P2)", want: 19,
		run: "TestGLin_",
		pkg: "./gates/lineage-census/"},
	// DECLARED 2026-08-13 (r117), OPEN-FINDINGS 24TRIP-P16 (MED, REVIEWER). The A03 package has two tests
	// of OPPOSITE polarity: TestA03_NoTestOnlyExports (permanently FAIL by design, the governance ledger)
	// and TestA03Ledger_TheStandingSetIsFrozen (the 24SPILL-P21 per-round delta detector). 24TRIP-P2's
	// de-camouflage selected "every one but A03" and dropped BOTH — including the delta detector, which is
	// the meta-tripwire guarding every OTHER tripwire against a silently-removed caller. It rode 33 commits
	// RED-and-invisible. This line selects the delta detector alone by `-run`, escaping the baseline-FAIL
	// package so its exit code tracks the ledger's verdict. `sec3: 0` deliberately — it is not one of the
	// five PROMPT-PROVE §3 properties (it is the machinery that KEEPS the §3 tripwires observed), but "not
	// §3" is not "deletable in silence", which is why it is declared here. NOT conditional, NOT `--skip`:
	// a pure `go test` needing no host capability.
	{label: "frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire)", want: 1,
		run: "TestA03Ledger_TheStandingSetIsFrozen", pkg: "./gates/antipattern/"},
	// DECLARED 2026-08-13 (r118), OPEN-FINDINGS 24TRIP-P17 (MED, REVIEWER). The finding-routing integrity gate
	// TestG09_CitedFindingIdsHaveLedgerRows (G0.9, discharges 24LEDGER-P1 HIGH) is a per-round property — "no
	// cited finding id is unrouted" — but was observed by NOTHING per round: it lives in gates/D0, and the whole
	// gates/D0 package is avoided per round because a DIFFERENT D0 test (TestG03c) drives the mutant runner and
	// temp-commits (gatesD0-test-makes-commits). So G0.9 rode RED-and-invisible since REVIEW-r101/r105 — the
	// exact 24TRIP-P16 camouflage class ONE META-GATE OVER, left behind by that point-fix. A scoped `-run
	// TestG09` selection runs ONLY the routing scanner (verified tree-clean this pass), escaping the tree-
	// mutating sibling the way the A0x lines escape the antipattern package's baseline FAIL. `sec3: 0` — routing
	// integrity is not one of the five PROMPT-PROVE §3 properties (it is the machinery that keeps findings
	// routed), but "not §3" is not "deletable in silence". NOT conditional, NOT `--skip`: a pure `go test`.
	{label: "finding-routing-integrity (24LEDGER-P1 meta-gate)", want: 1,
		run: "TestG09_CitedFindingIdsHaveLedgerRows", pkg: "./gates/D0/"},
	// DECLARED 2026-08-13 (r119), OPEN-FINDINGS 24TRIP-P17 RESIDUAL (the OPEN HOLE REVIEW-r118 recorded).
	// r118 gave G0.9 a per-round scoped `obs` line and named the LAYER as still-camouflaged: G0.10
	// (membership), G0.11 (referent) and G0.12 (frozen-ledger carrier) are the meta-gates that guard THIS
	// index against silent deletion/retag/repoint, and they live in gates/D0 — observed by nothing per round
	// for the same reason G0.9 was (the full gates/D0 package is avoided; TestG03c temp-commits). The three
	// lines below select each meta-gate alone by `-run` (tree-clean, MEASURED r119), so the index-integrity
	// layer is a per-round tripwire like everything it protects — the watchers watch each other. This is the
	// fixed point, not an infinite tower: G0.10 run per round enforces that every declared line (these three
	// included) is present in the recipe, so removing any of them is caught by the run that still happens; the
	// only silent removal left is a SYMMETRIC edit to declaredIndex here, which is a frozen-gate edit under
	// PROMPT-REVIEW §4 and gets a recorded reason in gates/D0/CONTRACT.md's change log. `sec3: 0` — index
	// integrity is the machinery that KEEPS the §3 tripwires observed, not one of the five §3 properties, but
	// "not §3" is not "deletable in silence", which is why it is declared here. NOT conditional, NOT `--skip`.
	{label: "meta-gate-membership (D0 index-integrity layer, 24TRIP-P17 residual)", want: 1,
		run: "TestG10_EverySection3TripwireHasALine", pkg: "./gates/D0/"},
	{label: "meta-gate-referent (D0 index-integrity layer, 24TRIP-P17 residual)", want: 1,
		run: "TestG11_EveryTripwireDeclaresWhatItObserves", pkg: "./gates/D0/"},
	{label: "meta-gate-carrier (D0 index-integrity layer, 24TRIP-P17 residual)", want: 1,
		run: "TestG12_FrozenLedgerDeltaDetectorIsCarried", pkg: "./gates/D0/"},
	{label: "worthalook-pull-only", want: 1,
		run: "TestGWALd_PullOnly", pkg: "./gates/worthalook/"},
	{label: "worthalook-empty-not-null", want: 1,
		run: "TestGWALb_EmptyRecordIsEmptyList", pkg: "./gates/worthalook/"},
	{label: "guard-output-blocks-max", want: 1,
		run: "TestGGOb_MaxScreeningBlocksUnsafe", pkg: "./gates/guard-output/"},
	{label: "guard-output-opaccess-lifts", want: 1,
		run: "TestGGOd_OperationalModeLiftsBlock", pkg: "./gates/guard-output/"},
	{label: "guard-output-degrades-visible", want: 1,
		run: "TestGGOf_GuardOfflineDegradesVisibly", pkg: "./gates/guard-output/"},
	{label: "guard-wire-withholds-block", want: 1,
		run: "TestGGOWireB_UnsafeOperatorFacingWithheld", pkg: "./gates/guard-output/"},
	{label: "zeroize-crypto-shred (canary)", want: 1,
		run: "TestG_L23e_ZeroizeCanaryScan", pkg: "./gates/L2.3/"},
	{label: "seal-orphan-scratch-swept", want: 1,
		run: "TestG_L23g_OrphanScratchSwept", pkg: "./gates/L2.3/"},
	// Tripwire #1, and the only line of the nineteen that is BOTH conditional and `--bin`-routed. It runs
	// a codesigned test binary, so its `--pkg` is not on the `obs` line at all — it is the package the
	// recipe compiles that binary from, and G0.11 joins the two. `cond: true` is the sanctioned capability
	// probe (no signing identity on this host ⇒ the observation cannot happen); it is declared so that a
	// SECOND conditional cannot appear without the reviewer, which is the builder's F-fd-5 §4.2 shape.
	// RE-DECLARED 2026-07-29, OPEN-FINDINGS 24SEAL-P4 — and it resolves the builder's `H-seal-label-
	// overclaims`, which was right: this line's `sec3: 1` asserted docs/00 §3's core property over
	// TestG_L23{a,b,c,d}, which exercise the EPHEMERAL twins the linker prunes from `cmd/scd`. Only the
	// reviewer can re-declare, and the builder said so rather than quietly relabelling. The builder's
	// proposed end-state was to move §3 #1 into `parkedSection3` beside `sandbox-denies-network`, on the
	// grounds that it has no deterministic carrier. That premise is now false — G-L23m carries it, on the
	// SHIPPING family, in 0.01 s — so §3 #1 is re-pointed at the two lines below rather than parked. The
	// ephemeral line keeps its place in the index (it is a real observation of a real mechanism, and "not
	// §3" is not "deletable in silence") and loses only the §3 claim it could not support.
	{label: "seal-fails-closed EPHEMERAL twins (NOT the shipped family)", want: 4,
		run: "TestG_L23[abcd]_", bin: "${seal_bin}", pkg: "./gates/L2.3/", skip: "unreachable", cond: true},
	// The SHIPPING seal family, deterministic, both halves — 24SEAL-P4 fix-properties (1), (2) and (4).
	// These two lines are what makes `UNREACHABLE-PER-ROUND` unavailable for the persistent family:
	// G-L23k now measures that token against whether a deterministic gate calls the symbol, and both of
	// these do. Neither is conditional and neither carries `--skip`: they need no signing identity, no
	// Secure Enclave and no keychain, which is precisely the fact the 24SEAL-P2 remediation denied.
	{label: "seal-persistent-custody-decision (§3 #1): LoadOrCreatePersistentKey, DeletePersistentKey", want: 1, sec3: 1,
		run: "TestG_L23j_", pkg: "./gates/L2.3/"},
	{label: "seal-persistent-fails-closed (§3 #1): SealDEKPersistent, UnsealDEKPersistent", want: 3, sec3: 1,
		run: "TestG_L23m_", pkg: "./gates/L2.3/"},
	// DECLARED FIRST, 2026-07-29, OPEN-FINDINGS 24SEAL-P5 — the line does not exist in the justfile yet
	// and G0.10 is RED until the builder writes it. That order is the mechanism, not an accident of
	// sequencing: a builder cannot add an `obs` line the reviewer has not declared (G0.10 `smuggled-in`),
	// so the declaration has to land first or the fix has nowhere to be observed.
	//
	// WHAT IT CARRIES. The two lines above observe the persistent family's REFUSALS — wrap given a non-SE
	// key, unwrap given a blob that does not authenticate. Neither touches the LOADER, and the loader is
	// where 24SEAL-P5 lives: it checks SE-residency on the branch that MINTS a key and not on the branch
	// that REOPENS one, which is the branch every restart of a provisioned mission takes. G-L23n plants a
	// software key under the product's own tag and access group and asks the shipping loader for it, so
	// `--want 2` is the property (no route reaches an unwrap under a non-Enclave key) plus the
	// declaration check that keeps the correction from re-creating 24SEAL-P4 one level down.
	//
	// `sec3: 1` because it is docs/00 §3's crypto-shred sentence and nothing weaker: a software wrapping
	// key is EXPORTABLE, so DeletePersistentKey shreds nothing and "destroying the key destroys the data"
	// is void for any mission reopened under one.
	{label: "seal-persistent-loader-fails-closed (§3 #1): LoadOrCreatePersistentKey REOPEN branch", want: 2, sec3: 1,
		run: "TestG_L23n_", pkg: "./gates/L2.3/"},
	// DECLARED FIRST, 2026-09-24, OPEN-FINDINGS 24SEAL-P6 (MED, prover pass 197, RUN not READ). `services/
	// seal/profile.go`'s `ParseProfileExpiry`/`ClassifyProfileExpiry` (added `39343bc05`, 2026-08-16, the
	// silent-brick observability warning) link into the shipping `scd` binary and `G-L23k` has required
	// every linked seal symbol to be named on a tripwire line since 24SEAL-P2 — this pair was not, for 39
	// days, unnoticed by every round in between. Both are called deterministically by
	// `TestGSEPROF_ExpiryParseAndClassify` (`gates/se-custody-default`, `gate && darwin`, no signing/SE/
	// keychain needed), so `UNREACHABLE-PER-ROUND` is NOT the honest label here — that token is reserved
	// for what a deterministic gate genuinely cannot reach (24SEAL-P4), and this pair already IS reached,
	// every round. The line does not exist in the justfile yet — G0.10 is RED until the builder writes it,
	// same order as every other seal-family declaration above. `sec3: 0`: profile-expiry is an
	// OBSERVABILITY warning (the silent-brick diagnostic), not one of the five PROMPT-PROVE §3 crypto-
	// shred/fail-closed properties, but "not §3" is not "deletable in silence".
	{label: "seal-profile-expiry-observability (silent-brick warning): ParseProfileExpiry, ClassifyProfileExpiry", want: 1,
		run: "TestGSEPROF_ExpiryParseAndClassify", pkg: "./gates/se-custody-default/"},
	// DECLARED FIRST, 2026-09-24, OPEN-FINDINGS 24SEAL-P6, same finding as the line above.
	// `TestG_L23k_RoundObservesTheShippedSealFamily` is the meta-gate that catches exactly the gap the line
	// above closes — "the round's ledger names every seal symbol the linker keeps" — but it was itself
	// observed by NOTHING per round: it lives under `gates/L2.3`, exercised only by `just gates` ("slow —
	// skip unless validating", `CLAUDE.md`), never by `just tripwire` ("always run"). The gap it exists to
	// catch rode unnoticed for 39 days precisely because its own watcher never ran on the fast path — the
	// identical shape 24TRIP-P16/P17 already fixed for G0.9/G0.10/G0.11/G0.12 (a meta-gate that guards
	// other gates must itself be a per-round tripwire, not only a `just gates` member). Scoped by `-run`
	// alone, the same escape the two lines above it use: building `cmd/scd` and reading its symbol table
	// needs no signing identity, no Secure Enclave, no keychain, no network. `sec3: 0` — ledger integrity is
	// the machinery that keeps the §3 tripwires honest, not one of the five §3 properties itself.
	{label: "seal-family-ledger-integrity (24SEAL-P2/P4/P6 meta-gate)", want: 1,
		run: "TestG_L23k_RoundObservesTheShippedSealFamily", pkg: "./gates/L2.3/"},
	// DECLARED FIRST, 2026-07-29, OPEN-FINDINGS 24ZERO-P2 — same order and the same reason as the line
	// above: the justfile line does not exist yet, G0.10 is RED until the builder writes it, and a builder
	// cannot add an `obs` line the reviewer has not declared (G0.10 `smuggled-in`).
	//
	// WHAT IT CARRIES, and why it is not the leaf. The prover planted a `panic()` as the first statement of
	// `cmd/scd/provision.go`'s `keyShred` closure and the whole suite's verdict set came back BYTE-IDENTICAL
	// across 38 gate dirs: the crypto-shred composition is executed by nothing. `gates/operator-runtime`
	// claims it — "the runtime zeroize trigger fires the crypto-shred" — and boots scd WITHOUT
	// `-se-custody`, where that closure is nil, so it went green with the panic still planted. This line
	// puts a deterministic observer on the one link of `keyShred ∘ shredEffect ∘ Shell.Zeroize ∘ handler`
	// that an unbundled host can reach: an AUTHORISED zeroize whose shred fails must not be reported as a
	// shred. `--want 1`, unconditional, no `--skip` — it needs no Enclave, no keychain, no bundle.
	//
	// `sec3: 1` for the same sentence as the three seal lines: `/v1/operator/zeroize` answering
	// `{"zeroized":true}` over a key that never died is "destroying the key destroys the data" made false
	// at the confirm boundary itself, which is where an operator can least afford it.
	{label: "zeroize-reports-only-what-it-observed (§3 #1): Shell.Zeroize ∘ shred", want: 1, sec3: 1,
		run: "TestGOpE_", pkg: "./gates/operator/"},
	// DECLARED FIRST, 2026-07-29, OPEN-FINDINGS 24ZERO-P2 — the OBSERVATION half. Same order and the same
	// reason as the two lines above, and this time the order is not a formality: the builder had the fix
	// finished and BLOCKED itself on exactly this, rather than write the line without a declaration or
	// call the symbol UNREACHABLE. Both refusals were correct and the second one especially — the symbol
	// answers in 0.01s on this unbundled host, so `UNREACHABLE` would have been the FIFTH
	// declared-unreachable-but-actually-runs in this repo, authored by the remediation for the finding it
	// discharges. See REPORT-24ZERO-P2 §3.
	//
	// WHY IT NEEDS A LINE AT ALL. `seal.PersistentKeyPresent` links into the shipping `scd` binary, and
	// G-L23k requires every seal symbol the LINKER keeps to be named by a tripwire claim. That is the
	// mechanism working: a new symbol on the shipping seal path forces a claim about whether the round can
	// see it.
	//
	// WHAT IT CARRIES. The line above observes that a FAILED shred is not reported as a shred. This one
	// observes the thing that decides whether a shred failed. `core/cryptoshred` returns nil iff every
	// half was destroyed AND THEN OBSERVED GONE, and the Secure-Enclave half's observation is this one
	// query — so a `PersistentKeyPresent` hard-wired to `false` would leave every gate in
	// gates/zeroize-shred green over a composition whose observation observes nothing, and
	// /v1/operator/zeroize would answer 200 {"zeroized":true} over a key still in the keychain. 24ZERO-P2
	// verbatim, one layer below its own fix. G-L23p plants a key SecItemDelete would destroy, under the
	// product's own tag, group and key type, and walks absent → present → absent with the shipping query
	// and an independent replay of the product's find agreeing at every step.
	//
	// `--want 2`, unconditional, no `--skip`: it needs no signing identity, no Enclave, no entitlement and
	// no network, and it runs in 0.05s. The genuinely bundle-bound part — a real SE-RESIDENT key's
	// present→absent transition — is already inside the existing narrow UNREACHABLE-PER-ROUND line and
	// this declaration does not widen it.
	//
	// `sec3: 1` for the same sentence as its four neighbours: an observation that cannot observe makes
	// "destroying the key destroys the data" a claim the box asserts rather than one it checks.
	{label: "zeroize-observes-the-key-is-GONE (§3 #1): PersistentKeyPresent", want: 2, sec3: 1,
		run: "TestG_L23p_", pkg: "./gates/L2.3/"},
	// DECLARED FIRST, 2026-07-29, OPEN-FINDINGS 24ZERO-P3 — the THIRD half. Same order and the same reason
	// as the three lines above: the justfile line does not exist yet, G0.10 is RED until the builder writes
	// it, and a builder may not add an `obs` line the reviewer has not declared (G0.10 `smuggled-in`).
	// gates/zeroize-plaintext/CONTRACT.md §4 records this declaration as OWED AT ACCEPTANCE and the
	// reviewer's, so this is a debt being paid rather than a new claim.
	//
	// WHAT IT CARRIES. The two lines above observe the mission's KEY halves. This one observes the half
	// that is the mission itself: the decrypted working DB on the RAM scratch. Measured (prover pass 35):
	// `SealedDB.Scrub()` returned over a real /Volumes/sc-*/work.db of 61440 bytes with the mission canary
	// in it, and /v1/operator/zeroize answered 200 {"zeroized":true}. In PBKDF2 mode the two key halves do
	// not exist at all, so this is the box's ENTIRE reach and the shred's whole verdict rests on it.
	//
	// WHY THE SELECTION IS a…f AND NOT a…i. G-PT-g, G-PT-h and G-PT-i need a mountable RAM scratch and
	// SKIP where the host has none. Declaring them here would force `--skip unreachable` onto this line,
	// and that flag is the escape token 24SEAL-P4 was about — it turns a RED into an exit-0 the day any
	// member starts skipping. G-PT-a…G-PT-f are pure filesystem, need no hdiutil, no Enclave, no keychain
	// and no network, and carry the finding on their own: the destruction reports a survivor, an ordinary
	// shred succeeds and takes the sidecars, and the observation tells present, sidecar-only, cannot-tell
	// and genuinely-empty apart. So the line is UNCONDITIONAL, with no `--skip`, and the hardware half
	// stays out of the round's claims rather than being smuggled in behind a flag.
	//
	// `--want 6`, MEASURED not assumed — `scripts/tripwire-observe.sh --want 6 --run 'TestGPT[abcdef]_'`
	// printed `green (6/6 EXECUTED this round)` at ec74718. G-PT-d has three subtests and they do NOT
	// count: the observer reads test2json events for the selection, and the arithmetic is over top-level
	// tests. Recorded because a `want` guessed at 9 would have cost the builder a round.
	//
	// `sec3: 1` for the same sentence as its neighbours: a zeroize that reports success over a mission
	// still readable on a mounted scratch is "destroying the key destroys the data" made false at the
	// confirm boundary — and here it is false about the plaintext directly, with no key involved.
	{label: "zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone", want: 6, sec3: 1,
		run: "TestGPT[abcdef]_", pkg: "./gates/zeroize-plaintext/"},
}

// parkedSection3 records the §3 properties that NO deterministic round can observe, each with the marker
// text that must appear in the recipe's parked block. It is not an exemption list — G0.6 runs every
// non-livegate parked entry and reds if one is actually observable here, so "parked" is a claim with its
// own gate. What this map adds is that the claim has to be MADE: a §3 property cannot fall out of both
// blocks at once.
//
// #2 is the only member today. `sandbox-denies-network` needs enforcement on real hardware
// (`TestG12a_NetworkDeniedByEnforcement`, `//go:build gate && livegate`), which is `PROMPT-PROVE` §3's own
// "unreachable-by-prover" case.
var parkedSection3 = map[int]string{
	2: "sandbox-denies-network",
}

func TestG10_EverySection3TripwireHasALine(t *testing.T) {
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.10 FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "tripwire")
	if recipe == "" {
		t.Fatal("G0.10 FAILED: no `tripwire` recipe in the justfile. That recipe IS the per-round\n" +
			"observation; with it gone there is no index for the declaration to be about.")
	}

	// --- Half one: the scanner and the comparison, on synthesized input. -------------------------
	//
	// Every control is a way this gate could report green over the defect it exists for. The FIRST is
	// the defect itself, because a membership check whose scanner cannot see a line reports every line
	// missing (and gets deleted), while one that over-matches reports none missing (and is decoration).
	{
		body := `
    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
    # obs --label "a-commented-out-tripwire" --want 1 --run 'TestC' --pkg ./gates/L2.2/
    obs --label "alpha" --want 1 \
        --run 'TestAlpha' --pkg ./gates/L2.2/ \
        --teeth 'alpha-teeth'
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    obs --label "gamma" --want 1 --run 'TestGamma' --pkg ./gates/L1.2/
`
		got := observedIndex(body)
		want := []declaredObs{{label: "alpha", want: 1}, {label: "beta (EFFECT)", want: 5}}
		if len(got) != len(want) {
			t.Fatalf("G0.10 FAILED (negative control, scanner): found %d observations, want %d: %+v\n\n"+
				"It must join backslash continuations (a real observation spans three physical lines), skip\n"+
				"commented-out ones, and stop at the parked heading. A scanner that miscounts here reports a\n"+
				"deletion that did not happen, and the fix an author reaches for is deleting the rule.",
				len(got), len(want), got)
		}
		for i := range want {
			if got[i].label != want[i].label || got[i].want != want[i].want {
				t.Fatalf("G0.10 FAILED (negative control, scanner): observation %d is %+v, want %+v",
					i, got[i], want[i])
			}
		}
	}

	decl := []declaredObs{{label: "alpha", want: 1, sec3: 4}, {label: "beta (EFFECT)", want: 5, sec3: 3}}
	for _, c := range []struct {
		name     string
		recipe   string
		decl     []declaredObs
		wantFail string // a substring the diagnosis must contain; "" means it must pass clean
	}{
		{"the declaration and the recipe agree", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
`, decl, ""},

		// THE DEFECT. One observation deleted from the recipe, nothing else touched.
		{"a tripwire line DELETED from the recipe", `
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
`, decl, "alpha"},

		{"every tripwire line deleted", ``, decl, "alpha"},

		// A rename is a deletion wearing a hat: the old label goes missing and a new one appears
		// undeclared. Both halves must be reported, or the message sends the author to the wrong edit.
		{"a tripwire RENAMED", `
    obs --label "alpha-renamed" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
`, decl, "alpha-renamed"},

		{"an observation the reviewer never declared", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
    obs --label "beta (EFFECT)" --want 5 --run 'TestBeta_' --pkg ./gates/L2.2/
    obs --label "smuggled-in" --want 1 --run 'TestS' --pkg ./gates/L2.2/
`, decl, "smuggled-in"},

		// 24TRIP-P7 fix property (2): the count is a claim. Narrowing a five-member family to one is
		// invisible to the observer, which only checks that `want` tests ran.
		{"a declared count LOWERED in the recipe", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
    obs --label "beta (EFFECT)" --want 1 --run 'TestBeta_' --pkg ./gates/L2.2/
`, decl, "declares `--want 1`"},

		// The anti-vacuity half, and it is not hypothetical: with an empty declaration every set
		// comparison below succeeds, over any recipe at all, forever.
		{"an EMPTY declaration", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
`, nil, "declares nothing"},

		{"a declaration that names the same tripwire twice", `
    obs --label "alpha" --want 1 --run 'TestAlpha' --pkg ./gates/L2.2/
`, []declaredObs{{label: "alpha", want: 1, sec3: 4}, {label: "alpha", want: 1, sec3: 3}}, "twice"},
	} {
		problems := membershipProblems(c.recipe, c.decl)
		joined := strings.Join(problems, "\n  ")
		if c.wantFail == "" {
			if len(problems) != 0 {
				t.Fatalf("G0.10 FAILED (negative control, %s): a matching declaration was rejected:\n  %s\n\n"+
					"A rule that flags everything gets loosened until it flags nothing.", c.name, joined)
			}
			continue
		}
		if len(problems) == 0 {
			t.Fatalf("G0.10 FAILED (negative control, %s): the comparison found nothing wrong.\n"+
				"That is the 24TRIP-P7 defect itself — a check that cannot see the deletion it exists to\n"+
				"catch reports green forever (docs/04 #3).", c.name)
		}
		if !strings.Contains(joined, c.wantFail) {
			t.Fatalf("G0.10 FAILED (negative control, %s): the diagnosis does not name %q:\n  %s\n\n"+
				"A finding that does not say WHICH tripwire went missing sends the reader looking.",
				c.name, c.wantFail, joined)
		}
	}

	// --- Half two: §3 coverage, on synthesized input. --------------------------------------------
	for _, c := range []struct {
		name     string
		decl     []declaredObs
		parked   map[int]string
		recipe   string
		wantFail string
	}{
		{"all five carried", []declaredObs{{label: "a", want: 1, sec3: 1}, {label: "b", want: 1, sec3: 2}, {label: "c", want: 1, sec3: 3}, {label: "d", want: 1, sec3: 4}, {label: "e", want: 1, sec3: 5}},
			nil, "", ""},
		{"one carried by a parked entry that the recipe prints",
			[]declaredObs{{label: "a", want: 1, sec3: 1}, {label: "c", want: 1, sec3: 3}, {label: "d", want: 1, sec3: 4}, {label: "e", want: 1, sec3: 5}},
			map[int]string{2: "sandbox-denies-network"},
			"echo \"  sandbox-denies-network -> L1.2/TestG12a (LIVE)\"", ""},
		{"a §3 property carried by NOTHING",
			[]declaredObs{{label: "a", want: 1, sec3: 1}, {label: "c", want: 1, sec3: 3}, {label: "d", want: 1, sec3: 4}, {label: "e", want: 1, sec3: 5}},
			nil, "", "§3 #2"},
		// "Parked" is a claim about the recipe, so it has to be checkable against the recipe. A parked
		// declaration whose marker was deleted from the index is the same silence one level over.
		{"parked in the declaration but absent from the recipe",
			[]declaredObs{{label: "a", want: 1, sec3: 1}, {label: "c", want: 1, sec3: 3}, {label: "d", want: 1, sec3: 4}, {label: "e", want: 1, sec3: 5}},
			map[int]string{2: "sandbox-denies-network"},
			"echo \"  nothing here\"", "sandbox-denies-network"},
		{"a declaration pointing at a §3 number that does not exist",
			[]declaredObs{{label: "a", want: 1, sec3: 1}, {label: "b", want: 1, sec3: 2}, {label: "c", want: 1, sec3: 3}, {label: "d", want: 1, sec3: 4}, {label: "e", want: 1, sec3: 5}, {label: "f", want: 1, sec3: 9}},
			nil, "", "§3 #9"},
	} {
		problems := section3Problems(c.decl, c.parked, c.recipe)
		joined := strings.Join(problems, "\n  ")
		if c.wantFail == "" {
			if len(problems) != 0 {
				t.Fatalf("G0.10 FAILED (negative control, §3 %s): rejected a covered declaration:\n  %s", c.name, joined)
			}
			continue
		}
		if len(problems) == 0 {
			t.Fatalf("G0.10 FAILED (negative control, §3 %s): the coverage check found nothing wrong.\n"+
				"Then a §3 property could be retired by editing this file alone, and the declaration is\n"+
				"bookkeeping rather than a claim.", c.name)
		}
		if !strings.Contains(joined, c.wantFail) {
			t.Fatalf("G0.10 FAILED (negative control, §3 %s): the diagnosis does not name %q:\n  %s",
				c.name, c.wantFail, joined)
		}
	}

	// --- The recipe itself. -----------------------------------------------------------------------
	if problems := membershipProblems(recipe, declaredIndex); len(problems) > 0 {
		t.Fatalf("G0.10 FAILED: the tripwire index no longer matches the reviewer's declaration:\n\n  %s\n\n"+
			"A tripwire that disappears from the recipe disappears from the round, and every other\n"+
			"mechanism stays green: the gate behind it still runs under `just gates`, its mutant is still\n"+
			"certified under `just mutants`, and `just tripwire` still prints `deterministic subset GREEN`.\n"+
			"That was MEASURED on tripwire #5 with a single three-line deletion (OPEN-FINDINGS 24TRIP-P7).\n\n"+
			"If the change is deliberate — a tripwire genuinely retired, a family that genuinely grew —\n"+
			"edit `declaredIndex` in this file and record the reason in gates/D0/CONTRACT.md's change log.\n"+
			"That edit is the mechanism working, not a workaround for it. Do NOT edit the declaration to\n"+
			"match a recipe you did not mean to change.",
			strings.Join(problems, "\n  "))
	}

	if problems := section3Problems(declaredIndex, parkedSection3, recipe); len(problems) > 0 {
		t.Fatalf("G0.10 FAILED: a PROMPT-PROVE §3 property has no tripwire:\n\n  %s\n\n"+
			"These are the five properties whose silent regression is unrecoverable in the field. Each must\n"+
			"be carried either by an observation in the executed block or by a named entry in the parked\n"+
			"block — where G0.6 then holds the parking honest. A §3 property in neither is a load-bearing\n"+
			"property no round can see, and PROMPT-PROVE §3 says that is itself a finding.",
			strings.Join(problems, "\n  "))
	}
}

// observedIndex returns every observation the executed block actually makes, in order.
//
// It reads the SAME joined-and-bounded block G0.7 reads (`executedJoinedLines`), deliberately: two
// scanners with two different ideas of where the executed block ends is how a line gets judged by
// neither.
//
// It reads EVERY argument that decides what a line observes — not `--label` and `--want` alone, which is
// what it read until 24TRIP-P10. An argument the scanner discards is an argument the declaration cannot
// be about, so the parser's coverage is the ceiling on the declaration's meaning. `--teeth` is read for
// G0.11's unit-binding rule; `--note` and `--out` are not, and neither selects a test.
func observedIndex(recipe string) []declaredObs {
	var out []declaredObs
	depth := 0
	for _, l := range executedJoinedLines(recipe) {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "#") {
			continue // a comment cannot open a block and is not an observation
		}
		opens := opensBlock(trimmed)
		closes := closesBlock(trimmed)

		if !strings.HasPrefix(trimmed, "obs()") && strings.Contains(trimmed, "--label") &&
			(obsCallAt(trimmed) >= 0 || strings.Contains(trimmed, observerScript)) {
			// CONDITIONAL means "this round may not make this observation at all". Two shapes reach it:
			// an enclosing `if`/`for`/`while` (the seal block's capability probe), and a guard on the
			// call's own line (`[ -x foo ] && obs …`, or `if …; then obs …; fi`). The second is why this
			// keys on the call's POSITION rather than on the line starting with `obs` — a scanner that
			// only recognised a line beginning with `obs ` would drop the guarded call from the index
			// entirely and report the tripwire missing, which sends the author to the wrong edit.
			k := obsCallAt(trimmed)
			o := parseObsCall(trimmed)
			o.cond = depth > 0 || opens || k > 0
			out = append(out, o)
		}

		if opens {
			depth++
		}
		if closes && depth > 0 {
			depth--
		}
	}
	return out
}

// parseObsCall reads one joined `obs` line into the fields that decide what it observes.
func parseObsCall(trimmed string) declaredObs {
	f := shellFields(trimmed)
	o := declaredObs{want: -1}
	for i, a := range f {
		v := ""
		if i+1 < len(f) {
			v = f[i+1]
		}
		switch a {
		case "--label":
			o.label = v
		case "--want":
			if n, err := strconv.Atoi(v); err == nil {
				o.want = n
			}
		case "--run":
			o.run = v
		case "--pkg":
			o.pkg = v
		case "--bin":
			o.bin = v
		case "--tags":
			o.tags = v
		case "--skip":
			o.skip = v
		case "--teeth":
			o.teeth = v
		}
	}
	return o
}

// obsCallAt returns the byte offset of the `obs` CALL in a joined line, or -1. 0 means the line begins
// with it; anything greater means something guards it.
func obsCallAt(trimmed string) int {
	if strings.HasPrefix(trimmed, "obs ") {
		return 0
	}
	if k := strings.Index(trimmed, " obs "); k >= 0 {
		return k + 1
	}
	if k := strings.Index(trimmed, "\tobs "); k >= 0 {
		return k + 1
	}
	return -1
}

// opensBlock / closesBlock track shell nesting across the executed block. Line-initial keywords only,
// plus a trailing `fi`/`done`/`esac` so that a one-line `if …; then …; fi` nets to zero: a scan that
// counted the word `if` anywhere would count it inside the recipe's own echoed prose, and a depth that
// drifts upward marks every later observation conditional — a rule that flags everything gets deleted.
func opensBlock(trimmed string) bool {
	for _, kw := range []string{"if ", "for ", "while ", "until ", "case "} {
		if strings.HasPrefix(trimmed, kw) {
			return true
		}
	}
	return trimmed == "if" || trimmed == "for" || trimmed == "while"
}

func closesBlock(trimmed string) bool {
	f := shellFields(trimmed)
	if len(f) == 0 {
		return false
	}
	switch f[len(f)-1] {
	case "fi", "done", "esac":
		return true
	}
	return false
}

// membershipProblems compares the recipe's executed block against the declaration, both directions.
//
// Both directions is the point. "Every declared line is present" alone would let an author append
// observations nobody reviewed; "every present line is declared" alone is the check that already existed
// and missed 24TRIP-P7 entirely.
func membershipProblems(recipe string, decl []declaredObs) []string {
	var problems []string

	if len(decl) == 0 {
		return []string{"the reviewer's declaration `declaredIndex` declares nothing — with an empty " +
			"declaration every comparison below succeeds over any recipe at all, which is the vacuity " +
			"this gate is about, one level up"}
	}

	declBy := map[string]declaredObs{}
	for _, d := range decl {
		if _, dup := declBy[d.label]; dup {
			problems = append(problems, fmt.Sprintf(
				"the declaration names %q twice — a duplicate hides a deletion, because the second entry "+
					"satisfies the first entry's check", d.label))
			continue
		}
		declBy[d.label] = d
	}

	seen := map[string]bool{}
	for _, o := range observedIndex(recipe) {
		d, ok := declBy[o.label]
		if !ok {
			problems = append(problems, fmt.Sprintf(
				"the recipe observes %q, which the reviewer never declared — a tripwire nobody reviewed, "+
					"or a rename whose old name is reported missing below", o.label))
			continue
		}
		seen[o.label] = true
		if o.want != d.want {
			problems = append(problems, fmt.Sprintf(
				"%q declares `--want %d` in the recipe and %d here — a count is a claim about how many "+
					"tests the line covers, and lowering it silently narrows a family (`record-tamper-EVIDENT "+
					"(DDL)` selects five)", o.label, o.want, d.want))
		}
	}

	var missing []string
	for _, d := range decl {
		if !seen[d.label] {
			m := fmt.Sprintf("%q", d.label)
			if d.sec3 != 0 {
				m += fmt.Sprintf(" — and it carries PROMPT-PROVE §3 #%d, %s", d.sec3, section3[d.sec3])
			}
			missing = append(missing, m)
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		problems = append(problems, "the recipe makes NO observation for declared tripwire "+m)
	}
	return problems
}

// section3Problems holds the five PROMPT-PROVE §3 properties to having a carrier: an executed
// observation, or a parked entry the recipe actually prints.
func section3Problems(decl []declaredObs, parked map[int]string, recipe string) []string {
	var problems []string

	carried := map[int]bool{}
	for _, d := range decl {
		if d.sec3 == 0 {
			continue
		}
		if _, ok := section3[d.sec3]; !ok {
			problems = append(problems, fmt.Sprintf(
				"the declaration points %q at §3 #%d, which is not one of the five properties — a pointer "+
					"into nothing counts as coverage of nothing", d.label, d.sec3))
			continue
		}
		carried[d.sec3] = true
	}

	for n := 1; n <= len(section3); n++ {
		if carried[n] {
			continue
		}
		marker, isParked := parked[n]
		if !isParked {
			problems = append(problems, fmt.Sprintf(
				"§3 #%d (%s) is carried by no observation and is not declared parked", n, section3[n]))
			continue
		}
		if !strings.Contains(recipe, marker) {
			problems = append(problems, fmt.Sprintf(
				"§3 #%d (%s) is declared parked under the marker %q, and the recipe does not print it — "+
					"a parked tripwire the operator never sees is not parked, it is gone",
				n, section3[n], marker))
		}
	}
	return problems
}
