# REPORT — builder round, HEAD `bf7290a22` — no unit build; filed `24SCAN-P2`

*Builder lane, delegated (`docs/00` §6, 2026-09-19).*

## Starting state

`REVIEW-r190` left `gates/L5.7` canvas-fidelity ROUND 2 fully built and independently re-verified,
awaiting only the operator's LIVE redeploy+read (not builder-actionable). `TODO-L5.7-shell.md`'s own
acceptance line confirms this. `ops/conductor/DECISIONS-PENDING.md`'s OPEN section is empty.

## Work-selection

Checked `OPEN-FINDINGS.md` for the highest-severity actionable row (conductor addendum §4). Verified,
not assumed, that the three items I expected to still be open were already closed:

- `24LINEAGE-P5` items (2) [L1.3 reason-model anchor swap] and (4) [MBOM teacher-lineage column] are
  DONE — confirmed in `gates/L1.3/CONTRACT.md`'s 2026-09-20 change-log rows and
  `ops/conductor/MBOM-ATTESTATION.md`. Item (5) [census attestation arm `G-LIN-i`] is DONE — confirmed
  landed and green (`9d291d63a`, `9ff82d6ae`). Item (1) [P21 voter roster] is structurally blocked: no
  live roster code exists outside frozen `ops/24RETR-P21-evidence/` (guard-paths denies writes there;
  D-4 parked Phase 2 entirely) — nothing to build.
- `H-L57-2` (ask-dispatch) is accepted (`REVIEW-r188`, `0ebfd646f`) — its `Status: OPEN.` ledger text is
  stale (the known ledger-drift shape `24CONF-P1`/`P18`/`P12` already name), not live work.
- `24GROUND-P36` is closed in its own row text (delegated adjudication, re-measured 9/9 grounded).

Also dispatched a background agent to independently sweep the remaining ~200 `OPEN-FINDINGS.md` rows
against git history — it corroborated: every genuinely-open row is REVIEWER lane (requires a `gates/**`
edit, forbidden to builder), OPERATOR lane, or blocked on the still-unruled D-4 (entailer-verifier
campaign). No fresh builder-lane row survived cross-checking.

## What I found by running gates directly, not by reading the ledger

`gates/scan-destination` (`24SPILL-P8`'s frozen anti-drift census/mutants unit, the one `24SCAN-P1`
names as "the standing census") is **RED at HEAD**, previously unflagged by any round or ledger row:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/scan-destination/...
--- FAIL: TestGCELLc2_EveryExportedStoreMethodIsDrivenOrDeclaredNotARead
    3 exported method(s) on *knowledge.Store are neither driven by G-CELL-c nor declared not-a-read:
    AllPrimaryTexts, DistinctDocIDs, RetrieveDense
```

`gates/scan-destination` is not in `just tripwire`'s enumerated selection (`grep -n "scan-destination"
justfile` — no hits), so this joins the `24LINEAGE-P7`/`24CONF-P15` class: a real, mutant-backed gate
whose red sits below every commit-time visibility floor. Read the three methods
(`services/knowledge/dense.go`, `doc_identity_source.go`, `lowercase_census_source.go`): every scan
destination is a `string` or the existing safe `intCell` scanner — nothing looks unsafe by inspection.
But `gates/scan-destination/CONTRACT.md` §8.2 is explicit that a read is not the accepted evidence here
("a measurement of one implementation is not a measurement of an interface" — an in-package
`sql.Scanner` that delegates to `sql.NullInt64` reads clean and discloses). Closing `TestGCELLc2` means
editing `cDrivenReads`/`cNotAReadPath` inside `gates/scan-destination/g_cellc_effect_test.go`, which is
`gates/`-owned — not mine to fix. Filed as `24SCAN-P2` (MED) in `OPEN-FINDINGS.md`, diagnosed to the
exact three method names and the exact mechanism, per "never fix a reviewer bug yourself — diagnose
precisely and hand it back."

## What I did NOT do

No `gates/**` write. No product code change — the three methods' destinations look safe on inspection,
but I am not the authority the CONTRACT accepts for that claim, and inventing a fix for an unmeasured
gap would be exactly the "test injects the missing piece" antipattern this repo's own doctrine names.

## Verified this round

```
sh scripts/citations.sh --check                                      → violations=0 (cited=361 resolving=356)
sh scripts/lineage.sh --check                                        → violations=0 (files=388)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
just tripwire                                                         → deterministic subset GREEN
```

## HOLES

- `24SCAN-P2` (MED, this round) — the reviewer needs to drive `AllPrimaryTexts`/`DistinctDocIDs`/
  `RetrieveDense` through `G-CELL-c`'s real poisoned-canary effect test (or declare a reason each is not
  a read), per the row's own text. If the drive finds an actual disclosure, that becomes builder work.
- `24SCAN-P1` (HIGH, pre-existing, unchanged this round) is the sibling finding this same unit still owes
  — the `services/knowledge` SQL-layer enumeration it asks for is a separate, not-yet-started pass.

## Files touched

`OPEN-FINDINGS.md` (one row appended, `24SCAN-P2`), this report. No `gates/**`, no `docs/00-04`, no
product code.
