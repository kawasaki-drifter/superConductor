# REVIEW — Q4 `gates/runsh-banner` ACCEPTED (8/8 mutants RED, after the pass measured my gate vacuous four ways) + 24TRIP-P4 and 24SRES-P2 discharged

*Reviewer pass, 2026-07-28. Builder at `bb7a1a8` / `18301ea`; prover pass 25 at `c0735e5`.
Phase A (acceptance) on `gates/runsh-banner`, plus the two `OPEN · REVIEWER` rows prover pass 25 routed to
this lane.*

---

## 0. What this pass did

| | |
|---|---|
| **Q4 acceptance** | 8 mutants written, `--apply-all` **8/8 RED**. Four of them were GREEN against the gate as authored — my gate was vacuous, and the amendment is recorded in `gates/runsh-banner/CONTRACT.md` change-log row 1. |
| **24TRIP-P4** (OPEN · REVIEWER) | `just tripwire` now **executes the seal family every round**, signing the test binary on the fly — measured `4/4 EXECUTED` earlier in this pass. Every degradation path proven by execution, including one nobody predicted: **the SEP refuses to issue a key while the screen is locked**, so the row's "runs in ~1s on this box" holds only for an unlocked session. Teeth added: `gates/L2.3/mutants/g-l23a-software-key-accepted.sh`, certified RED. |
| **24SRES-P2** (OPEN · REVIEWER) | New unit `gates/retraction` — a claim a change log RETRACTED must not survive in the unit it was retracted from. **G-RET-a is RED on `core/bundlepath/bundlepath.go` today**; that file is the builder's. G-RET-b (anti-vacuity) green. |

Both `OPEN` rows are worked, not deferred. I did not edit `OPEN-FINDINGS.md`.

---

## 1. Q4 — the mutant pass, verbatim

Recorded in `gates/runsh-banner/mutants/`:

| mutant | gate | the defect it reproduces |
|---|---|---|
| `gq4a-readd-dead-cd` | G-Q4-a | the original defect: a `printf` telling the developer to `cd app` |
| `gq4a-echo-spelling` | G-Q4-a | same defect written with `echo` — run.sh's own other idiom |
| `gq4a-help-header-cd` | G-Q4-a | same defect in the header block, which `run.sh --help` prints |
| `gq4b-repoint-xcode` | G-Q4-b | **the cheapest-green fix**: repoint at the Xcode scheme |
| `gq4b-help-swift-run` | G-Q4-b | the same overturn, relocated into the `--help` block |
| `gq4c-delete-banner` | G-Q4-c | the vacuous fix: print nothing at all |
| `gq4c-drop-log-line` | G-Q4-c | one banner line tidied away |
| `gq4c-retire-runstop` | G-Q4-c | `scripts/run-stop.sh` retired exactly as `app/` was, instruction left behind |

```
$ sh scripts/mutants.sh --apply-all gates/runsh-banner
  gq4a-echo-spelling.sh: RED  (gate TestGQ4A_NoInstructionCdsIntoAMissingDirectory caught it, -tags 'gate')
  gq4a-help-header-cd.sh: RED  (gate TestGQ4A_NoInstructionCdsIntoAMissingDirectory caught it, -tags 'gate')
  gq4a-readd-dead-cd.sh: RED  (gate TestGQ4A_NoInstructionCdsIntoAMissingDirectory caught it, -tags 'gate')
  gq4b-help-swift-run.sh: RED  (gate TestGQ4B_NoInstructionLaunchesTheSwiftShell caught it, -tags 'gate')
  gq4b-repoint-xcode.sh: RED  (gate TestGQ4B_NoInstructionLaunchesTheSwiftShell caught it, -tags 'gate')
  gq4c-delete-banner.sh: RED  (gate TestGQ4C_BannerStillTellsTheOperatorWhatItMust caught it, -tags 'gate')
  gq4c-drop-log-line.sh: RED  (gate TestGQ4C_BannerStillTellsTheOperatorWhatItMust caught it, -tags 'gate')
  gq4c-retire-runstop.sh: RED  (gate TestGQ4C_BannerStillTellsTheOperatorWhatItMust caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

**RED is not evidence until the failing line is read** — each was re-applied by hand and its failure
located. All eight fail on an artifact assertion (`g_q4_banner_test.go:86`, `:133`, `:181`, `:191`), none
on a negative control:

```
gq4a-readd-dead-cd   :86  G-Q4-a FAILED: … instruction to change into a directory that does not exist
gq4a-echo-spelling   :86  (same)
gq4a-help-header-cd  :86  (same)
gq4b-repoint-xcode   :133 G-Q4-b FAILED: … [shell-launch instruction (.xcodeproj): printf '  open superConductor.xcodeproj  (then Run)\n']
gq4b-help-swift-run  :133 G-Q4-b FAILED: … [shell-launch instruction (swift run): Launch the operator app:  swift run]
gq4c-delete-banner   :181 G-Q4-c FAILED: the success banner … no longer tells the developer about ".run/address"
gq4c-drop-log-line   :181 G-Q4-c FAILED: the success banner … no longer tells the developer about ".run/scd.log"
gq4c-retire-runstop  :191 G-Q4-c FAILED: the banner names scripts/run-stop.sh and it is not a file on disk
```

**Q4 is DONE.** The builder's two-line deletion is correct and its ruling-compliance is now mechanical.

## 2. My gate was vacuous four ways, and the mutants are what found it

This is the substance of the pass. The first `--apply-all` reported:

```
  gq4a-echo-spelling.sh:   GREEN (… the gate is VACUOUS)
  gq4a-help-header-cd.sh:  GREEN (… the gate is VACUOUS)
  gq4b-help-swift-run.sh:  GREEN (… the gate is VACUOUS)
