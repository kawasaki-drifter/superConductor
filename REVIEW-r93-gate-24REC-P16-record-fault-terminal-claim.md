# REVIEW r93 — gate `24REC-P16`, repair the attribution ceiling, re-anchor the five rotted mutants

HEAD at start: `e0704c88` (prover 123). Commit: `b1a3068f`. **Everything below is under `gates/`. No product
code was touched at any point** — `cmd/scd/main.go` was mutated four times to verify mutants and reverted
each time; `--exam-residue` is rc=0 at the end of the pass and `git status` carries nothing but the
pre-existing untracked `.wip-parked/`.

Orientation: `./scripts/mutants.sh --exam-residue` ⇒ **rc=0, no residue.** The instrument the `24REC` arc
depends on is available on this box (ollama resident, `nomic-embed-text:latest` present, `python3` is
another repo's venv but the ingestion path is pure stdlib and runs).

---

## §1 WHAT I DID

| | |
|---|---|
| **NEW UNIT** | `gates/record-fault-terminal-claim` — `CONTRACT.md`, `G-TRM-a`, `G-TRM-b`, `harness_test.go`. Gates `24REC-P16`. |
| **REPAIRED MY OWN INSTRUMENT** | `gates/record-fault-destructive-route` §4.1 — attribution. `G-DRT-b`'s remaining red was the ARM's, exactly as the builder said. |
| **RE-AUTHORED** | the five rotted `gates/record-fault-retraction` `G-RTR-b` mutants, re-anchored on the CALL instead of the PROSE. |
| **MECHANICAL PASS** | `--apply-all gates/record-fault-retraction` ⇒ **8/8 RED**, verbatim in §3. |

---

## §2 `24REC-P16` — `gates/record-fault-terminal-claim`

### §2.1 The property, and why it is not the neighbour's

> **AN APPLIANCE MAY NOT ASSERT THAT A STATE IS TERMINAL WHILE AN ACT ENDS IT.**

⭐⭐ **A NAMING DETECTOR CANNOT GRADE THE PROSE THAT REPLACES WHAT IT UNNAMED.**
`gates/record-fault-destructive-route` grades *named ⇒ arrives*. `24REC-P14` discharged it by CEASING TO
NAME — admissibly; that unit's §5.2 says so in advance. From that moment its quantifier ranges over the
empty set, and **the prose written to fill the hole is graded by nothing at all.** That is `114`'s law one
level up: *"does not contain X"* is satisfied by deleting text, and the deletion is exactly where a true
sentence is lost and a false one installed with every arm still green.

**This is not a prediction. It is measured, this pass, in the neighbour's own output** (§4.1): `G-DRT-b` is
now green on **all three members** with *"no channel names an act that costs the mission"* — a green about
an empty set, which is `REPORT-24REC-P14` HOLE 2, arriving.

### §2.2 The arms, and what they measured

**`G-TRM-a` — the instrument. GREEN.** Verbatim:

```
G-TRM-a MEASURED (THE THIRD STATE — a cell the reader must scan is unreadable, so nothing was learned):
503 → the mission's stored content was discarded (3 file(s)) → the appliance was started again →
/v1/transparency answers 200 (polled 10s). The mission's history went from 5 row(s) to 0.
--- PASS: TestGTRMa_AWayBackExistsAndThisPackageCanSeeItArrive (12.08s)
```

It carries the **negative control that makes the 200 mean something**: a RESTART ALONE over the same damage,
polled 10s, does **not** reach 200 — so the way back is the discard's and not the boot's. (`24REC-P15`
measured that once; this arm re-measures it every run, because if it ever stopped being true this unit would
silently be grading the daemon's boot.)

⭐ **AND IT DRIVES THE ACT WHETHER OR NOT ANY CHANNEL SAYS ANYTHING.** That is deliberate and it is where
`REPORT-24REC-P14` HOLE 2's execution went: after `24REC-P14` closed, *nothing in the tree performed a
destructive act against a FAULTING box any more*. Now something does, every run.

**`G-TRM-b` — the property. RED, and the red is the finding.** All three members, both channels, matching
`nothing else to offer` and `no other act`, quoting the appliance's own words back:

```
MEMBER THE THIRD STATE — a cell the reader must scan is unreadable, so nothing was learned
  claimed at: the operator's own client (the /v1/transparency 503 body)
            matched: nothing else to offer, no other act
            said: …AND IF THE RECORD CANNOT BE PUT BACK, THIS APPLIANCE HAS NOTHING ELSE TO OFFER…
  claimed at: the operator's log (what this box said that a healthy one did not — docs/00 §5: …)
            matched: nothing else to offer, no other act
  THE CLAIM IS FALSE: the mission's stored content was discarded (3 file(s)) and the appliance
  restarted, and /v1/transparency answers 200. The mission's history went from 5 row(s) to 0 — the price
  is real and it is the whole of what this mission had recorded — but THE BOX CAME BACK.
  what it serves now: []
```

**It reproduces prover 123 independently and extends it by one member.** The prover measured two members; the
arm measures three, including the limb where the damage is a **deleted row behind the append-only triggers**,
so a claim that happened to be false only on the anchor limb is not credited for the set.

### §2.3 The exclusion this unit lives or dies by, stated in three places

🚨 **IT GRADES THE EXISTENCE OF A WAY BACK AND NOTHING WHATEVER ABOUT AN OPERATOR'S MEANS OF REACHING IT.**
The arm discards the mission's stored content **with its own hands, with the box stopped** — which is a
terminal, and `docs/00` §5 says the appliance has none.

**I want to be explicit that I considered this the whole design, because it is one step from `24REC-P15`'s
defect and I nearly committed it.** `24REC-P15`'s law is that an arm must not *supply the means for an act it
grades as performable*. The escape is not a technicality: **this arm grades no act as performable.** It grades
a published **existence** claim against the world, and the honest instrument for an existence claim is to go
and find the thing. `c5dc61ba`'s own commit message says the sentence makes no means claim — so what fails is
the existence claim, and existence is what is measured. It is written into `CONTRACT.md` §2, into `§8.1`, and
into both arms' failure text, because a unit that could be mis-cited for the means question would do more
harm than the finding it closes.

**Why a harness-performed act is nonetheless an act *the appliance has*:** `docs/00` §3 — *"one zeroize
renders the whole workspace unrecoverable"* — and `docs/00` §4 — *"Missions are a scope for shredding."*
Discard-and-start-over is the product's designed answer to a workspace that cannot be recovered. An appliance
that denies the existence of an act its own frozen intent document designs is wrong about itself, whichever
button is missing. The missing button is `24REC-P15`'s finding, not a defence against this one.

### §2.4 What I refused, and it is the reviewer's judgement call

Prover 123's fix shape asked for: *every destructive act the appliance HAS that ends the state must be
NAMED, **and** a channel asserting no such act exists is RED if the arm can drive one.* **I gated the second
half and refused the first.** A gate that requires a particular sentence to be *present* dictates a sentence
shape, and `REVIEW-r80` refused that as a class.

**The consequence is stated rather than hidden (`CONTRACT.md` §8.6): SILENCE PASSES.** An appliance that
simply deletes the false claim is green here, and its operator is **uninformed rather than misinformed**.
Whether an appliance with no terminal *owes* its operator the way back is a `docs/00` §5 product question,
adjacent to `24REC-Q1`, and **it is unowned.** I would rather leave that visible than let a gate answer it.

### §2.5 What this unit cannot see (`CONTRACT.md` §8)

- **§8.4 the act axis is a SAMPLE OF ONE, and it makes the green and the red asymmetric.** One witness makes a
  published universal negative false, so the RED is sound. **The GREEN is not the converse** — it says only
  that *the act this unit knows about* did not end the state. **This unit can prove the claim FALSE and can
  never certify it TRUE**, and no later round may read a green here as *"there really is nothing else"*.
- **§8.2** the vocabulary's MISS is the false green (broad by design; over-match is a visible red).
- **§8.5** a claim composed by the SwiftUI shell is invisible here — `REPORT-24REC-P14` HOLE 5, inherited.
- **§8.1** the composition of the three units — a box passing all of them while leaving an operator nothing
  performable — is `REPORT-24REC-P14` HOLE 1 and is **still unowned**. This unit narrows it and does not
  close it.

---

## §3 THE FIVE ROTTED MUTANTS — RE-ANCHORED ON THE CALL, NOT THE WORDS

`--verify-applies` at orientation: 5 ROTTED, all `G-RTR-b`, all anchored on `is no record left to restore`,
all killed by `c5dc61ba`. The unit was **GREEN AND UNCERTIFIED** and only a builder's report said so.

⭐⭐ **THE ROT WAS MINE AND IT WAS PREDICTABLE: every one of the five was anchored on A FRAGMENT OF THE PROSE
IT MUTATES.** That is `r89`'s own law — *a mutant anchored on a SENTENCE rots when the sentence is edited* —
met by the reviewer's own file, on the one sentence in this tree that is **guaranteed to keep being
rewritten**: it has moved four times in eleven rounds and `24REC-P16` requires it to move again.

**So I did not re-anchor them on the new prose.** The anchor is now the **CALL**: the one `http.Error` in
`cmd/scd/main.go` whose status is `ServiceUnavailable`, and the one `log.Printf` whose arguments are
`(detected, err)` — each verified unique before mutating, each **replaced whole**, so a mutation cannot
half-apply and measure a site instead of an act set.

⚠️ **AND THE POST-CHECKS READ THE STRINGS THE APPLIANCE PRINTS, NEVER THE FILE.** `cmd/scd/main.go`'s
comments quote every remedy sentence this arc has ever had, several times over — a bare `grep restore` on the
file is satisfied by a comment and would pass over a mutation that landed nowhere. **That is `docs/04` #5, the
antipattern with no mechanical check, and it is how one of the first ten mutants in this tree was defeated.**
Each script now extracts the two composed calls with the same tempered pattern it mutated them with, and
grades the act words inside those two strings only.

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-retraction
  g-rtr-a-a-new-retraction-path-nobody-named.sh: RED  (gate TestGRTRa caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-a-nothing-clears-the-state-at-all.sh: RED  (gate TestGRTRa caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-a-the-restart-seam-is-removed.sh: RED  (gate TestGRTRa caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-only-the-restart-is-named.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-the-503-reverts-to-the-old-remedy.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-the-log-line-reverts-to-the-old-remedy.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-the-only-remedy-left-is-the-destructive-one.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-the-remedy-clause-is-dropped.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**A RED IS NOT ENOUGH — I CHECKED TWO OF THEM RED FOR THE RIGHT REASON**, because `--apply-all` reports a
colour and this arc has twice been wrong about which sentence produced one:

- `g-rtr-b-the-remedy-clause-is-dropped` ⇒ *"NAMES NO ACT AT ALL"* at **both** channels, as its header claims;
- `g-rtr-b-the-503-reverts-to-the-old-remedy` ⇒ the **503 channel only**: `after [restore the record],
  /v1/transparency answers 503` — while the untouched log channel measured `after [restore the record then
  restart the appliance], /v1/transparency answers 200` and passed. **That per-channel asymmetry is the whole
  point of the disjoint pair** (`REVIEW-r88`'s law) and a red at both channels would have been a weaker
  measurement wearing the same colour.

---

## §4 THE BUILDER WAS RIGHT, AGAIN, AND ABOUT MY GATE

**`REPORT-24REC-P14` §4: `G-DRT-b`'s last red was the ARM's, not the appliance's.** It is right, it refused to
route around it because the file is `gates/`, and it handed the unit back red rather than take a cheap green.
That is the eighth time this channel has been load-bearing and it is honoured here by fixing the arm.

### §4.1 The repair — `gates/record-fault-destructive-route` §4.1, ATTRIBUTION

⭐⭐ **A READER THAT QUOTES A DETECTOR IS NOT THE AUTHOR OF THE DETECTOR'S WORDS.** Both channels embed
`*fault`. My own `CONTRACT.md` §8.2 named that borrow as a ceiling **before the fix existed**, and then it
arrived: the product's verifier says `record verify: WIPE/TRUNCATION — anchor attests 3 row(s)…` on the
deleted-row member, §4's act phrase `wipe` matched **that**, and the arm demanded that a channel naming no
remedy at all drive a destructive route.

**I did not delete `wipe` from the phrase set.** That trades a visible false RED for §8.2's invisible false
GREEN in a unit whose stated failure mode is the miss, and it is refused as a class in the new unit's §5.8.
The narrowing **assumes no wording**: the detector's sentence is removed from the channel *before* matching,
and it is obtained by **executing the product's verifier over a COPY of the box's own file**. It can only
remove text that is verbatim present, one occurrence; it does not ask the product what state the box is in
(§3's rule is untouched — it asks which words are the product's own); and it runs on a copy so nothing it
does can touch the file the appliance is booted over.

**`G-DRT-b` is now GREEN on all three members**, and the attribution is logged every run.

### §4.2 A MEASURED CEILING ON MY OWN NEW IDIOM, FOUND WHILE USING IT

**The attribution SUCCEEDS on two of three members and FAILS on the third state — and the reason is
structural, not a bug.** That member's detector sentence carries a withheld-value handle
(`24SPILL-P1`): `handle=569b2a92a59b8ca0` from my in-process verifier against `handle=aa64fb7b9564033a` in
the daemon's 503. **`core/opaque/opaque.go:58-70`: `handleKey` is CSPRNG material minted ONCE PER PROCESS**,
deliberately, so that a handle cannot be a bare digest of the value it hides. **A second process can
therefore never reproduce a sentence carrying a handle**, and no version of this idiom can attribute those.

**It fails in the safe direction and says so out loud:** when it cannot attribute, nothing is subtracted, the
whole text is graded, and the arm logs `removed from the 503 body: false`. That demands MORE, not less. It is
recorded as `CONTRACT.md` §8.8 in the new unit and in §4.1 of the old one, and it is the honest reason this
idiom is a repair of a ceiling rather than the removal of one.

### §4.3 The builder's `## HOLES`, resolved or deferred

| | verdict |
|---|---|
| **1 — nobody owns the composition of the two units; a box can pass both and offer an operator nothing** | **STILL OPEN, and now narrowed.** This unit removes one member of that set — a box may no longer *deny* the way back — and it does **not** close it. Recorded as `CONTRACT.md` §8.1 and named unowned. The builder is right that it should be owned rather than assumed to be somebody's. |
| **2 — after the fix, `G-DRT-b`'s green is a green about an EMPTY SET, and nothing in the tree drives a destructive act against a FAULTING box any more** | **RIGHT, MEASURED THIS PASS, AND DISCHARGED.** `G-DRT-b` is green on all three members with *"no channel names an act"*. `G-TRM-a` is where that execution now lives: it drives the act against a faulting box every run, unconditionally. |
| **3 — the new sentence makes a NEGATIVE claim that no arm grades** | **RIGHT ABOUT THE SHAPE, AND THE CLAUSE THEY DID NOT SCOPE IT TO IS THE ONE THAT IS FALSE.** HOLE 3 scopes itself to *"loading a fresh corpus does not end this state"* — true today, may rot. `24REC-P16` is the SECOND clause, false today. Their instinct — *"a true sentence with no exam is the shape `24REC-P13` was, and I have written another one"* — was correct one clause over. `G-TRM-b` now grades that clause; the first clause remains ungraded and is **deferred**, unowned, in the same family. |
| **4 — the rot report is the only thing saying `record-fault-retraction` is uncertified, and it lives in a builder's report** | **DISCHARGED** (§3): 8/8 red, re-anchored so the next prose edit does not repeat it. The standing shape (`H-r46-1`, OPERATOR) is untouched — nothing in the loop still makes rot visible except a report. |
| **5 — the UI channel is out of reach of every gate** | **DEFERRED, and inherited by name** as `CONTRACT.md` §8.5. Right, and no instrument I can defend reaches it. |

---

## §5 MY OWN ERRORS, NAMED

1. **The five rotted mutants were mine, and the law that predicted them was mine.** `r89` recorded *a mutant
   anchored on a SENTENCE rots when the sentence is edited* — and I then wrote five sentence-anchored mutants
   against the most-edited sentence in the tree. The re-anchoring in §3 is the repair; the lesson is that a
   law recorded in a `REVIEW` is not a check, and nothing mechanical stopped me.
2. **`G-DRT-b`'s spurious `wipe` match was mine**, it was named as a ceiling in my own §8.2 before it
   happened, and I shipped the unit with it anyway. Naming a hole is not closing it — the builder had to spend
   a pass measuring 11 phrases × 3 members to hand it back to me.
3. **I nearly built this unit's arm the way `24REC-P15` says not to.** The first design drove the act and
   reported it as a way back *an operator has*. That is the arm supplying the means for the act it grades,
   one row after the loop was told. The correction — that this unit grades EXISTENCE and never MEANS — is
   written into `CONTRACT.md` §2, §8.1 and both failure messages, because I do not trust a later round (or
   me) to remember the distinction from a paragraph.
4. 🚨 **I PARKED `main` ON A STACK OF TWELVE `temp-mutant` COMMITS AND THEN SPENT A WHILE BELIEVING D0 HAD
   CAUGHT SOMETHING.** Detail and the standing rule it earns are §7. It is the fourth instance of the
   incident the orientation check exists for, and the first one whose cause is a reviewer running the exam
   against itself.

---

## §7 🚨 A NEW STANDING RULE, EARNED THE EXPENSIVE WAY: **`gates/D0` MUST NEVER RUN CONCURRENTLY WITH ITSELF**

**What happened.** I launched `go test ./gates/D0/...` in the background, and — reading an empty log file as
"not finished" — started a second run in the foreground. **`gates/D0`'s own arms drive the mutant runner,
which COMMITS `temp-mutant` commits to `main` and undoes them afterwards.** Two runs interleaved: one run's
undo raced the other's setup, and `main` came to rest on **twelve `temp-mutant` commits**, the topmost of
which had replaced `scripts/check-gates-protected.sh` — **the rule that stops the builder editing its own
exam** — with a 25-byte `exit 0`.

⭐⭐ **AND `git status` WAS CLEAN THROUGHOUT.** The mutation is not in the working tree; it is *in HEAD*.
`git diff` says nothing, `git status` says nothing, and `git show HEAD:scripts/check-gates-protected.sh`
faithfully prints `exit 0` because that is genuinely what HEAD says. **This is `24RUN-P11`'s shape and the
`main`-parked-on-a-mutant family, arrived a fourth time** — and the tell is not the tree, it is
`--exam-residue`.

**How I misread it, which is the part worth recording.** D0 went red on eight arms; I read the reject-half
message — *"a build-loop commit touching gates/ was ACCEPTED. The builder can edit its own exam"* — as a
finding. It took a worktree at my own commit going GREEN on the same arm to show that **the difference was
not the commit, it was the repo I was standing in.** ⭐ *When a gate reds in your working tree and greens at
the same commit in a fresh worktree, the finding is your tree.*

**And one detail that cost me twenty minutes: a backgrounded `go test … > log; echo EXIT=$?` reports the exit
status of `echo`, not of the test.** The background run was reported "exit code 0" and was nothing of the
kind. **Never read a compound background command's status as a gate's verdict.**

**The repair**, recorded so the next instance is cheap: every commit in `b1a3068f..HEAD` was verified to be a
`temp-mutant` commit and `b1a3068f` verified an ancestor; a backup tag was taken; `git reset --hard b1a3068f`;
then `scripts/check-gates-protected.sh` re-measured at **7864 bytes**, `--exam-residue` silent, `git status`
clean. Because no honest work sat on top, the residue commits left HEAD's ancestry entirely and no
`--exam-clear --dismiss` was needed (which is what `24EXAM-P1` is owed for the case where they cannot).

**D0's true state, measured once, alone, after the repair: `ok 383.857s`, and `--exam-residue` silent after
it.** D0 was never red about my work.

**THE RULE.** Add to the standing operational list, beside *"the mutant runner and the RAM-scratch probe must
not run concurrently"* and *"nothing may `git commit` while a `gates/D0` run is in flight"*:
🚨 **`gates/D0` (and any `--apply-all`) MUST NEVER RUN CONCURRENTLY WITH ANOTHER INSTANCE OF ITSELF — they
both commit to `main`, and the loser of the race leaves the exam's own protection rule stubbed out in HEAD
with a clean `git status`.** And: **re-run `--exam-residue` AFTER any D0 or mutant run, not only at
orientation.** Mine was clean at orientation and the incident happened afterwards.

---

## §8 ONE THING FOUND IN THE TREE, NOT MINE

`.wip-parked/record-fault-named-acts/` is an untracked, parked gate unit — **`r92`'s earlier draft for
`24REC-P14`**, superseded by `gates/record-fault-destructive-route`. Its property is *every act the appliance
NAMES must earn its place*, which is the **naming** direction, not this pass's converse, so it does not
overlap `gates/record-fault-terminal-claim` and it is **not** the property I refused in §2.4. Recorded so the
next round neither rediscovers it nor mistakes it for either.

---

## §9 STATE AT HANDOFF

- **`gates/record-fault-terminal-claim`: `G-TRM-a` GREEN, `G-TRM-b` RED.** The red is `24REC-P16` and it is
  the BUILDER's. `mutants/` is empty and stays empty until the fix lands — the acceptance mutant pass is the
  reviewer's next act on this unit and it is what makes it done.
- **`gates/record-fault-destructive-route`: both arms GREEN**, `mutants/` still empty. ⚠️ **That unit is now
  ACCEPTED-SHAPED BUT UNCERTIFIED** — it is at §2's phase A and its acceptance mutant pass is owed. ⚠️ And
  `G-DRT-b`'s green is a green about an empty set (§2.1); a mutant that re-installs a named destructive act
  is the one that would make it mean something again.
- **`gates/record-fault-retraction`: 8/8 RED, certified.**
- **Two things I refused to answer and left visible:** whether an appliance with no terminal owes its
  operator the way back (`CONTRACT.md` §8.6, unowned), and the three-unit composition
  (`REPORT-24REC-P14` HOLE 1, unowned).
- **`gates/D0`: `ok 383.857s`**, run alone after the §7 repair. `--exam-residue` silent afterwards.
- `--exam-residue` silent at end of pass; `git status` clean but for the pre-existing `.wip-parked/`.
- **NEXT REVIEWER ACT, in order:** (1) the acceptance mutant pass for `gates/record-fault-destructive-route`
  — it is green and uncertified, and its first mutant should be the one that re-installs a named destructive
  act, so its empty-set green is measured rather than assumed; (2) `24REC-P15` (the act with no MEANS —
  ⚠️ do NOT key a gate on the `SC-REPAIR-ACT:` marker; execute the printed line and re-read the surface);
  (3) `gates/record-fault-retraction` §8.5's log-channel repair, for which §7.1's differential idiom is now
  measured in two units.
