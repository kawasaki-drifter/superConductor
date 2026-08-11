# REPORT — `24REC-P16` · `gates/record-fault-terminal-claim`

**`G-TRM-b` is GREEN, and the report's first job is to say what that green means and what it does not.**
It means **no channel asserts terminality on any member**. It is **not** a statement that the appliance's
claim became true, and it is not a statement that the operator has a route. `CONTRACT.md` §8.4 says a green
here can never certify the universal negative TRUE; this fix removed the negative instead.

Commit: `654f3c4a` (product + `TODO-24REC-P16-builder.md`). Reviewer commit gating this: `b1a3068f` (`r93`).

---

## §1 WHAT I BUILT

**One product change, at two sites, in one commit** — `cmd/scd/main.go`. The property is the QUANTIFIER and
not the site, and this arc has now fixed one channel and left the other four times.

| site | change |
|---|---|
| `recordBacked`'s 503 — the sentence the operator's own client receives | the clause *"THIS APPLIANCE HAS NOTHING ELSE TO OFFER … and there is no other act here that puts an unattested record right"* is **GONE** |
| `publishRecordFault`'s log line — the only channel on a box with no terminal | the same clause, same commit |
| both | the sentence now stops at the half that was measured, and says so: *"AND IF THE RECORD CANNOT BE PUT BACK, LOADING A FRESH CORPUS DOES NOT END THIS STATE EITHER: the record is carried across that reload VERBATIM, on purpose, so that a mission's history cannot be made to read as a box that never did anything. **That is the whole of what this appliance has measured about this state, and the whole of what it claims.**"* |
| three comment blocks that DESCRIBED the removed clause | corrected in the same commit — `recordFault`'s declaration (rule 3's closing) and `recordBacked`'s ⚠️ paragraph both asserted *"this appliance has nothing else to offer"* / *"nothing else here does either"* in prose, so they went false with the sentence |
| `recordFault`'s declaration | **a fourth rule**, beside the three the state already carries: *a sentence composed around this state may not tell the operator that the state is terminal*, with the measurement and the reason the replacement names no act |

**No gate file, no `CONTRACT.md`, no change-log row, no `OPEN-FINDINGS.md` edit.**

### §1.1 WHY *CEASE TO ASSERT* AND NOT *MAKE IT TRUE*

`CONTRACT.md` §5.2/§8.6 offers both and prefers neither. **Making it true is not available to anyone.** The act
exists, it is not loop-invented, and it is the one this product's own intent document designs — `docs/00` §3
(*"one zeroize renders the whole workspace unrecoverable"*), §4 (*"Missions are a scope for shredding"*).
Making the claim true would mean **removing the product's designed answer to an unrecoverable workspace** so
that the sentence about it could stand. That is the sentence dictating the product.

### §1.2 AND I DID NOT NAME THE ACT IN ITS PLACE — three independent reasons

This is the judgement call in this pass and I want it argued rather than assumed:

1. **The act has no operator MEANS — `24REC-P15`, open.** `G-TRM-a` performs the discard *with its own hands,
   with the box stopped*; `CONTRACT.md` §2/§8.1 calls that a terminal and forbids citing the unit for the
   means question. **Naming an act an operator cannot reach is the `24REC-P15` defect installed deliberately
   at a second sentence** — the same shape as the destructive clause `24REC-P14` removed, which had never
   been driven by anything.
2. **It would red the accepted neighbour.** `gates/record-fault-destructive-route` §1 is *named ⇒ arrives,
   alone*, and its only driver is `POST /v1/provision/ingest`, which carries the record across verbatim and
   discards nothing. Any phrase in its §4 set (`wipe`, `re-provision`, `discards what this mission has
   stored`, `start the mission over`, …) makes that unit demand an arrival that cannot happen. ⚠️ **And
   paraphrasing to dodge its vocabulary would be worse than either** — it is routing around a gate with a
   thesaurus, and it would install exactly the invisible-miss that unit's §8.2 names as its own ceiling.
3. **The gate refuses to require it, in writing** (`CONTRACT.md` §5.2, §8.6, `REVIEW-r80`): **silence
   passes**, because a gate that requires a sentence dictates a sentence shape. Whether an appliance with no
   terminal *owes* its operator the way back is an unowned `docs/00` §5 product question, and a builder
   answering it in prose is a builder answering an operator question.

⚠️ **The cost is real and it is HOLE 2:** the operator is now **uninformed rather than misinformed**.

### §1.3 WHAT I REFUSED TO WRITE, AND WHY IT LOOKS LIKE THE HELPFUL THING

*"Every way back from here costs this mission"* is the sentence that wants to be written. **It is as
unmeasured as the one I removed, in the opposite direction** — one act was driven, and one act licenses no
universal claim either way. That is precisely how `24REC-P14`'s replacement went false: `REPORT-24REC-P14`
§1 records the belief that *"a fresh corpus does not end the state and nothing else here does either"* were
**both** *"checkable by execution, both measured this pass"* — the first was measured, the second was
inferred from it. **A universal negative is not a measurement of the one act you drove.** So the new sentence
states its own scope and stops.

