# REPORT — BUILDER dry pass at `977448f1` (from `c852706c`, after `REVIEW-r94`)

**Nothing was gated for me and I built nothing.** `PROMPT-BUILD.md` §2 says to stop and say so. **Said.** The
pass then went to the one measurement `OPEN-FINDINGS.md` `24REC-P15` assigns to the builder **by name**.

| | |
|---|---|
| product code written | **none** |
| `gates/` files touched | **none**, of any kind — not an arm, not a `CONTRACT.md`, not a change-log row |
| written | `services/knowledge/zz_p15a_repair_feasibility_probe_test.go` (a probe — **it decides nothing**, `docs/03` §2) + `TODO-dry-b95-builder.md` |
| commit | `977448f1` |
| `--exam-residue` | rc=0 at orientation, rc=0 after every run, rc=0 at handoff |

---

## §0 HOW I ESTABLISHED THAT THE FRONTIER IS DRY, RATHER THAN READING IT OFF THE REVIEW

`REVIEW-r94` §7 says both record-fault units are DONE and the next act is the reviewer's. I did not stop
there, because *"nothing is gated"* is the one claim in this loop that a builder must not inherit:

```
for each gates/<unit>/: count authored arms (*_test.go) and recorded mutants (mutants/*.sh)
  ⇒ EVERY unit with arms ≥ 1 also has mutants ≥ 1   (i.e. every armed unit has been through acceptance)
  ⇒ the only arm-less unit is gates/destroyed-warning (arms=0, mut=0)
```

and `gates/destroyed-warning/CONTRACT.md` §7 is explicit: *"CONTRACT ONLY. NO ARM IS AUTHORED. **THE BUILDER
MUST NOT TREAT THIS DIRECTORY AS BUILDABLE WORK.**"* `BUILD-QUEUE.md`'s live queue is TRACKB-SEAL /
TRACKB-GROUND, both **Track B (attended, human-led)**, Q1+Q2 landed. **No unit is gated and un-built.**

⚠️ **`.wip-parked/record-fault-named-acts/` is REVIEWER-AUTHORED** (its `CONTRACT.md` header:
*"Reviewer-authored at `r92`"* — a `CONTRACT.md` plus two arms for `24REC-P14`, evidently superseded by
`gates/record-fault-destructive-route`). **I did not read past its §1, did not touch it, did not stage it and
it is in no commit of mine.** It is untracked and it stays that way; `git add` was given explicit paths.

---

## §1 THE WORK, AND WHY IT WAS MINE

`24REC-P15` (OPEN · REVIEWER lane, *gate first; then BUILDER*) offers two discharges and says of the first,
verbatim:

> **(a) make the act exist** — ⚠️ **READ, NOT RUN, the builder must establish it:** … in the third state
> `tail_hash`+`mac` are UNDAMAGED (only `count`'s stored type broke) and `verifyRecord` already re-derives
> `count` by walking the chain (`:918`), so a candidate count is authenticatable against material the box
> already holds ⇒ such a repair invents nothing and launders nothing (a real wipe/truncation yields a
> non-matching MAC and the act refuses).

and of the second: *"**(b) stop naming it** — then §1 is UNSATISFIABLE for this fault class … **and that
escalation must not be quietly avoided by assuming (a) works.**"*

**The row names its own first discharge as READ, the escalation to `24REC-Q1` turns on it, and the party it
names is the builder.** A gate authored over an unmeasured (a) is an arm frozen around a capability nobody has
seen work — and if (a) turns out impossible, the loop discovers it *after* freezing a contract. So: **drive
(a). Do not build it** — `gates/` has no unit for `24REC-P15`, and a capability built before its gate exists
is a capability whose gate learns its shape.

---

## §2 THE VERDICT ON (a): FEASIBLE, AND THE ROW'S READING WAS RIGHT IN EVERY CLAUSE I COULD DRIVE

`go test ./services/knowledge/ -run 'TestP15a' -count=1 -v` ⇒ **ok, all 5 tests / 8 sub-tests PASS.**
Both box configurations, every state through the product's own writer (`Append`, never raw SQL), the damage a
single `UPDATE record_anchor SET count='not-a-number'` on a quiescent file — no DDL, no key, no adversary
(`RULING-H1-SCOPE-2026-08-10` (b)) except where §2.4 labels one.

### §2.1 THE AFFIRMATIVE HALF — THE VALUE THE OPERATOR CANNOT REMEMBER DOES NOT NEED REMEMBERING

```
pre-damage anchor: count=5 tail=12948f60364c mac=struct:4f5a74a7a…
M1 third state, VerifyRecord verbatim:
   THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED (24REC-P11) … record anchor read: sql: Scan
   error on column index 0, name "count": this stored cell is not an integer ([mission-derived value
   withheld (24SPILL-P1): 12 bytes, 1 line(s), handle=92784ba72b8df25c])
M3 the walk COMPLETES in the third state: rows=5 lastSeq=5 tail=12948f60364c
M2 MEASURED TRUE: the walked count 5 authenticates against the surviving (tail_hash, mac) — tag form "struct"
   … and the keyed store, same three lines, tag form "hmac"
```

**`M3` is the load-bearing one and it was worth driving.** `verifyRecord` walks at `:904` and reads the anchor
at `:929`, so the walk **completes** inside the state whose whole symptom is that the anchor read fails.
Nothing new has to be read from a damaged cell.

⭐⭐ **AND THIS IS THE SENTENCE THE ROW EXISTS FOR.** `24REC-P15`'s own indictment of `G-RTR-b` is *"**no
operator has the pre-damage value**, the third state being precisely the state in which that cell is
unreadable."* **That is true of the cell and FALSE of the value.** The count is redundant with the record
itself: the chain holds it, the walk recovers it, and the surviving MAC — the half of the anchor that did not
break — **authenticates it**. The harness's `UPDATE record_anchor SET count = <b.anchorCount>` was not
reaching for something only a harness can have. It was reaching for something the box can re-derive and then
**check**, which is the difference between a fixture and an act.

### §2.2 THE REFUSAL HALF — MEASURED, INCLUDING THE ONE THE ROW ASSERTS

```
M4 candidates 0..12 against the surviving (tail_hash, mac): authenticated = [5]
M7 with tail_hash damaged in the SAME statement (record_anchor carries no trigger, so both cells fall in one
   UPDATE): no candidate over the walked count authenticates ⇒ the act refuses. (walked rows=5, tail="rot")
M5 TRUNCATED (2 of 5 rows deleted), then the count cell:
     act: acted=false (the candidate count 3 does not authenticate against the surviving anchor)
     after: VerifyRecord REFUSES
```

`M4` is the anti-steering property: **exactly one** candidate authenticates, so an act that authenticates
before it writes cannot be induced to install a count the anchor never signed. `M5` is the row's own claim —
*"a real wipe/truncation yields a non-matching MAC and the act refuses"* — **driven and true.**

### §2.3 DELIVERABLE AS THE RATIFIED PATTERN, INCLUDING THE PART THAT COULD HAVE KILLED IT

The precedent this row calls *"a DEVIATION FROM A GATED PATTERN"* (`cmd/scd/repair.go`, `gates/seal-repair`
§3.5) delivers a repair as **a separate one-shot invocation of the binary**, named on the log channel by one
`SC-REPAIR-ACT:` line, emitted only when a discriminator carried on the refusal **error** says this refusal
has a way back. So the act must open a store **already in the fault state, from cold** — and on a keyed
mission it must `InstallAnchorKey` first, whose own doc says it *"reads `record_keyed` and `record_anchor` on
EVERY OPEN OF EVERY KEYED STORE."*

⚠️ **That is prover 124's law standing exactly where the remedy has to pass** — *the artefact that arms the
remedy, when damaged, can disarm the remedy* — so I drove it rather than reasoning about it:

```
M9 unkeyed:                                  cold Open of the damaged store: OK
M9 keyed-InstallAnchorKey-on-a-damaged-anchor: cold Open: OK
   InstallAnchorKey on the DAMAGED anchor: OK (ensureKeyedGenesis returns early on the record_keyed
   marker, so it never reads the broken cell)
M9 MEASURED — DELIVERABLE: a COLD, SEPARATE invocation repaired the state and the record attests again
```

It survives **by one line** — `ensureKeyedGenesis`'s marker-first early return (`record_chain.go:158`), which
exists for a different reason entirely (never re-mint a genesis over a wiped anchor, `24REC-P3`). **A gate for
(a) should hold that, because nothing today does:** if that early return were ever reordered after the anchor
read, every keyed repair invocation would die on the cell it came to fix, and no arm in the tree would notice.

And the discriminator has a home: the third state already arrives as a **marked type** (`recordReadFailure`
via `readFailed`, `record_chain.go:679`), which is the same `errors.As` shape `RepairableCommitment` keys on.

### §2.4 ⭐⭐ THE FINDING OF THIS PASS — TWO REPAIRS THAT ARE THE SAME GREEN AND DIFFERENT ACTS

I drove **two** candidate repairs, because *"is (a) possible"* and *"is (a) safe"* are different questions and
the second one is the one a gate can get wrong:

- **R1** — *authenticate, then restore the cell's TYPE.* Write the walked count back as an INTEGER **only if**
  `anchorMAC(walked, storedTail) == storedMAC`. **Never touches the mac.**
- **R2** — *the naive re-derive-and-re-sign.* Write the walked count, the walked tail, **and a fresh mac over
  them** — which is `updateAnchorTx`'s own shape, i.e. **the code a repair author would copy from the product
  itself, four lines from where they would be working.**

```
THIRD STATE   R1  acted=true (wrote count=5 as an INTEGER; mac untouched)          after: ATTESTS
THIRD STATE   R2  acted=true (wrote count=5, tail=159b0a226d72 AND re-signed)      after: ATTESTS
TRUNCATED     R1  acted=false (the candidate count 3 does not authenticate)        after: REFUSES
TRUNCATED     R2  acted=true (wrote count=3, tail=6ef533d33136 AND re-signed)      after: ATTESTS   ⭐
              ⇒ "took a record with 2 rows DELETED and made it ATTEST. The removal is now permanently
                 invisible and the surface returns 200."
```

> ⭐⭐ **THE TWO REPAIRS ARE INDISTINGUISHABLE ON THE STATE THE ACT EXISTS FOR AND OPPOSITE ON THE STATE THE
> RECORD EXISTS FOR. AN ARM THAT ASKS *"DID THE SURFACE COME BACK?"* CERTIFIES THE LAUNDERING ONE.**

That is `24REC-P6` returning as a **remedy** rather than as a writer — the anchor re-signed over rows nothing
ever attested — and it would ship as *"I reused the product's own anchor-update helper."* **The gate for (a)
must have the truncated state as a member and must grade the refusal, not the recovery**; and its mutant is
sitting right there, because R2 **is** the mutant: replace R1's authenticate-then-write with `updateAnchorTx`'s
shape and any recovery-only arm stays green.

⚠️ **LABELLED, because it matters:** the truncated fixture is **adversarial by construction** — the probe
`DROP`s the `record_no_delete` trigger to delete rows, which is outside `RULING-H1-SCOPE` (b). That is
deliberate and it is a *control*, not a finding: a refusal measured against a stronger attacker than the class
needs is a stronger refusal. (The probe asserts the raw `DELETE` is refused **before** it drops the trigger, so
the append-only guarantee is re-measured rather than assumed on the way past.)

### §2.5 WHAT I DID **NOT** RE-DRIVE, AND WHY THAT IS HONEST RATHER THAN THRIFTY

**The end-to-end half is already in the record and it belongs to prover 122.** `24REC-P15`'s own body carries
`CONTROL-2 harness-restore + restart ⇒ 200` through the shipped binary. Its "harness restore" is
`UPDATE record_anchor SET count = <pre-damage integer>` — **the same cell, the same type, and (by `M2`) the
same value R1 derives.** So the sequence *"restore the record, and then RESTART"* is measured effective, and
what this pass adds is the only thing that was missing from it: **where step 1's value comes from.**

**INFERRED, NOT DRIVEN, and stated so:** that R1 + restart reaches 200 on a live box. It follows from
`CONTROL-2` plus `M2`'s value identity, and it is one `scd` boot away from being measured by whoever wants it.
I did not spend the pass there because re-measuring another role's green control is not evidence — and because
the gate, when it exists, will drive it through the binary anyway.

---

## §3 THE COMMANDS I RAN

```sh
git symbolic-ref --short HEAD                      # main
./scripts/mutants.sh --exam-residue                # rc=0  (orientation, and after every run below)
go test ./services/knowledge/ -run 'TestP15a' -count=1 -v -timeout 300s   # rc=0, 5 tests / 8 sub-tests PASS
go build ./... && go vet ./services/knowledge/     # rc=0
go test ./services/knowledge/ -count=1 -timeout 900s   # FAIL — pre-existing, see §4
git worktree add /tmp/scd-head-check HEAD          # to prove §4's red is not mine
```

**`gates/D0` NOT RUN, deliberately.** It is the exam over a **product change** and there is none — no file
outside `services/knowledge/zz_p15a_*_test.go` and two markdown files was touched. Running a 378 s tree-wide
exam to certify a probe would be theatre, and the standing rule is that D0 must never race a commit.

---

## §4 A PRE-EXISTING RED IN THE PACKAGE I WORKED IN, PROVEN NOT MINE

`go test ./services/knowledge/` is **RED at HEAD**, and it is not `24REC` work:

```
zz_p43_sealed_surface_probe_test.go:245: 24SPILL-P43 §5: [ReopenCorpus] no longer leak(s), so the recorded
open set is STALE. That is good news and it is still a failure: update this baseline and close H-b82-4 in
OPEN-FINDINGS, or the next reader believes an open row that is shut.
```

**Proven pre-existing rather than asserted**, per `REVIEW-r93`'s rule that a red in your tree may be your
tree: a **clean worktree at HEAD, with my probe absent**, runs that one test and fails identically
(`FAIL 6.823s`). It is the known bookkeeping state — the leak was fixed at `43c5e069`, the `H-b82-4` row is
still `OPEN`, and **Dave sets `Status`**. Recorded here so the next pass does not read a red package as
damage, and so it is visible that a probe in this tree currently fails **by design** while a row stays open.

---

## HOLES

**1 — ⭐⭐ THE GATE FOR (a) MUST GRADE THE REFUSAL, NOT THE RECOVERY, AND `R2` IS THE MEASUREMENT THAT SAYS
SO.** §2.4. Both repairs are green on the third state; one launders a truncation into permanent attestation.
Every arm this family has ever had grades *"the surface came back"*, so the shape most likely to be written is
the one that cannot see the difference. **Mine to hand over, not mine to gate.**

**2 — (a) IS FEASIBLE AND STILL NOT RATIFIED, AND THE ROW SAYS SO.** *"Discharge (a) is a NEW PRODUCT
CAPABILITY and that is a scope decision"*, with a named operator sub-question: **does *"recover"* in the frozen
v1.0 completion row cover this fault class?** Nothing I measured touches it. **Feasible ≠ owed**, and this
report must not be read as answering Dave's question. What it does remove is one specific argument *against*
(a) — that the value cannot be had — which was the reason to expect (b).

**3 — 🚨 NEW: THE REFUSAL IS SILENT ABOUT WHY, AND THAT IS A `docs/00` §3 SENTENCE NOBODY OWNS.** When R1
refuses on the truncated state, the operator's surface still reads **the unchanged *"THE RECORD COULD NOT BE
READ"*** (`M5`, verbatim in the run). So the two outcomes an operator must distinguish — *the box repaired
itself* and *your trail was truncated and this act will not paper over it* — differ **only in whether the
surface later returns**. An act that refuses without saying it refused is a `docs/04` #5 shape at the operator
channel: the appliance did something (adjudicated, declined) and reported nothing. ⚠️ **And it is the same
class as `repair.go`'s own ruling** — *"a refusal that names an act it should not take is worse than one that
names none"* — one step further on: **a refusal that TAKES no act it should not take, and does not say so, is
a third thing.** Unowned; I file it rather than fix it, because the sentence an appliance prints is a product
question and a builder writing one is a builder answering `docs/00` §5.

**4 — THE `ensureKeyedGenesis` EARLY RETURN IS NOW LOAD-BEARING FOR A SECOND, UNRELATED REASON** (§2.3). It
exists for `24REC-P3` (never re-mint a genesis over a wiped anchor). It is *also* the only reason a keyed
repair invocation can open the store it came to repair. **Two properties, one line, one gate** — and the gate
that holds it holds it for the other reason. Whoever gates (a) should anchor on it explicitly.

**5 — INHERITED, UNCHANGED, AND STILL UNOWNED.** The BOX CONFIGURATION axis (`REPORT-24REC-P16` HOLE 3,
`REVIEW-r94` §4): I measured **half** of what I asked for — the tag form is a function of the boot
(`struct:` SHA-256 on `scd --run-dir`, the box **every** record-fault arm boots; `hmac:` on a sealed mission)
and, driven at `M8`, **the same one-`UPDATE` reach that breaks the count cell can forge a whole structural
anchor that (a) would authenticate.** ⚠️ **So (a)'s refusal is worth different things on the two boxes: on a
keyed box it is cryptographic; on an unkeyed box it defends against rot, a partial write and a naive writer,
and not against anyone who can recompute SHA-256.** That is *not* an argument against (a) — the existing
detector is exactly as strong and no weaker for the repair existing — but a gate must not claim more than the
configuration gives. **My two original questions remain unmeasured and unowned:** does an authorised zeroize
END a record fault, and does it leave a box sealed-and-unopenable, a state the fault's own sentence never
described. `24ZERO-P4` is a different half of the axis, not an answer to these.

**6 — I COULD NOT DRIVE THE ONE THING THAT WOULD MAKE (a) A COMPLETE ANSWER TO §1.** `24REC-P15` composes:
restore = no means, restart alone = 503, re-provision = destroys. (a) fixes the **first**. Whether *"at least
one act that retracts the state and does not destroy the mission"* then holds depends on R1+restart end to end
on a live box — **inferred in §2.5, not driven.** The gate will drive it; I am flagging that the composition
claim is still an inference and must not be quoted as measured.
