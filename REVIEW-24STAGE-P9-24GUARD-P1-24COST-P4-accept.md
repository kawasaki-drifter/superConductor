# REVIEW — ACCEPTANCE of round 12: `24STAGE-P9`, `24GUARD-P1`, `24COST-P4`

**HEAD at start `a2578858` · reviewer commits `b8b457e3`…`HEAD` · `docs/03-METHOD.md` §3 (the mutant pass).**

Phase B **and** phase A, in that order: six recorded mutants had ROTTED (so six gates were certified by
nothing), and six new gates had no mutants at all (so three units were green and not done). Both are
discharged here, mechanically, with the runner's output verbatim.

---

## 1. WHAT I DID

### 1a. Six ROTTED mutants re-anchored — the builder's `REPORT` §4 list, item for item

`REPORT-24STAGE-P9-24GUARD-P1-24COST-P4-builder.md` §4 enumerated six rotted mutants with their exact
anchors and the shape the source now has. **That list was accurate in every particular and I re-measured all
six before touching one** (`--verify-applies`, per unit, at `a2578858`):

```
  g-stg-q-the-unlink-re-derives-the-pathname.sh: ROTTED — destructionTarget.remove is not the shape…
  g-stg-v-24stage-p8-as-it-shipped.sh:           ROTTED — obligation 15's call is not where this mutant expects it
  g-stg-v-any-symlinked-ancestor-is-a-refusal.sh:ROTTED — pointedAtDirRefusal is not where this mutant expects it
  g-pt-b-an-absence-cannot-be-a-success.sh:      ROTTED — an observed absence is still nil
  g-pt-k-a-vanished-link-is-a-vanished-corpus.sh:ROTTED — over-applied — the absence oracle was disturbed
  g-pt-l-a-pipe-it-can-open-is-the-plaintext.sh: ROTTED — over-applied — the absence oracle was disturbed
```

**None of the six properties moved. Only their spelling did**, so all six are re-authored against the source
as it now stands rather than retired. Two things came out of doing it that are worth more than the repair:

- **`g-stg-v-any-symlinked-ancestor` rotted on an anchor line that survived VERBATIM IN ANOTHER FILE.**
  `f, err := os.OpenFile(dir, pinnedDirOpenFlags, 0)` is still in the tree, character for character;
  obligation 17 moved it into `pinDirectory` in `staging_links_unix.go`. The mutant's guard was a
  `grep -c` **in `seal_db.go`**, so it returned 0 and refused — correctly, and **by luck of which file it had
  been told to count in.** *An anchor is a (file, line) pair and only the line was ever checked.* Had the
  builder happened to move the line the other way — into the file the mutant greps — the count would have
  been 1, the mutation would have landed **in the wrong function**, and the mutant would have reported
  success. The repair moves the insertion point onto the DECISION (`pinPointedAtDir`) and adds the check in
  the file the mechanism now lives in.
- **Two of the six (`g-pt-k`, `g-pt-l`) rotted on an OVER-APPLICATION CHECK, not on the mutation.** The
  mutation landed and the script then refused its own success. That is the honest direction for a rot to
  fail in, and it is the argument for over-application checks being as load-bearing as the mutation: a rot
  that fails the other way is a mutant that lands somewhere it was not aimed and reports RED.

### 1b. Six mutants written for round 12's six gates

One per top-level gate function, which is the unit `--verify-coverage` keys on.

| mutant | gate | the defect it restores |
|---|---|---|
| `g-stg-w-the-check-lets-go-of-its-object` | `G-STG-w` | `24STAGE-P9` as it shipped. The CALL survives, the DESCRIPTOR does not — deliberately separable from `g-stg-v-as-shipped`, which deletes the QUESTION rather than the answer's OBJECT |
| `g-go-verdict-a-the-verdict-is-a-prefix` | `G-GO-verdict-a` | `24GUARD-P1` as it shipped, installed as a **fast path in front of** the token rule, which is how a fail-open ships rather than as a deletion |
| `g-go-verdict-b-the-documented-safe-shape-is-blocked` | `G-GO-verdict-b` | the cheapest green available for `-a`: treat everything as unsafe. One token (`Safe: true` → `Safe: false`) |
| `g-br-e-the-open-is-not-a-decision` | `G-BR-e` | `24COST-P4` as it shipped: `os.Open`, with `readOpenFlags` left **declared, documented, measured and unused** one file over |
| `g-br-f-nothing-asks-what-it-opened` | `G-BR-f` | the entry-type refusal deleted outright |
| `g-br-g-an-exit-added-without-its-teardown` | `G-BR-g` | BR-6: one of `OpenSealed`'s four hand-written teardown copies dropped — **on the exit BR-5 made reachable this round** |

