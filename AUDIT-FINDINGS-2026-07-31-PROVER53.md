# PROVER PASS 53 — `b495aacb` (2026-07-31)
## The coverage instrument REPORTS per gate and DECIDES per file

*Out-of-loop falsification pass. Base `a0b6c698` (prover pass 52). Range `a0b6c698..b495aacb`: the reviewer's
r17 acceptance (nine mutants, `640ae74f`/`26f09f51`/`9e9ad422`) and the builder's `24RUN-P8` prose fix
(`b495aacb`). **Zero production Go, again** — the only executable delta in the range is nine new mutant
scripts under `gates/D0/mutants/`; `scripts/mutants.sh`'s change is comment-only.*

*Work done in a disposable `/tmp/pv53` clone, verified clean at `b495aacb` and torn down. Live-tree execution
limited to `just tripwire` and read-only git.*

---

## 0. Why this pass did not re-run the round's own evidence

`REVIEW-r17-accept.md` is the most complete acceptance this loop has produced. It re-read every failing line
with `-v`, it confirmed the builder's `H-r17-1` and made it *bigger* by deleting the assertion and running the
whole unit, it found and recorded two errors in the reviewer's own gates (`G0.3e2`'s mutants red on the
`INCONCLUSIVE` guard; `G0.3g3`'s id-route arm is uncertifiable by construction), and it re-ran its numbers at
the publishing commit. Re-measuring 49 RED would have been theatre.

So this pass went at the one thing the round could not check: **the round's evidence is the runner's own
output, and the runner is the thing gates/D0 exists to gate.** The banked law is *run your own census, never
ask the instrument under audit*. I ran the census. It disagrees with the instrument.

---

## 1. `24MUT-P10` (HIGH) — eight gates have no mutant naming them and every one reads COVERED

### Where

`scripts/mutants.sh:480` (`id="$(basename "${gate}" | sed 's/_.*//')"`) × `:511`
(`if [ "${id}" != "g" ] && id_evidence … ; then continue`) × `:742-747` (`id_evidence`'s glob
`for ie_f in "${ie_dir}/${ie_id}"*`) × `:609-626` (the per-GATE route, the **only** route that asks whether a
mutant *names* the gate) × `REVIEW-r17-accept.md` §0/§1 (the DONE claim) and §2 `H-r17-3` (the deferral).

### The property claimed

`docs/03` §3, as the runner itself states it at `:632-634`: *"A gate with no recorded RED mutant is not done."*
And `REVIEW-r17-accept.md` §0, this round's headline:

> **`gates/D0` is DONE** by `docs/03` §3's definition — every gate has a recorded mutant that makes it red,
> and the pass has run. It is the first round in which the unit that owns the exam is fully covered by the exam.

### The effect measured

**MEASURED**, in the clone, on a committed tree:

```
sh scripts/mutants.sh --verify-coverage gates/D0    RC=0
                                                    all gates in gates/D0 have a recorded mutant that still applies
sh scripts/mutants.sh --verify-coverage gates/L2.4  RC=0
                                                    all gates in gates/L2.4 have a recorded mutant that still applies
```

Independent census of the ATTRIBUTION relation — for every `.gate` with a runnable `.sh` sibling, does its
top-level `-run` pattern match this gate's name? — over all 33 gate directories:

| unit | gate with NO mutant naming it | id | id-matching mutants that carry the file |
|---|---|---|---|
| `gates/D0` | `TestG02b_NoSecondGateDirectory` | `g02` | 2 |
| `gates/D0` | `TestG03c_RunnerAppliesMutantsAndAssertsRed` | `g03` | **14** |
| `gates/D0` | `TestG04e_UnregisteredIsAbsent` | `g04` | 5 |
| `gates/L1.2` | `TestG12c_HonestJobRuns` | `g12` | 10 |
| `gates/L1.3` | `TestG13f_MlxLabelledGenuineServes` | `g13e` | 1 |
| `gates/L1.3` | `TestG13j_control_DirectBootServesSentinel` | `g13j` | 1 |
| `gates/L1.3` | `TestG13k_control_ServeableLoadoutReportsUp` | `g13k` | 1 |
| `gates/L2.4` | `TestG24f_ProvenanceStaysAccurate` | `g24f` | 1 |

**Eight gates. None of them appears in any `MISSING` line, anywhere.** Two are explicitly `_control_` arms and
a reasonable person may rule that anti-vacuity controls do not owe a mutant — that is a judgement for the
reviewer, and I state it rather than inflate the count. The other six are ordinary gates.

