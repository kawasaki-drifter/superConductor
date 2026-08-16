# TODO — `24ENTAIL-P1` / `gates/entail-respawn-reverify` (`G-ERR`) — builder

Gated by `REVIEW-r144` (round 5, `fcc619cc5`). Property: a respawned `scd-entail` helper must be re-verified
against the digest `Activate` originally pinned; a respawn that re-execs a digest-mismatched path must
refuse. `CONTRACT.md` §2: no mechanism named, only the two exported names `entail.Activate` and
`grounding.ChunkBacksClaim` may be driven — no new surface on those two.

## Plan

1. Thread `Pinned` (already exported, `activate.go`) through `Client` instead of bare path strings, so the
   digest attested at construction is still there to check on every later respawn.
2. Move the digest-verification loop from `Activate` into `spawnLocked` (called by both `NewClient`'s first
   spawn and every self-healing respawn in `Entails`) — ONE check, not two copies that could drift apart.
   `Activate` no longer duplicates the loop; it just calls `NewClient` and lets `spawnLocked` own it.
3. `NewClient`'s signature changes (`string`×4 → `Pinned`×4). Not mentioned by CONTRACT §2 (only `Activate`/
   `ChunkBacksClaim` are frozen), and its only non-test caller is `Activate` itself. Updated the 3 on-box-only
   test call sites (`client_test.go`×2, `eval_test.go`×1) via a new `pinFile` test helper that hashes the
   artifact's own current content (self-consistent — those tests have no independent pin to check against,
   unlike `G-ERR`'s gate, which deliberately pins against content it later tampers).

## Done

- [x] `services/entail/client.go` — `Client.bin/ortLib/model/tokenizer` are now `Pinned`, not `string`.
      `spawnLocked` verifies each artifact's `sha256NoFollow(path)` against its pinned `SHA256` before
      `exec.Command`, on every (re)spawn.
- [x] `services/entail/activate.go` — `Activate` drops its own verify loop, calls `NewClient(entailBin,
      ortLib, model, tokenizer)` directly (now type-compatible), relies on `spawnLocked` for the check.
- [x] `services/entail/client_test.go`, `eval_test.go` — updated the 3 on-box call sites for the new
      `NewClient` signature via `pinFile`.
- [x] `go build -tags gate ./...` — clean.
- [x] `go test -tags gate -count=1 -v ./gates/entail-respawn-reverify/...` — **both arms green**
      (`G-ERR-a` and `G-ERR-b`), run 3× consecutively, identical.
- [x] `go test -tags gate -count=1 -v ./gates/entail-activation/...` (`G-ACT`) — still green, untouched.
- [x] `go test -count=1 ./services/entail/...` — green (on-box tests skip, no env set).
- [x] `go test -tags gate -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/` — still 15
      entries, unmoved by this change (`NewClient`'s signature change doesn't touch the ledger's set).
- [x] `gofmt -l services/entail/ gates/entail-respawn-reverify/` — clean.
- [x] `go vet -tags gate ./...` — clean.

## HOLES

- Mutants for `G-ERR` are OWED by the accepting reviewer (`CONTRACT.md` §5 — the fix didn't exist until this
  pass), not written here per the standing rule (`gates/` is reviewer-only, `docs/03` §2).
- `CONTRACT.md` §5.4 names a deliberate, already-recorded gap: the two arms only vary the `bin` artifact's
  digest, not `ortLib`/`model`/`tokenizer`. The fix in `spawnLocked` re-verifies ALL FOUR artifacts (same
  loop, same treatment) — so the fix's actual reach is wider than the two arms exercise. Worth a third arm at
  acceptance if the reviewer wants that measured directly rather than inferred from reading the loop.
- `24TRIP-P25`'s BUILDER-lane half (A05 Python-zoning: `docs/design/export-nli-onnx.py`) is untouched — out
  of this unit's scope (`CONTRACT.md` §6), a separate row.
- Did not re-run the full `just tripwire`/`just gates` sweep this pass (scoped runs only, per the standing
  rule against unscoped `./gates/...` — it also runs `gates/D0`'s own temp-commit tests). The touched surface
  (`services/entail`, one gate directory, the antipattern ledger check) was verified directly instead.
