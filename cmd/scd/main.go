// Command scd is the superConductor appliance daemon — the app-facing agent process (docs/05 §4:
// only the agent binds a TCP port, loopback only, and it serves /v1/status + the app API). It is the
// host for BUILD-QUEUE Phase 1: the transport floor of docs/07-APP-API.md — a per-run capability
// token, the content-derived wire manifest, and the authenticated read surfaces (roster, library,
// transparency) alongside D0's tokenless /v1/status liveness carve-out.
//
// What it does NOT do yet: the verbs (/v1/ask, /v1/report, /v1/compute) and provision are Phase 2/3/4
// and are deliberately absent — no stub routes (docs/04 #11/#12: absence is the only honest
// representation of absence). The roster is empty until provisioning seeds a loadout (Phase 4); that
// empty is the honest cold state, exactly as api/prompts' catalog and the corpus are empty until
// their producers run.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/api/wire"
	"superconductor/core/artefact"
	"superconductor/core/capability"
	"superconductor/core/cryptoshred"
	"superconductor/services/entail"
	"superconductor/services/inference"
	"superconductor/services/knowledge"
	"superconductor/services/operator"
	"superconductor/services/rerank"
	"superconductor/services/router"
	"superconductor/services/seal"
)

// server holds the daemon's app-facing dependencies. Constructed once in main; the handlers close
// over it. Every field is a real, running dependency — there is no field that exists only to make a
// handler look wired.
type server struct {
	reg *capability.Registry
	// store is the SERVED knowledge store, held behind an atomic pointer so a provision/ingest can
	// REOPEN it in the running process WITHOUT a restart (Q2, 24PROV-P1): an ingest swaps this pointer
	// for a store over the newly-provisioned corpus, and an in-flight read keeps the snapshot it Loaded.
	// Never nil after boot (main Stores the cold store before serving).
	store atomic.Pointer[knowledge.Store]
	// selfStore is the appliance's OWN pre-built documentation store (docs/00 §6, TASKS.md
	// "Self-knowledge corpus" arc). Unlike `store` it is a PLAIN field, not an atomic pointer: it is
	// opened once at boot (openSelfKnowledgeStore, self_knowledge.go) and NEVER swapped — it is never
	// provisioned into, never reopened by a provision/ingest, and never named in a zeroize's
	// shredHalves, which is the whole point of the two-store split (crypto-shred destroys the mission
	// store; this one stays whole). nil when no shipped store was found (a dev binary, or an older
	// bundle) — self-knowledge questions simply do not ground, the same honest-absence shape an
	// unprovisioned mission corpus already has.
	selfStore *knowledge.Store
	// applianceDocIDs is A3's cross-store routing gate's fixed identity set (ops/CAMPAIGN-2026-09-10.md,
	// ticket #7): every doc_id selfStore actually contains, queried once at boot
	// (knowledge.Store.DistinctDocIDs) right after selfStore opens — never a hand-copied parallel list of
	// scripts/build-self-knowledge.sh's own doc names, which could drift from what the store actually
	// ships the way A2-fix-3b's own H-b82-4/RetrieveDense census gaps measured a parallel list drifting.
	// nil when selfStore is nil or the identity query failed — queryAwareRetrieve's own gate then never
	// matches, which is the SAME safe default as no self-knowledge store at all (appliance questions
	// simply do not ground, never a silent leak).
	applianceDocIDs []string
	// loadout is the signed portfolio the roster reads (docs/07 §3), behind an atomic pointer for the
	// same reason: a provision/refresh REOPENS the served loadout by swapping this pointer (Q2), so
	// /v1/roster reflects the new portfolio with no restart. It is EMPTY until a refresh writes one; an
	// empty roster is the honest cold state, not a stub. Read only by handleRoster (display); the verbs'
	// router (verbs_prod.go) is a SEPARATE manifest, so the roster's entry name is the operator-facing
	// loadout name, not the ollama tag that path pins for provenance.
	loadout atomic.Pointer[router.Manifest]
	// engine and guardModel are set once by wireVerbs, before serving, and read only by handleInventory:
	// the ONE artefact binding (so the inventory asks the engine that answers the verbs, through the
	// binding's own client) and the guard tag actually in use. Both zero on an unprovisioned box.
	engine     *inference.ArtefactBinding
	guardModel string
	// reopenStore installs a freshly-ingested staging corpus as the served store (Q2). Set once in main
	// to the sealed or unsealed reopen: unsealed opens the ingestion-written file directly; sealed
	// re-seals it into the mission's at-rest store and shreds the plaintext staging. It never gives the
	// serving process an in-process corpus WRITE path (G2.2b) — it OPENS a file the separate ingestion
	// program wrote. Nil only if the process was booted without a store (should not happen).
	reopenStore func(stagingCorpusPath string) (*knowledge.Store, error)
	// token is the per-run capability token (docs/07 §2). Minted once at startup, compared in
	// constant time by requireToken. It dies with the run.
	token string
	// verbs is the grounded-answer engine for /v1/ask and /v1/report (docs/07 §3, BUILD-QUEUE Phase 2).
	// It is nil in a production build — the LIVE Ollama ModelProvider is deferred (docs/08 §2) — so the
	// verbs answer an honest 501; wireVerbs (verbs_prod.go / verbs_gate.go) is the one place it is set.
	verbs *verbEngine
	// compute is the code-generate → sandbox → computed-envelope engine for /v1/compute (docs/07 §3,
	// BUILD-QUEUE Phase 3). Nil unprovisioned (honest 501); wireCompute (compute_prod.go / compute_gate.go)
	// is the one place it is set. Under gate it runs a scripted script through the REAL jail.
	compute *computeEngine
	// codeAgent is the register-tools -> bound-agent-loop -> record -> envelope engine for the CODE verb
	// (docs/design/L3.9-L5.8-code-surface.md, BUILD-QUEUE Q-L3.9 step 2). Nil unprovisioned (honest 501);
	// wireCode (code_prod.go / code_gate.go) is the one place it is set. Under gate it drives a scripted
	// 3-turn fixture model behind the REAL tool registry and jail.
	codeAgent *codeEngine
	// opShell is the operator-authorized privileged surface (24ZERO-P1). Nil until an operator pubkey is
	// provided (-op-pubkey-file); when set, /v1/operator/zeroize routes a signed grant to shell.Zeroize,
	// which fires the crypto-shred ONLY on a valid Zeroize-gate grant. Off = the endpoint answers 501.
	opShell *operator.Shell
	// embedder is the retrieval funnel's query-time embed client (24RETR-P3 review §3/A1-A2) — nil in a
	// production build until wireVerbs sets it (mirrors verbs itself: nil is the honest unprovisioned
	// state under //go:build gate, where the funnel's dense arm simply has nothing to query with and
	// queryAwareRetrieve degrades to the BM25 arm alone, same as an absent reranker degrades to the
	// fused order).
	embedder *inference.OllamaEmbedder
	// provisionStagingDir is where POST /v1/provision/ingest writes the STAGING corpus (Phase 4). Empty →
	// provision answers 501. The handler shells out to the SEPARATE ingestion program (scripts/ingest.sh),
	// so the serving process never gains an in-process corpus write path (G2.2b holds).
	provisionStagingDir string
	// prevStagePath is the staging corpus the PREVIOUS ingest promoted, held so the next ingest can destroy
	// it once the swap has moved off it (provision_ingest.go). Atomic because it is written from request
	// goroutines; nil until this process has promoted one, which is what keeps the FIRST ingest from
	// shredding the boot store it is replacing.
	prevStagePath atomic.Pointer[string]
	// ingestProgress is the CURRENT provision/ingest's per-document progress (24INGEST-P6), published by
	// runIngestWithProgress as ingestion/ingest.py's stdout PROGRESS_MARKER lines arrive, and read by
	// GET /v1/provision/progress. It is DELIBERATELY NOT part of POST /v1/provision/ingest's own response:
	// that endpoint's wire contract (one blocking call, one terminal status code) is frozen by
	// gates/provision G-PROV-a — a corpus PDF-driven ingest can run for tens of minutes, and the FIRST
	// design tried here streamed the response instead, which turned every refusal into a 200 and raced any
	// caller that (like G-PROV-a) checks the outcome without reading a body. This is purely additive: an
	// operator UI that never polls it sees nothing different, and nothing here changes ingest's own
	// success/failure semantics. nil when no ingest has run yet on this process.
	ingestProgress atomic.Pointer[ingestProgressState]
	// loadoutPath is the signed loadout manifest POST /v1/provision/refresh atomically swaps (Phase 4).
	// Empty → refresh answers 501.
	loadoutPath string
	// runDir is the appliance's run directory. wireCompute hands it to the compute engine and to
	// sandbox.NewRunnerIn so that every byte a compute run writes lands under computeRoot(runDir) — the
	// one place main()'s boot sweep and knowledge.ComputeHalf can both name (CENSUS-TRACKB-SEAL-S1 §4).
	runDir string
	// recordRepairStore is the store file this box can hand the operator a RECORD REPAIR command for, or ""
	// when it cannot (OPEN-FINDINGS 24REC-P15, gates/record-fault-performable-act). It is a plain string
	// rather than a bool because the act line has to NAME the file: the operator is being handed a command,
	// not told a fact about their box.
	//
	// ⚠️ IT IS EMPTY FOR A SEALED MISSION AND THAT IS NOT AN OVERSIGHT. That store is ciphertext at rest and
	// its anchor is authenticated with the mission's own key, so no command this process could print would
	// do what it said — and a marker over a command that does not work has told the operator the box had an
	// answer as well as failing (gates/record-fault-performable-act §5, §7.1, §8.6). Both channels say which
	// configuration they are in instead.
	//
	// IT IS SET ONCE AT BOOT AND NEVER WRITTEN AGAIN: which kind of store this box serves is decided before
	// anything is served, so unlike `store` and `recordFault` it does not swap under a provision/ingest.
	recordRepairStore string
	// custody is the EXACT mechanism `main`'s boot branch chose for this process's store — one of
	// "se", "pbkdf2", "unsealed" — read by handlePosture (H-L57-1 P2, gates/posture CONTRACT.md). Set
	// ONCE at boot from the SAME branch that decided `recordRepairStore` (never derived separately,
	// which is how a second vocabulary could drift from the first) and never written again: which
	// custody this process holds is decided before anything is served, same as recordRepairStore.
	custody string
	// missionID is the EXACT `-mission-id` value this process sealed/opened under, or "" on the cold
	// (unsealed) branch — `knowledge.Open` never consults `-mission-id`, so no mission is open in any
	// sense the flag's "default" sentinel could honestly stand in for (gates/posture CONTRACT.md "What
	// the server can actually attest today" §Mission id). Set once at boot, same seam as `custody`.
	missionID string
	// darkAcknowledged is the PERSISTED fact that POST /v1/provision/dark has been acknowledged
	// (docs/02 L5.5, H-L57-1 P9's post-dark readback) — read by handlePosture as network=="dark", vs
	// "unknown" before any dark call. It is a fact the server HOLDS, not a value echoed only to the
	// triggering request (gates/posture G-POST-dark-readback). "online" is never a reachable value:
	// handleProvisionDark's own doc comment states this appliance never touches, severs, blocks, or
	// probes the network, so nothing can ever honestly measure it.
	darkAcknowledged atomic.Bool
	// recordFault carries the reason the SERVED store's record does not attest, or nil when it does
	// (OPEN-FINDINGS 24REC-P5). It is written by attestRecord at every seam where a store BECOMES the
	// served store, and read by recordBacked. Behind an atomic pointer for the same reason `store` is: a
	// provision/ingest swaps the served store under a running process, and the verdict must swap with it.
	//
	// nil is the attested state. A non-nil pointer holds the DETECTOR's own message — operator-legible
	// prose, never a stack trace (docs/00 §5: no terminal, ever) — and it is the ONLY part of any sentence
	// composed around this state that varies with what actually happened.
	//
	// ⭐ THE RULE FOR EVERYONE WHO READS THIS FIELD (OPEN-FINDINGS 24REC-P12): ANY CONSTANT YOU COMPOSE
	// AROUND IT IS ASSERTED OVER THE WHOLE PUBLISHED SET, SO IT MAY SAY ONLY WHAT THE APPLIANCE DID —
	// NEVER WHAT IT FOUND. The set has at least two members and they disagree about the one thing a
	// constant is tempted to say: a record the appliance READ AND REJECTED (a verdict), and a record it
	// COULD NOT READ AT ALL (24REC-P11's third state), for which no finding about the trail exists in
	// either direction. Publishers have carried this rule since H-b88-1; it was written for them, every
	// census that enforced it was keyed on publishRecordFault, and recordBacked — a READER, one
	// composition layer up, and the site the operator's client actually reads — inherited none of it and
	// went on announcing a failed verification over a record nobody had managed to read.
	//
	// ⭐ AND THE SECOND RULE, WHICH IS ABOUT HOW THIS STATE ENDS (OPEN-FINDINGS 24REC-P13): AN ACT NAMED
	// HERE AS A REMEDY MUST BE AN ACT THAT ACTUALLY RETRACTS IT. This pointer is cleared in exactly one
	// place — attestRecord storing nil on a clean read — and attestRecord runs only where a store BECOMES
	// the served store. So THE STATE IS LATCHED for the life of the process: nothing re-asks the question
	// in between, and a repair performed on the store file underneath a running appliance is not seen at
	// all. Both sentences composed around this state used to close "Restore the record or re-provision the
	// mission", and MEASURED END TO END through the shipped binary that was false in both directions at
	// once: restoring the record left the surfaces refusing, and the act that does clear it — a restart —
	// was not named. The remaining named act, re-provision, is DESTRUCTIVE against a mission that, for
	// 24REC-P11's member, nothing has established anything about. On a box with no terminal (docs/00 §5) a
	// remedy that does not remedy is the appliance being wrong about itself on the only channel it has.
	//
	// ⭐ AND THE THIRD RULE, WHICH IS ABOUT THE ONE ACT THE SECOND ONE LET THROUGH (OPEN-FINDINGS 24REC-P14):
	// A NON-DESTRUCTIVE ACT IS A STEP IN A SEQUENCE; AN ACT THAT COSTS THE MISSION IS A ROUTE OF ITS OWN AND
	// MUST ARRIVE ALONE. The correction above made the remedy a SEQUENCE and kept the destructive act named
	// beside it as the way back "when there is no record left to restore" — and nothing had ever driven it.
	// MEASURED end to end, on all three members of the published set, through the shipped binary: it arrives
	// on NONE of them. Where the record was read and rejected the ingest answers 200, the swap COMMITS, the
	// corpus the appliance serves is genuinely replaced — and the surface refuses exactly as before, because
	// carryRecord carries the record VERBATIM (24PROV-P2) so the new store reproduces the state the fault was
	// published for. Where the record could not be READ — which is that clause's own precondition — the
	// reopen's first act is to read it, and the ingest answers 500. The operator pays the whole price and
	// gets nothing.
	//
	// ⚠️ AND IT CANNOT BE MADE TO ARRIVE FROM HERE, WHICH IS WHY THE FIX IS THE SENTENCE AND NOT THE ROUTE.
	// An ingest that ended this state would have to drop or re-mint a record it could not attest — one
	// authenticated POST that launders tamper evidence, which is the wiped==cold case 24REC-P2's anchor
	// exists to defeat and which gates/corpus-inventory G-INV-e and gates/corpus-schema G-SCH-d assert
	// against by name. So the clause is GONE from both sentences, and what replaces it is the true half: a
	// fresh corpus does not end this. ⚠️ THAT IS NOT A CLAIM THAT WHAT REMAINS IS SUFFICIENT — whether an
	// operator with no terminal can perform the restore at all is 24REC-P15, and it is open.
	//
	// ⭐ AND THE FOURTH RULE, WHICH IS ABOUT WHAT THE THIRD ONE'S REPLACEMENT WENT ON TO SAY (OPEN-FINDINGS
	// 24REC-P16): A SENTENCE COMPOSED AROUND THIS STATE MAY NOT TELL THE OPERATOR THAT THE STATE IS
	// TERMINAL. The prose that filled the hole did not stop at the measured half. It closed with a UNIVERSAL
	// NEGATIVE over this appliance's acts — that once the record could not be put back, the appliance had run
	// out of them — written on the evidence of the ONE act that had just been driven, on the only two
	// channels a field operator has. MEASURED end to end through the shipped binary, on all three members of
	// the published set: discard what this mission has stored, start the appliance again, and
	// /v1/transparency answers 200 with the mission's history gone from N rows to 0. THE BOX COMES BACK. It
	// costs the whole of what the mission recorded, and it is the act this product's own intent document
	// designs — docs/00 §3 ("one zeroize renders the whole workspace unrecoverable") and §4 ("Missions are a
	// scope for shredding"). An appliance that denies the existence of an act it has is wrong about ITSELF,
	// in front of an operator with no terminal to check it with (docs/00 §5), on a box whose §3 says the
	// system reports its own truth.
	//
	// ⚠️ AND THE REPLACEMENT NAMES NO ACT IN ITS PLACE, ON PURPOSE — WHICH LEAVES THE OPERATOR UNINFORMED
	// RATHER THAN MISINFORMED, AND THAT IS THE HONEST TRADE AND NOT AN OVERSIGHT. To name it would be to
	// name an act this box gives them no means to reach (24REC-P15, open) — the very defect the third rule
	// removed, re-installed one sentence later — and it would name a destructive act that no route here can
	// make arrive (24REC-P14). So the sentences say what this appliance has measured and then STOP. A claim
	// about what does NOT exist is a claim this file cannot check, and both channels made one.
	//
	// ⚠️ THE LATCH ITSELF IS NOT A BUILDER'S TO CHANGE, and that is why this is a rule about what the
	// sentences may SAY. Clearing the fault on a re-read is 24REC-Q1's radius (the operator's question),
	// and it would let a read that established nothing retire a verdict some earlier read established —
	// which attestRecord's `default:` branch refuses ON PURPOSE (24REC-P10).
	recordFault atomic.Pointer[string]
}

