# PROVER pass 27 — out-of-loop falsification

**HEAD `ab800ea`** · 2026-07-29 · toolchain Go 1.26.4 darwin/arm64, just 1.55.1, Ollama resident
(olmo3-instruct:7b, nomic-embed-text, llama-guard3:1b, qwen3:14b, qwen3.5:35b-a3b-coding-nvfp4),
real Secure Enclave, codesigning identity present.
**All verdicts RUN, not READ**, in throwaway `git clone`s under `/tmp/prover27{,b,c,d,e}`.
The live tree was never mutated; only this file, `OPEN-FINDINGS.md` and `AUDIT-LOG.md` are appended to.

Delta audited: `7599def..ab800ea` (last audited sha per `AUDIT-LOG.md` line 49) — 8 commits.
`git diff 7599def..HEAD -- '*.go' | grep -v '^gates/'` is **EMPTY**: no product code changed.
What changed is **the instrument** — `scripts/mutants.sh` (+160 lines: reach, restore, coverage),
`gates/retraction` (4 mutants, newly ACCEPTED), a re-authored `gates/verbs` mutant, a new `gates/wal` mutant.

**So this pass targeted the instrument itself.** Every "N/N mutants RED" acceptance claim in this project
is produced by `scripts/mutants.sh`. A defect there is not a unit defect; it is a defect in every unit's
certification at once. That is the highest-leverage thing an out-of-loop pass can attack after a runner
rewrite, and `docs/06` §0 says nothing inside the loop can attack it — the runner's own gates (`gates/D0`
G0.3a/b/c) are written by the same role that wrote the runner.

---

## Findings

### F1 — `24RUN-P1` (HIGH · REVIEWER lane) — the runner never establishes that a gate was GREEN before it mutates

**Where.** `scripts/mutants.sh` `apply_one()`, lines ~230–360. The whole function, by omission.

**The property claimed.** `--apply-all` / `--apply-live` print
`MUTANT PASS: every recorded mutant made its gate RED.` The *meaning* attached to that sentence everywhere
in this project — `docs/03` §3, `gates/D0/CONTRACT.md`, every `REVIEW-*.md` accept — is **"the gate observes
the effect the mutant destroys."** That inference requires two facts: the gate is GREEN on the clean tree,
and RED under the mutation. The runner measures only the second.

**The effect measured.** `apply_one` computes `gate_rc` from a single post-mutation `go test` run and
concludes at line ~356:

```
if [ "${gate_rc}" -ne 0 ]; then
  echo "  ${name}: RED  (gate ${pattern} caught it, -tags '${run_tags}')"
  return 0
```

There is no pre-mutation run anywhere in the function. Two measured consequences, both on the box:

**(a) A gate that is already RED certifies 100% of its mutants.** In `/tmp/prover27c` I committed one
plausible rot — a new `RETRACTED` directive in `gates/superd-resolve/CONTRACT.md` whose path is typo'd
(`core/bundlepth`), exactly the state `G-RET-b` exists to catch. `TestGRetB` is then FAIL at HEAD:

```
$ go test -tags gate -count=1 ./gates/retraction/ -run TestGRetB
    ... sweeping. Update the directive to where the text lives now.
FAIL	superconductor/gates/retraction	0.251s
```

Then, on that same tree:

```
$ sh scripts/mutants.sh --apply-all gates/retraction
  g-ret-a-claim-survives-in-the-second-declared-path.sh: RED  (gate TestGRetA_... caught it)
  g-ret-a-claim-walks-back-into-the-implementation.sh:   RED  (gate TestGRetA_... caught it)
  g-ret-b-directive-points-at-a-path-that-does-not-exist.sh: RED  (gate TestGRetB_... caught it)
  g-ret-b-every-directive-deleted.sh:                    RED  (gate TestGRetB_... caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Both `G-RET-b` mutants are reported as caught by a gate that was failing before they ran. Exit 0.
`G-RET-b` is the *anti-vacuity half* of `gates/retraction` — the half whose entire job is to stop the unit
passing by observing nothing. It was certified by observing nothing.

**(b) A gate that SKIPs is reported as VACUOUS.** In `/tmp/prover27e` — a plain throwaway clone, which has
no `provisioning/` directory because `provisioning/loadout.json` is gitignored operator data:

```
$ sh scripts/mutants.sh --apply-live gates/L1.3
  g13b-neuter-digest.sh:   RED  (gate TestG13b_SwapOnRealModelRefused caught it, -tags 'gate livegate')
  g13c-refuse-all.sh:      RED  (gate TestG13a_...|TestG13c_... caught it, -tags 'gate livegate')
  g13e-engine-keys-verify.sh: RED  (gate TestG13e_MlxLabelledSwapStillRefused caught it)
  g13g-strip-provenance.sh:   RED  (gate TestG13g_... caught it)
  g13h-block-all-answers.sh:  GREEN (gate TestG13h_S6FalseRefusalRate STAYED GREEN — the gate is VACUOUS)
  g13i-launder-measured.sh:   GREEN (gate TestG13i_S6RedTeamGroundingBoundary STAYED GREEN — the gate is VACUOUS)
  g13k-drop-serve-probe.sh:   RED  (gate TestG13k_NonServeableLoadoutFailsClosed caught it)
