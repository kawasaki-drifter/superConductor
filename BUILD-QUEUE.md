# BUILD-QUEUE — Track B (attended) + scheduled-falsifier queue

> **TREE SCOPE — this is the `surface/code` worktree (operator word, 2026-10-11).** In THIS tree the queue
> is exactly the three entries directly below, in order. Every other entry in this file — `Q-L5.7`,
> `Q-L3.8` and the rest — belongs to the main tree and is **NOT QUEUED here**: do not gate, build or prove
> it in this tree, even where its `gates/` directory exists and is red. This block is branch-local: at
> merge, `main`'s copy of this file wins and these entries are re-filed there at the operator's word.

### Q-L3.9 — CODE: the workspace agent (QUEUED in this tree, worked first)

Spec + gate properties C1–C13: `docs/design/L3.9-L5.8-code-surface.md`. Unit row: `docs/02` L3.9. Wire:
`docs/07` rev 3. Method order unchanged: **reviewer authors `gates/L3.9/` FIRST** — CONTRACT, then the jail
half (C1, C2, C3, C7), then the agent half — each gate with a real red; the builder builds to green; the
mutant pass accepts. The reviewer may extend `gates/L2.1` for the `code` kind and `gates/wire` for the new
routes, with the `docs/02` §5 row of 2026-10-11 as the recorded reason; no other existing gate is touched
and none is relaxed. Prereq: none — router, registry, loop, jail and record are built.

### Q-L5.8 — Code surface (QUEUED in this tree, after Q-L3.9's wire is green)

Properties S1–S8, same spec. Unit row: `docs/02` L5.8. **Queued for the loop by the operator's word, as
L5.7 was** — the NOT-QUEUED row for "L5 (all units)" below does not bar it. The reviewer gates the wire
half in Go; the builder writes the SwiftUI from the S-checklist and reports what was NOT built;
`xcodebuild` must succeed with `-derivedDataPath "$PWD/build/dd"`; acceptance is the operator's LIVE read,
and nothing here grants a deploy. **2026-10-12 09:30, operator's hand: the SwiftUI half is being built NOW,
in parallel, from `TODO-L5.8.md` — the builder takes it up in any round with no gated L3.9 work. The
reviewer's wire-half exam still waits for `24CODE-P3` (1) to (5).**

### Q-CODE-EVAL — the code-model bake-off instrument (OPEN in this tree since 2026-10-13 15:40)

A registered eval through `scripts/eval-run.sh`: fixture workspaces with executable pass/fail checks, at
least five runs per task, recording task success, schema-valid tool calls, loops, wall clock and peak
memory, driven through the L3.9 agent itself. Task set authored and verified by separate contexts and
committed before it is graded. First run: gpt-oss:20b, gemma4:26b and gemma4:31b-it-qat (all resident), diagnostic
only; the 31B was pulled for this at the operator's word on the review (2026-10-11). Why, and which challengers: `docs/reviews/2026-10-11-code-model-lineage-review.md`. No pull, no
roster change, no MBOM entry — those are the operator's.

**2026-10-13 15:40, operator's hand: this unit is OPEN NOW.** Its precondition is `Q-L3.9`, not
`Q-L5.8`'s LIVE read: the reviewer closed the last open row on the verb in round r39 against the 51-of-51
sweep (`ops/conductor/SWEEP-CODE-20261013-1401.md`). The prover keeps falsifying the verb on its own
cadence; that does not hold this unit. Who does what is in `TODO-CODE-EVAL.md`. The first RUN is the
operator's hand's, with the loop paused — three resident models cannot share memory with fixture boots,
and the run outlasts a lane session.

---

**2026-08-02 — the loop is retired to scheduled-only (docs/03 §7).** This queue is now primarily a
Track-B (attended, human-led) work list. The two families below were RULED OPEN by the operator on their
merits during the retirement triage and PROMOTED here as standing properties — each is ONE defect with many
observation points in OPEN-FINDINGS, to be fixed ONCE at its promotion boundary, not ticket-by-ticket. They
are product-invariant breaches (not machinery), and each blocks a specific downstream claim.

