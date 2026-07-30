# PROVER PASS 46 — 2026-07-30, HEAD `d8b0d2f4`

*Out-of-loop falsifier. Delta since pass 45 (`aafa0190`) = 8 commits: the reviewer's 24COST-P2/P3 +
24STAGE-P8 + CITE-3 acceptance (`e575a185`, 81 mutants) and builder round 11 (the instrument only).*
**No non-gate product `.go` file changed in the range** — `git diff --name-only aafa0190..HEAD` outside
`gates/` and `*.md` is exactly `justfile` and `scripts/mutants.sh`.

Everything below was RUN on the box (Go 1.26.4 darwin/arm64, Darwin 26.5.1). Probes were executed in a
throwaway clone at `/tmp/p46`; the live tree carries only this file and the two appended rows.

---

## Why this pass looks different

With no product delta, §1's "falsify each newly-accepted unit" had one honest target: **the instrument**.
`scripts/mutants.sh` grew 179 lines, the builder's own REPORT says both fixes shipped **UNGATED**, and this
file is the oracle every other verdict in the project rests on — a defect here is a green lie about the whole
suite, not about one unit.

The rest of the pass went to the probes prior passes **named and did not run**. Pass 45's log names three:
the concurrent swap in the destruction path (*"third consecutive pass named and not executed"*),
`24SCRATCH-P1` (*"fourth pass unexamined"*), and the LIVE observers. §2 says an unrun probe class is my
blind spot, not evidence of soundness. Two of the three are executed here; the LIVE observers are executed
too, by defeating the park that hid them.

---

## FINDING 1 — `24MUT-P6` (LOW, INSTRUMENT lane)

### The coverage scanner's STATE MACHINE was upgraded to AST-grade and its ANCHOR left at grep-grade — and the 143/143 validation cannot see the anchor

**Where.** `scripts/mutants.sh:287` (`if (state == "" && line ~ /^func Test/)`) × `:278` (the validation
claim) × `:501-505` (`ngates -eq 0` → `continue` in a multi-gate-file directory).

**The property claimed.** `gate_tests`'s header states the rule it implements: *"a line is a declaration only
if it begins in CODE state"*, and certifies it — *"VALIDATED, not asserted: 143/143 files agree with
go/parser."* The direction that matters is named explicitly in the same header: *"a scanner that mis-tracks
its state SKIPS a real declaration (a false COVER) — the failure this whole mechanism exists to prevent."*

**The effect measured.** I wrote an independent `go/parser` oracle (top-level `*ast.FuncDecl`, `Recv == nil`,
name prefixed `Test` — the property `go test -run` can target, derived from the property and not from the
awk) and ran it against the extracted `gate_tests` function over all 143 `g*_test.go` files:

```
AGREE=143  DISAGREE=0
```

**The 143/143 claim reproduces.** The state machine is sound — I tried to break it on raw strings closing
mid-line, `*/` inside raw strings, backticks inside `//` and `/* */`, `'\''`, `'\\'`, `"a\\"`, and a raw
string containing a backslash immediately before its closing backtick (where an escape-aware scanner would be
wrong and this one is right). None of them moved it off the AST.

The **anchor** is a different question, and the validation cannot reach it. `^func Test` adds an unstated
second condition — *and the declaration begins at column 0* — which is a property of **gofmt**, not of Go.
Two legal, `go test`-targetable declarations that violate it:

| probe | AST oracle | `gate_tests` |
|---|---|---|
| `\tfunc TestIndentedTopLevel(...)` (one tab) | `1  TestIndentedTopLevel` | *(nothing)*, rc 0 |
| `/* gate: … */ func TestSameLinePrefix(...)` | `1  TestSameLinePrefix` | *(nothing)*, rc 0 |
| control: `func TestOrdinary(...)` | `1  TestOrdinary` | `TestOrdinary`, rc 0 |
| control: raw-string decoy (the F-fd-2 shape) | `1  TestRealOne` | `TestRealOne`, rc 0 |

Both are real gates, confirmed with the **same primitive `mutants.sh` itself already owns** (`count_matches`
→ `go test -list`, `:580`):

```
$ go test -tags gate -list 'TestProverAnchor' ./gates/heal/
TestProverAnchorArmB
$ go test -tags gate -count=1 -run '^TestProverAnchorArmB$' -v ./gates/heal/
--- PASS: TestProverAnchorArmB (0.00s)
```

