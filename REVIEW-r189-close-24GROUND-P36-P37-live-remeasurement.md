# REVIEW-r189 — close `24GROUND-P36`/`24GROUND-P37` on a live re-measurement, no new code

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

Starting HEAD `0ebfd646f` (`REVIEW-r188`, H-L57-2 acceptance).

## Phase / work-selection

The builder was mid-unit at session start (driver lock present, `[dirty:10]` in the latest
`ops/conductor/DIGEST-20260921.md` row, uncommitted `superConductor/*.swift` changes matching
`TODO-L5.7-shell.md`'s ROUND 2 canvas-fidelity checklist item-for-item) — per `docs/03-METHOD.md` §2
phase D, nothing for the reviewer there.

Per the conductor addendum's severity-first rule (`ops/conductor/ADDENDUM.md` §4), surveyed
`OPEN-FINDINGS.md` for the highest-severity actionable reviewer-lane item. `24GROUND-P36` (HIGH,
"still the single highest-priority item in the tree" per D-11) is the standing answer every round
since `r170` has given — but `REVIEW-r187`'s own work-selection note claimed it was "real
gate-authoring work... NOT started this round," which turned out to be **stale**: the gate-authoring
work D-13 asked for was built and accepted three rounds earlier (`gates/grounding-scope-baseline`,
`REVIEW-r174`; `gates/grounding-scope-baseline-fronted` after `D-14`, `REVIEW-r178`). What had never
happened is a **re-run of the L1.3 livegate that originally surfaced the finding** — every acceptance
round measured the new gate's own fixture rows, none went back to `TestG13a`/`TestG13m`.

## What I did

**Re-ran the live grounding gate, foreground, to completion, against gpt-oss:20b (resident on this
box):**

```
CGO_ENABLED=1 go test -tags 'gate livegate' -run TestG13a -v ./gates/L1.3/   → PASS (2/2, 21.10s)
CGO_ENABLED=1 go test -tags 'gate livegate' -run TestG13m -v ./gates/L1.3/   → PASS (9/9, 3/3 cycles, 131.48s)
```

First `TestG13a` attempt failed at boot (`scd never wrote .run/address`) — a leftover RAM-backed
mission-scratch mount from an earlier session made `scd`'s own BOOT SWEEP decline to release it
(`.run/scd.log`: *"something is using it... left attached... another appliance process may be
alive"*), delaying boot past `run.sh`'s polling window. Not a grounding failure: the process (pid
91813) came up seconds later and `.run/address` existed once I checked. Ran `just run-stop` (the
repo's own designed stop — only signals PIDs in `.run/pids`, does not touch the launchd-supervised
`/Applications/superConductor.app` instance also running on this box, confirmed by path before
touching anything) and retried clean.

**Did not stop at the gate's own read.** Per `24GROUND-P2`'s own lesson in this exact file ("one
green execution... is the difference between evidence and a lucky draw"), ran the full R=3×K=3
`TestG13m` regime, not just `TestG13a`. Then isolated the mechanism directly: a disposable
in-package probe (`api/grounding/zz_p36_probe_test.go`, written, run, deleted — `git status --short`
confirmed no trace) called the real exported `grounding.ChunkBacksClaim` on the exact chunk/claim
pair `D-11`/`D-12`/`D-13` traced by hand (`"...operates at a nominal pressure of 47.3 bar under
standard load."` / `"The nominal pressure of the primary coolant loop is 47.3 bar."`) — returned
`true`, where the 2026-09-20 hand-trace in `24GROUND-P37`'s own row got `false` from condition (6)'s
pre-`SBL`/`SBLF` refusal. This ties the live reversal to the specific fix D-13/D-14 shipped, not to
an unrelated variable (corpus, loadout, sampling).

**Recorded the measurement in `gates/L1.3/CONTRACT.md`'s change log** (2026-09-21 row) — no gate,
fixture, or oracle changed; this is a measurement row in the same style as the two 2026-09-20 rows
that recorded the original 9/9-ungrounded finding, per `docs/06-AUDIT.md` §3.

**Closed `24GROUND-P36` and `24GROUND-P37` in `OPEN-FINDINGS.md`**, Status cells only, under the same
delegated-closure authority `REVIEW-r187`/`24CONF-P18`/`D-16` already established and used
(`docs/00` §6's 2026-07-28 row). Line count unchanged (328 → 328, two cells rewritten, no row
added or removed) — `citations.sh --check` re-run clean after the edit.

## Why this is a closure and not a reopening of `gates/grounding-scope-baseline{,-fronted}`

Neither frozen unit was touched. `SBL-1`/`SBLF-1`'s own `CONTRACT.md`s already named the expected
consequence (admitting the baseline-qualifier class) and were accepted on their own fixture rows,
mutant-proven. This pass adds nothing to their scope — it only confirms, against the *original*
symptom (the L1.3 livegate `D-11` filed from), that the consequence those units predicted actually
landed end-to-end. `docs/03`'s "gate precedes fix, mutant proves it" was already satisfied by `r174`/
`r178`; what this pass closes is the finding-tracking gap, not a gate.

## Integrity sweep, all green

```
sh scripts/citations.sh --check                                      → violations=0 (cited=361 resolving=356)
sh scripts/lineage.sh --check                                        → violations=0 (files=388)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
just tripwire                                                        → deterministic subset GREEN
```

## What I got wrong before measuring

I initially took `REVIEW-r187`'s "NOT started this round — named below as next" at face value and
nearly queued fresh gate-authoring work on `24GROUND-P36` (a *new* unit distinguishing baseline vs.
exceptional conditions) — which would have duplicated `SBL-1`/`SBLF-1` from scratch. Reading
`gates/grounding-scope-baseline{,-fronted}/CONTRACT.md` and their acceptance reviews directly, not
trusting the most recent review's own characterization, is what caught this. "The builder's report is
not evidence" cuts the same way for a reviewer's own prior-round report.

## Holes / residuals, not touched by this pass

- **Fix (b)** — wiring `activateEntail`'s NLI specialist into the self-provisioned loadout path — is
  still unbuilt (CLAUDE.md's own "Current state"). No longer required to close `24GROUND-P36`, but
  still a real gap: every livegate run in this repo, including the two just re-run, has exercised the
  lexical veto, never the NLI path.
- **`24CONF-P15`** (MED, OPEN, unaddressed by this pass) — no standing gate observes cross-unit
  agreement across the whole grounding condition-(5)/(6) family, and none of these units are in
  `just tripwire`'s enumerated selection. This pass's own near-miss (trusting a stale prior-round
  characterization instead of the frozen contracts) is a version of the same blind-spot shape, one
  level up (review history, not gates) — named, not fixed here.
- **`24GROUND-P38`/`P39`/`P40`/`24CONF-P16`/`P19`** — separate live findings in the same
  `api/grounding/support.go` neighborhood, untouched by this pass, still OPEN.

## Next

Per the severity-first rule, re-survey `OPEN-FINDINGS.md` for the next-highest actionable
reviewer-lane HIGH now that `24GROUND-P36`/`P37` are closed (candidates seen this pass, not yet
verified fresh: `24GROUND-P38`/`P40`, `24CONF-P16`). `L5.7-R2` remains builder-lane, in flight,
untouched by this review.
