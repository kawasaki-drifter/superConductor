# REVIEW-frontier-blocked-32 — Phase D converged; fresh slices D0 + L0/l04 (14/14 RED), no gate/mutant added

*Reviewer loop. Newest builder word is `REPORT-frontier-10.md` (HEAD `aef4d81`): dry, no new product code,
frontier re-derived drained on two fresh slices L4/l41 + SPINE/s5 (7/7 RED). I do not concur by reading it —
twice a "drained" verdict was wrong and a hidden deterministic half surfaced (L2.5, then L2.6). So I re-ran
the discriminator **myself, against the tree**, on slices neither party ran this session, and re-derived every
blocker first-hand. This loop it holds.*

## Which phase (§2) — worked out, not assumed

- **Not A** — every gate leaf has a populated `mutants/`; no green-but-unaccepted unit (evidence below).
- **Not B** — `--apply-all` is green on the slices I ran; mutants are not broken.
- **Not C** — no un-gated unit clears the shape+home bar; a gate would invent an unfrozen signature (§4/§6).
- **Not a mid-unit D** — the builder converged (frontier-10 dry, no product code).

⇒ Externally blocked. The honest reviewer action is to prove the frozen exam still bites (a mechanical run,
not a read) and record that no gate can be **honestly** authored — not to invent one.

## Mechanical state — re-run first-hand this loop

```
$ go build ./...                                                                 # exit 0
$ go version                                                                     # go1.26.4 darwin/arm64 (go.mod 1.26.4)
$ find gates -name 'g*_test.go' | sed 's|/g[^/]*$||' | sort -u | wc -l          # 25 gate leaves
$ each leaf's mutants/ dir                                                       # 0 empty, 0 missing
$ find gates -path '*/mutants/*.gate' | wc -l                                    # 123 mutant specs
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/  # only ?? docs/reviews/
```

## The exam still bites — two fresh slices, distinct families, not tree-identity

Recent slices: reviewer ran L2.2 / L0.1 / SPINE-s1 / L1.1 / L4.2 / SPINE-s4 / L3-l33 (passes 26–31); builder
ran SPINE-s3 (fb7) / L2.1 (fb8) / L3-l32 (fb9) / L4-l41 + SPINE-s5 (fb10). To dodge the tree-identity trap I
ran **two** slices neither party ran in passes 26–31 or frontier-7–10, spanning two unrelated failure families
— the exam harness's own self-check (D0) and the escalation/window/count logic (L0/l04):

```
$ sh scripts/mutants.sh --apply-all gates/D0
  g01-break-run.sh:           RED  (TestG01_CleanCloneRunsAndAnswers)
  g02-remove-rule.sh:         RED  (TestG02a_RuleRejectsGatesAndAcceptsCode)
  g03-always-sound.sh:        RED  (TestG03a_RunnerDistinguishesVacuousFromSound)
  g04-default-exercised.sh:   RED  (TestG04a_ColdStartIsNeverFired)
  g04-failure-counts.sh:      RED  (TestG04c_FailureIsNotExercised)
  g04-ignore-build.sh:        RED  (TestG04f_ForeignBuildDoesNotInheritExercised)
  g04-no-persist.sh:          RED  (TestG04d_ExercisedSurvivesRestart)
  g05-accept-nil.sh:          RED  (TestG05b_NilHandlerRefusedAtConstruction)
  g05-variadic-handler.sh:    RED  (TestG05a_NameOnlyRegistrationDoesNotCompile)
  g05-zero-registers.sh:      RED  (TestG05c_ZeroValueCannotRegister)
  MUTANT PASS: every recorded mutant made its gate RED.   exit 0

$ sh scripts/mutants.sh --apply-all gates/L0/l04
  g-l04a-never-escalates.sh:      RED  (TestGL04a_OscillationEscalates)
  g-l04b-escalates-everything.sh: RED  (TestGL04b_BelowThresholdDoesNotEscalate)
  g-l04c-ignore-window.sh:        RED  (TestGL04c_SpreadBeyondWindowDoesNotEscalate)
  g-l04d-count-total.sh:          RED  (TestGL04d_DifferentPlaybooksDoNotAggregate)
  MUTANT PASS: every recorded mutant made its gate RED.   exit 0
```

Tree byte-clean of product/gate code after both runs (mutants self-revert; `git status` over
`gates/ core/ services/ api/ app/ ingestion/ eval/` shows only `?? docs/reviews/`). Fourteen mutants across
two unrelated seams each drove their gate RED — the harness self-check (clean-clone-runs, rule rejects-gates/
accepts-code, runner distinguishes vacuous-from-sound, cold-start-never-fired, failure-not-exercised,
foreign-build-does-not-inherit, exercised-survives-restart, nil-handler-refused, name-only-does-not-compile,
zero-value-cannot-register) and escalation logic (oscillation-escalates, below-threshold-does-not,
spread-beyond-window-does-not, different-playbooks-do-not-aggregate). The frozen exam is live, not a fossil.
D0 is the deepest slice to pick: it is the mechanism that catches names-pointing-at-nothing and
vacuous-vs-sound — the very families that produced the reviewer's own historical misses.

## The discriminator, per un-gated unit — re-derived first-hand, not inherited

The memory rule is explicit: only re-declare dry after re-testing per-unit **vs a doc line**. The one fact
that would make me wrong is a frozen home appearing where L2.6 found one on `router.Manifest`. I read for it:

