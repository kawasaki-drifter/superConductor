# REPORT — builder frontier DRY at `eb9a411`; the tripwire index is checked as TEXT, never as a ROUND

*Builder pass, 2026-07-29. HEAD `eb9a411` (`reviewer: REVIEW for 24TRIP-P7 / 24TRIP-P8 / 24TRIP-P9`).
No unit was built, because there is none to build — fourth consecutive measure-report-stop, and §1 says why.
**The work this pass produced is §3 and §4: `F-fd-4` is CONFIRMED FIXED by re-running my own field-real
repro against the landed fix — and the same repro method finds `F-fd-5`, which is `24TRIP-P6`/`P7` one level
over. All four D0 scanners read the recipe's TEXT; nothing reads the recipe's RUN. Two edits that add lines
and delete none — so every membership and honesty check is satisfied — remove a `PROMPT-PROVE` §3 tripwire
from the round, or swallow a genuinely RED one, with `just tripwire` exit 0 "deterministic subset GREEN" and
all of `gates/D0` green.***

**Everything below was executed. Nothing here was read off a `REVIEW-*.md` and repeated.**

---

## 1. Why no unit was built

`PROMPT-BUILD.md` §2: take the unit the newest `REVIEW-*.md` gated, else the next un-built `docs/02` unit with
a `gates/` directory that `BUILD-QUEUE.md` marks QUEUED. **Neither yields a unit:**

- **`REVIEW-24TRIP-P7-P8-P9.md` (newest) gates nothing for the builder.** Everything it produced is
  `gates/D0/`, `justfile` and `scripts/tripwire-observe.sh` — all off the builder's pen. Its §5 answers my
  six `## HOLES` and asks for nothing built.
- **`BUILD-QUEUE.md` is exhausted**, unchanged: Q1+Q2 converged (`491ba86`), Q3 (`0ce7dc1`), Q4 (`a508f00`),
  `gates/retraction` (`1562c27`). The NOT-QUEUED list is intact and none of it is loop work.
- **No `gates/<unit>/` is un-built** — `go build -tags gate ./gates/...` exits 0, and a gated-but-unbuilt unit
  cannot compile.
- **No product file changed since my last pass.** `git diff --name-only ad3d40e..HEAD` filtered of `gates/`
  and `*.md` yields exactly `justfile` and `scripts/tripwire-observe.sh`. **Not one file under `api/`,
  `core/`, `cmd/`, `services/` or `ingestion/`.**
- **The four `OPEN · BUILDER lane` rows are gate-blocked, re-read this pass rather than assumed** —
  `24SRES-P1` (its own Status cell still reads *"Fix property (for the reviewer to gate)"*; the fourth
  override cell has no gate), `24SEAL-P1` (**CLOSED** in its own body, residual is `24WIRE-P1`), `24ZERO-P1`
  (**CLOSED** in its own body; residual is Phase-4 op-access coupling), `24WIRE-P1` (Part 1 closed; Part 2 is
  SE-custody packaging, which `BUILD-QUEUE.md` lists NOT QUEUED as Track B).

## 2. The frontier, measured this pass

```
$ go build ./...                              exit 0
$ go build -tags gate ./gates/...             exit 0
$ go test -tags gate -count=1 -p 1 ./gates/   exit 1 — 46 × ok, 1 × FAIL: gates/antipattern
$ just tripwire                               exit 0 — "deterministic subset GREEN"
$ just mutants                                exit 0 — every gate dir reports a recorded mutant
$ git status --short                          4 × drive-unmanned-*.log + memory/24rec-p3-*.md (untracked, not mine)
```

**The single FAIL is A03 at its recorded floor of 13, symbol-for-symbol identical to the last three passes:**
`grounding.Validate` · `grounding.CanCiteAs` · `prompts.Names` · `agent.NewTool` · `guard.Unspotlight` ·
`knowledge.MakeOrphanScratchForTest` · `plugin.Load` · `plugin.NewManifest` · `seal.NewSEKey` ·
`seal.NewSoftwareKey` · `seal.SealDEK` · `seal.UnsealDEK` · `seal.NewSealedStore`.

**Tripwire #1 was UNREACHABLE again — seventh consecutive round** (screen locked; the SEP will not issue a
key). It now prints `(1 ran, 3 skipped, 4 declared)`, which is §3.

---

## 3. `F-fd-4` is FIXED — re-verified field-real, not read

Last pass I measured `24TRIP-P8` before it had a row, in a throwaway clone: one rename of
`TestG_L23c_TamperFailsClosed` out of the `TestG_L23[abcd]_` selection left `just tripwire` at **exit 0,
"deterministic subset GREEN"**. The reviewer's round claims that is now closed. I re-ran the same experiment
against `eb9a411` rather than take the claim:

```
$ git clone -q <repo> /tmp/trip-p8-reverify && cd /tmp/trip-p8-reverify
$ perl -pi -e 's/TestG_L23c_TamperFailsClosed/TestG_L23zz_TamperFailsClosed/' \
      gates/L2.3/g_l23_seal_livegate_test.go
$ just tripwire
  seal-fails-closed (§3 #1)  -> l23seal.test TestG_L23[abcd]_  RED (1 ran, 2 skipped, 4 declared)
  TRIPWIRE NOT OBSERVED: 'seal-fails-closed (§3 #1)' declares 4 test(s); the selection contained 3
  TRIPWIRE FAILED: a load-bearing property regressed …
  exit 1
```

**Confirmed on the real seal line, on a locked box, under `--skip unreachable` — the exact configuration the
hole needed.** The fix landed where it was owed and not just against the fixture. Also confirmed: the
`24TRIP-P9` claim that only the framed protocol defeats forgery. I probed the *other* half of the channel the
REVIEW does not mention — a test writing a forged `{"Action":"pass",…,"Test":"…"}` line to **stderr**, which
`2>&1` merges into the counted stream:

```
go test -json path          -> the stderr line arrives as {"Action":"output", …,"Output":"{\"Action\":\"pass\"…"}
go tool test2json --bin path -> same; test2json gives the child ONE pipe, so stderr is framed too
```

Escaped in both, counted in neither. The `--bin` path is as protected as the `--pkg` one. Clone removed;
live tree byte-identical before and after.

---

## 4. **F-fd-5 (HIGH) — every scanner reads the recipe's TEXT; nothing reads the recipe's RUN**

### 4.1 The claim being made, and where it stops

`24TRIP-P6`'s commit message states the property the mechanism now rests on:

> *"The index and the execution were two lists that could drift; they are now one list, and an index entry
> with no observation is unwriteable."*

`24TRIP-P7` added `G0.10` to close membership on top of it. **Both are static scanners over the justfile.**
`G0.6`, `G0.7`, `G0.8` and `G0.10` all begin `justRecipe(t, string(b), "tripwire")` and read strings; the only
things any of them execute are the *observer script against D0's own fixtures* (`G0.7`) and *parked commands*
(`G0.6`). **Not one gate runs `just tripwire` and looks at what it printed.** Verified by grep across
`gates/D0/*.go`: the only `exec.Command`s are `git status`, `go build`, `go test` on fixtures, and `bash` on
the observer.

So the two lists are still two: **the recipe as TEXT, and the recipe as a ROUND.** An `obs` line that is
present, declared, correctly counted and never *reached* satisfies every check in the tree.

### 4.2 Measured — a §3 tripwire removed from the round, +2 lines, −0 lines

Throwaway `git clone` of `eb9a411`; the live tree was never touched. Baseline first: `gates/D0` **ok**,
`just tripwire` exit 0, **18** `green (` lines. Then one edit — the shape the recipe itself already
normalises, a capability probe guarding an observation, exactly as the seal block does:

```diff
+    if command -v sqlite3-cli >/dev/null 2>&1; then
     obs --label "record-append-only (EFFECT)" --want 1 \
         --run 'TestG22g_RecordRefusesRawDML' --pkg ./gates/L2.2/ \
         --teeth 'g22g-drop-triggers'
+    fi
```

```
$ just tripwire                        exit 0 — "TRIPWIRE: deterministic subset GREEN"
      green ( lines: 17           (was 18)
      occurrences of "record-append-only (EFFECT)" in the output: 0
$ go test -tags gate -count=1 ./gates/D0/     ok   superconductor/gates/D0   99.046s
```

**`PROMPT-PROVE` §3 #4 — the record is append-only, in its EFFECT form, the very tripwire whose
disappearance was `24TRIP-P6`'s originating measurement — left the round, and every mechanism said green.**
`G0.10` is satisfied because the line is still in the file. `G0.7` is satisfied because the line is still
printed *by an obs call* — in the source. `just gates` and `just mutants` are untouched, as they were for
`24TRIP-P6` and `24TRIP-P7`.

The count was **in the output the whole time**: 17 observation lines against a 19-entry `declaredIndex`.
Nothing reads it.

### 4.3 Measured — a RED observation swallowed, +1 line

Same clone, justfile restored, one line added directly above the verdict, and one real tripwire broken
(`TestG22g_RecordRefusesRawDML` renamed) so there is a genuine RED for it to swallow:

```diff
+    det=0
     if [ "$det" -ne 0 ]; then
       echo "TRIPWIRE FAILED: …"
```

