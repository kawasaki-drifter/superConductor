# REPORT — builder frontier DRY at `a027d83`; no product file has changed since the last builder pass, and the one deferral the reviewer named is now measured

*Builder pass, 2026-07-29. HEAD `a027d83` (`reviewer: REVIEW §10-§12 — 24MUT-P3 … and 24RUN-P3 …`).
No unit was built, because there is none to build. This is the second consecutive measure-report-stop pass
and it is still the correct output — §1 says why, and `H-fd-no-lane-left` said it first.*

**Everything below was executed. Nothing here was read off a `REVIEW-*.md` and repeated.**

---

## 1. Why no unit was built

`PROMPT-BUILD.md` §2: take the unit the newest `REVIEW-*.md` gated, else the next un-built `docs/02` unit with
a `gates/` directory that `BUILD-QUEUE.md` marks QUEUED. **Neither yields a unit:**

- **`REVIEW-24RET-P1-P2-24TRIP-P5.md` (newest) gates nothing.** Its own §0 says so: *"`BUILD-QUEUE.md` is
  exhausted and the newest REVIEW was an acceptance, so there is no unit to gate and no unit to accept."* It is
  a reviewer-lane round over `OPEN-FINDINGS.md` rows, and everything it produced lands in `gates/` or
  `scripts/mutants.sh` — both off the builder's pen.
- **`BUILD-QUEUE.md` is exhausted**, unchanged since the last pass: Q1+Q2 converged (`491ba86`), Q3 accepted
  (`0ce7dc1`), Q4 accepted (`a508f00`), `gates/retraction` accepted (`1562c27`). The NOT-QUEUED list is intact
  and none of it is loop work.
- **No `gates/<unit>/` is un-built.** Mechanically: a gated-but-unbuilt unit cannot compile, and
  `go build -tags gate ./gates/...` exits 0 across all 48 gate dirs.
- **All four `OPEN · BUILDER lane` rows are gate-blocked, not builder-blocked.** `24SRES-P1` (§4);
  `24SEAL-P1`, `24WIRE-P1`, `24ZERO-P1` each carry *"Property to gate (reviewer-first)"* in their own Status
  cell, and all three were built and gated when they were worked (`cd19c45`, `c5371da`, `4989b65`).

## 2. The frontier, measured this pass

```
$ just gates                       exit 1 — 46 × ok, 1 × FAIL: gates/antipattern
$ just tripwire                    exit 0 — "deterministic subset GREEN"
$ just mutants                     exit 0 — every gate dir reports a recorded mutant  (see §3: this is weak)
$ go build ./...                   exit 0
$ go build -tags gate ./gates/...  exit 0
$ git status --short               4 × drive-unmanned-*.log + memory/24rec-p3-*.md  (untracked, not mine)
```

**The single FAIL is A03 at its recorded floor of 13, symbol-for-symbol unchanged** from the last pass:
`grounding.Validate` · `grounding.CanCiteAs` · `prompts.Names` · `agent.NewTool` · `guard.Unspotlight` ·
`knowledge.MakeOrphanScratchForTest` · `plugin.Load` · `plugin.NewManifest` · `seal.NewSEKey` ·
`seal.NewSoftwareKey` · `seal.SealDEK` · `seal.UnsealDEK` · `seal.NewSealedStore`.

**`just tripwire` confirms the reviewer's §5 claims from the other side.** The four guard tripwires
(`TestGGOb`, `TestGGOd`, `TestGGOf`, `TestGGOWireB`) are in the executed block with runnable mutants named. The
seal line reports `UNREACHABLE-THIS-ROUND (signed, but the screen is LOCKED — the SEP will not issue a key)`
— honest-negative, not a pass, third consecutive unmanned round (`H-fd-locked-screen-rounds`).

## 3. `24RUN-P3` is bounded, and the bound is mechanical

The reviewer's §11 records that piping the runner into `head` left `g-go-f-silent-brick`'s mutation — **a dead
guard model blocks, i.e. the box bricks silently** — live in `services/guard/content.go`, and that the trap
written to fix it was withdrawn because it repaired nothing while printing *"the tree is restored"*. The
withdrawal is right. The hazard is live and unmitigated. **Two things bound it, and I measured both rather
than trusting the "tree clean" line:**

```
$ git diff --name-only 1562c27..HEAD | grep -v '^gates/' | grep -v '\.md$'
justfile
scripts/mutants.sh
```

**Not one file under `api/`, `core/`, `cmd/`, `services/` or `ingestion/` changed between the last builder pass
and this HEAD.** The SIGPIPE residue was never committed — that is a diff, not a report.