// recordEnvelope appends one envelope to the append-only record — THE PRODUCTION WRITER
// (OPEN-FINDINGS 24REC-P4). `Store.Append` existed, was gated, and had no caller outside the exam: eight
// `.Append(` sites across seven gate files seeded the rows whose tamper-evidence they then proved, so
// `docs/01`'s *"what the system has done"* was a table that no amount of use could put a row in, and both
// authenticated operator surfaces (`/v1/transparency`, `/v1/worthalook`) were permanently `[]`.
//
// IT LOADS THE STORE AT CALL TIME, AND THAT IS NOT AN INCIDENTAL. The served store lives behind an atomic
// pointer because a provision/ingest REOPENS it in this running process (Q2, 24PROV-P1) — a recorder that
// captured a *Store when it was wired would keep appending to a store that is no longer served, which is a
// record that silently forks at the first ingest.
// IT ALSO PUBLISHES A TAMPER IT DETECTS, AND THAT HALF IS 24REC-P8. The writer refuses to extend a record
// that no longer satisfies its own anchor (knowledge.ErrRecordUnattested) — which means it has DETECTED a
// tamper, in full, in a variable, in this process. Until this line the only thing that happened to that
// verdict was that it became one SSE `error` event for whichever client happened to be asking: the operator
// reading /v1/transparency directly kept getting 200 with the attacker's row, /v1/worthalook kept listing it
// as something worth their attention, and .run/scd.log — the ONLY channel on a box with no terminal — carried
// nothing at all, until the next reboot, on an appliance not expected to restart.
//
// A detection that only takes effect at the next boot is not a detection the operator has.
//
// ONLY THE SENTINEL PUBLISHES, and the discrimination is the whole safety property (G-REC-e arm 1). This runs
// on the CLIENT's context: a closed browser tab cancels it, and `err != nil` here therefore includes
// `context.Canceled` from the append transaction. Publishing on that would refuse both audit surfaces and all
// three verbs because someone shut a laptop — 24REC-P7's live defect, installed at a second site, on the
// operator's only box. errors.Is against the sentinel asks the question that actually matters: did the
// appliance learn something about the RECORD, or did it merely fail to write?
func (s *server) recordEnvelope(ctx context.Context, e envelope.Envelope) error {
	// MISSION-ONLY (self-knowledge corpus arc, step 2): the append-only record is mission-scoped —
	// docs/00 §3's "one workspace, one key, one zeroize" — and the self-knowledge store has no record
	// of its own to append to.
	st := s.store.Load()
	if st == nil {
		return fmt.Errorf("scd: no served store to record into — the appliance cannot account for what it just did")
	}
	err := st.Append(ctx, e)
	if err != nil && errors.Is(err, knowledge.ErrRecordUnattested) {
		s.publishRecordFault("the appliance's own WRITER refused to extend the record: it asked the chain "+
			"question of the very transaction that was about to extend the trail, and the trail did not "+
			"come back attested (24REC-P8) — the writer's own sentence, at the end of this line, says "+
			"WHICH: that rows MOVED behind the append-only surface after the last attestation, or that "+
			"the record COULD NOT BE READ (24REC-P11)", err)
	}
	// The error is returned UNCHANGED. The client that asked still gets the precise sentence it always got —
	// it is simply no longer the only party that gets it.
	return err
}

// publishRecordFault is the ONE place a tamper verdict becomes the appliance's PUBLISHED STATE (24REC-P8).
// Both detectors route through it — attestRecord, which walks the whole chain at a store-install seam, and
// recordEnvelope, which meets the tamper structurally on the next write — so the two cannot drift on what a
// tamper costs, and neither can quietly become a verdict that reaches nobody.
//
// It publishes to exactly TWO places and they are the two the boot-time verdict already reached: recordFault
// (read by recordBacked, which refuses the two record-serving surfaces and the three verbs that extend it)
// and the operator's log. It does NOT widen the blast radius — 24REC-Q1 asks the operator what a record
// fault's radius SHOULD be, and answering that here would be the builder closing an operator question. What
// this fixes is that one of the two detectors was not reaching the radius already shipped.
//
// `detected` says WHICH detector spoke and how, because the two mean different things to whoever reads the
// log: the boot verifier says *the trail was already broken when I opened it*, the writer says *it broke
// while I was serving*. The remedy differs and the operator has no terminal to ask with.
//
// ⭐ AND IT SAYS WHAT THE DETECTOR DID — NEVER WHAT IT FOUND. It is a per-call-site CONSTANT and the
// published set is not (24REC-P11 added a member: a record that CANNOT BE ATTESTED because it could not be
// read). Both constants used to name the finding — "they do not verify", "rows moved behind the append-only
// surface" — and both went false the day the third state joined the set, at both detectors, announcing an
// edited trail over a record neither one had managed to read. The finding travels in `err`, whose sentence
// this line prints after the colon; what the constant may assert is only the detector's own act, which is
// true of every member. A constant that names the finding is a claim this file cannot check, on a channel
// with no second page, in front of someone whose remedy is destructive (H-b88-1, ruled at REVIEW-r88 §3).
//
// ⭐ AND THE REMEDY IT NAMES IS AN ACT THAT ENDS THE STATE (24REC-P13) — the rule is stated in full at the
// state's own declaration. The order matters and the sentence says so: the restore removes the cause, the
// restart is what makes this process ask the question again, and NEITHER ONE ALONE GETS THE OPERATOR SERVED.
// This line and recordBacked's 503 are the two places the appliance names a remedy for this state, and they
// are corrected in the same commit — the property is the QUANTIFIER and not the site, which is the mistake
// this arc has now made four times at four different sentences.
func (s *server) publishRecordFault(detected string, err error) {
	reason := err.Error()
	s.recordFault.Store(&reason)
	log.Printf("scd: RECORD DOES NOT ATTEST — %s. What the appliance has done can no longer be read as fact; "+
		"/v1/transparency, /v1/worthalook and the three verbs are REFUSED. WHAT ENDS THIS: restore the record, "+
		"and then RESTART the appliance — both acts, in that order."+escapePercent(s.recordRepairSentence())+
		" This appliance puts the record to the "+
		"question only where a store BECOMES the store it serves, so a repair made underneath a running process "+
		"is not looked at until the next start, and the surfaces go on refusing until then; a restart on its "+
		"own, over a record still in the state described below, arrives at the same refusal. AND IF THE RECORD "+
		"CANNOT BE PUT BACK, LOADING A FRESH CORPUS DOES NOT END THIS STATE EITHER: the record is carried "+
		"across that reload VERBATIM, on purpose, so that a mission's history cannot be made to read as a box "+
		"that never did anything. That is the whole of what this appliance has measured about this state, and "+
		"the whole of what it claims: %v", detected, err)
}

// attestRecord asks the store whether the record it is about to serve is intact, and PUBLISHES THE VERDICT
// — the production caller of VerifyRecord (OPEN-FINDINGS 24REC-P5). Called at every seam where a store
// becomes the served store: the cold boot below, and the provision/ingest swap.
//
// WHY HERE AND NOT ANYWHERE ELSE. The record's schema comment has claimed since L2.2 that *"raw DDL is
// DETECTED by VerifyRecord"*, and DETECTED is a claim about the appliance, not about a function. It was
// false: the detector walked the chain correctly and nothing shipped ever called it, so a row fabricated by
// raw SQL while the box was stopped was served to the operator as fact on the next boot. The three other
// candidate homes were considered and rejected in TODO-24REC-P4-P5-builder.md §5 — per-read puts an
// UNBOUNDED chain walk on a surface whose own Query is capped at MaxLimit; refuse-to-boot converts a
// tampered record into an appliance that can never come up, which is the fork main() already resolved the
// same way for the boot sweep above (and which launchd KeepAlive turns into a permanent crash loop,
// 24STAGE-P5); and knowledge.Open cannot be the home because gates/L2.2 and gates/provision-reopen open a
// store and THEN tamper it — verifying inside Open would red accepted gates for something that is not a
// defect.
//
// It is NOT log.Fatalf and it does NOT refuse the boot. It refuses the SURFACES (recordBacked): an operator
// whose box will not start cannot be told why it will not start.
//
// ⭐ AND ONLY THE SENTINEL PUBLISHES — the same guard recordEnvelope has carried since 24REC-P8, at the
// detector that had never asked the question (OPEN-FINDINGS 24REC-P10, HIGH). This function is called at
// the provision/ingest swap on THE CLIENT'S OWN CONTEXT (provision_ingest.go), so `err != nil` here has
// always included `context.Canceled` from a browser tab that closed mid-ingest — and it published that as a
// TAMPER. MEASURED end to end: the ingest completes, the store swaps, the new record is intact, and
// /v1/transparency, /v1/worthalook and all three verbs answer 503 until reboot, on a box the comments below
// call "not expected to restart". The sentence the operator got — "the BOOT-TIME verifier walked the
// append-only record's hash chain … and they do not verify" — was FALSE IN ITS PARTICULARS, because the
// verifier never walked anything, and the remedy it names is a DESTRUCTIVE act against an undamaged mission
// (docs/00 §3: the system reports its own truth). ⚠️ THAT SENTENCE IS NO LONGER IN THIS FILE: the guard
// below stopped the cancelled ingest from reaching it, and 24REC-P11 then put a record that could not be
// READ into the published set — for which "walked … and they do not verify" was false all over again, on a
// path the guard is right to let through. It was reworded at H-b88-1 (REVIEW-r88 §3), here and at the
// WRITER; publishRecordFault's own doc carries the rule that came out of it.
//
// ⚠️ THE FIX IS THE DISCRIMINATION AND NOT THE CONTEXT. Passing context.Background() at the ingest seam
// would silence the measured trigger and leave the class untouched — the closed store and the expired
// deadline still publish, here and at the next detector somebody wires. Whether that attestation should run
// on the client's context at all is a separate question and is not answered here.
func (s *server) attestRecord(ctx context.Context, st *knowledge.Store) {
	if st == nil {
		return
	}
	err := st.VerifyRecord(ctx)
	switch {
	case err == nil:
		s.recordFault.Store(nil)

	case errors.Is(err, knowledge.ErrRecordUnattested):
		// A VERDICT. The verifier read the record and the record does not attest. Unchanged: same sentence,
		// same two places, same blast radius (24REC-Q1 is the operator's question, not this function's).
		s.publishRecordFault("the BOOT-TIME verifier put the append-only record's hash chain and its "+
			"out-of-table anchor to the question at a store-install seam, and they did not come back "+
			"attested (24REC-P5) — the verifier's own sentence, at the end of this line, says WHICH: that "+
			"they DISAGREE, or that the record COULD NOT BE READ (24REC-P11)", err)

	default:
		// A FAILURE TO READ. The appliance learned NOTHING about this record, so it says nothing about it.
		//
		// IT DOES NOT CLEAR THE FAULT EITHER, and that is the half that is easy to get wrong: a read that
		// established nothing cannot retire a verdict some earlier read established. Clearing here would let
		// any cancelled ingest launder a published tamper away.
		//
		// ⚠️ AND THE ERROR IS NOT RENDERED. It is this appliance's own diagnostic of a failed read, but the
		// operator's log is a channel with no second page: a line carrying the verifier's error text beside
		// the word "record" is read as a record verdict by the person it wakes at 03:00, which is the exact
		// harm above in a quieter font. What they can act on is the state, and the state is that the box is
		// still serving and this seam went unverified.
		log.Printf("scd: the record could NOT BE READ at a store-install seam, so the appliance has not " +
			"checked it — and it is NOT saying anything is wrong with it. Nothing is refused and nothing " +
			"is cleared on this reading; the record is checked again at the next store-install seam and at " +
			"the next boot. A read that establishes nothing is not a finding (24REC-P10).")
	}
}

