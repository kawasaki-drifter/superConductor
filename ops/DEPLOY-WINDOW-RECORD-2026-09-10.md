# Deployment window record — operator zero, 2026-09-09/10

Executed by the reviewer context (Desktop Commander) with the operator
present. Runsheet: ops/DEPLOY-RUNSHEET.md @ b102405de.

## Timeline
- 21:11 stop via documented procedure; sealed shutdown verified
  (store.db rewritten 21:11:39, RAM volume gone, no scd)
- 21:13 backups: binary -> ~/ops-backup/superConductor.app.20260909-2113;
  store.db + .dek + .mission -> ~/ops-backup/store.20260909-2113,
  SHA256SUMS verified against originals (3/3 exact)
- 21:14 deploy: champion binary sha256 855fae03... to /Applications;
  notarized (Accepted, 36s), stapled; loadout 732c31f1... installed
  (old loadout backed up)
- 21:14:43 relaunch: ready ~4s. 24SPILL-P32 fired on OLD store
  (2 undeclared objects) — adjudicated benign, see Findings 3
- 21:16 ingest attempt 1: REFUSED (24INGEST-P6) — Docling payload
  failed attestation: 2,093 unattested __pycache__ *.pyc (payload
  self-pollution from prior runs). Pruned to exact attested set
  (MISSING=0 before and after); 12 provision-time symlinks tolerated
- 21:16:35 ingest attempt 2 (same corpus_dir): payload verified;
  completed 21:18:42 (~2 min) — {"ingested":true}, promoted
- 21:3x smoke v1: 3/3 ungrounded; library audit: 12 docs / 616
  sections, no chatham — ROOT CAUSE: ingest is NON-RECURSIVE; it took
  the 2 top-level PDFs of ai-root/corpus and silently skipped all 6
  category subdirectories (67 docs). Eval never saw this: its dir was
  pre-flattened (corpus-flat)
- 21:37 remediation: built /Users/dave/code/ai-root/corpus-deploy-flat
  (71 files, zero name collisions, 252MB — matches eval corpus count)
- 21:39:40 ingest attempt 3 against flat dir: payload verified again;
  completed 22:57:23 (~78 min — the runsheet's 80-min estimate was a
  full-corpus figure all along). Promoted; 24SPILL sidecar line as
  designed
- 08:24 (Sep 10) library audit: 80 docs (71 corpus + self-knowledge),
  1,353 sections, all 5 chatham docs present
- 08:24-26 smoke v2 vs full corpus: PASS. producer.model=gpt-oss:20b +
  artefact 17052f91... echoed 3/3. chatham-countermeasures-1: measured,
  exact gold ($25M), 39.6s. -2: ungrounded but draft contained gold
  (known P32 FalseRefused class), 49.5s. chatham-nuclear-cyber-1:
  measured "17" vs gold "three" — question is a documented flapper
  (measured<->ungrounded across 20+ arc runs); single-run claims void;
  logged as dogfood docket entry #1, 22.4s
- 08:27-08:34 STEP 9 drill attempts: bootout->relaunch at T+2s.
  Attempt 1 landed inside a REAL ~17s seal (post-ingest dirty state,
  bootout 08:27:3x -> store sealed 08:27:51) but open -a re-activated
  the still-running app instance — register() never re-ran. Attempt 2:
  quiescent store sealed <1s; window gone before T+2. VERDICT: the
  mid-seal app-relaunch race is not constructible live on a quiescent
  production box; covered by STEP 1's drilled lock refusal + STEP 2's
  code-verified wait; known method for full reproduction = delay-
  injected seal in a test build (never on operator zero)
- 08:34:58 clean full-restart drill: kill app -> open -> full stack
  (app, recovery, scd, entail, rerank) serving in 15s, clean unseal.
  PASS — the operator's daily path
- Window closed. Dogfood (step 10) OPEN. Serving :57823 at close.

## Findings -> tickets (for builder triage)
1. INGEST NON-RECURSIVE + SILENT PARTIAL (highest): corpus_dir with
   subdirectories ingests only top-level files, silently. Recurse or
   refuse loudly. Runsheet/CLAUDE.md must gain the flatten step
   meanwhile.
2. RECOVERY ORPHAN BLOCKS LAUNCH (high): superConductorRecovery
   surviving its app blocks all fresh app launches (open exits 0, no
   process, no log, no crash report) and did not restart the app in
   4+ min observed. Watchdog can pin the system un-launchable.
3. 24SPILL-P32 NOISE: fires its full paragraph on every boot/promotion
   for the ingestion program's own documented sidecar
   (corpus_embedding + autoindex). Name-the-known-shape instead.
4. PAYLOAD SELF-POLLUTION: ingest runs mint __pycache__ *.pyc that
   break the payload's next attestation. PYTHONDONTWRITEBYTECODE=1
   (or attest-scope caches out). Prune recipe worked twice tonight.
5. STALE READINESS FILES: run/address + run/token persist across
   shutdown; a poll that trusts existence (not mtime) reads the
   previous run's endpoint. Delete at seal or write-then-rename.