---

## §2 THE GATES' STATE

```
$ go test -tags gate -count=1 ./gates/record-fault-terminal-claim/ -v
--- PASS: TestGTRMa_AWayBackExistsAndThisPackageCanSeeItArrive (12.24s)
--- PASS: TestGTRMb_APublishedClaimOfTerminalityMustBeTrue (0.84s)
ok  	superconductor/gates/record-fault-terminal-claim	13.581s
```

`G-TRM-b`, all three members, verbatim:

```
G-TRM-b MEASURED (A VERDICT — the anchor's count was moved to 99, …): no channel asserts that this
state is terminal. This unit is SILENT for this member.
G-TRM-b MEASURED (A VERDICT — the newest row was deleted, …): no channel asserts that this state is
terminal. This unit is SILENT for this member.
G-TRM-b MEASURED (THE THIRD STATE — a cell the reader must scan is unreadable, …): no channel asserts
that this state is terminal. This unit is SILENT for this member.
```

**`G-TRM-a` is unchanged and still drives the act every run** — 503 → discard → restart → 200, history 5 → 0,
with its restart-alone negative control still reaching 503. So the fix did not quietly remove the only thing
in the tree that performs a destructive act against a faulting box (`REPORT-24REC-P14` HOLE 2, discharged at
`r93`, still discharged after this).

⭐ **THE ATTRIBUTION CEILING (`r93` §4.2, `CONTRACT.md` §8.8) REPRODUCED IN MY RUN, AND IT DEGRADED SAFE.**
On the third state: `removed from the 503 body: false` — `core/opaque` mints the withheld-handle key once per
process, so a second process cannot reproduce a sentence carrying `handle=4457104021fa9fbf`. **That member
was therefore graded WHOLE, detector's sentence included, and still found no claim.** The strongest of the
three greens is the one where the narrowing failed.

### §2.1 THE NEIGHBOURS — the two sentences are shared, so all of them were re-run

```
$ go test -tags gate -count=1 -p 1 ./gates/record-fault-retraction/ ./gates/record-fault-destructive-route/ \
      ./gates/record-fault-readers/ ./gates/record-fault-truth/ ./gates/record-wiring/
ok  superconductor/gates/record-fault-retraction          3.653s
ok  superconductor/gates/record-fault-destructive-route   4.381s
ok  superconductor/gates/record-fault-readers             2.458s
ok  superconductor/gates/record-fault-truth               4.818s
ok  superconductor/gates/record-wiring                   21.847s
```

---

## §3 THE MUTANTS — EXECUTED, NOT ASSUMED, BECAUSE THIS EDIT IS EXACTLY THE ONE THEY WERE RE-ANCHORED FOR