**Census validated against the instrument where they agree:** for `gates/L2.3` my census names exactly the nine
gates the runner's own `MISSING` line names (`TestG_L23b/c/d/e/f/g/h/i/m`), no more and no fewer. A census that
reproduces the instrument where the instrument is honest, and diverges only where the id route short-circuits,
is a census and not a bug.

**Controlled for the known false positive.** `grep '^func Test'` matches Go raw-string literals (banked law,
`F-fd-2`, which is why the runner uses `gate_tests`). My census's three extra hits —
`TestA01Sound`/`TestA02AlreadyRed`/`TestA03Skips` — are the synthetic gate package
`g03d_runner_baseline_test.go` writes to disk at `:189`, not gates. Excluded by hand, not by trust.

### The mechanism

`:480` derives the id by truncating the filename at the **first** underscore. For
`g03_mutant_runner_test.go` that is `g03`. `:511` then calls `id_evidence`, whose glob `mutants/g03*` matches
**all fourteen** `g03*` mutants. Every one applies, so `id_evidence` returns 0 and `:511` **`continue`s** —
skipping the per-GATE route at `:609-626`, which is the only code in the file that asks
`printf '%s\n' "${t}" | grep -Eq "${p%%/*}"`, i.e. *does this mutant name this gate*.

So the file is certified by the family, and `TestG03c` is never examined by anything.

**The one-sentence defect: the instrument reports at test-function granularity and decides at file
granularity.** Its `MISSING` output names individual `TestG_L23*` functions, which is what makes the verdict
*look* per-gate; its id route resolves a whole file off a prefix glob. Nothing in the output distinguishes
"this gate has a mutant" from "some sibling in this file does".

### Why the gate and its mutant both missed it

`G0.3f`, `G0.3f2`, `G0.3g`, `G0.3g2`, `G0.3g3` — five of the seven gates authored **this round**, aimed at
exactly this function — all observe the question *does EVERY recorded mutant naming this gate still apply?*
They cover the ROT direction and the NO-OP direction on both routes. **Not one of them asks whether a gate with
NO naming mutant reaches `MISSING`.** The round asked "does every recorded mutant still apply" and never asked
"does every gate have one" — which is the half of `docs/03` §3 the sentence actually leads with.

### The falsified justification

`H-r17-3` was deferred, in the reviewer's words:

> That is `F-r13-1`'s per-file collapse and I am accepting it: **it errs toward MISSING**, which is a request to
> re-author a mutant somebody does have to re-author, and the opposite error hid a real rot for a whole round.

**Measured: the same mechanism errs in BOTH directions, and only one was considered.** It errs toward `MISSING`
for **rot** — one rot flags every gate in the file, fail-safe, exactly as claimed. It errs toward **COVERED**
for **absence** — a gate with no mutant at all is carried by any applying sibling in its file, fail-open, which
is the direction that ends a unit's round. The deferral is sound about rot and silent about absence, and it is
the absence direction that produced this round's DONE headline.

This is `24RUN-P5`'s shape one axis over: *a fact that cannot reach the line everyone reads is a fact nobody
reads*. There it was a rot; here it is an absence.

### Reachability / blast radius

The id route is taken by every gate file whose name carries an id (`id != "g"`). The bare-`g` directories — 21
of 33, per the function's own census — fall through to the per-GATE route and **report honestly**; that is why
`gates/L2.3` correctly lists nine. So the exposure is the multi-gate files inside the id-carrying dirs, and the
measured population is the eight above.

