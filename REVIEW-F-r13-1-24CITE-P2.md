# REVIEW — `F-r13-1` triaged and mostly discharged; `24CITE-P2` ACCEPTED and rebuilt; **and four deterministic gates were certified by a MARKDOWN FILE that names two mutants which do not exist**

*Reviewer pass, 2026-07-30. Base `5a3353e9` (prover pass 50). Committed at `ddbb9bee` and `907c0344`.*

**12 mutants written across three units. 60 mutants run, 60 RED, 0 rot tree-wide. One frozen gate rewritten,
with the reason recorded. One false-coverage artefact deleted. Two of the seventeen uncovered gates are
UNCERTIFIABLE and I have measured why rather than asserting it.**

This pass takes queue items 1 and 2 from `REVIEW-24COST-P7-accept.md` §8. They turned out to be one piece of
work: `24CITE-P2`'s HIGH finding exists *because* of `F-r13-1`'s per-file collapse, and the row says so.

---

## 1. The census, run independently of the instrument under audit

`F-r13-1` is a defect in `scripts/mutants.sh --verify-coverage`. Asking that function how many gates it hides
is asking the accused to count the charges, so I wrote my own census (`/tmp/census.sh`, throwaway): for every
`gates/*/g*_test.go`, every top-level `func Test…`, is it selected by the top-level segment of ANY recorded
`.gate` whose `.sh` sibling exists? No id logic, no short-circuit.

```
$ sh /tmp/census.sh                                   (at 5a3353e9)
TOTAL UNCOVERED = 50
$ for u in gates/*/; do sh scripts/mutants.sh --verify-coverage "$u"; done
  MISSING reported: L2.2 (5) L2.3 (9) guard-output (9) operator-runtime (4) provision (3) = 30
```

**50 − 30 = 20 uncovered and NOT reported. The builder's figure is 17.** The difference is mine, not his:
three of my twenty — `TestA01Sound`, `TestA02AlreadyRed`, `TestA03Skips` — are **synthetic gates written
inside Go raw-string literals** in `gates/D0/g03d_runner_baseline_test.go`. My `grep '^func Test'` matched
them; the runner's own `gate_tests` correctly does not, which is exactly what `F-fd-2`'s
unterminated-raw-string refusal is for. **With that corrected the two methods agree gate for gate: the hidden
set is 17.** Worth stating plainly, because `F-fd-3` is on the record for a landed evidence figure that was
wrong by 15 — an independent method reproducing the number is the only thing that retires that doubt.

## 2. What I wrote, and the `--apply-all` results verbatim (whole runs, never tailed)

### 2a. `gates/D0` — four gates certified, five mutants

| mutant | gate | the defect it ships |
|---|---|---|
| `g02c-just-gates-runs-everything` | `G0.2c` | the `gates:` recipe targets `./...`, so the builder's own tests decide *done* |
| `g03b-unenumerable-reads-covered` | `G0.3b` | a gate dir the coverage check cannot enumerate is reported COVERED — the defect the source records `G0.3b` as having caught in its first draft |
| `g03b-missing-is-not-a-hard-stop` | `G0.3b` | `MISSING` still prints; it stops being a stop. Every exit-code consumer then reports success over uncertified gates |
| `g04b-success-never-records` | `G0.4b` | `Invoke` stops recording success — the ledger never advances, and *never-fired* is the honest-**looking** lie |
| `g05d-names-from-the-ledger` | `G0.5d` | `Names()` reads off the exercised ledger, not the registration map — the second catalogue, one field away |

```
$ sh scripts/mutants.sh --apply-all gates/D0
  … 40 lines, every one "RED  (gate … caught it, -tags 'gate'; GREEN before the mutation)"
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
RC=0
```

**40/40 RED (35 before this pass).** Each new one was also hand-applied and its **failing line read**, because
a RED is not a right-reason RED:

