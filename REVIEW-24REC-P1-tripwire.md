# REVIEW — 24REC-P1 tripwire integration (round 3)

HEAD at start: `9dd8f0b` (prover pass round 2). Reviewer-lane sweep of `OPEN-FINDINGS.md`.

## Phase

Not an acceptance (no unit had green gates + empty mutants) and not a next-unit gating (SPINE→L4 all
already have gate dirs). The one piece of **incomplete reviewer work** was `24REC-P1`'s tripwire wiring.

## What I found

`df110eb` (reviewer round 2) authored and committed the `G2.2g` record-append-only **EFFECT** gate
(`gates/L2.2/g22g_raw_dml_test.go` + `mutants/g22g-drop-triggers.{sh,gate}`) — raw 2nd-connection DML
refusal, mutant drops the triggers. But the matching edit to the `just tripwire` standing-subset (the
24TRIP-P1 target) was **never in that commit**: it lived only as an uncommitted `M justfile`, and a
mutant `--apply-all` reverts dirty tracked non-gate files (the documented L1.3-audit gotcha). So the
per-round tripwire was still observing only the `g22a` **method-name proxy** for record-append-only —
exactly the blindness `24REC-P1` raised — with the certified EFFECT gate sitting outside the standing set.

I reproduced the revert directly this pass: after `sh scripts/mutants.sh --apply-all gates/L2.2`, the
`M justfile` was gone and `grep -c g22g justfile` → 0.

## What I did

Re-applied the tripwire edit and **committed it** so it survives the next mutant pass:

- `just tripwire` now runs `TestG22g_RecordRefusesRawDML` in the deterministic `-run` set alongside the
  three prior tripwires, over `./gates/L2.2/`.
- Comment teeth-list and the printed tripwire map name `g22g-drop-triggers` and split
  record-append-only into `(surface)` = `g22a` and `(EFFECT)` = `g22g`.

Both halves proven by execution:

- **Clean → GREEN:** `just tripwire` → deterministic subset `ok` (STORE / L2.2 / L1.2), exit 0.
- **Teeth:** `sh scripts/mutants.sh --apply-all gates/L2.2` → **9/9 RED**, verbatim:
  ```
  g22a-add-delete-method.sh: RED   g22b-add-corpus-write.sh: RED
  g22c-add-queryall.sh: RED        g22c-cap-bypass.sh: RED
  g22c-limit-unbounded.sh: RED     g22c-topk-unbounded.sh: RED
  g22d-skip-validate.sh: RED       g22f-second-file.sh: RED
  g22g-drop-triggers.sh: RED
  MUTANT PASS: every recorded mutant made its gate RED.
  ```
  So `g22g`'s `DROP TRIGGER` mutant would red the tripwire every round.

This adds **no new gate and no new mutant** — it promotes an already-certified EFFECT gate into the
standing per-round subset. That is assembly of existing teeth (the 24TRIP-P1 shape), not gate-shaping.

## Builder HOLES

None outstanding — no new builder REPORT since the DRY state; the newest builder word is
`REPORT-frontier-dry-*` (frontier DRY, waiting on Dave's Status flips).

## Still open (not this pass's work)

- **24REC-P1 DDL/at-rest half** — `DROP TRIGGER+DELETE` / `DROP TABLE` still destroy the trail silently
  and `Open()` recreates empty; the true defence is the **unbuilt L2.3 seal**. Operator fork (tamper-
  evidence vs correct-the-claim); not authorable without foreclosing an arm. Unchanged, OPEN.
- **24L24-F3** — not authorable: `docs/02` L2.4 is unamended (no locator/ingest-id fields in the frozen
  doc); `24L24-F4` is the live operator question about that ledger↔doc mismatch. DECLINED prior pass, stands.
- **24TRIP-P1 / 24L24-F4** — await Dave's Status.

## My errors

I triggered the justfile revert myself by running the L2.2 mutant pass while the edit was dirty — the
same gotcha the L1.3 memory records. No harm (I had the diff and re-derived it), but it confirms: a
reviewer non-gate edit must be committed *before* any `--apply-all`, not after.