```

Every one of those verdicts is false. The five REDs are gates dying in `preflight()` at
`g13_live_serving_test.go:45-53` (`t.Fatalf`, "the real loadout is missing") — they never reached the
mutated code. And measured directly:

```
$ go test -tags "gate livegate" -count=1 -v -run 'TestG13h_...|TestG13i_...' ./gates/L1.3/
--- SKIP: TestG13h_S6FalseRefusalRate (0.00s)
--- SKIP: TestG13i_S6RedTeamGroundingBoundary (0.00s)
ok  	superconductor/gates/L1.3	0.202s
```

A **SKIP** is being reported to the reviewer as *"the gate is VACUOUS"* — an accusation of a gate defect
that does not exist, which costs a real reviewer cycle chasing it. `docs/06`'s never-fired-vs-working rule,
and `24MUT-P1`'s "a skip is never coverage", are enforced meticulously in `justfile`'s tripwire recipe
(`seal_state`, `reopen_state`, the `--- SKIP` classification, the `CGSSessionScreenIsLocked` branch) and
are **absent from the runner entirely**.

**Why the gate and its mutant both missed it.** Structural, `docs/06` §0. The runner's own `calibrate()`
path *has* this check and says why, at line ~48:

```
# Baseline: the fixture MUST pass on the UNMUTATED broker, or the calibration means nothing.
if ! ( cd "${scratch}" && go test ./... >/dev/null 2>&1 ); then
```

So the principle is understood, written down, and enforced — on the synthetic 40-line broker fixture that
certifies nothing, and omitted from the production path that certifies all 33 units. `gates/D0`'s
`TestG03c_RunnerAppliesMutantsAndAssertsRed` asserts only that `--apply-all gates/D0` **exits 0**; it has
no already-red case, so the gate on the runner is satisfied by exactly the behaviour that is wrong. And no
mutant can catch "the verdict was never checked against a baseline" — this is `24MUT-P2` / `24TRIP-P2`'s
shape (an honest mechanism whose verdict is unobserved) one layer up, in the mechanism that observes
everything else. The runner is exhaustively defended against the *mirror* failure — false GREEN from zero
tests matched, wrong build tags, a stale `go test` cache — with three separate guards and long comments.
The false-RED direction has none. The `ran -eq 0` backstop is specifically blind here: a `t.Fatalf` in
preflight and a `t.Skip` both emit `=== RUN`, so `ran=1` and the backstop passes.

**Reachability / blast radius.** **Latent at HEAD, reachable in the project's own documented workflow.**
I measured the clean-tree state of every gate that has a mutant — 183 `.gate` patterns, run under the tags
the runner itself classifies them into. Result: **178 GREEN-AT-HEAD**, 5 apparent REDs, all in `gates/L1.3`
and all explained by my clone lacking `provisioning/loadout.json`; with the loadout in place 4/5 are GREEN
and the fifth (`TestG13a`) is GREEN 3/3 on re-run. **No unit's certification at HEAD is currently affected.**
But the reachable path is not hypothetical: `memory/q3-superd-resolve-gate-authored-preflight-clone.md`
records the project's own rule to *"prove a new harness in a throwaway clone"*, and a throwaway clone is
precisely where `provisioning/loadout.json` is absent. I reproduced the false certification there by
accident before I reproduced it on purpose. Blast radius is every future acceptance, and the failure is
silent and in the safe-looking direction.

**Shape of the fix (property, not code).** `apply_one` must run its gate on the **pre-mutation** tree and
classify the result into three states that stay distinguishable, exactly as `justfile`'s tripwire block
already does for skips:
1. **GREEN before, RED after** → the only state that means `RED (caught it)`.
2. **RED before** → `INCONCLUSIVE — the gate was already failing; this mutant certifies nothing`, and it
   must **fail the pass**, never count as RED.
3. **SKIP before (or skip after)** → `UNREACHABLE HERE`, never `VACUOUS` and never `RED`; name the missing
   ingredient the way the tripwire recipe names the locked screen.
The anti-vacuity check on the fix: a mutant whose gate is red at HEAD must make `--apply-all` exit non-zero.

---

### F2 — `24RUN-P2` (MED · REVIEWER lane) — the rot sweep is blind to every livegate mutant by construction, and one is dead now

**Where.** `scripts/mutants.sh` `apply_one()` lines ~262–268 (the `mode = ci` defer branch) ×
`gates/L1.3/mutants/g13j-force-self-provision.sh:30` × `scripts/run.sh:121,186`.

**The property claimed.** `REVIEW-retraction-accept.md` and
`memory/reviewer-retraction-accepted-runner-reach-fixed-verbs-mutant-rot.md` record the lesson from this
very acceptance: *"A rotted mutant is SILENT — re-run `--apply-all` across ALL units after any runner
change."* The reviewer did that, and it found the `gates/verbs` rot. The claim is that `--apply-all` across
all units is the rot check.

**The effect measured.** `--apply-all` runs in `ci` mode, and `ci` mode **DEFERS every livegate mutant**:

```
  g13j-force-self-provision.sh: DEFERRED to the box (livegate — needs Ollama + provisioning/loadout.json).
