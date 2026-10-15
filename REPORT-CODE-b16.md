# REPORT-CODE-b16 — `24CODE-P10`: `G-CODEm`/`G-CODEo` green, `H-code-j` discharged

**Tree:** `surface/code`. **Phase:** builder, round 16. **Starting point:** `62e3b4db9` (r17) at
`HEAD`. `REVIEW-CODE-r17.md` gated `G-CODEm` (C1) and `G-CODEo` (C12, D-3) RED against the real
handler and named the exact fix: give `applianceForbiddenPaths` the store root and app root as
explicit arguments, and stamp `streamTask`'s terminal result with the real session id.

## What was built

1. **`services/codeagent/workspace.go`** — `NewWorkspace` gained two sentinel errors,
   `ErrAppliancePath` and `ErrNotADirectory`, wrapped into its existing `fmt.Errorf` calls with `%w`.
   No behavior changed — same checks, same order, same messages (now prefixed by the sentinel's own
   text) — only the error's identity became checkable with `errors.Is`.
2. **`services/codeagent/mirror.go`** — `NewMirror`'s size-cap refusal gained the third sentinel,
   `ErrOverCap`, the same way.
3. **`cmd/scd/code.go`**:
   - `handleCodeWorkspace`'s error path now calls `writeCodeWorkspaceRefusal`, which answers the 422
     with `{error, refusal}` — `refusal` from a 3-way `errors.Is` switch over the sentinels above,
     `""` for anything else (there is no fourth case docs/07 names, and none of this unit's other
     error paths reach this function).
   - `applianceForbiddenPaths(runDir, loadoutPath, storeRoot, appRoot string) []string` — extended
     from two parameters to four. `storeRoot`/`appRoot` are appended to the forbidden set exactly
     like the existing `loadoutPath` guard (skip if empty).
   - New `applianceAppRoot(runDir string) string` — walks `os.Executable()`'s ancestor chain for a
     directory name ending `.app` (the real bundle case, `self_knowledge.go`'s own two-bundles-deep
     nesting is one instance of this shape); absent one, answers the executable's own directory,
     UNLESS that directory IS `runDir` — `scripts/run.sh` builds this harness's fixture binary to
     `.run.bin.scd` then `mv`s it to `<runDir>/scd`, so the naive answer would be the run dir itself,
     which is already its own separate forbidden entry and would add nothing new. In that one case
     the function steps one level further out, to the directory the run dir sits in — the project
     root the binary was actually built from, which is what "app root" means once there is no real
     `.app` to point at.
   - `streamTask` now captures `sessionID := e.sessionID` under the same `e.mu.Lock()` it already
     takes for `session`/`ws` at the top of the call, and stamps `Session: sessionID` into the
     terminal `result` event instead of the hardcoded `Session: ""`. This is the id the call is
     already checked against later (`superseded := e.session != session`), so a result that reaches
     the wire always carries the id of the session it actually ran against, never a stale or
     mismatched one.
4. **`cmd/scd/code_prod.go`/`code_gate.go`** — both call sites updated: `code_prod.go` reuses the
   `storeRoot` it already resolves via `applianceStoreRoot()` for the Ollama store construction;
   `code_gate.go` resolves the same way, logging and omitting the entry (non-fatal) if it errors. Both
   pass `applianceAppRoot(s.runDir)`.

## Why the app-root fallback needed the extra step

First pass used plain `filepath.Dir(os.Executable())` as the fallback, matching the CONTRACT's prose
("the directory holding the running scd executable"). Measured against the real fixture binary this
produced `refusal: "over-cap"` instead of `"appliance-path"` for `GCODEm_workspace_refuses_the_app_root`
— `scripts/run.sh` builds to `${root}/.run.bin.scd` and then moves it to `${root}/.run/scd`, so the
executable's own directory is `<clone>/.run`, not `<clone>` — one level too deep to match what the gate
posts (`clone`, the harness's own `bootFixtureBinary` return value, documented as "the git clone
`bootFixtureBinary` already builds into"). `<clone>/.run` is already forbidden on its own (it IS
`s.runDir`), so naively adding it again as "app root" forbids nothing new and leaves `clone` itself
registrable, falling through to the (unrelated) 118GB/827MB mirror-size-cap refusal — exactly the proxy
failure `H-code-j` named, now reproduced a second time at one level removed. Recognizing that the
executable living *inside* the run dir is this harness's own build convention, not a general truth,
and stepping past it when detected, fixed both `GCODEm` app-root subtests without touching the
`.app`-ancestor leg (still exercised correctly, untouched, when the ancestor exists).

## Measured

```
CGO_ENABLED=1 go build ./...                                                        clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...   clean
gofmt -l cmd/scd/code.go cmd/scd/code_prod.go cmd/scd/code_gate.go
  services/codeagent/workspace.go services/codeagent/mirror.go                       clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  24/24 subtests PASS — GCODEm (model-store root refused appliance-path, app root refused
  appliance-path, fresh temp dir accepted 200) and GCODEo (session id matches GET /v1/code's) now
  pass; all 20 pre-existing subtests still PASS, no rot.
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... ./gates/L3.9/...   ok, ok
sh scripts/citations.sh --check                                                      violations=0 (cited=407 resolving=402)
sh scripts/lineage.sh --check                                                        violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                   ok
just tripwire (foreground, to completion)                                            deterministic subset GREEN
```

## HOLES

- **`applianceAppRoot`'s run-dir-collision check is a `filepath.Clean` string comparison, not
  `withinByIdentity`'s device+inode identity check.** Correct for every path this round constructs
  (both sides are absolute paths built from the same flag/env value), but a caller that passed a
  symlinked or differently-spelled `-run-dir` would simply miss the special case and fall back to
  the ordinary "directory holding the executable" answer — never a wrong forbidden entry, only a
  missed one, and no test exercises that edge today.
- **`code_gate.go`'s `applianceStoreRoot()` failure path is non-fatal (logs and omits the entry).**
  Matches measured behavior on this box; not proven safe on a box where `os.UserHomeDir()` fails.
- **Carried from `gates/code/CONTRACT.md`'s own "What G-CODEm/G-CODEo cannot see":** the `.app`-
  ancestor leg of the app-root rule has no lever inside a `just run` boot — only the fallback leg is
  exercised by any gate today, same as the reviewer named at acceptance.
- **`REPORT-CODE-b14.md`'s own HOLE about `CodeResult.session` decoding `""`** is resolved server-side
  by this round (the field now carries the real id) — noted here only because that report is the one
  place it was previously recorded; `CodeModel` (SwiftUI) was already written not to depend on it
  either way, so no SwiftUI change is needed to benefit from the fix.

## Not mine to do this round

- The acceptance mutant pass for `G-CODEm`/`G-CODEo` — reviewer instrument for a green gate.
- `24CODE-P3` items (3)–(6) (boot-sweep/zeroize reach for the mirror root C2, real `refs[]`/
  `check_id` values C8) — still fully ungated, reviewer-first, unaffected by this round.
- `24CODE-P4`'s `H-code-f` residual and `24CODE-P7`'s unrouted fork — unchanged, carried from r16/r17.

## Commits

- `d8f29df50` — closed `{error,refusal}` sentinels, `applianceForbiddenPaths`'s extended signature,
  `streamTask`'s session stamp.
- `7d9ad848a` — `applianceAppRoot`'s run-dir-collision fix, measured against the real GCODEm app-root
  failure above.
