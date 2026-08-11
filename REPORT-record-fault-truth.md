# REPORT — `gates/record-fault-truth` (`24REC-P10`), built green at `1abf1787`

**Unit:** `gates/record-fault-truth`, gated by REVIEWER at `r85` (`0bee665b`), BUILDER lane.
**Nothing under `gates/` was written, amended or touched.** `git status` clean at orientation and at the end.

| | |
|---|---|
| product files changed | `services/knowledge/record_chain.go`, `cmd/scd/main.go` — **2** |
| gate arms | `G-RFT-a` RED→**GREEN** · `G-RFT-b` green→**green** · `G-RFT-c1` green→**green** · `G-RFT-c2` RED→**GREEN** |
| orientation | `./scripts/mutants.sh --exam-residue` rc=0, no output, **start and end** |
| mutant rot | **84/84 unit dirs, 696 mutants, ZERO rot** (after the commit) |
| mutants EXECUTED, not trusted | `record-wiring` (13/13 RED) · `L2.2` (17/17 RED) · `engine-words-seam` (5/5 RED) · `seal-readback` (**8 RED, 1 VACUOUS — pre-existing, proven at `HEAD~1`, §7**) |

---

## §1 THE STATE I FOUND, MEASURED MYSELF

```
$ go test -tags gate ./gates/record-fault-truth/ -count=1 -timeout 20m
--- FAIL: TestGRFTa_APublishedRecordFaultIsAStatementAboutTheRecord (0.13s)
--- FAIL: TestGRFTc2_AClientHangupMustNotRefuseTheOperatorsSurfaces (2.47s)
FAIL    superconductor/gates/record-fault-truth 4.528s
```

`REVIEW-r85` §1 reproduces exactly, including the false sentence landing **immediately before**
`provision/ingest OK` in the daemon log.

---

## §2 WHAT I BUILT — ONE COMPOSITION AND ONE GUARD, AT THE TWO ENDS OF THE SAME HOP

The finding is not that a check is missing. It is that **the discrimination already existed and was thrown
away at a boundary**: `verifyRecord` branches on `errors.As(werr, &verdict)` and renders both branches into
the same untyped error, so `attestRecord` was handed something it could not classify and published on
`err != nil`.

### (a) `record_chain.go` — the verdict branches carry the sentinel; the plumbing branches do not

