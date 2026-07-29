# `gates/D0` — the frozen contract

*Written by the reviewer **without reading any implementation**, on purpose: a gate written against what exists
learns the implementation's shape, which is how all fifteen of `docs/04` shipped.*

**Implement to these signatures.** The gates import the real package — **a drift means the gate does not
compile, and that is red.**

---

## `core/capability`

```go
package capability

import "context"

// Handler does the work. There is no capability without one.
type Handler func(ctx context.Context, in []byte) (out []byte, err error)

// Capability has ONLY unexported fields.
//
// Load-bearing, and the whole gate: a struct literal from another package cannot set a
// handler, so New is the ONLY door. Not "a check at startup" — a previous build had exactly
// that check, and seven phantom tools shipped and were advertised to the operator before it
// ever ran (docs/04 #3).
type Capability struct { /* unexported only */ }

// New is the only constructor.
//
//   - h is POSITIONAL and REQUIRED. New("x") is a COMPILE ERROR (not enough arguments).
//   - h == nil is refused HERE, at construction. Go cannot make nil a compile error, so this
//     is the honest limit of the claim: THE DOOR IS NARROW, NOT ABSENT.
func New(name string, h Handler) (Capability, error)

func (c Capability) Name() string

// NewRegistry takes the ledger path because `exercised` MUST survive a restart (G0.4d).
// A status that resets on restart is a liveness probe, not a ledger — and someone would be
// hand-writing a status document again by Thursday.
//
// THE LEDGER IS KEYED BY (build identity, capability name) — NOT BY NAME ALONE.
// build identity = sha256 of the RUNNING EXECUTABLE (os.Executable, hashed once here).
// The signature does not change; this is internal.
//
// Why: keyed by name alone, a later build that changes a handler but keeps the name INHERITS
// the old `exercised`. That is "bound to a name, not the artefact" (docs/04 #7) reproduced
// inside the mechanism built to prevent exactly that drift — the same defect as a trust tier
// bound to a model tag, where `ollama cp` swaps the weights under the label.
// The answer is docs/01 §2.3's answer: HASH THE ARTEFACT.
//
// Consequence, and it is correct: every rebuild resets every capability to never-fired until
// it re-proves. "This build has never actually run its report path" is precisely the fact the
// ledger exists to tell you. Restart != rebuild, so G0.4d still holds.
func NewRegistry(ledgerPath string) (*Registry, error)

type Registry struct { /* unexported only */ }

// Register takes a Capability. It never takes a name.
func (r *Registry) Register(c Capability) error

// Names is DERIVED from the registration map. There is no second list to drift from it —
// a previous build's second list carried seven names with no handlers.
func (r *Registry) Names() []string

// Invoke runs the handler and records first SUCCESS.
func (r *Registry) Invoke(ctx context.Context, name string, in []byte) ([]byte, error)

type State string

const (
	NeverFired State = "never-fired"
	Exercised  State = "exercised"
)

// Status: absent from the map == never registered. Two states, not three — "registered" is
// the precondition for appearing at all, not a state.
func (r *Registry) Status() map[string]State
```

## The ledger file — format is contract, not an implementation detail

```json
{"build": "<sha256 hex of the executable>", "exercised": ["alpha", "bravo"]}
```

Written atomically (temp + rename). **Absent or unparseable ⇒ everything is `never-fired`** — never an error
that stops the process. *A status ledger that can refuse to boot the box is worse than no status ledger.*