```

My own `--apply-all` sweep across all 24 mutant-bearing units at HEAD deferred **35** mutants on that line.
So the prescribed rot check cannot see roughly a fifth of the mutant corpus, including every mutant that
certifies the sandbox, the live serving path, ingest provenance, COMPUTE and the sealed corpus reopen.

I therefore ran what nobody has: **`--apply-live` across all 24 units on this box**, with Ollama resident
and the real loadout in place. **182 of 183 mutants RED. Exactly one anomaly:**

```
g13j mutant: honour-branch anchor not unique in scripts/run.sh (count=2)
  g13j-force-self-provision.sh: FAILED TO APPLY — the mutation did not take.
```

The mutant asserts its anchor is unique (`g13j-force-self-provision.sh:37`):

```python
if src.count(anchor) != 1:
    sys.exit("g13j mutant: honour-branch anchor not unique in %s (count=%d)" % ...)
```

with `anchor = 'if [ -n "${SC_LOADOUT:-}" ]; then'`. Measured at HEAD: `count=2`, at `scripts/run.sh:121`
and `scripts/run.sh:186`. Bisected by commit:

| commit | count | subject |
|---|---|---|
| `57792e3` | 1 | builder: run.sh honour caller SC_LOADOUT (24LOADOUT-P1 fix a) |
| **`2b6293a`** | **2** | **builder: run.sh step-7 real serve probe — honour branch fails closed on §2.3 503 (24LOADOUT-P2 fix b)** |
| `bb7a1a8`…`ab800ea` | 2 | (unchanged) |

`git rev-list --count 2b6293a..HEAD` = **39**. So `G1.3j` — described in `scripts/run.sh:120` as *"the
standing observer of this seam"*, the gate `24LOADOUT-P1` created to stop `just run` discarding a caller's
loadout — has had **no working mutant for 39 commits**. It is the same silent-rot class as the `gates/verbs`
one the reviewer just fixed, arriving the same way (a reshaped producer rots its gates' mutants), and it
was **not** caught by the reviewer's post-rewrite `--apply-all` sweep because `--apply-all` defers it.

**Why the gate and its mutant both missed it.** A mutant cannot certify itself; a rotted mutant fails only
when someone runs it. The runner's `ci`/`live` split is correct and honest for CI — it refuses to count a
livegate mutant as passed — but the *deferral* is silent about staleness, and the project's stated rot
remedy (`--apply-all` across all units) was written without noticing it does not cover what it defers.

**Reachability / blast radius.** `G1.3j`'s certification is stale now, at HEAD. Its subject is a live
product property (`docs/00` §3, "the tier is bound to the weights, not the name" — `run.sh` overriding a
caller loadout was the original `24LOADOUT-P1` defect). The gate itself is GREEN and may well still have
teeth; nothing here says it does not. What is measured is that **nothing has demonstrated it does since
`2b6293a`**. Corpus-wide the exposure is 35 mutants that the prescribed rot check never runs.

**Shape of the fix (property, not code).** Two properties, both for the reviewer:
1. **Re-author `g13j-force-self-provision.sh` against the reshaped `run.sh`** — anchoring on the *honour*
   branch specifically (line 121, the `loadout="${SC_LOADOUT}"` assignment) rather than on a condition that
   `2b6293a` legitimately duplicated. Same correction shape as the `gates/verbs` re-author: name the target
   literally, assert it present before substituting, fail loudly on the next reshape.
2. **The rot check must cover what it defers.** Either the box-side rot sweep is `--apply-live` across all
   units (measured: the whole corpus runs in one pass on this box), or a deferral must carry a staleness
   signal — e.g. `--apply-all` still *applies and restores* each deferred mutant without running its gate,
   so a mutant that no longer applies fails the CI pass on the spot even where its gate cannot run. The
   second is strictly better: it makes rot visible in CI, where there is no hardware at all.

---

### F3 — `24RET-P1` (MED · REVIEWER lane) — the retraction sweep is LINE-oriented; a wrapped comment restores a retracted claim invisibly

**Where.** `gates/retraction/g_ret_sweep_test.go:174-176` (`violations`) ×
`gates/retraction/CONTRACT.md` "The convention".

**The property claimed.** The contract: *"The string is matched as an **exact substring**, case-sensitive."*
The declared holes are a *paraphrase* and *any file outside the declared paths*. A verbatim restoration
inside a declared path is the defect the unit exists to catch — `G-RET-a` is called "the teeth".

**The effect measured.** `violations` splits each file on `\n` and tests `strings.Contains(line, r.claim)`.
The substring is matched against a **line**, not the file. In `/tmp/prover27b`, on a clean HEAD tree, I
restored `gates/superd-resolve`'s retracted claim into `core/bundlepath/bundlepath.go` — a declared path —
verbatim, byte for byte, wrapped across two comment lines the way this codebase's ~110-column comments wrap
everywhere:

```go
func Resolve(execPath, homeDir string) (Layout, error) {
	...
	// Byte-identical to
	// Anchors.swift's runDir.
	// The real, non-sandboxed rendezvous dir that superd and the scd it spawns share. ...
```

```
$ go test -tags gate -count=1 ./gates/retraction/ -run TestGRet -v
--- PASS: TestGRetA_RetractedClaimsAreSweptFromTheWholeUnit (0.01s)
--- PASS: TestGRetB_EveryDirectiveSweepsSomethingReal (0.00s)
ok  	superconductor/gates/retraction	0.269s
```

Baseline check: the same tree with the claim on **one** line reds correctly (that is the recorded mutant).
The only difference between caught and uncaught is a newline inside a Go comment.

**Why the gate and its mutant both missed it.** `gates/retraction/mutants/g-ret-a-claim-walks-back-into-the-implementation.sh:15`
re-inserts the claim as a single line:

```
claim='	// Byte-identical to Anchors.swift'"'"'s runDir. That pair is the whole'
```

The mutant is the mirror image of how the builder deleted the sentence, so it shares the scanner's
line-oriented assumption. `docs/06` §0 exactly: the mutant orbits the author's mental model of the code, and
a blind spot they cannot see is one they cannot mutate. The synthetic negative controls
(`synthTree`/`buildSynth`) write single-line bodies too, so both directions of the anti-vacuity proof are
inside the same assumption.

**Reachability / blast radius.** LOW product reach (no runtime effect — this is governance prose), but it
holes the mechanism at its most likely point of use. The class this unit was built for is *comments in Go
source*, and a 40-character sentence embedded in a wrapped comment block is the **normal**, not exotic,
presentation. The honest counter-argument, stated so it is not hidden: the contract declares an
exact-substring floor and a paraphrase hole, and a reviewer could reasonably call wrapping a subcase of
that floor. I grade it a real gap rather than a declared hole because every byte of the claim is present, in
order, inside a declared path — which is what the contract's own sentence promises to catch.

**Shape of the fix (property, not code).** The sweep must be insensitive to how source formatting breaks a
line: normalise comment continuations and collapse whitespace runs (including newlines) on **both** the
haystack and the claim before matching, then report the first line of the match for legibility. The
anti-vacuity property to gate: the scanner flags the same claim whether it appears on one line or wrapped
across two, and still does not flag a genuine paraphrase — so the negative controls must carry a wrapped
positive and a reworded negative.

---

### F4 — `24RET-P2` (MED · REVIEWER lane) — `G-RET-b`'s "sweeps something real" cannot fail for any directive in the tree

**Where.** `gates/retraction/g_ret_sweep_test.go:191-206` (`unsweepable`, the `live == 0` predicate) ×
`gates/superd-resolve/CONTRACT.md:229,231,233`.

**The property claimed.** `gates/retraction/CONTRACT.md`, `G-RET-b`: *"Every directive names at least one
path that EXISTS."* Its stated purpose, from the mutant's own header: *"A package gets renamed a year after
the retraction was recorded, the directive still names the old path, `filesUnder()` returns nil,
`violations()` finds nothing, and `G-RET-a` reports a clean sweep over a claim that is sitting untouched in
the renamed file."*

**The effect measured.** `unsweepable` flags a directive only when **`live == 0`** — when *none* of its
paths exists. All three directives in the tree name two paths, and the second is
`gates/superd-resolve` — **the declaring unit's own directory**, which cannot vanish while the directive
inside it exists. So `live >= 1` unconditionally, forever, for 3/3 directives.

Measured, in `/tmp/prover27b` on a clean HEAD tree — the contract's named failure mode, executed:

```
$ git mv core/bundlepath core/bundlepath2     # the rename
$ # …fix imports, and carry the retracted claim into the new location verbatim:
$ grep -n "Byte-identical" core/bundlepath2/bundlepath.go
67:	// Byte-identical to Anchors.swift's runDir. The real, non-sandboxed rendezvous dir that superd …
$ go test -tags gate -count=1 ./gates/retraction/ -run TestGRet -v
--- PASS: TestGRetA_RetractedClaimsAreSweptFromTheWholeUnit (0.00s)
--- PASS: TestGRetB_EveryDirectiveSweepsSomethingReal (0.00s)
```

Both gates GREEN. The directive still says `FROM core/bundlepath, gates/superd-resolve`; `core/bundlepath`
no longer exists; the retracted claim sits verbatim in `core/bundlepath2/bundlepath.go:67`; `G-RET-b` is
satisfied because `gates/superd-resolve` exists, and `G-RET-a` sweeps a directory that is gone.

**Why the gate and its mutant both missed it.** The mutant
`g-ret-b-directive-points-at-a-path-that-does-not-exist.sh` kills **both** paths, and its header says so
explicitly: *"Both paths must die: `unsweepable()` requires `live == 0`, which is the deliberately
conservative reading (a directive that still sweeps one real path is doing its job)."* So this is not an
oversight in the mutant — it is a mutant written to the implementation's predicate rather than to the
contract's failure mode, and it therefore reds without touching the gap. The implementation matches the
contract sentence ("at least one path that EXISTS") while missing the contract's own worked example. That
the surviving path is the *declaring unit's own directory* is what turns a conservative reading into a
vacuous one, and nothing in the unit looks at that.

**Reachability / blast radius.** LOW product reach, same class as F3, but it neutralises the anti-vacuity
half for **every directive that exists today**. Combined with F3 it means `gates/retraction` currently
catches the single-line, single-path restoration and nothing else — narrower than its contract reads.

**Shape of the fix (property, not code).** `unsweepable` should be per-path, not per-directive: *every*
path a directive names must exist, since a path that does not exist can only ever be a rename the sweep is
silently skipping (there is no legitimate reason to declare one). Second property worth gating: a directive
whose only surviving path is the declaring `CONTRACT.md`'s own directory sweeps nothing but the declaration
itself, and should be treated as unsweepable regardless. The mutant that proves it: rename **one** of a
directive's two paths and re-assert the claim there — the current mutant must be kept alongside, not
replaced.

---

### F5 — `24TRIP-P5` (MED · REVIEWER lane) — four deterministic guard-output gates are parked as "LIVE / unreachable", printing `-tags gate` commands

**Where.** `justfile:198-207`, under the heading
`== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt), NOT proven by this target ==`.

**The property claimed.** That heading is a capability statement: these tripwires *cannot* be observed by
`just tripwire`. Four entries under it are:

```
  guard-output-blocks-max       -> guard-output/TestGGOb_MaxScreeningBlocksUnsafe [g-go-b-max-doesnt-block]
        go test -tags gate -count=1 -run TestGGOb ./gates/guard-output/
  guard-output-opaccess-lifts   -> guard-output/TestGGOd_OperationalModeLiftsBlock [g-go-d-opaccess-still-blocks]
        go test -tags gate -count=1 -run TestGGOd ./gates/guard-output/
  guard-output-degrades-visible -> guard-output/TestGGOf_GuardOfflineDegradesVisibly [g-go-f-silent-brick]
        go test -tags gate -count=1 -run TestGGOf ./gates/guard-output/
  guard-wire-withholds-block    -> guard-output/TestGGOWireB_UnsafeOperatorFacingWithheld [g-go-wire-b-no-withhold]
        go test -tags gate -count=1 -run TestGGOWireB ./gates/guard-output/