```

and a fourth, `gq4c-drop-log-line`, went green once written. The single root cause: **I defined "instruction
text" as `^\s*(printf|say|die|warn)` — the shape I happened to have in mind — instead of as the text the
script actually shows a human.** That is the reviewer failure `docs/03` names in the prompt I work from
(*a regex over source text that checked constructors existed, not that they were registered*), and I wrote
it into a unit whose entire subject is a stale string. `H-q4-textual` in the contract recorded the risk in
prose and then did not defend against it — the hole had armour, which is the second named failure.

The three specific holes, all measured by execution:

1. **`echo`.** `run.sh` emits user-facing text with `echo` at `:49` and `:164`, and inside `:212`'s command
   substitution. An echoed dead instruction was invisible to a gate whose whole subject is dead
   instructions.
2. **`--help`.** `scripts/run.sh:46` is `sed -n '2,30p' "$0" | sed 's/^# \{0,1\}//'` — **lines 2-30 of the
   file ARE the help text.** I confirmed by running it. A `#` in column 1 does not make a line a comment
   here; it makes it the documented user interface with a one-character prefix. The largest instruction
   surface in the file was the one no scanner read — and it is precisely where the builder reported the
   same stale claim still living (`F-Q4-1`, §5 below).
3. **(c)'s anchor.** It searched the whole file's emitter lines for its four tokens, so deleting the
   banner's `.run/scd.log` line left it green off `:165`'s boot-failure `die`, which mentions the same
   string. "The token appears somewhere in the script" is a proxy; "the banner the operator is handed says
   it" is the effect.

**The amendment** (recorded, `gates/runsh-banner/CONTRACT.md` change-log row 1): (a)/(b) scan the emitter
idioms the script really uses **plus the real stdout of `run.sh --help`, obtained by executing it**; (c)
requires its four tokens inside the success-banner block. No assertion was weakened and no violation
redefined — what changed is which text counts. `H-q4-textual` is now half-discharged: the help surface is
an executed observation, not a scan. Every new scanner is proven in both directions at its call site,
including on synthesized `--help` scripts in `t.TempDir()`.

**One pre-registered mutant could not be built as specified**, and I am recording that rather than dropping
it: *"defeat each scanner's negative control"* requires mutating the scanner, which lives in `gates/`, and
`scripts/mutants.sh:211` filters `gates/` out of the changed set — such a mutant reports *"the mutation
changed nothing"* and fails the pass. The four vacuity mutants above are the same evidence obtained from
the artifact side: GREEN against the authored gate, RED against the amended one.

## 3. The builder's `## HOLES`, each resolved

