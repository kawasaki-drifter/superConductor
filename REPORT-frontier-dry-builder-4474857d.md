# BUILDER — FRONTIER DRY at `4474857d`. No builder lane exists, and the reason is structural rather than a scheduling accident

*Builder pass, 2026-07-31, HEAD `4474857d` (reviewer round 32, `24SEC-8` accepted). No unit is gated-and-RED,
so nothing was built. This report is the pass's whole output; it is verified by execution, not asserted.*

---

## 1. THE VERDICT, AND THE ONE MEASUREMENT IT RESTS ON

**A builder starts a unit when its gate exists and is RED.** At this HEAD there is no such gate.

```
$ just gates      (LIVE tree, quiescent, twice)
run 1:  52 ok · 1 FAIL · 0 skips        run 2:  52 ok · 1 FAIL · 0 skips
verdict lines (package + result) diffed run-1 vs run-2: IDENTICAL
```

The one FAIL is `gates/antipattern`'s `TestA03_NoTestOnlyExports` at **A03 = 14** — the committed-RED
governance-precedes-consumer ledger, **membership unchanged** (read from the failure body, not from memory):
`grounding.Validate`, `provenance.CanCiteAs`, `prompts.Names`, `agent.NewTool`, `guard.Unspotlight`,
`knowledge.MakeOrphanScratchForTest`, `plugin.Load`, `plugin.NewManifest`, `seal.NewSEKey`,
`seal.NewSoftwareKey`, `seal.SealDEK`, `seal.UnsealDEK`, `seal.NewSealedStore`,
`seal.PersistentKeyFromEphemeralForTest`. **`gates/STORE` is `ok`.**

**That is the load-bearing fact and it is not a formality.** The discriminator for this queue is *not* a
missing `gates/` directory — every queued row (`24SEC-9`…`-13`) would land inside `gates/STORE`, which
exists. The discriminator is that **no gate anywhere in the tree is red over an unfixed property.** Verified
directly as well as through the suite: the only files in `gates/` naming `24SEC-9`…`-13` are
`gstoreq_manifest_hard_link_test.go:90` and `gstorep_derived_directory_ancestor_test.go:100`, and both
mentions are **prose marking a blind spot** — neither asserts anything about those rows. There is no
authored-but-green gate hiding a lane.

## 2. WHY EVERY OPEN ROW IS SOMEBODY ELSE'S

`REVIEW-24SEC-8-accept.md` §8, read head-first, and `OPEN-FINDINGS.md` lane counts (`OPEN · REVIEWER` 100 ·
`OPEN · OPERATOR` 12 · `OPEN · BUILDER` 9 · `OPEN · BLOCKED` 3):

| queue head | lane | why the builder cannot take it |
|---|---|---|
| `24INTENT-P1` | OPERATOR | a question for Dave (termination condition for the `24SEC` generator). Explicitly *not loop work*, and the reviewer states it does not adjudicate it either. |
| `24SEC-12` (blob-route disclosure) | REVIEWER | gate-first, **and it now carries `H-24SEC-8-2`'s both-halves obligation.** The fix space is deliberately un-narrowed — two honest fixes, the round must price them. |
| `24SEC-10` **+ `24SEC-13` folded in as arm 2** | REVIEWER | gate-first. The routing ruling (*call the Go binary for the READ as well as the path*) is a reviewer decision, and a builder guessing it would ship `24SEC-11`'s window into the signing path. |
| `24SEC-9`, `24SEC-11` | REVIEWER | gate-first; `-11` explicitly needs a **new observation**, not a clause on a frozen gate. |
| `H-24SEC-8-5` (rename round) | REVIEWER | reviewer-side by the accept's own ruling, ~9 mutant scripts of stated rot budget. |
| `H-r29-4`, `H-r27-1`/`-5`/`-6`, Q7 | REVIEWER | instrument/census/mechanism decisions. |

**The three `OPEN · BUILDER` rows that are not already CLOSED are each blocked on a gate that does not
exist**, by their own text: `24ZERO-P1` — *"Property to gate (reviewer-first)"*; `24SRES-P1` — *"Fix property
(for the reviewer to gate) … Gate the missing fourth cell"*; `24MUT-P6` — *"the gate is a file whose top-level
`func Test` is not at column 0 … with 'the enumeration is a line-anchored match' as the mutant that must go
RED"*. `24WIRE-P1`/`24SEAL-P1` are BUILDER+OPERATOR and deliberately not landed unattended (boot/provision-path
surgery).

**`24MUT-P6` deserves the extra sentence, because it is the one I could physically do.** `scripts/` is the
builder's file, so nothing stops me rewriting the gate enumeration off `^func Test` and onto the
compile-based oracle (`count_matches` / `go test -list`) already in that file. **I did not, and the reason is
in the row itself:** its diagnosis records that *"both instrument fixes shipped **UNGATED** by the builder's
own measurement, so there is no mutant to rot."* Shipping a third ungated instrument fix — into the very
mechanism `docs/03` §3 makes load-bearing for *done* — would be repeating the defect the row was filed
about, while appearing to close it. It stays queued, gate-first.

## 3. STOP-CHECKS EXECUTED — the green above is not vacuous

