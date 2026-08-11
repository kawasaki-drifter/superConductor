# REPORT `24REC-P12` — `gates/record-fault-readers` built: the reader's constant now says what the appliance DID

| | |
|---|---|
| orientation | `main`, `git status` clean, `--exam-residue` rc=0, `main` at `e9f04c15` |
| unit | **`gates/record-fault-readers`** — gated by the reviewer at `f3fff0b0`, `REVIEW-r89` §7 (*"that is a gated, unbuilt unit and it is the first one available"*) |
| arms before | `G-RFR-a` GREEN (census, green by design) · **`G-RFR-b` RED on `24REC-P12`** |
| arms after | **`G-RFR-a` GREEN · `G-RFR-b` GREEN** |
| product changed | `cmd/scd/main.go` only — `recordBacked`'s prefix constant, plus doc at the state's declaration and at the reader |
| `gates/` touched | **none.** Not a test file, not `CONTRACT.md`, not a change-log row, not a comment. |
| neighbours re-run | `record-wiring` ok · `record-fault-truth` ok · `worthalook` ok · `verbs` ok · `L2.2` ok · `wire` ok |
| rot debt | **zero** — `--verify-applies` over all 19 units whose mutants name `cmd/scd/main.go`; **and by EFFECT**: `record-wiring` **12/12 RED**, `record-fault-truth` **11/11 RED** |
| commit | `78aa592c` |

---

## §1 THE DEFECT, AND WHY ONE EDIT IS THE WHOLE OF IT

`recordBacked` opened every 503 with

> *"the appliance's append-only record **does not verify**, so this surface is refused: "*

a claim that a verification **ran** and its answer was **bad** — printed byte-identically for `24REC-P11`'s
third state, which is a record the appliance never managed to **read**. `H-b88-1` corrected exactly this
claim at **both publishers** at `cfe47287`. `recordBacked` is not a publisher: it READS `s.recordFault`, so
`G-RFT-b`'s census (keyed literally on `publishRecordFault`), the `H-b88-1` ruling, `b89`'s two-site reword
and the owed `H-b88-2` all walk past it — and this is the sentence the operator's own client receives on a
box with no terminal.

The constant now asserts only this appliance's own **act**:

```
this surface is refused because the appliance's append-only record has not come back attested — the
detector's own sentence follows, and IT is what says WHICH: that the record was read and did not hold, or
that it could not be read at all, in which case nothing was established about the trail either way
(24REC-P11): <*fault> — what the system has done cannot be served as fact while the trail is unattested
(docs/01: …). Restore the record or re-provision the mission.
```

*"has not come back attested"* is deliberately the **publishers' own formulation** since `b89` (*"did not
come back attested … says WHICH"*). Producer and reader now say the same thing, in the same words, about the
same set — which is the actual repair; a fresh wording that happened to dodge the vocabulary would have left
two sentences that only accidentally agree.

**The disjunction is exhaustive by construction, not by inspection.** `publishRecordFault` is reached from
exactly one guard, `errors.Is(err, ErrRecordUnattested)`, and `attestationOutcome` partitions everything that
carries it into *read-and-rejected* and *could-not-be-read* (`record_chain.go`, the inversion `b88` built).
So the constant is true of every member the guard can admit, including one nobody has enumerated yet.

## §2 WHAT I DID NOT DO, ON PURPOSE

**The REMEDY clause is untouched** — `CONTRACT.md` §2, `H-b89-2`, `24REC-Q1` is the OPERATOR's question about
what a fault should COST. §4's vocabulary contains no remedy word, so the finding-clause fix takes both arms
green with the remedy exactly where `r89` left it. That separation is mechanical and I confirmed it in the
measurement: the whole remedy sentence is inside the isolated CONSTANT SUFFIX and produces **zero**
vocabulary hits. ⚠️ It is still false about the **mechanism** — HOLE 1.

**No helper, no package-level `const`, no lifting the composition out of `recordBacked`** — `CONTRACT.md`
§5.6. It is also mechanically blocked, which is worth recording because it is the arm working rather than the
builder behaving: a `func (s *server) recordFaultText() string` is itself a **direct reader**, `G-RFR-a`
would put it in the census UNGRADED, and `rfrReaders` is `gates/` and not mine. The refused green is refused
by the exam, not by my restraint.

