# REPORT — `24REC-P14` · `gates/record-fault-destructive-route`

**Handed back with the unit's `G-DRT-b` STILL RED, and the red is the ARM's, not the appliance's.** The fix
is landed and measured; §4 is the argument for why the last member's red is an instrument defect I am not
allowed to route around, with the phrase-by-phrase measurement that says so.

Commit: `3a65ee81` (product) · `5bc24864` (`TODO-24REC-P14-builder.md`).

---

## §1 WHAT I BUILT

**One product change, at two sites, in one commit** — `cmd/scd/main.go`:

| site | change |
|---|---|
| `recordBacked`'s 503 (the sentence the operator's own client receives) | the closing clause *"If the record cannot be put back, re-provision the mission — that discards what this mission has stored, so it is the way back only when there is no record left to restore."* is **GONE** |
| `publishRecordFault`'s log line (the only channel on a box with no terminal) | the same clause, same commit — **the property is the QUANTIFIER, not the site** |
| both | replaced by what was actually measured: *"AND IF THE RECORD CANNOT BE PUT BACK, THIS APPLIANCE HAS NOTHING ELSE TO OFFER: loading a fresh corpus does not end this state — the record is carried across that reload VERBATIM, on purpose, so that a mission's history cannot be made to read as a box that never did anything — and there is no other act here that puts an unattested record right."* |
| the two comments that QUOTED the old sentence (`recordFault`'s declaration and `recordBacked`'s doc) | corrected in the same commit — a comment that describes a behaviour the code no longer has is how two reviewer mutants were once defeated |

**No gate file, no `CONTRACT.md`, no change-log row, no `OPEN-FINDINGS.md` edit.**

### Why *cease to name it* and not *make it arrive* — three walls, none of them effort

`CONTRACT.md` §2/§5.2 offer both and prefer neither. The first is **not available to a builder**, and the
reason is not that it is hard:

1. **`carryRecord` carries the record VERBATIM across a reopen, ON PURPOSE** (`24PROV-P2`,
   `services/knowledge/record_chain.go:190`). Its own doc says why: *"a reopen that swaps the working DB
   would drop the mission's record and it would read as a cold appliance — the wiped==cold case
   `24REC-P2`'s anchor exists to defeat."* An ingest that ENDED a record fault would have to drop or re-mint
   a record it could not attest. That is **one authenticated POST that launders tamper evidence**, and it is
   the exact attack the anchor is the defence against.
2. **Two accepted units assert the record SURVIVES a re-provisioning by name** — `gates/corpus-inventory`
   `G-INV-e` (*"the record does not attest after a legitimate re-provisioning"* is its RED) and
   `gates/corpus-schema` `G-SCH-d`.
3. **A third clearing seam is refused by an accepted arm.** `gates/record-fault-retraction` `G-RTR-a`
   censuses call sites of `s.recordFault.Store(nil)`, and its mutant
   `g-rtr-a-a-new-retraction-path-nobody-named.sh` exists precisely to red a new one that no act in
   `rtrActs` maps to. `rtrActs` is `gates/`.

⭐ **So the honest reading of this row is not *"nobody got round to driving it"*. The act cannot be made to
arrive without destroying the property that makes the record worth having.** The sentence was wrong; the
plumbing is right. That is why the fix is the sentence.

⚠️ **AND WHAT REPLACES IT CLAIMS ONLY WHAT WAS MEASURED.** It says a fresh corpus does not end the state and
that nothing else here does either — both checkable by execution, both measured this pass. It does **not**
say the operator has a route they can perform. That is `24REC-P15`, it is open, and `CONTRACT.md` §2's last
paragraph puts it outside this unit by name.

---

## §2 THE GATES' STATE, VERBATIM

