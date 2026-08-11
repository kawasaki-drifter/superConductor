# TODO — `24REC-P16` · `gates/record-fault-terminal-claim` (builder, after `REVIEW-r93`)

**Unit:** `gates/record-fault-terminal-claim`, gated at `r93` (`b1a3068f`). `G-TRM-a` GREEN (instrument),
`G-TRM-b` RED — **the red is the finding and it is mine.**

**Baseline measured before touching anything** (`/tmp/trm-before.log`, `go test -tags gate -count=1
./gates/record-fault-terminal-claim/ -v`): `G-TRM-a` PASS 12.57s; `G-TRM-b` FAIL on **all three members**, at
**both channels**, matching `nothing else to offer` and `no other act`. `--exam-residue` rc=0 at orientation.

---

## §1 THE DEFECT, IN ONE LINE

Both operator channels close with a **universal negative over the appliance's acts** —
*"AND IF THE RECORD CANNOT BE PUT BACK, THIS APPLIANCE HAS NOTHING ELSE TO OFFER … and there is no other act
here that puts an unattested record right"* — and it is **false**: discarding what this mission has stored and
starting the appliance again takes `/v1/transparency` from **503 to 200**, at the price of the mission's whole
history (5 rows → 0). Measured by prover 123 and re-measured every run by `G-TRM-a`.

The two sites (`cmd/scd/main.go`):

| | |
|---|---|
| `recordBacked` | the `http.Error(…, http.StatusServiceUnavailable)` body — the operator's own client |
| `publishRecordFault` | the `log.Printf(…, detected, err)` line — the only channel on a box with no terminal |

**The property is the QUANTIFIER, not the site** — this arc has fixed one site and left the other four times.

## §2 WHICH DISCHARGE, AND WHY

`CONTRACT.md` §5.2/§8.6 offers two and prefers neither: **stop asserting terminality**, or **make the
assertion true**.

- **Make it true — IMPOSSIBLE.** The act exists and is the one `docs/00` §3/§4 designs (*"one zeroize renders
  the whole workspace unrecoverable"*, *"Missions are a scope for shredding"*). An appliance cannot make a
  false existence claim true except by removing the act, which would be removing the product's own answer to
  an unrecoverable workspace.
- **CEASE TO ASSERT — TAKEN.**

### §2.1 AND I AM NOT NAMING THE ACT IN ITS PLACE — three independent reasons, so a later round argues with all three

1. **`24REC-P15` is open: the act has no MEANS.** `G-TRM-a` performs the discard *with its own hands, with
   the box stopped* — `CONTRACT.md` §2/§8.1 says so three times and forbids citing the unit for the means
   question. Naming an act an operator cannot reach is not information, it is the **`24REC-P15` defect
   installed deliberately at a second sentence** — the same shape as the destructive clause `24REC-P14`
   removed and nothing had ever driven.
2. **It would red the accepted neighbour.** `gates/record-fault-destructive-route` §1 is *named ⇒ arrives,
   alone*, and its **only driver is `POST /v1/provision/ingest`**, which carries the record across verbatim
   and discards nothing (prover 123). Any phrase in its §4 set (`wipe`, `re-provision`, `discards what this
   mission has stored`, `start the mission over`, `erase the mission`, …) would make that unit demand an
   arrival that cannot happen.
3. **The gate refuses to require it and says so** (§5.2, §8.6, `REVIEW-r80`): **SILENCE PASSES.** Whether an
   appliance with no terminal *owes* its operator the way back is an unowned `docs/00` §5 product question,
   and a builder answering it in prose is a builder answering an operator question.

⚠️ **Consequence, stated not hidden:** the operator ends up **uninformed rather than misinformed**. That is
`CONTRACT.md` §8.6 and it goes in `## HOLES`.

### §2.2 WHAT REPLACES IT MUST BE MEASURED, AND NOTHING ELSE

The replacement may keep only what has been measured end to end:

- *restore the record, then RESTART* — the sequence, measured at `24REC-P13`, still graded by
  `gates/record-fault-retraction` `G-RTR-b`;
- *loading a fresh corpus does not end this state, the record is carried across VERBATIM* — measured at
  `24REC-P14`;
- and an explicit statement of **the scope of the claim** in place of the universal negative — the appliance
  says what it has measured and stops, rather than asserting what does not exist.

🚨 **No new universal claim in EITHER direction.** *"Every way back costs the mission"* is as unmeasured as
*"there is no way back"*, and installing it would be this arc's own mistake wearing the opposite sign.

---

## §3 WORK ITEMS, IN ORDER

| # | item | blocks | state |
|---|---|---|---|
| 1 | **Both channels lose the terminality clause, in ONE commit** — the quantifier, not the site | everything | DONE |
| 2 | **The comments that describe the removed clause go false with it** — `recordFault`'s declaration (rule 3's closing) and `recordBacked`'s ⚠️ paragraph both assert *"and this appliance has nothing else to offer"* / *"nothing else here does either"* in prose | — | DONE |
| 3 | **A fourth rule at the state's declaration** — `24REC-P16`: a channel composed around this state may not assert the state is terminal. Stated where the other three are, because the property binds every reader | — | DONE |
| 4 | **Re-run `gates/record-fault-terminal-claim`** — `G-TRM-b` must go GREEN *by measuring no claim*, not by an act arriving | — | DONE |
| 5 | **Re-run the three neighbours the sentences are shared with** — `record-fault-retraction`, `record-fault-destructive-route`, `record-fault-readers`, plus `record-fault-truth`/`record-wiring` | — | DONE |
| 6 | **Re-verify every mutant anchored on `cmd/scd/main.go`'s two calls** — `--verify-applies` on the four `record-fault-*` units + `record-wiring`. `r93` re-anchored 5 `G-RTR-b` mutants on the CALL *because this fix was coming*; that must be measured, not assumed | — | DONE |
| 7 | `REPORT-24REC-P16-terminal-claim.md` + `## HOLES` | — | DONE |