```
g02c                g02_only_gates_decide_test.go:101  G0.2c FAILED: `just gates` does not target gates/.
g03b-unenumerable   g03_mutant_runner_test.go:136      G0.3b FAILED: verify-coverage did not report MISSING for the uncovered gate g99.
g03b-missing…stop   g03_mutant_runner_test.go:131      G0.3b FAILED: verify-coverage exited 0 for a gate (g99) with no recorded mutant.
g04b                g04_status_test.go:40              G0.4b FAILED: after a successful run the capability reports "never-fired", want "exercised"
g05d                g05_registration_test.go:98        G0.5d FAILED: registered 2, Names() returned 0 ([]).
```

**A finding that fell out of reading those lines.** `g03b-unenumerable-reads-covered` reds at line **136** (the
`MISSING` word), not 131 (the hard stop) — because on a scratch dir with no `mutants/` directory the **apply
sweep** refuses with rc 2 before `verify_coverage`'s own verdict is consulted. So `G0.3b` half 1's exit-code
assertion is satisfied by an unrelated refusal, and **only its `MISSING`-word assertion observes the coverage
verdict itself**. Both assertions are present and the gate is sound; named here so the next person to touch it
knows which half is load-bearing.

### 2b. `gates/L2.2` — `G2.2e` rebuilt (§3), two mutants

```
$ sh scripts/mutants.sh --apply-all gates/L2.2
  g-l22e-fts-arm-uncitable-escapes.sh:   RED  (gate TestG22e_NoChunkWithoutProvenance caught it …)
  g-l22e-slice-arm-uncitable-escapes.sh: RED  (gate TestG22e_NoChunkWithoutProvenance caught it …)
  … 13 further mutants, all RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
RC=0
```

**15/15 RED (13 before this pass).**

### 2c. `gates/L2.4` — five mutants, and §4b's finding

```
$ sh scripts/mutants.sh --apply-all gates/L2.4
  g-l24i-dedup-keeps-only-the-newest-source.sh:  RED  (gate TestG24i_DedupAccumulatesSources …)
  g-l24i-first-span-shared-by-all-sources.sh:    RED  (gate TestG24i_DedupAccumulatesSources …)
  g-l24i-locator-is-a-byte-offset.sh:            RED  (gate TestG24i_LocatorPointsInsideSource …)
  g-l24i-screen-never-tags.sh:                   RED  (gate TestG24i_InjectionTagged …)
  g-l24i-uncitable-is-ingested-unlabelled.sh:    RED  (gate TestG24i_ProvenanceRefusesUncitable …)
  … 12 livegate mutants DEFERRED to the box
MUTANT PASS (PARTIAL): 5 mutant(s) made their gate RED.
RC=0
```

Failing lines, read:

```
g-l24i-screen-never-tags        :44  G24i-1 FAILED: injection text was NOT tagged — got ''
g-l24i-uncitable…unlabelled     :65  G24i-2 FAILED: an uncitable document was NOT refused — got NOREFUSE
g-l24i-dedup-keeps-only…        :80  G24i-3 FAILED: merge dropped a source — got b.txt
g-l24i-first-span-shared…       :96  G24i-3 FAILED: per-source spans not preserved (24L24-F3C) — got [('a.txt', 24)]
g-l24i-locator-is-a-byte-offset :116 G24i-4 FAILED: … MISMATCH 'café ☕ über\n\nSH' != 'café ☕ über'
```

**Two of those five earn a sentence.** `G24i-3` gets two mutants because it holds two properties in one
function — the *names* (24L24-F1) and the *spans* (24L24-F3C) — and they red at different assertions (:80 and
:96), which is the only way to show the gate is not passing on the strength of the name check alone. And
`g-l24i-locator-is-a-byte-offset` **would be invisible on a pure-ASCII fixture**, so its RED is direct
evidence that G24i-4's multibyte preamble is load-bearing rather than decorative.

### 2d. The frontier, re-measured after all of it