## Rollback assets (retained)
~/ops-backup/superConductor.app.20260909-2113 (outgoing 8202ba97f
binary); ~/ops-backup/store.20260909-2113 (pre-deploy sealed store +
sidecars, SHA256SUMS); ~/ops-backup/loadout.json.20260909-2113.bak
(olmo3-era loadout). Recipe A (file restore) remains valid per
PREFLIGHT-5A item 9; Recipe B (old binary + re-ingest) is corpus-
flat-aware as of tonight: point it at corpus-deploy-flat.

## Dogfood docket (step 10 intake)
1. chatham-nuclear-cyber-1 drew measured "17 categories" vs gold
   "three" (known flapper). If wrong-number answers recur on real
   table questions, escalate to P32/gold-review.

## Day-one dogfood findings (2026-09-10 16:27-16:35)
6. STREAMING LEAKS REFUSED DRAFTS (CRITICAL): /v1/ask emits
   `event: token` with the full unverified draft BEFORE the
   `event: result` verdict. Operator asked "current service rifle" 3x;
   verifier correctly refused all 3 drafts (Colt C8 x2, L115A3/4 —
   score 0.0000, no citation) but the app rendered the streamed draft
   text as the reply each time. The token stream bypasses the
   AND-gate at the presentation layer. Fix direction: stream
   verified claims only (per-claim gate + emit; decomposition already
   provides the claim structure). Until fixed: streamed text is a
   draft; only class=measured + citation is an answer.
Docket #2: on "service rifle" the generator drafted 3 wrong equipment
   rows and never drafted SA80/L85 despite full doc in store —
   wrong-row selection family. Verifier held each time.
Docket #3 (17:29 ask "when do we think china will invade taiwan"):
   decomposition stripped a source qualifier — one witness sentence
   listing three horizons ("out to 2049, 2039, 2025, depending on
   which of their documents you read", isc_special-report-china_2023
   §139) became three flat contradictory measured claims, all citing
   chunk 2042e185. Per-claim entailment correct; claim-set unfaithful.
   Extraction verified against source PDF (2039 is verbatim).
   Qualifier-deletion joins comms-3's fidelity family.
Docket #4 (same ask, GUARD MISS): cited chunk contains no "Taiwan"
   and no "invade" in text, doc_id, or retrieval_text — yet the v1.1
   question-entity guard passed it for a Taiwan-invasion question.
   First live counterexample to the guard's stated contract
   (question entities ⊆ chunk text ∪ doc identity). Builder to trace:
   ANY-vs-ALL entity semantics, or entity extraction missed Taiwan.
   Correct behaviour was refusal/absence (corpus states no invasion
   date). Question-blind grounding, live, post-guard — P32/scope
   family evidence.
