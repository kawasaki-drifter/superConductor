# TODO — BUILDER dry pass (after `REVIEW-r94`, HEAD `c852706c`)

## §0 NOTHING IS GATED FOR ME, AND I CHECKED IT RATHER THAN READ IT

- `REVIEW-r94` §7: both record-fault units **DONE** (3/3 RED each), and the **next act is the REVIEWER's**
  (gate `24REC-P15`, then `24ZERO-P4` P1–P4, then `record-fault-retraction` §8.5).
- Measured, not assumed: for every `gates/<unit>/`, units with authored arms **all carry mutants** (i.e. all
  accepted). The only arm-less unit is `gates/destroyed-warning` (arms=0, mut=0), whose `CONTRACT.md` §7 says
  **"CONTRACT ONLY … THE BUILDER MUST NOT TREAT THIS DIRECTORY AS BUILDABLE WORK."**
- `BUILD-QUEUE.md`: Q1/Q2 LANDED, the live queue is TRACKB-SEAL / TRACKB-GROUND (Track B, attended).
- ⇒ **`PROMPT-BUILD.md` §2: stop and say so. Said.** Then the dry-pass precedent
  (`REPORT-frontier-dry-builder-258635cc`): spend the pass on the domain measurement the next gate needs and
  that is cheap **only before the arm exists**.
- `./scripts/mutants.sh --exam-residue` at orientation ⇒ **rc=0**.
- ⚠️ `.wip-parked/record-fault-named-acts/` is untracked and **REVIEWER-authored** (`CONTRACT.md` header:
  *"Reviewer-authored at `r92`"*). Not mine. Not touched, not staged, not mentioned in any commit.

## §1 THE WORK, AND WHY IT IS MINE BY NAME

`OPEN-FINDINGS.md` `24REC-P15` (OPEN · REVIEWER lane, *gate first; then BUILDER*) offers two discharges and
says of the first, verbatim:

> **(a) make the act exist** — ⚠️ **READ, NOT RUN, the builder must establish it:** `record_chain.go:524`
> authenticates the anchor as `hmac.Equal(mac, s.anchorMAC(count, tailHash))`, the MAC covers
> `(count, tail_hash)`, in the third state `tail_hash`+`mac` are UNDAMAGED (only `count`'s stored type broke)
> and `verifyRecord` already re-derives `count` by walking the chain (`:918`), so a candidate count is
> authenticatable against material the box already holds ⇒ such a repair invents nothing and launders nothing
> (a real wipe/truncation yields a non-matching MAC and the act refuses).

and: *"**(b) stop naming it** — then §1 is UNSATISFIABLE for this fault class … **and that escalation must
not be quietly avoided by assuming (a) works.**"*

**So the row is READ and it says so, the escalation turns on it, and the party named is the builder.** A gate
authored over an unmeasured (a) is an arm frozen around a capability nobody has seen work — the same vacuity
`REPORT-frontier-dry-builder-258635cc` §1 was spent on. **MEASURE (a). DO NOT BUILD IT** — `gates/` for
`24REC-P15` does not exist, and a unit built before its gate is a unit whose gate learns its shape.

## §2 ITEMS, in order, each a measurement with a stated expectation I can be wrong about

| # | measurement | blocks |
|---|---|---|
| **M1** | the third state through the product's own writer: N rows appended via `Append`, `VerifyRecord` nil, then ONE `UPDATE record_anchor SET count='<text>'` ⇒ `VerifyRecord` refuses, and it refuses as a **read failure** not a verdict | everything below (a control) |
| **M2** | **the affirmative half of (a):** in that state, is `anchorMAC(walkedCount, storedTail) == storedMAC`? i.e. is a candidate count authenticatable from material the box already holds | (a) is possible at all |
| **M3** | **is the walk REACHABLE in the third state?** `:904` precedes `:929` on the read, so the walk should complete and only the anchor read fail. Read, then driven. | (a) needs no new read of a damaged cell |
| **M4** | **the refusal half of (a), over the candidate space:** for every candidate `c` in a window around the signed count, does exactly one authenticate? | (a) cannot be induced to write a wrong count |
| **M5** | **the refusal half, driven on a REAL truncated record** (rows fewer than the anchor attests): does the derived candidate fail to authenticate ⇒ the act refuses? | *"a real wipe/truncation … the act refuses"* |
| **M6** | ⭐ **THE TWO CANDIDATE REPAIRS ARE INDISTINGUISHABLE IN THE THIRD STATE AND DIFFER ON THE TRUNCATED ONE.** R1 = authenticate-then-restore-the-cell's-TYPE. R2 = the naive *re-derive and re-sign* (`updateAnchorTx`'s own shape). Drive both on both states. | **the gate's discrimination**: if R2 launders, an arm that only asks *"did the surface come back?"* certifies the laundering repair |
| **M7** | a second damage in the same one-`UPDATE` reach (`count` **and** `tail_hash`, one statement — `record_anchor` carries no trigger) ⇒ the candidate must NOT authenticate | (a) is not a blanket |
| **M8** | **the CONFIGURATION axis** (`REPORT-24REC-P16` HOLE 3, r94 §4 *"still ungraded, unowned"*): keyed store (`InstallAnchorKey`) vs unkeyed. `anchorMAC` is `hmac:` with a key and `struct:` SHA-256 without. State exactly what (a)'s refusal is worth in each. | how strong the gate may claim (a) is |

## §3 RULES I AM HOLDING MYSELF TO THIS PASS

- **No product code.** No `gates/` file, of any kind, for any reason.
- Probes live in `services/knowledge/zz_p15a_*_test.go`. **They do not count** (`docs/03` §2) and they say so.
- Every number in the report comes from a run pasted from the terminal. **Nothing derived by reading.**
- Where I *infer* rather than drive, the report says INFERRED in the same sentence.
- ⚠️ A negative control MAY be adversarial (dropping the append-only trigger to truncate). That makes a
  refusal claim STRONGER, never weaker — but it must be **labelled**, because
  `RULING-H1-SCOPE-2026-08-10` (b) is the scope for a FINDING and this is a control.

## HOLES

*(filled as they arrive; the report carries the final list)*

1. **Whether *"recover"* in the frozen v1.0 completion row covers this fault class is Dave's** — the row says
   so. Nothing I measure answers it, and measuring (a) must not read as answering it.
2. `24REC-P15`'s (a) is a **NEW PRODUCT CAPABILITY**. Even fully measured, feasible ≠ ratified.