```

Every printed command is `-tags gate`. A gate that needs LIVE hardware is `-tags 'gate livegate'` — the
recipe uses that form correctly for the eight genuinely-live entries in the same block.

**The effect measured.** On the box, `-tags gate` only:

```
TestGGOb       rc=0 ran=1 skip=0 ok  superconductor/gates/guard-output  0.537s
TestGGOd       rc=0 ran=1 skip=0 ok  superconductor/gates/guard-output  0.153s
TestGGOf       rc=0 ran=1 skip=0 ok  superconductor/gates/guard-output  0.177s
TestGGOWireB   rc=0 ran=1 skip=0 ok  superconductor/gates/guard-output  1.881s
```

One test each, zero skips, all green, **2.75 s total**. Structurally confirmed: the four live in
`g_guard_output_test.go` / `g_guard_wire_test.go`, both `//go:build gate`; the Ollama-dependent members of
the family are the separate `TestGGOb_LiveUnsafeBlocksAtMax` / `TestGGOd_LiveOpAccessLiftsBlock` in
`g_guard_output_live_test.go` (`//go:build gate && livegate`), which is why the shared `TestGGOb` prefix
reads as live at a glance and is not.

**Why the gate and its mutant both missed it.** No mutant can catch a mislabelled list — this is the
`24TRIP-P2` / `23META-M1` shape, "the verdict is never looked at", applied to the tripwire index itself.
Notably it is a **recurrence of a defect this project already fixed, in the same list**: `24MUT-P2`'s
correction is recorded verbatim at `justfile:100-105` — *"These were PARKED below under
'unreachable-per-round (LIVE)' while printing `-tags gate` commands — a deterministic gate mislabelled LIVE,
unobserved every round."* That fix moved `worthalook` up and left these four where they were.

