# REPORT-EXP-b6 — `surface/export` tree, builder round 6: green `gates/L3.6` E7b (write-before-record rollback); mutant RED confirmed

*Tree: `surface/export`. Reads `REVIEW-EXP-r7.md` first — this round is exactly its §Holes "owed to the
builder" item: make `gates/L3.6/g36e7b_record_atomicity_test.go` green without weakening any accepted
E1–E9 property, then write and run the atomicity mutant against the real fix.*

## 1. What this round did

`REVIEW-EXP-r7.md` reopened `gates/L3.6` E7 from DONE to NOT DONE: `Shell.Export`
(`services/export/export.go:154-170`) wrote the PDF and sidecar to `dest` BEFORE calling `record()`, and
performed no rollback on a later failure — so a `record()` failure (or a mid-`writeArtifact` failure)
could leave a complete, classified artifact on disk with zero append-only record entry for it
(`24EXP-P3`, HIGH).

Fixed `services/export/export.go` with the rollback the CONTRACT's strengthened E7 text requires,
without touching `CONTRACT.md` §2's signatures (no new seam):

1. `writeArtifact` now tracks which of its own forms it has written so far in the call and, on any
   write error, removes exactly those (handles the "sidecar write fails after the PDF write already
   succeeded" case — `TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk`).
2. `Export` now removes the full artifact (`artifactPaths`, the single path-naming source both the
   writer and this rollback use, so they cannot drift apart) when `record()` fails after a fully
   successful write (`TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk`).
3. `removeArtifact` is a best-effort `os.Remove` over a path list — a path never written is already
   absent, and that is not an error worth surfacing over the real one already being returned.

No change to `authorize`, `NewShell`, `RenderFunc`/`RecordFunc` signatures, or any already-accepted
E1–E6/E8/E9 behaviour.

## 2. Mutant evidence — the new gate bites

Per this role's own discipline ("prove any check you write bites on a real violation before you trust
its green" — not mine to write gates, but the fix's own correctness is mine to demonstrate), I reverted
`services/export/export.go` by hand to the pre-fix shape (write-before-record, no rollback anywhere),
confirmed both new tests go RED for the exact named reason, then restored the fix:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestG36E7b' ./gates/L3.6/...   # against the REVERTED code
--- FAIL: TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk
    ...record failed, and the rendered PDF is still sitting on disk at ".../env-e7b-a.pdf" with NO
    append-only record entry for it...
--- FAIL: TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk
    ...the sidecar write failed, and the PDF half is still sitting on disk at ".../env-e7b-b.pdf" with
    no record entry...
FAIL
```

Restored the fix immediately after (same round, no intermediate commit of the reverted shape) and
re-ran: both tests PASS, all 16 previously-accepted `gates/L3.6` tests unchanged.

This is the mutant `REVIEW-EXP-r7.md` named as owed ("restoring the write-before-record ordering, or
removing the rollback") — done by hand against the real fix rather than via `scripts/mutants.sh`, since
no `.sh` mutant script exists yet for this gate (that script, if the reviewer wants a canonical
`--apply-all`-runnable one recorded in `CONTRACT.md` §5/§8, is reviewer-authored work at acceptance, not
mine to add to `gates/`).

## 3. Verification run this round (verbatim where it matters)

```
CGO_ENABLED=1 go build ./...                                                          # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...                         # 18 PASS (16 prior + 2 new)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen -v ./gates/antipattern/  # PASS, 32 entries unchanged
sh scripts/citations.sh --check                                                       # cited=423 resolving=418 declared=0 violations=0
sh scripts/lineage.sh --check                                                          # files=421 json-bindings=11 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                    # ok
just tripwire                                                                          # TRIPWIRE: deterministic subset GREEN
git status --short                                                                    # only services/export/export.go, plus pre-existing other-lane dirt untouched
```

Committed only `services/export/export.go` plus this report — `ops/conductor/DIGEST-20261012.md` and
`AUDIT-CONFORM-2026-10-12-EXP.md` left untouched (not this lane's to commit, per the addendum's "stage
only your own lane's paths").

## 4. Unit status — my own read, reviewer's word is what makes it official

`gates/L3.6` E7b: both new tests green against the real fix, RED confirmed against the pre-fix shape, no
other property moved. Per `CLAUDE.md` §3 I cannot declare the unit DONE — that is this lane's own mutant
pass (via whatever canonical mechanism the reviewer records in `CONTRACT.md` §8) plus the reviewer's
acceptance.

## 5. Queue — still empty beyond this

Same as `REPORT-EXP-b5.md` §4: no third gated unit exists in this tree's queue
(`Q-L2.7` → `Q-L3.6`, both green). Not picked up, unchanged reasons: `POST /v1/export` wiring (no gate),
`docs/07`'s wire row (prepared-diff channel, none authored yet), `24EXP-P1` (main tree), `gates/L3.8`
(main tree).

## Holes (carried, unchanged — recorded, not decided)

- `H-L36-home`, `H-L36-live-mount`, `H-L36-operator-id-derivation`, `H-L36-pdfa-conformance` — unchanged.
- `services/export.NewDefaultRenderFunc` / root `ExportFontTTF` remain callerless pending `POST
  /v1/export`'s wiring.
- No prepared diff yet for `POST /v1/export`'s `docs/07` row.
- `24EXP-P1` / `gates/L3.8` — main tree's, carried unchanged.
- No canonical `scripts/mutants.sh`-runnable mutant exists yet for E7b (hand-verified this round instead,
  §2 above) — owed if the reviewer wants one recorded in `CONTRACT.md` §5/§8 at acceptance.
