# TODO — `gates/sealed-exit-seam` (`24SPILL-P47` + `H-b82-4`)

Gated reviewer-first at `18d30852` (`REVIEW-r83`). Baseline measured at HEAD before any product edit:

```
G-SXS-a FAILED: 3 OPERATOR-FACING EXIT(S) … [OpenSealed ReopenUnsealed SealedStore.ReopenCorpus]
  each on 4 of 13 damageable page(s)
G-SXS-b, G-SXS-c, G-SXS-d green.  FAIL  84.112s
```

Reproduced independently of the reviewer's own run, same three exits, same page counts.

---

## PLAN — in order, each with what blocks what

1. **[DONE]** `roleMission` in `engine_words.go`. Blocks 2/3/4: all three exits read BOTH halves of a
   mission, so `roleRecord`/`roleCorpus` are each false on the other half's page. Not a fork (§3.1 protects
   the LIST and the REPLACEMENT; the role is the replacement's parameter).
2. **[DONE]** `OpenSealed` — named returns + `defer` seam. The class closer.
3. **[DONE]** `ReopenUnsealed` — named returns + `defer` seam. The exit NEITHER `24SPILL-P47` NOR `H-b82-4`
   named.
4. **[DONE]** `SealedStore.ReopenCorpus` — seam inside the EXISTING defer, **after the recover, before the
   shred join** (order is load-bearing — see 5 below).
5. **[DONE]** Gate green: `ok 82.318s`, 26 seam firings, 13/13 pages refused, 0 leaks.
6. **[DONE]** Prove the class closer is not decorative — the revert experiment (see `## MEASUREMENTS`).
7. **[DONE]** Tree-wide regression + rot: scoped gate re-runs over every unit that drives these three exits,
   `--exam-residue`, `--verify-applies` over all mutant dirs.
8. 🚨 **[WAS MARKED DONE AT `43c5e069` AND WAS NOT DONE — LANDED FOR REAL AT THIS PASS.]**
   `REPORT-sealed-exit-seam-builder.md` incl. `CONTRACT` §6's four obligations and `## HOLES`.

   **The report was in no commit, on no branch** (`git log --all --diff-filter=A -- 'REPORT-sealed-exit-seam*'`
   → nothing), and this row said `[DONE]` in the same commit that did not contain it. The reviewer opened its
   mutant pass at `39125e6b` with the builder's `## HOLES` missing and no way to know: clean `git status`,
   green gate, a TODO saying done. ⭐ **A TODO IS A MEMORY AND A MEMORY CAN BE WRONG ABOUT ITS OWN
   COMMIT** — the only honest record of what landed is what `git log` says landed. Filed as `H-b84-1`
   (OPERATOR lane) in the report: `24EXAM-P1`'s class with no detector in it.

---

## MEASUREMENTS THAT COST SOMETHING (do not re-derive)

- 🚨🚨 **A FULL-TREE `go test -tags gate ./gates/...` RUN DESTROYS UNCOMMITTED WORKING-TREE EDITS.** Measured
  twice this pass: `services/knowledge/engine_words.go` was silently reverted to HEAD mid-edit, both times
  while a background `./gates/...` run was in flight, and `git status` showed the file clean afterwards. This
  is the same class as the recorded "nothing may `git commit` while a `gates/D0` run is in flight" rule, one
  step earlier: `gates/D0`/`gates/wire` bind and boot a clone and restore the tree. **COMMIT FIRST, THEN
  SWEEP — and never run the full tree with a dirty working tree.**
- `withheldEngineWords` **REPLACES**, it does not edit. So placement is a product decision, not a detail:
  seaming `ReopenCorpus` at the BOTTOM of its defer would let one engine sentence anywhere in the reopen's
  own error DELETE the shred's "your plaintext is readable in the clear on durable storage" warning. That is
  `24COST-P1`'s own lesson arriving through a different finding's fix.
- `unopenableSealedMission` (`24SPILL-P36`) composes text with **no** engine sentence in it, so the new
  `OpenSealed` defer is a NO-OP on that path and `gates/seal-image` is untouched. Verified by reading the
  function, then measured by re-running the unit.
- `fts5Rebuild`'s error reaches `takeCorpusIndexCustody`'s refusal through **`%s`, not `%w`** — so before
  this fix the engine's cause was in the TEXT and NOT reachable through `Unwrap`. The seam at the exit is
  what makes it reachable, which is why Q5's count for `OpenSealed` is 4 and not 0.

## HOLES

See `REPORT-sealed-exit-seam-builder.md` `## HOLES` — that is the copy the reviewer reads.