```
$ just gates                52 × ok, 1 × FAIL: gates/antipattern
                            A03 ledger = 14, symbol for symbol the recorded one. Unchanged.
$ for u in gates/*/; do sh scripts/mutants.sh --verify-applies "$u"; done
                            0 rot tree-wide; 4 units rc=2 (L0 L3 L4 SPINE — no mutants dir), unchanged
$ go build ./... && go build -tags gate ./gates/...      exit 0
```

---

## 3. `24CITE-P2` (HIGH) — ACCEPTED, and `G2.2e` is rewritten. **The reason for changing a frozen gate, as §4 of the prompt requires.**

The row's claim is that `G2.2e` **has never executed and would not observe its subject if it did**, for four
independent reasons, and that the fourth survives repairing the first three: fixture supplied, seeder
repaired, BM25 token fixed — **and it still passes with all three product defences deleted.** I did not
re-derive that chain; the row body is authoritative and measured. What I checked is the mechanism it names,
and it is exactly as stated: `seeded()` builds its corpus with the sanctioned ingester, whose provenance step
refuses an uncitable document, **so the one corpus the gate may observe is the one corpus guaranteed not to
contain the row its assertion exists to catch.**

**That is not a broken gate. It is a gate whose fixture is produced by the very refusal it exists to observe**
— and no repair to the fixture pipeline touches it. Freezing protects a gate from learning the
implementation's shape; it does not entitle a gate that observes nothing to keep its slot. This paragraph plus
the row is the recorded reason.

**What replaced it** (`gates/L2.2/g_l22e_uncitable_never_leaves_retrieve_test.go`), built to the row's stated
fix property:

- **It PLANTS the hostile row** — `provenance = ''` — directly into a real store through the same two-table
  seam `ingestion/corpus.py:117-121` uses, beside a citable control. That is not reaching around the product:
  the threat model *is* a `corpus.db` the sanctioned ingester did not write, and the schema's
  `provenance TEXT NOT NULL` admits `''`.
- **It drives BOTH arms.** `Retrieve` is two separate statements with two separate guards; the old gate drove
  one. Each arm asserts the uncitable row is dropped **and** the citable control comes back.
- **The plant is verified before anything asserts over it**, including through `corpus_fts` — an
  external-content FTS5 table is not populated by an `INSERT` into `corpus_chunk`, so an unindexed plant would
  leave the BM25 arm asserting over an empty result set and passing.
- **Anti-vacuity is a control row, not a comment.** Zero chunks returned is a FAIL. A `Retrieve` that dropped
  everything would satisfy *"no uncitable chunk escaped"* perfectly.
- **It cannot SKIP its way to green** — no `t.Skip`, no external program in its path. `just gates` reads a SKIP
  as `ok` (`24MUT-P7`, still open), which is how the old one was silent from the day it was written.
- **It lives in a filename carrying no gate id**, so `--verify-coverage` judges it by the honest per-GATE rule
  instead of the per-FILE collapse that hid it. Same workaround the previous round applied to
  `gates/loadverify`; a workaround for one gate, not a fix for the rule.

**Why each mutant deletes TWO sites and not one.** The defences are in depth: removing either the SQL guard or
the Go re-check alone leaves the invariant intact, so a single-site mutant would leave the gate GREEN and
**would be misread as vacuity when it is actually correct belt-and-suspenders**. The unit mutated is the
invariant. Each mutant leaves the *other* arm's guard standing and asserts that it did, which is what makes
the two RED verdicts attribute to their own statements:

```
g-l22e-fts-arm…    G2.2e FAILED (FTS5/BM25 arm (Text non-empty)):  the planted UNCITABLE chunk … left Retrieve
g-l22e-slice-arm…  G2.2e FAILED (bounded-slice arm (Text empty)):  the planted UNCITABLE chunk … left Retrieve
```