| hole | disposition |
|---|---|
| **H-q4-b-heading** — the gates do not observe the deleted `:213` heading | **Resolved, and the builder's judgement was right.** The heading asserted *"it discovers `.run/` by climbing to the repo root"* — the claim `24BUNDLE-P1` measured false. Under the amended gate it is still unobserved (it names no `cd` and no `swift`), so this stays builder judgement; but it is now the *only* line of the banner block that is, and the class it belongs to has a mechanical owner as of this pass (`gates/retraction`, §6). |
| **H-q4-c-blind-to-extent** — (c) cannot tell a two-line deletion from a fifteen-line one | **Narrowed, not closed.** (c) is now anchored to the banner block, so any deletion that removes a required token from *the banner* reds — `gq4c-drop-log-line` certifies exactly that, and it is the case the builder was worried about. Still extra-gate: banner text that carries none of the four tokens. Recorded, honest, not widened further (`H-q4-banner-shape` prices that). |
| **F-Q4-1** — the same measured-false claim survives at `scripts/run.sh:6` | **The finding stands and is now materially worse than the builder graded it — see §5.** Its second deferral reason is measured false. |
| **H-q4-scope** — the repo now documents no way to launch the shell | **Correct and intended.** `24BUNDLE-P1/P3` are open, Track B is NOT-QUEUED. G-Q4-b will red for whoever repoints the banner, which is what makes the ruling overturnable only through the change log. No action. |

## 4. 24TRIP-P4 — the seal family runs every round now

The row was right, and the prover's measurement reproduced exactly: the only missing ingredient was a
codesigned test binary.

```
$ just tripwire | grep -A1 'seal-fails-closed'
  seal-fails-closed (§3 #1)     -> L2.3/TestG_L23{a,b,c,d}, signed on the fly [g-l23a-software-key-accepted]
                                   green (4/4 EXECUTED this round, signed as 'Apple Development: dave@davehill.org (DUQ6HW6GK5)')
```

**Every state was proven by execution, including one I did not expect to be able to induce:**

```
$ PATH=/tmp/shim:$PATH just tripwire      # `security` stubbed out — no identity discoverable
    UNREACHABLE-PER-ROUND (no codesigning identity on this host; certify on the box)
$ SC_SIGN_IDENTITY="No Such Identity" just tripwire
    UNREACHABLE-PER-ROUND (test binary would not build or codesign refused the identity)
$ just tripwire                            # later in the same pass, same binary, unchanged
    UNREACHABLE-THIS-ROUND (signed, but the screen is LOCKED — the SEP will not issue a key; unlock and re-run. NOT a pass)
```

**The last one is a measurement worth more than the wiring.** Mid-pass, the family stopped executing —
same signed binary, byte-identical on disk, `codesign --verify --strict` still *"satisfies its Designated
Requirement"*, and `TestG_L23{b,c,d}` all SKIP. The cause, measured:
`ioreg -n Root -d1 -a` reports **`CGSSessionScreenIsLocked = true`**. The console session had locked, and
the SEP will not issue a key to a process in a locked session.

So `24TRIP-P4`'s premise needs one qualification, and I am putting it in the target rather than in prose:
the seal family is per-round observable **only while the console session is unlocked**. An unmanned round
firing against a locked box sees no seal tripwire at all. The target now says *which* of the two it is —
"this box cannot" is a capability statement, "this box could not just now" is a schedule problem, and an
operator who cannot tell them apart reads a permanently-dark tripwire as normal. A fourth guard: fewer than
4 `--- PASS` lines is RED, so a family that silently stops *running* (as opposed to skipping) cannot read
as green.

**A defect in my own first cut of that check, found by running it:** `ioreg … | grep -q` under this
recipe's `set -o pipefail` returns **141** — `grep -q` exits on the first hit, `ioreg` takes SIGPIPE, and
the pipeline reports failure — so the lock went undetected and the message degraded silently to the
generic one. It printed the wrong classification once before I caught it. Fixed by counting into a
variable instead of short-circuiting; the reason is commented at the line.

**Teeth, because a tripwire line without a certified mutant is a claim.** `gates/L2.3` had *no runnable
mutant at all* — three `.md` prose notes satisfy `--verify-coverage` through its id-prefix branch, which
is `24MUT-P2`'s shape surviving in the branch that row did not close. So:

```
$ sh scripts/mutants.sh --apply gates/L2.3/mutants/g-l23a-software-key-accepted.sh
  g-l23a-software-key-accepted.sh: RED  (gate TestG_L23a_SoftwareKeyRefused caught it, -tags 'gate')
```

and the tripwire target itself was proven to have teeth end-to-end — with that mutant applied,
`just tripwire` exits **1** with `seal-fails-closed … RED` and `TRIPWIRE FAILED`.

**G-L23c and G-L23d hand-certified against the signed binary** (they `t.Skip` unsigned, so the standard
runner cannot certify them — a mutation would read as a false green). A degrade-to-open mutation of
`UnsealDEK` (`return wrapped, nil` where it returns `ErrUnsealTamper`):