**Why the format is contract:** G0.4f must observe that a **foreign build's ledger is not honoured**. To observe
that, the gate has to be able to **write one**. Asking the implementation *"did you ignore it?"* would be
trusting the thing under test — the proxy problem (`docs/04` #10) that has bitten three times.

## The run contract

**`docs/05-REPO.md` §4** — `.run/address`, `.run/pids`, the topology. **Not repeated here.**

## Forbidden, tree-wide

Enforced by `gates/antipattern/`, not restated here.

---

## The three subtleties the gates check, and an implementation will likely miss

1. **`exercised` means SUCCEEDED.** A handler that ran and returned an error has **not** been exercised — it
   has never been shown to work. *"It executed" is not "it worked"* (`docs/04` #14).
2. **`exercised` survives a restart** — a durable fact about the build, not about the process.
3. **The zero value must be unregisterable.** If `Register(Capability{})` succeeds, the unexported-fields door
   has a second entrance and G0.5a is decorative.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-28 | **D0.3 runner: a mutant may mutate anything EXCEPT the gate directory of the unit it is certifying** (was: anything outside `gates/`), and mutating the unit's own gate dir is refused loudly as SELF-MUTATION. **No gate changed**; G0.3a/b/c are frozen and green. | Builder finding **F-RET-1**. The old `grep -v '^gates/'` assumed the thing a gate observes always lives outside `gates/`. `gates/retraction`'s G-RET-b observes the `RETRACTED` directives, whose entire input surface is `gates/*/CONTRACT.md`, so the anti-vacuity half of that unit had **no runnable mutant at all** — a gates/-only mutation collapsed to "changed nothing" and failed the pass. The new rule is what was always meant. Its own negative control is recorded: with the SELF-MUTATION refusal stripped, a mutant that injects `t.Fatal` into the gate under test is counted **RED** — theatre certifying nothing. `REVIEW-retraction-accept.md` §3. |
| 2026-07-28 | **D0.3 runner: the restore returns the tree to its PRE-MUTATION state (snapshot), not to HEAD.** | Consequence of the row above: with `gates/` in scope, the old "revert every dirty file to HEAD" restore would have destroyed the reviewer's in-flight contract edits. **Measured, not reasoned**: the first draft subtracted the pre-dirty set instead, and `gates/D0`'s own `g03-always-sound.sh` — which mutates `scripts/mutants.sh` — landed on a dirty copy of that script, was neither seen nor undone, and left `calibrate` reporting `SOUND` unconditionally (the runner's own fake control) live in the working tree. **G0.3c caught it.** The second draft then restored nothing on the success path because it read `git diff` after `reset --soft`, when the mutation is STAGED; `git diff HEAD` is the fix. Both errors are the reviewer's and both were caught by D0's gates, not by reading. |
| 2026-07-29 | **G0.6 ADDED — the tripwire index does not park a tripwire this round could have observed.** A new gate, not a change to a frozen one: `just tripwire`'s `unreachable-per-round` block is scanned, and every entry that does not declare `livegate` is RUN; the gate reds if one executes green. Mutants `g06-park-a-deterministic-gate` and `g06-park-on-the-index-line`. | `OPEN-FINDINGS` **24TRIP-P5**. Four deterministic content-guard gates (`TestGGOb_MaxScreeningBlocksUnsafe`, `TestGGOd_OperationalModeLiftsBlock`, `TestGGOf_GuardOfflineDegradesVisibly`, `TestGGOWireB_UnsafeOperatorFacingWithheld`) sat under a heading that says no automated round can see them, while printing `-tags gate` commands. Re-measured before accepting: rc=0 ran=1 skip=0 for all four, 2.75 s total. **Second occurrence in the same list** — `24MUT-P2` fixed it for `worthalook` and the correction sits in the recipe seven lines above the four it left behind. No mutant can catch a mislabelled index (a mutant certifies a gate; nothing owned the label), which is why the durable invariant needed a gate rather than a third correction. Placed in D0 because D0 owns the exam's own machinery, alongside G0.2c and G0.3. **Its own first draft was defeated by prose**: matching the phrase alone opened the block at a comment quoting it, and three EXECUTED tripwires were reported as offenders — the `gate/`-singular shape, in the gate written to stop mislabelling. A negative control for that now ships with it. |
| 2026-07-29 | **G0.7 ADDED — an index line that claims it was observed this round must have been observed.** A new gate, not a change to a frozen one. With it, `scripts/tripwire-observe.sh`: every executed tripwire line is now PRINTED BY the observation that produced it, against a count declared on the line, and a mismatch is RED. Mutants `g07-observer-accepts-a-shortfall`, `g07-bare-go-test-bypasses-the-observer`, `g07-wrapper-swallows-a-red-observation`. | `OPEN-FINDINGS` **24TRIP-P6**. `just tripwire` judged every tripwire by `go test`'s exit code, and `go test -run` matching NO test exits 0; 18 of 19 executed lines had no execution assertion. Re-measured before accepting, both of the prover's cases on this box: renaming `TestG22g_RecordRefusesRawDML`, and flipping ONE build-tag character on its file to `gate && livegate` — each gave exit 0 `deterministic subset GREEN` with the line and its teeth still printing; each is RED now. **The guard already existed and was in the wrong file** — the same rename gives `mutants.sh --apply` exit 4 *"GATE DID NOT EXECUTE"*. It is the MIRROR of G0.6: the parked list is a capability statement and had a gate; the executed list is a proof statement and had none. The count is EXACT, not a floor, so a five-member family that loses one member is a shortfall rather than a narrowing nobody sees; `--want 0` is refused, because a declaration of zero is how this would be switched off one line at a time. |
| 2026-07-29 | **G0.8 ADDED — a tripwire's named teeth must exist, and a line that says it has none must be telling the truth.** Mutants `g08-name-teeth-that-do-not-exist`, `g08-mark-a-real-mutant-as-having-none`. | `OPEN-FINDINGS` **24MUT-P4** (and the tail of **24MUT-P3**). Seven bracketed names in the parked LIVE block resolved to `.md` notes and nothing runnable — `--apply-live gates/provision` answers *"no mutants"*, exit 2 — while `just mutants` passed the unit. Checked in BOTH directions on purpose: a name that does not resolve must carry `NO RUNNABLE MUTANT`, **and** a line carrying that marking while its mutant exists is equally red. A one-directional honesty marking becomes the cheapest way to silence the gate, which is how the never-fired label spread the first time. One name, `g24i-screen-never-tags`, resolved to no file of any kind and was DELETED rather than marked: a name pointing at nothing is `docs/04` #3, and marking it would have preserved the fiction. |
| 2026-07-29 | **G0.9 ADDED — a finding id cited anywhere in the tree must exist as a row in `OPEN-FINDINGS.md`.** Mutants `g09-cite-a-finding-with-no-row`, `g09-cite-in-a-gate-contract`. **Ships with three ids DECLARED as known-unrouted** (`24MUT-P3`, `24RUN-P3`, `23L24-P1`), each named with its lane, under a `maxKnown` ceiling that may only go down. | `OPEN-FINDINGS` **24LEDGER-P1**. Two ids were cited as "recorded" across four commits with no row in the ledger that routes lanes; one of them, `24RUN-P3`, is a live defect that leaves the product MUTATED. The 2026-07-23 META SEVERE recurring — the receptacle exists now and was simply not used. **Why declared rather than red:** the reviewer does not write rows, rewriting the citations would hide the finding, and a permanently-red gate has a MEASURED cost here (A04 and A05 regressed silently for nine commits behind `gates/antipattern`'s standing A03 red). The declaration is checked in both directions — an id declared here that acquires a row reds until the declaration is deleted — so it cannot outlive its defect, and any id NOT on the list reds at once. **It found a third instance on its first run**: `23L24-P1`, a mis-citation of `24L24-P1`, in a `REVIEW` (corrected) and a `REPORT` (the builder's, left alone). The row parser keys on the FIRST COLUMN, not on presence: at the commit that filed 24LEDGER-P1, `grep -c 24MUT-P3 OPEN-FINDINGS.md` already answered 2, because the new rows mention the unrouted ids in their bodies — a presence check would have gone green over the exact defect it was written for. |
| 2026-07-28 | **D0.3 runner: in a single-gate-file dir, `--verify-coverage` decides coverage per GATE (top-level `Test` function) rather than per gate FILE.** A file declaring zero `Test` functions is MISSING, never covered. | Builder finding **F-RET-2**. The fallback's premise — "with exactly one gate file there is no other gate the mutants could belong to" — is true of the *file* and false of the *gate*: `gates/retraction` is one file and two gates, and the old form would have read COVERED off a single G-RET-a mutant with **G-RET-b certified by nothing**. That is `24MUT-P2`'s own shape (honest gate, unobserved verdict) one layer up, in the function that row corrected. Measured across all 18 single-gate-file dirs before landing; the one unit newly flagged was `gates/worthalook` (**G-WAL-a had no mutant at all**), now closed. The zero-`Test`-functions clause is there because the first draft read such a file as covered off nothing — `docs/04` #3 inside the amendment written to close `docs/04` #3; **G0.3b caught it.** |
| 2026-07-29 | **G0.10 ADDED — every `PROMPT-PROVE` §3 tripwire resolves to a declared line in the recipe, by name.** A new gate, and the first quantitative one over the index: `declaredIndex` in `gates/D0/g10_tripwire_membership_test.go` lists all 19 executed observations with their exact `--want` counts, compared to the recipe's executed block **in both directions**; and each of the five §3 properties is held to a carrier — an executed observation, or an entry in `parkedSection3` whose marker text the recipe must actually print. Mutants `g10-delete-a-tripwire-line`, `g10-lower-a-declared-count`, `g10-drop-the-parked-sec3-entry`. **Also, G0.7 REOPENED (frozen gate, changed with reason):** its hand-typed-index-line rule keyed on the `->` glyph and now keys on the CLAIM — any hand-printed line in the executed block carrying a green-word (`green`, `EXECUTED`, `--- PASS`, `PASSED`) is a forged observation, `UNREACHABLE` the only carve-out, and `printf` is judged like `echo`. New mutant `g07-forge-a-green-line-without-the-glyph`. | `OPEN-FINDINGS` **24TRIP-P7**. `24TRIP-P6` made the index and the execution one list, which closed the rename/retag vector and left the cheaper one open: DELETE the line. Both existing scanners are per-line predicates over the lines that are PRESENT, and the only quantitative assertion anywhere was G0.7's `observations == 0` — a floor of ONE. The prover measured, one edit to the justfile: the three physical lines of `no-unauthenticated-file-read` (§3 tripwire #5) deleted → `just tripwire` exit 0, the word "unauthenticated" absent from its output entirely, `deterministic subset GREEN`, and `gates/D0` ok with G0.6/G0.7/G0.8/G0.9 green. `gates/STORE` kept the test and its certified-RED mutant, so `just gates` and `just mutants` were unaffected — **the gate survived and its status as a per-round tripwire did not.** All three G0.7 mutants and every negative control perturb a line that is present; a mutant that DELETES one was not in the set, because the model of the defect was *"an author writes something dishonest"* and the cheaper failure is *"an author writes nothing at all"*. **The honest bound is deliberate** (`24TRIP-P7` fix property 4): a genuinely-retired tripwire stays retirable, by editing `declaredIndex` — a FROZEN gate, so the edit needs a reason in this table. Retirement is a reviewer decision, never a side effect of editing the justfile. **What it does NOT claim:** that the 19 are the right set. Only that the set does not change without the reviewer, and that no §3 property loses its last carrier in silence. |
| 2026-07-29 | **G0.7 REOPENED (2) — the observer evaluates MEMBERSHIP and EXECUTION as two rules, in that order, and counts `go test -json` events rather than transcript text.** `scripts/tripwire-observe.sh`: `ran + skipped == want` is checked under every skip policy and STATED in the UNREACHABLE line; the skip counter is anchored to top level like the pass counter. New mutants `g07-unreachable-returns-before-the-count`, `g07-count-subtest-skips-as-skips`, `g07-count-the-transcript-not-the-report`. `g07-observer-accepts-a-shortfall` re-anchored to `selected -ne want`. | `OPEN-FINDINGS` **24TRIP-P8** and **24TRIP-P9**. P8: the `--skip unreachable` branch returned 0 ABOVE the count check, so the declared `--want` was inert at any value — `2`, `5`, `99`, `1` over one selection all byte-identical, exit 0 — and the count was not even printed, so the operator could not check it either. **Live on tripwire #1**, `--want 4` over a four-member seal family with three members skipping every round on this host; the row is the builder's `F-fd-4`, re-measured. **The gate's own control table blessed the branch** (`{"a test that SKIPS, declared unreachable", …}` was all it said about the flag), which is why no mutant could reach past it — two individually-correct rules conflated by their ordering. The line now reads `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared)`. P9: `ran` was `grep -c '^--- PASS'` over the transcript of the very tests it was counting — the observed party writing the observer's evidence, and a proxy where an effect was required. One test printing two `--- PASS:` lines at column 0 satisfied `--want 3`. **Measured, not assumed:** `go test -json` escapes anything a test prints into an `Output` event and defeats the forgery, but the `--bin` path needs `-test.v=test2json` — plain `-test.v` piped through `go tool test2json` reconstructs events from the TEXT and forges exactly as before. Secondary, same channel change: `ran` was anchored and `skipped` was not, so one skipped SUBTEST disarmed a top-level declaration. |
| 2026-07-29 | **G0.11 ADDED — a tripwire index line declares WHAT IT OBSERVES, not only its name and its count.** `declaredObs` gains `run`, `pkg`, `bin`, `tags`, `skip` and `cond`; `observedIndex` (G0.10's scanner, shared) now parses every argument that decides what a line observes instead of `--label` and `--want` alone. Four rules beyond the exact comparison: **no two index lines may select the same tests** (independent of the declaration on purpose — it survives an honest-looking repoint that IS recorded); a **`--bin` line's binary must be compiled from the package it is declared about** (tripwire #1 is the only such line, and its `obs` call carries no `--pkg` at all); a line's **teeth must live in the unit its `--pkg` names** (G0.8 resolves names tree-wide); and a **conditional call must be declared conditional** — one line of nineteen is, the seal's sanctioned capability probe. Mutants `g11-repoint-a-tripwire-run`, `g11-repoint-to-another-package`, `g11-undeclared-skip-policy`, `g11-wrap-an-obs-in-a-conditional`, `g11-teeth-from-another-unit`, `g11-compile-the-seal-binary-elsewhere`. **G0.10 is otherwise unchanged**: its rules, its controls and its three mutants are untouched; the edit to its file is the shared struct, the declaration's new fields, and positional literals converted to keyed. | `OPEN-FINDINGS` **24TRIP-P10**. 24TRIP-P6 made the index and the execution one list; 24TRIP-P7 made membership a declaration. Both moved up the same axis — *how many observations are there* — and neither touched *what each observation is of*: `observedIndex`'s parser `switch` had exactly two arms and discarded `--run`, `--pkg`, `--tags`, `--skip` and `--bin`. **MEASURED at `dbc5c77`, ONE token changed in the justfile and nothing else touched**: `--run 'TestG22g_RecordRefusesRawDML'` → `'TestG22a_RecordIsAppendOnly'` on §3 #4's EFFECT line gave `just tripwire` exit 0 green, `gates/D0` **ok** with G0.6–G0.10 all green, two index lines selecting one test, and — with the build tag and the certified store mutation attached — a raw UPDATE against the record SUCCEEDING while `just gates`, `just mutants` and `--apply-all` were unchanged from baseline. The same repoint was measured **across packages** on §3 #3, where the surviving line named teeth living in a different unit from its `--pkg`. **Why G0.10's mutants could not reach it:** every one of them perturbs a field the declaration DECLARES — the model was *"the index loses an entry"* and this defect is *"an entry keeps its name and changes its meaning"*. **One line of nineteen was covered by ACCIDENT** and is named in the gate so it is not mistaken for the mechanism: repointing `no-unauthenticated-file-read` reds D0 only because `g10-delete-a-tripwire-line.sh` anchors on that line's `--run` value and ROTS, reporting FAILED TO APPLY — which is why G0.11's certifying mutants repoint other lines. **The bound is deliberate and identical to 24TRIP-P7's:** repointing a tripwire stays possible, as an edit to a FROZEN gate recorded in this table. |
| 2026-07-29 | **G0.7 REOPENED (3) — the failure accumulator between the observations and the verdict.** `detProblems`: the recipe initialises `det` exactly once, before the first observation, and sets it exactly once, inside the `obs` wrapper. Scanned over the WHOLE recipe, not the executed block — the verdict sits below the parked heading, which is where a reset would be least conspicuous. Six controls of its own, the legitimate shape among them. New mutant `g07-reset-det-before-the-verdict`. | Builder finding **F-fd-5 §4.3** (`REPORT-frontier-dry-eb9a411.md`), measured in a clone at `eb9a411`: ONE added line — `det=0` immediately above the verdict — and the target printed `record-append-only (EFFECT) … RED (0 ran, 0 skipped, 1 declared)` and `TRIPWIRE: deterministic subset GREEN` about the same round, exit 0. G0.7 had a rule for the wrapper swallowing a verdict and a rule for the verdict existing, and none for what happens to the accumulator between them — `docs/04` A04's own shape, a control that runs and cannot fail, one scope up from where A04 looks. The builder offered three shapes and left the choice to the reviewer; two are taken (this row and G0.11's `cond` field). **The third — execute `just tripwire` inside the gate and reconcile the printed round against `declaredIndex` — is DECLINED, with the reason and with what it leaves open, in `REVIEW-24TRIP-P10.md` §6.** |
| 2026-07-29 | **G0.10 `declaredIndex` RE-DECLARED — §3 #1 is re-pointed from the EPHEMERAL twins onto the family the linker keeps, and the index gains two lines.** `seal-fails-closed (§3 #1)` becomes `seal-fails-closed EPHEMERAL twins (NOT the shipped family)` and **loses `sec3: 1`** (it keeps its place in the index — a real observation of a real mechanism, and "not §3" is not "deletable in silence"). Two new entries carry §3 #1: `seal-persistent-custody-decision (§3 #1): LoadOrCreatePersistentKey, DeletePersistentKey` (`want: 1`, `TestG_L23j_`) and `seal-persistent-fails-closed (§3 #1): SealDEKPersistent, UnsealDEKPersistent` (`want: 3`, `TestG_L23m_`). Neither is `cond`, neither carries `--skip`. **G0.6/G0.7/G0.8/G0.10/G0.11 all green against the resulting recipe, measured in a clone; `just tripwire` exit 0 printing `green (3/3 EXECUTED this round)` for the new line.** | `OPEN-FINDINGS` **24SEAL-P4**, and it resolves the builder's `H-seal-label-overclaims` — which was right, and which it raised rather than quietly relabelling, because only the reviewer may re-declare. The old line asserted `docs/00` §3's core property over `TestG_L23{a,b,c,d}`, which exercise the ephemeral twins `go tool nm` shows are dead-code-eliminated from `cmd/scd`. The builder's proposed end-state was to move §3 #1 into `parkedSection3` beside `sandbox-denies-network`, on the premise that it has no deterministic carrier. **That premise is now false**: the two fail-closed refusals of the SHIPPING family execute on any unbundled host in 0.01 s (`G-L23m`), so §3 #1 is re-pointed rather than parked. What remains genuinely unobservable — the POSITIVE round-trip and `LoadOrCreatePersistentKey`'s post-create check — is declared NARROWLY on its own line, never the family wholesale. |
| 2026-07-29 | **G0.10 `declaredIndex` — a twentieth line DECLARED FIRST, for a justfile line that does not exist yet.** `seal-persistent-loader-fails-closed (§3 #1): LoadOrCreatePersistentKey REOPEN branch`, `want: 2`, `run: TestG_L23n_`, `pkg: ./gates/L2.3/`, `sec3: 1`, not conditional, no `--skip`. **G0.10 is RED until the builder writes the recipe line**, and the three `g10-*` mutants read INCONCLUSIVE while it is (24RUN-P1's baseline rule working, as last round). No gate rule changed — this is a declaration, not an edit to a mechanism. | `OPEN-FINDINGS` **24SEAL-P5**. The declaration has to land first because the builder may not add an `obs` line the reviewer has not declared (G0.10 `smuggled-in`), so a fix would otherwise have nowhere to be observed. The two existing persistent lines observe the family's REFUSALS and neither touches the LOADER, which is where the finding lives: the branch taken on every restart of a provisioned mission had no residency check at all. `sec3: 1` because a software wrapping key is exportable, so the crypto-shred sentence — not something weaker — is what fails. |
| 2026-07-29 | **G0.10 `declaredIndex` — a twenty-first line DECLARED FIRST, for a justfile line that does not exist yet.** `zeroize-reports-only-what-it-observed (§3 #1): Shell.Zeroize ∘ shred`, `want: 1`, `run: TestGOpE_`, `pkg: ./gates/operator/`, `sec3: 1`, not conditional, no `--skip`. **G0.10 is RED until the builder writes the recipe line**, and the three `g10-*` mutants read INCONCLUSIVE while it is (24RUN-P1's baseline rule working, exactly as last round). No gate rule changed — this is a declaration. | `OPEN-FINDINGS` **24ZERO-P2** (HIGH, prover pass 34). The prover planted a `panic()` as the first statement of `cmd/scd/provision.go`'s `keyShred` and the full suite's verdict set came back **byte-identical across 38 gate dirs**: the crypto-shred composition is executed by nothing at all, while `/v1/operator/zeroize` answers `{"zeroized":true}` unconditionally. `gates/operator-runtime` claims to observe it and boots **without `-se-custody`**, where the closure is nil — it passed green with the panic planted. `G-OP-e` is the one link of `keyShred ∘ shredEffect ∘ Shell.Zeroize ∘ handler` that a deterministic gate on an unbundled host can reach, and `sec3: 1` because an operator told at the confirm boundary that a surviving key is destroyed is `docs/00` §3's crypto-shred sentence made false where it matters most. |
