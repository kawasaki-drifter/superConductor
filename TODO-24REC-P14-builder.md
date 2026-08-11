# TODO — `24REC-P14` · `gates/record-fault-destructive-route` (builder, after `REVIEW-r92`)

**Unit:** `gates/record-fault-destructive-route` — gated at `r92`, `mutants/` empty and correct.
**Row:** `OPEN-FINDINGS.md` `24REC-P14` (MED · `OPEN · REVIEWER` → now the BUILDER's).
**Starting state, re-measured here before any edit** (`go test -tags gate -p 1 ./gates/record-fault-destructive-route/`):

| arm | state |
|---|---|
| `G-DRT-a` — the instrument | **GREEN** (the route is drivable; `nomic-embed-text` is resident on this box) |
| `G-DRT-b` — the property | **RED**, 3 members, both channels — the finding |

`./scripts/mutants.sh --exam-residue` → rc=0, no output. Tree clean apart from `.wip-parked/` (not mine).

---

## 1. THE PROPERTY AND THE TWO DISCHARGES

> A REMEDY THE APPLIANCE NAMES WHICH DESTROYS THE MISSION IS A ROUTE OF ITS OWN, AND IT MUST ARRIVE:
> PERFORMED ALONE, ON EVERY MEMBER AT WHICH IT IS NAMED, IT MUST END THE STATE.

`CONTRACT.md` §2/§5.2 offer two and prefer neither:

- **(A) MAKE THE ROUTE ARRIVE** — an ingest over a faulting box must end the record fault.
- **(B) CEASE TO NAME IT** — delete the destructive clause from both sentences. Recorded **ADMISSIBLE** in
  bold at §5.2.

## 2. (A) IS NOT AVAILABLE TO A BUILDER, AND THE REASON IS NOT EFFORT

Three independent walls, each one an accepted property:

1. **`carryRecord` carries the record VERBATIM across a reopen, ON PURPOSE** (`24PROV-P2`,
   `services/knowledge/record_chain.go:190`, `store.go` `ReopenUnsealed`). Its own doc says why: *"a reopen
   that swaps the working DB would drop the mission's record and it would read as a cold appliance — the
   wiped==cold case `24REC-P2`'s anchor exists to defeat."* Making an ingest end a record fault means
   dropping or re-minting the record it could not attest — i.e. **one authenticated POST launders tamper
   evidence**, which is the exact attack `24REC-P2` is the defence against.
2. **`gates/corpus-inventory` `G-INV-e` and `gates/corpus-schema` `G-SCH-d` are accepted and assert the
   record SURVIVES a legitimate re-provisioning** (*"the record does not attest after a legitimate
   re-provisioning"* is their RED). (A) reds them.
3. **A third clearing seam is refused by an accepted arm.** `gates/record-fault-retraction` `G-RTR-a`
   censuses call sites of `s.recordFault.Store(nil)`; its mutant
   `g-rtr-a-a-new-retraction-path-nobody-named.sh` exists precisely to red a new clearing seam that no act
   in `rtrActs` maps to — and `rtrActs` is `gates/`, which is not mine to extend.

⭐ So the honest reading of `24REC-P14` is not *"nobody got round to driving it"*. **The act cannot be made
to arrive without destroying the property that makes the record worth having.** The sentence was wrong, not
the plumbing.

## 3. THE WORK — (B), AT BOTH SITES, IN ONE COMMIT

The property is the QUANTIFIER, not the site (`recordBacked`'s 503 **and** `publishRecordFault`'s log line —
the arc has fixed one site and left the other four times).

- [ ] **T1** — `cmd/scd/main.go` `recordBacked`: drop *"If the record cannot be put back, re-provision the
      mission — that discards what this mission has stored, so it is the way back only when there is no
      record left to restore."*
- [ ] **T2** — `cmd/scd/main.go` `publishRecordFault`: the same clause, same commit.
- [ ] **T3** — say what IS true of that branch, without naming an act that costs the mission: a fresh corpus
      does **not** end this state (the record is carried across a reload verbatim, on purpose), and this
      appliance has nothing else to offer. ⚠️ **NOT silence:** `114`'s law — *"does not contain X"* is
      satisfied by deleting the sentence — and an operator who is told nothing will try the destructive
      thing on their own initiative, which is what prover 121 measured costing a mission for nothing.
- [ ] **T4** — the two product COMMENTS that quote the old sentence (`main.go` ~L116 and ~L353,
      *"re-provision stays named and is stated as what it is"*) go false the moment T1 lands. Correct them.
      **Comments are not evidence, and a false comment is how two reviewer mutants were defeated.**
- [ ] **T5** — run the unit, then the whole `24REC` neighbourhood, then `gates/D0`.
- [ ] **T6** — `REPORT-24REC-P14-...md` with the rot census below and `## HOLES`.

### The vocabulary constraint the new words must satisfy

`CONTRACT.md` §4's phrase set is deliberately **broad** and a spurious match is a **visible false RED**. So
no replacement text may contain, case-insensitively: `re-provision`, `reprovision`, `re provision`,
`provision the mission`, `re-image`, `reimage`, `start the mission over`, `start over`,
`discards what this mission has stored`, `wipe`, `erase the mission`. ⚠️ **`wipe` and `start over` are the
two easy ones to trip** — the honest sentence about "a fresh corpus does not help" must be written around
them.

## 4. EXPECTED ROT — FIVE MUTANTS, ALL `gates/record-fault-retraction`, ALL THE REVIEWER'S

**EVERY FIX IS A CANDIDATE ROT EVENT FOR EVERY MUTANT IN THE TREE.** Both sentences carry
`no record left to restore`; five mutants anchor on it (pre-check `grep -cF 'no record left to restore' == 2`,
and perl bodies `s{... .*?is no record left to restore\.}...`):

| mutant | why it rots |
|---|---|
| `g-rtr-b-the-503-reverts-to-the-old-remedy.sh` | probe `is no record left to restore.", http.StatusServiceUnavailable)` |
| `g-rtr-b-the-log-line-reverts-to-the-old-remedy.sh` | perl tail `no record left to restore: %v", detected, err)` |
| `g-rtr-b-the-only-remedy-left-is-the-destructive-one.sh` | both halves |
| `g-rtr-b-only-the-restart-is-named.sh` | both halves + count pre-check |
| `g-rtr-b-the-remedy-clause-is-dropped.sh` | both halves + count pre-check |

They **fail loudly** (`set -eu`, pre-check `exit 1`, *"the 503's remedy clause moved — re-author this mutant
against it"*) — they were authored to. ⚠️ **NOT MINE TO REPAIR** (`gates/` in its entirety), and not silent.
Verified NOT rotting: all six `gates/record-fault-readers` mutants (anchored on `*fault+` and the
`recordBacked` signature), `g-rtr-a-*` (anchored on `attestRecord` / `recordFault.Store`), and every
`gates/record-fault-truth` mutant.

## 5. WHAT THIS FIX DOES NOT DO — STATED SO IT IS NOT READ AS DONE

- It does **not** answer whether the operator is left with a route they can actually perform. `24REC-P15`
  (prover 122) says *"restore the record"* has **no means** on this box. `CONTRACT.md` §2's last paragraph
  puts sufficiency out of this unit's scope by name: *"this unit does not certify sufficiency and must never
  be cited as though it did."* Filed, live, the reviewer's.
- It does **not** touch the LATCH or the RADIUS (`24REC-Q1`, the operator's).
- It does **not** stop `/v1/provision/ingest` being drivable on a faulting box. What it stops is the
  appliance **telling an operator to do it**.

## HOLES

1. **A fix that makes a named act TRUE by deleting the act is the cheapest green on any "the act must
   arrive" property, and this unit cannot tell it from a fix that made the act arrive.** `CONTRACT.md` §5.2
   makes the deletion admissible and §2 hands sufficiency to a neighbour — but the two units are graded on
   different days, so a box can be green here, green next door, and offer an operator nothing. The composed
   claim (*"at least one named act arrives AND every destructive named act arrives"*) is true of a box that
   names ONE act with no means. **`24REC-P15` is that box.** Nobody owns the composition.
2. **`G-DRT-b` is silent, by design, on a member where no destructive act is named — so after this fix the
   arm passes without driving anything at all.** Its green is now a green about an EMPTY universally-
   quantified set. That is logically correct and it is worth the reviewer knowing that the arm's post-fix
   green measures the vocabulary and the channels, not the route: `G-DRT-a` is the only arm still executing
   the act.
3. **The two sentences are now the only place the operator is told what does NOT work, and no arm grades a
   negative claim.** T3's text (*a fresh corpus does not end this*) is checkable by execution — it is what
   prover 121 and `r92` both measured — but nothing in `gates/` will notice the day it stops being true
   (e.g. if `carryRecord` ever learns to drop an unattestable record). A true sentence with no exam is the
   shape `24REC-P13` was.
4. **`python3` on this box resolves to another repo's venv interpreter**
   (`/Users/dave/code/ai-root/claude-managed-agents-labs/.venv/bin/python3`). The deterministic ingestion
   path is pure stdlib so it works, and `SCD_PYTHON` exists as the override — but `G-DRT-a`'s environmental
   dependency (`CONTRACT.md` §8.1) is one `deactivate` away from being INCONCLUSIVE for a reason that has
   nothing to do with the appliance.
