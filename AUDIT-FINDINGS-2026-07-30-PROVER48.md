# AUDIT FINDINGS — prover pass 48, HEAD `2c7cba23`

*Out-of-loop falsification pass, 2026-07-30. Frontier DRY: `git diff --name-only a2578858..HEAD` filtered of
`gates/` and root `*.md` is **empty** — no product code has landed since pass 47. So §1's usual subject does
not exist, and this pass went at the thing a dry frontier leaves exposed: **the gates the exam reports as
green.***

**Two HIGH rows, both measured by execution. One gate in this tree has never run, and would not observe its
subject if it did.** Everything below was executed in a throwaway `/tmp` clone of `2c7cba23` (removed;
`git status --short` on the live tree is byte-identical to its state at the start of the pass, six untracked
files, none of them mine). The tree-wide gate sweep was additionally run on the live tree, read-only, with
`gates/D0` excluded — D0 drives `scripts/mutants.sh` against the working tree and the prover does not put a
`temp-mutant` commit anywhere near live `HEAD`.

---

## 0. The move this pass

The builder's `F-r13-1` (round 13, `2c7cba23`) measured that `--verify-coverage` decides coverage **per FILE**,
so 17 gates are *"certified by nothing"*. That finding is a claim about **bookkeeping**. It stops one step
short of the question that decides whether it matters:

> Of the gates certified by nothing — **which are also VACUOUS?**

"Certified by no mutant" and "would not red if the product property were deleted" are different failures.
The first is an evidence defect. The second is a **property with no defence at all**. `F-r13-1` cannot tell
them apart, and neither can any run of `just gates`, because both look identical from inside the loop: green.

So I took the product-reaching members of the builder's 17 and, for each, **wrote the mutant the reviewer
didn't** — deleted the production property the gate claims to observe, and ran the gate.

Five of six are sound (§3, cleared). The sixth is `G2.2e`, and it is worse than uncertified.

---

## 1. `24CITE-P2` (HIGH) — mandatory provenance on the READ path has no working defence, four ways