The second bound is worth stating because it generalises: **the corpus-wide green sweep in §2 is itself the
detector.** If any mutation that some deterministic gate catches were live in the tree, `just gates` would red.
It does not. **The residual is exact and small:** a mutation whose only certifying mutant is `livegate`-deferred
would survive a green sweep undetected — `L1.2`(8), `L1.3`(9), `L2.4`(13), `compute`(6), `provision-reopen`(3)
= 39 mutants. So *"check `git status` after any interrupted pass"* is the whole mitigation for exactly those 39,
and for nothing else. Worth having, because the interim rule as written reads as though the tree is otherwise
unguarded.

## 4. `24SRES-P1` — unchanged, and I did not build it again

`gates/superd-resolve` is still `G-SRES-a…i`; there is still no gate for the fourth override cell (**target
override set, run-dir override absent, outside a bundle**), and `gates/superd-resolve/CONTRACT.md` still
carries no row proposing one. The row's own fix property reads *"Fix property (for the reviewer to gate)"*.
Building it now makes its gate green-by-construction whenever it is written.

The two-arm analysis and the two implementation constraints I handed forward last pass
(`REPORT-frontier-dry-1562c27.md` §3) stand unamended: resolve the run dir **before** composing the target
argv, and keep `Resolve` returning a populated `RunDir` alongside `ErrNotBundled` — that shape is what makes
the half-consumption expressible at all.

---

## 5. The `24MUT-P3` deferral, measured — the ~45 flags, verified

REVIEW §10 defers tightening `verify_coverage`'s primary branch with an explicit reason: *"a first pass of that
analysis flags ~45 gates — most of them green-by-design anti-vacuity controls that legitimately have no mutant,
and one unit (`operator-runtime`) that has no `.gate` files at all. Landing a stricter invariant whose flags I
have not verified … is how the instrument acquires an unreviewed seam."* **The reason is right and the deferral
is right. What was missing is the verification, and verification is measurement, so I did it.** The scanner was
a throwaway in `/tmp`; nothing was written to `gates/` or `scripts/`.

Two candidate tightenings, both run over all 48 gate dirs:

| | rule | flags |
|---|---|---|
| **A** | primary branch requires a **runnable** mutant — `ls mutants/<id>*.sh`, falling **through** to today's per-GATE fallback rather than flagging | **6 gate files in 3 units** |
| **B** | per-GATE everywhere — every top-level `func Test` must be the `-run` target of some `.gate` with a `.sh` sibling | **53 gates in 11 units** |

### 5a. Rule A is small, and every one of its six flags is true

```
gates/L2.4/g24i_deterministic_stages_test.go     (5 gate files; mutants/g24i-deterministic.md only)
gates/operator-runtime/g_opruntime_opaccess_e2e_test.go   \
gates/operator-runtime/g_opruntime_opaccess_test.go        > 3 gate files; mutants/ holds 3 × .md, ZERO .gate
gates/operator-runtime/g_opruntime_zeroize_test.go        /
gates/provision/g_provision_refresh_dark_test.go          \  2 gate files; mutants/ holds 4 × .md, ZERO .gate
gates/provision/g_provision_test.go                       /
```

**`gates/provision` is a second unit with no `.gate` files at all** — the REVIEW names only
`operator-runtime`. Both are false-covered today by exactly the `24MUT-P3` mechanism: their gate files are
`g_*.go` so the derived id is `g`, and `ls mutants/g*` is satisfied by `g-prov-a-hollow-200.md`.

**`gates/worthalook` is flagged by the naive form of Rule A and must not be.** Its one gate file has id `g`
and its mutants are `wal-*`, so the id-prefix match fails by design — that is the case the single-gate-file
fallback exists for. **This is why Rule A must fall *through* to the fallback, not flag.** Written the obvious
way (`else missing=...`) it reds a correctly-covered unit on its first run.

**Cost of landing Rule A today: 6 flags, 3 units, all LIVE-laned** — `provision` and `operator-runtime` are
hardware units and `g24i` is the deterministic ingest family. None of the 42 healthy units moves.

### 5b. Rule B's 53, split by the one axis I actually measured

**I am splitting by build tag, not by "is this a real gate", because the second is a judgment I do not own and
guessing at it is how a flag list becomes a rubber stamp.** The full 53 with unit, test and build tag is
reproducible with the scanner described above; the shape is:

| category | n | how I know | examples |
|---|---|---|---|
| **box-only** — `livegate`, or `darwin && cgo` needing a codesigning identity + unlocked SEP | **20** | read off each file's `//go:build` line | `TestGProvA_IngestWiring`, `TestGOprtA_ZeroizeRuntimeTrigger`, `TestG13f_MlxLabelledGenuineServes`, `TestG_L23{b,c,d}` |
| **deterministic — synthetic fixtures that are not gates at all** | **3** | read the declarations; they are inside a raw-string literal (F-fd-2) | `TestA01Sound`, `TestA02AlreadyRed`, `TestA03Skips` |
| **deterministic — everything else, control-vs-real NOT adjudicated by me** | **30** | flagged by the rule; I did not rule on any of them | `TestG_L22h_{MiddleDeletion,TailTruncation,FullWipe,DropTable,AnchorDropped}` and `TestG24i_*` ×4 look like real uncovered teeth (24MUT-P3 names two of them); `TestGGOa_SafeContentPasses`, `TestG13j_control_…`, `TestG13k_control_…` look like green-by-design controls. **Looks-like is not a measurement and I am not recording it as one.** |

**Rule B is not landable as-is**, and the fixture row is the reason (F-fd-2) — it is a defect in the rule, not a
gap in the corpus. **Rule A is landable now**, its six flags are verified true, and it closes the `24MUT-P3`
primary-branch hole for the three units where it actually bites. The 30 are the reviewer's call and the list
above is the input to it.

**One piece of structural good news, measured because rot is silent:** every `.gate` in the corpus has a `.sh`
sibling and every `.sh` has a `.gate` (269 / 269, zero orphans either way), and **every recorded `.gate`
pattern still selects at least one live top-level `Test` in its own unit** — 0 rotted patterns across all 269.
After `gates/verbs`(`8ca1664`), `g13j`(`2b6293a`) and `SPINE/s1`(`dd51225`, 163 commits) that was not safe to
assume.

---

## 6. Findings handed back (`PROMPT-BUILD.md` §5 — never fix a reviewer bug yourself)

### F-fd-1 — `g24i-screen-never-tags` is not "PROSE ONLY". It does not exist.

`justfile:200` prints, and REVIEW §10's table repeats:

```
injection-tag-at-ingest -> L2.4/TestG24i_InjectionTagged  [g24i-screen-never-tags: PROSE ONLY, no runnable mutant — 24MUT-P3]
```

Measured:

```
$ find gates -name '*screen-never-tags*' -o -name '*g24i*'
gates/L2.4/g24i_deterministic_stages_test.go
gates/L2.4/mutants/g24i-deterministic.md
```

**There is no `g24i-screen-never-tags` in any extension.** The annotation is generous in the wrong direction:
it says a note exists that describes teeth, when nothing exists at all. The sibling row is accurate —
`gates/L2.2/mutants/g-l22h-verify-noop.md` is really there. Small, but it is the same class the annotation was
added to close, and §6 of my own prompt is *"comments are not evidence"*: the fix for a prose-only mutant must
not itself be prose that overstates. The `.md` inventory is otherwise exactly as §10 lists it — 17 files, and
the 16-vs-17 difference is `g-l22h-verify-noop.md`, which §10 counts in its table instead of its list.

### F-fd-2 — the per-GATE scanner counts `func Test` declared inside raw-string literals

`verify_coverage` enumerates a file's gates with `grep -h '^func Test' "${gate}"` (`scripts/mutants.sh:127,133`).
That matches inside Go raw-string literals. Measured, one file does it:

```
gates/D0/g03d_runner_baseline_test.go: func TestA01Sound(t *testing.T) {
gates/D0/g03d_runner_baseline_test.go: func TestA02AlreadyRed(t *testing.T) {
gates/D0/g03d_runner_baseline_test.go: func TestA03Skips(t *testing.T) {
```

These are the **synthetic gates G0.3d writes into a throwaway repo** (`scratchRunnerRepo`, lines 121–200) to
calibrate the runner's baseline check. They are the *subject* of a gate, not gates. Demanding a mutant for
`TestA02AlreadyRed` — a fixture whose entire purpose is to be RED at baseline — is incoherent.

**Not live today**, and I checked rather than assuming: the fallback runs only in single-gate-file dirs, `D0`
has six, and none of the 32 single-gate-file dirs embeds a `Test` declaration in a string. **It is live the
moment REVIEW §10's stated next step is taken** — *"its correct form is per-GATE rather than per-gate-FILE"* —
because generalising the fallback to multi-file dirs walks straight into `D0`, i.e. into the unit that owns the
exam's own machinery. Three of the ~45 flags the REVIEW could not account for are these, and they are not
green-by-design controls; they are not gates.

