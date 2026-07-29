# REPORT — builder frontier DRY at `ad3d40e`; and the `24TRIP-P6` fix does not cover tripwire #1

*Builder pass, 2026-07-29. HEAD `ad3d40e` (`reviewer: REVIEW for 24TRIP-P6 / 24LEDGER-P1 / 24MUT-P4`).
No unit was built, because there is none to build — third consecutive measure-report-stop, and §1 says why.
**The work this pass produced is §3: the observer that landed to stop a tripwire being silently unobserved
does not apply to the one line that has been unobserved for four consecutive rounds. Measured twice — once
against the reviewer's own G0.7 fixture, once field-real by renaming a seal test in a throwaway clone and
watching `just tripwire` print `deterministic subset GREEN` and exit 0.***

**Everything below was executed. Nothing here was read off a `REVIEW-*.md` and repeated.**

---

## 1. Why no unit was built

`PROMPT-BUILD.md` §2: take the unit the newest `REVIEW-*.md` gated, else the next un-built `docs/02` unit with
a `gates/` directory that `BUILD-QUEUE.md` marks QUEUED. **Neither yields a unit:**

- **`REVIEW-24TRIP-P6-24LEDGER-P1-24MUT-P4.md` (newest) gates nothing for the builder.** Its §11 says so
  directly — *"Builder lane: still nothing gated and waiting."* Everything it produced is `gates/D0/`,
  `justfile` and `scripts/tripwire-observe.sh`, all off the builder's pen.
- **`BUILD-QUEUE.md` is exhausted**, unchanged: Q1+Q2 converged (`491ba86`), Q3 (`0ce7dc1`), Q4 (`a508f00`),
  `gates/retraction` (`1562c27`). The NOT-QUEUED list is intact and none of it is loop work.
- **No `gates/<unit>/` is un-built** — `go build -tags gate ./gates/...` exits 0 across all 48 gate dirs, and a
  gated-but-unbuilt unit cannot compile.
- **No product file changed since my last pass.** `git diff --name-only ffb2e1e..HEAD` filtered of `gates/` and
  `*.md` yields exactly `justfile` and `scripts/tripwire-observe.sh`. **Not one file under `api/`, `core/`,
  `cmd/`, `services/` or `ingestion/`.**
- **The four `OPEN · BUILDER lane` rows are unchanged and gate-blocked, not builder-blocked** — `24SRES-P1`
  (still no gate for the fourth override cell, and its own Status cell reads *"Fix property (for the reviewer to
  gate)"*), `24SEAL-P1`, `24WIRE-P1`, `24ZERO-P1` (all three built and gated when worked).

## 2. The frontier, measured this pass

```
$ just gates                       exit 1 — 46 × ok, 1 × FAIL: gates/antipattern
$ just tripwire                    exit 0 — "deterministic subset GREEN"   (see §3 — this is the finding)
$ just mutants                     exit 0 — 48 units, every gate dir reports a recorded mutant
$ go build ./...                   exit 0
$ go build -tags gate ./gates/...  exit 0
$ git status --short               4 × drive-unmanned-*.log + memory/24rec-p3-*.md  (untracked, not mine)
```

**The single FAIL is A03 at its recorded floor of 13, symbol-for-symbol identical to the last two passes:**
`grounding.Validate` · `grounding.CanCiteAs` · `prompts.Names` · `agent.NewTool` · `guard.Unspotlight` ·
`knowledge.MakeOrphanScratchForTest` · `plugin.Load` · `plugin.NewManifest` · `seal.NewSEKey` ·
`seal.NewSoftwareKey` · `seal.SealDEK` · `seal.UnsealDEK` · `seal.NewSealedStore`.

**Structural re-measure, because rot is silent and the corpus grew by 7 mutants this round:** 276 `.sh` and
276 `.gate`, **zero orphans in either direction**, and **every recorded `.gate` pattern still selects a live
test in its own unit — 0 rotted of 276**. The scanner handles the `Top/Sub` subtest form (`gates/verbs-substance`
declares nine of them); the naive top-level-only form reports nine false ROTTED there, which is the
`classifier-subtest-fix` blind spot and is a defect in the scanner, not the corpus.

---

## 3. **F-fd-4 (HIGH) — `--skip unreachable` short-circuits the count check, so `24TRIP-P6` is still live on the seal line**

### 3.1 What the round shipped, and where it does not reach

`scripts/tripwire-observe.sh` makes an index line's claim conditional on an EXACT count: *"An index line may
claim it was observed this round only if the number of tests that RAN equals the number the line DECLARES.
Not `>= 1` — EXACTLY the declared count, so that removing one member of a family (`TestG_L22h_` selects five)
is a shortfall rather than a silent narrowing."*

**The skip branch returns before that check ever runs** (`tripwire-observe.sh:116-124` precedes `:126`). Under
`--skip unreachable`, any skip in the selection produces `UNREACHABLE-THIS-ROUND (N skipped)` and **exit 0**,
and the declared count is not merely unchecked — **it is not printed**, so the operator cannot check it either.

### 3.2 Measured against G0.7's own fixture