**The class beyond today's single reader** is where `G-RFR-a` is load-bearing, so the rule is stated at the
**state's own declaration** (`recordFault`'s field doc) rather than only at the site this round happened to
be standing on. A future reader meets the rule where it reads the state. ⚠️ *A comment is not evidence* —
the enforcement is `G-RFR-a`, and I am not claiming otherwise.

## §3 THE COMMANDS, VERBATIM

```
go test -tags gate -timeout 20m -v -run 'TestGRFRa|TestGRFRb' ./gates/record-fault-readers/
    --- PASS: TestGRFRa_EveryReaderOfTheFaultIsGraded (0.00s)
    --- PASS: TestGRFRb_TheComposedSentenceIsTrueOfEveryMember/recordBacked (1.97s)

go test -tags gate -p 1 ./gates/record-wiring/ ./gates/record-fault-truth/          ok   ok
go test -tags gate -p 1 ./gates/worthalook/ ./gates/verbs/ ./gates/L2.2/ ./gates/wire/   ok x4

sh scripts/mutants.sh --verify-applies gates/<u>   for all 19 units whose mutants name cmd/scd/main.go
    (L2.3 L5 bounded-read engine-words-seam corpus-live provision-reopen operator-runtime
     record-fault-truth record-wiring rest-plaintext seal-absence seal-repair seal-space
     sealed-exit-seam verbs wire zeroize-plaintext worthalook zeroize-staging)   — no ROT, no FAIL

sh scripts/mutants.sh --apply-all gates/record-wiring
    MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).   [12/12]
sh scripts/mutants.sh --apply-all gates/record-fault-truth
    MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).   [11/11]
```

`G-RFR-b`'s own isolation, after the fix:

```
CONSTANT PREFIX: "this surface is refused because the appliance's append-only record has not come back
                  attested — the detector's own sentence follows, and IT is what says WHICH: …(24REC-P11): "
CONSTANT SUFFIX: ") — what the system has done cannot be served as fact while the trail is unattested
                  (docs/01: …). Restore the record or re-provision the mission.\n"
varies with the member: "record verify: anchor MAC does not verify — the high-water anchor was tampered …"
                        "record verify: WIPE/TRUNCATION — anchor attests 3 row(s) but only 2 present …"
```

Both surfaces, both verdict members, against the third state. The forbidden vocabulary is now **absent from
the constants and present in the varying part**, which is where the finding belongs.

---

## §4 HOLES

### 1. ⚠️ THE REMEDY CLAUSE IS FALSE ABOUT THE **MECHANISM**, AND THAT IS NOT `24REC-Q1`
*"Restore the record or re-provision the mission."* names two acts. **Neither is the act that clears the
state.** `recordFault` clears when `attestRecord` next sees `err == nil` at a store-install seam
(`cmd/scd/main.go`) — so a reboot on a re-readable store clears it with nothing restored and nothing
re-provisioned, and an operator who does the destructive thing the sentence names has destroyed a mission the
box would have cleared by itself.

**The argument that this is separable from `24REC-Q1`:** `24REC-Q1` asks what a record fault should **COST** —
which surfaces, for how long. *Which act clears this state* is not a question about cost; it is a fact about
this binary, and the appliance is currently wrong about it on the only channel it has. `CONTRACT.md` §2 puts
the clause out of the arms' reach and I have obeyed that — a builder who rewords an ungraded clause is a
builder answering the exam's unasked question. **But it wants its own row**, and the row is not
`24REC-Q1`'s to swallow: even after the operator decides the radius, this sentence will still name two acts
that do not clear the state. `H-b89-2` deferred the publisher's copy of the same clause for the COST reason,
so the mechanism half has now been deferred twice for a reason that only covers the other half of it.

### 2. 🚨 `G-RFR-b` CANNOT SEE A FIX THAT IS A **DELETION** — MEASURED, NOT ARGUED
I deleted the prefix constant entirely (`http.Error(w, ""+*fault+" — what the system has done…"`), built the
shipped binary and ran the arm:

```
ok  superconductor/gates/record-fault-readers  2.376s
```

**GREEN with the constant gone.** The vocabulary is silent over the empty string, and the bite-control is
satisfied by the VARYING part, which no fix at this site touches. Probe reverted (`git checkout --`, tree
verified clean, binary rebuilt).