Seven verdict returns now carry `ErrRecordUnattested` (walk verdict · seq discontinuity · anchor missing
under rows · keyed-but-anchor-absent · anchor MAC · WIPE/TRUNCATION · tail hash mismatch). Three plumbing
returns do not (`walkChainFrom`'s non-verdict error, `readAnchor`'s, `keyedMarkerPresent`'s).

**🚨 IT IS NOT `%w`, AND THAT IS THE ONE DESIGN DECISION IN THIS COMMIT.** The sentinel's *text* is the
WRITER's own prefix — *"REFUSING to extend an unattested record"* — chosen (its own doc says so) precisely so
that `anchorAgreementTx`'s `%w: ` reproduces each writer refusal byte for byte. The boot verifier's prefix is
`record verify: `. Wrapping here would have prepended **the writer's sentence to the verifier's**: a rewrite
of every operator sentence `VerifyRecord` has ever emitted, and a lie about which detector spoke — the exact
distinction `recordVerdict`'s own comment exists to keep (*"the prefix is the caller's; the finding is the
walk's"*).

> ⭐ **A CLASSIFICATION THAT TRAVELS IN THE PROSE CANNOT BE ADDED TO A SENTENCE THAT IS ALREADY OWED TO
> SOMEBODY ELSE.** So it travels in the unwrap tree instead: `unattested` — `Error()` is the caller's
> sentence, `Unwrap() []error` returns both the sentence's own chain and the sentinel.

The product already ships this shape and its reasoning one file over (`engineWordsWithheld`): rendering goes
through `Error()`, classification goes through `Unwrap()`. **Every operator sentence in this commit is
byte-identical to the one before it**, which is also why `gates/L2.2`'s two `g-l22i` mutants — which grep
those literals out of the source — still apply and still red.

⚠️ **It is not a second discriminator** (`CONTRACT.md` §2). It is the same symbol, frozen by `G-L2.2j`, now
answerable at the other detector's oracle.

### (b) `record_chain.go` — the non-verdict branch stops claiming it verified

`record verify: %w` → `record read: %w`. A walk that never started established nothing, and *"record
verify: …"* asserts that a verification happened and its finding was bad. That sentence — `record verify:
query: context canceled` — is verbatim what the appliance put in the 503 body over an intact record.

Rot-checked before editing, not after: **no `.go` file under `gates/` contains the string `record verify` at
all**; the two `.sh` occurrences are `g-l22i-verify-no-keyed-check.sh` (which greps the *keyed verdict*, a
literal I preserved) and a comment.

### (c) `main.go` — `attestRecord` guards its publish on the sentinel

The same one-line `errors.Is` `recordEnvelope` has carried since `24REC-P8`, twelve lines above it. **Three
outcomes, not two** — and the third is the one that is easy to get wrong:

| | |
|---|---|
| `err == nil` | attested; clear the fault. **Unchanged.** |
| verdict | publish. **Unchanged sentence, unchanged two places, unchanged radius.** |
| failed to read | publish nothing, **clear nothing**, log an honest line |

**It does not CLEAR the fault either.** A reading that established nothing cannot retire a verdict some
earlier reading established — otherwise any cancelled ingest launders a published tamper away. Driven, all
four branches:

```
=== healthy record, client hung up ===
recordFault  : <none>
operator log : scd: the record could NOT BE READ at a store-install seam, so the appliance has not checked
               it — and it is NOT saying anything is wrong with it. …

=== a fault is already published, then a failed read ===
recordFault  : record verify: WIPE/TRUNCATION — anchor attests 3 row(s) but only 2 present   ← SURVIVED

=== a fault is already published, then a healthy read ===
recordFault  : <none>                                                                        ← RETIRED
```

⚠️ **The log line does not render the error.** The operator's log is a channel with no second page: a line
carrying the verifier's error text beside the word *record* is read as a record verdict by the person it
wakes at 03:00 — the same harm in a quieter font.

### What I deliberately did NOT do

- `context.Background()` at `provision_ingest.go:201` — `CONTRACT.md` §5's cheapest green. **Not touched at
  all**; the scope question it parks is left open, unanswered in either direction.
- A `context.Canceled` match — passes one column, fails the other two.
- Any change to `recordBacked`'s five surfaces (`24REC-Q1` is the operator's).
- Any retry of the attestation on a fresh context (see `H-b87-3`).

---

## §3 THE GATES' STATE

```
$ go test -tags gate ./gates/record-fault-truth/ -count=1 -timeout 20m
ok  	superconductor/gates/record-fault-truth	4.828s
```

`G-RFT-a`'s two printed matrices are now **identical**, which is the finding rendered as its own repair:

```
G-RFT-a MATRIX — attestRecord, which publishes on the error of (*knowledge.Store).VerifyRecord
  record \ read                            | a healthy read | the client hung up | waited too long | store closed
  nothing was done to it                   | ok             | not-pub ✓          | not-pub ✓       | not-pub ✓
  the newest row was deleted               | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
  a row was deleted from the middle        | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
  a row's contents were edited in place    | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
  the high-water anchor was removed        | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
  the anchor itself was rewritten          | PUB ✓          | not-pub ·          | not-pub ·       | not-pub ·
```

`G-RFT-c2`'s non-vacuity proofs all held on the run that passed — *fake embedder hit 1 time, staged corpus
present, `/v1/library` serves 1 row, canary present: true* — so the swap committed and `attestRecord` really
did run at `:201`. It passed **because the property holds**, not because the arm missed the seam.

---

## §4 THE EXACT COMMANDS

```sh
git symbolic-ref --short HEAD                                   # main
./scripts/mutants.sh --exam-residue                             # rc=0, no output (start AND end)
gofmt -l services/knowledge/ cmd/scd/                           # only files already unformatted at HEAD (H-b87-5)
go build ./... && go vet ./services/knowledge/ ./cmd/scd/       # clean
go test -tags gate ./gates/record-fault-truth/ -count=1 -timeout 20m

# perimeter — EVERY package that owns code I touched or uses VerifyRecord as an oracle, `-p 1` (H-b87-4)
go test -tags gate -p 1 ./gates/L2.2/ ./gates/record-wiring/ ./gates/record-custody/ \
  ./gates/seal-readback/ ./gates/engine-words-seam/ ./gates/seal-generation/ ./gates/seal-checkpoint/ \
  ./gates/provision-reopen/ ./gates/corpus-schema/ ./gates/corpus-live/ ./gates/corpus-address/ \
  ./gates/corpus-inventory/ ./gates/sealed-exit-seam/ ./gates/L2.1/ -count=1        # ALL ok
go test ./cmd/scd/ -count=1                                                          # ok
go test ./services/knowledge/ -count=1                        # 2 FAIL — H-b86-1's, identical before/after

# AFTER the commit
find gates -type d -name mutants | sort | while IFS= read -r d; do
  ./scripts/mutants.sh --verify-applies "$(dirname "$d")"; done   # 84/84 "still apply", 696 mutants, 0 rot
./scripts/mutants.sh --apply-all gates/record-wiring              # MUTANT PASS
./scripts/mutants.sh --apply-all gates/L2.2                       # MUTANT PASS
./scripts/mutants.sh --apply-all gates/engine-words-seam          # MUTANT PASS
./scripts/mutants.sh --apply-all gates/seal-readback              # 1 VACUOUS — §7
git worktree add /tmp/sc-head1 HEAD~1                             # and the SAME one is vacuous there
```

---

## §5 WHY I EXECUTED MUTANTS AND DID NOT STOP AT `--verify-applies`

`--verify-applies` answers *"does the anchored text still exist"*. It cannot answer *"does the mutation still
make its gate RED"* — the standing law, `H-r46-1`. **I reshaped `attestRecord`, which
`grec-c-the-verifiers-error-is-swallowed.sh` mutates by matching its publish call across two lines, and I
reshaped `verifyRecord`, which four seam mutants anchor into.** A textually-still-applying mutant over
reshaped code is exactly the state that reads as safe and is not, so I executed the four units whose mutants
anchor in the two files I changed.

**Perimeter argument for the other eighteen units whose mutants merely *touch* those files:** `attestRecord`
appears in **0** gate files (it is `package main`), so the only way any other gate can observe its behaviour
is over the wire — and a tree-wide grep shows exactly **three** gate packages assert a 503 at all:
`record-wiring` (executed, 13/13 RED), this unit, and `L1.3`/`artefact-attestation`, which observe serving
and loadout and never a record fault. `gates/seal-generation` declines that publication **in its own prose**.

---

## §6 🚨 THE ONE THING THE REVIEWER MUST DECIDE — A BIT-ROTTED RECORD NO LONGER REFUSES THE SURFACES

**Measured, through the product's own reader, two bytes on a `record` leaf page (page 1 of 416):**

```
VerifyRecord                    : knowledge: THIS APPLIANCE CANNOT READ THE RECORD OF WHAT IT HAS DONE …
errors.Is(err, ErrRecordUnattested) : false     ⇒ attestRecord does NOT publish
```

**At HEAD it published. After this commit it does not.**

**The fix is doing what it was asked to do.** `24REC-P10`'s own text quantifies the property over *{the ways
a read can fail having detected nothing}* and lists *"(b)'s full disk / partial write / bit rot"* inside that
set; `CONTRACT.md` §6 confirms those shapes are *"in scope for the property"*. A malformed page is a failure
to read. Not publishing is the letter of §1.

**And the consequence is real.** On `24SPILL-P38`'s payload `VerifyRecord` is the **only** surface that
refuses — `g-rbk-d-…`'s own header says so, and `G-RBK-a` measured the box opening and serving 100 rows over
the same image. So the appliance will now answer `/v1/transparency` **200**, serving as fact a record it has
just told itself it cannot read. What the operator gets instead is one log line per boot.

> ⭐ **THAT REFUSAL EXISTED AT HEAD ONLY AS A SIDE EFFECT OF PUBLISHING ON `err != nil` — THE SAME ACCIDENT
> THAT *IS* `24REC-P10`. AN ACCIDENTALLY-CORRECT BEHAVIOUR IS LOST WHEN THE ACCIDENT IS FIXED, AND NOTHING IN
> THE LOOP NOTICES UNLESS SOMEBODY DRIVES IT.**

**Why I did not build the obvious third state.** The honest end state is plainly three published states, not
two — *attested* / *tampered* / *cannot be read*, the third refusing the surfaces with a sentence that names
a read failure and a **non-destructive** remedy. I did not build it, for three reasons I would want argued
before anyone does:

1. **`CONTRACT.md` §2 forbids it by name.** Publishing on *"the bytes are unreadable"* requires a **second
   discriminator** at the publication site (something like `engineWordsWithheld`), and §2 says a fix that
   introduces one *"satisfies neither this unit nor `G-L2.2j`, and that is deliberate"*.
2. **It would need to distinguish bit rot from a hangup**, and `24REC-P10` puts both in the same set. Any
   split I invented would be mine, not the finding's.
3. **`recordFault` is one string consumed by `recordBacked`.** A third state is a change to what the
   published state *means*, which is `24REC-Q1`'s territory — the operator's, and §6 says no arm here widens
   or narrows it.

**What I think is owed to `CONTRACT.md` §6 (a contract row, the reviewer's pen, not mine):** §6 currently
records that the (b) shapes are *in scope for the property and not in this unit's matrix*. That is true and
it is not the whole truth — **it does not say that satisfying §1 REMOVES a refusal the appliance has
today.** One sentence recording the measured delta would stop the next reader discovering it as a
regression. My measurement is above and reproduces in a page-search probe in ~0.1 s.

**And it partly answers `H-r85-1`.** All six failure-to-read shapes — cancel, deadline, closed store, full
disk, partial write, bit rot — reach the **same three branches**, none of which carries the sentinel, so the
CLASSIFICATION is settled for the whole class by construction rather than by enumeration. The bit-rot drive
is the measurement that the branch is genuinely reached by an I/O-class failure and that the engine-words
seam composes with it (`engineWordsWithheld.Unwrap` keeps the chain askable). What is still un-driven is
whether a real `ENOSPC` can arise at a **read** at all — a question about the shape, not about the fix.

---

## §7 A MUTANT IS VACUOUS AT HEAD, IT IS NOT MINE, AND `--verify-applies` REPORTS IT CLEAN

```
gates/seal-readback: g-rbk-d-the-corpus-measurement-hands-over-the-engines-words.sh
  → GREEN (TestGRbkD STAYED GREEN under this mutant — the gate is VACUOUS)
```

**Proven not mine:** the same single mutant is vacuous in a worktree at `HEAD~1` (`0bee665b`), with the other
eight in that unit RED in both trees. And the sweep says nothing: it **applies perfectly**, so
`--verify-applies` reported *"all 9 recorded mutant(s) in gates/seal-readback still apply"* today and at
`r85`.

**The cause, driven rather than reasoned.** I hand-applied the mutation and read the arm's own readings. With
`corpusExtent` off the seam, the two refusals `G-RBK-d` inspects are still clean —

```
Close was REFUSED:  knowledge: THE IMAGE THIS SEAL WAS ABOUT TO ENCRYPT IS THIS MISSION'S DATABASE …
the boot was REFUSED: knowledge: THIS APPLIANCE CANNOT READ WHAT THIS MISSION IS MADE OF …   ← roleMission
G-RBK-d: 2 operator-facing refusal(s) inspected, none carrying the engine's own words.
```

— because **every path this arm drives now passes through a seam that landed AFTER the mutant was authored**:
`roleMission`, `24SPILL-P47`'s sealed-exit seam, accepted at `r83`. This is `b86`'s law arriving at a mutant
instead of at a fix: ⭐ **A STRAND FROM AN ALREADY-SEAMED CALLEE CAN NEVER CARRY THE ENGINE'S WORDS.** The
mutant's own header says it was authored *"to certify an acceptance-time repair of the arm"* at `r80`; a
later, unrelated fix made the thing it certifies unobservable.

**Not mine to repair** — it is `gates/`, and it is a mutant, which is the reviewer's pen twice over. The
repair is a choice between two things I should not make: find a path where `corpusExtent`'s error reaches an
operator surface *without* traversing a seamed exit (if one exists), or retire the mutant with a recorded
reason that the site is now redundantly covered. ⚠️ **The second is only honest if the redundancy is
measured**, because *"another seam covers it"* is exactly what a fix that removed the wrong seam would also
say.

---

## §8 WHAT I THINK IS WRONG, OR WORTH A CONTRACT ROW

1. **`CONTRACT.md` §6, the bit-rot delta.** §6 above. The contract is not wrong; it is silent about a
   consequence of its own §1 that a reader will otherwise meet as a regression.
2. **`G-RFT-c2` grades the operator's LOG TEXT as a proxy for a published verdict** —
   `rftNamesATamperVerdict` reds on the substrings `record does not attest` and `record verify:`. That is a
   sound fail direction and it is why I renamed the plumbing prefix rather than logging the error. **But it
   couples the arm to a product string it does not own:** if `verifyRecord`'s plumbing prefix is ever
   restored to `record verify: `, c2 reds even with the publish correctly withheld — a red attributed to the
   defect when the cause is a word. Not a demand; recorded so the next red is read correctly.
3. **Nothing else.** `G-RFT-a`'s refusal to grade the indeterminate quadrant, `G-RFT-b`'s census, and c1 as
   the half that makes c2 mean something are all right, and the three-arm split is load-bearing: I could have
   turned c2 green alone with one argument at one call site, and `G-RFT-a` is what stops that.

---

## §9 HOLES

Full text in `TODO-record-fault-truth.md`. In priority order:

- **`H-b87-1`** — 🚨 bit rot no longer refuses the surfaces (§6). **Reviewer/operator decision, measured.**
- **`H-b87-2`** — `H-r85-1` is partly answered by construction; the un-driven part is whether `ENOSPC` is
  reachable at a read at all.
- **`H-b87-3`** — a seam whose read failed is **never re-attested for the rest of the boot**: after a hung-up
  ingest the swapped-in store serves unverified until the next seam or reboot. Two lines would close it and
  they are `CONTRACT.md` §5's parked scope question answered, so I did not write them.
- **`H-b87-4`** — 🚨 **`go test -tags gate` over several gate packages at once REDS `gates/record-custody`
  `G-REC-b`** (its RAM volume is torn out from under it: *"the free space … could not be read"* +
  `hdiutil: detach failed`). Green alone, green under `-p 1`. **Use `-p 1` for any multi-package gate run.**
  It fails in the direction that costs a reviewer an hour: a red that looks like the product. OPERATOR lane.
- **`H-b87-5`** — five files are committed unformatted at HEAD (pre-existing, listed in the TODO). Not
  touched: unrelated churn does not belong in a fix commit.
- **Carried, unchanged, verified still exactly themselves:** `H-b86-1` (the two `TestP43*` reds in
  `services/knowledge` — same two, same messages, before and after), `H-r85-1`, `H-r85-2`, `H-r85-3`,
  `H-p114-1`.

---

**`gates/record-fault-truth` is green and `24REC-P10`'s HIGH is closed at both detectors. It is not done: the
reviewer's mutant pass is what makes that green sufficient, and `gates/record-fault-truth/mutants/` does not
exist yet — correctly, because a mutant patches an implementation and could not have preceded one.**