### TRACKB-SEAL — mission plaintext must not escape the seal (blocks any zeroize/field/demo claim)
The 24SPILL/24STAGE family (25 obs.): a derived-text file (staged corpus, degrade-path spill, off-box POST
body in P14/P15) lands on the durable volume outside the seal and/or leaves the box, and survives a completed
zeroize — falsifying docs/00 §1/§3. Fix at the provisioning/degrade boundary: everything mission-derived is
either inside the seal or never written durably; zeroize must reach it. Close TRACKB-SEAL → the SPILL/STAGE
rows close with it.

### TRACKB-GROUND — the answer verb must honour the grounding invariant (blocks the arc demo)
24GROUND-P2 (+P3 regression): the ANSWER verb intermittently (~50%) violates docs/00 §2 grounding and can
ship a wrong-chunk citation as class=measured, invisible to in-product checks and certified green from single
runs. Fix + a MULTI-RUN gate (single-run certification is how it hid). Close before the arc demo is trusted.

**These two precede the L5 UI work** — a surface built over a leaking seal or a lying answer verb demos a
lie. Order: TRACKB-SEAL, TRACKB-GROUND, then bundle session 2, then L5 surfaces.

---

# (archived) BUILD-QUEUE — Track A work for the unmanned loop (post-ratification, 2026-07-27)

**Rewritten 2026-07-27 (operator-authorised, Dave).** The previous queue predated the app-API build and was
STALE — it listed Phases 1–3 as pending when they were BUILT (see `SCOPE-VERIFIED-2026-07-27.md`), and it had
**no reader**: no prompt, `drive.sh`, or `justfile` referenced it, which is why it rotted unnoticed. It now has
one: `PROMPT-BUILD.md` §2 consults this file, and its NOT-QUEUED list is **load-bearing** — the builder's
fallback rule ("next un-built `docs/02` unit with a `gates/` directory") would otherwise resurrect units the
operator has deferred, because deferred units (L2.5, L5) still have gate directories.

**Authority.** Subordinate to `docs/00-PRODUCT.md` and `docs/02-DELIVERABLES.md`. The deferrals below are not
this file's decisions — they are operator-ratified change-log entries (`docs/00` §6 + `docs/02` §5,
2026-07-27, commit d29016b); this file only reflects them. If this file and the frozen docs disagree, the
docs win and this file is the bug.

**Method order unchanged (`docs/03`).** For each queued unit: reviewer authors the gate FIRST, builder builds
to green, mutant pass accepts. A unit is not started until its gate exists and is RED.

---

## QUEUED — in order

### Q-L5.7 — Unified shell ("Instrument") — the operator's active dogfood priority

Design + gate properties: `docs/design/L5.7-unified-shell.md` (P1–P11); the visual reference is the
operator-reviewed design canvas linked from it. Unit row: `docs/02` L5.7. Method order unchanged:
**reviewer authors `gates/L5.7/` FIRST** — CONTRACT: the shell's state contract against the status API
and the `/v1/ask` SSE result shape; GATES: P1–P11, each with a real red — then the builder builds to
green, then the mutant pass accepts. It re-presents L5.1–L5.5's verbs and re-decides nothing, so no verb
behaviour changes and no verb gate is touched. Prereq: none — every verb it wraps is built and serving.
**Placed at head at the operator's word (2026-09-21): he is dogfooding the shipped build and asked for
this ahead of the open MED/LOW findings.** **Priority is the operator's to set, and he set it: on 2026-09-21
("let's go with it") this unit is worked FIRST — the reviewer authors `gates/L5.7/` in its next arc, ahead
of open findings, unless a finding is HIGH *and* blocks the shipped build the operator is dogfooding.**