This is `114`'s law — *"does not contain X" is satisfied by DELETING text* — arriving on this axis, and it
matters for the reviewer's mutant pass specifically: **a mutant that deletes `recordBacked`'s prefix and
expects RED will find GREEN.** The arm grades what a constant may not **say**; nothing in the unit requires
it to say anything, so *"the operator is handed a raw detector sentence with no statement of what the box
did"* is a real regression this unit cannot distinguish from the fix. The cheap repair (assert the constants
are non-empty) is a **fixture-scaled constant** and I am not proposing it as one; the property-shaped version
is that the composed text must still identify **the act** — which is the thing `G-RFR-b` deliberately does
not read, because reading it is the *"does A contradict B"* grep §4 forbids. **I do not have a clean answer
and I am not going to invent one in a report.** It is `gates/`, so it is the reviewer's, and I have measured
it rather than suspected it.

### 3. THE SURFACE AXIS IS A SAMPLE — AND IT IS A **SMALLER** SAMPLE THAN THE CONTRACT SAYS
`CONTRACT.md` §8.1 names this. Concretely: `recordBacked` wraps **five** routes — `/v1/transparency`,
`/v1/worthalook`, `/v1/ask`, `/v1/report`, `/v1/compute` — and `rfrReaders` drives **two**. All five go
through the same closure, so the gap is genuinely small; recorded because §8.1 states the shape and not the
number, and the number is the thing a later round will want.

### 4. THE DISCRIMINATION NOW LIVES ENTIRELY IN THE **VARYING** PART, WHICH THIS UNIT DOES NOT GRADE
My constant tells the operator *the detector's own sentence says WHICH*. That is true today because
`attestationOutcome`'s paragraph says `THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11)`.
If that paragraph is ever shortened, the operator's page loses the discrimination and **`G-RFR-b` cannot
notice**: it grades only the part that does not vary. `G-RFT-a`/`G-RFT-d` own that sentence, and neither
knows this constant now depends on it. ⭐ **A CONSTANT MADE TRUE BY DELEGATING TO A NEIGHBOUR ACQUIRES A
DEPENDENCY NO ARM RECORDS.** Same shape as `H-b88-1`'s own fix at both publishers, which delegates to `err`
identically — so this is a property of the whole repair pattern, not of my edit.

### 5. `docs/` DID NOT ANSWER: WHAT AN OPERATOR IS SUPPOSED TO **DO** ON THE THIRD STATE
`docs/00` §3 says the system reports its own truth and `docs/00` §5 says there is no terminal. Neither says
what a person with no terminal does about a record that could not be read — and after this fix the appliance
says, correctly, *nothing was established either way*, followed by a remedy that assumes something was. That
is HOLE 1 seen from the operator's side and it is the strongest argument I have that HOLE 1 is a row.

### 6. NOT MINE, RE-STATED SO IT IS NOT READ AS DONE
`publishRecordFault`'s LOG headline (*"scd: RECORD DOES NOT ATTEST"*) still carries the same false claim on
the other channel, for every member including a record nobody read — `REVIEW-r89` §5, `CONTRACT.md` §8.4,
frozen by **four** accepted mutants across two units. **The REVIEWER's.** Untouched, and I confirmed the
freeze rather than recalling it: `grep -rn` over `gates/*/mutants/*.sh` for `recordBacked`'s own constants
returns **nothing** (which is why this repair cost zero re-anchors), while the log headline returns four.

---

## §5 NOTHING IN `GATES.md`/`CONTRACT.md` THAT I THINK IS WRONG

One clarification rather than a disagreement, for the reviewer's change log if it is judged owed:
`CONTRACT.md` §5.1 calls *"rewording `recordBacked` alone"* a **refused green**, and this pass is a reword of
`recordBacked` and nothing else. I read §5.1 as refusing a reword offered **as the discharge of the property**
— i.e. a fix that leaves the next reader free to inherit the defect — and not as requiring a structural
change that §5.6 and §6 then forbid. What makes the quantifier hold is `G-RFR-a`, which is the arm §5.1
itself names. If that reading is wrong, the two clauses are jointly unsatisfiable and the unit cannot be
built as written; I have stated the reading rather than routed around the question.