### §3.0 OUTCOME — all seven done, commit `654f3c4a` (product) + this file

`G-TRM-b` GREEN, **SILENT on all three members** (no channel asserts terminality); `G-TRM-a` still drives the
act every run. Five neighbours green at `-p 1`. **14 mutants EXECUTED red** on the edited file — 8/8
`record-fault-retraction` (the five `r93` re-anchored on the CALL *for this edit*, holding), 6/6
`record-fault-readers` — `--exam-residue` rc=0 after each. **Tree-wide rot sweep: `--verify-applies` over all
88 units with a `mutants/` dir ⇒ ZERO ROT**, tree clean afterwards. Report:
`REPORT-24REC-P16-terminal-claim.md`, six holes, of which **HOLE 3 (the ungraded box-configuration axis /
armed `zeroize`) is new and is the cheapest high-value probe I can hand over.**

### §3.1 ANCHORS THIS EDIT MUST NOT ROT — counted before editing, re-counted after

`grep -rl main.go gates/*/mutants/*.sh` ⇒ 5 units in this family. The exact strings, each **exactly once** in
`cmd/scd/main.go` and each load-bearing for a committed mutant:

| string | used by |
|---|---|
| `http.StatusServiceUnavailable)` | 5× `g-rtr-*`, `g-rfr-b-the-detectors-sentence-is-dropped` |
| `, detected, err)` | 5× `g-rtr-*` |
| `\t\t\t\t*fault+` (4 tabs) | 3× `g-rfr-b-*` |
| `this surface is refused because` | `g-rtr-b-only-the-restart-is-named` post-check |
| `RECORD DOES NOT ATTEST` | same, + `grec-e-the-operator-is-never-told` |
| `func (s *server) recordBacked(h http.HandlerFunc) http.HandlerFunc {` | 3× `g-rfr-b-*` |

⚠️ **The count is over the WHOLE FILE, comments included** — so the new comment text must not quote any of
them. `nothing else to offer` reads as 1 occurrence only because the two channels shout it in capitals and the
comment says it in lower case; that comment is item 2.

---

## HOLES

1. **`G-TRM-b` GREEN NOW MEANS "NO CLAIM WAS MADE", AND THAT IS A DIFFERENT SENTENCE FROM "THE CLAIM IS
   TRUE".** After this fix the arm's act-driving branch is **not reached on any member** — the same
   empty-set shape `REPORT-24REC-P14` HOLE 2 recorded next door and `r93` discharged by having `G-TRM-a`
   drive the act unconditionally. `G-TRM-a` still drives it every run, so this unit does not repeat that
   defect; but the *property* half is now green over an empty set and the acceptance mutant that matters is
   one that **re-installs a terminality claim** in words the §4 set holds.
2. **THE OPERATOR IS NOW UNINFORMED RATHER THAN MISINFORMED** (`CONTRACT.md` §8.6). A way back exists, costs
   the mission's whole history, and no channel mentions it — because naming it would name an act with no
   means (`24REC-P15`). Unowned, and it is the same hole as `REPORT-24REC-P14` HOLE 1 (the composition of the
   three units) seen from the operator's side.
3. **THE TRUE HALF THAT STILL HAS NO EXAM.** `REVIEW-r93` §4.3 HOLE 3: *"loading a fresh corpus does not end
   this state"* is true today, is graded by **nothing**, and is one `carryRecord` change away from being
   false. It survives this fix untouched and it is deferred, unowned, in the same family.
4. **THE UI CHANNEL.** `CONTRACT.md` §8.5 — a terminality claim composed by the SwiftUI recovery shell out of
   a truncated 503 body is invisible to every gate in this tree. Inherited, still no instrument.
