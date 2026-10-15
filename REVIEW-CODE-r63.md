# REVIEW-CODE-r63 — ledger correction (`24CODE-P43`) + file D-C8 (`24CODE-P41`)

**Tree:** `surface/code`. **Phase:** reviewer, round 63. **Starting point:** `3cf371495` (BUILDER b61:
no new work — prover/reviewer/operator obligations only; TODO-L3.9/L5.8 both current, all checks green).

## 1. Orientation

`REVIEW-CODE-r62.md` §7 named the reviewer's "next actionable work" as `24CODE-P39` — but
`OPEN-FINDINGS.md`'s own `24CODE-P39` row already says the reviewer-lane step is DONE (`922c54e66`, 5/5
RED) and only the operator's hand's re-sweep remains, which predates that fix and is explicitly named
stale in the row itself. So r62's pointer was itself out of date. Per the addendum's work-selection
rule (HIGH before MED before LOW, among OPEN reviewer-lane findings that are actionable), I swept
`24CODE-P4x`: P40/P44/P45/P46 (HIGH) each have their reviewer-lane step DONE already (P45 is CLOSED
outright); nothing HIGH is actionable for this lane this round. Two MED items were:

- `24CODE-P43` — a stale `OPEN-FINDINGS.md` row, explicitly routed to the reviewer lane with a
  suggested correction text.
- `24CODE-P41` — a genuine design trade (accept a measured cost vs. narrow a lock span), not a
  mechanical fix.

## 2. `24CODE-P43` — the correction was already made and never said so

Checked git history, not assumed: `8ae32df2c` (round r58) already appended `24CODE-P43`'s suggested
correction text, verbatim plus an attribution parenthetical, onto `24CODE-P33`'s own row — confirmed by
reading the row directly (`OPEN-FINDINGS.md:428`) and by `git show 8ae32df2c -- OPEN-FINDINGS.md`. But
`24CODE-P43`'s OWN row was never updated to say the fix had landed — it still read "Suggested
correction: append ... " as if still outstanding. That is the exact staleness pattern this finding (and
`P13`/`P16`/`P26`/`P38` before it) exists to catch, now on its own row. Appended a closing sentence to
`24CODE-P43`'s status column naming the commit and closing the loop — no other prose touched, no line
added or removed (`wc -l` before/after both 441).

## 3. `24CODE-P41` — filed `D-C8`, did not rule on it myself

`24CODE-P41` (prover pass fifteen) measured that `D-C5`'s widened `actMu` span — justified as closing
`24CODE-P36`'s `openWorkspace`/`codeRoot()` race — actually covers the WHOLE zeroize shred
(sealed→staging→compute→code-mirror, sequential, no size cap), not just the code-mirror half the race
needed, and that the earlier halves dominate real-world cost (0.6s/GiB measured, not the sub-second
code-mirror-only figure round 24's acceptance measured on an empty fixture). The finding's own "shape of
a fix" names two real options with a genuine tradeoff — this is a decision, not a bug with one correct
fix, so per the addendum (§1) I filed it rather than ruling on it: `ops/conductor/DECISIONS-PENDING.md`
`### D-C8`.

Read `cmd/scd/main.go:977-1048` directly before writing the recommendation (code I may read; I did not
write to `cmd/`, `services/`, `core/`, or `api/`). `shredHalves` is built in a fixed order — key→sealed→
staging→compute→code-mirror, code-mirror `append`ed LAST (line 1024) — and D-13's own lever already
wraps `mirrorHalf.Gone` individually to fire a pause *inside* `cryptoshred.Shred`'s composed call. That
same technique, extended to `Destroy` and paired with acquiring/releasing `actMu` at that narrower
boundary instead of `shredEffect`'s outer scope, closes `24CODE-P36`'s actual race (the only half a
concurrent `openWorkspace` can collide with is the code-mirror one) without serializing the Code surface
behind the sealed/staging/compute halves' own (now measured, corpus-size-dependent) cost. Recommended
option 2 in the filing, with the reasoning above; the adjudicator decides.

## 4. Integrity checks

```
sh scripts/citations.sh --check       -> violations=0
sh scripts/lineage.sh --check         -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

No `cmd/`, `services/`, `api/`, `core/`, `gates/`, or `scripts/` files were touched this round — only
`OPEN-FINDINGS.md` (one row's status column) and `ops/conductor/DECISIONS-PENDING.md` (one new `## OPEN`
entry). No `mutants.sh` run needed.

## 5. Next actionable work

- **The adjudicator:** rule `D-C8` (`24CODE-P41`).
- **The prover:** falsify D-16/G-CODEap/G-CODEaq (still outstanding per r62 §7 — untouched this round).
- **The operator's hand:** the full `gates/code` sweep (now including r62's four mutants and r53's
  `24CODE-P39` fix), `Q-CODE-EVAL` run-2, and the D-C7 clause-6 LIVE session — none of them mine to
  start.
- **The builder:** nothing new; `REPORT-CODE-b61.md`'s "no new work" reasoning still holds (this round
  added no gate).

## 6. My own errors, named

None found this round against the work I actually did. r62's stale pointer to `24CODE-P39` (not mine —
written by the prior reviewer round) is noted in §1 rather than silently worked around, consistent with
this tree's "name the gap" convention.