// reportCorpusIndex IS THE CONSUMER OF THE CITING PATH'S INDEX VERDICT (OPEN-FINDINGS 24SPILL-P30,
// gates/corpus-index/CONTRACT.md §6.3). ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED.
//
// services/knowledge finds the divergence and repairs it, at the two seams where this process takes custody
// of a corpus. §3.1 of that contract permits the repair and forbids it being SILENT — so without this
// function the fix would satisfy all four of that unit's arms and destroy the one fact the operator most
// needs: that something which was not this appliance wrote to their mission's scratch. That is the cheapest
// green available on this finding, and it is refused here rather than argued about.
//
// IT IS CALLED AT EVERY SEAM WHERE A STORE BECOMES THE SERVED STORE, beside attestRecord and for the same
// reason that one is: the cold boot below, and the provision/ingest swap. A boot-time-only report would miss
// every divergence an ingested artefact carries in, on a box not expected to restart.
//
// WHY A LOG LINE. `docs/07` §3's endpoint table is the frozen wire and `docs/07` opens by forbidding the
// invention of product API, so a served field is not the builder's to add; `.run/scd.log` is what this file
// already calls "the ONLY channel on a box with no terminal" (recordEnvelope, above), and §3.1 admits an
// operator log line by name. ⚠️ It is weaker than this finding deserves and the weakness is recorded as
// H-b69-1 rather than left looking like a decision.
//
// IT DOES NOT REFUSE A SURFACE, and that is the difference between this and publishRecordFault. A record
// that does not attest is still broken while it is served, so recordBacked refuses the surfaces that would
// serve it as fact. This index HAS BEEN PUT RIGHT — the corpus the box cites is once again the corpus it
// attested — so refusing would deny an operator a working appliance over damage that is already repaired.
// What survives the repair is the ACCESS, which no refusal here undoes and which is what the sentence says.
func (s *server) reportCorpusIndex(st *knowledge.Store) {
	if st == nil {
		return
	}
	// The ordinary state is `false` — the index agreed with the attested corpus and there is nothing to
	// tell anybody. A line on every boot would be noise that trains an operator to skip the one that matters.
	finding, found := st.CorpusIndexCustody()
	if !found {
		return
	}
	log.Printf("scd: %s", finding.Operator())
}

// primeLowercaseCensus is A2-fix-3b STEP 2's third call at both seams that ever publish a new served
// store (ops/DEPLOY-WINDOW-RECORD-2026-09-10.md's "A2-fix-3 screen" adjudication) — same shape as
// attestRecord/reportCorpusIndex just above: one full scan of the store's own corpus_chunk/corpus_parent
// tables (st.AllPrimaryTexts), turned into a lowercase-word census (grounding.BuildLowercaseCensus) and
// installed as the question-entity guard's corpus-scale twin discriminator (grounding.
// SetCorpusLowercaseCensus) for the rest of THIS store's lifetime. REPLACE semantics — a fresh census
// always replaces the prior one wholesale, in the same breath the store it describes is swapped in — is
// what "dissolves staleness structurally" (the ruling's own phrase): there is no separate refresh
// schedule to fall out of sync with what is actually served.
//
// A scan error leaves the PRIOR census installed (boot: none yet, so the guard's twin check fails open —
// see SetCorpusLowercaseCensus's own doc comment; reopen: the census the OLD store primed, which is
// stale relative to the NEW store's corpus but still closer to correct than none at all) and is logged,
// not fatal: a census failure is a guard-precision degradation, not a reason to refuse serving.
func (s *server) primeLowercaseCensus(ctx context.Context, st *knowledge.Store) {
	if st == nil {
		return
	}
	texts, err := st.AllPrimaryTexts(ctx)
	if err != nil {
		log.Printf("scd: corpus-scale lowercase census: %v (question-entity guard keeps its PRIOR census, "+
			"if any — a scan failure degrades guard precision, it does not stop serving)", err)
		return
	}
	grounding.SetCorpusLowercaseCensus(grounding.BuildLowercaseCensus(texts))
	log.Printf("scd: corpus-scale lowercase census primed: %d passages scanned", len(texts))
}

// recordBacked refuses a surface while the served record does not attest — this is the ACT half of
// 24REC-P5 fix property 1 (*a production path calls VerifyRecord AND ACTS ON ITS ERROR*). A detector whose
// error is swallowed is worth exactly what a detector with no caller is worth.
//
// It wraps the two surfaces that SERVE the record and the three verbs that EXTEND it. It deliberately does
// NOT wrap /v1/status, /v1/wire, /v1/roster or /v1/library: none of them serves record content, and
// diagnosis needs a box that still answers. Refusing the verbs is not extra reach — an appliance whose
// audit trail is compromised must not keep doing recordable work into it.
//
// ⭐ AND ITS TEXT SAYS WHAT THE APPLIANCE DID — NEVER WHAT IT FOUND. publishRecordFault carries the same
// rule and it is the same rule for the same reason, but ⚠️ THIS FUNCTION IS NOT A PUBLISHER AND EVERY
// ENUMERATION THAT ESTABLISHED THE RULE WALKED PAST IT (OPEN-FINDINGS 24REC-P12). It READS `recordFault`
// and composes a per-call-site CONSTANT around a value whose published set is not constant — and this
// sentence, not the log line, is the one the operator's own client receives on a box with no terminal. It
// used to open *"the appliance's append-only record does not verify"*: a claim that a verification RAN and
// its answer was BAD, printed verbatim over 24REC-P11's third state, which is a record the appliance never
// managed to READ. False in both particulars, on the only channel there is, in front of someone whose next
// act is destructive — and false HERE for a whole round after the producer was corrected for exactly it
// (24REC-P10 renamed the internal prefix `record verify:` → `record read:`; H-b88-1 reworded both
// publishers). ⚠️ The finding travels in `*fault`, which is the detector's own sentence and varies with its
// member; what a constant here may assert is only this appliance's own act — that the record has not come
// back attested and that this surface is therefore refused — which is true of every member of the set.
//
// ⭐ AND WHAT IT TELLS THE OPERATOR TO DO MUST BE SOMETHING THAT ENDS THE STATE (OPEN-FINDINGS 24REC-P13,
// the rule in full at the state's declaration). This is the sentence the operator's own client receives, so
// it is the one that most has to be actionable — and it closed "Restore the record or re-provision the
// mission" while restoring the record retracted NOTHING under a running appliance and the act that does was
// not named at all. ⚠️ The remedy is now the SEQUENCE, because that is what was measured to work: neither
// half on its own gets the operator served, and a sentence that named either alone would be false in a
// quieter way.
//
// ⭐ AND THE DESTRUCTIVE ACT THAT USED TO CLOSE IT IS NO LONGER NAMED, HERE OR AT THE LOG LINE
// (OPEN-FINDINGS 24REC-P14; the rule in full at the state's declaration). It stood as "the way back when
// there is no record left to restore" for a round, and it was never driven — an act bucketed DESTRUCTIVE is
// excluded before a sequence is built, so the one named act nobody had measured was the one that costs
// everything. Driven alone, on every member, it arrives on none: the record is carried across a corpus
// reload verbatim, so the box comes back refusing with its mission gone. ⚠️ What replaces it says only what
// was measured — that a fresh corpus does not end this state — AND THEN STOPS. It used to go on to say that
// the appliance had run out of acts, and that was FALSE (OPEN-FINDINGS 24REC-P16; the fourth rule at the
// state's declaration): what this mission has stored can be discarded, and the box then comes back at the
// price of everything it recorded. It does NOT say the operator has a route either: whether the restore is
// an act this box gives them any means to perform is 24REC-P15, which is open, and this sentence must never
// be read as answering it.
//
// ⚠️ THE PROPERTY IS THE QUANTIFIER, NOT THIS SITE: it binds every function that READS this state and
// composes text around it, including one added after this line was written. The rule is stated at the
// state's own declaration for that reason, and gates/record-fault-readers G-RFR-a is the census that makes
// a second reader RED rather than silent.
func (s *server) recordBacked(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if fault := s.recordFault.Load(); fault != nil {
			http.Error(w, "this surface is refused because the appliance's append-only record has not come "+
				"back attested — the detector's own sentence follows, and IT is what says WHICH: that the "+
				"record was read and did not hold, or that it could not be read at all, in which case "+
				"nothing was established about the trail either way (24REC-P11): "+
				*fault+" — what the system has done cannot be served as fact while the trail is unattested "+
				"(docs/01: the record is the memory and the audit trail at once). WHAT ENDS THIS: restore "+
				"the record, and then RESTART the appliance — both acts, in that order."+
				s.recordRepairSentence()+" This appliance puts "+
				"the record to the question only where a store BECOMES the store it serves, so a repair made "+
				"underneath a running process is not looked at until the next start, and this surface goes "+
				"on refusing until then; a restart on its own, over a record still in the state described "+
				"above, arrives at the same refusal. AND IF THE RECORD CANNOT BE PUT BACK, LOADING A FRESH "+
				"CORPUS DOES NOT END THIS STATE EITHER: the record is carried across that reload VERBATIM, "+
				"on purpose, so that a mission's history cannot be made to read as a box that never did "+
				"anything. That is the whole of what this appliance has measured about this state, and the "+
				"whole of what it claims.", http.StatusServiceUnavailable)
			return
		}
		h(w, r)
	}
}

