# TODO — `24REC-P17`, THE ACT THAT CREATES THE ARTEFACT IT ADJUDICATES

**Unit:** `gates/record-fault-performable-act` (frozen; `G-PRF-e` added at `r96`, RED at authoring).
**Gated by:** `REVIEW-r96` §4 / §8, `CONTRACT.md` §1.1, §3 (two new rows), §5, §6.5, §7.7, §9 row 2.
**Row:** `OPEN-FINDINGS` `24REC-P17` — HIGH, `RULING-H1-SCOPE-2026-08-10` (b) by name.

---

## §0 WHAT THE SPECIFICATION IS

`G-PRF-e` is RED and **it is the whole specification** (`REVIEW-r96` §8). Two cells:

| cell | the state | what must happen |
|---|---|---|
| 1 | the act line with ONE character of the file name transposed | exit **non-zero**, and **nothing at that path** |
| 1 CONTROL | the same line **exactly as printed** | must still repair the box and bring all 5 canaries back |
| 2 | the box's own store file LOST after it served 5 rows | exit **non-zero**, mint nothing (or, if 0, the mission must be back after the restart it ordered) |

**The properties, from the row:**

- **P1** — the act must establish the named file **EXISTED before this invocation opened it**, and refuse
  **non-zero** otherwise: *"there is no store at that path"*, **never** *"nothing to do"*.
