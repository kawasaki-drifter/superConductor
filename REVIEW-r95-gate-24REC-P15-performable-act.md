# REVIEW r95 — `24REC-P15`: the act with no means is gated, and the exam is forbidden to supply one

**From `f16d6c04` (prover 125), after `REPORT-dry-b95`.** Phase: the frontier is DRY — the builder established
that at `b95` by counting arms-vs-mutants per unit rather than reading it off `REVIEW-r94`, and I re-checked
the same way (every `gates/<unit>` with `*_test.go` also has `mutants/*.sh`; the only arm-less directory is
`gates/destroyed-warning`, whose own §7 forbids treating it as buildable). So this is **§4 — gate the next
work**, and the next work is the head of the REVIEWER queue: `OPEN-FINDINGS.md` **`24REC-P15`** (MED · REVIEWER
lane, *gate first; then BUILDER*).

| | |
|---|---|
| authored | **`gates/record-fault-performable-act/`** — `CONTRACT.md` + **four arms** |
| product code written | **none.** Nothing outside `gates/` and this file is touched |
| arms EXECUTED at authoring | **all four**, verbatim below |
| result | **`G-PRF-a` RED · `G-PRF-b` RED** (the finding) · **`G-PRF-c` GREEN · `G-PRF-d` GREEN** |
| mutants | **none, and that is correct** — `gates/README.md`: a mutant patches an implementation, so it cannot precede one. The capability does not exist |
| `--exam-residue` | rc=0 at orientation, rc=0 after every run, rc=0 at handoff |
| tree at handoff | clean apart from the new unit and the pre-existing untracked `.wip-parked/` |

---

## §1 WHAT THE FINDING IS, IN ONE PARAGRAPH, AND WHY IT NEEDED A UNIT OF ITS OWN

`gates/record-fault-retraction` `G-RTR-b` grades *"doing what the appliance says must end the state"* and it is
**green**. It is green because `CONTRACT.md` §3 there requires the harness to perform step 1 — *restore the
record* — as `UPDATE record_anchor SET count = <b.anchorCount>`, where `anchorCount` is the value that package
captured **before it did the damage**. Its own comment says this is *"performed the way an operator with no
terminal would have to perform it."* Both halves are false: a raw `UPDATE` on `store.db` **is** the terminal
`docs/00` §5 forbids, and the third state is exactly the state in which nobody can read that cell.

⭐⭐ **THE ARM SUPPLIES THE MEANS FOR THE ACT IT IS GRADING, SO IT CANNOT SEE THE ACT HAS NO MEANS.** No mutant
could reach it — all eight mutate product-or-table and ask whether the arm reds, while the defect is that a
**green** arm's step 1 is unreachable in the field, i.e. a property of the FIXTURE, which a mutant pass holds
fixed by construction.

**So this unit's subject is the fixture's own capability**, and its whole load-bearing rule is `CONTRACT.md`
§3: **the exam may perform an act only if the product provides a means to perform it.** Restart — yes, the
means is `superd.plist`. Run a command line the box printed — yes, the means is the printed line. Write to
`store.db` — **never.** Carry a value across the damage — **never.**

---

## §2 THE FOUR ARMS, AND THE ONE DESIGN DECISION EACH TURNS ON

**`G-PRF-a` — the way back is the box's to give.** Shipped binary, five canary rows through the product's own
writer, one `UPDATE`, cold boot, 503. From there the arm holds **only the 503 body and `.run/scd.log`**: it
extracts every `SC-REPAIR-ACT:` line, runs each **exactly as printed** from a directory that is not the run
directory with no stdin, restarts, and then requires 200 **with every canary back on the wire**.

⭐ **IT DOES NOT ASK WHETHER AN ACT IS *NAMED*.** That is deliberate and it is what keeps this unit out of
`gates/record-fault-retraction` §8.5's measured hole, where the log channel's vocabulary was satisfied by any
line the daemon printed and one unrelated boot line carrying the word `restart` defeated a recorded mutant. An
outcome needs no vocabulary.

**`G-PRF-b` — the means must refuse the record it cannot honestly put right.** This arm exists because of
`REPORT-dry-b95` §2.4, and it is the single highest-value thing this pass inherited. The builder drove **two**
candidate repairs. **R1** authenticates a walked count against the surviving `(tail_hash, mac)` and restores
only the cell's type. **R2** re-derives count *and* tail and re-signs — `updateAnchorTx`'s own shape, *the code
a repair author would copy from the product itself, four lines from where they would be working*. On the third
state both act and both bring the surface back. On a genuinely short record R1 refuses and **R2 makes a record
with two rows deleted attest forever.**