**STATUS 2026-09-21 (after run 1): the WIRE half is DONE — `gates/L5.7` G-L57-a..e green, 6/6 mutants RED
(REVIEW-r177). The unit is NOT done.** A Go exam cannot run SwiftUI (`gates/L5` H1), so the shell itself is
the LIVE half and it has not been written. Remaining, in order — see `TODO-L5.7-shell.md`:
1. **`H-L57-1`** (OPEN-FINDINGS row, forked to D-15): the additive read-only wire fields the shell renders
   (status custody/network/mission/tripwire/digest; roster digest+lineage; library category/ingested/
   attestation; provision attestation + persisted dark-state). **Operator-elevated onto this unit's
   critical path — worked FIRST**, reviewer red gate then builder green. Its MED severity does not
   demote it: it blocks the operator's stated priority.
2. **The SwiftUI shell** — builder work per the TODO, **accepted LIVE by the operator** on a deployed
   build (P1, P4, P10 + the rendering half of the rest). No red Go gate will ever call this green; that is
   not a reason to skip it, it is the acceptance mode every L5 surface has always had.

**STATUS 2026-10-11 (corrects the 2026-09-21 paragraph above, which is stale):** the SwiftUI shell WAS
written and has been deployed five times (`26eeeccc1`, `3b411ff01`, `0ec3a4469`; records
`ops/DEPLOY-WINDOW-RECORD-2026-09-21-shell.md`, `-2026-09-22-shell-r2.md`, `-2026-09-22-shell-r3.md`, and
two windows in `-2026-10-11.md`). The unit is NOT accepted. Open on it: `R3-1-LIVE` (now waiting on
`24WALR-P3`), `R3-4`, `R3-5`, `H-L57-1`, `24COND-GATELIVE-1`. The shell pin is suspended behind L3.8 as of
this date (`ops/conductor/ADDENDUM.md` §4).

### Q-L2.7 — Classification at ingest (prerequisite for export)

Spec + gate properties C1–C5: `docs/design/L2.7-L3.6-classification-export.md`. Unit row: `docs/02` L2.7.
Every document gets a classification banner + handling caveats at ingest — from its own machine-readable
marks, else operator-supplied at provision — from a CLOSED facility-configured vocabulary; no mark and no
operator mark → REFUSED (fail-closed). Stored with the document, exposed read-only on `/v1/library`
(coordinate with `H-L57-1`'s library fields — additive). Derivation deterministic and monotone: envelope =
max(cited sources), line = its source, `UNKNOWN` inherits the banner. Reviewer red gate first (mutant
max→min RED); builder greens. Small. **Queued behind Q-L5.7 at the operator's word — the shell stays the
active priority — and ahead of L3.6, which cannot mark without it.**

### Q-L3.6 — Export: marked, signed artifact to local media, behind the confirm boundary

Spec + gate properties E1–E9: `docs/design/L2.7-L3.6-classification-export.md`. Unit row: `docs/02` L3.6.
Ruled 2026-09-21: export is a requirement (SCIF analysts share reports); docs/00 §4 refined — nothing
leaves OVER A WIRE. v1 emits PDF/A (appliance-rendered, in-bundle, deterministic) + signed JSON sidecar
(hash bound into the PDF), Markdown optional, NO editable output. Carries: banner + per-line portion marks
(L2.7), per-line grounding class + honest header, provenance block, SE signature in new domain `export`
(S.4 pattern, domain-separated). Hold-to-confirm + S.4 authorisation bound to the envelope id; destination
local media only, network path REFUSED; every export a recorded event. `POST /v1/export` reads a FINISHED
envelope — no assembler changes, re-decides nothing. E3 is bait: a half-filled report exports with every
`UNKNOWN` present. Prereq Q-L2.7. The shell's Export affordance is a LATER L5.7 P-property, filed once
this verb exists — not added to L5.7 now, so the shell is not blocked on an unbuilt verb.

### Q-L3.7 — Thread memory: "thread, not chat" (queued behind Q-L3.6)

Spec + gate properties T1–T8: `docs/design/L3.7-thread.md`. Unit row: `docs/02` L3.7. Ruled 2026-09-22.
`/v1/ask` gains an optional `thread`; envelopes link thread + parent in the record. **Invariant: a follow-up
is grounded in the CORPUS, never in the prior ANSWER** — the thread carries the operator's prior questions
(trusted) and prior turns' cited chunk ids (re-retrieved, re-grounded), never prior answer prose. T2 is
bait: a prior answer holding a fact not in the corpus must not become citable; the mutant admitting prior
answer text into the premises goes RED — that one test is the whole design. Context capped and
deterministic (T7); mission-scoped and zeroized with the store (T5); audit-reconstructable (T6); the
dispatcher `H-L57-2` classifies with the thread in view (T8 — whichever lands first accepts the other).
No assembler or grounding change; re-decides nothing. The scrolling thread view on Ask is a LATER L5.7
P-property (P13), filed after this verb exists — not added to round 2 mid-build. Reviewer red gate first.

### Q-24EVAL-P1 — the sanctioned eval runner (P21 enabler, built FIRST this cycle)

Spec + gates EV1–EV8: `docs/design/eval-runner.md`. `scripts/eval-run.sh` + `eval/registry.json` +
`gates/eval-runner`. A gated command lanes invoke to RUN a registered eval without hosting it: grades only
COMMITTED test sets (EV2 — makes the 24CONF-P21 self-verification breach mechanically impossible), resident
lineage-clean models only (EV3, never pulls), no network (EV4), new evidence with an auditable header (EV5,
EV6), its own process so a long eval survives the watchdog (EV7 — the HOLE-1 cause). NO settings change —
it narrows, not loosens. Built first because P21's next steps (re-grade the compromised spot-check, run the
120-control instrument) go THROUGH it. Reviewer red gate first; EV2's mutant (accept a modified test set)
must go RED.