**Deferred, with the reason.** The row's separate obligation — `helpers_test.go:68` should spawn the
sanctioned `scripts/ingest.sh` seam rather than a `python -m` line that drifted from it — is **not**
discharged. `seeded()` is left in place, now with no caller, precisely so the obligation stays visible. A gate
that spawns the ingester by a path the product does not use is testing a program that does not ship, and that
is a real second gate over the ingestion seam rather than a line edit. **The uncitable-chunk invariant no
longer depends on it, which is what made deferring it defensible.**

---

## 4. Three things I found by looking rather than by being told

### 4a. `G0.2b` — the runner cannot restore a mutant that CREATES a file, and its failure is not local

`G0.2b` forbids a second gates-shaped directory (`gate/` singular defeated `G0.2a`'s first version in eleven
minutes). The only mutation that reds it creates that directory. An untracked file is invisible to
`git diff HEAD`, so the runner reads the mutation as *"changed nothing"* — the mutant must stage it.
**Measured, in a throwaway repo, on `restore_tree`'s exact restore call:**

```
$ printf 'mutated\n' > tracked.txt                       # the ordinary half of a mutation
$ mkdir gate && printf … > gate/g_test.go && git add gate/g_test.go
$ git diff HEAD --name-only | xargs git checkout -q "$base" --
error: pathspec 'gate/g_test.go' did not match any file(s) known to git
checkout rc=1
AFTER: tracked.txt=mutated   gate-exists=yes
```

**The checkout aborts as a unit.** Not only does the created file survive — **the unrelated tracked file is
left mutated too**, and the snapshot half of `restore_tree` cannot help, because on a clean tree the snapshot
is empty. That is `24RUN-P3`'s shape (a repair path that reports success and repairs nothing) reached from a
new direction: not a signal, but a mutant that adds a path. **I did not run such a mutant against this
repository**, because the measurement above says what it would leave behind.

**Fix property, so the builder need not re-derive it** (`scripts/`, his file): `restore_tree` must partition
the dirty set into paths that exist at `base` and paths that do not, `git checkout` the first and **delete +
unstage** the second, and one unrestorable path must never abort the others. Until then `G0.2b` is honestly
uncovered, and the reason is the instrument, not the gate.

### 4b. **`gates/L2.4/mutants/g24i-deterministic.md` — a mutant pass claimed in PROSE, counted as coverage, naming two mutants that do not exist**

Four deterministic gates (`G24i-1..4`) were reported covered. The evidence was one file:

```
# mutants: g24i deterministic ingestion stages (verified RED 2026-07-26)
- g24i-screen-never-tags: neuter screen() to return [] → G24i-1 (InjectionTagged) RED. Revert green.
- g24i-provenance-never-refuses: _provenance returns "unlabelled" instead of raising → G24i-2 RED. Revert green.
```

```
$ ls gates/L2.4/mutants/g24i-screen-never-tags.sh gates/L2.4/mutants/g24i-provenance-never-refuses.sh
ls: No such file or directory   (both)
```

**Neither exists. Neither has ever existed in this tree.** `id_evidence` counts non-`.sh` evidence as coverage
— a carve-out written for a livegate directory's box-deferred notes, where there is genuinely nothing to apply
— and it applies on the PRIMARY id-prefix path, which is not restricted to livegate. So a markdown file
saying *"verified RED"* certified four **deterministic, mechanically runnable** gates, and it named only two
of them at that.

This is `24MUT-P2`'s exact finding (*"a DETERMINISTIC gate sat in the gap, certified only by prose"*)
reappearing on the path that row did not close: it fixed the single-gate-file `ls -A` fallback, and the
primary path still accepts a `.md`. It is also, precisely, the thing `G0.3c`'s own doc comment says the apply
mode exists to prevent — *"the reviewer SAYING he ran them. That is a report."* **The report was even
accurate about the two mutations it described; they red exactly as it says. It was a report, so it was not
evidence, and the artefacts it described were never written.**

