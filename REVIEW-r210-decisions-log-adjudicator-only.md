# REVIEW r210 — `ops/conductor/decisions-log.md` is adjudicator-only (D-19)

## What this round is

Not a new unit and not a frontier-finding gate. `ops/conductor/DECISIONS-LOG.md`'s D-19 entry (ruled
2026-09-23, before this session started) **binds the reviewer lane** to a gate-first fix with a mutant:
extend `scripts/hooks/guard-paths.sh`'s `reason()` so `ops/conductor/decisions-log.md` is writable only by
`CONDUCTOR_ROLE=adjudicator`. Per the work-selection rule (ADDENDUM §4), this is HIGH-severity, actionable,
and structural — it closes the exact gap `24CONF-P21` (HIGH) measured: a builder-role session wrote a
fully-formed, signed adjudicator ruling straight into the ledger because nothing mechanical stopped it.

D-19's own grounds (a census of the file's 15-commit history) found no legitimate non-ruling write this
closes off, and D-19 names the reviewer lane explicitly — precedent `fe0dc60ee`/`656e262a0`, both reviewer
touches to this exact file, both under delegation. I did not rule D-19; it was already ruled when I read the
state. My job was to build what it binds.

## What I did

**Extended the frozen `gates/conductor-rails` unit (G-RAIL-a), not a new unit.** Recorded reason for
changing a frozen gate (`docs/03` §4 / this prompt §4): `D-19`, cited in `CONTRACT.md` §1 and §8's change
log.

- `scripts/hooks/guard-paths.sh` — `reason()` gains one clause: `rel == "ops/conductor/decisions-log.md" and
  role != "adjudicator"` → `"decisions-log"`. Placed after the `constitution` check, before `gates`/
  `markdown-only`, inside the existing `if not conductor: return None` guard (so `operator`, an interactive
  session, is unaffected — matching D-19's "conductor role" scoping, not the role-blind `evidence`/
  `constitution` shape). New `MESSAGES["decisions-log"]` entry; `message()`'s role-vs-path subject switch
  extended to include it.
- `gates/conductor-rails/g_rail_a_tools_test.go` — `forbidden()` gets the matching clause (written from the
  delegation row per CONTRACT §0, not from the hook); `toolPaths` gains `ops/conductor/decisions-log.md`
  (the protected file) alongside the pre-existing `ops/conductor/DECISIONS.md` (now explicitly the sibling
  control — an unprotected markdown in the same directory, proving the rule is scoped to one filename, not
  the whole `ops/conductor/` tree); `TestGRail_a_CaseFoldedSpellings` gets two new must-block cells
  (`reviewer`, `auditor`, both case-folded) and one new must-NOT-block control (`adjudicator`, case-folded —
  the rule is role-scoped, not a blanket freeze).
- `gates/conductor-rails/helpers_test.go` — new seed file `ops/conductor/decisions-log.md`.
- `gates/conductor-rails/CONTRACT.md` — §1 extended with the rule statement and grounds; §8 change-log row
  added.
- New mutant `mutants/a-decisions-log-unprotected.{sh,gate}` — undoes the `reason()` clause (the measured
  defect D-19 found, reproduced), gate `TestGRail_a_WriteToolsPerRoleAndZone`.

**Verified RED before GREEN, by hand, before committing** (not just trusting the mutant pass): reverted
`guard-paths.sh` to `HEAD`'s pre-fix content, ran `TestGRail_a` — RED, exactly the cells the mutant predicts
(every non-adjudicator, non-operator role × every spelling of `ops/conductor/decisions-log.md`, plus the two
new case-folded assertions). Restored the fix, re-ran — GREEN. Then committed (`62cd548c9`) — required
before `--apply-all`, since an uncommitted file under `gates/<unit>/` reads as SELF-MUTATION (this repo's
own standing gotcha; hit it once this round on the first attempt, before committing, and it produced exactly
that diagnosis for all five pre-existing mutants — not a real regression, just the residue rule doing its
job).

**`--apply-all gates/conductor-rails`, foreground, to completion, post-commit:**

```
a-decisions-log-unprotected.sh: RED  (gate TestGRail_a_WriteToolsPerRoleAndZone caught it; GREEN before the mutation)
a-notebookedit-unguarded.sh:    RED  (gate TestGRail_a_WriteToolsPerRoleAndZone caught it; GREEN before the mutation)
b-forbidden-always-clean.sh:    RED  (gate TestGRail_b_...; GREEN before the mutation)
c-config-c-flag-skips-check.sh: RED  (gate TestGRail_c_...; GREEN before the mutation)
d-pkill-not-denied.sh:          RED  (gate TestGRail_d_...; GREEN before the mutation)
e-override-leaks-into-spawn.sh: RED  (gate TestGRail_e_...; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

6/6 — the new mutant and all five pre-existing ones (confirming the extension didn't rot a sibling mutant).
Tree clean after the pass (`git status --short` shows only the pre-existing untracked
`ops/conductor/DIGEST-20260923.md`, not mine).

**Post-commit integrity, both before and after `--apply-all`:** `sh scripts/citations.sh --check` →
`violations=0`; `sh scripts/lineage.sh --check` → `violations=0`; `TestG09` (`gates/D0`) → green.

**One mutant-authoring mistake, caught before it reached the exam.** My first draft's apply script verified
success with `grep -q -F -- 'decisions-log'` over the *whole file* — too strong: `MESSAGES["decisions-log"]`
and `message()`'s subject switch still name the string after the `reason()` clause is removed (dead code,
correctly, since `reason()` can no longer return that key), so the blanket grep reported "mutation did not
apply" on a mutation that had, in fact, applied correctly. Fixed to grep for the specific `reason()` line.
Recording it because `docs/03` asks for the reviewer's own errors named, and because it is the same shape as
this file's own `24CONF-P1`/`docs/04` #10 lesson one level down: a check that greps a whole file for a
substring is blind to *where* the substring lives.

## OPEN-FINDINGS

Updated two rows under the reviewer's standing delegated `Status`-closure authority (`docs/00` §6
2026-07-28), independently re-verified against each row's own evidence, not asserted from a report:

- **`24CONF-P21` → CLOSED (`delegated`).** Both of its bound next actions are discharged: `D-18` was
  independently re-derived by a genuine `PROMPT-DECIDE.md` context (already done before this session,
  `REVIEW-r207`); `D-19` — the structural rail gap this finding's own root-cause line named — is now ruled
  and landed, mutant-proven, this round. Residual `24RETR-P21` Phase-1 work (`HOLE-1`) is unrelated
  follow-on, left on that row, not this one.
- **`24RETR-P21`'s tail note** — replaced "`rail gap filed as D-19, open`" with the ruling + landing, so a
  future reader doesn't re-discover D-19 as still-open work.

Line count unchanged (346 → 346, `wc -l`), `citations.sh --check` re-run after the edit → `violations=0`,
per this repo's own OPEN-FINDINGS-edit checklist.

## What I did not do

Did not touch `24RETR-P21`'s actual blocking work (`HOLE-1`, the `corpus-p19-copy.db` rebuild) — that is
next-in-line P21-cycle work (builder lane, per the pin's own ordering: step 3, the 120-control instrument),
not part of D-19's bind. Did not widen the new rule beyond the one filename D-19 named — `DECISIONS-PENDING.md`
and `AWAITING-OPERATOR.md` stay writable by every conductor role, which is correct: D-19's own census only
measured `decisions-log.md`'s history as ruling-shaped, and widening the rule to siblings the ruling didn't
examine would be the reviewer authoring scope the adjudicator didn't grant.