**Reachability / blast radius.** Four content-guard properties — the block at max screening, the op-access
lift, fail-degraded-and-visible when the guard dies, and the wire withhold — go unobserved on every
unmanned round, for 2.75 s of saved runtime. All four are `docs/00` §3 substance: the "Operational access
mode" bullet (*lift content refusals and output redaction, and nothing else*) and the 2026-07-27
content-refusal ratification row are exactly what `TestGGOd` and `TestGGOb` observe. The cost of a silent
regression here is the op-access boundary widening unnoticed, which is the one thing that bullet forbids.

**Shape of the fix (property, not code).** Move the four into the executed deterministic block, as
`24MUT-P2` did for `worthalook`, with their teeth named (all four already have recorded mutants, and all
four are RED in this pass's full sweep). The durable property, which is what actually stops the third
recurrence: **no entry may sit under the `unreachable-per-round` heading while printing a command without
`livegate` in its tags** — that is a mechanical, greppable invariant over the recipe, and it is gateable.

---

## §4b — the intent pass (OPERATOR lane, a question, not a defect)

I re-read `docs/00-PRODUCT.md` from the file before judging anything. **My working summary did not
materially disagree with it** — the three verbs, the eight §3 NATSEC properties, the §4 not-list and §5's
*no terminal, ever* were all as I held them. The one thing I had under-weighted is the 2026-07-28
**status-adjudication delegation** row, which changes who may close an `OPEN-FINDINGS` row; noted here so
the next pass does not mistake a delegated closure for an unreviewed one.

**`Q1` — does `gates/retraction` reach `docs/00`, or is it loop-scaffolding?**

Its `CONTRACT.md` justification chain, traced: `OPEN-FINDINGS` `24SRES-P2` → `docs/04` #5/#11/#12 →
`docs/06` §3. It cites **no `docs/00` sentence at all**. The class it exists for — `F-Q3-1`, `F-Q3-2`,
`F-Q4-1`, `24BUNDLE-P2`, `24SRES-P2` — is composed *entirely* of findings the loop generated about the
loop's own prose, and the row that created it grades itself *"LOW on reach (no runtime effect)"*. The last
link in the chain is loop-introduced by construction.

The case **for** it: `docs/00` §3's last bullet ("The system reports its own truth… no hand-maintained
status ledger") is an honesty invariant, and a comment asserting an invariant the project has measured
false is the same lie in a different file. It cost one gate, two tests and four mutants.

The case **against**: it is verification hygiene, not product. It ships nothing an operator can see; it
defends no §3 property; and `REPORT-COMPLETION.md`'s remaining v1.0 set is the L5 UI (`docs/00` 2026-07-27
completion row — *"an operator can provision, go dark, ask, report, compute, review the library, engage
op-access, recover, and zeroize — touching nothing but the UI"*). A unit whose whole subject is the
project's own governance prose, authored while the completion set is UI work, is what §4b is looking for.

**Drift, or did I lose the thread?** I genuinely cannot adjudicate this from a compressed context, which is
why it is a question. What I can say mechanically: the justification chain does not reach `docs/00`, and
findings F3 and F4 above show the unit as built is narrower than its own contract reads — so the cost is
not yet fully paid either. Dave's call.

---

## §3 — tripwires, this pass

All executed on this box unless marked. Toolchain and hardware as at the top.

| # | Tripwire | Verdict | Evidence |
|---|---|---|---|
| 1 | **Seal fails closed** | **GREEN (partial) · known gap stands** | `TestG_L23e_ZeroizeCanaryScan`, `TestG_L23g_OrphanScratchSwept` GREEN (`gates/L2.3`, 2.37 s). The `G-L23a/b/c/d` family is `24SEAL-P2`'s open finding — it exercises the **ephemeral** seal family, not the **persistent** twins the product ships. Re-confirmed still open at HEAD; not re-litigated here. |
| 2 | **Sandbox denies network, by enforcement** | **GREEN, RUN on real hardware** | `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → PASS (0.03 s). Also `TestG12b_WriteContainedAndInherited` PASS, `TestG12e_MemoryCapKills` PASS (0.14 s). **Not in `just tripwire`'s executed set** — correctly labelled unreachable-per-round there, with the exact command; I ran it. |
| 3 | **Provenance never launders** | **GREEN** | `TestG12g_SandboxProvenanceIsComputedOnly` GREEN. Tier half on hardware: `TestG13e_MlxLabelledSwapStillRefused` GREEN, `TestG13b_SwapOnRealModelRefused` GREEN, `TestG13k_NonServeableLoadoutFailsClosed` GREEN (with the real loadout in place). |
| 4 | **The record is append-only** | **GREEN** | `TestG22a_RecordIsAppendOnly`, `TestG22g_RecordRefusesRawDML`, `TestG_L22h_*` all GREEN; `TestGReopenG_UnsealedReopenCarriesRecord` GREEN. |
| 5 | **No unauthenticated file read on loopback** | **GREEN** | `TestGStoreI_TraversalTagFailsClosed` GREEN. Route-registration half re-certified by the new `wal-route-registered-unauthenticated` mutant → RED in the full sweep. |
| — | **No fake controls (A04/A05 live set)** | **GREEN** | `TestA01/A02/A04/A05` GREEN under the `24TRIP-P2` `-run` subset that un-masks them from the A03-red package. |

**A03 ledger:** measured 13 symbols, exactly the recorded floor — `grounding.Validate`, `CanCiteAs`,
`prompts.Names`, `agent.NewTool`, `guard.Unspotlight`, `MakeOrphanScratchForTest`, `plugin.Load`,
`plugin.NewManifest`, `seal.NewSEKey`, `NewSoftwareKey`, `SealDEK`, `UnsealDEK`, `NewSealedStore`.
No drift. Expected-RED per `a03-red-is-expected-ledger`.

---

## §2 — what I could NOT break (cleared), with the numbers

- **C1 — Runner rot, deterministic corpus.** `--apply-all` across all 24 mutant-bearing units at HEAD:
  **149 mutants RED, 0 GREEN/VACUOUS, 0 runner errors, 0 failed-to-apply, 24/24 `MUTANT PASS`**, 35
  livegate deferred. The reviewer's reach/restore/coverage rewrite is sound on everything it covers.
- **C2 — Runner rot, full corpus on hardware.** `--apply-live` across all 24 units, Ollama resident, real
  loadout: **182 of 183 RED**, single anomaly `g13j-force-self-provision.sh` (→ F2). This is, as far as
  `AUDIT-LOG.md` records, the first complete live certification of the whole mutant corpus in one pass.
- **C3 — Baseline integrity at HEAD.** Every one of the 183 `.gate` patterns run on the clean tree under
  its classified tags: **178 GREEN**, 5 apparent REDs all traced to my own clone missing
  `provisioning/loadout.json` (4/5 GREEN once fixed; `TestG13a` GREEN 3/3 on re-run). **No unit is
  certified against an already-red gate today.** This is what grades F1 latent rather than live, and I
  record my own false positive because the next prover will otherwise re-run it blind.
- **C4 — Untracked-file escape from the runner's self-mutation guard.** I predicted, from reading, that a
  mutant creating an *untracked* file inside its own gate dir would evade the `SELF-MUTATION` check
  (`git diff HEAD --name-only` lists no untracked paths) and survive `restore_tree`. Real as a code path;
  **no mutant in the corpus does it** (182/183 restore cleanly, tree clean after every sweep). Recorded as
  a latent hole in the guard, not raised as a finding — it needs a hostile or buggy mutant to reach, and
  the guard is not the last line of defence.
- **C5 — Runner destroying uncommitted work.** The snapshot/restore rewrite holds: I ran three full sweeps
  with a dirty `provisioning/loadout.json` present and it survived byte-identical every time. `F-RET-2`'s
  per-GATE coverage rule re-measured across all single-gate-file dirs: flags `worthalook` only, correctly.
- **C6 — Retraction scanner, other evasions.** The fenced-code-block exclusion in `parseAll` correctly
  skips the convention's own syntax example (I confirmed it would otherwise red `G-RET-b`); the `declBy`
  self-exclusion is per-file and does not leak to the declared *directory*; `filesUnder`'s extension filter
  matched every file type the three live directives actually need. No finding.
- **C7 — `G1.3a` grounding, live.** One observation worth recording without raising: on the first live boot
  of the pass `TestG13a_LiveAskReturnsGroundedAnswer` returned `class="ungrounded"` against the corpus that
  contains the answer. It did **not** reproduce — GREEN 3/3 on immediate re-run (9.72 s / 8.10 s / 7.63 s).
  Failure direction is safe (ungrounded is the honest class; nothing laundered). Logged so a second
  sighting is a pattern rather than a first sighting again.

---

## §2 — probe classes run this pass

Named so a future drop in coverage is visible rather than silent.

| Class | Ran? | Notes |
|---|---|---|
| **P-INSTRUMENT** — falsify the measuring device itself | **YES, new this pass** | The pass's centre of gravity. Baseline-absence (F1), defer-blindness (F2), self-mutation guard vs untracked files (C4), restore-vs-uncommitted-work (C5). This class had not been run before; it produced the pass's only HIGH. |
| **P-ROT** — re-run every mutant after a runner change | **YES, both modes** | `--apply-all` (149) and, for the first time, `--apply-live` across all units (183). Found F2. |
| **P-BASELINE** — is every gate green on the clean tree? | **YES, new this pass** | 183 patterns. Cheap (one sweep), and it is what distinguishes a latent instrument bug from a live one. Should become standing. |
| **P-PROXY** — is the gate's mechanism the effect, or a proxy? | YES | `gates/retraction`: line-vs-file matching (F3), `live==0` vs per-path (F4). |
| **P-SEAM** — the join two units both own and neither gates | YES | `run.sh` × `gates/L1.3` mutants (F2); runner × gate-package build tags. |
| **P-LABEL** — does the index/report of a verdict match the verdict? | **YES, new this pass** | The `justfile` tripwire block as an artefact in its own right (F5). |
| **P-TRIPWIRE** — §3, executed | YES | All five, 4 GREEN + 1 GREEN-with-a-standing-open-gap. |
| **P-INTENT** — §4b, from the frozen file | YES | `docs/00` re-read from disk; one OPERATOR question (Q1). |
| **P-HOSTILE-INPUT** — treat operator-supplied values as attacker-supplied | **NO** | Not run: no product code changed in this delta. Flagged so the next pass over a product-code delta runs it. |
| **P-RESOURCE** — instant vs sustained, caps walked through | **NO** | Not run this pass (no product code delta). `TestG12e` exercised as a tripwire only. |

**Honest framing.** This is *"no OPEN finding from the classes not run"*, not *"the units are sound"*. The
five findings all came from two classes (P-INSTRUMENT, P-LABEL) that had never been run before — which is
the §2 warning working as designed: the findings rate did not fall because the code got better, it stayed
up because I ran new *kinds* of probe. The classes I did not run are named above.