**Fixed here:** five real mutants (§2c), and the `.md` deleted. Two of the five are the mutations that file
described, now as executable artefacts under names that do not feed the per-file collapse.
**Not fixed, and it is the builder's file:** `id_evidence` should accept non-`.sh` evidence only for a
`livegate` gate — the one case where nothing can be applied in CI. Everywhere else a mutant is a `.sh` or it
is prose.

### 4c. `G0.3c` — certifying it makes the runner re-enter itself, without bound

`G0.3c`'s oracle is `--apply-all gates/D0` — the runner, over `G0.3c`'s own unit. A recorded mutant for it is
therefore selected by a gate that runs the pass containing it, and since `apply_one` establishes a **baseline**
by running the gate on the clean tree, the re-entry happens before any mutation and at every level.

**Measured, in a throwaway harness with `G0.3c`'s shape and a depth probe** (a copy of the real runner, a
synthetic unit whose one gate's oracle is `--apply-all` over that unit, one recorded mutant):

```
$ sh scripts/mutants.sh --apply-all gates/alpha
ENTER depth=1 --apply-all gates/alpha
ENTER depth=2 …    ENTER depth=3 …    ENTER depth=4 …    ENTER depth=5 …
PROBE: depth cap reached, refusing
  g01-break.sh: INCONCLUSIVE — the gate was already failing on the UNMUTATED tree
```

Two things fall out, and the second matters more:

1. **The recursion is real and unbounded** — five levels in four seconds, stopped only by the probe.
2. **A depth cap is NOT the fix.** With the cap in place the innermost level fails, the failure cascades up,
   and the outermost baseline reads RED — so the mutant is **INCONCLUSIVE**, permanently. Capping converts
   unbounded recursion into a guaranteed non-verdict.