func main() {
	runDir := flag.String("run-dir", ".run", "runtime state directory (docs/05-REPO.md §4)")
	// 24WIRE-P1: provision-as-ignition. Supplying -mission-key-file provisions a SEALED store (ciphertext at
	// rest under a per-mission key); with no key the box stays in the honest COLD state (unsealed empty store).
	missionKeyFile := flag.String("mission-key-file", "", "path to per-mission key material; when set, the store is SEALED at rest (24WIRE-P1). Empty = honest cold state (unsealed).")
	missionID := flag.String("mission-id", "default", "mission identifier (salts the per-mission key derivation)")
	seCustody := flag.Bool("se-custody", false, "OVERRIDE the DEK custody mode. UNSET (default): Secure-Enclave custody on a signed bundle that claims the keychain entitlement, PBKDF2 software interim on a dev binary — decided by a self-check that reads our own signing info (no keychain touch, no AMFI SIGKILL). Set true: force SE. Set false: force PBKDF2.")
	opPubFile := flag.String("op-pubkey-file", "", "path to the operator's ed25519 public key (raw 32 bytes); when set with a sealed mission, /v1/operator/zeroize accepts a signed operator grant to crypto-shred the mission (24ZERO-P1). Empty = no runtime zeroize trigger.")
	provisionStagingDir := flag.String("provision-staging-dir", "", "directory where POST /v1/provision/ingest writes the STAGING corpus (Phase 4). The running process shells out to the SEPARATE ingestion program (scripts/ingest.sh) — it never gains an in-process corpus write path (G2.2b). Empty = provision answers 501.")
	loadoutFile := flag.String("loadout-file", "", "path to the signed loadout manifest that POST /v1/provision/refresh atomically swaps (Phase 4). Empty = refresh answers 501.")
	repairRecord := flag.String(repairRecordFlagName, "", "OPERATOR REPAIR (24REC-P15): path to an UNSEALED store whose append-only record cannot be attested because its high-water anchor's count cell could not be read. Re-derives what the record holds, authenticates that against the surviving half of the anchor, puts back ONLY that cell — it re-signs nothing and DECLINES on a record it cannot honestly put right — then EXITS: this box does not serve in this mode, and nothing on the boot path performs the repair on its own behalf. The refusal that names this act prints the exact command to run.")
	repairCommitment := flag.String(repairFlagName, "", "OPERATOR REPAIR (24SPILL-P29): path to a SEALED STORE whose mission commitment beside it is missing or unreadable. Republishes that commitment at the generation the store's own header carries, then EXITS — this box does not serve in this mode, and nothing on the boot path performs the repair on its own behalf. The refusal that names this act prints the exact command to run.")
	flag.Parse()

	// 🚨 THE SHUTDOWN'S VERDICT IS THIS PROCESS'S EXIT STATUS, AND THIS IS THE DEFER THAT DELIVERS IT
	// (OPEN-FINDINGS 24SPILL-P39 (P-c), gates/seal-space/CONTRACT.md §2 P2 and §3.6).
	//
	// ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED, and the exit status is half of the publication. An
	// appliance under a supervisor that reaps it — superd, and launchd KeepAlive above that — cannot tell a
	// clean shutdown from one that could not seal if both are `exit 0`, and docs/00 §5 gives the operator no
	// terminal to ask with. The stderr line below and this status are asserted INDEPENDENTLY by G-SPC-b,
	// because a fix that prints and exits 0 is invisible to the supervisor and one that exits non-zero and
	// prints nothing tells nobody why.
	//
	// IT IS REGISTERED FIRST SO IT RUNS LAST. os.Exit does not run deferred functions, so an exit taken from
	// inside a defer must be the final one — and the only way to guarantee that against a main that grows a
	// new defer next round is to be the defer at the bottom of the stack, here, above everything.
	//
	// AND IT FIRES ONLY ON A NORMAL RETURN, which is what `normal` is for: on a panic the defers still run,
	// and an os.Exit taken during that unwinding would swallow the panic's report — converting a crash into
	// a quiet status, which is this finding's own shape arriving by the other door.
	shutdown := shutdownVerdict{}
	defer shutdown.exit()

	// THE OPERATOR'S REPAIR, BEFORE ANYTHING ELSE IN THIS PROCESS (24SPILL-P29, gates/seal-repair).
	//
	// It is dispatched HERE — above the run directory's MkdirAll, the three boot sweeps, the capability
	// registry and everything that binds — because a repair invocation must leave nothing behind but the one
	// artefact it republishes. Placed lower it would create a `.run` beside whatever directory the operator
	// happened to run it from, shred the staging and compute roots of a box that is not booting, and write a
	// status ledger for a process that never serves. The act runs at the WORST moment of a deployment; it may
	// not have side effects nobody asked for.
	//
	// It returns an exit status rather than calling log.Fatalf, because §3.5 requires the act to exit 0 when
	// the repair is done — and "nothing to repair" is done.
	if *repairCommitment != "" {
		os.Exit(runCommitmentRepair(*repairCommitment, *missionKeyFile, *missionID, *seCustody))
	}

	// AND THE OTHER OPERATOR REPAIR, IN THE SAME PLACE AND FOR THE SAME REASONS (24REC-P15,
	// gates/record-fault-performable-act). This one is the way back from a record whose high-water anchor
	// holds a cell the reader cannot scan — the state in which the appliance refuses its two record-serving
	// surfaces and all three verbs, and names *restore the record, then RESTART* on both channels.
	//
	// ⭐ IT IS A SEPARATE INVOCATION AND NOT A BRANCH OF THE BOOT PATH, WHICH IS THE HALF THAT MATTERS. A box
	// that put its own anchor back on sight would let a reading that established nothing retire a verdict
	// some earlier reading established — 24REC-Q1's radius, which is the operator's question — and it is the
	// same bypass gates/seal-repair §2 P2 refused one artefact over: automatic republication IS the bypass.
	// So the appliance names the act and the operator takes it.
	if *repairRecord != "" {
		os.Exit(runRecordAnchorRepair(*repairRecord))
	}

	if err := os.MkdirAll(*runDir, 0o755); err != nil {
		log.Fatalf("scd: %v", err)
	}

	// THE BOOT SWEEP of the provisioning staging directory (OPEN-FINDINGS 24STAGE-P1,
	// gates/zeroize-staging/CONTRACT.md §3). BEFORE a mission is provisioned, because what may be sitting
	// there is a PRIOR mission's plaintext: provision_ingest.go os.Renames the ingested corpus onto
	// <staging>/corpus.db, and a run that died between that promote and its reopen leaves a decrypted
	// corpus on DURABLE storage with no destroyer anywhere in the product — no Close, no zeroize half, and
	// until this line, no sweep. It survived every subsequent restart, indefinitely, on a box whose threat
	// model is capture with power maintained (docs/00 §1).
	//
	// IT IS NOT `_ = `. The error is reported, naming what survived, because a sweep that cannot say it
	// failed is the shape this whole family of findings is about. It is deliberately NOT log.Fatalf: a
	// refusal to boot does not destroy the survivor either, and it converts a leak into an appliance that
	// can never come up — the worse version, exactly as the contract's anti-vacuity section warns for the
	// zeroize itself. Recorded as a builder decision in TODO-24STAGE-builder.md (D3/H-stg-2), because the
	// contract says "reported" and does not say which of the two.
	//
	// ...AND A PANIC IN THE SWEEP IS THAT log.Fatalf REACHED BY ANOTHER ROUTE (OPEN-FINDINGS 24STAGE-P5,
	// CONTRACT.md §9 obligation 9). The decision above was right and nothing observed it: measured on the
	// shipped binary, one sparse artefact under the staging path killed scd HERE — before the registry,
	// before /v1/status, before it BINDS — and under launchd KeepAlive that is a permanent crash loop with
	// the mission plaintext still readable, self-sustaining because the artefact that kills the process is
	// the one the process would have had to destroy to stop killing itself.
	//
	// The cost defect itself is fixed where it lives (services/knowledge/seal_db.go). What is fixed HERE is
	// the shape: this line called the destruction DIRECTLY, so it was the one destruction in the product
	// outside the composition that assembles the report — and core/cryptoshred's obligation 5 (a half that
	// DIES is a survivor, and the panic does not escape Shred) therefore did not cover the boot path at
	// all. Routing the sweep through the same one-half composition the zeroize uses is what makes
	// obligation 9 hold by MECHANISM rather than by the absence of the one bug we know about; it also gives
	// the boot sweep the INDEPENDENT observation (Gone) it has never had, so "the sweep returned nil" stops
	// being the only thing standing between a prior mission's plaintext and a new mission served over it.
	if *provisionStagingDir != "" {
		if serr := cryptoshred.Shred(knowledge.StagingHalf(*provisionStagingDir)); serr != nil {
			log.Printf("scd: BOOT SWEEP FAILED (24STAGE-P1) — a PRIOR mission's plaintext may still be readable "+
				"in the staging dir %q, and this box is about to serve a new mission over it: %v",
				*provisionStagingDir, serr)
		}
	}

	// THE SAME BOOT SWEEP FOR THE COMPUTE ROOT (CENSUS-TRACKB-SEAL-S1 §4), and it is here — beside the
	// staging sweep, before anything serves — because it is the same fact about the same volume: what may
	// be sitting under it is a PRIOR mission's plaintext.
	//
	// THIS IS THE HALF runDirs's per-run shred STRUCTURALLY CANNOT BE. That shred is a `defer`, and a
	// `defer` needs a normal return: a SIGKILL, a panic, an OOM or a `log.Fatalf` anywhere else in the
	// process leaves the run's generated code and scratch on durable storage with no destroyer at all. The
	// staging sweep above exists for the identical reason ("a run that died between that promote and its
	// reopen"), and it is the mechanism that made 24STAGE-P1 closable rather than merely narrower.
	//
	// UNCONDITIONAL, unlike the staging sweep's `!= ""` guard, because the compute root is not a flag an
	// operator may leave unset — it is derived from the run dir this process just created. There is always
	// one, so there is always something to sweep, and a sweep skipped on a blank box is a sweep that is not
	// there on the box that needed it. ShredStagingDir treats an absent directory as nothing to do.
	//
	// NOT log.Fatalf, for the reason written out at the staging sweep: a refusal to boot destroys nothing
	// either, and under launchd KeepAlive it is a permanent crash loop with the plaintext still readable
	// (24STAGE-P5).
	if serr := cryptoshred.Shred(knowledge.ComputeHalf(computeRoot(*runDir))); serr != nil {
		log.Printf("scd: BOOT SWEEP FAILED (CENSUS-TRACKB-SEAL-S1 §4) — a PRIOR run's COMPUTE plaintext (the "+
			"model-generated code and the job's scratch) may still be readable under %q, and this box is about "+
			"to serve over it: %v", computeRoot(*runDir), serr)
	}

	// THE SAME BOOT SWEEP FOR THE CODE-VERB MIRROR ROOT (`24CODE-P3` item 3, `gates/L3.9/CONTRACT.md`
	// `§Holes` item 2). Identical argument to the compute sweep immediately above, one root over: a
	// SIGKILLed scd never runs closeSession, so a prior session's Mirror — the model's own edits, under
	// codeRoot(*runDir) — survives on durable storage with no destroyer at all until this line.
	// Unconditional for the same reason: codeRoot is derived from the run dir this process just created,
	// not a flag an operator may leave unset.
	if serr := cryptoshred.Shred(knowledge.CodeMirrorHalf(codeRoot(*runDir))); serr != nil {
		log.Printf("scd: BOOT SWEEP FAILED (24CODE-P3 item 3) — a PRIOR code session's mirror (the "+
			"model's own edits) may still be readable under %q, and this box is about to serve over it: %v",
			codeRoot(*runDir), serr)
	}

	// The SAME sweep for the other place a prior mission's plaintext survives: its RAM scratch DEVICE
	// (24SWEEP-P1 + 24SWEEP-P2). OpenSealed already runs this before it attaches a new scratch, and that
	// call is the one that enforces the invariant — but it happens in a package with no logger, so until
	// this line a stuck orphan was reported to nobody. G-L23t names that precisely: "its only caller
	// (sealed_open.go:193-199) already discards the error list with a comment saying a logger will be wired
	// here. Nothing wires it." This is the wiring, at the boot seam that already has a logger, which is why
	// it needs no new exported API.
	//
	// Reported and NOT fatal, for the same reason as the staging sweep above: a box that refuses to boot has
	// not released the device either. A released orphan is logged too — a teardown the operator cannot see
	// is not one they can rely on (24SWEEP-P1 fix property 3), and on this box the first run of the fixed
	// sweep released 374 leaked devices that four earlier passes had measured and nothing had ever named.
	if swept, serrs := knowledge.SweepOrphanedScratch(); len(swept) > 0 || len(serrs) > 0 {
		if len(swept) > 0 {
			log.Printf("scd: boot sweep released %d orphaned mission scratch device(s) from a crashed "+
				"predecessor: %v", len(swept), swept)
		}
		// The wrapper says NOTHING about which of the two cases this is, and that is the change 24SWEEP-P3
		// forced: since the sweep declines to release a device something is USING, a note can now mean "a
		// prior mission's plaintext is still recoverable off it" OR "another appliance process appears to be
		// alive and serving off it" — opposite remedies. The error text distinguishes them; a wrapper that
		// asserted one over both would be a log line that is false half the time.
		for _, e := range serrs {
			log.Printf("scd: BOOT SWEEP left a RAM-backed mission scratch device attached (24SWEEP-P2 / "+
				"24SWEEP-P3) — the note says which, and what to do about it: %v", e)
		}
	}

	reg, err := capability.NewRegistry(filepath.Join(*runDir, "status.ledger"))
	if err != nil {
		log.Fatalf("scd: registry: %v", err)
	}

	// D0's one runtime capability: reporting the appliance's own status. Serving /v1/status
	// successfully is what exercises it — a real execution against real input, not a flag.
	statusCap, err := capability.New("status", func(_ context.Context, _ []byte) ([]byte, error) {
		return json.Marshal(reg.Status())
	})
	if err != nil {
		log.Fatalf("scd: %v", err)
	}
	if err := reg.Register(statusCap); err != nil {
		log.Fatalf("scd: %v", err)
	}

	// The knowledge store — the one file (docs/01 §7). 24WIRE-P1 provision-as-ignition: with a mission key,
	// the store is SEALED (ciphertext at rest, RAM-scratch working copy, authenticated record anchor); with
	// no key, the box stays in the honest COLD state — an unsealed empty store, not a faked seal. The two
	// paths are explicit; there is NO defaulted seal-that-does-nothing (v2 antipattern #1).
	var store *knowledge.Store
	var sealed *knowledge.SealedStore
	// The SE-custody halves of the crypto-shred (EMPTY in PBKDF2 mode); composed with the mission's
	// working-plaintext half into the zeroize effect below.
	var keyHalves []cryptoshred.Half
	// The store file this box can hand the operator a record-repair command for — empty until the branch
	// below establishes that this mission is unsealed (24REC-P15; see the server field's own comment for
	// why a sealed mission gets no command rather than one that cannot work).
	recordRepairStore := ""
	// custody/bootMissionID are handlePosture's own fields (gates/posture), set by the SAME branch
	// below that decides recordRepairStore — one vocabulary, not two independently-derived ones.
	custody := ""
	bootMissionID := ""
	storePath := filepath.Join(*runDir, "store.db")

	// THE SINGLE-INSTANCE STORE LOCK (hardening arc STEP 1, the open HIGH; 24RETR-P5's own corruption
	// trace, this repo's CLAUDE.md). Acquired BEFORE either store-open branch below and BEFORE any
	// write to storePath — a second `scd` against the same store must never reach far enough to open
	// it, let alone write to it. LOCK_NB: a second instance fails LOUD AND IMMEDIATELY, never waits.
	//
	// The defer is registered HERE, before any other defer this function will register that touches
	// the store (the sealed-store Close/seal below, or the plain store.Close in the COLD branch) — Go
	// defers run LIFO, so registering first is what guarantees this one runs LAST: the lock is held
	// through the entire seal, released only once the seal (or the plain Close) has already run,
	// exactly as 1a requires ("held through sealing, released only after the seal completes").
	storeLock, lockErr := knowledge.AcquireStoreLock(storePath)
	if lockErr != nil {
		var held *knowledge.StoreLockHeldError
		if errors.As(lockErr, &held) && held.HolderPID != 0 {
			log.Printf("scd: REFUSING TO BOOT — store %q is already open by process pid %d. Two "+
				"processes writing the same store.db is the exact mechanism 24RETR-P5's corruption "+
				"traced (bootout does not block until scd has actually exited; a relaunch inside that "+
				"window used to spawn a second scd against the same store). This process is exiting "+
				"%d rather than proceeding — it did NOT open the store, and the pid above is still "+
				"serving it.", storePath, held.HolderPID, exitStoreLocked)
		} else {
			log.Printf("scd: REFUSING TO BOOT — could not acquire the exclusive lock on store %q: %v. "+
				"This process is exiting %d rather than proceeding.", storePath, lockErr, exitStoreLocked)
		}
		os.Exit(exitStoreLocked)
	}
	defer func() { _ = storeLock.Release() }()

	// SE custody is the shipped DEFAULT (24WIRE-P1 part 2): unless -se-custody was set explicitly, a
	// signed bundle claiming the keychain entitlement gets Secure-Enclave custody and a dev binary gets
	// the PBKDF2 interim. ClaimsKeychainEntitlement reads our OWN signing info — no keychain request, so
	// no AMFI SIGKILL. The choice is logged; it is never silent (provisionSealedStore then makes an
	// SE request MANDATORY, gates/L2.3 g-l23j — no PBKDF2 fallback).
	//
	// IT IS DETERMINED BEFORE THE BRANCH BECAUSE IT IS PART OF THE BRANCH CONDITION (24WIRE-P1 gap A).
	// The sealed path used to be entered on `*missionKeyFile != ""` alone, and that gate is WRONG for SE:
	// in SE mode provisionSealedStore does not read the key file at all — the SE key is the root of trust
	// (provision.go, "keyFile is not read in this mode"). So a signed bundle launched with --se-custody
	// and no -mission-key-file fell through to the COLD open and served an unsealed store, which is the
	// one state SE custody exists to prevent: the operator provisions a corpus, and the boot sweep
	// (24STAGE-P1) takes it on the next restart because nothing was ever encrypted into store.db.
	seCustodyExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "se-custody" {
			seCustodyExplicit = true
		}
	})
	claims, claimErr := seal.ClaimsKeychainEntitlement()
	effectiveSECustody, custodyReason := seal.ChooseSECustody(seCustodyExplicit, *seCustody, claims, claimErr)
	// Enter the sealed path on EITHER trigger: operator-supplied key material, or SE custody being active.
	// In SE mode *missionKeyFile is passed through unread, so "" is safe.
	if *missionKeyFile != "" || effectiveSECustody {
		var perr error
		log.Printf("scd: DEK custody — %s", custodyReason)
		// Silent-brick observability: an expired provisioning profile makes SE custody fail catastrophically
		// on an air-gapped box. We cannot prevent every failure, but we turn it from silent into diagnosed —
		// read the profile expiry and warn; near-expiry gives advance notice to re-provision. No profile = dev.
		if expiry, pxerr := seal.ProvisioningProfileExpiry(); pxerr == nil {
			switch seal.ClassifyProfileExpiry(expiry, time.Now(), 30*24*time.Hour) {
			case seal.ProfileExpired:
				log.Printf("scd: WARNING — provisioning profile EXPIRED on %s; Secure-Enclave custody will fail, re-provision required", expiry.Format("2006-01-02"))
			case seal.ProfileNearExpiry:
				log.Printf("scd: WARNING — provisioning profile expires %s; re-provision this box before then to avoid an SE-custody brick", expiry.Format("2006-01-02"))
			}
		} else if !errors.Is(pxerr, seal.ErrNoProfile) {
			log.Printf("scd: could not read provisioning profile expiry: %v", pxerr)
		}
		store, sealed, keyHalves, perr = provisionSealedStore(storePath, *missionKeyFile, *missionID, effectiveSECustody)
		if perr != nil {
			// AND IF THERE IS A WAY BACK THAT KEEPS THE MISSION, THE BOX NAMES IT AS A COMMAND (24SPILL-P29,
			// gates/seal-repair §3.5). It is printed BEFORE the refusal because log.Fatalf does not return, and
			// that Fatalf line is frozen by two mutants (gates/L2.3 g-l23j-refusal-half-provisions requires it
			// verbatim; gates/seal-absence g-abs-d replaces it) — so the act is emitted beside it rather than
			// folded into it. ⭐ A REFUSAL THAT NAMES A CAUSE AND NO ACT IS HOW A FAIL-CLOSED BECOMES A BRICK,
			// and r64's correction to that law is that naming an act is not the same as the act WORKING.
			nameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)
			// Fail-closed: a mission we cannot seal is not served (no unsealed fallback — G-L23h guards this).
			log.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)
		}
		log.Printf("scd: mission %q provisioned — store SEALED at rest (24WIRE-P1)", *missionID)
		// handlePosture's own vocabulary (gates/posture CONTRACT.md): named from effectiveSECustody,
		// the SAME decision that chose the sealing mechanism above — never re-derived.
		if effectiveSECustody {
			custody = "se"
		} else {
			custody = "pbkdf2"
		}
		bootMissionID = *missionID
		// 🚨 AND THE SEAL'S VERDICT IS NOT DISCARDED (OPEN-FINDINGS 24SPILL-P39, gates/seal-space §2 P2 and
		// §3.5). This was `defer func() { _ = sealed.Close() }()`, and that one underscore was the whole
		// delivery: SealedStore.Close is where the mission is sealed, shredded and torn down, and its joined
		// answer — the commitment, the record checkpoint, the generation, the corpus attestation, the image
		// certification, the WAL fold-in, and now whether the ciphertext landed at all — arrived here and
		// stopped. docs/00 §3: "The system reports its own truth." A shutdown that did not seal is a fact
		// about this mission that only this process knows.
		defer func() { shutdown.sealReported(*missionID, storePath, sealed.Close()) }() // seals working DB back to ciphertext, scrubs RAM scratch
	} else {
		var oerr error
		store, oerr = knowledge.Open(storePath)
		if oerr != nil {
			log.Fatalf("scd: store: %v", oerr)
		}
		log.Printf("scd: no mission key — honest COLD state (unsealed store; supply -mission-key-file to seal, 24WIRE-P1)")
		defer func() { _ = store.Close() }()
		// handlePosture's own vocabulary: the cold branch's custody, and no mission is open in any
		// sense -mission-id's "default" sentinel could stand in for (gates/posture CONTRACT.md).
		custody = "unsealed"
		// AND ON THIS BOX THE RECORD REPAIR IS PERFORMABLE, SO THE REFUSALS BELOW MAY HAND IT OVER
		// (24REC-P15, gates/record-fault-performable-act). It is set HERE — inside the branch that decided
		// what kind of store this is — rather than derived later from `sealed == nil`, so that the fact the
		// two channels publish is the fact this line established.
		recordRepairStore = storePath
	}

	// Mint the per-run capability token (docs/07 §2). It is written to .run/token BEFORE .run/address
	// so run.sh's wait-for-address guarantees a reader that sees the address also sees the token.
	token, err := mintToken()
	if err != nil {
		log.Fatalf("scd: token: %v", err)
	}
	if err := os.WriteFile(filepath.Join(*runDir, "token"), []byte(token+"\n"), 0o600); err != nil { // #nosec G306 -- owner-only by intent
		log.Fatalf("scd: writing token: %v", err)
	}

	s := &server{reg: reg, token: token, provisionStagingDir: *provisionStagingDir, loadoutPath: *loadoutFile, runDir: *runDir, recordRepairStore: recordRepairStore, custody: custody, missionID: bootMissionID}
	s.store.Store(store)                // the cold served store, swappable by a provision/ingest reopen (Q2). MISSION-ONLY.
	s.loadout.Store(&router.Manifest{}) // honest empty roster for an unprovisioned box (24ROSTER-P1 G-ROST-b)
	// 24ROSTER-P1 (G-ROST-a): a box booted with SC_LOADOUT already routes every /v1/ask through that
	// loadout (wireVerbs/wireCompute read the same env var) — the roster DISPLAY must reflect it from the
	// first request too, not only after a later /v1/provision/refresh (Q2) reopens it. Reuses the exact
	// validated-manifest/read seam provision_refresh_dark.go already owns (rosterManifestFromLoadout)
	// rather than re-deriving the parse; a malformed SC_LOADOUT is left to wireVerbs's own log.Fatalf,
	// so this never diverges from the routing boot path's own failure action (CONTRACT.md Holes).
	if loadoutPath := os.Getenv("SC_LOADOUT"); loadoutPath != "" {
		if served, lerr := rosterManifestFromLoadout(loadoutPath); lerr == nil {
			s.loadout.Store(&served)
		} else {
			log.Printf("scd: SC_LOADOUT=%s set but could not populate served roster at boot: %v", loadoutPath, lerr)
		}
	}

	// The appliance's own documentation (docs/00 §6, self-knowledge corpus arc, step 2). A SEPARATE,
	// plain (non-atomic) store — never provisioned, never reopened, never a zeroize half (self_knowledge.go).
	s.selfStore = openSelfKnowledgeStore()
	if s.selfStore != nil {
		defer func() { _ = s.selfStore.Close() }()
		// A3 (ops/CAMPAIGN-2026-09-10.md, ticket #7): the routing gate's fixed identity set, queried
		// from the store itself rather than hand-copied — see applianceDocIDs' own doc comment.
		ids, ierr := s.selfStore.DistinctDocIDs(context.Background())
		if ierr != nil {
			log.Printf("scd: self-knowledge doc identity: %v (A3's cross-store routing gate will never "+
				"match this boot — appliance questions will not ground, the same safe default as no "+
				"self-knowledge store at all)", ierr)
		} else {
			s.applianceDocIDs = ids
			log.Printf("scd: self-knowledge doc identity set: %d doc(s)", len(ids))
		}
	}

	// 24REC-P5: CHECK THE RECORD BEFORE SERVING IT. This is the appliance asking its own audit trail
	// whether it is intact — the first production call of VerifyRecord in this tree. A genuinely cold store
	// (no rows, no anchor, never keyed) attests, so a fresh box is not penalised for being new; a record
	// whose chain is broken, whose rows were removed under a surviving anchor, or whose anchor was dropped
	// is refused on the surfaces that would otherwise serve it as fact (recordBacked).
	s.attestRecord(context.Background(), store)

	// 24SPILL-P30: AND TELL THE OPERATOR IF THE CITING PATH'S INDEX HAD TO BE PUT RIGHT. The open of a sealed
	// mission has already checked, repaired and re-verified it (services/knowledge, gates/corpus-index); this
	// is where that verdict reaches a human. Beside attestRecord because both are the same act — the
	// appliance saying what it found when it picked this store up.
	s.reportCorpusIndex(store)

	// A2-fix-3b STEP 2: the question-entity guard's corpus-scale twin census primes at the SAME seam,
	// for the same reason — this IS the store the guard will run against for the rest of this process.
	s.primeLowercaseCensus(context.Background(), store)

	// Q2 (24PROV-P1): how a provision/ingest reopens the SERVED store in THIS process. A SEALED mission
	// re-seals the ingested corpus into its at-rest store (the seal survives the swap) and shreds the
	// plaintext staging; an UNSEALED mission serves the ingestion-written corpus file directly. Either way
	// the corpus content comes from the SEPARATE ingestion program's file — the serving process never
	// gains an in-process corpus write path (G2.2b).
	if sealed != nil {
		sealedStore := sealed
		s.reopenStore = func(stagingCorpusPath string) (*knowledge.Store, error) {
			st, rerr := sealedStore.ReopenCorpus(stagingCorpusPath)
			if st == nil {
				return nil, rerr // the swap did NOT happen: the old store is untouched and still serving
			}
			// PAST THIS POINT THE SWAP HAS COMMITTED. A non-nil store with a non-nil error is the honest
			// shape of "the new corpus is serving AND some mission plaintext survived the swap" — the
			// caller publishes the store and still refuses to call the ingest clean.
			//
			// The plaintext staging corpus (basename corpus.db) must not survive at rest for a sealed
			// mission — it has already been copied onto the RAM-scratch working DB and sealed at rest
			// (docs/00 §3). Its destruction returns an error naming what was still there, and that error
			// is no longer dropped (OPEN-FINDINGS 24ZERO-P3): this call site used to be a bare
			// `knowledge.ShredCorpusFile(stagingCorpusPath)` with no value to ignore, so a staging corpus
			// that could not be unlinked left the mission's content readable in the clear on durable
			// storage while /v1/provision/ingest answered {"ingested":true}.
			if serr := knowledge.ShredCorpusFile(stagingCorpusPath); serr != nil {
				rerr = errors.Join(rerr, fmt.Errorf("the served store WAS reopened, but the plaintext staging "+
					"corpus survived its shred — the mission's content is readable at rest: %w", serr))
			}
			return st, rerr
		}
	} else {
		s.reopenStore = func(stagingCorpusPath string) (*knowledge.Store, error) {
			// Carry the append-only record from the currently-served store into the freshly-ingested corpus
			// (24PROV-P2): an unsealed reopen that opened the corpus file alone would drop "what the system
			// has done", reading as a cold appliance. Fail-closed — the old store keeps serving on error.
			// MISSION-ONLY (self-knowledge corpus arc, step 2): reopen only ever targets `s.store`; the
			// self-knowledge store is never reopened by anything, per docs/00 §6.
			return knowledge.ReopenUnsealed(stagingCorpusPath, s.store.Load())
		}
	}

	// 24ZERO-P1: wire the operator zeroize surface when an operator pubkey is provided AND a mission is
	// sealed (an unsealed cold box has nothing to crypto-shred). The shred effect is the sealed store's
	// Zeroize — destroy the mlock'd mission key + scrub the working plaintext (L2.3 crypto-shred). The
	// shell gates it behind a valid Zeroize-gate operator grant (services/operator).
	if *opPubFile != "" {
		// BOUNDED BEFORE IT IS ATTEMPTED (gates/bounded-read/CONTRACT.md §1 site 5, BR-3). This read is in
		// `package main` on the BOOT PATH, so NO GATE IN THE TREE CAN CALL IT — BR-3 (the one home) is the only
		// obligation that carries it, and the contract says so out loud rather than leaving it looking observed.
		// It asks the same question the four reads a gate CAN reach ask, in the same place.
		pub, rerr := artefact.ReadWhole(*opPubFile, artefact.ControlFileMax)
		if rerr != nil {
			log.Fatalf("scd: read operator pubkey %q: %v", *opPubFile, rerr)
		}
		if len(pub) != ed25519.PublicKeySize {
			log.Fatalf("scd: operator pubkey must be %d raw bytes, got %d", ed25519.PublicKeySize, len(pub))
		}
		if sealed == nil {
			// Cold box: no sealed mission to shred, so the zeroize trigger has nothing to destroy. But
			// OP-ACCESS needs only the operator key (it is not zeroize) — arm an op-access-capable shell
			// with a nil shred. Zeroize on this shell returns ErrNothingToShred (an honest error, never a
			// panic); EngageOpAccess works. (24OPACC-P1)
			s.opShell = operator.NewShell(pub, nil)
			log.Printf("scd: operator op-access trigger ARMED (24OPACC-P1) — /v1/operator/op-access accepts a signed OpAccess grant; zeroize has nothing to shred on a cold box (501)")
		} else {
			// The COMPLETE crypto-shred, as ONE composition over THREE halves (OPEN-FINDINGS 24ZERO-P3,
			// gates/zeroize-plaintext/CONTRACT.md §3): the persistent SE key and the wrapped-DEK blob, so
			// the DEK cannot be re-derived, AND the mission's WORKING PLAINTEXT — the decrypted store on
			// the RAM scratch, which is the mission itself in the clear. In PBKDF2 mode the two key halves
			// are absent (the operator's key material lives outside the box and only they can destroy it,
			// which is logged below), so the shred is the plaintext half ALONE — genuinely attempted,
			// independently observed, honestly reported.
			//
			// WHAT THIS REPLACED, AND WHY THE THIRD HALF IS NOT OPTIONAL. What stood here was
			// `sealed.Zeroize()` — a call with NO RETURN VALUE — above `if keyShred != nil { return
			// keyShred() }; return nil`, under a comment saying the plaintext scrub "cannot fail". It can,
			// and the prover ran it: SealedDB.Scrub returned over a real RAM-backed mission scratch whose
			// /Volumes/sc-*/work.db was 61440 bytes with the mission canary in it. The discipline 24ZERO-P2
			// installed is "its error is never discarded" — a rule about ERROR VALUES that could never
			// reach a function returning none. In PBKDF2 mode that made this closure `return nil`
			// UNCONDITIONALLY over the one step nothing observed.
			//
			// The composition's error is returned UNCHANGED: it is a core/cryptoshred refusal naming the
			// halves that survived, the shell surfaces it (gates/operator G-OP-e), and
			// handleOperatorZeroize turns it into a 500 that names them rather than {"zeroized":true}.
			shredHalves := append([]cryptoshred.Half{}, keyHalves...)
			shredHalves = append(shredHalves, sealed.ShredHalf())
			// THE FOURTH HALF (OPEN-FINDINGS 24STAGE-P1): the PROVISIONED STAGING CORPUS. The three halves
			// above are a complete and correct composition — the prover ran all three and they work — over a
			// text that was short by one. `os.Rename` puts the ingested corpus on DURABLE storage at
			// <staging>/corpus.db, and until this line no half named it: cryptoshred.Shred answered <nil>
			// with Survived=[], /v1/operator/zeroize answered 200 {"zeroized":true}, and the mission's
			// document text was still readable at the staging path in the SAME run that correctly destroyed
			// the RAM scratch. A configured staging dir with no half IS the finding, so the half is added
			// whenever one is configured — never conditioned on whether an ingest has happened, because the
			// promote that leaves the corpus there is the event nothing else observes.
			if *provisionStagingDir != "" {
				stagingHalf := knowledge.StagingHalf(*provisionStagingDir)
				// D-18 (gates/code/CONTRACT.md Amendment round 32/r66, 24CODE-P41, D-C8): the sixth
				// lever, at the identical relative placement zeroizeShredPause uses for the code-mirror
				// half below -- after this half's own Destroy() has returned, before its Gone() walk
				// runs. Unlike the code-mirror half, actMu is NOT acquired here: obligation 1 narrows
				// actMu to the code-mirror half alone, so G-CODEar drives a concurrent openWorkspace
				// through this exact window to prove the `zeroizing` flag (not a lock) is what refuses
				// it. s.codeAgent is checked HERE, inside the closure, for the same reason the
				// code-mirror wrap below is: wireCode() runs after this block in main()'s own boot order.
				realStagingGone := stagingHalf.Gone
				stagingHalf.Gone = func() (bool, error) {
					if s.codeAgent != nil {
						s.codeAgent.zeroizeStagingPause()
					}
					return realStagingGone()
				}
				shredHalves = append(shredHalves, stagingHalf)
			}
			// THE FIFTH HALF (CENSUS-TRACKB-SEAL-S1 §4): the COMPUTE working root. The fourth half's own
			// comment above is the argument, one writer over: the compute root holds the model-generated
			// code and the job's scratch, both mission-derived by core/opaque's definition, on the same
			// durable device as the sealed store — and until this line no half named it, so
			// /v1/operator/zeroize answered 200 {"zeroized":true} with Survived=[] in a run that correctly
			// destroyed everything else. docs/00 §3 promises "one zeroize renders the whole workspace
			// unrecoverable"; four halves made that sentence false for anyone who had run COMPUTE.
			//
			// UNCONDITIONAL for the same reason as the boot sweep: the root is derived, not configured.
			// Never conditioned on whether a compute has actually run, because the run that leaves plaintext
			// behind is by definition the one that did not finish telling anyone.
			shredHalves = append(shredHalves, knowledge.ComputeHalf(computeRoot(*runDir)))
			// THE SIXTH HALF (`24CODE-P3` item 3): the CODE-VERB MIRROR ROOT. The fifth half's own comment
			// above is the argument, one root over: codeRoot() holds every code session's Mirror — the
			// model's own edits, mission-adjacent by the identical core/opaque argument — on the same
			// durable device, and until this line no half named it, so /v1/operator/zeroize answered 200
			// {"zeroized":true} with Survived=[] in a run that left an open session's edits fully readable.
			// Unconditional for the same reason as the fifth half: the root is derived, not configured.
			mirrorHalf := knowledge.CodeMirrorHalf(codeRoot(*runDir))
			// D-13 (gates/code/CONTRACT.md Amendment round 23, 24CODE-P37/D-C5): wrap this half's own
			// Destroy and Gone so the pause lever fires at the exact point after its Destroy has
			// returned but before its Gone walk runs. The LIVE composition's own zeroizeShredPause is a
			// no-op, so this wrapping is unobservable outside a //go:build gate build. s.codeAgent is
			// checked HERE, inside the closure, rather than once at wiring time: wireCode() (which sets
			// it) runs AFTER this block (main.go's own boot order, line ~1087), so s.codeAgent is still
			// nil at this point in main().
			// D-18 (gates/code/CONTRACT.md Amendment round 32/r66, 24CODE-P41, D-C8): actMu is now
			// acquired HERE, immediately before this half's own Destroy runs, rather than held from
			// endSessionForZeroize's own return -- narrowing its span to only this half (obligation 1).
			realDestroy := mirrorHalf.Destroy
			mirrorHalf.Destroy = func() error {
				if s.codeAgent != nil {
					s.codeAgent.actMu.Lock()
				}
				return realDestroy()
			}
			realGone := mirrorHalf.Gone
			mirrorHalf.Gone = func() (bool, error) {
				if s.codeAgent != nil {
					s.codeAgent.zeroizeShredPause()
				}
				// actMu stays held past this call -- shredEffect's own defer (clearZeroizing) releases
				// it only once cryptoshred.Shred(shredHalves...) has fully returned, so there is no
				// window where the `zeroizing` flag is already false but actMu (or the reverse) is not.
				return realGone()
			}
			shredHalves = append(shredHalves, mirrorHalf)
			// `24CODE-P19` (D-11): end any open Code session FIRST, before the shred's own walk runs.
			// `endSessionForZeroize` closes the session's Mirror (`m.closed = true`, its root emptied)
			// under the SAME actMu a task mid-turn holds no lock across — so a write that was going to
			// land in that Mirror after this point now refuses (`Mirror.WriteFile`'s own closed check)
			// instead of recreating what the shred below removes. `24CODE-P28` (G-CODEag): unlike the
			// ordinary HTTP close (which refuses outright on an operator-direct check in flight, G-CODEaf,
			// frozen), zeroize cannot simply refuse — it WAITS for either an operator-direct check or a
			// task's own run_check already in flight to exit (bounded by the jail's own wall limit) before
			// tearing the session down, never racing or skipping it. nil-checked: a production boot with
			// no CODE loadout never wires `s.codeAgent` at all.
			//
			// `24CODE-P37` (D-C5, D-13) narrowed by `24CODE-P41`/`D-18` (D-C8): actMu is held only
			// around the code-mirror half's own Destroy and Gone (wrapped above) — not across the
			// sealed/staging/compute halves before it, and not past this call's own return otherwise. A
			// concurrent `openWorkspace` during those earlier halves is excluded by the `zeroizing` flag
			// (set in `endSessionForZeroize`, cleared only once `cryptoshred.Shred` has fully returned,
			// below) instead of by holding the lock across work that does not touch `codeRoot()` at all.
			// Before `D-13`, actMu released the instant `endSessionForZeroize` returned, so a brand-new
			// `openWorkspace` call could register into `codeRoot()` while this same root's shred walk
			// was still in flight (24CODE-P36, measured 91-93%/1800 real concurrent trials); before
			// `D-18`, actMu was held across the whole shred, so every call blocked for the full duration
			// of halves it did not need to exclude against (24CODE-P41, measured ~0.6s/GiB).
			shredEffect := func() error {
				if s.codeAgent != nil {
					s.codeAgent.endSessionForZeroize()
					// D-18 (24CODE-P41, D-C8): clearZeroizing fires once Shred has fully returned -- by
					// then the code-mirror half's own Destroy wrapper above has already locked actMu and
					// held it through Gone, so this both clears the flag and releases actMu in one hold.
					defer s.codeAgent.clearZeroizing()
				}
				return cryptoshred.Shred(shredHalves...)
			}
			if len(keyHalves) == 0 {
				log.Printf("scd: zeroize is PBKDF2-mode — the box destroys the in-memory key and the working plaintext (observed), but true crypto-shred also needs the OPERATOR to destroy the key material file (outside the box). Use -se-custody for a genuine box-only crypto-shred.")
			}
			s.opShell = operator.NewShell(pub, shredEffect)
			log.Printf("scd: operator zeroize trigger ARMED (24ZERO-P1) — /v1/operator/zeroize accepts a signed Zeroize grant")
		}
	}
	// Wire the verb engine. In production this is a no-op (s.verbs stays nil → honest 501); under
	// //go:build gate it injects the fixture engine so the real pipeline streams a grounded answer.
	s.wireVerbs()

	// Swap the veto's LEXICAL stub for the meaning-aware NLI specialist, when the operator has provisioned
	// its four artifacts (docs/design/meaning-aware-veto.md). The lexical veto decides support by token
	// overlap, so a claim the corpus genuinely states IN OTHER WORDS is refused and comes back ungrounded;
	// the specialist decides it by entailment, which is the relation the veto was always specified against.
	//
	// TWO SOURCES, AND THE SIGNED ONE WINS. The pins come from the loadout's `entail` block when it carries
	// one — the operator's attestation, arriving by the same signed document as the weights — and only
	// otherwise from SC_ENTAIL_* boot-hashing, which is the developer/gate path. Neither present means the
	// appliance runs the lexical veto exactly as before: the unprovisioned box has no half-wired state.
	//
	// FAIL-OPEN HERE IS SAFE, AND IT IS SAFE FOR ONE SPECIFIC REASON: the direction the fallback moves in.
	// The lexical veto is STRICTER than the specialist, so an activation that fails degrades to REFUSING
	// claims it would otherwise have admitted — answers come back ungrounded, which docs/01 §7 says is an
	// honest thing for this appliance to say. It never degrades toward admitting one, so a failure here
	// cannot mint a `measured` citation. That asymmetry is why this logs and continues rather than exiting;
	// a veto whose failure mode was the other way round would have to fail closed.
	activateEntail()
	// Same posture, one stage later in the funnel: nil/unprovisioned means the fused RRF order is served
	// unreranked (24RETR-P3 review §3/P4) — an honest degraded state, not a trust-path failure the way an
	// entail activation failure would be, since the reranker only reorders, never grounds.
	activateRerank()
	// Wire the compute engine. Same posture: nil unprovisioned (honest 501); under //go:build gate it
	// injects a scripted code model behind the REAL sandbox so the pipeline streams a `computed` answer.
	s.wireCompute()
	// Wire the CODE verb's engine (BUILD-QUEUE Q-L3.9 step 2). Same posture: nil unprovisioned (honest
	// 501); under //go:build gate it injects a scripted 3-turn fixture model behind the REAL tool
	// registry and jail.
	s.wireCode()

	mux := http.NewServeMux()
	// /v1/status is the tokenless liveness carve-out (docs/07 §2): the health dot and recovery shell
	// need it BEFORE the app has read a token. It carries the wire version but is NOT behind auth.
	mux.HandleFunc("/v1/status", requireMethod(http.MethodGet, s.withWireVersion(s.handleStatus)))
	// The authenticated product surface (docs/07 §2: every read but /v1/status requires the token).
	mux.HandleFunc("/v1/wire", s.product(s.handleWire))
	mux.HandleFunc("/v1/roster", requireMethod(http.MethodGet, s.product(s.handleRoster)))
	// What this appliance is running: models with their recorded provenance, and component versions
	// (inventory.go). Read-only, GET only, token required like every other product read.
	mux.HandleFunc("/v1/inventory", requireMethod(http.MethodGet, s.product(s.handleInventory)))
	mux.HandleFunc("/v1/library", requireMethod(http.MethodGet, s.product(s.handleLibrary)))
	// /v1/posture (H-L57-1 P2/P9, gates/posture): the rail/strip's custody-network-mission-id read-model.
	// Behind the token like every read but /v1/status (docs/07 §3: "custody posture and a mission id do
	// not belong on an unauthenticated route") — NO liveness carve-out.
	mux.HandleFunc("/v1/posture", requireMethod(http.MethodGet, s.product(s.handlePosture)))
	// The two surfaces DRAWN FROM THE RECORD are behind recordBacked as well as the token (24REC-P5): a
	// record that does not attest is not served as fact. /v1/roster and /v1/library above are not — they
	// read the loadout and the corpus, and an operator diagnosing a tampered box still needs them.
	mux.HandleFunc("/v1/worthalook", s.product(s.recordBacked(s.handleWorthALook)))
	mux.HandleFunc("/v1/transparency", requireMethod(http.MethodGet, s.product(s.recordBacked(s.handleTransparency))))

	// The operator privileged surface (24ZERO-P1): a signed operator grant crypto-shreds the mission.
	// Behind the per-run token (s.product) like every write, AND behind the operator's ed25519 grant
	// (services/operator gate-match + verify). Nil shell → honest 501 (no armed trigger).
	mux.HandleFunc("/v1/operator/zeroize", s.product(s.handleOperatorZeroize))
	mux.HandleFunc("/v1/operator/op-access", s.product(s.handleOperatorOpAccess))

	// The write surface (docs/07 §3): the verbs and provision, all behind the SAME per-run-token
	// middleware (s.product) — a missing/wrong token is a legible 401 (never 200 fail-open, never 403).
	//
	// Ask and Report are BUILD-QUEUE Phase 2: behind auth, handleAsk/handleReport run the grounded
	// streaming pipeline when a verb engine is wired (docs/07 §3-§4, docs/08 §3). In production the
	// engine is nil (the LIVE Ollama provider is deferred, docs/08 §2), so they fall through to the
	// honest 501 — absence, not a fabricated answer (docs/04 #11/#12). Under //go:build gate the
	// fixture engine is wired and they stream a real grounded answer of record.
	//
	// AND behind recordBacked (24REC-P5): each of these verbs now APPENDS its answer of record before it
	// serves it, so a box whose record does not attest must not keep extending it. Doing recordable work
	// into a trail that cannot be read as fact is how a tampered record becomes a plausible one.
	mux.HandleFunc("/v1/ask", s.product(s.recordBacked(s.handleAsk)))
	mux.HandleFunc("/v1/report", s.product(s.recordBacked(s.handleReport)))
	// Compute is BUILD-QUEUE Phase 3: behind auth, handleCompute runs the code-gen → sandbox →
	// computed-envelope pipeline when a compute engine is wired (docs/07 §3-§4, docs/01 §8). In
	// production the engine is nil unless a loadout is provisioned (the LIVE Ollama code provider is
	// deferred, docs/08 §2), so it falls through to the honest 501. Under //go:build gate the fixture
	// engine is wired and it streams a real `computed` answer over a genuinely sandboxed run.
	mux.HandleFunc("/v1/compute", s.product(s.recordBacked(s.handleCompute)))
	// CODE (L3.9/L5.8): behind auth, workspace/task/close run the register-tools -> bound-agent-loop ->
	// record -> envelope pipeline when a code engine is wired (docs/design/L3.9-L5.8-code-surface.md,
	// docs/07 "Code (L3.9/L5.8)"). In production the engine is nil unless a loadout is provisioned, so
	// these fall through to the honest 501. /v1/code/task is recordBacked for the same reason compute is
	// — it extends the append-only record (C9) and must not do so while the trail cannot attest.
	mux.HandleFunc("/v1/code/workspace", s.product(s.handleCodeWorkspace))
	mux.HandleFunc("/v1/code/task", s.product(s.recordBacked(s.handleCodeTask)))
	mux.HandleFunc("/v1/code/close", s.product(s.handleCodeClose))
	// The five routes 24CODE-P3 item 1 names (gates/code/CONTRACT.md Amendment 2026-10-12, G-CODEh-l):
	// status, an operator-direct check, the file pane, and the operator's own apply/revert act (C6).
	// Not recordBacked — none of them yet append to the record (H-code-g: the record's apply/revert
	// row shape is not named anywhere in docs/ yet; /v1/code/check is an operator-direct read, like
	// /v1/code/workspace, never gated behind the append-only record either).
	mux.HandleFunc("/v1/code", requireMethod(http.MethodGet, s.product(s.handleCodeStatus)))
	mux.HandleFunc("/v1/code/check", s.product(s.handleCodeCheck))
	mux.HandleFunc("/v1/code/file", requireMethod(http.MethodGet, s.product(s.handleCodeFile)))
	mux.HandleFunc("/v1/code/apply", s.product(s.handleCodeApply))
	mux.HandleFunc("/v1/code/revert", s.product(s.handleCodeRevert))
	// /v1/provision/{ingest,refresh,dark} are WIRED (Phase 4): token-gated. ingest spawns the separate
	// ingestion program; refresh atomically swaps the loadout; dark acknowledges end-of-provisioning.
	mux.HandleFunc("/v1/provision/ingest", s.product(s.handleProvisionIngest))
	mux.HandleFunc("/v1/provision/progress", s.product(s.handleProvisionProgress))
	mux.HandleFunc("/v1/provision/refresh", s.product(s.handleProvisionRefresh))
	mux.HandleFunc("/v1/provision/dark", s.product(s.handleProvisionDark))

	// Loopback only, never 0.0.0.0 (docs/05 §4). Ephemeral port: a hardcoded one would collide with a
	// developer's other instance, and the gate reads .run/address rather than guessing.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("scd: listen: %v", err)
	}

	addr := "http://" + ln.Addr().String()
	if err := os.WriteFile(filepath.Join(*runDir, "address"), []byte(addr+"\n"), 0o644); err != nil { // #nosec G306
		log.Fatalf("scd: writing address: %v", err)
	}
	if err := appendPID(filepath.Join(*runDir, "pids"), os.Getpid()); err != nil {
		log.Fatalf("scd: writing pids: %v", err)
	}

	srv := &http.Server{Handler: mux}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	log.Printf("scd: serving app API at %s (wire %s, pid %d)", addr, wire.Version(), os.Getpid())
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatalf("scd: serve: %v", err)
	}
	// main is returning normally, so the deferred close below this line — and the verdict defer beneath IT,
	// registered above everything — may take this process's exit status (24SPILL-P39 (P-c)). A panic reaches
	// this point too, but never through this statement, which is exactly the distinction shutdownVerdict.exit
	// is asked to make.
	shutdown.normal = true
}