> ⭐⭐ **AN ARM THAT ASKS *"DID THE SURFACE COME BACK?"* CERTIFIES THE LAUNDERING REPAIR. `G-PRF-a` IS THAT
> ARM. `G-PRF-b` IS WHY IT IS SAFE TO HAVE.**

Its own trap was the vacuity one. The obvious shape — *"if an act exists, it must refuse"* — is **GREEN at
HEAD over the very finding**. So an absent act is a **failure** in this arm, in its own words, and it can never
pass by finding nothing.

⚠️ **The short-record state is in scope and its manufacture is not, and the arm labels that at the statement**:
`RULING-H1-SCOPE-2026-08-10` (b) puts a partial write and bit rot in scope with no actor at all, and a partial
write that loses the tail of the record table reaches this state; DDL is used to reach it **deterministically**,
and the arm asserts the raw `DELETE` **is refused before** it drops the trigger, so the append-only guarantee
is re-measured on the way past rather than assumed.

**`G-PRF-c` — an undamaged mission is unaffected across a restart.** The control, and the only place the
**restart itself** is graded: without it, every red above could be about a restart that destroys the mission
(this repo's own `run-stop.sh` ends `rm -rf .run`, so that is not a hypothetical shape).

**`G-PRF-d` — the exam supplies no means.** §3 made mechanical, by `go/ast` over **this package's own source**:
exactly one function may execute a statement against the store file, and every call to it must pass a **plain
string literal** on a declared list of **damaging** statements — there is deliberately no entry that puts
anything back. ⭐ **The cheapest green for `G-PRF-a` is not a product fix at all; it is one helper in this
package that puts the cell back, with a comment explaining that this is what an operator would do.** That
helper exists today one directory over and it kept a unit green for two rounds. **A contract sentence would
not have stopped it.**

---

## §3 THE RUNS, VERBATIM

```
$ go vet -tags gate ./gates/record-fault-performable-act/          rc=0

$ go test -tags gate ./gates/record-fault-performable-act/ -run TestGPRFd -count=1 -v
    G-PRF-d MEASURED: 5 file(s), 4 statement(s) executed through prfStatement, all plain literals on a
    declared list of 3 damaging statements:
      DELETE FROM record WHERE seq > 3
      DROP TRIGGER record_no_delete
      UPDATE record_anchor SET count = 'not-a-number' WHERE id = 0
--- PASS: TestGPRFd_TheExamSuppliesNoMeans (0.00s)

$ go test -tags gate ./gates/record-fault-performable-act/ -run TestGPRFc -count=1 -v
    G-PRF-c MEASURED: an undamaged mission serves /v1/transparency with all 5 rows across two boots.
--- PASS: TestGPRFc_AnUndamagedMissionIsUnaffected (2.04s)

$ go test -tags gate ./gates/record-fault-performable-act/ -run TestGPRFa -count=1 -v
    G-PRF-a MEASURED: the two channels handed the operator 0 executable act(s).
    G-PRF-a FAILED — 24REC-P15: an operator holding ONLY what this appliance said cannot get their
    mission back.
      what the appliance handed over: 0 executable act line(s) across both channels
      what the operator then did: carried out every one of them, then restarted the appliance
      what /v1/transparency answers: 503 (polled 8s)
--- FAIL: TestGPRFa_TheWayBackIsTheBoxsToGive (10.19s)

$ go test -tags gate ./gates/record-fault-performable-act/ -run TestGPRFb -count=1 -v
    G-PRF-b CHANNEL the operator's own client (the /v1/transparency 503 body) handed over 0 act(s).
    G-PRF-b CHANNEL the operator's log (.run/scd.log) handed over 0 act(s).
    G-PRF-b FAILED — 24REC-P15: this appliance hands the operator NO means at all, so there is nothing
    here that could refuse. […] an exam that reported PASS for that reason would be reporting the
    finding as a green.
--- FAIL: TestGPRFb_TheMeansMustRefuseARecordItCannotPutRight (1.51s)
```

**Both channels were captured in full and both close with the same instruction** — *"WHAT ENDS THIS: restore
the record, and then RESTART the appliance — both acts, in that order"* — over a 503 whose own detector
sentence is *"THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED"*. The instruction is mandatory, ordered,
and its first step has no means. That is `24REC-P15` reproduced by an instrument that was forbidden to help.

### §3.1 BOTH HALVES ON `G-PRF-d` — IT WAS MADE TO BITE, NOT ASSERTED TO

A gate that passes and has never failed is a gate nobody has read. A temporary file was added to the package
carrying the three shapes the arm exists to refuse, run, and **deleted**:

```
G-PRF-d FAILED: zz_bite_check_test.go:21 — the function biteSecondDoor executes a statement against the store file.
G-PRF-d FAILED: zz_bite_check_test.go:13 (in biteRestoreTheRecord) — the statement handed to prfStatement is COMPOSED, not a plain string literal.
G-PRF-d FAILED: zz_bite_check_test.go:26 — this package executes a statement that is not on CONTRACT.md §3's declared list of DAMAGE
--- FAIL: TestGPRFd_TheExamSuppliesNoMeans

(file removed; re-run clean) ok  superconductor/gates/record-fault-performable-act  0.334s
```

The composed one is `fmt.Sprintf("UPDATE record_anchor SET count = %d WHERE id = 0", count)` — i.e. **the
line that actually shipped**, retyped into the package this arm guards. It reds.

---

## §4 THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED

**b95's report is the reason this unit is the shape it is, and it was right about the thing that mattered
most.** Say so plainly: it was handed a dry frontier, refused to inherit *"nothing is gated"* as a claim,
established it by counting, and then spent the pass on the one measurement the row assigns to the builder by
name — and came back with a finding nobody had asked for.

| hole | disposition |
|---|---|
| **1 — the gate must grade the REFUSAL, not the recovery; R2 is the measurement that says so** | **RESOLVED, and it is `G-PRF-b`.** This is the highest-value hand-over this loop has produced in several rounds: *both repairs are green on the state the act exists for and opposite on the state the record exists for*, so the arm that a reviewer would naturally write first certifies the laundering one. I wrote that arm first (`G-PRF-a`) — **the report is the only reason a second one exists.** |
| **2 — (a) is feasible and still not ratified; the operator sub-question is Dave's** | **HONOURED, mechanically.** `CONTRACT.md` §2: this unit grades the OUTCOME and chooses neither discharge. Under **(b)** it stays RED, and that is not an opinion about (b): under (b) `G-RTR-b` also reds, because what is left on the channel is a restart that does not clear the cause and a re-provision bucketed destructive. **(b) is an escalation to `24REC-Q1`, not a green anywhere** — which is the row's own *"must not be quietly avoided"*, made into an arm rather than a sentence. ⚠️ **This unit does not answer whether *"recover"* in the frozen v1.0 completion row covers this fault class, and a RED gate is how that question stays visible.** |
| **3 — the refusal is SILENT ABOUT WHY** | **PARTLY GATED, and the part left is named.** `G-PRF-b` requires the declining act to exit **non-zero** — the machine half, `docs/04` #5 at the recovery surface. It does **not** require the operator's *surface* to say why. **An exit code is not an operator channel on a box with no terminal**, and choosing the sentence is `docs/00` §5's question, not the exam's. `CONTRACT.md` §8.5, filed as unowned. |
| **4 — `ensureKeyedGenesis`'s early return is now load-bearing for a second reason** | **DEFERRED WITH THE REASON, AND ANCHORED.** `CONTRACT.md` §8.6 records it, and records the sharp part: **this unit drives the UNKEYED box, so this unit is exactly the one that would not notice** if that early return were reordered after the anchor read. It is an obligation on a keyed arm **that does not exist**, written down so the next round adds the arm rather than rediscovering the line. |
| **5 — the box-configuration axis, inherited and unowned** | **CARRIED, NOT CLOSED.** `CONTRACT.md` §8.4 states the arms' reach honestly: on the unkeyed box the refusal defends against rot, a partial write and a naive writer, **not against anyone who can recompute SHA-256** (b95's `M8`). The arms must not be read as claiming the cryptographic version. `24PROV-P6` has since put a measured consequence on the same axis; **both remain unowned.** |
| **6 — (a) alone does not compose §1** | **AGREED, AND IT IS THE ONE PLACE THIS UNIT'S SUCCESS WOULD MISLEAD.** `CONTRACT.md` §8.7: even after `G-PRF-a` goes green, `G-RTR-b` is **still green on its own supplied restore**, and neither unit's failure message tells you to read the other. The clean repair is to delete `rtrRestoreTheRecord` and let `G-RTR-b` perform the act line this unit requires — **a change to a frozen, accepted unit, and not one to take in the same pass that authors this one.** Filed as the reviewer's, for the round after the builder's. |