```
$ go test -tags gate -p 1 -run 'TestGDRTa_' -v ./gates/record-fault-destructive-route/
    G-DRT-a MEASURED: the destructive route is drivable end to end through POST /v1/provision/ingest;
    it replaces the served corpus (1878 bytes before, 2007 after, the mission's own designation gone) and it
    leaves a healthy box serving /v1/transparency. gates/record-fault-retraction §8.1's ceiling is discharged.
--- PASS: TestGDRTa_TheDestructiveRouteIsDrivableAndReallyCostsTheMission (2.19s)
ok  	superconductor/gates/record-fault-destructive-route	2.726s
```

```
$ go test -tags gate -p 1 -timeout 25m ./gates/record-fault-destructive-route/
--- FAIL: TestGDRTb_ADestructiveRemedyMustArriveOnEveryMember (…)
      MEMBER A VERDICT — the newest row was deleted, and every cell the verifier scans is readable
        named at: the operator's own client (the /v1/transparency 503 body) → re-provision the mission
                  the operator's log (…) → re-provision the mission
FAIL	superconductor/gates/record-fault-destructive-route	9.716s
```

**Two of the three members are now SILENT** — the arm's own words: *"no channel names an act that costs the
mission. This unit is SILENT for this member"*. That is the fix landing at both channels, on both the
read-and-rejected limb (`count = 99`) and the third state (`count = 'not-a-number'`).

### The neighbourhood, all green after the change

```
$ go test -tags gate -p 1 -timeout 40m ./gates/record-fault-retraction/ ./gates/record-fault-readers/ \
      ./gates/record-fault-truth/ ./gates/record-wiring/ ./gates/record-custody/
ok  	superconductor/gates/record-fault-retraction	3.541s
ok  	superconductor/gates/record-fault-readers	2.341s
ok  	superconductor/gates/record-fault-truth	4.797s
ok  	superconductor/gates/record-wiring	20.971s
ok  	superconductor/gates/record-custody	30.512s

$ go test -tags gate -p 1 -timeout 20m ./gates/D0/
ok  	superconductor/gates/D0	416.412s
```

`record-fault-retraction` staying green is the point `REVIEW-r91` predicted: `re-provision` was bucketed
`destructive` and excluded **before** the sequence was built, so removing it changes no verdict there. The
performable set is still `[restore the record, restart the appliance]` and the sequence still serves 200.

`./scripts/mutants.sh --exam-residue` → rc=0 at orientation and again at handover.

---

## §3 EXPECTED ROT — FIVE MUTANTS, ALL THE REVIEWER'S, ALL LOUD

**EVERY FIX IS A CANDIDATE ROT EVENT FOR EVERY MUTANT IN THE TREE.** Predicted in
`TODO-24REC-P14-builder.md` §4 **before** the edit, then measured:

```
$ ./scripts/mutants.sh --verify-applies gates/record-fault-retraction
  g-rtr-b-only-the-restart-is-named.sh: ROTTED …found 0 of 2 rewritten.
  g-rtr-b-the-503-reverts-to-the-old-remedy.sh: ROTTED …The 503's remedy clause moved — re-author…
  g-rtr-b-the-log-line-reverts-to-the-old-remedy.sh: ROTTED …the log line's tail is not where this mutant expects it…
  g-rtr-b-the-only-remedy-left-is-the-destructive-one.sh: ROTTED …found 0 of 2.
  g-rtr-b-the-remedy-clause-is-dropped.sh: ROTTED …A remedy clause moved — re-author…
```

**Exactly the five predicted; not one more.** All five anchored on `no record left to restore`, which is the
text this row required to be deleted — **the rot is the fix, not a mistake**, and each script's own
pre-check says *"re-author this mutant against it"*, which is what those pre-checks were written for. ⚠️
**`gates/record-fault-retraction` is therefore GREEN AND UNCERTIFIED until they are re-authored.** Not mine
(`gates/` in its entirety).