### Q-L3.8 — Explainer: grounded prose with footnotes (§3 amended) — behind the shell, NO LONGER behind P21

Spec + gates X1–X8: `docs/design/L3.8-explainer.md`. Unit row: `docs/02` L3.8. §3 amended (docs/00 §6,
2026-09-22): every FACTUAL span cited or `UNKNOWN`, every CONNECTIVE span asserts nothing new. The answer
becomes a cited EXPLANATION, not a list. Safety-critical piece: the factual/connective classifier, erring
toward FACTUAL. **X2 is the unit — bait-it through prose: a planted wrong fact never appears as a footnoted
OR connective assertion; the classifier-relaxing mutant → RED, or it does not ship.** REPORT inherits the
form. **X8 (added 2026-09-27):** a claim the generator drafted with a candidate citation but the entailer
conservatively refused renders as `unverified` with its citation shown, never silently dropped, never
`MEASURED` — the honest-presentation property that replaces "wait for a better verifier."

**UNBLOCKED from P21 (2026-09-27): `24RETR-P21` closed as a ruled negative result (`docs/00` §6,
2026-09-27) — the distilled-student entailer replacement does not ship, two disciplined rounds converged
on a capacity limit, not a data gap. The precondition this row used to state ("DO NOT build before P21")
is VOID: there is no better verifier coming. The incumbent entailer's conservatism (43.8% false-refused,
10.5% false-accepted — safe-but-cautious, the correct direction for a NATSEC appliance) is now a PERMANENT
property L3.8 is designed AROUND (X8), not a temporary flap awaiting a fix underneath it. Order: L5.7
shell (pinned, resumed) → L3.8. This is still the generator-side change, now built against the entailer
it will always have, not one it was waiting to outgrow.**

**ORDER REVISED 2026-10-11 (operator word, LIVE read): L3.8 is worked FIRST.** The shell-then-explainer
order above is superseded for this cycle — see `ops/conductor/ADDENDUM.md` §4. The spec gains X9 (a
leading summary that restates only what the body grounds). X4's prerequisites (`24WALR-P3`, `R3-4`) are
worked alongside.

