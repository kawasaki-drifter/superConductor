# REVIEW — 24RET-P1, 24RET-P2, 24TRIP-P5

*Reviewer round at `ab800ea`..`76494d7`. Three `OPEN · REVIEWER` lane rows from prover pass 27, all three
worked. Two of them are defects in the reviewer's own unit; the third is a defect in the reviewer's own
instrument, recurring for the second time in the same list.*

---

## 0. Phase

Not §2's A/B/C/D. `BUILD-QUEUE.md` is exhausted and the newest REVIEW was an acceptance, so there is no unit
to gate and no unit to accept. The live work is `OPEN-FINDINGS.md`'s `REVIEWER`-lane rows — which §1 says to
treat exactly like a frontier unit. Prover pass 27 raised five; the previous round closed `24RUN-P1` and
`24RUN-P2` (`29138c0`) and re-authored two rotted SPINE mutants (`62c58d2`). This round takes the remaining
three.

**Every finding was RE-MEASURED before it was accepted.** A prover row is a report, and a report is not
evidence — the same rule that applies to mine.

---

## 1. 24RET-P1 — the sweep was line-oriented

**Re-measured first,** on a clean `git clone` of HEAD, before touching anything. Restored
`gates/superd-resolve`'s retracted claim into `core/bundlepath/bundlepath.go` (a declared path) byte-for-byte
but wrapped:

```go
	// Byte-identical to
	// Anchors.swift's runDir. That pair is the whole
```

→ `ok superconductor/gates/retraction 0.195s`. Both gates green. The same claim on one line reds correctly.
**The finding is real and the grading is right:** this codebase wraps comments at ~110 columns everywhere, so
wrapping is the normal presentation of a 40-character sentence.

**Fix.** `violations` no longer splits the file into lines. Both sides are normalised first — a leading
comment-continuation marker is stripped (`//` always; `#` and `*` only when followed by whitespace, so a
markdown `**bold**` and a shebang keep their bytes), and every whitespace run including the newline collapses
to one space. A parallel line-index maps a match back to the source line so the failure message still points
where a human will look.

**It removes formatting, not words.** The contract's exact-substring floor and its declared paraphrase hole
are unchanged, and G-RET-a now asserts that: its negative controls carry **a real paraphrase that must still
pass** alongside the wrapped positives.

## 2. 24RET-P2 — `unsweepable` could not fire

**Re-measured first,** same clone: `mv core/bundlepath core/bundlepath2`, retracted claim carried into the
renamed file on **one** line (so P1 was not what was being tested) → both gates PASS. G-RET-a swept a
directory that does not exist and reported clean.

The prover's diagnosis is exactly right and worth restating because it is the interesting part: `unsweepable`
required `live == 0` across a directive's whole path list, and all three live directives name
`gates/superd-resolve` as their second path — **the declaring unit's own directory, which cannot vanish while
the directive inside it exists.** `live >= 1` unconditionally, forever, 3/3.

**Fix.** Per-path, and stricter than "exists": every declared path must resolve to at least one file the scan
would actually read, once the declaring change log is excluded. That one formulation covers all of it — a
renamed-away path, an empty directory, a path that *is* the declaring `CONTRACT.md`, and the prover's second
property (a path that sweeps nothing but the declaration itself) falls out rather than needing its own rule.

Both fixes verified against the reproductions: wrapped claim → `G-RET-a FAILED ... core/bundlepath/bundlepath.go:67`;
renamed path → `G-RET-b FAILED: 3 declared path(s) sweep nothing`.

## 3. 24TRIP-P5 — four deterministic tripwires parked as unreachable

**Re-measured first,** under `-tags gate` alone:

```
TestGGOb_MaxScreeningBlocksUnsafe              rc=0 pass=1 skip=0
TestGGOd_OperationalModeLiftsBlock             rc=0 pass=1 skip=0
TestGGOf_GuardOfflineDegradesVisibly           rc=0 pass=1 skip=0
TestGGOWireB_UnsafeOperatorFacingWithheld      rc=0 pass=1 skip=0
```

All four ran. All four sat under `== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) ==`.

**Fix, first half:** they move into the executed deterministic block with their four mutants named, exactly as
`24MUT-P2` did for `worthalook`. `just tripwire` now executes them every round. The hand-certification note
for the seal moved up with the seal line it explains — it was the one `go test` under the parked heading that
was not an entry, and leaving it there would have forced an exemption list, which is where the next one hides.