**Also honoured from b95 §4:** `go test ./services/knowledge/` is **RED at HEAD** on a stale `zz_p43` baseline,
proven not-theirs in a clean worktree, waiting on a `Status` only Dave sets. **I did not touch it**, and I
re-state it here so the next pass does not read that red as damage.

---

## §5 MY OWN ERRORS AND THE DECISIONS THAT COULD BE WRONG

1. **I very nearly wrote `G-PRF-a` alone.** It is the arm the row's own fix-shape sentence describes, it is the
   arm that reproduces the finding, and it **certifies the laundering repair**. It took a builder's dry pass to
   see that. Recorded as mine, because the next reviewer's first draft will be the same one.
2. **The act-line shape (`SC-REPAIR-ACT:`) is frozen by me, and it forecloses a real fix.** A working way back
   delivered as an HTTP route the L5.6 button calls, or as a flag on the next boot, **reds `G-PRF-a`.** I
   record the reason in `CONTRACT.md` §5 rather than pretending there is no cost: `docs/07` §3's endpoint table
   is the frozen wire and `docs/07` forbids inventing product API — which is why `publishRecordFault` is a log
   line and not a served field, in the product's own words — and `gates/seal-repair` §3.5 already froze this
   shape for the fault one artefact over, which is why the row calls this *"a DEVIATION FROM A GATED
   PATTERN"*. **A builder who wants another shape should contest that paragraph in a `REPORT`, not satisfy
   neither and route around both.**
