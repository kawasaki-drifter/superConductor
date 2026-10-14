# REPORT-CODE-b65 (surface/code) — build `D-19` (`24CODE-P48`, HIGH, `D-C10`)

**Tree:** `surface/code`. **Phase:** builder, round 65. **Starting point:** `62f10c06b` (REVIEWER r67:
gate `D-19`/`G-CODEaw`/`G-CODEax`, frozen nested `ops[]` schema + data-presence refusal, verified RED
against the real unfixed state).

## 1. Orientation

- `git symbolic-ref --short HEAD` → `surface/code`. Confirmed.
- `ops/conductor/DECISIONS-PENDING.md` `## OPEN` → empty.
- `git status --porcelain -- gates cmd services api core scripts superConductor` → clean before
  starting (untracked `ops/conductor/DIGEST-*.md` and `ops/conductor/STOP` are the wrapper's/hand's
  own files, not mine — left untouched, not staged, not committed).
- Read `REVIEW-CODE-r67.md`, `gates/code/CONTRACT.md`'s `### D-19` section, and `DECISIONS-LOG.md`'s
  `D-C10` entry in full before writing anything.

## 2. What I built

Per `D-C10`'s own two-part ruling, in `services/codeagent/tools.go`:

1. **Frozen nested `ops[]` item schema.** `toolSchema["edit"]`'s `items` is no longer the bare
   `{"type":"object"}` placeholder. It now carries `properties` for `op` (string, `enum:
   ["create","modify","delete"]`), `path` (string), `data` (string); `required:["op","path"]` at the
   item level (`data` deliberately excluded — JSON Schema cannot express "required only for
   create/modify"); and a `description` on the `items` object stating that half in prose, per the
   ruling's own words.
2. **All-or-nothing `data`-presence check.** Kept `EditOp.Data` as a plain `string` (changing it to
   `*string` would break the two existing callers in `gates/L3.9/g_l39_c4_tools_test.go` and
   `g_l39_c5_untrusted_test.go`, which construct `codeagent.EditOp{..., Data: "some string"}` directly
   — gates/ is reviewer-owned, so a change that forces an edit there is the wrong decomposition).
   Instead, `editHandler` now also unmarshals the raw args into a parallel
   `rawEditArgs{Ops []map[string]json.RawMessage}` and, in a validation pass BEFORE any mutation,
   checks each `create`/`modify` op's raw object for a `"data"` key. If absent, the whole call is
   refused with an error naming the op's path and the missing `"data"` key — nothing is written,
   nothing is noted in the `ChangeSet`. An explicitly present `"data":""` still passes the presence
   check and truncates as before (unchanged). `delete` and the unknown-op refusal are both untouched.

The CONTRACT's own text ("the handler probes the raw per-op JSON" is an explicitly sanctioned
decomposition, not pinned beyond the observable effect) covers this choice.

## 3. Gates' state

```
CGO_ENABLED=1 go build ./...                                             -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code/...            -> 13 PASS (11 pre-existing +
                                                                              G-CODEaw + G-CODEax), 0 FAIL
gofmt -l services/codeagent/tools.go                                     -> clean
CGO_ENABLED=1 go vet -tags gate ./gates/code/... ./services/codeagent/...-> clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...               -> ok (EditOp's two existing
                                                                              construction sites unaffected)
sh scripts/citations.sh --check                                          -> violations=0
sh scripts/lineage.sh --check                                            -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        -> ok
just tripwire (foreground, to completion)                                -> deterministic subset GREEN
```

`G-CODEaw`/`G-CODEax` both green, all five `G-CODEax` subtests pass (`modify_without_data_key`,
`create_without_data_key`, `explicit_empty_string_still_truncates`,
`all_or_nothing_across_ops_in_one_call`, `unknown_op_still_refused_data_irrelevant`). No rot: the 11
pre-existing `gates/code` subtests still pass unchanged.

## 4. HOLES

None new. `G-CODEaw`/`G-CODEax`'s own "cannot see" list (`REVIEW-CODE-r67.md` §8) is unaffected by this
build — a live model's actual compliance with the new description text, `run_check`'s own requiredness,
and a third op past the first two in one call all remain exactly as disclosed.

## 5. Per `D-C10`'s own order (§4 of its ruling)

"Reviewer gates and builder builds in ONE arc; the hand halts after it, re-sweeps, and starts run-2;
the prover falsifies it on its next pass while run-2 is in flight." That arc is now complete
(`62f10c06b` + this commit). `D-18` (`D-C8`, `24CODE-P41`, MED, `G-CODEar`/`G-CODEas`) is named to
follow AFTER this arc, not within it — not built this round. I did not touch it.

## 6. Next actionable work

- **The operator's hand:** the re-sweep and run-2, per `D-C10`'s own "one arc, then re-sweep and
  run-2" — not mine to start.
- **The reviewer (next round with a green build):** the acceptance mutant pass for
  `G-CODEaw`/`G-CODEax` (restore the placeholder `items`/drop item-level `required`; treat absent
  `data` as empty-string/apply the other ops in the same call — both named explicitly by the ruling).
- **The builder (after the re-sweep, per `D-C10`'s order):** `D-18` (`G-CODEar`/`G-CODEas`,
  `24CODE-P41`, MED) — a real-binary boot test needing `actMu` narrowed to the code-mirror half, a new
  `codeEngine.zeroizing` flag on the staging/compute halves, and a `zeroizeStagingPause` lever; gated
  but unbuilt (`REPORT-CODE-b64.md`, and the prior session that produced nothing).
- **The prover:** falsify `D-17` (`G-CODEat`/`au`/`av`) — still not run per `REVIEW-CODE-r65.md` §9's
  own note, unchanged this round.