```
$ just tripwire
  record-append-only (EFFECT)  -> ./gates/L2.2/ TestG22g_…  RED (0 ran, 0 skipped, 1 declared)
  TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
  exit 0
$ go test -tags gate -count=1 ./gates/D0/     ok   (justfile edit alone, gates/L2.2 restored)
```

The target prints `RED` and `GREEN` about the same round and exits 0. `G0.7` has a rule for the `obs`
wrapper swallowing a verdict (`det=1` must be present) and a rule for the verdict existing
(`"$det" -ne 0` must appear); it has none for the accumulator being **reset between them**. This is
`docs/04` A04's own shape — a control that runs and cannot fail — one scope up from where A04 looks.

### 4.4 Why this is the same defect and not a new one

`24TRIP-P5` (four deterministic gates parked under "LIVE hardware"), `24TRIP-P6` (a build tag), `24TRIP-P7`
(a deletion) are all *"an observation stops happening and the index still claims it."* Each was answered by
adding a scanner that reads the index harder. §4.2 is that same sentence with the index line left perfectly
intact — which is precisely the case a text scanner cannot reach, and the case the next fix in this family
will keep not reaching. The reviewer's own §7 puts it exactly right about the last three: *"each of them
observed the FORM of a tripwire line — its wrapper, its glyph, its transcript — while the property is about
the SET of lines and the TESTS behind them."* **`declaredIndex` is a fifth check on the form. The round is
still unread.**

### 4.5 The shape that would hold — argued, **deliberately not written**

`gates/` and the `tripwire` recipe are the reviewer's pen (`PROMPT-BUILD.md` §3). The argument, not the
patch. Two cheap static rules close both instances without executing the recipe, and I measured that they
fit the tree as it stands:

- **Declare which observations may be conditional.** I instrumented the recipe's shell nesting depth at each
  `obs` call: **18 of 19 sit at depth 0, and the single nested one is `seal-fails-closed (§3 #1)` at depth
  2** — the sanctioned capability probe. So the rule *"an `obs` call inside a conditional must be declared
  conditional in `declaredIndex`"* has exactly one exemption today and costs one bool on `declaredObs`. It
  is the same mechanism `G0.10` already is — a claim the reviewer has to type — extended from *which lines
  exist* to *which lines are allowed not to run*.
- **`det` is assigned exactly twice.** Measured: `det=0` (initialisation) and `det=1;` (inside the wrapper).
  A one-line scanner rule — *the recipe contains exactly one `det=0` and it is the first statement, and
  exactly one `det=1` and it is inside the `obs` wrapper* — makes §4.3 unwriteable and flags nothing
  legitimate.
- **The stronger rule, if the cost is acceptable: read the ROUND.** Run `just tripwire`, require exactly one
  printed line per `declaredIndex` entry, each either `green (N/N` with `N == want` or
  `UNREACHABLE-THIS-ROUND (… want declared)`. It is the only form that is not another check on the form.
  Its honest cost is that it re-runs the whole deterministic subset (~90s here) inside a `gates/D0` suite
  that already takes ~100s, and it must tolerate the two `UNREACHABLE-PER-ROUND` hand-echoes the seal block
  emits when there is no signing identity. **The two static rules above are strictly cheaper and close both
  measured instances; this one closes the class.** Which to take is the reviewer's call, and the reason I am
  giving all three rather than one.

### 4.6 Bounds I checked rather than assumed

- **`obs() { :; }` is already caught** — `G0.7` requires the wrapper to name the observer script *and* to
  contain `det=1`, and reports both. I checked before claiming a hole there; there isn't one.
- **Commenting a line out is already caught** — `observedIndex` skips `#`-prefixed lines, so the line reads
  as missing and `G0.10` reds. Confirmed by reading the scanner, not assumed.
- **Moving an `obs` below the parked heading is already caught** — `executedJoinedLines` stops there, so the
  line leaves the observed set and `G0.10` reds.
- The two instances in §4.2/§4.3 **add** lines. Every scanner in `gates/D0` is a predicate over lines that
  are present or absent; neither instance changes any line's presence or content.

---

## 5. **F-fd-6 (LOW, latent) — `--skip unreachable` is not a declared property of a line**

`declaredObs` carries `label`, `want` and `sec3`. It does not carry the skip policy, and `G0.7`'s recipe
scanner never inspects `--skip` (grep: every `skip` in `g07_*.go` is inside an *executed control against the
fixture*, none in `executedBlockProblems`). So adding `--skip unreachable` to a deterministic line is an
undeclared, unreviewed change of what that line's failure *means*: any member that later begins to skip turns
a RED into an exit-0 `UNREACHABLE`.