**Fix, second half — G0.6, so there is no third occurrence.** The prover proposed gating "no entry under the
heading may print a command whose tags omit `livegate`". I did not build that, because it observes a build
tag, which is a token. A `-tags gate` test *can* be genuinely unreachable — the L2.3 seal family needs a
codesigning identity and an unlocked SEP, and is handled above the heading by classifying itself at runtime
into three distinguishable states. A spelling rule would have forbidden that pattern while proving nothing
about reachability.

So **G0.6 runs them.** Every parked entry that does not declare `livegate` is executed, and the gate reds only
if one of them actually observes something here (a `--- PASS` with no `--- SKIP`). A parked entry that skips or
reds is honestly parked and is left alone. Cost today: 0.73 s, because after the fix there are no such entries
and the synthetic controls carry the proof.

Placed in `gates/D0` — D0 owns the exam's own machinery, alongside G0.2c (`just gates` reads only `gates/`) and
G0.3 (the mutant runner). Recorded in `gates/D0/CONTRACT.md` and `GATES.md`.

---

## 4. Gates changed, and why (`docs/06` §3)

Two frozen units reopened. Both reopens are recorded in the units' own change logs, which is the only
legitimate path.

| unit | change | recorded |
|---|---|---|
| `gates/retraction` | scanner normalised; `unsweepable` per-path; three new negative controls | `CONTRACT.md` rows 1–3 |
| `gates/D0` | **G0.6 added** (a new gate, not a change to a frozen one) | `CONTRACT.md` 2026-07-29 row; `GATES.md` |

`gates/retraction/CONTRACT.md` also gained the amended convention text and a mutant table; the old
*"`mutants/` is empty"* paragraph had become false, which is precisely the defect that unit exists for.

---

## 5. Mutants — the `--apply-all` result, verbatim

`gates/retraction` (4 existing, 3 added):

