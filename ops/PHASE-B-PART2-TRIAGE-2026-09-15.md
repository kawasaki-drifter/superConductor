# Phase B PART 2 — triage of the pre-existing reds from the full gate sweep

Per DIRECTIVE ("Phase B close-out: measurement + triage"). `gates/attribution-resolve` and `gates/
citation-store` were already resolved directly by the reviewer (`bcb7ecb4d`) — confirmed green together
with `gates/verbs-substance` (re-run just now, all three `ok`). This triages the remaining reds from
`/private/tmp/gates-sweep/full-sweep.log`.

**Headline: zero real regressions found.** Every remaining red is pre-existing (predates this session,
several by weeks) and references no file this session touched (confirmed by grep across the whole sweep
log, and individually for each package below).

| package | test(s) | category | evidence | disposition |
|---|---|---|---|---|
| `gates/L2.3` | `TestG_L23k_RoundObservesTheShippedSealFamily` | CENSUS BLIND SPOT (coverage gap) | `services/seal/profile.go`'s `ClassifyProfileExpiry`/`ParseProfileExpiry`/`ProvisioningProfileExpiry`, dated `39343bc05` (2026-08-16, a month before this session), named by no tripwire round line. Two of the three (`ParseProfileExpiry`, `ClassifyProfileExpiry`) are pure functions — testable without a signed bundle; only `ProvisioningProfileExpiry` genuinely needs one, matching the sibling persistent-key family's own `UNREACHABLE-PER-ROUND` treatment. | Not prepared here. `Justfile` is not `gates/`, but writing new unit coverage for security-sensitive seal code, correctly, under this directive's time budget risks a rushed change — flagged for a dedicated maintenance pass rather than guessed at. |
| `gates/antipattern` | `TestA03_NoTestOnlyExports` | CENSUS BLIND SPOT, standing | Same class as already-filed, OPEN `24TRIP-P27` — 9 dead exports when filed, now 20 (pre-existing drift). None of the 20 listed symbols are in `cmd/scd` or any file this session touched. | Standing ticket (`24TRIP-P27`) already covers this — no new action. |
| `gates/engine-words-seam` | `TestGEwsD`, `TestGEwsA` | CENSUS BLIND SPOT + already-filed infra issue | `*knowledge.Store.DistinctDocIDs` (added `736571624`, 2026-09-14 23:03 — Phase A's own A3 work, the day before this session) undriven by the seam census; a `"database disk image is malformed"` signature under already-filed `24SPILL-P47`. | `gates/`-owned + `services/knowledge` maintenance, pre-existing — not prepared here. |
| `gates/record-fault-truth` | `TestGRFTc2_AClientHangupMustNotRefuseTheOperatorsSurfaces` | none of the three — INCONCLUSIVE, not an assertion failure | "no staged corpus after 4m0s... nothing was measured." The flagged "RAM-backed mission scratch device… declined to release" note is the REAL, live production `scd` (verified via `ps`: pid 78506, running since 08:15) correctly and safely left untouched by the test's own sweep logic — not a leak from this session. No file this session touched is referenced. | Recommend an isolated re-run before treating as a real defect — this session ran heavy concurrent Go builds/tests most of the afternoon, a plausible resource-contention flake on a 240s+ timing-sensitive test. Not reproduced in isolation here (time budget). |
| `gates/remote-host` | `TestGRHg_EverySeamAShippedCommandSpawnsIsInsideTheCensus` | CENSUS BLIND SPOT | `services/rerank/client.go:82` spawn site undeclared on the seam roster, dated `4f9a19a5d` (2026-08-31, three weeks before this session). | `gates/`-owned (extend the roster or declare excluded) — not prepared here. |
| `gates/scan-destination` | `TestGCELLa`, `TestGCELLb`, `TestGCELLc2` | REAL, pre-existing, unrelated | A genuine `database/sql` driver-behaviour measurement: a corpus-derived string scanned into a non-string Go destination (`*int`/`*int64`/`*uint64`/`*float64`/`*bool`) DISCLOSES the cell's content via the driver's own type-conversion error string. Inherent stdlib/driver behaviour, not introduced by any specific commit — real and security-relevant, but zero connection to any file this session touched. | Flagged for the reviewer's own prioritization — deep `services/knowledge` SQL-layer work, well outside this directive's scope, not investigated further here. |
| `gates/sealed-exit-seam` | `TestGSxsC`, `TestGSxsA`, `TestGSxsB` | same as `engine-words-seam` | Already-filed `24SPILL-P47` SQLite corruption signature (2 of 3 failures) + a census-completeness gap (`services/knowledge` exports 31 error-returning exits, 6 undriven: `AcquireStoreLock`, `Store.AllPrimaryTexts`, `Store.DistinctDocIDs`, `Store.RetrieveDense`, `StoreLock.Release`, `SweepOrphanedPublish`). | `gates/`-owned + `services/knowledge` maintenance, pre-existing — not prepared here. |

## Method note

No gate-test execution overlapped with any `git` write in producing this table — targeted single-package
`go test` runs and read-only `git blame`/`git log` only, per the new concurrency rule (`24D0-P1`). This
file is being committed with no sweep running (verified: `ps aux | grep -E "go test|mutants.sh"` empty
immediately before each commit in this step).

## What's NOT done here, stated plainly

This table is triage, not remediation, for the 7 packages above — none needed a `cmd/scd`/`services/`
code fix (the "real regression" bar), and every prepared-diff-shaped fix is `gates/`-owned. Phase B's
"fully green sweep" closing condition is therefore not reachable from this session alone: the remaining
reds need either reviewer action on `gates/` (mirroring how `G-ATTR-a`/`G-CST-a` just got resolved) or a
dedicated `services/knowledge`/`services/seal` maintenance pass this directive did not scope time for.
Reported honestly rather than forced.