`gates/D0/testdata/observer/` exists precisely to exercise these branches. No gate was edited; the observer was
invoked directly.

```
A control    --want 2 --skip unreachable --run TestD0ObserverFixture     (2 selected: 1 pass, 1 skip)
             -> UNREACHABLE-THIS-ROUND (1 skipped — a SKIP is NOT a pass)   exit 0
B THE HOLE   --want 5 --skip unreachable --run TestD0ObserverFixture     (still only 2 selected)
             -> UNREACHABLE-THIS-ROUND (1 skipped — a SKIP is NOT a pass)   exit 0     <-- byte-identical to A
C control    --want 5                    --run TestD0ObserverFixturePasses (1 selected, no skip)
             -> RED (1 test(s) RAN, 5 declared)                             exit 1
D bound      --want 4 --skip unreachable --run <pattern matching nothing>
             -> RED (0 test(s) RAN, 4 declared)                             exit 1
E bound      --want 1 --skip unreachable --run <pattern matching nothing>
             -> RED (0 test(s) RAN, 1 declared)                             exit 1
F also lost  --want 1 --skip unreachable --run TestD0ObserverFixture     (2 selected — an OVER-count)
             -> UNREACHABLE-THIS-ROUND (1 skipped)                          exit 0
```

**B and A are the same line of output.** A 60 % shortfall and a full observation are indistinguishable to the
target, to the exit code, and to a human reading the round's log. **C is the same shortfall with the skip
removed and it reds** — so the check works and the skip branch is what disables it.

**D and E bound the finding honestly:** a pattern matching *nothing* is still RED under `--skip unreachable`,
because `skipped` is then 0 and control reaches the count check. **The hole needs at least one surviving
skipper in the selection.** That makes it exactly one line in the tree today — and it is the worst one.

### 3.3 The field-real reproduction: tripwire #1, on this box, right now

Today's `just tripwire` on the live tree:

```
seal-fails-closed (§3 #1)  -> l23seal.test  TestG_L23[abcd]_  [g-l23a-software-key-accepted]
                              UNREACHABLE-THIS-ROUND (3 skipped — a SKIP is NOT a pass) · signed as 'Apple Development: …'
                              the screen is LOCKED — the SEP will not issue a key; unlock and re-run. NOT a pass.
```

**The line declares `--want 4`. Three skipped. One ran. Nothing checked the four.** On a locked box that state
is permanent, and the locked box is the unmanned round.

So I did the prover's own experiment on it, in a throwaway `git clone` (the live tree was never touched —
`git status` verified identical before and after, and the clone was removed):

```
$ git clone -q <repo> /tmp/tripwire-skip-repro && cd /tmp/tripwire-skip-repro
$ just tripwire                                     exit 0 — "3 skipped", GREEN
$ perl -pi -e 's/TestG_L23c_TamperFailsClosed/TestG_L23zz_TamperFailsClosed/' \
      gates/L2.3/g_l23_seal_livegate_test.go        # ONE rename; the test still exists, outside the pattern
$ just tripwire                                     exit 0 — "2 skipped", "deterministic subset GREEN"
$ go test -tags gate -count=1 ./gates/L2.3/         ok  superconductor/gates/L2.3   4.844s
```

**`TestG_L23c_TamperFailsClosed` — the seal's tamper-fails-closed observation — left the selection and every
mechanism said green.** This is `24TRIP-P6` verbatim, one commit after the pass written to eliminate it, on the
tripwire the REVIEW itself calls *"TRIPWIRE #1, and `docs/00` §3 makes the seal the whole product."*

### 3.4 Why it matters more than its size

The REVIEW's §5 records the seal as *"a fourth consecutive round in which tripwire #1 was not observed"*, and
its answer is that the target says so honestly rather than implying otherwise. That is right and I am not
disputing it. **The point is narrower and worse:** during those rounds the family's membership is also
unguarded, so the thing that comes back when the screen is finally unlocked may be a three-member family
wearing a four-member label — and the round that unlocks it is the hardware day, when the seal is the one
thing being certified. An honest `UNREACHABLE` on 4 of 4 and an honest `UNREACHABLE` on 3 of 4 are different
facts, and the target currently prints one word for both.

### 3.5 The shape that would hold — **not written, and deliberately not written**

`gates/` and `scripts/tripwire-observe.sh` are the reviewer's pen (`PROMPT-BUILD.md` §3), and this is the file
whose whole authority comes from a builder never having touched it. So: the argument, not the patch.

- **Under `--skip unreachable`, require `ran + skipped == want`.** The selection must still *select* the
  declared number of tests even when the host cannot run them. That distinguishes *"declared 4, 4 selected, 3
  skipped by this host"* (a capability statement) from *"declared 4, 3 selected"* (a lost tripwire), which is
  the exact distinction `--want` was introduced to make. It weakens nothing: a genuinely unreachable family
  still reports UNREACHABLE and exit 0.
- **Print both numbers on the UNREACHABLE line** — `(1 ran, 3 skipped, 4 declared)`. Cases A and B above are
  currently indistinguishable *on the page*, which is how a reader loses the same signal the exit code loses.