// mintToken returns a fresh random per-run token (docs/07 §2). 32 bytes of crypto/rand, hex-encoded:
// unguessable, and re-minted every run so a leaked token dies with the process.
func mintToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("reading random token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// requireMethod refuses any request that is not `method` with a 405, before `h` ever runs. L5.7's
// System surface (docs/design/L5.7-unified-shell.md P8) reads /v1/status, /v1/roster, /v1/library, and
// /v1/transparency and claims "no control on this surface mutates anything" — a claim the SwiftUI client
// alone cannot make true; the wire itself must refuse the mutation (gates/L5.7 G-L57-e).
func requireMethod(method string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			http.Error(w, "method not allowed: this route is read-only ("+method+")", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

// withWireVersion stamps X-Wire-Version on the response (docs/07 §1: every manifest-governed response
// carries the version). It does NOT enforce auth — used for /v1/status, the tokenless carve-out.
func (s *server) withWireVersion(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Wire-Version", wire.Version())
		h(w, r)
	}
}

// product wraps a handler with the two floor invariants of the authenticated surface: the wire
// version is stamped, and the per-run token is REQUIRED (docs/07 §2). A missing/wrong token is a
// legible 401 — never a 200 (fail-open, the L1.1 `available == nil` disease) and never a 403 (the v1
// "surface that 403'd" drift class).
func (s *server) product(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Wire-Version", wire.Version())
		if !s.tokenOK(r) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized: present the per-run token as `Authorization: Bearer <token>` "+
				"(re-read .run/token; docs/07 §2)", http.StatusUnauthorized)
			return
		}
		h(w, r)
	}
}