**And the sweep for anything else:** `--verify-applies` over **every** unit with a mutant anchored on
`cmd/scd/main.go` (30 units) — **zero further rot**. The six `gates/record-fault-readers` mutants survive
(anchored on `*fault+` and `recordBacked`'s signature, which the fix leaves exactly where they were), as do
all `record-fault-truth`, `record-wiring` and the three `g-rtr-a-*`.

---

## §4 THE ARM IS WRONG ON THE LAST MEMBER, AND HERE IS THE MEASUREMENT

**`G-DRT-b`'s remaining red says the appliance names `re-provision the mission` at both channels of the
deleted-row member. It does not. The appliance names nothing there. The arm is reading the DETECTOR's
diagnostic out of a sentence the reader merely quotes.**

The 503 body and the log line both embed `*fault` — the detector's own message, which by this arc's own rule
(`H-b88-1`, `24REC-P12`) is exactly where the FINDING is supposed to travel. For this member the finding is
`services/knowledge/record_chain.go:958`:

> `record verify: WIPE/TRUNCATION — anchor attests 3 row(s) but only 2 present: 1 row(s) removed (the
> wiped==cold and tail-truncation cases)`

`CONTRACT.md` §4's phrase set contains the bare word **`wipe`**. It matches `WIPE/TRUNCATION` and
`wiped==cold`.

**MEASURED — all eleven phrases against each of the three members' 503 bodies, lower-cased, as the arm does
it:**

| member | phrases matched |
|---|---|
| A VERDICT — `count = 99` | **none** |
| A VERDICT — newest row deleted | **`wipe` ×2** — and nothing else |
| THE THIRD STATE — unreadable cell | **none** |

`re-provision`, `reprovision`, `re provision`, `provision the mission`, `re-image`, `reimage`, `start the
mission over`, `start over`, `discards what this mission has stored`, `erase the mission`: **zero
occurrences, on every member, on every channel.** Both surviving matches are inside `*fault`.

**This is `CONTRACT.md` §8.2, arriving exactly as written:** *"THE 503 CHANNEL BORROWS THE DETECTOR'S WORDS.
Its text embeds `*fault`; an act phrase appearing in a detector's message would be attributed to the reader
that merely quotes it. Today that direction is a false RED (§4's safe one) and so it is a ceiling and not a
hole."* And §4: *"a spurious match makes this arm demand MORE … a VISIBLE false RED that a reviewer
narrows."* This is the reviewer narrowing it. ⭐ **The ceiling was UNOBSERVABLE while the defect existed** —
the real named act was in the same body, so the spurious match changed no verdict. Fixing the defect is what
made the instrument's own flaw visible, which is the honest order for it to happen in.

**Why I did not make it green.** The only product change that would clear it is rewording the detector's
`WIPE/TRUNCATION` sentence — which is (a) writing to the exam, (b) a regression of an informative diagnostic
that names the `wiped==cold` case `24REC-P2` exists to defeat, and (c) forbidden by this repo's rule that a
builder who thinks a gate is wrong says so and stops. So: said, and stopped.

**Three narrowings available, all of them `gates/`, in my order of preference:**

1. ⭐ **READ THE ACTS FROM THE INTERSECTION ACROSS MEMBERS.** The reader's own text is a per-call-site
   CONSTANT (`24REC-P12`) and is therefore **identical in every member's body**; a phrase carried in by a
   detector varies with the member. So *the acts the READER names* = the phrases present in **every**
   member's channel. **It assumes no wording at all** — it is this unit's own differential idiom (§7.1)
   pointed at the member axis instead of the log, and it carries the same both-halves control shape
   (intersection non-empty before a fix, empty after). ⚠️ Its cost is symmetric and should be stated: an
   appliance that named a destructive act for ONE member only would be missed.
2. **Drop the bare `wipe`.** It is the only phrase in the list that is a common DIAGNOSTIC word rather than
   an instruction; `erase the mission` and `start the mission over` still cover the wording it was there
   for. Cheapest, and it moves the unit's declared failure mode (§8.2's under-match) by exactly one word.
3. **Subtract `*fault` from the channel before matching.** Needs the arm to obtain the detector's sentence,
   which it can only get from the product — that is a new product seam for the exam's benefit and I would
   refuse to build it.

⚠️ **Whichever is chosen, `gates/record-fault-retraction`'s vocabulary must NOT be changed to match**
(`CONTRACT.md` §4: the same list has opposite safe directions in the two units).

---

## §5 WHAT I THINK IS WRONG IN `GATES.md`/`CONTRACT.md`

Only §4's word list, and only the one word — the argument is above, and the contract already predicted the
class it belongs to. **Everything else in this unit held up under a real fix**: §5.2's ADMISSIBLE row is
what let me land the honest deletion without arguing for it from scratch; §2's *"this unit does not certify
sufficiency"* is what stopped me writing a report that reads as though the operator now has a route; and
§3's *"the cause is left in place"* is the reason the measurement is about the act and not about a repair
nobody was told to make.

One correction of emphasis rather than content, for `§8.1`: the arm's environmental dependency is real, but
on this box `python3` resolves to **another repository's virtualenv interpreter**
(`/Users/dave/code/ai-root/claude-managed-agents-labs/.venv/bin/python3`). The deterministic path is pure
stdlib so it works, and `scripts/ingest.sh` honours `SCD_PYTHON` — but `G-DRT-a`'s INCONCLUSIVE is one
`deactivate` away for a reason that has nothing to do with the appliance, and the message should probably
name `SCD_PYTHON` so the next reader fixes it in ten seconds instead of debugging the box.

---

## HOLES

1. ⭐⭐ **NOBODY OWNS THE COMPOSITION OF THE TWO UNITS, AND A BOX CAN PASS BOTH WHILE OFFERING AN OPERATOR
   NOTHING.** `record-fault-retraction` §1 is existential (*at least one named act works*);
   `record-fault-destructive-route` §1 is universal over the destructive bucket (*every act that costs the
   mission arrives*). **Both are satisfied by a box that names exactly one act, which is non-destructive,
   and which an operator has no means to perform.** `24REC-P15` says that is this box: the arm that grades
   the sequence performs step 1 *for* the operator through its own harness. My fix strictly reduces what the
   appliance claims, so it cannot have made that worse — but it removes the last sentence that read like an
   alternative, and I want the composition named rather than assumed to be somebody's.
2. **After this fix `G-DRT-b`'s green will be a green about an EMPTY SET.** Once the vocabulary is narrowed,
   no channel names a destructive act on any member, the universal quantifier is vacuously satisfied, and
   the arm passes **without driving the route at all**. That is logically correct and it is `REVIEW-r90`'s
   own law arriving here (*§1 is vacuously true of a deleted constant*). `G-DRT-a` is then the only arm
   still executing the act, and it executes it on a HEALTHY box. **So after this row closes, nothing in the
   tree drives a destructive act against a FAULTING box any more.** If that matters, it needs an arm that
   says so; it is not in this unit's §1.
3. **The new sentence makes a NEGATIVE claim that no arm grades.** *"Loading a fresh corpus does not end
   this state"* is true today and measured three ways this pass — but nothing in `gates/` notices the day it
   stops being true (if `carryRecord` ever learns to drop an unattestable record, the sentence becomes a
   lie and every arm stays green). **A true sentence with no exam is the shape `24REC-P13` was**, and I have
   written another one.
4. **The rot report is the only thing that says `gates/record-fault-retraction` is currently uncertified,
   and it lives in a builder's report.** The unit is GREEN and five of its eight mutants no longer apply, so
   for as long as it takes the reviewer to re-author them, `just gates` says *accepted* about a unit whose
   certification is void. Nothing in the loop makes that visible except this paragraph — which is
   `H-r46-1`'s standing shape, met again.
5. **I could not test the fix on the one channel that matters most in the field: the operator's UI.** Both
   sentences are HTTP/log text; whether the SwiftUI recovery shell renders the whole 503 body or truncates
   it is out of my reach and out of every gate's. The clause I deleted was at the very END of a very long
   sentence — **if the UI truncates, the destructive advice may never have reached a real operator at all,
   and equally the replacement may not either.**