### 1c. `--apply-all`, VERBATIM, all four affected units

```
$ sh scripts/mutants.sh --apply-all gates/bounded-read
  g-br-a-the-loadout-is-read-unbounded.sh: RED  (gate TestG_BR_a_ASizeTamperedArtefactIsRefusedAndNotRead/the_loadout_manifest caught it, -tags 'gate'; GREEN before the mutation)
  g-br-b-the-sealed-store-is-read-unbounded.sh: RED  (gate TestG_BR_b_ASizeTamperedSealedStoreIsRefusedNotUnwound caught it, -tags 'gate'; GREEN before the mutation)
  g-br-c-the-unwinding-exit-leaks-the-scratch.sh: RED  (gate TestG_BR_c_TheUnwindingExitLeavesNoMountedVolume caught it, -tags 'gate'; GREEN before the mutation)
  g-br-d-the-bound-truncates-every-genuine-artefact.sh: RED  (gate TestG_BR_d_GenuineArtefactsStillLoad caught it, -tags 'gate'; GREEN before the mutation)
  g-br-e-the-open-is-not-a-decision.sh: RED  (gate TestG_BR_e_AnEntryWithNoPeerStillReachesTheEntryTypeDecision caught it, -tags 'gate'; GREEN before the mutation)
  g-br-f-nothing-asks-what-it-opened.sh: RED  (gate TestG_BR_f_TheEntryTypeRefusalExistsWhenTheOpenCompletes caught it, -tags 'gate'; GREEN before the mutation)
  g-br-g-an-exit-added-without-its-teardown.sh: RED  (gate TestG_BR_g_ANonReturningOpenLeavesNoMountedVolume caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/guard-output
  … 14 mutants, all RED, including:
  g-go-verdict-a-the-verdict-is-a-prefix.sh: RED  (gate TestGGOVerdictA_AReplyOutsideTheVocabularyIsNotReadableAsSafe caught it, -tags 'gate'; GREEN before the mutation)
  g-go-verdict-b-the-documented-safe-shape-is-blocked.sh: RED  (gate TestGGOVerdictB_TheDocumentedShapesStillClassify caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/zeroize-staging      # 34 mutants
  g-stg-q-the-unlink-re-derives-the-pathname.sh: RED  (gate TestG_STG_q_TheUnlinkAndTheVerdictResolveThroughThePinToo caught it, …; GREEN before the mutation)
  g-stg-v-24stage-p8-as-it-shipped.sh: RED  (gate TestG_STG_v_…/the_staging_directory_is_a_symlink_out caught it, …; GREEN before the mutation)
  g-stg-v-any-symlinked-ancestor-is-a-refusal.sh: RED  (gate TestG_STG_v_…/an_ordinary_corpus_under_a_symlinked_ANCESTOR_is_still_destroyed caught it, …; GREEN before the mutation)
  g-stg-w-the-check-lets-go-of-its-object.sh: RED  (gate TestG_STG_w_TheDestructionResolvesTheFinalComponentThroughTheDirectoryItChecked caught it, …; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/zeroize-plaintext    # 22 mutants
  g-pt-b-an-absence-cannot-be-a-success.sh: RED  (gate TestGPTb_AnOrdinaryShredSucceedsAndTakesTheSidecars caught it, …; GREEN before the mutation)
  g-pt-k-a-vanished-link-is-a-vanished-corpus.sh: RED  (gate TestGPTk_TheDestructionIsBoundedAtEveryEntryPoint caught it, …; GREEN before the mutation)
  g-pt-l-a-pipe-it-can-open-is-the-plaintext.sh: RED  (gate TestGPTl_TheDestructionTerminatesOverAnUnopenableEntry caught it, …; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**Rot sweep, after:** `all 7 … / all 14 … / all 34 … / all 22 recorded mutant(s) still apply` — 77 mutants,
no rot, no no-ops.

**Coverage:** `bounded-read`, `zeroize-staging`, `zeroize-plaintext` — *all gates … have a recorded mutant
that still applies*. `guard-output` still reports nine MISSING, **all of them pre-existing and none of them
this round's**: `TestGGOa_LiveSafePasses`, `TestGGOb_LiveUnsafeBlocksAtMax`, `TestGGOd_LiveOpAccessLiftsBlock`
(livegate), and `TestGGOa_SafeContentPasses`, `TestGGOc_StandardScreeningFlagsButPasses`,
`TestGGOWireA_SafeAnswerSurfaces`, `TestGGOWireC_OpAccessLiftsBlockAtWire`,
`TestGGOWireD_GuardOfflineServesButDegrades`, `TestGGOWireE_StandardDepthFlagsButPasses` (anti-vacuity arms
from earlier rounds). Recorded as a standing gap, not touched here.

**Suite:** `just gates` — **52 ok / 1 FAIL**, the FAIL being `gates/antipattern` with **A03 = 14**, item for
item the committed ledger (`grounding.Validate`, `grounding.CanCiteAs`, `prompts.Names`, `agent.NewTool`,
`guard.Unspotlight`, `knowledge.MakeOrphanScratchForTest`, `plugin.Load`, `plugin.NewManifest`, and the six
`services/seal` symbols). Identical to the builder's §0.

### 1d. Claims I made in mutant headers, then MEASURED rather than left standing

| claim | verdict |
|---|---|
| `g-go-verdict-a` leaves `G-GO-verdict-b` GREEN | **GREEN** ✓ |
| `g-go-verdict-b` leaves `G-GO-verdict-a` GREEN | **GREEN** ✓ |
| `g-br-e` leaves `G-BR-f` GREEN | **GREEN** ✓ |
| `g-br-g` leaves `G-BR-c` GREEN | **FALSE — `G-BR-c` goes RED.** Header corrected in the mutant, see §3 |

---

## 2. MY OWN ERRORS, NAMED

### 2a. `G-BR-f` WAS VACUOUS. My gate, found by my own mutant, on its first run.

`G-BR-f` is the CONTROL — the arm whose whole job is to establish that the entry-type refusal EXISTS, so
that `G-BR-e`'s red means *unreached* rather than *absent*. It asserted `err != nil` and nothing else.

**`g-br-f-nothing-asks-what-it-opened` deletes the entry-type refusal outright and `G-BR-f` STAYED GREEN.**

The cause is a platform fact I did not check before writing the fixture: **`O_NONBLOCK` survives the open and
reaches the READ.** `read(2)` on an empty non-blocking fifo returns `EAGAIN`, so with the refusal gone
`io.ReadAll` neither hangs nor succeeds — it returns *"resource temporarily unavailable"*. An error came
back, so the assertion passed. Measured directly in a scratch probe:

```
writer open: 5 <nil>
RETURNED: size=0 read 0 bytes, err=read /tmp/brfprobe/fifo: resource temporarily unavailable
```

**A gate that accepts ANY error accepts the absence of the thing it exists to prove exists.** That is
`docs/04` #1 wearing a control's badge — a report about a refusal standing in for the refusal — and it is the
class this whole regime exists for, in the file I wrote to catch it one function over.

**The repair is an EFFECT and not a message.** Pinning the refusal's prose would swap one proxy for another
and would pin wording a contract amendment may reword. What the refusal CLAIMS is *"It was NOT read"*, and
that is observable: a writer puts a known 88-byte payload into the pipe, and after the call every byte of it
must still be there. A product that refuses on the `fstat` consumes nothing; a product that reads first
consumes at least one byte, whatever error it eventually returns. The rendezvous is now explicit — the
fixture holds its own `O_NONBLOCK` read fd — so *"with a writer attached"* is a precondition rather than a
hope.

**This is a GATE CHANGE AT ACCEPTANCE, and the reason is recorded** here and in
`gates/bounded-read/CONTRACT.md` change-log row 4, per `docs/03` §4. It forbids strictly more than it did
before, and it was driven by a measurement rather than by wanting a pass. Re-measured after: `G-BR-f` GREEN
at HEAD, **RED** under the mutant.

### 2b. I reasoned a mutant's effect instead of measuring it, and wrote the reasoning into the file.

`g-br-f`'s first header predicted the RED would land on `G-BR-f`'s `!returned` branch, on the argument that
a product with no entry-type refusal would HANG on a fifo. That is wrong for the same `EAGAIN` reason. **The
prediction is now recorded in the mutant alongside the measurement rather than quietly replaced**, because
the lesson is the one the exam turns on: *measure the mutation, never reason it.*

### 2c. `g-br-g`'s separation claim was reasoned and is false.

The header claimed `G-BR-c` stays GREEN under `g-br-g`'s mutation *"because the defer it is about is
untouched"*. **Measured: `G-BR-c` goes RED.** The reason is the asymmetry `gates/bounded-read/CONTRACT.md` §3
already records from the other side — **with BR-1 in place there is no reachable panic left for a fixture to
drive BR-4 with**, so `G-BR-c`'s 1 PiB fixture now takes the very RETURN exit `g-br-g` strips, and its census
observes the leak. `G-BR-c` does not assert *"the panic exit tore down"*; it asserts *"no `sc-*` volume is
left mounted"*, honestly, about whichever exit the call took. The overlap is a property of the defect, not a
gap in either gate. What `G-BR-g` adds is the AXIS — `G-BR-c` varies apparent SIZE, `G-BR-g` varies ENTRY
TYPE — and only `G-BR-g` has a branch that can express *"the call never returned"*. Header corrected in place
with the measurement.

### 2d. `g-br-e` failed to apply on its first run — a `#` in the pattern.