**Where.** `services/knowledge/store.go:381-392` (the two SQL `provenance <> ''` guards, one per arm) ×
`:407-411` (the Go re-check, under the comment *"a chunk with no provenance never leaves Retrieve, full
stop"*) × `gates/L2.2/g22_stores_test.go:91-106` (`TestG22e_NoChunkWithoutProvenance`) ×
`gates/L2.2/helpers_test.go:57-74` (`seeded`).

**The property claimed.** `docs/00` §2: *"cited to the source … Never a fabricated source, never a silent
guess"*, and §2's standing rule *"Grounding and citation are structural, not a prompt instruction."*
`docs/01` §7: *"Mandatory provenance metadata (citation is a requirement, not a nicety)."* The gate's own
header states the stake exactly: *"An uncitable chunk reaching the model is how an answer gets a source it
cannot name."*

**The effect measured.** The product's three defences are real and load-bearing. I planted one uncitable row
(`provenance = ''`) and one citable control in a real store, and drove **both** of `Retrieve`'s arms:

```
ARM 1 — defences INTACT
  FTS arm (the arm G2.2e drives):          Retrieve returned 1 chunks, 0 of them UNCITABLE
  bounded-slice arm (G2.2e never drives it): Retrieve returned 1 chunks, 0 of them UNCITABLE   PASS

ARM 2 — all three defences deleted
  FTS arm (the arm G2.2e drives):          Retrieve returned 2 chunks, 1 of them UNCITABLE   LEAKED
  bounded-slice arm (G2.2e never drives it): Retrieve returned 2 chunks, 1 of them UNCITABLE   LEAKED
```

**And under that exact deletion, the exam says:**

```
$ go test -tags gate -count=1 -p 1 -v -run TestG22e ./gates/L2.2/
    g22_stores_test.go:92: G2.2e needs the corpus fixture at .../gates/L2.2/fixtures/corpus — reviewer to supply
    --- SKIP: TestG22e_NoChunkWithoutProvenance (0.00s)
$ go test -tags gate -count=1 -p 1 ./gates/L2.2/
    ok  	superconductor/gates/L2.2	0.359s
```

### The gate is silent for FOUR independent reasons, and I measured each by removing the one before it

**(a) The fixture has never existed.** `gates/L2.2/fixtures/` is absent at live `HEAD` and is not in
`git ls-files`. The gate has SKIPped since the day it was written. **A SKIP is `ok`** — see `24MUT-P7`.

**(b) With the fixture supplied, the seeder cannot run.** `helpers_test.go:68` invokes
`uv run python -m ingestion --source <fixture> --out <path>`. Measured:

```
/private/tmp/sc-p48/.venv/bin/python: No module named ingestion.__main__; 'ingestion' is a package
                                     and cannot be directly executed
```

`ingestion/` holds `__init__.py corpus.py embed.py ingest.py screen.py` and **no `__main__.py`**. The
sanctioned seam (`scripts/ingest.sh`, `cmd/scd/provision_ingest.go:22`) is a different module *and a different
argument form*: `usage: python3 -m ingestion.ingest <corpus_dir> <store_path>` — positional, not
`--source`/`--out`. **This invocation has never been runnable.** The `t.Skipf` at `:64-66` sits *upstream* of
it, so the gate's own liveness check hides its own breakage.

**(c) With the seeder repaired to the sanctioned form, the gate trips its own anti-vacuity floor.** The gate
queries the literal token `Text: "anything"` against FTS5/BM25. A fixture whose prose does not happen to
contain the word "anything" returns nothing:

```
    g22_stores_test.go:98: setup: the seeded corpus returned nothing — this gate cannot observe its effect
```

**(d) — the one that matters — with (a), (b) and (c) ALL repaired, the gate PASSES with all three defences
deleted.**

```
fixture supplied + seeder corrected to `python -m ingestion.ingest <dir> <path>` + fixture text matching the query

  defences INTACT              --- PASS: TestG22e_NoChunkWithoutProvenance (0.11s)   ok  0.323s
  all three defences DELETED   --- PASS: TestG22e_NoChunkWithoutProvenance (0.12s)   ok  0.324s
```

**`G2.2e` is vacuous by construction, not by breakage. Supplying the fixture would not fix it.** The reason is
structural and it is one of this project's own laws — *ask what corpus a validation COULD NOT contain*:
`seeded()` builds its corpus with **the sanctioned ingester**, and the sanctioned ingester's `_provenance`
(`ingestion/ingest.py:51-52`) **refuses an uncitable document**. So the one corpus the gate is allowed to
observe is the one corpus guaranteed not to contain the row its assertion exists to catch. **The gate's
fixture is produced by the very refusal that makes its subject impossible.**

### Why the gate and its mutant both missed it

No mutant selects `G2.2e` — this is `F-r13-1` in its most consequential instance. `g22_stores_test.go` carries
`id=g22`, the id short-circuit at `scripts/mutants.sh:435` fires, and the only recorded `g22` mutant targets a
*different* gate in the same file. `--verify-coverage gates/L2.2` reports the five bare-`g` gates MISSING and
**hides `TestG22e_NoChunkWithoutProvenance`**, in the same run, in the same directory. And `just gates` reads
the SKIP as `ok`, so the never-run gate is indistinguishable from a proven one.

Three layers of the exam each answer "fine" about a gate that has never executed a single assertion.

### Reachability and blast radius

The precondition is the same one `24GROUND-P1` and `24CITE-P1` already carry: **a `corpus.db` the sanctioned
ingester did not write.** The store's schema declares `provenance TEXT NOT NULL`, and `NOT NULL` admits `''` —
I inserted the row with an ordinary `INSERT`. Any writer that is not `ingestion.ingest` — a re-provision from a
foreign corpus, a partially-written store, a future non-Python ingest path, an operator-supplied `.db` — can
produce it. Downstream, an uncitable chunk reaching `AssembleAnswer` is precisely the failure `docs/00` §2
calls *"the worst failure this platform can have"*: a cited answer whose source cannot be named.

The defences themselves are **sound** (ARM 1 above). This row is about the exam, not the product — but the
product property is currently held up by nothing but the fact that nobody has changed those three lines.

### The shape of the fix — a property for the reviewer to gate, not code

The gate must **plant the row the sanctioned ingester cannot produce**, rather than ask a sanctioned corpus to
contain it: write a chunk with empty `provenance` directly into a real store, alongside a citable control, and
assert that `Retrieve` drops the first and returns the second — **on both arms**, `Text` non-empty (FTS/BM25)
and `Text` empty (the bounded slice). The two arms are separate SQL statements with separate guards and the
existing gate drives only one of them. Anti-vacuity is the control row: a gate that returns zero chunks must
fail, not pass. And the gate must not be able to SKIP its way to green — if the store cannot be built, that is
RED or a declared unreachable, never `ok`.

Independently, `helpers_test.go:68`'s invocation should be the sanctioned `scripts/ingest.sh` seam rather than
a hand-written `python -m` line that drifted from it — a gate that spawns the ingester by a path the product
does not use is testing a program that does not ship.

---

## 2. `24MUT-P7` (HIGH) — `just gates` counts a SKIP as `ok`; the project's own "A SKIP IS NOT A PASS" rule is not enforced at the target that decides green

**Where.** `justfile:37-38` (`gates:` → `go test -tags gate -count=1 -p 1 ./gates/...`) ×
`scripts/tripwire-observe.sh:28` (*"A SKIP IS NOT A PASS (docs/06 never-fired vs working). Default policy is
RED."*) × `:129`, `:155-166`, `:180-182` (`ran + skipped == want`, `UNREACHABLE-THIS-ROUND`) ×
`gates/D0/g07_tripwire_observation_test.go:82-142` (the SKIP policy table) ×
`gates/D0/g06_tripwire_honesty_test.go:293` (`Contains("--- PASS") && !Contains("--- SKIP")`) ×
`gates/D0/g03d_runner_baseline_test.go:84-89` (*"a gate whose selected tests all SKIPPED was not reported
UNREACHABLE"* / *"a SKIPPED gate was reported GREEN/VACUOUS or RED"*).

**The property claimed.** This project has an entire, careful, hard-won apparatus asserting that a skipped
test is not evidence. `24TRIP-P8`, `24TRIP-P9`, `G0.7` and `G0.3d` were each earned by a measured instance of
exactly this confusion. The doctrine is not ambiguous and it is not new.

**The effect measured.** That doctrine governs the **tripwire round** and the **mutant runner**. It does not
govern `just gates`, which is a bare `go test` — and in `go test`, a package whose every test skips prints
`ok`. Measured tree-wide on the **live** tree at `HEAD`, `-v`, `gates/D0` excluded:

```
$ go test -tags gate -count=1 -p 1 -v $(go list -tags gate ./gates/... | grep -v /gates/D0$)
  51 × ok, 1 × FAIL (gates/antipattern — the A03 ledger at 14, expected)
  3 × --- SKIP:
    live_only_test.go:23  gates/compute is LIVE …           BY DESIGN (a marker for the livegate split)
    live_only_test.go:24  gates/L2.4 is LIVE …              BY DESIGN (same)
    g22_stores_test.go:92 G2.2e needs the corpus fixture …  A GATE THAT HAS NEVER RUN
```

**`just gates` prints the identical verdict for "51 units proven" and "50 units proven, 1 never executed".**
There is no way to tell them apart from the target the whole loop treats as the green signal, and the loop has
not told them apart for as long as `G2.2e` has existed.

**Why the gate and its mutant both missed it.** The observation is one layer above any gate: `G0.7`/`G0.3d`
police the *observer* and the *runner*, and both are correct about their own subjects. Nothing in `gates/D0`
asks the question *"did the gates target itself run everything it counted?"* — the exam's own coverage
mechanism (`--verify-coverage`) counts `func Test` **declarations**, so a gate that always skips is fully
present to it. The one mechanism that would catch this, `tripwire-observe.sh`, is pointed only at the tripwire
selection.

**Reachability.** Certain — it is the state of the tree today. Blast radius is every future gate: any gate
that acquires a precondition it cannot meet degrades silently to `ok` and stays there. `G2.2e` sat that way
undetected across every pass in this engagement, including 47 prover passes.

**The shape of the fix.** `just gates` must distinguish *ran* from *skipped*. The machinery already exists and
is already trusted — `scripts/tripwire-observe.sh` counts both, and `--skip unreachable` is the declared-honest
escape hatch. Apply the same rule to the gates target: a top-level SKIP is a failure unless the gate carries a
**declared** unreachable reason (as the two `live_only_test.go` markers legitimately do). The reviewer should
gate the property *"a gate that did not execute cannot be counted as green,"* observed on the `gates` target
itself, not on the tripwire round.

---

## 3. Cleared — what I could NOT break

- **C1 — the other five product-reaching gates among the builder's 17 are each NON-VACUOUS.** Each was tested
  by deleting the production property it observes, in the shipped source, and running it:
  | gate | production property deleted | verdict |
  |---|---|---|
  | `TestG24i_ProvenanceRefusesUncitable` | the `raise IngestError` in `_provenance` (`ingest.py:51-52`) | **RED** — *"an uncitable document was NOT refused — got NOREFUSE"* |
  | `TestG24i_DedupAccumulatesSources` | the dedup arm of `_merge_provenance` (`:65-66`) | **RED** |
  | `TestG24i_LocatorPointsInsideSource` | `text.index(stripped, cursor)` → `cursor` (`:100`) | **RED** |
  | `TestG24i_InjectionTagged` | `hits = [...]` → `hits = []` in `screen()` (`screen.py:45`) | **RED** |
  | (`gates/L2.2` `Retrieve` defences) | all three at once | **product defence held** — see C3 |
  `F-r13-1` is an evidence defect for these four, not a hole. That narrows its blast radius and it is worth
  the reviewer knowing before it is triaged.
- **C2 — `core/artefact/read.go`'s entry-type refusal covers the whole extension, not just FIFOs.** I went
  looking for the recurring shape (*a check gated on what it FINDS, not on whether that is the whole
  extension*) in the round-12 bounded-read fix, expecting a `ModeNamedPipe`-only test that a unix socket or a
  character device would walk through. It is not there: `:106` is `!fi.Mode().IsRegular()`, and `:147-153`
  enumerates pipe/socket/chardev/device for the *message* only. `seal_db.go:490` and `:591` are the same
  shape. **No finding.**
- **C3 — `Retrieve`'s three mandatory-provenance defences WORK, on both arms.** The uncitable row I planted
  was dropped by the intact product every time. `24CITE-P2` is a finding about the exam, and I am recording
  the product half as cleared so it is not re-litigated.
- **C4 — all five `docs/06` §3 tripwires PROVEN BY EXECUTION at `HEAD`**, live tree, not parked:

  | tripwire | evidence |
  |---|---|
  | the seal fails closed | `gates/L2.3` **ok 26.243s** |
  | the sandbox denies network | `TestG12a`, `-tags 'gate livegate'` — **ok 0.397s** |
  | provenance never launders | `TestG13e`, `-tags 'gate livegate'` — **ok 2.086s** |
  | the record is append-only | `gates/L2.2` **ok 0.487s** |
  | no unauthenticated file read on loopback | `gates/STORE` **ok 0.436s** |

  **`24TRIP-P11` CONFIRMED STILL LIVE** — the two LIVE-parked entries I ran finished in under 2.1 s each on
  this host, so the park remains over-broad; six of eight still unexamined.
- **C5 — the clone/live SKIP differential is a clone artefact, and `24PROVER-P1` is re-confirmed by it.** The
  `/tmp` clone showed **13** SKIPs and `FAIL gates/L2.3`; the live tree shows **3** and `ok gates/L2.3
  26.243s`. The ten-gate delta is `OpenSealed unavailable` / `needs macOS hdiutil` — the clone cannot mount a
  RAM scratch or reach the keychain. This is exactly `24PROVER-P1`'s question (the prover's `/tmp` clone is
  not the box) and it now has a number attached: **the prover's clone is blind to ten gates the live tree
  runs.** Not a new row; evidence for the open one.

---

## 4. Probe classes run this pass

**NEW:**
- **Taking a coverage-bookkeeping finding and asking, gate by gate, whether the uncertified gate is also
  VACUOUS** — converting *"certified by nothing"* into *"and here is the deletion that survives it."* Five
  cleared, one hole. Neither the builder's scanner reading nor any loop run can make that distinction.
- **Sweeping the whole suite with `-v` for `--- SKIP`, because the green target's verdict string cannot
  distinguish "ran" from "never ran."** One line of output; a gate that had been dead for the life of the
  project.
- **Repairing a broken gate in the clone until it actually runs, and only THEN testing it for vacuity.** A
  gate that skips hides how many further defects sit behind the skip — here, three more, each revealed only by
  removing the one in front of it. Stopping at *"the fixture is missing"* would have produced a LOW
  housekeeping row and missed the HIGH.
- **Asking whether a gate's own SEEDER can produce the corpus its assertion exists to catch.** A fixture built
  by the sanctioned path is the one corpus guaranteed not to contain the violation the sanctioned path
  refuses.

**REPEATED:** two-arm anti-vacuity control on every claim (a planted uncitable row *and* a citable control) ·
executing **both** arms of a branch when the gate drives only one · the entry-type extension sweep against a
freshly-landed refusal · all five §3 tripwires by execution, never by profile-text · clone-vs-live
differential to separate my own harness's blindness from a real defect.

**NOT RUN, named** (so a drop in coverage is visible rather than silent):
- `24SCRATCH-P1`'s cross-uid read — **SEVENTH consecutive pass reasoned-not-executed.** Pass 47 said this
  should be treated as a missing capability rather than a to-do; I repeat that, more firmly.
- the true-OOM regime (needs a bounded VM — missing capability).
- `gates/D0` `G0.3b`'s no-op synthetic mutant.
- the EPHEMERAL SE seal twins (screen locked).
- six of eight `24TRIP-P11` parked LIVE entries.
- `24COST-P5`'s `resp.Body`, unchanged since pass 45.
- **`gates/D0` was not run against the live tree this pass** — `G0.3c` drives `scripts/mutants.sh`, which
  leaves a `temp-mutant` commit as `HEAD` if interrupted. Measured in the clone only, where `G0.3c` FAILs for
  clone-environment reasons (C5's class). If D0's live verdict matters to the reviewer, it is the reviewer's
  `just gates` that should produce it, not mine.

**§4b — SELF-CHECK ONLY this pass** (last full run at 39; 47 was also self-check). `docs/00` re-read **from the
file** before writing either row, not from memory. No drift found in my working summary: §2's citation
invariant (*"cited to the source … Never a fabricated source"*, *"Every line is cited or says `UNKNOWN`"*,
*"Grounding and citation are structural, not a prompt instruction"*) matched what I carried in, and it is what
`24CITE-P2` reaches — **directly, in one link, with no scaffolding in the chain.** `24MUT-P7` reaches
`docs/06`'s never-fired-vs-working distinction and the honesty principle behind it rather than a `docs/00`
product line, which is correct for a row about the exam. No units landed in this range, so there is nothing
whose *existence* needs tracing this pass; the next full §4b is owed.

**Process note.** Both rows carry `OPEN · REVIEWER lane` — routing only. `Status` is Dave's.
