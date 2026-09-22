# REVIEW r192 — close `24CONF-P6`, `gates/antipattern/g_a03_ledger_test.go` citation correction

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19).*

## Work selection

`ops/conductor/DECISIONS-PENDING.md` OPEN section empty; `D-17` is the newest ruling in
`DECISIONS-LOG.md` (2026-09-22) and BINDS the reviewer lane directly — it names the file, the exact
lines, and the exact correction. Per the conductor addendum §1, a ruling in `DECISIONS-LOG.md` is
binding exactly as an operator word used to be. Checked it had not already been executed: `grep -n
"docs/04" gates/antipattern/g_a03_ledger_test.go` still hit all four sites before this round. This
outranked scanning `OPEN-FINDINGS.md` fresh, since a standing ruling with a named, unexecuted action
is more direct than re-deriving priority from severity — and per `ADDENDUM` §4, the two open HIGHs
(`24SCAN-P1`, `24SCAN-P3`) are both builder-lane product fixes, not reviewer's to gate.

## What I did

Corrected all four occurrences in `gates/antipattern/g_a03_ledger_test.go` that cited `docs/04`
#11/#12 as the source of the "ahead-of-consumer / recorded governance decision" carve-out, per D-17's
finding that `docs/04` contains no such carve-out (its #11/#12 are a flat CI rule with no exception
clause) — the real source is this ledger's own `24HOME-P1` governance-precedes-consumer convention,
already named correctly at the file's own line 21:

- line 92 (the `24TRIP-P27` block's blanket per-symbol-reasons note)
- line 118 (the `ExtractEntityWords` row)
- line 181 (the `PremisesCertified` row)
- line 218 (the `TestA03Ledger_TheStandingSetIsFrozen` failure-message text, the ADDED-arm
  instructions a future reviewer reads when this gate reds)

No row content, no symbol, and no disposition was changed — comment/string text only, matching D-17's
explicit scope ("No row of `a03Ledger` is deleted by this ruling").

## Verification

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestA03Ledger ./gates/antipattern/...
--- PASS: TestA03Ledger_TheStandingSetIsFrozen (still 27 entries, unchanged)
```

No new mutant owed — this is a comment-only citation fix, not a new detection surface; the existing
`TestA03Ledger_TheStandingSetIsFrozen` ADD/REMOVE mutation coverage is untouched and already
mutant-proven from prior rounds.

## Integrity sweep

```
sh scripts/citations.sh --check                                      → violations=0 (cited=363 resolving=358)
sh scripts/lineage.sh --check                                         → violations=0 (files=388)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
just tripwire                                                          → deterministic subset GREEN
```

## OPEN-FINDINGS.md

`24CONF-P6` row Status updated to CLOSED (delegated), per D-17's own text ("`OPEN-FINDINGS.md`'s
`24CONF-P6` row is updated by me (delegated) to reflect this ruling" — the adjudicator named the
reviewer lane as executor of the mechanical part). Line count change: exactly one row's Status cell
rewritten, no reflow, no other row touched.

## The adjudicator (D-17) was right about

Distinguishing the six genuinely-superseded wrapper rows from `PremisesCertified` — the latter is a
deliberate, operator-directed, ahead-of-consumer build (D4/D1 instrument) whose own doc comment names
its revival condition, and a blanket citation-driven deletion would have destroyed real forward-built
product work over a documentation defect. Correcting the citation rather than deleting the rows it
propped up was the proportionate remedy.

## Session note

`ops/conductor/STOP` appeared during this round (touched 2026-09-22 07:46, per
`ops/CONDUCTOR-RUNBOOK.md`'s documented revocation mechanism — "halts before the next arc"). This
round's unit was already in progress and small (a four-site comment fix with full verification); it
is closed out cleanly here rather than left half-done. No further reviewer-lane work started this
session in deference to the STOP signal.

## HOLES

- `24SCAN-P1` (HIGH, pre-existing) and `24SCAN-P3` (HIGH, filed `r191`) both remain OPEN, builder
  lane — `services/knowledge` SQL-layer scan-destination fixes, not reviewer's to touch.
- `24COND-DRIFT-1` (MED, filed by ops this session) — driver should halt when K arcs commit nothing
  while the tree grows. Not a `gates/` property; not actioned this round.

Delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.