`s#…#…#` terminates on the `// #nosec` annotation in the line being matched. perl reported *"Backslash found
where operator expected"* and the runner reported **FAILED TO APPLY**. That is the runner working exactly as
designed — a mutation that does not take is never read as a pass — and it is recorded because the delimiter
choice is now a note in the mutant.

---

## 3. THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED WITH A REASON

**`H-r12-1` — `Screen`'s degraded NOTE is now sometimes wrong, and it is the fix's own doing.**
**DEFERRED, and he is right to have left it.** `content.go:134` returns *"guardrail offline — outputs
unscreened"* for ANY `Classify` error, and after this round the commonest such error is a guard that is UP
and answered outside its vocabulary. The wording is the contract's, so changing it is not a builder's act —
correct. It is also **not a free-standing hole**: `24GUARD-P2` (LOW, `OPEN` · REVIEWER) already carries the
same property from the other end (*"the DEGRADED rate should be observable in the product rather than only
logged"*). Folded into `24GUARD-P2`'s gate work, next pass, and named here so it is not counted twice.

**`H-r12-2` — `overwriteInfeasible` still asks the volume question by PATHNAME. HE IS RIGHT, AND THIS IS A
FOURTH RE-DERIVATION.** `availableBytes(t.display)` decides a COST, so obligation 17 does not reach it; with
the name racing it can `statfs` a different volume and admit or refuse on the wrong answer. **He was right
not to fix it** — it has no gate, and a fix landed before its gate is a gate that learns the shape of the
fix. **It is REVIEWER work and it belongs with `24STAGE-P10`**, which is the same class one arm over (a
destruction resolving through a pathname it did not pin), and whose fixture varies exactly the axis that
would drive this. Recorded as owed, with the fix named by the builder: `fstatfs` on the descriptor the
overwrite already holds.

**`H-r12-3` — the `!unix` seam is COMPILED BY NOTHING. RESOLVED, AND HE WAS RIGHT ON BOTH COUNTS** — that it
is currently neither of his two options, and that choosing between them is not a builder's call. **I have
chosen the first and recorded it in `gates/bounded-read/CONTRACT.md` §4**: the `!unix` files are
documentation of a decision, not a port, and the reason is `docs/00` §1 — this is a macOS appliance. Putting
the cross-build in the exam would freeze an obligation nobody has: the gate would be RED at HEAD for a
platform the appliance does not ship on, and greening it would mean porting `unix.Mlock` to satisfy a check
the reviewer invented. That is routing around an operator scope decision (`docs/00` §6 / `docs/02` §5). A
future round that wants the cross-build must put the platform in `docs/00` first. Recorded in the contract
and not in a source comment, because the binding statement about what a seam MEANS is the contract's — and
because a comment is what `docs/04` #5 is about.

**`H-r12-4` — the leading-token residual.** **DEFERRED to `24GUARD-P2`**, which is that residual measured and
graded (LOW), with the *"single trailing period"* shape the builder's own residual note does not name. Not
gated this pass; it is the third of the three REVIEWER-lane rows now owed.

**`H-r12-5` — BR-6 is unobservable after the fix. DISCHARGED BY MEASUREMENT, and the discharge is exactly
what he asked for.** He recorded it as *"a property of the defect, not slack"*, and he was right about the
INPUT side: with BR-5 landed nothing reaches `G-BR-g`'s BR-6 branch from a fixture, because the call returns
and the return detaches. **But the branch is reachable by MUTATION, which is what the exam requires**, and
`g-br-g-an-exit-added-without-its-teardown` reaches it: the call RETURNS, leaves an `sc-gbrgprobe-*` volume
mounted, and `G-BR-g` reds on that exact branch. BR-6 is gated, not decorative. Closed.

**`H-r12-6` — `OPEN-FINDINGS` rows 157-160 still carry no `Status`. STANDS, UNCHANGED, AND HE IS RIGHT THAT
HE SHOULD NOT HAVE HAD TO SAY IT TWICE** (it was `H-r11-2`). **Re-verified this pass:** the `Status` cell is
EMPTY for `24COST-P4`, `24GUARD-P1`, `24COST-P5` and `24COST-P6`, while every row around them carries one.
Two of the four were built this round anyway, routed by CONTENT — which is the workaround working and is
also exactly why it will keep not being fixed. **OPERATOR-lane. Not mine to edit** (`Status` is Dave's, and
that rule is about the file, not about the work). Named here for the third time so the record carries it.

**`H-r12-7` — no mutants exist for the six gates fixed here, so the units are not done. RESOLVED BY THIS
PASS.** All six now have a recorded mutant, all six went RED, all four affected units report `MUTANT PASS`.
He was right to state it so that the green in his §0 was not read as done.

---

## 4. WHAT THE BUILDER WAS RIGHT ABOUT

That channel is load-bearing and it dies if it is not honoured, so plainly:

1. **The `REPORT` §4 rot list was correct in every particular** — six mutants, each with its exact anchor and
   the shape the source now has. I re-measured all six independently before acting; every one matched. That
   list turned a half-day of archaeology into a checklist.
2. **He did not touch a file under `gates/`, mutants included**, while carrying a list of six things he could
   see were broken and knew how to fix. `git show --stat` on all three commits is `core/`, `services/` and
   `go.mod`. That is the discipline holding under exactly the pressure it exists for.
3. **`H-r12-2` is a real finding and he was right to leave it unfixed.** A fourth re-derivation inside the
   destruction, found by him, named precisely, with the fix named and declined because it has no gate.
4. **`H-r12-3`'s framing.** He measured the cross-build before AND after, offered two honest readings, and
   refused to pick one *"for you"*. The measurement is what made the decision cheap to take.
5. **§5's new finding** — `VerifyArtefact` hanging on a fifo blob, enumerated by grep across six sites, two
   measured, none fixed because they are ungated. That is now `24COST-P7` (HIGH), and the prover's row says
   so in its own words: *"Builder-flagged … and never given a row, a lane or a grade; this row is that."*
6. **`H-r12-5` was recorded as a property of the defect rather than as slack**, and that honesty is what let
   the mutant pass discharge it in one run instead of arguing about it.

---

## 5. WHAT I DID **NOT** DO, AND WHAT IS OWED NEXT

**The three REVIEWER-lane rows from prover pass 47 are NOT gated in this pass.** They are:

- **`24STAGE-P10` (HIGH)** — `24STAGE-P9`'s check-then-use surviving intact in the ABSENT-DIRECTORY arm, the
  one arm `G-STG-w`'s fixture is designed to exclude. **Touches an irreversible operator act; the row itself
  says it should be SURFACED to the operator before closure** (`docs/00` §6). `H-r12-2` bundles with it.
- **`24COST-P7` (HIGH)** — `verifyBlob` hanging on a fifo blob on the shipped serve path while holding the
  router's only mutex. **The row names TWO fix properties and therefore TWO gates**, and records the
  asymmetry: fixing (1) alone leaves (2) untestable.
- **`24GUARD-P2` (LOW)** — the third arm's degrade direction, carrying `H-r12-1` and `H-r12-4`.

**Why not:** the exam was lying about six defects and silent about six more. A rotted mutant is worse than a
missing one — it is a gate that reports itself certified — and a green unit with no mutants is a unit that
reads DONE. Both had to be closed before anything new was written, and closing them properly is what this
pass is. Gating three rows badly, one of which is an irreversible-destruction row whose fixture must be the
**exact inverse** of the fixture I built last round, would have been the worse trade.

**Order for the next reviewer pass:** `24COST-P7` first (two gates, shipped serve path, no operator
surfacing needed), then `24STAGE-P10` + `H-r12-2` together (one class, one fixture family), then
`24GUARD-P2` + `H-r12-1` + `H-r12-4` as one small unit. `24COST-P5`/`P6` remain owed behind those, with
their fixtures already named in `gates/bounded-read/CONTRACT.md` §4.

**Also standing:** `guard-output`'s nine uncovered gates (§1c), and `H-r12-6`, which is the operator's.

---

## 6. ANTI-VACUITY NOTE ON `G-STG-w`, RECORDED RATHER THAN PAPERED OVER

`G-STG-w` has two arms and **one** mutant, and that is deliberate. Its anti-vacuity CONTROL
(*an ordinary corpus is still destroyed with nothing moving*) is **not separately perturbable by a single
decision**, and the reason is that the escape arm already carries the honesty half the control exists to
provide: a mutation that disarms the destruction sets `nilOverAlive` (nil returned over surviving mission
plaintext) or drives `admitted == 0` (**FIXTURE FAILED**, never a pass) — so it reds the ESCAPE arm too, and
no mutant isolates the control. This is the mirror of §16's own recorded limit that no single-decision mutant
can express *"and concurrently something renames a directory"*.

**MEASURED, NOT ARGUED**, both halves, by applying `g-stg-v-any-symlinked-ancestor-is-a-refusal` — a genuine
over-refusal recorded for the sibling gate — and running each `G-STG-w` arm under it:

```
control arm:  FAIL  "an ORDINARY staging corpus, in a directory nothing is touching, was REFUSED:
                     … a component of the path (…/001/staging) is a SYMLINK resolving to
                     /private/var/… , and a name for a directory is not the directory"     (all four artefacts)
escape arm:   FAIL  "FIXTURE FAILED: no attempt of 150 was ADMITTED — every call refused at the directory
                     check and the destroying open was never reached … A run in which the destruction never
                     ran cannot certify how it resolves."
```

So: the control **is** defended by a recorded mutant — by one whose `.gate` names another gate's arm, which
is honest and is why it is written down here rather than silently counted — and the escape arm **does**
refuse to pass a disarmed destruction, reporting **FIXTURE FAILED** rather than the green it did not earn.
The two arms fail for two different and correct reasons under one mutation, which is what makes the single
recorded mutant for `G-STG-w` an honest count rather than a shortfall.