End-to-end through the real check, in `gates/heal` (2 gate files, both bare-`g`, baseline clean —
`all 6 recorded mutant(s) … still apply` / `all gates … have a recorded mutant`, exit 0). Same declaration,
same directory, **no mutant recorded**, one byte of difference:

```
ARM A (control, column 0):   MISSING mutants for: TestProverAnchorArmA        EXIT=1
ARM B (attack, one tab):     all gates in gates/heal have a recorded mutant…  EXIT=0
```

Arm A proves the check works and the probe is in scope; Arm B is a **runnable gate certified by nothing,
reported covered.**

**Why the gate and its mutant both missed it.** Three structural reasons, and the third is the interesting
one.

1. The per-GATE rule is only *reached* for files whose name carries no id (`:435`, `id_evidence`
   short-circuits the rest), and in a multi-gate-file directory the zero-names case falls through to
   `continue` at `:505` with no `missing` entry. The single-file case *is* flagged (`:502`). So the hole is
   in the branch that was widened last round — 21 of 33 gate dirs use the bare `g` id, seven of them
   multi-file.
2. Both instrument fixes shipped **UNGATED** by the builder's own measurement, so no mutant exists to rot.
3. **The validation methodology has the blind spot, not just the code.** Comparing against `go/parser` over
   the existing tree can only ever exercise the state machine, because every file in the tree is gofmt'd —
   there is no anchor-violating file for the oracle to disagree about. A 143/143 run will still print
   143/143 the day the anchor breaks. This is the project's own *proxy-vs-effect* shape one level up: the
   evidence measures the code against a corpus that cannot contain the counterexample.

**Reachability, stated exactly — LOW.** Both constructs are **not gofmt-stable** (measured: `gofmt -l` flags
both; gofmt moves the indented declaration to column 0 and splits the same-line comment). So this needs a
gate file that was authored and never gofmt'd. Nothing in the loop enforces that: `.git/hooks/` holds only
`.sample` files, and `scripts/hooks/gofmt-check.sh` exists with **zero callers** anywhere in the justfile,
scripts or docs. No adversary is required and none is claimed — this is an authoring slip in a file written
by an agent, in the dangerous direction, in the mechanism `docs/03` §3 makes load-bearing for *done*.

**Fix property (for the reviewer, not code).** The gate list is decided by something that *compiles the
package*, not by something that matches a line: `mutants.sh` already has that primitive in `count_matches`
(`go test -list`, which needs no Ollama and no hardware). A scanner that agrees with `go/parser` on a corpus
containing **no** anchor-violating file has not been validated against the anchor — so the gate for this is
a file whose top-level `func Test` is not at column 0, asserted to appear in the enumeration, with *"the
enumeration is a line-anchored match"* as the mutant that must go RED.

---

## FINDING 2 — `24STAGE-P9` (HIGH, REVIEWER lane)

### The destruction checks the directory, closes it, and then re-resolves the same pathname — a concurrent swap destroys operator files OUTSIDE the staging directory and the call reports success

**Where.** `services/knowledge/seal_db.go:131` (`pointedAtDirRefusal(path)`) × `:157` (the check opens the
directory) × `:159` (`_ = f.Close()` — **the descriptor that would have made this safe is discarded**) ×
`:134` (`shredTarget` is then handed a bare pathname) × `:217-223` (`openForWrite`, `t.root == nil` at these
five sites → `os.OpenFile(t.name, …)`) × `:252` (`t.want == nil` → `identityRefusal` returns nil).

**The property claimed.** 24STAGE-P8 landed one round ago to close the ANCESTOR axis. The function's header
states the design: *"SO THE DIRECTORY IS ASKED ABOUT SEPARATELY. It is the one question the final
component's flags cannot carry, and it is asked BEFORE the open below rather than folded into it, because
the two are about different objects and answering them in one call is what left this open for seven
rotations."* Its refusal text asserts the consequence: *"Nothing was overwritten and nothing was unlinked."*

**The effect measured.** Asking separately is exactly what opens the window. The check opens the directory,
learns it is a genuine directory, **closes it**, and the destruction then re-resolves the same name from its
first component — as the code's own error text concedes: *"a pathname is re-resolved from its first
component at every open."* At these five fixed-name sites `root` and `want` are both nil, so neither the pin
nor the identity check is armed.