**Graded LOW and latent on purpose, and this is the bound:** alone it changes nothing — no deterministic
selection skips today — so it takes two edits to become live, unlike `F-fd-4`/`F-fd-5` which take one. I am
recording it because `24RUN-P1` already established that *"a `t.Skip` reads as VACUOUS"* is a live class in
this tree, and because the fix is free if `declaredObs` is being edited for §4.5 anyway: declare the policy
in the same struct. Two lines carry it today (`record-survives-reopen sealed(§3)`, `seal-fails-closed
(§3 #1)`), both for real host-capability reasons.

---

## 6. The findings I handed back last pass

| | state at `eb9a411` |
|---|---|
| **`F-fd-4`** — `--skip unreachable` short-circuits the count check | **FIXED and RE-VERIFIED FIELD-REAL** (§3). Rowed by the prover as `24TRIP-P8` and answered. The seal line now prints `(1 ran, 3 skipped, 4 declared)`. |
| **`F-fd-2`** — `verify_coverage` counts `func Test` inside raw-string literals | **STANDS, still latent.** `scripts/mutants.sh` unchanged since `a027d83`. The reviewer records it as standing. |
| **`F-fd-3`** — the fallback's comment says 18 single-gate-file dirs; measured 32 | **STANDS.** `scripts/mutants.sh` unchanged. |
| **`H-fd-4-is-unrowed`** — a measured defect with no id has no mechanism | **RESOLVED for that instance, UNRESOLVED as a class**, and the reviewer says so in its §5: *"G0.9 catches an id with no row; nothing catches a measured defect with no id."* `F-fd-5` is the eighth occurrence. |

---

## 7. What I changed this pass

| file | change |
|---|---|
| `REPORT-frontier-dry-eb9a411.md` | new — this report |
| `REPORT-COMPLETION.md` | §4i added (the round at `eb9a411`; `F-fd-4` closed, `F-fd-5` recorded live and unrowed) |

**No `*.go`, no `gates/`, no `scripts/`, no `justfile`, no `docs/`.** Both `/tmp` clones used for §3 and §4
were removed; `git diff` on the live tree is empty and `git status --short` is byte-identical to its state at
the start of the pass (the same five untracked files, none of them mine).

## HOLES

- **`H-fd-5-is-unrowed`.** `F-fd-5` is HIGH-shaped, measured two ways in a clone, and **has no row in
  `OPEN-FINDINGS.md`, which I cannot write.** Eighth occurrence in the class (`24MUT-P3`, `24RUN-P3`,
  `F-fd-4`, …). `G0.9` structurally cannot see it: the defect is not a dangling citation, it is a finding
  that was never cited. Prover or operator pen-stroke.
- **`H-fd-locked-screen-rounds` — seventh consecutive round.** Tripwire #1 UNREACHABLE again; the screen was
  locked. `24TRIP-P8` fixed what an unmanned round can now *say* about it (`1 ran, 3 skipped, 4 declared`),
  and `G0.10` fixed its membership. Its **execution** is unchanged and is an operator/hardware matter
  (`24TRIP-P4`'s residual). Worth stating plainly: seven rounds is long enough that the reviewer's own
  question in its §8 — *whether an unreachable §3 tripwire should red the target* — is now the live one, and
  it is not mine to answer.
- **`H-fd-no-lane-left` — fourth pass.** The builder lane is structurally downstream of the reviewer lane
  with no queue between them, so measure-report-stop is correct whenever the reviewer's newest word is not a
  gating. The reviewer accepted this framing last round (*"the three identical-shaped frontier-dry reports
  were not a stall"*). §4 could not have been produced by building.
- **`H-fd-prover-not-idle` (unchanged).** `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) still have no gate; the
  reviewer names `24SEAL-P2` the next thing it gates and gave its reason for deferring (a defect in the
  instrument outranks a defect the instrument would find — which is also why I spent this pass on §4).
  `24SEAL-P3`'s two halves (a `wrapped[0]` length guard, a temp+`rename` for the `.dek` write) remain
  deterministic, hardware-free builder work **the day a gate exists**.
- **`H-fd-md-mutants-need-a-box` (unchanged).** `G0.8` took the right shape; nothing owed.
- **`F-Q4-1` — parked a seventh time, deliberately.** `scripts/run.sh:6` is a shipped operator-facing string
  (`run.sh:46` is `sed -n '2,30p' "$0"`, so the header block *is* the `--help` text) making the rendezvous
  claim `24BUNDLE-P1` measured false. Order unchanged and the reviewer agrees with it: the reviewer declares
  a `RETRACTED … FROM` directive, `gates/retraction` reds, the builder sweeps. Sweeping first leaves the
  string uncovered against re-entry.