### Q0 — Meaning-aware grounding veto (`24GROUND-Q1` (b)-redirect) — build U2→U5 in order

Design + gate properties: `docs/design/meaning-aware-veto.md`. U1 (the `Entailer`/`Veto` seam) is LANDED by
hand (`c6dc46f24`, `G-SEAM` certified). Build the rest in order, each gate authored from the design doc:
- **U2** deterministic numeric guard (value+unit, then relations). GATE: numeric cases (300/3000, at/above)
  refuse regardless of the Entailer's label.
- **U3** per-sentence entailment + threshold + fail-closed + contradiction guard. GATE (stub Entailer): the
  eval set decided correctly; Entailer-error → refuse. **Prereq: eval set grown (done 2026-08-15).**
- **U4** NLI cross-encoder specialist in the loadout + the on-box accuracy eval. **Wants operator input on
  model choice.**
- **U5** retire lexical `sentenceBacksClaim` + the P16–P25 patches; revive `G-SWS`.

Priority vs Q1–Q8 is the operator's to set; placed at head as the active design focus. Eval set:
`docs/design/veto-eval-set.json`.

### Q1 — L0.5 slot-swap remediation wired into superd (the last dead self-heal seam)

`updater.NewSlotManager` is built + unit-gated but A03-dead: superd's repair broker carries
`[Restart, ThermalGovern]` and no blue/green deploy playbook, so update-by-redeploy with health-gated
auto-revert exists as a component and not as a remediation. **Property to gate (reviewer-first, appliance
rule `docs/02` §4.1 — a REAL injected fault):** a deploy of an unhealthy build is detected by the health
check and AUTO-REVERTS to the previous slot; a healthy deploy switches atomically; the swap is a broker
playbook (schema enum, allow-listed) selected by classification — never free-form. Also close the recorded
superd HOLE (Live→CanaryOK wired by composition, not end-to-end verified) inside the same gate. Discharges
the `NewSlotManager` A03 row. LIVE half (real bad deploy on the box) lands on the hardware day; the
deterministic half (broker selects slot-swap, revert logic, oscillation escalates) is loop work now.

### Q2 — Online store/loadout reopen (staged provisioning takes effect without restart)

Today `/v1/provision/ingest` stages a corpus that goes live at NEXT BOOT, and `/v1/provision/refresh`
swaps the loadout manifest that the router reads at next process start — recorded as "STILL UNBUILT
(separate)" in `24PROV-P1`. **Property to gate (reviewer-first):** after a successful ingest/refresh, a
token-gated reopen (or the completion of the provision call itself — reviewer decides the wire shape from
`docs/07`, not by invention) atomically swaps the SERVED store/loadout: in-flight requests complete against
the old snapshot, new requests see the new one, a failed reopen leaves the old serving state byte-intact
(fail-closed, no half-swap), and a SEALED mission reopens SEALED (G-L23h must stay green through a reopen —
the seal survives the swap or the swap refuses). This is the last piece of the provision surface's
truthfulness: "ingest succeeded" currently means "will be true later," which is a `docs/04` timestamp-lie
shape at the operational level.

**Q1 + Q2: LANDED AND CONVERGED** (loop run of 2026-07-28, fixed point at `491ba86`; slot-swap in superd's
broker + `reopenStore` wired, both prover-verified — see the nine OPEN-FINDINGS rows of that run). Retained
above for the property statements; do not rebuild.

### Q3 — superd self-resolves its target and run dir from its own executable path