// tokenOK reports whether the request bears the current per-run token. The comparison is
// constant-time so a wrong token cannot be distinguished from the right one by timing. An absent or
// malformed Authorization header is simply a non-match — the honest 401 case.
func (s *server) tokenOK(r *http.Request) bool {
	const prefix = "Bearer "
	h := r.Header.Get("Authorization")
	if len(h) <= len(prefix) || h[:len(prefix)] != prefix {
		return false
	}
	got := h[len(prefix):]
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

// handleVerbNotBuilt answers an AUTHENTICATED request to a write-surface route whose body is not yet
// built. It runs ONLY after s.product has admitted the token, so it never sees an unauthed request —
// its job is to be the honest terminal for the deferred verb substance. 501 Not Implemented is the
// legible "this handler does not exist yet" (RFC 9110 §15.6.2), distinct from a built verb's own
// contract (docs/07 §3: a built verb streams 200-SSE and an ungroundable answer terminates
// `ungrounded`, never 4xx — that rule governs an ANSWER, not an unbuilt handler). When the Phase-2
// pipeline lands (retrieve → funnel → router.Serve → model → agent.AssembleAnswer, behind its own
// conformance gate), this is replaced by the real streaming handler and A03's verb seams discharge.
func (s *server) handleVerbNotBuilt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": "verb not yet built: authenticated, but the grounded-answer pipeline for " + r.URL.Path +
			" is a deferred unit (docs/07 §5) blocked on the fixture-injection surface (H-verbs-a) and the " +
			"LIVE inference binding. This route enforces the per-run token; it does not fabricate an answer.",
	})
}