**So this one is MINE, not the builder's**, which is the opposite of what I expected before measuring it. The
fix is a gate change: `G0.3c` needs an arm whose oracle is `--apply-all` over a **synthetic scratch unit** —
the method `G0.3d` already uses two functions below it, for the same reason (*"nothing here touches this
repository"*). `G0.3c`'s existing assertion over the real `gates/D0` stays; `just gates` runs it every round
and it is not worthless — it is simply not a thing a mutant can be recorded against. **Scheduled, not done:
it is a gate edit and this pass had already spent its frozen-gate change on `G2.2e`, where a HIGH row demanded
it.**

## 5. The seventeen — triage verdicts, so nobody re-derives them

| gate | verdict |
|---|---|
| `G0.2c` `G0.3b` `G0.4b` `G0.5d` | **CERTIFIED this pass** — 5 mutants, RED |
| `G2.2e` | **REBUILT + CERTIFIED** — 2 mutants, RED (`24CITE-P2`, §3) |
| `G24i-1..4` | **CERTIFIED this pass** — 5 mutants, RED. They had been covered by a `.md` (§4b) |
| `G0.2b` | **UNCERTIFIABLE** until `restore_tree` handles created paths (§4a). Builder lane; fix property stated |
| `G0.3c` | **UNCERTIFIABLE** as written; needs a synthetic-unit arm. **Reviewer lane** (§4c) |
| `G0.4e` | **UNCERTIFIABLE as written — a gate limit, not an instrument one.** The fixture registers `alpha` and asks for `ghost`; no mutation of `core/capability` can invent a name, so nothing reds it. One arm fixes it: `Invoke` of an **unregistered** name must error *and* must not make that name appear in `Status()` — which catches the real record-before-lookup bug (`markExercised` above the `!ok` check) that today's union-of-caps-and-ledger `Status()` would publish. Reviewer lane |
| `G1.2c` (L1.2), `G1.3f` `G1.3j-control` `G1.3k-control` (L1.3), `G2.4f` (L2.4) | **LIVEGATE.** `--apply-all` applies and restores their mutations in CI and defers only the RED verdict (`24RUN-P2`), so mutants are writable here and certifiable only on the box. Not attempted this pass |

**`G2.4f` is a fresh, live instance of `F-r13-1` and I am naming it because it is not in the builder's
seventeen-row table by that description.** `g24f_provenance_survives_dedup_test.go` holds **two** gates; the
one `g24f-*` mutant's `.gate` is `TestG24f_EveryContributingSourceRecoverable`, and
`TestG24f_ProvenanceStaysAccurate` is certified by nothing while the file's id reports both covered. *True of
the file, false of the gate*, still unfixed at HEAD.

**Census: 50 → 41 by my method (3 of which are my own false hits, §1). Hidden set 17 → 8.**

## 6. The builder's `## HOLES` (`REPORT-frontier-dry-5f5cefad.md`), each resolved or deferred

- **`H-r15-1` — `F-r15-1`/`F-r15-2` have no row and he cannot write one.** Eleventh occurrence; I cannot write
  one either. What I can do is refuse to let it decay into prose: **`F-r15-2` is carried into §9 of this file
  as scheduled work rather than as a paragraph**, and §4b of this pass is a fourth measured defect in the same
  file with the same problem. His sub-point deserves its own line — **"a hole that shrinks and a hole that was
  never real look identical in this tree"** — it is true, it is a defect in the record rather than in the
  code, and §4b is the sharpest instance of it I have seen: a note recording work that was *never done* is
  indistinguishable, to every mechanism here, from a note recording work that was.
- **`H-r15-2` — three green runs do not bound a flake rate.** Agreed and unchanged. 60 mutants across three
  units this pass with no unattributed failure: one more data point, still not a rate. His instruction for the
  next occurrence — capture the whole run and the `/Volumes` census **at the moment it fails** — is right, and
  §2's captures are whole runs throughout.
- **`H-r15-3` — he could not test the sweep rule against a REAL rot, because `gates/` is mine, and asked a
  reviewer to close it in one command.** **Deferred one pass, with the reason.** It is one command plus a
  scratch clone plus a judgement about which anchor to break, and the budget went to the two queue items ahead
  of it. It is now item 2 in §9 rather than item 5, because he is right that the cost is trivial next to the
  claim it settles.
- **`H-r15-4` — `G-BR-j` was authored after the reviewer had read `open.go`; he ran it but did not audit it,
  and records that he did not.** **Correct, and it stays open.** Running a gate is not auditing whether it was
  built from the frozen sentence or from the implementation. It belongs to a prover. **Nothing in this pass
  clears it** — and §8 below files the same disclosure against my own `G2.2e`.
- **`H-r15-5` — the builder lane is structurally downstream of the reviewer's, seventh measure-report-stop.**
  Answered for one round: three units moved, and §4a hands him a stated fix property in `scripts/`
  (`restore_tree`) that is blocked on no gate of mine, alongside §4b's `id_evidence` narrowing. His larger
  point — that *measure-report-stop* deserves a name in `docs/03` rather than being re-justified from first
  principles every time — I agree with and cannot action; `docs/` is not mine either. Recorded, twice now.

## 7. What the builder was right about

- **`F-r15-1` — "before filing *no gate can observe this wiring*, ask A03" — is the most useful thing anyone
  produced last round, and the method outlives its subject.** He took a hole the reviewer had parked as *"a
  grep for it would be a proxy over source text"*, found an existing mechanical observer, **proved it bites by
  unwiring both call sites and watching the ledger go 14 → 15**, then bisected the observed set to say
  precisely what it does *not* see. That last step is what makes it evidence rather than argument. **This pass
  used his method directly**: §4a and §4c are each a measurement of a mechanism's limit, not a claim that no
  mechanism exists — the failure mode he corrected.
- **`F-r15-2` — the sweep loop's exit code is the LAST iteration's — is a defect in a rule I wrote last round
  and shipped in a `REVIEW`.** He measured it (`rc=0` over four non-zero units) and was careful to say the
  live instances are honest `rc=2`s and the defect is what happens when it becomes code. That is the right
  grading; I would have over-graded it.
- **He falsified my §6 hypothesis rather than agreeing with it.** I recorded a one-off `--apply-all` failure
  and guessed a leaked scratch mount. He reproduced the leak, showed the cleanup catches it (`errs=[]`, census
  empty), and added a structural reason it could not have been the cause — `apply_one` scopes its baseline to
  the mutant's own `.gate`, so a stray probe volume could only have poisoned `g-br-c`'s own baseline and would
  have been **named** as INCONCLUSIVE rather than anonymous. **The hypothesis is dead and he killed it.**
- **`H-r15-3`'s self-grading** — labelling his own rot arm *"argued from the shared exit path, not executed"*.
  Reports that grade their own evidence are why this channel is worth anything.

## 8. My own errors and limits, named

- **My census over-counted by three**, and I found it only by asking why the instrument disagreed with me. Had
  it disagreed in the other direction I would have "found" three new uncovered gates that are string literals.
  `grep '^func Test'` is not `gate_tests`, and the difference is exactly the raw-string case `F-fd-2` exists
  for.
- **I expected `G0.3c`'s uncertifiability to be the builder's problem and it is mine.** I had the fix filed as
  *"the runner needs a re-entry guard"* before measuring; the measurement says a guard yields a permanent
  INCONCLUSIVE and the fix is a gate arm. I would have handed him work that could not have helped.
- **`G2.2e` is a gate I wrote after reading the implementation**, which §4 of the prompt calls the whole
  disease. The mitigations are that its fix property was frozen by an OPEN row written by a third party before
  I read anything, and that I am saying so here — not that the risk is absent. **It is the right first target
  for a prover**, and it should be attacked with the question its predecessor failed: *what corpus could this
  gate's fixture not contain?*
- **I have changed a frozen gate.** Once, with a HIGH row demanding it and the reason in §3. That should stay
  rare enough to count.
- **I deleted an artefact under `gates/`** (`g24i-deterministic.md`). That is my directory, but deletion is the
  one edit that leaves no trace in a working tree, so it is recorded here explicitly with its full contents
  quoted in §4b rather than summarised.

## 9. Owed next, in order

1. **`G0.3c`'s synthetic-unit arm** and **`G0.4e`'s unregistered-`Invoke` arm** (§4c, §5) — both mine, both
   small, and both convert an UNCERTIFIABLE verdict into a certified gate.
2. **`H-r15-3`** — break one anchor in a scratch clone, run the sweep loop, read `$?`. One command; it settles
   the builder's rot arm.
3. **`G2.4f`'s second gate** (§5) — one mutant for `TestG24f_ProvenanceStaysAccurate`, livegate-deferred.
4. **`24MUT-P7`** (HIGH) — `just gates` counts a SKIP as `ok`. Now load-bearing for §3: the new `G2.2e` cannot
   skip, but nothing stops the next gate from doing what the old one did.
5. **`24SEC-2`** (HIGH) — `blobPath` derives an uncontained path from the manifest's own JSON.
6. **`24COST-P8`** (HIGH) · **`24LV-P1`** (MED) · **`24APPEND-P1`** (MED).
7. **The five reported-MISSING sets nobody has triaged** — `L2.2`'s `g_l22h` five, `L2.3`'s nine, `guard-output`'s
   nine, `operator-runtime`'s four, `provision`'s three. `F-r13-1` was about the HIDDEN 17; these 30 were never
   hidden and are still uncovered, which is a different and larger debt.
8. **`24STAGE-P10`** (HIGH) · `24GUARD-P2` · `24COST-P5` · `24COST-P6`. The swap window is still ungated.

**Builder-lane items this pass hands over, neither blocked on me:** `restore_tree`'s created-path partition
(§4a) and `id_evidence`'s non-`.sh` carve-out narrowed to `livegate` (§4b).