Fixture: `base/staging/corpus.db` (the plaintext to destroy) and `base/victim/corpus.db` — an operator file
outside staging, classified by no traversal, admitted by nothing. An independent observer re-reads the victim
from the filesystem and can disagree with whatever the call returned.

*Attack arm* (swapper flips `staging` between a real directory and a symlink to `victim`):

```
attempts=26 nil-returns=14 refusals=12 dir-flips=11 fixture-lost-the-plant=26
RACE WON — victim OVERWRITTEN(81 bytes, first byte "\xe5") after attempt 26;
           ShredCorpusFile returned <nil>
```

That left two candidate windows, so I attributed it rather than guessing. `pointedAtDirRefusal` also returns
`nil` for an absent directory *by design* (`:163-164`), and the swapper's rename pair briefly makes `staging`
absent. **Attribution arm** uses `renamex_np(RENAME_SWAP)` (`golang.org/x/sys/unix`, already an indirect
dependency), which exchanges the two entries **atomically** — `staging` is a real directory or a symlink and
never absent, verified by an independent counter in the same run:

```
attempts=4 nil-returns=0 refusals=4 atomic-flips=38 observations-where-staging-was-ABSENT=0
W1 CONFIRMED — staging was never absent, so pointedAtDirRefusal saw a REAL DIRECTORY
               and shredTarget still reached outside it:
               victim OVERWRITTEN(81 bytes, first byte "\v")
```

Five consecutive runs of the attribution arm, and the effect is worse than overwriting:

```
run 1: WON  attempts=1  victim UNLINKED
run 2: WON  attempts=1  victim UNLINKED
run 3: WON  attempts=8  victim UNLINKED
run 4: WON  attempts=6  victim UNLINKED
run 5: WON  attempts=8  victim UNLINKED
```

5/5, within 1–8 attempts, under a second each: **an operator file outside the directory the destruction
validated is overwritten with the shred pattern and its directory entry removed.**

Two distinct honesty failures came out of the same runs:

- In the non-atomic arm, `ShredCorpusFile` returned **`<nil>`** — unqualified success — with the out-of-tree
  file destroyed.
- In the atomic arm the return was non-nil, but the refusal names only the *sidecar* paths and its own text
  says *"Nothing was overwritten and nothing was unlinked"* — in the same returned error whose sibling path
  had just overwritten and unlinked the victim. **A refusal that denies an effect that happened is worse
  than a silent one**, because it is the thing the operator reads.

*Anti-vacuity controls, both measured in the same fixture:*

- **No swapper, 200 ordinary shreds:** victim intact, every call returned nil. The detector is not measuring
  ambient noise, and the fix does not brick the ordinary destruction.
- **Statically symlinked staging dir:** REFUSED, victim intact — **24STAGE-P8 is CONFIRMED still holding.**
  (Note the branch that fires is `openFoundNoDirectory`, not `openRefusedALink`: on macOS
  `O_DIRECTORY|O_NOFOLLOW` on a symlink-to-directory yields ENOTDIR. Both refuse, so the fix is sound; the
  error the operator sees is the "not a DIRECTORY" one.)

**Why the gate and its mutant both missed it.** `gates/zeroize-staging`'s obligation-15 fixture holds the
TIME axis constant — it plants a symlinked ancestor, then calls the destruction. Every axis this saga has
added (extension → TYPE → INODE → FILESYSTEM → COST → TIME → ANCESTOR) has been gated by a fixture that
establishes a *static* state and then asks one question about it, so a defect that only exists *between* two
calls is invisible to all of them by construction. No mutant can red a gate whose fixture never has two
things happening at once. This is the project's own law — *a fix landed at one call site is a hypothesis
about a class* — with the class being **the two calls**, not the two sites: P8 closed the static ancestor and
left the dynamic one, at the same lines, for the same property.

**Reachability and blast radius, stated exactly.** This needs something to rename the staging directory
*while* the zeroize runs; unlike 24STAGE-P8, **no-adversary-required is FALSE here** and I do not claim it.
Candidates that are not an attacker: a second appliance instance, an operator script or backup/sync tool
doing an atomic directory replace under the operator-configured staging base. Graded **HIGH on effect, not
on precondition**, and the grade is offered for adjudication rather than asserted: the effect is
irreversible destruction of data the product never classified, outside the directory it validated, reported
as success or denied by the refusal text; the site is the crypto-shred path, which is `docs/00` §3 substance
and a `PROMPT-PROVE` §3 tripwire area; and it is winnable 5/5 in under a second. If the precondition is
judged to dominate, MED is defensible — that call is Dave's.