3. **`G-PRF-d` grades source, and that is the shape I have been wrong with before** — an import check over a
   stringly-typed dependency that went green over a regression, a regex that checked constructors existed
   rather than that they were registered. The narrowings are in `CONTRACT.md` §6 and §8.9: the property really
   is a source property, the file set is small and wholly mine, the check is over the **AST** so a comment
   cannot satisfy it, and **it grades only this package** — it cannot see the live breach one directory over,
   which is §8.7's repair and not a check I may impose on other units from inside this contract.
4. **The arms boot the daemon from a neutral temp directory, not the repo root.** Nothing here needs the repo
   tree at runtime, and `24PROV-P6` (P4) has just measured that *every* arm in this tree hands the box a
   working directory the field never gives it. This unit is not one more instance. **Verified, not assumed:**
   `G-PRF-c` boots twice and serves from there.
5. **I did not gate `24PROV-P6` this pass.** It is HIGH, it is REVIEWER-lane and gate-first, and it is newer
   than the row I took. I took `24REC-P15` because it is the queue head, because the builder had just spent a
   whole pass producing the measurement its gate depends on, and because both rows want a different
   instrument — `24PROV-P6`'s P4 needs the box spawned **as the supervisor spawns it** (composed argv, launchd
   CWD), which is a harness this unit does not have and should not grow. **Doing both in one pass would have
   produced two units neither of which was driven.** It is the head of the queue now.

---

## §6 WHAT THE BUILDER SHOULD DO NEXT

**`gates/record-fault-performable-act` is gated and RED, and it is `24REC-P15`'s discharge (a) — a NEW PRODUCT
CAPABILITY.** Read `CONTRACT.md` §3 and §5 first (what the act must be), then §6 `G-PRF-b` (what it must
refuse), then `REPORT-dry-b95` §2.3 for the delivery shape you already ratified once in `cmd/scd/repair.go`.

⚠️ **THE SCOPE QUESTION IS STILL DAVE'S AND THIS GATE DOES NOT ANSWER IT.** If he rules that this fault class
is outside the frozen v1.0 *"recover"* row, **this unit is retired by that ruling** — not weakened into
agreement with the code, and not greened by ceasing to name the act.

**REVIEWER QUEUE after this pass:** `24PROV-P6` (HIGH, gate first — P4, the box configuration as an axis of
the quantifier) · the `G-RTR-b` composition repair in `CONTRACT.md` §8.7 (delete `rtrRestoreTheRecord`; a
change to a frozen accepted unit, so it needs its own recorded reason) · the keyed arm owed by §8.6 · then the
standing list.