func (s *server) handleStatus(w http.ResponseWriter, r *http.Request) {
	out, err := s.reg.Invoke(r.Context(), "status", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(out)
}

func (s *server) handleWire(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, wire.Current())
}

// rosterRow is the roster shape docs/07 §3 documents: read-only, one row per loadout entry. The keys
// map 1:1 to router.Entry (Name/Capability/Tier/Origin/Resident).
type rosterRow struct {
	Name       string `json:"name"`
	Capability string `json:"capability"`
	Tier       string `json:"tier"`
	Origin     string `json:"origin"`
	Resident   bool   `json:"resident"`
}

func (s *server) handleRoster(w http.ResponseWriter, _ *http.Request) {
	rows := []rosterRow{} // non-nil so an empty loadout serves `[]`, never `null`
	if m := s.loadout.Load(); m != nil {
		for _, e := range m.Entries {
			rows = append(rows, rosterRow{
				Name:       e.Name,
				Capability: string(e.Capability),
				Tier:       string(e.Tier),
				Origin:     e.Origin,
				Resident:   e.Resident,
			})
		}
	}
	writeJSON(w, rows)
}

// libraryRow is the onboard-doc shape docs/07 §3 serves in Phase 1: provenance is the only key the
// corpus store exposes today (chunk-level). source/last_refreshed complete when provisioning stamps a
// document read-model at ingest (Phase 4) — gating them now would couple Phase 1 to Phase 4, which is
// why gates/wire G-WIRE-d asserts only provenance here.
//
// Store names which corpus a chunk came from (self-knowledge corpus arc, step 2): "mission" or
// "appliance" — see storeMission/storeAppliance (self_knowledge.go). This is the ONE read site this
// arc decided to make BOTH: an operator browsing the library sees the appliance's own documentation
// listed distinctly, never merged unlabeled into the mission corpus (docs/00 §6's citation property).
type libraryRow struct {
	ID         string `json:"id"`
	DocID      string `json:"doc_id"`
	Provenance string `json:"provenance"`
	Text       string `json:"text"`
	Store      string `json:"store"`
	// ParentText is the enclosing SECTION Text lives in (parent-child chunking arc, Step 2) — what the
	// veto actually entails a citing claim against, when it differs from Text (empty when it does not:
	// a standalone paragraph under no heading is its own parent, and repeating it here would say nothing
	// new). "The operator gets the section that entails the claim AND the row that matched" — this is
	// the row; a client that wants the section reads this field rather than needing a second lookup.
	ParentText string `json:"parent_text,omitempty"`
	// LocStart surfaces Chunk.Locator.Start (R3-4, docs/07 §3) — already computed on every Retrieve
	// call; ascending (loc_start, id) within one doc_id is that document's true store order. Added
	// for `24LIB-P1` (gates/library-scoped-reads `G-LSR-a`), which needs it to assert page ordering on
	// the scoped read below; carried on every row (bare and scoped alike) since it costs nothing new
	// to compute and docs/07 does not scope it to the query-param reads.
	LocStart int `json:"loc_start"`
	// Classification surfaces knowledge.Chunk.Classification (L2.7, gates/L2.7/CONTRACT.md §4/§6):
	// read-only — there is no verb anywhere that writes it (C5). "" for a chunk from a store whose
	// corpus_chunk predates the column.
	Classification string `json:"classification"`
}

// libraryDocRow is one row of the library's document view (`GET /v1/library?view=documents`, LSR-2,
// docs/07 §8 rev 2): a document's identity, which store it lives in, and its TRUE total chunk count —
// never a MaxLimit-capped sample's count (`24LIB-P1`).
type libraryDocRow struct {
	DocID  string `json:"doc_id"`
	Store  string `json:"store"`
	Chunks int    `json:"chunks"`
	// Classification surfaces knowledge.DocSummary.Classification (L2.7, gates/L2.7/CONTRACT.md §4/§6).
	Classification string `json:"classification"`
}

func (s *server) handleLibrary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("view") == "documents" {
		s.handleLibraryDocuments(w, r)
		return
	}
	if docID := q.Get("doc_id"); docID != "" {
		s.handleLibraryDocScoped(w, r, docID)
		return
	}
	// BOTH (self-knowledge corpus arc, step 2): the library lists every chunk this box could ground an
	// answer against, mission and appliance alike, tagged so neither is mistaken for the other.
	chunks, err := s.store.Load().Retrieve(r.Context(), knowledge.RetrieveQuery{TopK: knowledge.MaxLimit})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rows := []libraryRow{} // non-nil → an unprovisioned corpus serves `[]`, not `null`
	for _, c := range chunks {
		rows = append(rows, libraryRowOf(c, storeMission))
	}
	if s.selfStore != nil {
		selfChunks, serr := s.selfStore.Retrieve(r.Context(), knowledge.RetrieveQuery{TopK: knowledge.MaxLimit})
		if serr != nil {
			http.Error(w, serr.Error(), http.StatusInternalServerError)
			return
		}
		for _, c := range selfChunks {
			rows = append(rows, libraryRowOf(c, storeAppliance))
		}
	}
	writeJSON(w, rows)
}