```
  g-ret-a-claim-survives-in-the-second-declared-path.sh: RED  (gate TestGRetA_... caught it, -tags 'gate'; GREEN before the mutation)
  g-ret-a-claim-walks-back-into-the-implementation.sh: RED  (gate TestGRetA_... caught it, -tags 'gate'; GREEN before the mutation)
  g-ret-a-claim-wraps-across-two-comment-lines.sh: RED  (gate TestGRetA_... caught it, -tags 'gate'; GREEN before the mutation)
  g-ret-b-directive-points-at-a-path-that-does-not-exist.sh: RED  (gate TestGRetB_... caught it, -tags 'gate'; GREEN before the mutation)
  g-ret-b-every-directive-deleted.sh: RED  (gate TestGRetB_... caught it, -tags 'gate'; GREEN before the mutation)
  g-ret-b-one-of-two-declared-paths-is-dead.sh: RED  (gate TestGRetB_... caught it, -tags 'gate'; GREEN before the mutation)
  g-ret-b-path-sweeps-only-its-own-change-log.sh: RED  (gate TestGRetB_... caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`gates/D0` (12 existing, 2 added) — `14/14 RED`, ending:

```
  g06-park-a-deterministic-gate.sh: RED  (gate TestG06_ParkedTripwiresAreGenuinelyUnreachable caught it, -tags 'gate'; GREEN before the mutation)
  g06-park-on-the-index-line.sh: RED  (gate TestG06_ParkedTripwiresAreGenuinelyUnreachable caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`GREEN before the mutation` on every line is `24RUN-P1`'s fix doing its job** — the previous round's baseline
requirement, working on the first pass that used it in anger.

The three new `gates/retraction` mutants are kept **alongside** the originals, not instead of them. The
one-line restoration proves the scan matches at all; the wrapped one proves it survived normalisation. The
all-paths-dead directive proves the vacuity floor; the one-of-two proves the per-path rule. Deleting either
half of either pair leaves a property unobserved, and each mutant says so in its own header.

Both `g06` mutants park a *real* deterministic gate under the heading; the second does it with the command on
the index line, because a scanner written to the recipe's usual two-line layout would be walked around by one
author formatting differently — the `gate/`-singular defect, one directory over.

**Repo-wide state:** `just gates` → every unit `ok` except `gates/antipattern`'s `TestA03_NoTestOnlyExports`,
which is RED on exactly the **13** symbols of the committed governance-precedes-consumer ledger. That is the
expected floor, unchanged by this round. `just tripwire` → deterministic subset GREEN, four guard tripwires
now in the executed list, seal line honestly `UNREACHABLE-THIS-ROUND (screen LOCKED)`.

---

## 6. My own errors, named

1. **G0.6's first draft was defeated by prose.** I matched the heading by its phrase alone. The tripwire
   recipe's own comments quote that phrase while explaining the `24MUT-P2` correction, so the parked block
   started ~100 lines early and the gate reported three **executed** tripwires as offenders. This is the
   `gate/` (singular) shape — a marker that matches a mention of itself — committed inside the gate written to
   stop mislabelling. Fixed by anchoring on the printed heading (`== TRIPWIRES` *and* the phrase), and a
   negative control for that exact evasion now ships with the gate. Recorded in `gates/D0/CONTRACT.md`.
2. **`gates/retraction`'s third negative control tested nothing.** G-RET-a's *"the declaring `CONTRACT.md` is
   excluded from its own sweep"* control re-ran the previous case **verbatim** — identical call, identical
   tree — and its synthetic tree never put the declaring change log inside a declared path, so the exclusion
   it named was never exercised. No mutant could have found it: a duplicated assertion still passes. Found by
   reading my own unit while fixing rows 1–2. The synthetic tree now mirrors the real one (the directive
   declares the declaring unit's own directory, which holds a contract **and** a gate file). Recorded as
   `CONTRACT.md` row 3.
3. **`g06-park-a-deterministic-gate.sh` failed to apply on its first run** — `grep -qF "$anchor"` where the
   anchor begins `-run '...'`, so `grep` parsed it as options. Worth recording for the reason the runner
   printed it: *"That is a bug in the mutant (it misread the source), not in the code."* The runner caught my
   broken mutant and refused the pass. Fixed with `grep -qF --`.
4. **`g-go-wire-b-no-withhold.sh`'s first draft mutated correctly and then failed its own self-check**, so
   the runner reported `FAILED TO APPLY — misread the source` about code it had read perfectly. The check
   counted lines matching a literal leading indent the heredoc had not preserved. A false FAILED-TO-APPLY is
   not harmless: it is a mutant accusing the source, and if I had believed it I would have gone looking for a
   defect in `verbs.go` that was not there. Rewritten to carry the anchor through the environment and test it
   with `perl -0ne index()`, so mutation and verification share one representation.

## 7. What the prover was right about, plainly

All three rows were real, reproduced from their own descriptions, and correctly diagnosed — including the
*reasons* the existing mutants missed them, which is the part I would have got wrong on my own:

- **Both `gates/retraction` mutants were written to the implementation's predicate rather than to the
  contract's failure mode.** `g-ret-b-...-does-not-exist.sh` even *states* the blind spot in its own header
  (*"Both paths must die: `unsweepable()` requires `live == 0`"*) and reds without ever touching the gap. The
  negative controls shared the assumption — single-line bodies on both sides — so the whole anti-vacuity proof
  sat inside the hole. That is a better description of how a reviewer fails than anything in my own notes.
- **`24RET-P1`'s stated counter-argument was offered honestly and is the right call.** The contract does
  declare an exact-substring floor, and a reviewer could have called wrapping a subcase of it. The prover
  graded it a real gap anyway because every byte of the claim is present, in order, inside a declared path.
  I agree, and the fix is written to keep the paraphrase hole open deliberately rather than close it by
  accident.
- **`24TRIP-P5` correctly identified that no mutant can catch a mislabelled index.** That is why the fix is a
  new gate and not a third correction to the list.

One thing it got wrong, stated for symmetry: `24TRIP-P5` says *"All four have recorded mutants and all four
are RED in this pass's full sweep, so the teeth exist — only the observation is missing."* Measured false —
all four were `.md` prose notes. §10.

**And the builder was right in `REPORT-frontier-dry-1562c27.md`'s `H-fd-accepted-units-decay-silently`**: it
flagged, from its own side, that a builder reshaping a producer rots the reviewer's mutants against it and
neither role is told. Two independent rot findings have landed since (`gates/verbs` at `8ca1664`, `g13j` at
`2b6293a`, `SPINE/s1`'s two at `dd51225` — 163 commits dead). Naming a failure mode caused by your own work,
in your own report, is the channel §5 says is load-bearing, and it is producing.

---

## 8. The builder's `## HOLES`, resolved or deferred

From `REPORT-frontier-dry-1562c27.md` (the newest builder report):

| hole | disposition |
|---|---|
| `H-fd-no-lane-left` | **Resolved in kind, not closed.** This round is what it was waiting for: three reviewer-lane rows worked, and `24SEAL-P2`/`24SEAL-P3` remain the next reviewer-first properties before the builder lane refills. Measure-report-stop was the correct output; it still is until those are gated. |
| `H-fd-prover-not-idle` | **Correct and still live.** `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) are unremediated at this HEAD. This round did not touch them. `REPORT-COMPLETION.md` must not be read as a 3-role fixed point. |
| `H-fd-accepted-units-decay-silently` | **Half-closed, and I am saying which half.** `24RUN-P2`'s fix (`29138c0`) made a CI deferral apply-and-restore, so `--apply-all` now catches a mutant that no longer *applies* even where the hardware is absent. What is still missing is that **nothing runs it routinely**: `just mutants` remains `--verify-coverage` only — file existence, not application. **Deferred, with the reason:** a cheap corpus-wide dry-apply mode is new instrument work that no `OPEN` row names, and the previous round has just rewritten this runner twice; adding a third mechanism in the same week is how the instrument acquires an unreviewed seam. The manual substitute ran this round — a corpus-wide `--apply-all` across all 47 mutant-bearing units, result in §9 — and the honest state is that it is manual. |
| `H-fd-locked-screen-rounds` | **Confirmed again this round, unresolved.** `just tripwire` printed `UNREACHABLE-THIS-ROUND (signed, but the screen is LOCKED — the SEP will not issue a key)`. The mechanism reports it honestly, which is all it can do. The conjunction the builder names — locked screen *plus* `24SEAL-P2`'s finding that the line observes the dead ephemeral family anyway — means the seal is currently observed by nothing on an unmanned round. **That is the strongest argument for taking `24SEAL-P2` next,** and I am recording it here rather than in a row I may not edit. |

---

## 9. Corpus rot check

`24RUN-P2`'s lesson is *"a rotted mutant is SILENT — re-run `--apply-all` across ALL units after any runner
change."* I changed no runner this round, but I changed the `justfile` (which two mutants now target) and two
gate units, so the sweep ran anyway across all 47 mutant-bearing units — 265 mutants.

**Result: 46 of 47 units `MUTANT PASS`. One failure, and it was a live regression.**

```
gates/SPINE/s1             rc=1 red=5 failapply=1
  g-s1e: Spotlight was not switched to raw concatenation — mutation did not apply
  g-s1e-raw-concat-forgeable.sh: FAILED TO APPLY
  MUTANT PASS FAILED
```

`62c58d2` (the previous reviewer round) re-authored the rotted `g-s1e` as a **new file**,
`g-s1e-fixed-marker-forgeable.sh`, and left the dead original in the tree. `--apply-all gates/SPINE/s1` has
failed ever since. The corpse is deleted; the replacement carries the identical `.gate` pattern and is RED,
so no coverage is lost. `gates/SPINE/s1` is now `5/5 RED`. **This is the exact failure mode `24RUN-P2` named
— a rotted mutant is silent — reappearing in the commit that fixed the previous instance of it.** Found by
running the sweep, not by reading it.

Everything else clean: `vacuous=0`, `inconclusive=0`, `failapply=0` across the other 46 units. `L1.2`(8),
`L1.3`(9), `L2.4`(13), `compute`(6) and `provision-reopen`(3) report **DEFERRED** livegate mutants — and
because `24RUN-P2`'s fix makes a CI deferral apply-and-restore, those 39 were still proven to APPLY. That is
the half of `H-fd-accepted-units-decay-silently` that is now closed, working on its first real sweep.

## 10. What 24TRIP-P5 turned up that neither of us expected — and where I stopped

Having moved four tripwires into the executed block, I went to check the teeth I had just named in the
recipe. **They were prose.** `g-go-b-max-doesnt-block.md`, `g-go-d-opaccess-still-blocks.md`,
`g-go-f-silent-brick.md` and `g-go-wire-b-no-withhold.md` are markdown files whose entire content is a
description plus *"Certified RED 2026-07-27"*. `--apply-all` cannot run a `.md`; the corpus sweep confirms it
(`gates/guard-output red=5` — the five that had `.sh` siblings).

**24TRIP-P5 states the opposite** — *"All four have recorded mutants and all four are RED in this pass's full
sweep, so the teeth exist — only the observation is missing."* That is the one thing in the row that is
wrong, and it is wrong in the direction that matters: the observation was missing **and** the teeth were
prose. Worth naming precisely because the row is otherwise excellent, and because a prover row is subject to
the same rule as a reviewer report — it is not evidence.

**Why `--verify-coverage` passed the unit.** `verify_coverage` derives a gate file's id as
`basename | sed 's/_.*//'`. Every gate file in `gates/guard-output` is `g_*.go`, so the id is **`g`**, and the
primary match `ls mutants/${id}*` is satisfied by any file starting with `g` — including a `.md`. That is
`24MUT-P2`'s finding in the **primary** branch; the fix that row drove (*"the predicate is a RUNNABLE mutant
… NOT `ls -A`"*) was applied only to the single-gate-file fallback, and its own comment says so.

**Fixed:** all five re-authored as runnable mutants against the implementation — the maximum-depth branch
deleted, the op-access lift deleted, the destination conjunct dropped, the dead-guard return switched to
`Blocked: true`, and `screenAndMaybeBlock`'s withhold flipped to `return false`.
`--apply-all gates/guard-output` → **10/10 RED, each GREEN before its mutation.**

**Not fixed, and named rather than half-done — `24MUT-P3`.** Sixteen `.md` mutant notes remain across nine
units, and **four EXECUTED tripwire lines name teeth that do not exist as a mechanism**:

| tripwire line | named teeth | state |
|---|---|---|
| `record-tamper-EVIDENT (DDL)` → `L2.2/TestG_L22h_` | `g-l22h-verify-noop` | `.md` only |
| `injection-tag-at-ingest` → `L2.4/TestG24i_InjectionTagged` | `g24i-screen-never-tags` | `.md` only |
| `zeroize-crypto-shred (canary)` → `L2.3/TestG_L23e_ZeroizeCanaryScan` | (unnamed) | `.md` only |
| `seal-orphan-scratch-swept` → `L2.3/TestG_L23g_OrphanScratchSwept` | (unnamed) | `.md` only |

Remaining `.md` notes: `L1.3/g13a-query-blind-retrieve`, `L2.2/g-l22h-anchor-revert`,
`L2.3/g-l23e-base64-wal-leak`, `L2.3/g-l23e-plaintext-wal`, `L2.3/g-l23g-noop-sweep`,
`L2.4/g24i-deterministic`, `SPINE/s1/g-s1f-base64-unreadable`, `SPINE/s6/g-s6d-fusion-drops-retriever`,
`operator-runtime/{g-oprt-a-noop-shred, g-oprt-b-engage-noop, g-oprt-b-engage-skips-gatematch}`,
`provision/{g-prov-a-hollow-200, g-prov-a-promote-on-failure, g-prov-b-refresh-nonatomic,
g-prov-c-dark-invents-lockout}`, plus `L1.2/PLAN.md`. Eight of those are LIVE-only units and can be certified
only on the box.

**What I did instead of finishing it, and why.** The four tripwire lines above are now annotated
`PROSE ONLY — no runnable mutant — 24MUT-P3` in the recipe, so the index does not claim a mechanism it does
not have. I did **not** tighten `verify_coverage`'s primary branch, and I want the reason on the record
rather than looking like an omission: the tightening is one line, but its correct form is per-GATE rather
than per-gate-FILE, and a first pass of that analysis flags ~45 gates — most of them green-by-design
anti-vacuity controls that legitimately have no mutant, and one unit (`operator-runtime`) that has no
`.gate` files at all. Landing a stricter invariant whose flags I have not verified, in the same week the
runner was rewritten twice and at the end of a round that has already reopened two units, is how the
instrument acquires an unreviewed seam — which is `24RUN-P1`'s own lesson. **Sized for the next round:
verify the ~45, tighten the primary branch, author the four executed-tripwire mutants, and extend G0.6 to
red when a bracketed `[teeth]` name has no runnable `.sh`** — that last part is the durable version and it
belongs with the mutants, not before them.

## 11. `24RUN-P3` — an interrupted mutant pass leaves the product mutated

**Found by my own mistake, which is why it is worth having.** I ran
`sh scripts/mutants.sh --apply-all gates/guard-output | head -6` to show the first few lines. `head` exits
after six lines, the runner takes SIGPIPE mid-pass, and `git status` afterwards showed:

```
 M services/guard/content.go
-		return ScreenOutcome{Output: content, ContentScreened: false, Degraded: true, ...}
+		return ScreenOutcome{ContentScreened: false, Degraded: true, Blocked: true, ...}
```

`g-go-f-silent-brick`'s mutation — **a dead guard model blocks, i.e. the box bricks silently** — was live in
the product. `restore_tree`'s own comment says *"Used on every path, error or success"*; that is measured
false for signals, and it is false in the silent direction: the next `git commit -a` ships it. Ctrl-C and a
CI timeout are the same path. This is the first thing a mutant runner must never do.

**I wrote the fix and withdrew it, and the withdrawal is the part worth reading.** A
`trap ... INT TERM HUP PIPE` handler calling `restore_tree` fired correctly and repaired nothing — twice.
Under SIGPIPE the handler's restore was handed the runner's own console text as a `git checkout` pathspec
(`error: pathspec 'FAILED' did not match any file(s) known to git`, 34 of them) and as a snapshot filename
(`cp: /var/.../tmp.XXXX/  g-go-f-silent-brick.sh: FAILED TO APPLY ...: No such file or directory`), then
printed **"the tree is restored to its pre-mutation state"** over a tree that was still mutated.

That is `docs/04` #3 wearing the uniform: a repair path that reports success and repairs nothing, inside the
instrument built to catch exactly that. **Shipping it would have been worse than the hazard it fixes**,
because a green "restored" line is precisely what stops anyone running `git status`. So it is withdrawn, and
the reproduction is recorded in `scripts/mutants.sh` at the point a future handler goes, with the interim
rule: *do not pipe this runner into `head`, and check `git status` after any interrupted pass.*

**One piece of it is kept.** Diagnosing the failure showed the real reason it misbehaved: POSIX `sh` has no
locals, and `restore_tree`'s `base`/`sd`/`c`/`p` are global — so a handler calling it while an error path was
already inside it re-entered with `c` half-assigned. The names are now `rt_`-prefixed. That is a pure
alpha-rename, it removes a collision any future handler would hit, and it is verified: `gates/guard-output`
10/10, `gates/D0` 14/14, `gates/retraction` 7/7, `gates/SPINE/s1` 5/5 after the change, tree clean.

**Sized for the next round:** the handler needs its own self-contained restore that touches no shared name
and reads no shared fd, plus an anti-vacuity gate — *kill a pass mid-mutation and assert the tree is
byte-identical to where it started* — which is exactly the kind of thing `gates/D0`'s `g03*` family already
knows how to express.

## 12. Holes I am recording

- **`H-g06-parked-block-must-be-non-empty`.** G0.6 fails if the parked block prints no command at all, because
  a check with an empty input set reports success forever. If every tripwire ever becomes observable every
  round — the best possible outcome — that assertion reds on good news, and the fix is to delete the heading
  and the assertion together and say so in `gates/D0/CONTRACT.md`. The failure message says exactly that.
  Stated so it is not read as a defect when it fires.
- **`H-g06-judges-the-label-only`.** G0.6 observes whether a parked entry is *observable here*, not whether the
  gate behind it has teeth. An entry that skips is left alone, and a skip on this box may be an unlocked-screen
  problem rather than a capability one — the seal block distinguishes those at runtime, and G0.6 does not.
  It closes the mislabelling hole, not the reachability one.
- **`H-ret-normalisation-can-over-join`.** Collapsing newlines means a claim could in principle match across
  two genuinely unrelated adjacent lines. Measured: it does not on this tree (`gates/retraction` green,
  no new violations). If it ever does, the correct response is to reword the retracted claim, not to loosen
  the scan — *"do not widen the check"* became armour over a blind spot once already, so I am stating the
  direction rather than the rule.