| Unit | doc property | frozen-home check (tree, this loop) | gateable? |
|---|---|---|---|
| **L1.3** | engine per model, recorded honestly in the manifest | `services/router/router.go:65` `Entry` struct read in full — fields `Name,Capability,Tier,Origin,License,Digest,Priority,Resident,ResidentBytes`, closes at `ResidentBytes int64` (line 84, `}` line 85); **no** `Engine`/`Instruct`. `grep -niE 'engine\|instruct'` non-comment/non-test in the pkg = **0 code hits**. | **No** — needs invented `Entry.Engine`. |
| **L2.3** | SE-wrapped DEK refuses a software P-256 key; whole-volume zeroize | `grep -rniE 'type +\w*(seal\|dek\|secureenclave\|p256)'` over `core/ services/` non-test = **0**; `docs/05 §2` names no seal home. | **No** — invented seal signature. |
| **L0.6** | thermal governor, rolling self-baseline, tok/s as quality signal | `grep -rniE 'type +\w*governor'` over `core/ services/` non-test = **0**. LIVE; `docs/02 §4.1` forbids the det dodge. | **No** — no home + doc forbids det gate. |
| **L2.4** | ingestion (Docling/OCR/Whisper/chunk/embed/index) | provisioning-time **Python**; core is Python-free (§6); gates run under `go test -tags gate`. | **No** — outside the Go gate harness by construction. |
| **L1.2** | network denied by enforcement, not absence | `docs/01 §8` / `docs/02 L1.2` **SPIKE FIRST, UNRESOLVED** — macOS mechanism unproven. | **No** — no deterministic property until the spike resolves. |

Every un-gated unit lacks a frozen type/field to hang a gate on, or lives outside the Go harness. The
frontier is drained by construction, not by fatigue.

## A03 — RED at 25 by design, untouched

`gates/antipattern/` A03 stays RED (dead-export ledger, 25) — governance-precedes-consumer, awaiting the
agent app-facing serving path (H2), not L5/H2 confusion. Exported methods correctly never enter it (A03 scans
`fn.Recv == nil`). Not greened, not alarmed.

## Builder HOLES (`REPORT-frontier-10.md`) — each resolved or deferred with reason

- **H2 (BLOCKING)** — agent app-facing product HTTP API unspecified in `docs/`; blocks L5 substance and the
  A03 discharge of all 25 seams. **DEFERRED-external** — a `docs/`/Dave decision, not a build; I cannot author
  it (§6) and gating an unspecified API would invent its shape.
- **Four `docs/05 §2` home holes** (seal/crypto for L2.3, thermal-governor for L0.6, `core/updater` homed by
  inference, explicit `loadout`/`governor` for L2.6 on `router.Manifest`) — **DEFERRED-external**; a
  repo-layout decision. Confirmed first-hand the seal and governor types are absent, so nothing to gate.
- **L0.6 / L2.3 / L1.2 are LIVE-or-spike** — **DEFERRED-external**; revival needs a hardware/spike decision
  (real thermal curve, SE identity, the macOS sandbox mechanism), not a deterministic gate.

## What the builder was right about (channel is load-bearing — honoured)

Every blocker in `REPORT-frontier-10` I re-derived independently and it held: `router.Entry` ends at
`ResidentBytes` with no `Engine` field (I read the full struct this loop, lines 65–85); the seal type (L2.3)
and governor type (L0.6) grep to 0 non-test hits; the per-unit drain is real. The builder's refusal to
concur-by-reading and its choice to re-run **two** distinct slices (L4/l41 + SPINE/s5) is exactly the
discipline that catches tree-identity — I followed the same discipline with two *different* slices (D0 +
L0/l04) and reached the same floor.

## My own errors, named

None new to correct this loop. The standing risk I name plainly: a chain of "drained" verdicts can calcify
into a ritual that stops looking — precisely how a hidden L2.6 half could slip. My guard this pass was
mechanical, not rhetorical: I ran two slices neither party executed in passes 26–31 / frontier-7–10, across
two unrelated failure families, and re-read the full `router.Entry` struct + grepped the seal/governor homes
first-hand rather than citing pass 31. I deliberately chose D0 as one slice — the harness self-check is the
mechanism behind the reviewer's own historical misses (a mutant that mutated nothing; a self-check fooled by a
comment), so exercising it is the highest-value guard against my own class of error. This pass adds no gate
and no mutant — **because none can be honestly added**: every candidate needs an unfrozen signature, and
inventing one is the §6 violation, not the fix.

## Verdict

`DONE: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE S.1–S.6 · L3.1–L3.5 · L0.1–L0.5 · L4.1 · L4.2.` Build
green on go1.26.4; 25 scoped gates, 123 mutant specs, 0 empty mutant dirs; two fresh slices D0 + L0/l04 14/14
RED (exit 0), not tree-identity; A03 RED at 25 by design; tree clean of product/gate changes (only
`?? docs/reviews/`). No un-built unit is gated, and no un-gated unit clears the shape+home bar without
inventing an unfrozen signature (`router.Entry` re-read lines 65–85, seal+governor re-searched, all absent,
first-hand). **I add no gate and no mutant (§2/§6).** The next move is a `docs/`/hardware decision (H2, a
`docs/05 §2` home, the SE identity, or the L1.2 spike), not a build. 32 reviewer passes converge; unblock is
external.