// handleLibraryDocScoped serves `GET /v1/library?doc_id=`, LSR-1 (`24LIB-P1`,
// gates/library-scoped-reads `G-LSR-a`): every one of the named document's rows, ascending
// (loc_start, id), never a filter over the bare route's own MaxLimit-capped scan (CONTRACT §1's own
// named failure mode — that scan can miss the document entirely).
func (s *server) handleLibraryDocScoped(w http.ResponseWriter, r *http.Request, docID string) {
	afterLoc, afterID, hasAfter, perr := parseLibraryChunkCursor(r.URL.Query().Get("after"))
	if perr != nil {
		http.Error(w, perr.Error(), http.StatusBadRequest)
		return
	}
	q := knowledge.DocQuery{DocID: docID, Limit: knowledge.MaxLimit, HasAfter: hasAfter, AfterLocStart: afterLoc, AfterID: afterID}

	rows := []libraryRow{} // non-nil → an unknown doc_id serves `[]`, not `null` (CONTRACT §1)
	chunks, err := s.store.Load().RetrieveDoc(r.Context(), q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, c := range chunks {
		rows = append(rows, libraryRowOf(c, storeMission))
	}
	if s.selfStore != nil {
		selfChunks, serr := s.selfStore.RetrieveDoc(r.Context(), q)
		if serr != nil {
			http.Error(w, serr.Error(), http.StatusInternalServerError)
			return
		}
		for _, c := range selfChunks {
			rows = append(rows, libraryRowOf(c, storeAppliance))
		}
	}
	writeJSON(w, rows)
}

// handleLibraryDocuments serves `GET /v1/library?view=documents`, LSR-2 (`24LIB-P1`,
// gates/library-scoped-reads `G-LSR-b`/`G-LSR-c`): one row per onboard document with its TRUE chunk
// count, ascending by (store, doc_id) — "store" is assigned here, mission then appliance, exactly as
// the bare route's own BOTH merge does, since it is not a column DocumentSummaries' SQL can see.
func (s *server) handleLibraryDocuments(w http.ResponseWriter, r *http.Request) {
	afterStore, afterDocID, hasAfter, perr := parseLibraryDocCursor(r.URL.Query().Get("after"))
	if perr != nil {
		http.Error(w, perr.Error(), http.StatusBadRequest)
		return
	}

	rows := []libraryDocRow{} // non-nil → an unprovisioned corpus serves `[]`, not `null`
	summaries, err := s.store.Load().DocumentSummaries(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, d := range summaries {
		rows = append(rows, libraryDocRow{DocID: d.DocID, Store: storeMission, Chunks: d.Chunks, Classification: d.Classification})
	}
	if s.selfStore != nil {
		selfSummaries, serr := s.selfStore.DocumentSummaries(r.Context())
		if serr != nil {
			http.Error(w, serr.Error(), http.StatusInternalServerError)
			return
		}
		for _, d := range selfSummaries {
			rows = append(rows, libraryDocRow{DocID: d.DocID, Store: storeAppliance, Chunks: d.Chunks, Classification: d.Classification})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Store != rows[j].Store {
			return rows[i].Store < rows[j].Store
		}
		return rows[i].DocID < rows[j].DocID
	})
	if hasAfter {
		cut := 0
		for cut < len(rows) && !((rows[cut].Store > afterStore) || (rows[cut].Store == afterStore && rows[cut].DocID > afterDocID)) {
			cut++
		}
		rows = rows[cut:]
	}
	if len(rows) > knowledge.MaxLimit {
		rows = rows[:knowledge.MaxLimit]
	}
	writeJSON(w, rows)
}

// parseLibraryChunkCursor parses LSR-1's `&after=<loc_start>,<id>` cursor. Empty string means no cursor.
func parseLibraryChunkCursor(raw string) (locStart int, id string, ok bool, err error) {
	if raw == "" {
		return 0, "", false, nil
	}
	locStartStr, idStr, found := strings.Cut(raw, ",")
	if !found {
		return 0, "", false, fmt.Errorf("invalid after cursor %q: want <loc_start>,<id>", raw)
	}
	n, perr := strconv.Atoi(locStartStr)
	if perr != nil {
		return 0, "", false, fmt.Errorf("invalid after cursor %q: loc_start must be an integer: %v", raw, perr)
	}
	return n, idStr, true, nil
}

// parseLibraryDocCursor parses LSR-2's `&after=<store>,<doc_id>` cursor. Empty string means no cursor.
func parseLibraryDocCursor(raw string) (store, docID string, ok bool, err error) {
	if raw == "" {
		return "", "", false, nil
	}
	store, docID, found := strings.Cut(raw, ",")
	if !found {
		return "", "", false, fmt.Errorf("invalid after cursor %q: want <store>,<doc_id>", raw)
	}
	return store, docID, true, nil
}

// libraryRowOf omits ParentText when it equals Text — a standalone paragraph under no heading is its own
// parent (ingest.py's own rule), and repeating the same string under a second key says nothing a client
// does not already have.
func libraryRowOf(c knowledge.Chunk, store string) libraryRow {
	row := libraryRow{ID: c.ID, DocID: c.DocID, Provenance: c.Provenance, Text: c.Text, Store: store, LocStart: c.Locator.Start, Classification: c.Classification}
	if c.ParentText != c.Text {
		row.ParentText = c.ParentText
	}
	return row
}

func (s *server) handleTransparency(w http.ResponseWriter, r *http.Request) {
	// MISSION-ONLY (self-knowledge corpus arc, step 2): /v1/transparency serves the append-only
	// RECORD, which is mission-scoped (docs/00 §3). The self-knowledge store has no record.
	entries, err := s.store.Load().Query(r.Context(), knowledge.Query{Limit: knowledge.MaxLimit})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if entries == nil {
		entries = []envelope.Envelope{} // non-nil → an empty record serves `[]`, not `null`
	}
	writeJSON(w, entries)
}

// writeJSON marshals v as the app-facing content type. A marshal failure is a 500 — the surface never
// writes a partial or wrong-typed body.
func writeJSON(w http.ResponseWriter, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

// appendPID records a pid in the incarnations file. The open goes through artefact.OpenAppend for
// BR-7 (gates/bounded-read/CONTRACT.md §5, OPEN-FINDINGS 24COST-P7): open(2) on a fifo blocks in
// BOTH directions, and the reviewer measured this exact call shape not returning against a named
// pipe with no reader. Unlike superd's flight record this one returns its error rather than dying,
// so the refusal reaches the caller — but the hang it replaces would not have.
func appendPID(path string, pid int) error {
	f, err := artefact.OpenAppend(path, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = fmt.Fprintf(f, "%d\n", pid)
	return err
}

// activateEntail installs the meaning-aware veto if this box is provisioned for it, and otherwise leaves
// the lexical fallback in place. It is the ONE place that decision is made, so the two pin sources cannot
// drift into disagreeing about which artifacts govern the veto.
//
// THE ORDER IS THE POINT. The loadout's signed block is preferred over SC_ENTAIL_*, because a digest the
// operator attested is evidence about the bytes and a digest computed at boot is only evidence that they
// have not changed SINCE boot. The environment path is kept for the developer and gate runs that have no
// signed loadout, and it says so in its log line — an operator reading the log can tell which of the two
// governed, which a single indistinguishable "active" line could not.
// SC_ENTAIL_CHALLENGER_BIN and its three siblings (_ORT_LIB/_MODEL/_TOKENIZER, names reused from
// entailArtifactNames purely as a naming convention, not shared storage) are a MEASUREMENT-ONLY escape
// hatch, 24RETR-P4 Phase 1: they let a bake-off challenger's entailer be wired for a controlled run
// without a second signed loadout, so a candidate can be measured through the REAL retrieval/generation/
// attribution pipeline rather than a standalone harness. Checked BEFORE both SC_LOADOUT and SC_ENTAIL_*,
// so setting it never depends on unsetting the operator's real loadout — everything else (reasoning
// model routing, embedding, rerank) still comes from SC_LOADOUT exactly as normal. Unset in every
// deployed configuration; this function's default behaviour (loadout, then SC_ENTAIL_*, then lexical
// fallback) is completely unchanged when it is empty, which is every path except a deliberate bake-off run.
func activateEntail() {
	if binPath := os.Getenv("SC_ENTAIL_CHALLENGER_BIN"); binPath != "" {
		pinned, perr := entailPins(
			binPath,
			os.Getenv("SC_ENTAIL_CHALLENGER_ORT_LIB"),
			os.Getenv("SC_ENTAIL_CHALLENGER_MODEL"),
			os.Getenv("SC_ENTAIL_CHALLENGER_TOKENIZER"),
		)
		if perr != nil {
			noteSpecialist(&entailActivation, "environment", false, "", "", "")
			log.Printf("scd: CHALLENGER entail activation skipped — artifact pin failed (lexical fallback): %v", perr)
			return
		}
		if aerr := entail.Activate(pinned[0], pinned[1], pinned[2], pinned[3]); aerr != nil {
			noteSpecialist(&entailActivation, "environment", false, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
			log.Printf("scd: CHALLENGER entail activation failed (lexical fallback): %v", aerr)
			return
		}
		// 24RETR-P7 (hardening arc STEP 4): this IS the single-sourcing site — the same branch that
		// decided SC_ENTAIL_CHALLENGER_BIN governs activation also records the whole-chunk scoring
		// pattern, once, for both attributeByArgmax and backs to read instead of each re-deriving it.
		// See grounding.challengerWholeChunkMode's own doc comment for the measured cost of not doing
		// this (207/350, 59%, silent stage-1/stage-2 disagreement).
		grounding.SetChallengerWholeChunkMode(true)
		noteSpecialist(&entailActivation, "environment", true, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
		log.Printf("scd: CHALLENGER entailment specialist active — pinned by SC_ENTAIL_CHALLENGER_* " +
			"(24RETR-P4 Phase 1 measurement override, NOT the signed loadout, NOT SC_ENTAIL_*)")
		return
	}
	if loadoutPath := os.Getenv("SC_LOADOUT"); loadoutPath != "" {
		art, err := inference.LoadEntailArtifacts(loadoutPath)
		switch {
		case err != nil:
			// The loadout named entail artifacts and the block is malformed. This is NOT silently downgraded
			// to the environment path: the operator asked for the specialist in the signed document, and
			// quietly answering with a different set of pins is how the attested and the actual diverge.
			noteSpecialist(&entailActivation, "loadout", false, "", "", "")
			log.Printf("scd: entail activation skipped — loadout entail block unusable (lexical fallback): %v", err)
			return
		case art != nil:
			pinned := entailPinsFromLoadout(art)
			if aerr := entail.Activate(pinned[0], pinned[1], pinned[2], pinned[3]); aerr != nil {
				noteSpecialist(&entailActivation, "loadout", false, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
				log.Printf("scd: entail activation failed against the signed loadout pins (lexical fallback): %v", aerr)
				return
			}
			noteSpecialist(&entailActivation, "loadout", true, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
			log.Printf("scd: NLI entailment specialist active (meaning-aware veto) — pinned by the signed loadout")
			return
		}
	}

	binPath := os.Getenv("SC_ENTAIL_BIN")
	if binPath == "" {
		return // unprovisioned for the specialist: the lexical veto stands, no half-wired state
	}
	pinned, perr := entailPins(
		binPath,
		os.Getenv("SC_ENTAIL_ORT_LIB"),
		os.Getenv("SC_ENTAIL_MODEL"),
		os.Getenv("SC_ENTAIL_TOKENIZER"),
	)
	if perr != nil {
		noteSpecialist(&entailActivation, "environment", false, "", "", "")
		log.Printf("scd: entail activation skipped — artifact pin failed (lexical fallback): %v", perr)
		return
	}
	if aerr := entail.Activate(pinned[0], pinned[1], pinned[2], pinned[3]); aerr != nil {
		noteSpecialist(&entailActivation, "environment", false, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
		log.Printf("scd: entail activation failed (lexical fallback): %v", aerr)
		return
	}
	noteSpecialist(&entailActivation, "environment", true, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
	log.Printf("scd: NLI entailment specialist active (meaning-aware veto) — pinned by SC_ENTAIL_* at boot, " +
		"NOT by the signed loadout")
}

// activateRerank installs the retrieval funnel's interim cross-encoder reranker if this box is
// provisioned for it, and otherwise leaves the funnel serving the fused RRF order unreranked — mirrors
// activateEntail exactly, same ordering reasoning (the signed loadout's digests are preferred over a boot
// hash), same env-var fallback for development/gate runs with no signed loadout. The only difference from
// activateEntail is the failure posture's framing: an unreranked funnel is a working degraded state
// (interim retrieval quality, not a trust-path component), not a "fallback" in the veto's sense.
func activateRerank() {
	if loadoutPath := os.Getenv("SC_LOADOUT"); loadoutPath != "" {
		art, err := inference.LoadRerankArtifacts(loadoutPath)
		switch {
		case err != nil:
			noteSpecialist(&rerankActivation, "loadout", false, "", "", "")
			log.Printf("scd: rerank activation skipped — loadout rerank block unusable (funnel serves unreranked): %v", err)
			return
		case art != nil:
			pinned := rerankPinsFromLoadout(art)
			if aerr := rerank.Activate(pinned[0], pinned[1], pinned[2], pinned[3]); aerr != nil {
				noteSpecialist(&rerankActivation, "loadout", false, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
				log.Printf("scd: rerank activation failed against the signed loadout pins (funnel serves unreranked): %v", aerr)
				return
			}
			noteSpecialist(&rerankActivation, "loadout", true, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
			log.Printf("scd: cross-encoder reranker active (retrieval funnel) — pinned by the signed loadout")
			return
		}
	}

	binPath := os.Getenv("SC_RERANK_BIN")
	if binPath == "" {
		return // unprovisioned for the specialist: the funnel serves unreranked, no half-wired state
	}
	pinned, perr := rerankPins(
		binPath,
		os.Getenv("SC_RERANK_ORT_LIB"),
		os.Getenv("SC_RERANK_MODEL"),
		os.Getenv("SC_RERANK_TOKENIZER"),
	)
	if perr != nil {
		noteSpecialist(&rerankActivation, "environment", false, "", "", "")
		log.Printf("scd: rerank activation skipped — artifact pin failed (funnel serves unreranked): %v", perr)
		return
	}
	if aerr := rerank.Activate(pinned[0], pinned[1], pinned[2], pinned[3]); aerr != nil {
		noteSpecialist(&rerankActivation, "environment", false, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
		log.Printf("scd: rerank activation failed (funnel serves unreranked): %v", aerr)
		return
	}
	noteSpecialist(&rerankActivation, "environment", true, pinned[2].Path, pinned[2].SHA256, pinned[1].Path)
	log.Printf("scd: cross-encoder reranker active (retrieval funnel) — pinned by SC_RERANK_* at boot, " +
		"NOT by the signed loadout")
}