- **P3** — the strictly larger destruction must land on the refusal: **a refusal must not mint its own subject.**
- **P2** — a verdict about a **FILE** must not be phrased as a verdict about **THE BOX**. ⚠️ **NOT GRADED by any
  arm** (`CONTRACT.md` §7.8, §8.10 — the reviewer declined to choose the appliance's words). It is a defect in
  prose **this builder wrote** at `b96`, in the same HIGH row, and no gate freezes that sentence — so it is
  mine to fix and it is fixed here. See §3 below; it is ungraded and that is stated in the report.
- **P4** — the arm's own property; the reviewer has landed it. Nothing owed here.

**⚠️ HARD CONSTRAINTS (`REVIEW-r96` §8, `CONTRACT.md`):**

1. **`Open`'s create-if-absent is CORRECT on the BOOT path and must not change there.** The guard belongs to
   **the ACT** (`RepairRecordAnchor`), not to `knowledge.Open`.
2. **Do not touch the four accepted arms or their five mutants.** `gates/` is not mine in any part.
3. Four anchors in `services/knowledge/record_repair.go` are **FROZEN by committed mutants** — verified by
   `grep -rl record_repair.go gates/*/mutants/*.sh`:
   - `UPDATE record_anchor SET count = ? WHERE id = 0` (exactly once)
   - `SELECT tail_hash, mac FROM record_anchor WHERE id = 0`
   - `if s.anchorMAC(walk.rows, tail) != mac {` (exactly once)
   - `if walk.tail != tail {` (exactly once)
   and in `cmd/scd/record_repair.go` the whole decline block down to its `return 1`, plus
   `log.Printf("scd: record repair could not run: %v", err)`.
   **The fix goes ABOVE `Open`, so it touches none of them.** Re-verify by re-applying the mutants after.

---

## §1 THE WORK, IN ORDER

1. **[DONE] Orientation** — `REVIEW-r96`, `CONTRACT.md` (all 404 lines), the arm, the row, the five mutants,
   the harness helpers `prfMistypeTheStorePath` / `prfLoseTheStoreFile` / `prfWhatIsAt`.
2. **[DONE] P1 + P3 — the guard, above `Open`.** `storeFileMustAlreadyExist` in
   `services/knowledge/record_repair.go`, called as the FIRST thing `RepairRecordAnchor` does. Four states,
   each with its own sentence:
   - **absent** → *there is no store at that path* (decline, `ErrRecordAnchorNotRepairable`)
   - **not a regular file** (a directory, a device) → decline
   - **present but ZERO BYTES** → decline. ⭐ **This is the same defect one state over and it is why a bare
     existence check is not enough:** SQLite treats a zero-length file as a valid EMPTY database, so `Open`
     would mint the whole schema into it and the act would again be adjudicating its own handiwork. A partial
     write that never landed reaches exactly this state (`RULING-H1-SCOPE` (b)).
   - **stat failed for any other reason** (permission, I/O) → **NOT** a decline: this one is
     *could not run*, and it must stay distinguishable, because retrying is meaningful there and meaningless
     for the three above.
   **P3 falls out of the placement:** the guard returns before `Open` is ever called, so no refusal can create
   a file. It is not a second check — it is the same one, placed where the row says a guard has to be.
3. **[DONE] P2 — the sentence.** §3 below.
4. **[DONE] Run `G-PRF-e`, then the whole unit, then the neighbours.**
5. **[DONE] Re-apply all five committed mutants** — *every fix is a candidate rot event for every mutant in
   the tree, and nothing notices* (`H-r46-1`).
6. **[DONE] Builder's own tests** (`services/knowledge/zz_p17_*_test.go`) — they decide nothing.
7. **[DONE] `REPORT-24REC-P17-builder.md`** with `## HOLES`.

---

## §2 WHY A `stat` AND NOT A NO-CREATE OPEN — RECORDED, BECAUSE IT IS THE OBVIOUS OBJECTION

The airtight version of *"it existed before I opened it"* is to open the file **without `O_CREAT`** — or to
hand SQLite `mode=rw`, which fails rather than creating. Neither is taken:

- `knowledge.Open` is the product's own store opener (schema, triggers, pragmas, keyed marker) and the
  reviewer's constraint is explicit that its create-if-absent **must not change**, because the BOOT path
  depends on it. A no-create variant is a second opener — a second place for the store's construction to
  live, which is the shape `docs/04` and this project's own history punish.
- What remains is a TOCTOU window between the `stat` and `Open`: an unlink landing in those microseconds
  would let `Open` create. **That state is out of `RULING-H1-SCOPE` (b)** — it needs an actor deleting the
  store *during* a recovery invocation, and there is no adversary in this class. Recorded as a HOLE rather
  than papered over with a check that would not close it either.

---

## §3 P2 — THE VERDICT IS ABOUT A FILE, SO IT SAYS SO

The *"nothing to do"* branch said: *"this store's record attests as it stands. **If the appliance is still
refusing its surfaces, it has not looked at the record since it was put right**: RESTART it."*

That second clause is a verdict about **a box** asserted over **a file nothing has linked to any box** — point
the act at another mission's healthy store, no typo and nothing damaged, and it says the same thing
(`24REC-P17` P2, `CONTRACT.md` §8.10). The replacement names the file, states the limit of what one
invocation can know, and keeps the action:

> nothing to do — the record in the store file at `<path>` attests as it stands, and this act has written
> nothing to it. **That is a verdict about that file and nothing more:** this invocation adjudicated a path
> it was handed, and it cannot establish that the path is the store the appliance you are recovering serves.
> So if that appliance is still refusing, either this is not the file it serves — check the path against the
> one it printed — or it has not looked at THIS record since it was put right, in which case RESTART it …

⚠️ **NO ARM GRADES THIS AND THE REPORT SAYS SO.** `CONTRACT.md` §7.5/§7.8 refuse greens that grade prose, so
this change is invisible to the exam in both directions. It is made because the sentence is false, not
because anything requires it, and §8.10 stays open as the reviewer's hole.

---

## HOLES

*(carried into `REPORT-24REC-P17-builder.md` — this section is the source)*

1. **TOCTOU between the `stat` and `Open`.** §2. Closing it means a no-create open, which means a second
   opener for the store; out of scope for `RULING-H1-SCOPE` (b) (it needs an actor). Recorded.
2. **P2 is fixed and UNGRADED.** No arm can red if a later round reverts it. §8.10 is the reviewer's hole and
   this fix does not close it — it only makes the product's words true today.
3. **The zero-byte refusal is mine, not the row's.** The row asks for existence; I refuse a 0-byte file as
   well, because `Open` would mint a full schema into it and the act would adjudicate its own handiwork —
   `24REC-P17`'s own law, one state over. **`G-PRF-e` does not reach it** (both its cells remove the file
   outright), so this is a product property no arm holds. If the reviewer disagrees, the branch is one
   `case` and deleting it does not red anything — which is itself the argument for gating it.
4. **A store that exists, is non-empty, and is NOT a database** is refused by `Open` with the engine's words
   withheld — so the operator gets a generic refusal where the three states above get a sentence. Not
   changed here (the prover's CLEARED list says the refusal holds), but the asymmetry is real.
5. **`§8.6`'s KEYED arm, `§8.5`'s silent refusal, `§8.4`'s box-configuration axis** — all still open, all
   still unowned, none touched by this pass. Four/five rounds old now.
