# REPORT — `24ENTAIL-P1` (`gates/entail-respawn-reverify`, `G-ERR`) + `24TRIP-P25` BUILDER-lane half

Picked up from `REVIEW-r144` (`fcc619cc5`), starting state `fcc619cc5`. Two independent pieces of BUILDER
work were named there; both done this pass, in two commits (plus one doc-only follow-up):

- `58bf29f83` — `24ENTAIL-P1` fix (`services/entail`)
- `047910bd8` + `c47436c98` — `24TRIP-P25` BUILDER-lane half (A05 Python-zoning relocation)

## `24ENTAIL-P1` — what I built

`services/entail/client.go`: `Client` now stores `Pinned` (path+sha256) for all four artifacts instead of
bare path strings. `spawnLocked` — called by both `NewClient`'s first spawn and every later self-healing
respawn in `Entails` — re-verifies each artifact's content (`sha256NoFollow`) against the digest pinned at
construction BEFORE `exec.Command` runs anything. A mismatch returns an error and nothing is spawned; the
existing self-heal/fail-closed plumbing in `Entails` already turns that into a refused veto call (unchanged).

`services/entail/activate.go`: `Activate` dropped its own duplicate verify-loop and now just calls
`NewClient(entailBin, ortLib, model, tokenizer)` — one check, in one place, that both the first spawn and
every respawn go through, so construction-time attestation and respawn-time attestation cannot drift apart
again (which is exactly how this gap opened in the first place, per the finding).

`NewClient`'s signature changed (`string`×4 → `Pinned`×4). `CONTRACT.md` §2 only freezes `entail.Activate`
and `grounding.ChunkBacksClaim` — `NewClient`'s only non-test caller is `Activate` itself. Updated the three
on-box-only test call sites (`client_test.go`×2, `eval_test.go`×1) via a new `pinFile` test helper that
hashes the artifact's own current content — self-consistent, since those tests (gated behind `SCD_*` env
vars, skip otherwise) have no independent pin to check against.

**Gate state:**

```
$ go test -tags gate -count=1 -v ./gates/entail-respawn-reverify/...
--- PASS: TestGERRa_ATamperedRespawnMustNotGovernTheVeto
--- PASS: TestGERRb_ALegitimateRespawnMustStillSelfHeal
PASS
```

Run 3× consecutively, identical. `gates/entail-activation` (`G-ACT`) still green, untouched. `go build -tags
gate ./...` clean. `go test -count=1 ./services/entail/...` green (on-box tests skip). `gofmt -l
services/entail/ gates/entail-respawn-reverify/` clean. `go vet -tags gate ./...` clean.
`TestA03Ledger_TheStandingSetIsFrozen` still reports 15 entries, unmoved.

**Mutants are OWED, not written** — `CONTRACT.md` §5 is the reviewer's job at acceptance (five hypotheses
recorded there to measure, not assume).

## `24TRIP-P25` BUILDER-lane half — what I built

`docs/design/export-nli-onnx.py` violated `docs/05-REPO.md` §2 (Python lives only in `ingestion/` and the
sandbox). The finding named two options: relocate under `ingestion/`, or extend `docs/05` with a new
documented exemption zone. `ingestion/__init__.py`'s own stated intent — "provisioning-time Python... online,
OUTSIDE the self-heal path" — matches this script exactly (a one-shot artifact-export tool, not runtime
code), so relocated rather than amending a frozen doc for a case an existing zone already covers.
`git mv docs/design/export-nli-onnx.py ingestion/export_nli_onnx.py` (renamed to the package's `snake_case`
convention). Confirmed no Go/Python code imports the old path (`grep -rln` outside docs/audit files, and
`ingestion/__init__.py` does not import submodules, so nothing broke by the addition). Updated the one prose
reference to it in `docs/design/meaning-aware-veto.md`.

```
$ go test -tags gate -count=1 -v -run TestA05_PythonZoning ./gates/antipattern/
--- PASS: TestA05_PythonZoning
```

`TestA03_NoTestOnlyExports` is still red — correctly: it is a raw census, by design red whenever the A03
ledger is non-empty (`REVIEW-r144`'s own words), unrelated to this fix.

## HOLES

- **`gates/antipattern/g_a03_ledger_test.go:59`'s own comment now names a stale path** (`docs/design/
  export-nli-onnx.py`) — it describes the A05 half as "separate and untouched here," which was true when
  written and is now discharged, and the path itself moved. I did not touch it: `gates/` is reviewer-owned in
  its entirety, including comments (`docs/03` rule; the standing law "comments are not evidence" cuts both
  ways — I should not silently leave a misleading one uncorrected either, hence naming it here rather than
  fixing it myself).
- **`OPEN-FINDINGS.md`'s `24TRIP-P25` row Status is Dave's to set, not mine** — I did not edit it. The row's
  BUILDER-lane half (A05 relocation) is discharged by `047910bd8`; the REVIEWER-lane half (A03 ledger
  paperwork) was already discharged by `REVIEW-r144`. Both halves of `24TRIP-P25` are now done; only the
  `Status` field itself is unset, by design (operator-owned).
- **`CONTRACT.md` §5.4's named gap stands, unresolved by choice**: `G-ERR-a`/`-b` only vary the `bin`
  artifact's digest. The fix I built re-verifies all four artifacts identically (same loop, no special-casing
  of `bin`), so its actual reach is wider than the two arms exercise — but that is inferred from reading the
  loop, not measured by a third arm. `CONTRACT.md` §5.4 already flags this as the accepting reviewer's call,
  not mine to add.
- **Did not run the full `just tripwire`/`just gates` sweep this pass.** Scoped runs only (`gates/entail-
  respawn-reverify`, `gates/entail-activation`, `gates/antipattern`, `services/entail`), per the standing rule
  against unscoped `./gates/...` runs (they execute `gates/D0`'s own temp-commit tests). The touched surface
  is fully covered by what was run directly.
- **`24SEDEF-P1` / `se-custody-default`** — untouched, per `REVIEW-r144`'s own reasoning: still blocked on
  Dave's word on whether `se-custody-default` is retroactively in scope. Nothing changed that would revisit
  that.

## Anything I think is wrong in the frozen docs/contract

Nothing. `CONTRACT.md`'s scope, arms, and "no mechanism named" discipline all held up; the fix that passed
both arms is exactly the shape §2 anticipated ("a fix that threads `Pinned`/digests through `Client` as new
fields set by `Activate`... passes these arms on identical terms").