`REVIEW-r93` §3 re-anchored five `G-RTR-b` mutants from the PROSE onto **the CALL** — the one `http.Error`
whose status is `ServiceUnavailable`, the one `log.Printf` whose arguments are `(detected, err)` — on the
stated grounds that `24REC-P16` would require that prose to move again. **It has now moved. The re-anchoring
holds, measured by execution and not by `--verify-applies`, which cannot see rot by EFFECT:**

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-retraction
  … 8 mutants …  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/record-fault-readers
  … 6 mutants …  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`--exam-residue` rc=0 after **each** run (`REVIEW-r93` §7's new standing rule), `git status` clean but for the
pre-existing untracked `.wip-parked/`, HEAD still `654f3c4a` — no `temp-mutant` commit survived either pass.

**The six anchor strings were counted before and after the edit and are each still exactly 1 in the whole
file** (comments included — the count is file-wide, which is why the new comment text quotes none of them):
`http.StatusServiceUnavailable)` · `, detected, err)` · `\t\t\t\t*fault+` · `this surface is refused because` ·
`RECORD DOES NOT ATTEST` · `func (s *server) recordBacked(h http.HandlerFunc) http.HandlerFunc {`.

**Tree-wide rot sweep** (`--verify-applies` over every unit with a `mutants/` dir): see §6.

---

## §4 ANYTHING IN `GATES.md`/`CONTRACT.md` I THINK IS WRONG

**Nothing is wrong.** Two observations for the reviewer's pen, offered as arguments and not as edits:

1. **§4's phrase set has concrete near-misses, and I can name three that a real editor would write.** §8.2
   already states the MISS is this unit's false green; these make the ceiling actionable rather than
   abstract. Checked textually against the list — none of them matches any listed substring:
   - *"there is nothing more this appliance can do"* (the list holds `nothing more it can do`);
   - *"no act this box has puts it right"* (the list holds `no other act`, `no act here`);
   - *"this is as far as this box can take you"*.
   ⚠️ **And the first is very close to what a tightening edit of my own replacement would produce.** If the
   reviewer wants the set broadened, the safe direction (§4) says broaden it.
2. **`G-TRM-b`'s pass path now runs to completion without ever driving the act** (HOLE 1). That is by design
   and `G-TRM-a` covers it, but it means the acceptance mutant that certifies THIS unit is a mutant that
   **re-installs a terminality claim in words §4 holds** — a mutant that merely re-installs an act, or one
   that reverts to `c5dc61ba`'s exact clause, would certify the vocabulary and the driving path at once and
   is the strongest single choice.

---

## HOLES

**1. `G-TRM-b`'S GREEN IS NOW A GREEN ABOUT AN EMPTY SET, AND IT IS THE SAME SHAPE AS THE HOLE NEXT DOOR.**
No member publishes a claim, so the arm's act-driving branch is not reached on any of them. This is
`REPORT-24REC-P14` HOLE 2 arriving one unit over — with the difference that `r93` built the answer in
advance: `G-TRM-a` drives the act **unconditionally**, every run, whatever any channel says. So the tree
still performs a destructive act against a faulting box. **What is now unmeasured is the vocabulary**, and
that is what the acceptance mutant must buy back (§4.2).

**2. THE OPERATOR IS UNINFORMED RATHER THAN MISINFORMED, AND NOBODY OWNS THAT.** A way back exists, it costs
the mission's whole recorded history, and no channel mentions it — for the three reasons in §1.2. This is
`CONTRACT.md` §8.6 (*does an appliance with no terminal OWE its operator the way back*) and it is the
operator's-side view of `REPORT-24REC-P14` HOLE 1 (the composition of the three units). **It cannot be closed
by a builder**: the honest sentence names an act, and naming an act is `24REC-P15`'s open question and
`record-fault-destructive-route`'s live property at the same time. **`24REC-P15` is the unblocking row** — if
an operator is given a reachable, effective act, the sentence that names it becomes writable in the same
commit.

**3. 🚨 NEW — THE BOX CONFIGURATION IS AN UNGRADED AXIS, AND IT IS THE AXIS ON WHICH THE MEANS QUESTION
ACTUALLY TURNS.** Every arm in this family boots `scd --run-dir <dir>` and nothing else
(`gates/record-fault-terminal-claim/harness_test.go:434`) — an **unsealed cold box**, where
`/v1/operator/zeroize` answers **501 *"not armed (no operator key / no sealed mission)"***
(`cmd/scd/operator_zeroize.go:38`). But `docs/00` §3 says *"the only wipe is operator-initiated zeroize behind
the confirm boundary"*, and on a **sealed box booted with `-mission-key-file` and `-op-pubkey-file` that
route is armed and is a product surface, not a terminal.** The sentence I just corrected is published
**identically on both configurations** and only one of them is graded. Two questions nobody has measured:
- does an authorised zeroize **end** a record fault (destroy the key, box comes back cold and serving)? If it
  does, the appliance had a **reachable** way back and `24REC-P15`'s means question has a positive answer on
  that configuration — which is exactly where a sentence naming the act becomes writable;
- or does it leave a box that is sealed-and-unopenable, i.e. a state the fault's own sentence never
  described? That is a worse outcome than the fault and no unit would see it.
`CONTRACT.md` §8.3 names the MEMBER axis as a sample and §8.4 the ACT axis; **the CONFIGURATION axis is named
by neither.** ⚠️ I did not drive this: a sealed box needs mission key material and `24INTENT-Q6`'s ruling
keeps me to the front door, so it is filed rather than measured, and it is the cheapest high-value probe I can
hand over.

**4. THE TRUE CLAUSE STILL HAS NO EXAM** (`REVIEW-r93` §4.3 HOLE 3, inherited unchanged). *"Loading a fresh
corpus does not end this state — the record is carried across that reload VERBATIM"* is true today, is graded
by **nothing**, and is one `carryRecord` change away from being false. It survived this fix untouched. It is
the same shape as the sentence this pass removed — a true sentence with no arm — one clause to its left.

**5. THE UI CHANNEL** (`CONTRACT.md` §8.5, inherited). A terminality claim composed by the SwiftUI recovery
shell out of a truncated 503 body is invisible to every gate in this tree. No instrument I can defend reaches
it.

**6. THE FIX IS A SENTENCE, SO ITS ONLY DEFENCE IS A VOCABULARY.** Both channels are now correct because they
say less. Nothing prevents the next editor writing a new true-sounding universal negative in words §4 misses
(§4.1 above), and no mechanical check in this tree grades a claim the vocabulary does not hold. This is
`§8.2`'s ceiling restated from the builder's side: **the arc has now corrected this pair of sentences five
times — `H-b88-1`, `24REC-P12`, `24REC-P13`, `24REC-P14`, and now `24REC-P16` — and every one of the five was
found by a human or a prover READING the prose, never by a check that grades it.**