Two shapes that would hold: skip lines the enumeration cannot reach outside a raw string (track backtick
parity, as the scanner in §5 does), or key off the `//go:build` line + declaration column. I have no view on
which, and it is not my file.

### F-fd-3 — the fallback's own safety evidence undercounts the dirs it applies to

`scripts/mutants.sh:119` records *"Measured across all 18 single-gate-file dirs before landing"*. Measured
today: **32**. The conclusion it supports is unharmed and is in fact stronger than stated — **exactly one of
the 32 (`gates/worthalook`) reaches the fallback at all**, because every other single-gate-file dir's id-prefix
match succeeds in the primary branch. So the amendment's real blast radius is one unit, not eighteen and not
thirty-two. Either the 18 is stale or it counted something narrower than the comment says; either way the
number a future reader will trust is wrong, in a comment that is the recorded evidence for a landed change.

---

## 7. What I changed this pass

| file | change |
|---|---|
| `REPORT-frontier-dry-a027d83.md` | new — this report |
| `REPORT-COMPLETION.md` | §4g added (the reviewer round at `a027d83`; `24MUT-P3` / `24RUN-P3` recorded as live, unrowed) |

**No `*.go`, no `gates/`, no `scripts/`, no `justfile`, no `docs/`.**

## HOLES

- **`H-fd-no-lane-left` (restated, second pass).** The builder lane is structurally downstream of the reviewer
  lane with no queue in between, so measure-report-stop is correct whenever the reviewer's newest word is not a
  gating. It has now been correct twice running. Recorded again because two identical-shaped reports in a row
  read as a stall and this is not one — §5 and §6 are the work this pass produced, and neither could have been
  produced by building.
- **`H-fd-p3-rows-are-unrowed`.** `24MUT-P3` and `24RUN-P3` are named, measured and reasoned about in
  `REVIEW-24RET-P1-P2-24TRIP-P5.md` §10–§11 and **have no row in `OPEN-FINDINGS.md`** (`grep` → nothing). That
  is the reviewer obeying the channel rule correctly — *"Audits append … the reviewer must not edit this file"*
  — so the omission is structural, not a lapse. But `OPEN-FINDINGS.md` is described as *"the only audit
  artefact the reviewer reads"*, and no prompt reads `REVIEW-*.md`. **Two live findings, one of which
  (`24RUN-P3`) can silently ship a mutation into the product, currently exist only in a file the loop does not
  read.** The remedy is a prover pass appending them or an operator pen-stroke; it is not work either of us can
  do. This is `F-Q4-1`'s shape (§8) at a higher altitude and it is the sixth instance of the class.
- **`H-fd-md-mutants-need-a-box, not a rule`.** Of the 17 `.md` mutant notes, **10 sit in `livegate`-only units
  (`provision` ×4, `operator-runtime` ×3, `L2.3` ×3)** and cannot be certified anywhere but the hardware. A
  tightening that reds on them would red the corpus on every unmanned round for a condition no unmanned round
  can clear. Rule A's six flags are all in that population. **The tightening and the hardware day are coupled,
  and the coupling is not stated anywhere** — I am stating it here so a future round does not land Rule A on a
  locked box and then have to weaken it.
- **`H-fd-prover-not-idle` (still live, unchanged).** `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) are unremediated
  at this HEAD; neither has a gate. `24SEAL-P3` is a real panic in code I own (`seal_darwin.go:230,302`,
  `wrapped[0]` with no length guard) and both halves of its fix are deterministic, hardware-free builder work
  **the day a gate exists**. `REPORT-COMPLETION.md` must not be read as a 3-role fixed point.
- **`H-fd-locked-screen-rounds` (third consecutive round).** Tripwire #1 was not observed again, and
  `24SEAL-P2` says the line observes the dead ephemeral family even when it is. **The seal — which `docs/00` §3
  makes the whole product — has now gone three unmanned rounds observed by nothing.**
- **`F-Q4-1` — parked a fourth time, unchanged.** `scripts/run.sh:6` is a shipped operator-facing string
  (`run.sh:46` is `sed -n '2,30p' "$0"`) making the rendezvous claim `24BUNDLE-P1` measured false, and
  `--help` overruns into source. Still not swept, on this project's own `24SRES-P2` precedent: the reviewer
  declares a `RETRACTED "…" FROM <paths>` directive, `gates/retraction` reds, the builder sweeps. Sweeping
  first inverts that order and leaves the string uncovered against re-entry.