Three of the eight sit in units carrying `docs/00` §3 properties: `gates/L2.4`'s
`TestG24f_ProvenanceStaysAccurate` is on the *provenance classes never launder* path (tripwire #3);
`gates/L1.2`'s `TestG12c_HonestJobRuns` is the sandbox unit's honest-job control (tripwire #2); the three D0
rows are the exam's own fail-closed properties, `G0.3c` being *the runner applies mutants and asserts red* —
the gate `CONTRACT.md:123` credits with having caught two of the reviewer's own restore bugs.

**Consequence for the standing figure.** The tree-wide `33 MISSING` that this project's own instruction says to
diff between rounds **understates the uncovered set by eight** (or six, netting out the two control arms). The
number the loop reads as its coverage frontier is not the coverage frontier.

**Not introduced by r17.** By the reviewer's own recorded before-state (`--verify-coverage gates/D0`: 7 gates
MISSING, and the seven new gates are exactly `G0.3e/e2/f/f2/g/g2/g3`), these three D0 gates were already reading
covered at `a0b6c698`. What is new at this HEAD is the claim built on top of it — and that claim is now the
loop's evidence that the exam is self-covering.

### Shape of the fix — a property, not code

**Coverage must be decided at the granularity it is reported at.** A gate is covered when some recorded mutant
*names that gate* and still applies; a mutant naming a sibling in the same file is evidence about the sibling.
Concretely, the id route's role should be to select the CANDIDATE set, never to answer the question — the
per-GATE check at `:609-626` is already the right rule and should be the only rule, with `id_evidence`
narrowing what it iterates rather than short-circuiting it.

Anti-vacuity arm, and it is the arm this round did not write: **a synthetic unit with two gates in one file,
one mutant naming only the first, must report the second MISSING.** It must red on today's code. Its control:
give the second gate its own mutant and the unit reports covered.

Separately and smaller: whatever the reviewer decides about `_control_` arms owing mutants should be *declared*,
so that a control arm reads as deliberately exempt rather than as covered.

---

## 2. `24MUT-P11` (MED) — one `-run` pattern, two gates, and only one of them can go red

### Where

`scripts/mutants.sh:615` (`printf '%s\n' "${t}" | grep -Eq "${p%%/*}"` — an **unanchored ERE**, pattern as
regex, gate name as subject) × `gates/L2.3/mutants/g-l23p-present-key-reads-absent.gate` (whose whole content is
`TestG_L23p_`) × `gates/L2.3/g_l23p_key_presence_test.go:133,180` (two gates) × `services/seal/seal_darwin.go:411-424`.

### The property claimed

The per-GATE route is the route the id route falls through to, and `id_evidence`'s header calls it *"the only
rule that was ever specific enough"*. `apply_one` prints `RED (gate <pattern> caught it)` as certification.

### The effect measured

`gates/L2.3` is a bare-`g` directory, so the per-GATE route is its **only** route. The one `g-l23p` mutant
declares the bare family prefix `TestG_L23p_`, which matches both gates in the file. **MEASURED**, hand-applied
so the result could be read before the runner restored it:

```
BASELINE (clean tree)
  --- PASS: TestG_L23p_PresenceAndAbsenceAreDistinguished (0.06s)
  --- PASS: TestG_L23p_ANeverMintedTagIsAbsentWithoutError (0.00s)

UNDER gates/L2.3/mutants/g-l23p-present-key-reads-absent.sh
  --- FAIL: TestG_L23p_PresenceAndAbsenceAreDistinguished (0.05s)   g_l23p_key_presence_test.go:155
  --- PASS: TestG_L23p_ANeverMintedTagIsAbsentWithoutError (0.00s)  <-- GREEN under its only mutant

THE RUNNER'S OWN VERDICT
  g-l23p-present-key-reads-absent.sh: RED  (gate TestG_L23p_ caught it, -tags 'gate'; GREEN before the mutation)

THE COVERAGE VERDICT
  MISSING mutants for: TestG_L23b_… TestG_L23c_… TestG_L23d_… TestG_L23e_… TestG_L23f_…
                       TestG_L23g_… TestG_L23h_… TestG_L23i_… TestG_L23m_
  (zero occurrences of "L23p" in the whole run)
```

`TestG_L23p_ANeverMintedTagIsAbsentWithoutError` **stays green under the only mutant recorded for it** — which
is verbatim the runner's own definition of vacuous (`:1195`: *"GREEN … the gate is VACUOUS"*) — and is reported
covered. And it cannot be otherwise: the mutant flips `case 0:` (present) and its own three over-application
guards **assert that `case errSecItemNotFound:` is left standing**, which is precisely the arm the second gate
observes. The mutant is well-written; it is simply certifying one gate and being credited with two.

### Graded, not assumed — the gate is SOUND, merely uncertified

Having found an uncertified gate, I mutated its actual subject to find out which it is:

```
services/seal/seal_darwin.go   case errSecItemNotFound: return false, nil  ->  return true, nil
  --- FAIL: TestG_L23p_ANeverMintedTagIsAbsentWithoutError   g_l23p_key_presence_test.go:195
```

So the gate observes its property and would catch a regression. **This is a bookkeeping defect, not an
undefended property** — hence MED, not HIGH. Stated explicitly because the opposite grading was available and
would have been wrong.

### Why the gate and its mutant both missed it

The runner takes ONE verdict for the whole `-run` selection: `gate_rc` is the package's exit code, so a
selection containing one failing and one passing test is indistinguishable from a selection where all failed.
The exam's central discriminator — green-under-mutant means vacuous — is computed at **pattern** granularity
while the claim it supports is about a **gate**. The gate literally ran, passed, and was counted as caught.

### Reachability / blast radius

Census over all 33 gate dirs, every `.gate` with a runnable `.sh`: exactly **two** patterns match more than one
gate name. `gates/L2.3`'s `TestG_L23p_` is the one measured above. The other,
`gates/L1.3/mutants/g13c-refuse-all.gate`, is an explicit alternation
(`TestG13a_LiveAskReturnsGroundedAnswer|TestG13c_GenuineModelServes`) that deliberately names two gates — the
same exposure in principle, but its unit is `livegate` and **unreachable-by-prover**, so I did not grade it.
So: one live instance today, and a mechanism with nothing preventing the next one.

### Shape of the fix — a property, not code

**A mutant certifies the gates it makes red, not the gates its pattern selects.** Two ways to observe it, and
the reviewer should pick: either require a `.gate` pattern to resolve to exactly one gate (declared, checkable
statically, and it reds today on `g-l23p` and `g13c`), or have `apply_one` read the `-v` transcript it already
captures and certify only the tests that actually went from PASS to FAIL — it already parses `--- PASS:` and
`--- SKIP:` counts from that transcript for its skip logic, so the per-test outcome is in hand.

Anti-vacuity arm: a synthetic two-gate unit with one mutant that reds only the first must not report the second
covered; the control is a mutant that reds both.

---

## 3. What I could NOT break — recorded so the next pass does not re-run it blind

- **The nine r17 mutants are correctly attributed at the per-GATE route.** Every one declares a full test name
  matching exactly one gate. My multi-match census returns zero hits in `gates/D0`. The round's own mutants are
  not where the attribution defect lives.
- **The bare-`g` collapse (`F-vc-1`) is genuinely fixed.** The `id != "g"` guard at `:511` is present and does
  what it says: `gates/L2.3`'s twelve gate files all take the per-GATE route and nine gates are reported
  MISSING, honestly and by name.
- **`restore_tree`/`tree_sig` returned the tree correctly on every run I made.** `--apply` over a real
  `gates/L2.3` mutant left `git status --porcelain --untracked-files=no` empty; two hand-applied mutations to
  `services/seal/seal_darwin.go` restored byte-clean. r17's control is real, as pass 52 already found.
- **`24MUT-P11`'s gate is sound**, per §2's grading — I tried to escalate it to a vacuous gate and could not.
- **The §4b false-drift row did not recur**, and that is the previous pass's guard working — see §5.

## 4. Tripwires (§3)

`just tripwire` on the live tree: **deterministic subset GREEN**, every line printed its own observed count.

- **Seal fails closed** — the deterministic twin ran; the SE/LIVE twins **unreachable-by-prover**, as for this
  loop's entire automated history. `24TRIP-P8` remains live and visible in this run: the seal family line
  printed `UNREACHABLE-THIS-ROUND` with skips and exited 0 while its declared `--want` went unchecked.
- **Sandbox denies network** — `livegate`, **unreachable-by-prover**. Never genuinely proven by any automated
  pass. And this pass adds a second reason to care: `TestG12c_HonestJobRuns`, that unit's honest-job control, is
  one of the eight gates in `24MUT-P10`.
- **Provenance never launders** — the tier arm (`G13e`) is `livegate`, **unreachable-by-prover**. The
  deterministic provenance unit `gates/L2.4` is green, with `TestG24f_ProvenanceStaysAccurate` uncovered per
  `24MUT-P10`.
- **The record is append-only** — deterministic subset green.
- **No unauthenticated file read on the loopback API** — `gates/STORE` green; **`24SEC-2` still open and
  load-bearing**.

**The standing staleness finding stands**: tripwires 1 and 2 have never been genuinely proven by any automated
pass, and six of eight `24TRIP-P11` entries remain parked.

## 5. §4b — run, and it produced no new row

Owed this pass (last full run at pass 51), and §4b forbids running it from memory, so `docs/00-PRODUCT.md` was
re-read from the file first.

**Self-check first, per §4b's own rule: my working summary of the intent did NOT drift.** Air-gapped
single-box NATSEC appliance; the three verbs; provenance classes that never launder; crypto-shred under an
SE-held key with a passive capture-response; op-access lifts content refusals *and nothing else*; no terminal,
ever. All present in the file as I carried them. No self-drift row.

**Unit check: `gates/D0`'s justification reaches `docs/00` and I am not filing drift.** `scripts/mutants.sh` →
`docs/03` §3 → `docs/00` §3's *"The system reports its own truth … no hand-maintained status ledger"*, and the
2026-07-17 change-log row that explicitly makes the method v2's replacement. Two links, bottoming out in frozen
docs, nothing loop-introduced.

**The allocation question is already filed as `24PLAN-P1` and I am deliberately NOT re-filing it.** That row
also carries the previous pass's self-caught false drift row — *"the loop has stopped touching the product"* —
together with the instrument that refutes it: measure production-Go commits **per day**, never per audit window.
Using that instrument rather than my own window:

| day | commits touching production Go / total |
|---|---|
| 2026-07-26 | 10 / 28 |
| 2026-07-27 | 16 / 45 |
| 2026-07-28 | 7 / 90 |
| 2026-07-29 | 15 / 126 |
| 2026-07-30 | 18 / 130 |
| 2026-07-31 | **0 / 5** |

My window measure — 33 commits, zero production Go since `111fcac7` — would have read as escalation. Per day it
does not: 2026-07-31 has five commits so far and 0/5 is not distinguishable from the start of any of the five
preceding days, each of which ended productive. **`24PLAN-P1` stands exactly as filed; no escalation is
warranted by the evidence available today.** Recorded because a guard that silently prevents a false row leaves
no trace that it worked, and the next prover deserves to know it fired.

## 6. Probe classes run this pass

**NEW:**
- **Run an independent census of the ATTRIBUTION relation — which mutant names which gate — and diff it against
  the instrument's own `MISSING` set.** Agreement validates the census; divergence is the finding. This is the
  generalisation of *run your own census, never ask the instrument under audit* from counting to relating.
- **Ask whether an instrument's REPORTING granularity matches its DECIDING granularity.** Per-function output
  over a per-file decision is invisible precisely because the output looks right.
- **Read a deferral's stated justification as a DIRECTIONAL claim and test the other direction.** *"It errs
  toward MISSING"* is true for rot and false for absence; a deferral is only as good as the directions its
  author enumerated.
- **Grade an uncertified gate by mutating its subject directly** — sound-but-uncertified vs vacuous — so the
  row's severity is measured rather than assumed. (Here it demoted my own finding from HIGH to MED.)
- **Read a mutant's own over-application guards as a map of what it CANNOT certify.** `g-l23p`'s three guards
  assert the arm the second gate observes is untouched, which predicted the green before I ran it.

**REPEATED:** raw-string false-positive control on any `^func Test` census (`F-fd-2`) · hand-apply the mutation
and read the failing line with `-v`, never trust the runner's one-line verdict · committed-tree discipline
before any exam run · disposable clone, torn down · `just tripwire` execution · the round's own headline
sentence read as a claim to falsify.

**NOT RUN, named so the bound is visible:**
- The other six `24MUT-P10` gates were **not** graded for vacuity — only counted. Any of them could be sound
  (like `24MUT-P11`'s) or vacuous; nobody has looked.
- `24SCRATCH-P1`'s cross-uid read — **TWELFTH** consecutive pass. A missing capability, not a to-do.
- The LIVE seal/SE twins, the sandbox arm, `G13e`'s tier arm, six of eight `24TRIP-P11` entries, the true-OOM
  regime, `gates/D0` under `--apply-live`.
- The four pass-49, two pass-50 and three pass-52 rows, **deliberately**: production Go is byte-identical since
  `111fcac7`, so each stands as filed.
- A tree-wide `just gates` / `just mutants`. The reviewer ran both at `26f09f51` (52 ok / 1 FAIL, A03 at 14;
  33 MISSING, 0 rot) and the only commit since is comment-only, so re-running would measure nothing new. Stated
  so the bound is visible rather than assumed.
- The `g13c-refuse-all` alternation (§2), `livegate`.

## 7. Process

Two rows appended to `OPEN-FINDINGS.md`, both `OPEN · REVIEWER lane` — routing only; `Status` is Dave's. No
`gates/` file, no product file and no existing row was touched. `24PLAN-P1` deliberately left unchanged. Clone
`/tmp/pv53` verified clean at `b495aacb` and removed.