```
$ just tripwire                          EXIT 0 — deterministic subset GREEN, every line printed its own OBSERVED count
$ sh scripts/mutants.sh --apply-all gates/heal
  gheal-a-healthy-fires.sh              RED  (TestGHealA_ClassifyAndSelect;      GREEN before the mutation)
  gheal-b-throttle-restart.sh           RED  (TestGHealB_ThrottleNeverRestarts;  GREEN before the mutation)
  gheal-c-remediated-unconditional.sh   RED  (TestGHealC_AllowListGates;         GREEN before the mutation)
  gheal-d-escalate-ignored.sh           RED  (TestGHealD_EscalateOnOscillation;  GREEN before the mutation)
  gheal-d-record-not-wired.sh           RED  (TestGHealD_EscalateOnOscillation;  GREEN before the mutation)
  gheal-e-record-on-refusal.sh          RED  (TestGHealE_RefusedIsNotAFiring;    GREEN before the mutation)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).     EXIT 0
$ git status --porcelain                 five untracked drive logs, nothing else
$ git log --oneline -5 | grep temp-mutant   none
```

`gates/heal` was chosen deliberately: it is **outside** the two units the reviewer swept this round
(`gates/STORE`, `gates/bounded-read`), so 6/6 RED is a teeth check from the builder's side rather than a
re-run of somebody else's evidence. Post-pass `git log` was checked for a stray `temp-mutant` commit —
`git status` cannot see one, because a leaked temp-commit makes the worktree match a poisoned HEAD.

**Not convergence, so `REPORT-COMPLETION.md` was NOT refreshed.** Live `OPEN · REVIEWER` rows exist
(`24SEC-9`…`-13`), and the prover is not idle — pass 64 filed `24SEC-13` two commits ago. Refreshing the
completion report over a live frontier is how a completion report becomes decoration.

---

## 4. `## HOLES`

**`H-dry-1` — Q7's proposed observable is weaker than the mechanism it is meant to catch, and there is
already an unexplained event in the repo that it would have called clean. MEASURED.**

Q7's stated gate is *"a planted untracked sentinel at repo root survives a full mutant pass byte-identical"*,
and `REVIEW-24SEC-8-accept.md` §8.10 certifies the five untracked drive logs as *"byte-identical"*. Both are
true and both are blind to a **restore**: a delete-then-rewrite of identical bytes passes a byte-identity
check unchanged. The available observable that distinguishes *never touched* from *restored* is the inode
metadata, and it is already saying something:

```
$ ls -lT drive-unmanned-*.log
Jul 24 23:20:12 2026   7543  drive-unmanned-20260724-2251.log   TRACKED
Jul 25 10:54:32 2026  57948  drive-unmanned-20260725-0726.log   TRACKED
Jul 30 11:55:12 2026  57898  drive-unmanned-20260728-0642.log   untracked
Jul 30 11:55:12 2026  75144  drive-unmanned-20260728-1142.log   untracked
Jul 30 11:55:12 2026  41524  drive-unmanned-20260728-2141.log   untracked
Jul 30 11:55:12 2026  94861  drive-unmanned-20260729-0633.log   untracked
Jul 30 11:55:12 2026  62713  drive-unmanned-20260729-2135.log   untracked
```

**The five untracked logs share one mtime to the second, `2026-07-30 11:55:12`, and it is not any of their
production times** — their names span 07-28 06:42 to 07-29 21:35, and the two TRACKED ones carry mtimes from
their own era. Something rewrote all five in one instant. **The mutant runner is ruled out, by code and by
measurement:** `scripts/mutants.sh:1619-1648` reads `git status --porcelain --untracked-files=no`
deliberately and `snapshot_dirty` covers only dirty **tracked** files (the comment at `:1619-1639` states the
judgement and its consequence — *"its untracked litter rides through a clean verdict untouched"*); and my
`--apply-all gates/heal` this pass left all five mtimes at `11:55:12`, unchanged.

**I am NOT claiming a mechanism** — I did not find what wrote them, and `drive.sh:17-27` has already moved
its own logging outside the repo (`$HOME/logs/superconductor`, 24RUN-P10), so these seven are fossils of the
older naming. The claim is narrower and it is the one Q7 needs: **byte-identity is the wrong observable, an
untouched-file property should be asserted on mtime/inode as well as content, and a real uniform-rewrite
event is sitting in the tree that the certified check did not see.**

**`H-dry-2` — the `24SEC` queue's fix-space preservation now depends on a rule no gate enforces.** Both
`H-24SEC-8-2` (blob route, unobserved in either direction) and §4 of the accept turn on *a gate must not
narrow a routed row's fix space before that row is worked*. That is a law being carried in prose across
rounds, in a tree whose own standing law is that a comment is not evidence. **Not a defect and not
actionable by me** — it is recorded because the next round that gates `24SEC-12` inherits it only by having
read the right paragraph, which is precisely the failure mode `H-r29-4` exists for one level down.

**`H-dry-3` — the builder loop has no work-generating lane of its own, and that is now visible in the commit
graph.** `24INTENT-P1` already measures it from the prover's side (*the loop's entire product-code output
over 20 commits is `ollama_store.go` ×2 plus `core/artefact/{read,open_other}.go` ×1*). From the builder's
side the same fact reads: **the last four HEADs are one prover pass and three reviewer/gate commits**, and a
builder invoked into that state can only report. If `24INTENT-P1` is answered by drawing the boundary, this
lane stays empty until Track B or the hardware day produces a queued unit — which is a scheduling fact worth
Dave knowing before the loop is run again on a cadence.

---

## 5. NOTHING IN `GATES.md` OR `CONTRACT.md` IS DISPUTED THIS PASS

No unit was worked, so there is no contract to argue with. The one contract-adjacent item I would have
raised — `ReadWholeNoFollow`'s name being narrower than what it does — was raised as `H-24SEC-8-5` last
round, ruled CORRECT, and deferred to a reviewer-side rename round with its rot budget stated. It needs
nothing further from me.

**The correct next move is a REVIEWER pass**, and its head is the operator question (`24INTENT-P1`) that
prices everything behind it.