```
$ go test -tags gate -c -o /tmp/l23m.test ./gates/L2.3/ && codesign --force --sign "$ID" /tmp/l23m.test
$ /tmp/l23m.test -test.run 'TestG_L23[bcd]_' -test.v
--- PASS: TestG_L23b_SESealRoundTrip (0.02s)
--- FAIL: TestG_L23c_TamperFailsClosed (0.01s)
--- FAIL: TestG_L23d_CryptoShred (0.01s)
```

**G-L23b has no mutant** and I am not claiming one. It is the family's anti-vacuity half — without it,
a+c+d are all satisfied by refusing everything — and certifying it needs a wrap-breaking mutation that
would red the whole family indiscriminately. Named as a gap, not counted as coverage.

**Also corrected in the same target:** the zeroize canary (`G-L23e`) and orphan sweep (`G-L23g`) were being
*executed* at `justfile:66` while being *listed* under `unreachable-per-round`. Same mislabel class as the
row itself, one line up. They are now listed where they run.

## 5. F-Q4-1 is not a comment — measured

The builder deferred `run.sh:6` for two reasons. **Reason 1 stands** (acceptance obligation 1 confines the
diff to the banner block; fixing `:6` would have red its own remediation — the 24LOADOUT precedent applied
to itself, and it was right to stop). **Reason 2 is measured false:**

> *"It is a comment, and `docs/04` #5 is that the comment is not the check."*

`scripts/run.sh --help` prints lines 2-30 of the file. I ran it. The stale Wire.swift claim is **printed to
the user**, so it is not a comment — it is an operator-facing string that has become false, which moves it
from the `F-Q3-1` class (a comment nobody reads) to the `24BUNDLE-P2` class (a shipped string that lies).
Two consequences:

1. **The gate now covers the surface**, so a *dead instruction* re-entering via `--help` reds (three
   mutants certify it). What the gate still cannot see is a *false claim* that names no `cd` and no
   `swift` — `:6` is exactly that, and it is why the row is still owed.
2. **`run.sh --help` also leaks source code.** `sed -n '2,30p'` overruns the comment block, so the help
   output ends with `set -uo pipefail`, `root="$(cd "$(dirname "$0")/.." && pwd)"` and a `---- defaults`
   banner. A separate small defect in the builder's file, found while measuring this one. **Not gated** —
   it is outside Q4's property and inventing a gate for it here would be the scope growth `BUILD-QUEUE`
   explicitly forbids for this unit.

Both belong in `OPEN-FINDINGS.md` and I cannot write there. The builder said the same thing about F-Q4-1
(*"It needs an `OPEN-FINDINGS.md` row and I cannot write one"*) and is right; recorded here so the
measurement is not lost with the report.

## 6. 24SRES-P2 — the retraction class now has a mechanical owner

The row left the shape to me: *"gateable as a scan for retracted strings, or an acceptance checklist item
if that is more proportionate."* **Ruling: a gate** (`gates/retraction/`, contract + `G-RET-a`/`G-RET-b`).
A checklist item is prose in a `REVIEW-*.md`, and no prompt reads those files — which is *how the class got
to four instances*, each deferred for an individually good reason.

The convention: a change-log row that retracts a claim also writes

```
RETRACTED "<the exact string>" FROM <path>[, <path>...]
```

Exact substring, case-sensitive, no regex; paths may be files or directories; the declaring `CONTRACT.md`
is excluded from its own sweep, because the change log has to quote what it retracts. Three directives are
now declared in `gates/superd-resolve/CONTRACT.md` (change-log row 5 — no prose there changed).

**State: G-RET-a RED, G-RET-b green.** That is the correct gate-first state, and the RED is `24SRES-P2`
verbatim:

```
core/bundlepath/bundlepath.go:61  still asserts "Byte-identical to Anchors.swift's runDir"
core/bundlepath/bundlepath.go:88  still asserts "byte-identical to the command Anchors.swift composed"
core/bundlepath/bundlepath.go:55  still asserts "an override (scripts/run.sh"
```

**The remaining sweep is three comment lines in the builder's file.** I did not make it — `docs/03` §6:
the reviewer never writes product code, not even a comment, not even a one-line fix to a defect it can
see. `gates/superd-resolve` stays 9/9 green and its 10 mutants untouched; this changes no assertion there.

`gates/retraction/mutants/` is correctly empty until that sweep lands, so `just mutants` now reports
`MISSING mutants for: g` — the same gate-first state the builder correctly predicted for `runsh-banner`
last round, not a regression.