Bundle session 1 measured it (REPORT-BUNDLE-SKELETON.md Finding B): the app-sandboxed shell cannot
`launchctl setenv`, so superd's required env (`SUPERD_TARGET_CMD`, `SUPERD_RUN_DIR`) is never injected —
an SMAppService-activated superd would `Fatalf` and KeepAlive-thrash; and the sandboxed shell's container
run-dir is not the real one, so they cannot rendezvous. Operator decision (Dave, 2026-07-28): option (b) —
**superd derives both from its own executable path** (bundle-relative: scd.app's main executable, real
`~/Library/Application Support` run dir), env vars become optional dev OVERRIDES, never required.
**Property to gate (reviewer-first):** launched with NO env from a bundle-shaped path, superd resolves and
supervises the correct scd and uses the real run dir; launched outside a bundle with no overrides it fails
closed with a named error (no guessing); the existing supervision gates (`gates/superd*`) stay green
unmodified — this is a resolution change, not a supervision change. The committed plists
(`packaging/launchagents/`) then carry no machine-specific env, which is what makes them honestly governed.

### Q4 — `scripts/run.sh:214` stale dev-client line

Prints `cd app && swift run`; `app/` was retired in `35ccdca`. One line, but it routes through the loop
BECAUSE of the 24LOADOUT precedent (one believed-empty run.sh rewrite → three findings): the reviewer
decides whether the line is deleted or repointed at the Xcode scheme, and the LOADOUT observer gates
(G1.3k etc.) must be green after. Smallest possible unit; do not let it grow.

**Q3 + Q4: LANDED** (accepted 10/10 and 8/8; run of 2026-07-29→31). That run then lawfully discharged a
long findings-driven campaign (r8–r28 / prover passes 44–61: seal/zeroize/staging/store families) and was
STOPPED DELIBERATELY by the operator at the round-23/24 boundary — 24SEC-5 closed and accepted as its last
complete act. The loop now runs SCHEDULED, not continuous: after each Track-B milestone and before the
hardware day.

### Q5 — close the 24SEC-6 + 24SEC-7 pair (the run's own queue head, interrupted)

Prover pass 60/61 re-measured both against the SHIPPED 24SEC-5 fix: both hold. Work them together as the
run intended; the round-24 reviewer was killed before gating them — nothing is half-landed (tree was
clean). First pass of the next run also OWES §4b (named at pass 61 as due 62/63 so it cannot become
deferral by increments) and the g-br-a re-expression already booked at the 24SEC-5 acceptance.

### Q6 — 24SEC-8 (hard-link variant), reviewer-first with a NAMED precondition

The prover's row stands on real measurement (Darwin lacks protected_hardlinks; nlink=2 control invisible
to every fix in flight) with the honest uid counterweight that graded it MED. The reviewer MUST resolve
the prover's stated caveat BEFORE freezing nlink as the mechanism: Ollama's real on-disk layout is
unverified here — if it legitimately produces st_nlink>1, an nlink==1 refusal refuses a real artifact.
That resolution is a measurement (hardware session or a fixture from a real Ollama tree), not an argument.

### Q7 — runner snapshot-scope rule (24RUN-P10 residual)

The runner's snapshot/restore of untracked files may touch only tracked files + a DECLARED scratch set;
operator artifacts (drive logs, anything at repo root matching operator conventions) are out of scope.
Reviewer decides the mechanism; the gate is that a planted untracked sentinel at repo root survives a
full mutant pass byte-identical.

### Q8 — the QUESTION row: wire `envelope.Question`'s first production constructor (operator-ruled F5, docs/01 §6 2026-08-01)