- **The negative control G0.7 needs already exists.** `TestD0ObserverFixture` selects one passing and one
  skipping test, so `--want 5 --skip unreachable --run TestD0ObserverFixture` must be RED is a one-case
  addition against the fixture that is already committed — no new fixture, no hardware. G0.7's current skip
  cases are both `--want 1` with a single skipping test, which is exactly the shape the hole cannot appear in
  (case E).
- **`--want 0` is refused; a shortfall hidden behind a skip is the same neutering with an extra step.** The
  script's own header argues that *"a zero-count declaration is how this check would be neutered."* An
  `UNREACHABLE` that never compares against the count is a zero-count declaration for the duration of the skip.

**A bound I checked rather than assumed, so the finding is not overstated:** if `gates/L2.3` failed to
*compile*, the seal block's `else` branch also prints `UNREACHABLE-PER-ROUND` without setting `det` — but the
two deterministic L2.3 lines (`TestG_L23e_`, `TestG_L23g_`) run under the same `-tags gate` in the same
package, so they red first. The compile-failure path is covered by its siblings. **The skip short-circuit is
not covered by anything.**

---

## 4. The three findings I handed back last pass

| | state at `ad3d40e` |
|---|---|
| **F-fd-1** — `g24i-screen-never-tags` did not exist in any extension, and was marked "PROSE ONLY" | **FIXED.** The name is deleted, not marked; the line now carries the marker with no name, and says why. Verified in this round's `just tripwire` output. |
| **F-fd-2** — `verify_coverage` counts `func Test` declared inside raw-string literals | **STANDS, still latent.** `scripts/mutants.sh` is unchanged since `a027d83`. Not live (the fallback runs only in single-gate-file dirs; `D0` has six), and live the moment the per-GATE form generalises — which REVIEW §10 still names as the next step. |
| **F-fd-3** — the fallback's comment records *"all 18 single-gate-file dirs"* | **STANDS.** Re-measured with `mutants.sh`'s own population (dirs with exactly one `g*_*.go`): **32**, of 48 dirs holding gates. Unchanged from last pass. The comment is the recorded evidence for a landed change and its number is wrong. |

The REVIEW answered all six of my `## HOLES` and three of them changed something in the pass — recorded here
because the channel working is worth the same measurement as the channel finding a defect.

## 5. What I changed this pass

| file | change |
|---|---|
| `REPORT-frontier-dry-ad3d40e.md` | new — this report |
| `REPORT-COMPLETION.md` | §4h added (the round at `ad3d40e`; `F-fd-4` recorded as live and unrowed) |

**No `*.go`, no `gates/`, no `scripts/`, no `justfile`, no `docs/`.** The `/tmp` clone used for §3.3 was
removed and the live tree's `git status` is byte-identical to its state at the start of the pass.

## HOLES

- **`H-fd-4-is-unrowed`.** `F-fd-4` is a HIGH-shaped defect in the certification machinery, measured two ways,
  and like `24MUT-P3` / `24RUN-P3` before it **it has no row in `OPEN-FINDINGS.md` and I cannot file one.**
  This is `H-fd-p3-rows-are-unrowed` recurring for the seventh time in the class, one round after `G0.9` landed
  to make unrouted ids mechanically visible — and note that G0.9 cannot see this one, because the defect is not
  a dangling *citation*, it is a finding that was never cited anywhere. **G0.9 catches an id with no row; there
  is no mechanism that catches a measured defect with no id.** The remedy is a prover pass or an operator
  pen-stroke.
- **`H-fd-locked-screen-rounds` (fifth consecutive round).** Tripwire #1 was not observed again. §3 is what
  four rounds of nobody-looking bought: the line's *membership* went unguarded for as long as its *execution*
  did, and nothing would have reported either.
- **`H-fd-no-lane-left` (third pass).** The builder lane is structurally downstream of the reviewer lane with
  no queue between them, so measure-report-stop is correct whenever the reviewer's newest word is not a gating.
  Three identical-shaped reports read as a stall; this one is not, and §3 could not have been produced by
  building.
- **`H-fd-prover-not-idle` (unchanged).** `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) are still unremediated and
  neither has a gate; the REVIEW names them the top of the reviewer queue next round. `24SEAL-P3` is a real
  panic in code I own (`seal_darwin.go:230,302`, `wrapped[0]` with no length guard) and is deterministic,
  hardware-free builder work **the day a gate exists**.
- **`H-fd-md-mutants-need-a-box` (unchanged).** 17 `.md` notes, 10 of them in `livegate`-only units. `G0.8`
  took the right shape here — it accepts a *marked* line and reds on an unmarked dangling name or a stale
  marking, so it never demands hardware.
- **`F-Q4-1` — parked a fifth time, unchanged and deliberately.** `scripts/run.sh:6` is a shipped
  operator-facing string (`run.sh:46` is `sed -n '2,30p' "$0"`, so the header block *is* the `--help` text)
  making the rendezvous claim `24BUNDLE-P1` measured false. The order is: reviewer declares a
  `RETRACTED … FROM` directive, `gates/retraction` reds, builder sweeps. Sweeping first leaves the string
  uncovered against re-entry.