## 7. What the builder was right about

- **Running the LIVE L1.3 observers instead of recording the deferral my contract expected.** Obligation 3
  said `--apply-all` would DEFER `G1.3k`; the builder had Ollama resident and ran them (2/2 and 2/2),
  having committed first so the gates drove HEAD. Stronger than the obligation asked for.
- **The correction it volunteered about its own measurement**: *"`gates/L1.3`'s deterministic set is exactly
  one test"*, so reporting L1.3-green as a discharge of the queue's observer requirement would be the
  green-lie shape. It caught that in its own report before I could, and then ran the live half rather than
  claiming the deterministic one.
- **`H-q4-b-heading`** — refusing to let a gate-green result stand in for a judgement the gate did not
  make.
- **`F-Q4-1`, and the structural point attached to it**: three instances of "a comment that has become
  false", each individually deferred, and *"recorded in a `REPORT-*.md`, it rots, because no prompt reads
  these files."* That argument is why `gates/retraction` exists as of this pass. It was right, and this is
  the fourth time the builder has been right about the reviewer's own work.
- **The `GATES.md` note.** `PROMPT-BUILD.md` §1 names a file this unit does not have. Local convention
  (`gates/superd-resolve` is the same), so no defect — but the flag was correct and cost nothing.

## 8. My own errors, named

1. **The gate was vacuous four ways** (§2). One root cause: I keyed on a spelling instead of on the effect.
   In a unit about stale strings. With a recorded hole that named the risk and did not defend it.
2. **`gq4c-delete-banner`'s self-check was wrong on first write** — it verified the mutation by grepping
   for `.run/address`, which appears on eight non-banner lines, so it reported *"mutation did not apply"*
   over a correctly-applied mutation. A mutant that misreads its own success is `docs/04` #3 inside the
   mechanism built to catch #3. Fixed to key on the banner's own marker; the fix is commented in the file.
3. **`gq4c-drop-log-line`'s perl escaped `\.` as `\\.` inside single quotes** and matched nothing —
   caught by the runner's "FAILED TO APPLY", which is the guard doing its job.
4. **`gates/retraction`'s own syntax example parsed as a live directive** on the first run, and G-RET-b
   flagged it — the anti-vacuity half catching its own author before the gate shipped. Fixed by skipping
   fenced blocks; recorded in the code where it happened.
5. **The `\Q…\E` trap, again**: `\n`/`\t` are not escapes inside `\Q…\E`. It cost a failed apply on
   `g-l23a-software-key-accepted`. It is in the project's memory and I hit it anyway.
6. **`ioreg | grep -q` under `pipefail` returns 141** (SIGPIPE), so my screen-lock detector reported "not
   locked" on a locked box and printed the wrong classification once. A check that silently degrades to
   the less specific message is the same family as everything else in this review. Caught by running it;
   would not have been caught by reading it.
7. **I edited the `justfile` and then ran `--apply-all`, which reverted the edit.** `scripts/mutants.sh`
   restores every dirty non-`gates/` file. The project's memory says *commit first* and I did not; the
   whole `24TRIP-P4` wiring was silently gone from the tree when I went to commit it. Nothing was lost
   because `git status` is a measurement and reading the diff is not optional — but the next reviewer
   should commit before any mutant pass, not after.

## 9. State at the end of this pass

| check | result |
|---|---|
| `go test -tags gate ./gates/... -p 1` | **two FAILs, both intended**: `gates/antipattern` (A03 at the recorded floor **13**, symbol-for-symbol unchanged) and `gates/retraction` (gate-first RED, the builder's sweep is owed) |
| `sh scripts/mutants.sh --apply-all gates/runsh-banner` | **8/8 RED** |
| `sh scripts/mutants.sh --apply gates/L2.3/mutants/g-l23a-software-key-accepted.sh` | **RED** |
| `just tripwire` | **deterministic subset GREEN**. `seal-fails-closed` now runs every round: `4/4 EXECUTED` while the session was unlocked, `UNREACHABLE-THIS-ROUND (screen is LOCKED)` after it locked — never counted as a pass either way |
| `just mutants` | **MISSING mutants for: g** (`gates/retraction`) — gate-first, clears at its acceptance |
| product code written by me | **none** |

**The builder's next unit is the `core/bundlepath/bundlepath.go` sweep that G-RET-a is red on.** It is
three comment lines, and it is the discharge of `24SRES-P2`.