Against `docs/00`: the last bullet of §3 is *"The system reports its own truth."* A destruction that unlinks
an unclassified operator file and returns `nil`, or returns a refusal stating that nothing was unlinked, is
that sentence unmet.

**Fix property (for the reviewer, not code).** The directory that was checked and the directory the final
component is resolved through must be **the same object**, not the same name — i.e. the destruction resolves
the final component *through the descriptor the check already holds* (`os.Root`/`openat`), so no window
exists rather than a narrow one. The product already owns this mechanism: `destructionTarget.root` does
exactly it, and is simply nil at these five sites. Gateable by effect, and the project's own recipe for a
race applies — mis-ordering must be self-identifying (an out-of-staging victim whose destruction is
attributable to nothing else) plus a sweep over swap timings, reporting **FIXTURE FAILED** rather than
passing when no attempt was admitted; with *"resolve the final component by name after checking the
directory"* as the mutant that must go RED. Note for whoever writes it: `renamex_np(RENAME_SWAP)` makes the
swap atomic and is what turns this from a flaky fixture into a deterministic one — 5/5 with it.

---

## Re-verifications (executed, not assumed)

- **`24SCRATCH-P1` (MED) — CONFIRMED STILL LIVE at `d8b0d2f4`, four passes on.** The mode half is
  umask-driven, so it is measurable without `hdiutil`. Both arms, one run, umask `0022`:

  ```
  FIRST-PROVISION arm          REOPEN arm (the arm every gate takes)
    work.db      0644            work.db      0600
    work.db-wal  0644  103032 B  work.db-wal  0600
    work.db-shm  0644            work.db-shm  0600
  ```

  The `-wal` size reproduces pass 35's figure exactly. The divergence is unchanged: `seal_db.go:662` sets
  `0o600` on the decrypt arm only, and the first-provision arm lets sqlite create under the umask. The row's
  own honest limit stands — the `noowners`⇒anyone-can-read step remains **reasoned-not-executed** (one local
  account, no passwordless sudo on this host); the `0644` bits are measured and dispositive on their own.
- **Pass 45's four rows are all still live and nothing was closed incidentally.** `core/artefact/read.go`,
  `services/knowledge/staged_read.go`, `services/knowledge/seal_db.go`, `services/inference/ollama.go` and
  `services/guard/content_ollama.go` are all **byte-unchanged** since `aafa0190`.
- **`24STAGE-P8` CONFIRMED FIXED** (static symlinked staging directory refused, victim intact) — see
  finding 2's control arm.
- **`24TRIP-P11` (HIGH, OPEN since pass 31, unactioned ~15 passes) re-confirmed BY EXECUTION.** Two of the
  eight entries it says are wrongly parked were run by hand this pass and are green — see §3 below.

## §3 tripwires — all five discharged this pass

`just tripwire` ran to completion in the clone (exit 0; **not** wrapped in `timeout`, which does not exist on
macOS and would have reported a target that never ran as a clean pass). Deterministic subset GREEN, every
line printing its own observed count.

| tripwire | this pass |
|---|---|
| **Seal fails closed** | GREEN — persistent family `G_L23j/m/n/p` (1/1, 3/3, 2/2, 2/2). The EPHEMERAL SE twins are **unreachable-by-prover**: the screen is locked, so the SEP will not issue a key (1 ran, 3 skipped — a SKIP is not a pass). They are explicitly *not* the shipped family. |
| **Sandbox denies network** | **GREEN, EXECUTED** — `TestG12a_NetworkDeniedByEnforcement` PASS in **0.09s**, by enforcement, on this hardware. `just tripwire` parks it as LIVE-unreachable; that park is wrong and is `24TRIP-P11`. |
| **Provenance never launders** | **GREEN, EXECUTED, both halves** — deterministic `TestG12g_SandboxProvenanceIsComputedOnly` (1/1) *and* the LIVE tier half `TestG13e_MlxLabelledSwapStillRefused` PASS in **1.49s** against real weights. |
| **Record is append-only** | GREEN — surface `G22a`, EFFECT `G22g` (raw DML refused), tamper-evident `G_L22h` (5/5). |
| **No unauthenticated file read on loopback** | GREEN — `TestGStoreI_TraversalTagFailsClosed` (1/1). |