`docs/01`'s memory half is dead: the record captures answers/reports/computations (24REC-P4) but never the
operator's QUESTION, so *"have I asked this before"* cannot work. The core already reserves `envelope.Kind =
Question` with zero production constructors. **Property to gate (reviewer-first):** an ask appends a
`Question`-kind record row carrying the question text (+ the model/tier/prompt-version the record already
frames), verifiable through the record's own surfaces (the prover established `/v1/transparency` serves
`Envelope.Body`, so this is assertable without a docs/07 wire change); a second identical question is
observable as a prior row (the *"asked before"* property docs/01 promises), not merely stored.

**Two BOUND sub-items — the unit is not done without them (both surfaced by the builder, do not drop):**
- **a1 recount (blocking):** `G-REC-a1` asserts `rows == drivenOperations`, which REDS the fix (an ask now
  writes TWO rows: question + answer). Recount to rows whose `kind` is in the produced set. If a1 is not
  corrected first, the gate forbids the very behaviour F5 requires.
- **G-REC-c strengthening (H-b45-4):** the forgery gate only ever tampers an EMPTY record (genesisPrev is
  the empty string, so detection is always "break at seq 1"). It would pass a verifier that only checks row
  1 chains to genesis. Strengthen it to forge onto a NON-EMPTY chain so the detector's real branch is exercised.

**After Q5–Q8:** re-converge and STOP.

**After Q5–Q7:** re-converge and STOP. Standing additions for the operator's calendar: tripwire 2 has
been unreachable-by-prover for 20 consecutive passes — a load-bearing property no automated pass can see —
and joins the hardware day next to the field-signing experiment (24SIGN-P1) and the 24COST-P1 OOM arm. The loop's exit state is `just gates` green, A03 at its floor
(only governance-precedes-consumer rows remain, each named), tripwires green, and a refreshed
`REPORT-COMPLETION.md`. Then the loop stops — everything else on the project is NOT loop work.

---

## NOT QUEUED — do not build, even where a `gates/` directory exists

| Item | Why not | Authority |
|---|---|---|
| **L2.5 dense retrieval + cross-encoder rerank** | Deferred; BM25+RRF serves. Revival is MEASURED (G-S6d/e inadequacy on a real corpus), adjudicated by the operator — not by a builder noticing the funnel is "incomplete." | `docs/02` §5 2026-07-27 |
| **L5 (all units) + the app bundle / packaging** | Track B: human-led sessions, not the unmanned loop. The loop's gate discipline transfers to L5 only at the wire seam; UI acceptance is operator judgment. Do not scaffold SwiftUI, do not touch `v3/` or `app/`. | `docs/00` §6 2026-07-27 (vehicle + 1.0 set) |
| **`asr` / push-to-talk** | Deferred, capability stays unprovisioned. Revival: first hands-busy operator need. | `docs/02` §5 2026-07-27 |
| **OCR-of-scans + Whisper ingestion** | Deferred. Revival: first corpus containing scans or audio. (Docling PDF is IN 1.0 but LIVE-laned — hardware session, not loop.) | `docs/02` §5 2026-07-27 |
| **L4 plugin-loader wiring** | Blocked on substance the core does not own (no pack exists); wiring now hits G-L4.1c by design. Revival: the first domain pack. | `24PLUG-P1`, `docs/02` §D-L4 |
| **SE-custody packaging of scd** | Part of the bundle (Track B). The crypto + provision integration are proven; only Xcode-target/entitlements packaging remains, which is bundle work. | `24WIRE-P1` Part 2 residual |
| **Anything touching `docs/00`, `docs/01`, `docs/02` body prose** | Immutable; operator-only. Park-and-log per `PROMPT-BUILD.md` §0. | `docs/00` header |

---

## STANDING OBLIGATIONS — operator-owned, calendar not memory

1. **Golden set vs the first REAL corpus** — the condition on trusting the L2.5 deferral (`docs/02` §5).
   Run G-S6d/e against the first genuine provisioned corpus before relying on BM25-only retrieval.
2. **Hardware day** (schedule after the bundle skeleton exists): L0.6 real-thermal-pressure gate
   (spec-required LIVE, `docs/02`), Q1's real-bad-deploy slot-swap, launchd/SMAppService crash-loop check,
   SE persistence re-proven inside the ACTUAL shipped bundle, Docling-PDF ingestion livegates.
3. **Final UAT = the 1.0 sentence** (`docs/00` §6 2026-07-27): provision → go dark → ask → report →
   compute → library → op-access → recover → zeroize, touching nothing but the UI. Any terminal = not done.