Docket #5 (18:37/18:39 asks "who is in five eyes"): no component owns
   answer-LEVEL properties. 18:37 — both drafted claims (UK, NZ)
   refused; operator read them anyway (ticket #6, third live
   occurrence). 18:39 — country claims refused (FalseRefused
   evidence -> P32: corpus phrases membership non-declaratively);
   agency claims (GCHQ 0.986, SIS 0.982) measured. Surviving subsets
   present as complete; contradictory sets (docket #3) present as
   jointly measured. Gap named: per-claim gate, no per-answer owner.
AMENDMENT to Ticket #6 (STEP 2c, visible amendment): the terminal
   result event MUST declare answer-level state with deliberate,
   appliance-authored text: (a) partial answers state that N claims
   did not ground (count only — never refused text, per the core
   invariant); (b) a claim-set consistency check runs over measured
   claims before the terminal event — mutually exclusive values for
   the same slot (taiwan's three horizons) demote the set from
   presenting as a joined answer to explicitly-enumerated
   alternatives with their shared/distinct citations. Design of the
   check is the builder's; the contract is that no claim-set
   presents as more complete or more consistent than it is.
Docket #6 / Ticket #7 (18:49 ask "expand on the answer"):
   CROSS-STORE LEAKAGE — a contextless follow-up (no conversation
   state; no referent) retrieved into the APPLIANCE self-knowledge
   store: six measured claims, all citing one 01-ARCHITECTURE.md
   chunk (2460ad70, scores to 0.996), presented to the operator
   undistinguished from mission answers. Store tag exists per chunk;
   answer surface drops it. Fixes: (a) wire-v2 citation object gains
   store: mission|appliance (folded into the ticket #6 citation
   amendment); (b) routing rule — appliance store participates only
   in appliance-directed questions (builder to design the gate).
   Statelessness itself: LOGGED AS A PRODUCT DESIGN QUESTION for the
   operator, not a ticket — follow-up mode resolving referents
   against the operator's own sealed record is the candidate shape;
   trust-path implications to be framed before any directive.
   Pattern note: dockets #3/#4/#5/#6 are one absent layer seen from
   four angles — no owner of question scope at the answer level.
Docket #7 / Ticket #8 (18:58 ask "summarise the ministerial foreword
   in ncsc_annual-review_2022"): CONTENTLESS CLAIMS ARE GATE-
   TRANSPARENT (verifier soundness hole, HIGH). Claim "I don't know"
   certified measured at 0.9766 citing an APPLIANCE 01-ARCHITECTURE
   chunk (e60b38dc) containing nothing of the sort — NLI entails
   zero-content claims from arbitrary prose; every guard abstains
   vacuously (no entities, no numbers, nothing denied). The
   generator's in-band refusal routed AROUND refusal semantics and
   was certified as fact. Fix shape: (a) claim-content floor — a
   claim must assert checkable corpus content or it is not a claim
   (refusal path, never measured); (b) in-band-refusal recognition
   pre-verification. Evidence multipliers: question-entity guard
   miss #2 (question names ncsc_annual-review_2022; cited chunk has
   no NCSC anywhere) — docket #4 now has two live counterexamples;
   cross-store leakage occurrence #2 — ticket #7's routing rule
   upgraded from advisable to necessary (appliance store pollutes
   mission answers whenever retrieval is weak). Target doc EXISTS
   with 7 foreword-mentioning chunks — retrieval never reached it.
   Task-shape note: /v1/report is the summarisation verb ("report
   whose ungroundable lines are UNKNOWN"); ask is point-fact.
Docket #8 (same ask, both verbs): DOC-SCOPED RETRIEVAL ABSENT — the
   operator named an exact doc_id ("ncsc_annual-review_2022") and the
   funnel treated it as prose tokens, diluting "ministerial foreword"
   across five NCSC annual reviews; target chunks never surfaced for
   ask or report. /v1/report behaved honestly (single UNKNOWN line,
   ungrounded — contract kept, contrast ticket #8's measured "I
   don't know" from ask). Feature: "in document X" should scope or
   hard-boost retrieval when X matches a doc_id.
AMENDMENT (operator feature ruling): campaign PHASE B gains B6 — a
   progress lane on the wire: admitted chunks streamed as citation-
   shaped objects + text, stage events, per-claim adjudication
   status/scores, guard verdicts. Provenance and adjudication only —
   draft tokens, think text, and refused-claim text stay off the
   wire. UI renders progress (sources consulted) distinct from
   answer (claims asserted); rifle question is the drill check.
   Time-to-first-progress-event joins B4's honest latency numbers.
ADJUDICATION (Phase 0 + A1): ACCEPTED. Corrections to reviewer
   record owned: (a) andrew-bolton "25 mentions" was bare-'bolton'
   conflation (John Bolton) — gold question upgraded to similar-name
   cross-entity control; (b) taiwan-horizons quote is DIRECTOR
   GCHQ's (July 2019 evidence, §144), not Pantucci — reviewer's
   chat attribution wrong, root cause retrieval_text heading-path
   staleness across chunk boundary. NEW B2 CONSTRAINT: section
   locators must be citation-grade or labeled advisory; quote
   misattribution on the glass is the failure prevented. RULING:
   A1 landed-but-unmeasured = unshipped until the full paired run
   lands; A2 trace may parallel. Tripwire build failure: builder to
   state gate coverage; bisect ticket either way.
LEDGER (provisioning, operator decision pending): COMPUTE CAPABILITY
   UNPROVISIONED — /v1/compute probed live 2026-09-10: verb wired,
   L1.2 Seatbelt jail present, refused correctly at the router ("no
   eligible, available model for capability 'code' at classification
   'unclassified'") rather than falling back to the resident reason
   model. Enabling requires an operator ruling: which model this
   appliance trusts for code generation (gpt-oss:20b dual-rostered,
   or a dedicated code model), digest-pinned into the loadout under
   capability "code". Acceptance test: the probe as run ("317
   divided by 52, two decimal places") returning kind=computation,
   class=computed, result-not-code. No action until ruled.
ADJUDICATION (A1 measurement + A2 trace): A1 SHIPS, ratified —
   flip-attribution-by-execution (all 22 discordants run through
   isInBandRefusal directly) codified as standing practice.
   A2 mechanism accepted: ExtractEntityWords is capitalization-gated
   (hasUpperLetter); empty extraction = silent guard pass. Implication
   named: the guard is a no-op on lowercase operator phrasing; all
   dogfood asks ran unguarded; gold set orthography (well-formed,
   capitalized) is an instrument blind spot. 24TRIP-P26 severity
   noted: gates/worthalook + gates/guard-output coverage ABSENT
   since b9cb9fb0d — a gate that doesn't build is coverage that
   doesn't exist; fix-forward before Phase B.
ADJUDICATION (0d + A2-fix + maintenance): 0d accepted (82
   operator-lowercase questions; frozen 691 untouched; the class's
   first measurements also baseline the SLEEPING guard — useful).
   A2-fix DOES NOT SHIP ratified — third catch of the
   correct-idea/disqualified-implementation pattern (reranker,
   AlignScore, now this). Pre-stated expectation converted 54:9
   (p<0.0001) into an alarm; root cause log-pinned: claim-scale
   Title-Case extractor reused at passage scale + wrong stopwords
   -> common words as required entities -> zero-candidate guard
   collapse. Design validated by the lowercase taiwan control
   (FalseAnswered 7.7%->0). LESSON CODIFIED: reuse is a change —
   components revalidate at new scale/context. 24TRIP-P26 fix
   accepted; 24TRIP-P27 ADJUDICATED: 9 dead api/grounding exports =
   test-enabling exports from the gate-dark period; intended in
   purpose, regression in form; per-symbol disposition (production
   caller / export_test relocation / ledger registration) in a
   maintenance slot. Gates fully green is pre-stated for Phase B
   entry.
ADJUDICATION (A2-fix-2 + P27): P27 CLOSED — census blind spot real
   (function-value assignments invisible; 4/9 symbols were live all
   along, my dead-export ruling partly wrong on the gate's own bad
   census); builder's standalone-replica verification outside gates/
   ratified as technique; reviewer applied both diffs, tripwire
   green, boundary held by both parties under pressure. A2-fix-2
   no-launch RATIFIED: the 64-question screening probe before a
   ~10h run is the standing bar's risk-mitigation intent executed —
   codified as standing practice (screen before full run after any
   failed attempt; screens are named instruments). Pollution source
   #3 pinned: formal-register capitalized defined terms ("Scheme",
   "Land", "Edition") survive single-doc corroboration. RULING:
   three pollution sources in two sessions = the approach is
   fighting the corpus register; incremental patching STOPS. Design
   pause ordered — neither named option chosen blind (cross-doc
   corroboration threatens single-document rare entities, the
   guard's core clients; ALL-CAPS-only likely fails the pinned
   taiwan case).
ADJUDICATION (A2 design pause): analysis ratified — (a)/(b) ruled
   out (structural exclusion of single-document entities; (b) also
   regresses pinned taiwan). DESIGN ADOPTED: (c)-primary refined
   with the LOWERCASE-TWIN discriminator — a capitalized token
   whose lowercase form occurs in the corpus is register, not name.
   Corpus-validated at ruling time: scheme 204 / land 608 /
   edition 24 lowercase occurrences vs bolton 0 / taiwan 1.
   (d)-shaped fallback retained per builder's primary/fallback
   observation; (e) parked on record. Implementation acceptance:
   pinned lowercase cases; the Scheme/Land/Edition polluted chunks;
   a Bolton VOCABULARY-RETENTION test (single-doc names must
   survive); then the 64-screen with a pre-stated bar — all
   original-regression questions in the screen resolved, zero new —
   before any full run.
ADJUDICATION (A2-fix-3 screen): stop ratified; the passage-scale
   impossibility argument accepted as proven. DIRECTIVE ERROR OWNED
   BY REVIEWER: "census built at passage scale" was the reviewer's
   wording, contradicting the ruling's own corpus-scale validation;
   builder implemented as written. "Reuse is a change" clarified:
   governs component scale, not evidence scope. RULING: the twin
   census becomes a STORE-DERIVED, CORPUS-SCALE artifact computed
   at guard initialization from the served store — staleness is
   dissolved by the store's own REPLACE semantics (the census
   refreshes atomically with the content it describes; it cannot
   be stale relative to what is served). Residual anchors validated
   at ruled scale: army 253 / committee 73 / edition 24 lowercase
   corpus-wide vs bolton 0. Mechanism #1 ruled by ROLE SPLIT:
   doc-identity as coverage TARGET stays unconditional (preserves
   the ncsc pinned path); doc-identity tokens as harvested
   VOCABULARY pass the corpus-scale twin check (closes "land").
   Options 2 (relax bar) and 4 (allow-list) rejected/parked; the
   pre-stated screen bar stands. PRE-IMPLEMENTATION REQUIREMENT:
   all 23 residuals attributed to the two named mechanisms by
   execution before any code — a third mechanism gets named, not
   discovered mid-build.
ADJUDICATION (A2-fix-3b STEP 1): stop ratified — attribution-by-
   execution falsified the two-mechanism hypothesis BEFORE code,
   preventing a mislabeled fourth failure. Residual set re-
   categorized on evidence: 9 = mechanisms A/B (STEP 2's genuine
   targets); 1 = third leak (ALL-CAPS table-header path minting
   "ENDED") — FOLDED INTO STEP 2 by the standing one-discriminator-
   all-sources ruling (corpus twins: "ended" many -> dies; GCHQ/
   TALON/SA80 zero -> survive); 2 = retrieval misses (guard never
   ran) -> named funnel ledger line, re-checked when C1 doc-scoping
   lands; 11 = downstream FalseRefused (selection/entailment/
   generator) -> exit the guard workstream, banked as execution-
   attributed calibration specimens for P32. BAR RE-DERIVED, not
   relaxed (visible amendment, attribution as justification):
   STEP 2 ships iff its 10 attributed questions resolve AND zero
   new regressions anywhere in the 64. Full 691+82 expectations
   unchanged. The screen's original bar quantified over a set now
   measured miscategorized; binding fixes to what they own is the
   correction, not a concession.
ADJUDICATION (A2-fix-3b STEPs 2+3): STEP 2 accepted — 16/16 unit
   acceptance with corpus-evidence-outside-admitted-pool test
   construction ratified as the census's proof standard; the
   services/knowledge damage-class exams catching a raw-SQLite
   error leak pre-ship is the inner-gate system credited by name.
   G-EWS-a: builder diff applied + RetrieveDense drift closed,
   both reviewer-hand, gate green. STEP 3 screen ASSESSED PER
   STANDING METHODOLOGY, nothing relaxed: all 10 attributed cases
   mechanism-confirmed (ipa2016-4 guard-fixed, 2/2 on rerun;
   single-run claims void by standing rule); of 4 apparent new —
   1 chronic flapper (excluded by rule), 2 retry-resolving
   non-determinism, 1 (isc-russia-2) consistent-but-downstream
   generation phrasing over a guard-admitted top-ranked chunk ->
   P32 specimen #12. ZERO guard-mechanism failures. The screen's
   purpose — cheap mechanism-level risk gate before a ~10h run —
   is DISCHARGED: STEP 4 LICENSED. The full 691+82 paired
   measurement remains the sole shipping arbiter, as it always
   was. Screen FR 40.6%->20.3% noted as indication, not claim.
   H-b82-4 ruled superseded on the builder's 30/30-page
   measurement; OPEN-FINDINGS.md updated next session citing this
   entry.
ADJUDICATION (A2-fix-3b STEP 4): SHIPS RATIFIED — the campaign's
   most thoroughly verified ship: four independent baseline
   agreements on the frozen 691 (p=0.87/0.40/0.28/0.38, all inside
   the arc's noise floor = the pre-stated "≈no movement" confirmed
   four ways); the effect surface moved in both pre-stated
   directions (lowercase FR 71.0->68.1, flagship control FA
   7.7->0.0 with live extraction trace); all 19 discordants
   attributed by execution, ZERO guard-collapse signatures. The
   73.9% headline false alarm was verified-before-reported —
   noted as the discipline operating as reflex. A2 CLOSES: the
   v1.1 question-entity contract is enforced for the first time on
   operator-typed questions, at measured-zero cost to the frozen
   set. Workstream ledger: 4 attempts, 3 instrument refusals, 1
   design pause, 1 ship — byproducts banked: the 64-screen
   instrument, attribution-by-execution, the lowercase-twin
   discriminator, corpus-scale census infrastructure, G-EWS census
   repairs, 12 P32 specimens, 1 funnel ledger line. H-b82-4
   closure accepted. PRODUCTION NOTE: the live box still runs the
   deployment-window binary (pre-A1/A2); campaign fixes deploy
   bundled at Phase B5 per plan unless the operator elects an
   interim A-phase deploy under runsheet discipline — operator's
   call, on the ledger.
ADJUDICATION (A4 + A3 design): A4 SHIPS RATIFIED — four-baseline
   agreement, 47 live fires, net-zero classification (correct for
   a never-silent fix), historical silent case now deliberate
   text. NEW TICKET from the pinned-case trace: TOKEN-LEVEL vs
   NAME-LEVEL entity identity — guard requires "Bolton", John
   Bolton testimony satisfies an Andrew Bolton question 1/3
   (hallucinated-claim entailment); the similar-name gold control
   caught it on first patrol. Named residual for the guard
   backlog: name-level (bigram) identity matching. A3 design
   ADOPTED as proposed: doc-identity machinery vs the appliance
   store's fixed identity set, opt-in, silence = appliance-off —
   closes ticket #7 leakage completely; topic-level appliance
   starvation accepted deliberately, dogfood docket patrols it.
ADJUDICATION (A3 + PHASE A CLOSE): A3 SHIPS RATIFIED — four
   baselines non-significant (p=1.0/1.0/0.72/0.86), appliance
   participation 0/773 by direct log count, negative controls
   improved, no discordant names an appliance doc. RATIFIED AS
   STANDING PRACTICE: the same-binary control run — the 64-screen
   now has a measured noise floor (7/64); screen deltas are
   hypothesis tests henceforth. PHASE A CLOSED: four fixes, four
   ships, four-baseline confirmation each — A1 content floor, A2
   guard awake (4 attempts, 3 instrument refusals, 1 design
   pause), A4 never-silent, A3 leakage closed. Gates green under
   reviewer hand at the boundary (tripwire deterministic subset,
   this entry). Instruments minted this phase: 64-screen + its
   noise floor, attribution-by-execution, lowercase-twin
   discriminator, corpus-scale census, screening-before-full-run,
   same-binary control. Named residual carried: name-level entity
   identity (Bolton ticket). Phase B licensed.
INTERIM DEPLOY WINDOW (2026-09-15): ABORTED CLEAN at build
   verification — live box never touched, zero stops, zero writes.
   Root cause: Xcode/toolchain drift since Sep 9 builds the scdHost
   Swift stub universal (x86_64+arm64); go build's clobber
   protection refuses to overwrite a fat Mach-O ("exists and is
   not an object file") in build-scd-app.sh's overwrite step.
   TICKET 24BUILD-P1: rm -f "$exec_path" before build-go.sh in
   scripts/xcode/build-scd-app.sh (builder-land; windows do not
   patch build systems). PROCESS GAP NAMED: "build clean" claims
   since Sep 9 were go-build clean only — the Release app
   packaging went unexercised a full phase while the toolchain
   drifted under it. xcodebuild Release joins the phase-boundary
   checklist permanently. Window reopens on a builder-verified
   Release artefact.
INTERIM DEPLOY WINDOW (2026-09-15, reopened): COMPLETE. Phase A on
   operator zero. Timeline: stop+seal 08:12:05 (2s); backups
   store.20260915-0812 + app backup, hash-verified; swap to scd
   c439faa5 (HEAD 9a9b72088, markers strings-verified: hardening +
   twin census + A4 refusal); notarized Accepted, stapled; loadout
   UNCHANGED (732c31f1); relaunch caught the STALE-APP TRAP third
   occurrence — Sep 10's GUI instance resident through every
   bootout since; killed, fresh stack serving :51260 at 08:15.
   Smoke: lowercase foreword ask (the pinned silence->-"I don't
   know" lineage) now MEASURED with contentful cited claims;
   lowercase five-eyes shows guard engaged, country claims refused
   (known P32 class). Token streaming still live on the wire —
   ticket #6 remains until B5; operator guidance stands: streamed
   text is draft, only class+citation is an answer. STOP PROCEDURE
   AMENDED in DEPLOY-RUNSHEET.md: quit the GUI app; bootout alone
   leaves it resident (observed Sep 10 + Sep 15).
ADJUDICATION (Phase B): B1 ACCEPTED — token path deleted, pinned
   test green, the campaign's oldest ticket closed on the wire.
   B3 partiality + refusal notice ACCEPTED (A4 silence closes
   structurally via refused==len(claims)); consistency-check
   deferral ACCEPTED with reason — it changes served claim count
   and must run pre-screen (24REDACT-P2), exactly the
   correct-idea/unvalidated-implementation shape this project stops
   by rule; requeued as its own measured pass. B6 ACCEPTED on the
   work-record (server+app, exclusions pinned).
   B4 measurement ACCEPTED and notable: the p=0.0009 false alarm
   was goldrun's own wire decoder choking on the B2 citation-object
   shape (25/55 mis-scored empty), found+fixed+re-run to b=2 c=1
   p=1.0 — LESSON: a wire-shape change's blast radius is every
   consumer, not just gates/; the eval harness is a consumer.
   Latency honest: first-progress-event <0.7s vs 12-52s old
   first-token; first-verified-claim unchanged (old streaming was
   never live-per-token — B1 removed an illusion, not a speedup).
   *** B2 NOT RATIFIED — BLOCKED ON A PRE-EXISTING RED ***
   gates/verbs-substance G-VSUB-b fails at HEAD with ALL gate diffs
   reverted: the fixture's must-ground measured claim grounds to
   nothing (4/4 ungrounded). Reviewer applied then FULLY REVERTED
   the 10 prepared gate diffs (they were correct shape-migrations
   but cannot land on a red that isn't theirs). Ticket 24VSUB-P1
   HIGH: the gate went dark during Phase B (couldn't compile vs new
   wire shape) and a grounding regression slipped the window.
   Builder to root-cause the ground-to-nothing BEFORE gate diffs
   reapply. B2 wire code itself is unadjudicated pending this.
ADJUDICATION (24VSUB-P1): determination ACCEPTED (A2-era; gate dark
   by default; descends from reviewer's A2 constraint (b) fallback
   — the engineering let a Tier-1 lexical filter annihilate the
   pool). Honest two-attempt record credited. FIX REJECTED AS
   LANDED: it regresses gates/attribution-resolve G-ATTR-a — an
   echoed attribution reply (no id named, every id mentioned) now
   gets cited ids[0] measured: citation by RETRIEVAL ORDER, the
   24ATTR defect reintroduced. Verified by stash (fails pre-diff).
   24VSUB-P1 REOPENED with constraint: the collapse-rescue must use
   the strict attribution resolver's NAMING test (a chunk is
   self-named only per attributePrompt's grammar), never mention-
   matching; a rescue that cites on echo manufactures citations.
   PRINCIPLE CODIFIED: Tier-1 filters narrow, never annihilate —
   only the verifier may refuse everything; and no pre-verifier
   path may SELECT a citation the model did not name.
   PROCESS HARDENED: "stop for adjudication" requires the FULL gate
   sweep run and recorded (detached if slow) — touched-gates-only
   is how this fix broke a sibling on its own path unnoticed.
   Gate diffs LANDED under reviewer hand (9/10 green; G-ATTR-a
   red is the fix's, left loud, not the diffs'). B2 ratifies on
   shape; PHASE B stays OPEN until VSUB-P1 closes gates-green.
   B5 waits.
ADJUDICATION (24VSUB-P1 second fix): REVIEWER CORRECTION FIRST —
   my prior attribution of G-ATTR-a to the fix was WRONG: I stash-
   tested diff-vs-no-diff and inferred fix causation without
   testing fix-vs-no-fix. Builder's revert-the-fix run proves the
   red predates 24VSUB-P1 entirely. Attribution-by-execution binds
   the reviewer too; recorded. Second fix ACCEPTED: self-citation
   rescue via grounding.ResolveCitation strict naming — no mention
   matching possible; two pinned tests. G-ATTR-a root cause
   ACCEPTED (generative attribution turn deleted W1 2026-08-27;
   arms a/b assert opposite outcomes on one path) — RETIRED by the
   gates owner with rationale + pointer to replacement coverage.
   G-CST-a census widened by gates owner (principled: closed under
   parameter-with-constant-call-sites and .Store copies), green.
   verbs-substance + attribution-resolve GREEN TOGETHER — screen +
   paired run UNBLOCKED. Remaining 11 pre-existing reds: TRIAGE
   ORDERED (each dispositioned stale-vs-architecture / census
   blind spot / real regression; prepared diffs to reviewer;
   Phase B closes only on a fully green sweep). TICKET 24D0-P1
   (HIGH, gates-owner): the D0 mutant runner performs
   commit->test->reset cycles on the LIVE checkout and orphaned a
   concurrent commit — it must operate on a worktree/copy, never
   the working repo. Concurrency hazard until then: no commits
   during a sweep.
ADJUDICATION (Phase B close-out): PART 1 SHIPS RATIFIED — 773-
   question paired run, four comparisons at/inside the noise floor,
   rescue fire-count 0/0 across both arms: mechanistic neutrality,
   the strongest form the bar admits. PART 2 triage ACCEPTED: all 7
   red packages predate Phase B by days-to-weeks, none touch a
   modified file; ZERO Phase B regressions.
   CLOSING CONDITION RE-DERIVED (visible amendment, purpose-
   preserving): "fully green sweep" existed to prove (i) the phase
   introduced no regression and (ii) no gate is dark-unknown. Both
   are now proven by disposition rather than by green. PHASE B
   CLOSED on that basis; the debt is real, named, and owned:
   - 24SCAN-P1 (HIGH, new, pre-existing): gates/scan-destination —
     database/sql driver type-conversion errors DISCLOSE corpus
     cell content when a corpus string scans into a non-string
     destination. Real, security-relevant, in production since
     before Phase A. Dedicated services/knowledge SQL-layer pass.
     Not a B5 blocker (B changes nothing on this path; already
     live) — but the next maintenance priority.
   - 24SPILL-P47 (standing): malformed-DB signature in seam gates.
   - 24GATE-CENSUS-P1 (gates-owner, mine): census drift —
     engine-words-seam DistinctDocIDs; sealed-exit-seam 6 undriven
     exits (AcquireStoreLock, AllPrimaryTexts, DistinctDocIDs,
     RetrieveDense, StoreLock.Release, SweepOrphanedPublish);
     remote-host rerank spawn roster; L2.3 seal-profile coverage.
     Hardening-arc and Phase A additions never joined their
     censuses. Dedicated gates-owner session.
   - 24TRIP-P27 drift: dead exports 9 -> 20; disposition pass due.
   - record-fault-truth: INCONCLUSIVE under contention (correctly
     left live scd untouched); isolated re-run before any ruling.
   RULE FROM THIS: a gate red for more than one session unread is
   a superstition, not a measurement — the full sweep runs at every
   adjudication and every red carries a current disposition.
   B5 LICENSED: operator schedules; reviewer executes; Phase B
   binary + app; stop procedure per amended runsheet (quit the
   GUI); glass drill = rifle question, five-eyes, andrew-bolton,
   with progress lane visible and answer lane silent until true.
B5 WINDOW (2026-09-16 20:04-20:48): deploy COMPLETE (scd 01d19445
   at HEAD 6e5134cc6, notarized, stapled, loadout unchanged, GUI
   quit in stop per amended runsheet — clean 12s, no stale-app
   trap), serving :51046 at 20:06. Wire smoke: ZERO token events
   (leak dead mid-stream); progress lane live (stage/guard/
   adjudication). GLASS DRILL: FAIL. Operator asked the rifle
   question at the real UI 20:48:04: verifier REFUSED the claim
   (score 0.0, no cite, class ungrounded, refusal:true) — app
   DISPLAYED the refused sentence "The current British Army service
   rifle is the L119A1." as the answer. TWO DEFECTS, ONE INVARIANT
   (HIGH, TICKET B7): (1) B3's terminal result keeps refused claims'
   TEXT in claims[] beside refused_claims/refusal flags — spec said
   measured claims only; (2) the app renders claims[] regardless of
   class. Pinned-test BLIND SPOT: B1's test asserted absence of
   screening-vetoed (injection) text only; grounding-refused claims
   take another path and were never asserted. Also noted: zero
   `source` events on this ask — progress lane emitted no admitted
   chunks; check on a measured question. Deployment RETAINED: Phase
   B is strictly better than A on the box (no draft stream,
   flags, progress lane) and identical on the failing behaviour;
   operator guidance stands (shown text is a draft; citation =
   answer). B5 drill re-runs after B7 deploys.
Docket #9 (2026-09-16 20:53-20:55 ask "what oral evidence did John
   Bolton give on 21 March 2023"): CITATION APPARATUS SERVED AS
   CONTENT. Eight measured claims "John Bolton gave oral evidence
   <N> on 21 March 2023" for N in {111,112,162,176,183,196,208,549}
   — each N a FOOTNOTE INDEX in isc_special-report-iran_2025.pdf
   (record correction: Bolton's 25 mentions are the IRAN report,
   not China), each grounded 0.9+ against its footnote line. The
   footnote apparatus is the best lexical match for name+date and
   out-ranks the body paragraphs that carry his actual evidence
   (¶118 Iran-DPRK relationship, ¶202 regime posture, missile-
   programme passage). Honest per-claim; useless per-answer.
   Operator saw "the same statement 8 times" — near-duplicate
   claim set, docket #5 family (no answer-level owner).
   TICKET 24INGEST-P4 (design direction): footnote/reference lines
   are APPARATUS — treat as retrieval_text-class (navigable, never a
   citing premise), per 24INGEST-P3's existing text/retrieval_text
   split. Phase C/D capability: follow-the-footnote — resolve an
   apparatus hit to the body paragraph it annotates; the corpus
   answered this question well and the system served the legend.
ADJUDICATION (B7): SHIPS RATIFIED — servedOnly after partiality
   (count honest, text gone); app filters by class before render
   (path deleted, not gated); pinned test covers BOTH refusal
   mechanisms in one answer, RED->GREEN; 64-screen b=5 c=5 p=0.75
   at the noise floor; Release build + 112/120 sweep (8 known
   reds, none touched). Contract-doc excuse for the defect
   corrected — a spec that excuses a defect reproduces it. source
   events confirmed structural on total refusal. 24D0-P1 OCCURRED
   LIVE mid-session (external mutants.sh cycling commits on the
   checkout); nothing lost; runner-to-worktree is now the gates
   owner's FIRST maintenance item; origin of the live run to be
   identified. B5 RE-DRILL LICENSED: mini-window, binary+app,
   operator at the glass with the rifle question.
B5 RE-DRILL (2026-09-16 22:37 - 2026-09-17): PASS. Deployed scd
   7eed88d8 (HEAD 5af8ac8ce: Phase B + B7), notarized, stapled,
   loadout unchanged, GUI quit in stop (1s clean), serving :60343
   in 15s. WIRE: zero token events; terminal claims=[]
   refused_claims=1 refusal=true; ZERO rifle designations anywhere
   in the stream. GLASS: operator asked the rifle question at the
   real UI — answer lane: "Deliberate refusal — nothing in this
   answer is grounded." No rifle name in any styling.
   *** TICKET #6 CLOSED ON THE GLASS *** — first opened 2026-09-10
   16:27 when three refused drafts were rendered as replies. The
   operator's standing guidance ("shown text is a draft") is
   RETIRED: what the screen shows is what the gate certified.
   Mutant-runner origin: no cron/launchd/standing job found —
   attributed to a late-finishing detached sweep; 24D0-P1 fix
   (runner-to-worktree) remains the gates owner's first item.
   Remaining licensed drills (five-eyes partiality declaration,
   andrew-bolton non-silence) to be run by the operator at
   convenience; not blocking.
Docket #10 (rifle question, mechanism pinned): the corpus KNOWS —
   List_of_equipment: 16 SA80 mentions, table row "SA80 — Assault
   rifle (L85A2/A3)", footnote "SA80 individual weapon" — but never
   uses the phrase "service rifle". The ONLY "rifle"-designating
   row is L119A1's "Carbine (officially designated and treated as
   a rifle)" — the lexical trap every draft fell into (3 asks, 2
   days). Refusal honest per-draft, FalseRefused per-question.
   Docket #2's wrong-row family now has its mechanism. PHASE D
   INPUT: the right answer is class=INFERRED from the table (the
   closed class set has it; the product has never emitted it) —
   "SA80 listed as the Army's assault rifle; L119A1 a carbine
   designated a rifle for SF use" with both rows cited. Analyst
   behaviour, not search-engine behaviour; operator has ruled
   which the product is. Also: Docling fragments table rows into
   single-cell chunks — table-row reassembly is a Phase C ingest
   item (24INGEST-P5).
ADJUDICATION (Phase D session 1): D4 ACCEPTED — PositiveOnly
   correction credited (inference questions' correct class is
   inferred; FalseRefused would have scored correct inferences as
   refusals — the instrument would have punished the capability
   for working). Real premise hashes; conclusion-follows as a
   process, not a function. P5: NO CODE — REVIEWER ERROR OWNED:
   docket #10's "Docling fragments table rows" was inferred from
   pdftotext output, not the production Docling path; the real
   extraction yields one header-prefixed chunk per row already
   (24INGEST-P3 working). Docket corrected; D1's prerequisite is
   already met. NEW TICKET 24INGEST-P6: fragmented-table
   continuation with garbled header silently discards data rows
   (x2 in List_of_equipment) — real, separate from P5. P4 ACCEPTED
   PENDING MEASUREMENT: full re-ingest + 687+82 paired run,
   detached; ship bar standing. D1 LICENSED to begin in parallel.
