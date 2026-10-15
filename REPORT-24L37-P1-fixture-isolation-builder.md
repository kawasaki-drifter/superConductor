# REPORT — `24L37-P1` §2 item 4 fixture amendment (builder, `gates/L3.7`)

## What I built

`REVIEW-r278`/`r279` named this builder-owed: `gates/L3.7/CONTRACT.md` §2 item 4's REVIEWER AMENDMENT
2026-10-13 (`24L37-P1`, change log #3) requires the leakprobe bait/echo turns (`"espresso budget"` /
`"what did you just say"`) to **REPLACE** `out.Claims` for that turn, not append to the shared base —
isolating their `Envelope.Body` to only their own claim(s) so the whole-blob leak mutant
(`l37-leak-whole-body-into-backing`, CONTRACT §5 item 2's second form) is defeated by the invariant this
unit actually tests, not incidentally masked by the shared base's unconditional `fixture-poison-1`/`-2`
claims tripping `guard.Screen` for an unrelated reason.

`cmd/scd/verbs_gate.go`: both leakprobe branches (lines ~617–642) changed from
`out.Claims = append(out.Claims, ...)` to `out.Claims = []proposedClaim{...}` — a direct assignment that
discards the base's four unconditional claims for these two turns only. Nothing else in the function
changed; every other keyword branch (`ajax`, `convoy`, `unbacked`, `miscased`, `projection`, `upgrade`,
`frameclass`, `scalecheck seed`/`echo`) still correctly appends, as CONTRACT §2 item 4's amendment says
only these two turns are affected.

## Measured, not assumed

- `go test -tags gate -count=1 -v ./gates/L3.7/...` → all nine properties (T1–T9) PASS, including T2/T3
  (the ones this change targets) and T9 (unrelated, confirmed untouched).
- `sh scripts/mutants.sh --apply-all gates/L3.7` → all five currently-recorded mutants still RED
  (confirmed GREEN before mutation): `l37-leak-body-into-backing` (the existing per-claim form, still
  works against the isolated fixture — CONTRACT §5 item 2 says the two forms are independent, not
  substitutes), `l37-no-dispatch-thread-awareness`, `l37-no-domain-write`, `l37-no-turn-cap`,
  `l37-scale-recapped-lookup`.
- §2 item 5's regression sweep, re-run in full against this change:
  `go test -tags gate -count=1 ./gates/ask-dispatch/... ./gates/verbs-substance/... ./gates/compute/...
  ./gates/grounding-frame-class/...` → **all four green**, including `ask-dispatch` and
  `verbs-substance`/`G-VSUB-a` and `grounding-frame-class`/`G-FRC-w`, which `REVIEW-r278`/`r279` recorded
  as pre-existing-red for reasons independent of this unit (`24CONF-P40`/`D-30`'s `servedOnly` collision,
  and the `24GROUND-P53` frame-stripping axis respectively). Not something this change fixed — the gap
  closed between r279 and r285 via `D-30` bind 3's `downgrade_reason` wiring (accepted `REVIEW-r285`),
  which this round's regression run simply observes as already-closed. Confirmed by reading: nothing in
  my diff touches `api/grounding`, `services/entail`, `services/guard`, or the frame/projection/adjunct
  branches.
- Full-tree integrity: `CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` →
  violations=0 (cited=446); `sh scripts/lineage.sh --check` → violations=0 (files=423); `TestG09`
  (`gates/D0`) ok; `just tripwire` → deterministic subset GREEN.

## Owed, not mine

`l37-leak-whole-body-into-backing` (CONTRACT §5 item 2's second, now-realizable form) is reviewer-owed
per `docs/03-METHOD.md` §3 — write it, confirm RED before mutation, run `--apply-all` to confirm RED
after. I did not write it: gates are the reviewer's, in their entirety, including a unit's mutants.

## HOLES

None new. The CONTRACT's own §4/§5 residuals (T5's unrealizable side-channel mutant, the exact cap `N`,
foreign-thread-id behaviour) are unchanged by this fixture-only edit.