**On the two I un-parked.** The host's `ollama` CLI is a **broken symlink**
(`~/.local/bin/ollama → ~/.local/ollama/Ollama.app/…`, target gone) while the **daemon is up** on
`127.0.0.1:11434` serving `olmo3-instruct:7b`. My first hypothesis — that `G1.3e` declares itself unreachable
on a proxy it does not use — was **wrong**, and I checked before claiming it: the gate genuinely calls
`ollama cp` to stage the model swap, so its precondition is honest. I supplied the missing capability with a
20-line shim implementing only `cp`/`rm`/`list`/`show` against the documented HTTP API (`/api/copy`,
`/api/delete`), smoke-tested both verbs, and the tripwire then ran green. The shim is a prover artefact in
`/tmp`; it changes no product code. Worth recording for the next pass: **a broken CLI symlink is currently
enough to park a `docs/00` §3 tripwire on this box**, and the daemon being up is invisible to that decision.

## Cleared — what I could NOT break

- **C1** The `gate_tests` state machine, against an independently written `go/parser` oracle: 143/143, plus
  raw-string/block-comment/rune/escape adversarial probes including the backslash-before-closing-backtick
  case an escape-aware scanner gets wrong. The F-fd-2 fix is sound; only its anchor is not.
- **C2** The `enumerable_or_refuse` refusals behave as documented (empty arg, missing directory, tree root
  all refuse with exit 2 rather than reporting coverage).
- **C3** The ordinary destruction path is not bricked by 24STAGE-P8's fix — 200 consecutive shreds, all nil,
  no collateral.
- **C4** 24STAGE-P8's static ancestor refusal still fires, and the victim survives it.
- **C5** No path found from the first-provision `0644` modes to a *content* leak the L2.3 canary scan would
  catch — it remains an access-control property that no gate asks about, exactly as `24SCRATCH-P1` records.

## Probe classes run this pass

**New:** *writing an independent oracle for a claim the round validated against its own oracle, then asking
what corpus the validation could not contain* (the 143/143 blind spot — the evidence is sound and cannot see
the anchor) · *separating a scanner's STATE rule from its ANCHOR rule and testing each against the language
spec rather than the tree* · *attributing a won race to ONE of two candidate windows by removing the other
with an atomic primitive* (`RENAME_SWAP`), with an in-run counter proving the removed window never opened ·
*restoring a missing host capability so a parked LIVE tripwire can be executed rather than recorded
unreachable* · *reading a refusal's own text against the effect measured in the same call.*

**Repeated:** two-arm probes with an anti-vacuity control on every claim · executing the previous pass's fix
against the attack it closed (24STAGE-P8) · testing the property a COMMENT asserts (three tested: the
"asked separately" rationale is the defect; the `#nosec` at `:157` is about the directory being examined and
is accurate; the ErrNotExist rationale is unsound for the same reason as the first) · re-measuring an OPEN
row's numbers at the current HEAD rather than assuming it stands.

**Not run, named so the gap stays visible:** the true-OOM regime (still a MISSING CAPABILITY — a bounded VM)
· `24SCRATCH-P1`'s `noowners`⇒cross-uid read (needs a second local account or sudo; **fifth pass**) ·
`gates/D0` `G0.3b`'s no-op synthetic mutant · the EPHEMERAL SE seal twins (screen locked) · the remaining six
`24TRIP-P11` parked entries (I ran two of eight).

## §4b — self-check only

Run LIGHT, and mostly not applicable: **no product unit landed in this range**, so there was nothing new to
trace back to a `docs/00` invariant. `docs/00` was re-read FROM THE FILE first, per §4b, before any judgement.

**Self-check: no drift in my own compression.** My working summary matched the file on every point this pass
leaned on — §3's provenance-never-launders, the passive capture-response and total-scope-under-one-key
decisions of 2026-07-23, sandbox network denial as an enforcement property, §5's no-terminal rule, and the
injection scope being external data rather than the operator's query. Nothing to correct.

Both findings reach `docs/00` without a chain: finding 2 is §3's *"The system reports its own truth"*
(and the crypto-shred bullet) unmet; finding 1 is an instrument row and reaches `docs/03` §3 / `docs/04` #3
rather than `docs/00`, which is the normal and correct shape for the instrument. No new drift candidate.
`24INTENT-Q3` and `24PROVER-P1` unchanged and still OPEN for Dave.
