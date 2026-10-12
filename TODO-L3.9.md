# TODO-L3.9 — builder plan, round 16 (`24CODE-P10` — `G-CODEm`/`G-CODEo`)

`REVIEW-CODE-r17.md` (`62e3b4db9`) accepted `G-CODEn`'s mutant pass and gated `24CODE-P10`
(`G-CODEm`, `G-CODEo`) RED against the real handler, discharging `H-code-j`. This round greened
both. Full writeup: `REPORT-CODE-b16.md`.

## Done this round

1. **`services/codeagent/workspace.go`/`mirror.go` — closed refusal sentinels (`G-CODEm`, C1)**
   (`d8f29df50`): `NewWorkspace` wraps its two non-cap refusals with `ErrAppliancePath`/
   `ErrNotADirectory`; `NewMirror` wraps its cap refusal with `ErrOverCap`. All three via `%w`, so
   `errors.Is` sees through `openWorkspace`'s own wrap chain.
2. **`cmd/scd/code.go` — `POST /v1/code/workspace`'s `422` answers `{error, refusal}`** (`d8f29df50`):
   `writeCodeWorkspaceRefusal` maps the three sentinels to the closed code docs/07 rev 4 names.
3. **`applianceForbiddenPaths` takes the store root and app root as explicit arguments** (`d8f29df50`,
   `7d9ad848a`): `storeRoot` via the existing cached `applianceStoreRoot()` (prod: already resolved
   for the Ollama store; gate: resolved the same way, non-fatal if it errors). `appRoot` via the new
   `applianceAppRoot(runDir)` — walks the executable's ancestors for a `.app`-suffixed directory;
   absent one, falls back to the directory holding the executable, UNLESS that directory is the run
   dir itself (this harness's own `scripts/run.sh` builds the fixture binary to `.run.bin.scd` then
   moves it under `<runDir>/scd`), in which case it steps one level further out — the run dir is
   already its own separate forbidden entry, so collapsing app-root onto it would forbid nothing new.
4. **`cmd/scd/code.go` — `streamTask` stamps the terminal result's real session id** (`d8f29df50`,
   `G-CODEo`, C12, D-3): captures `sessionID` under the same lock as the `session` pointer at the top
   of the call, uses it in place of the hardcoded `Session: ""`.

## Measured

```
CGO_ENABLED=1 go build ./...                                                        clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...   clean
gofmt -l cmd/scd/code.go cmd/scd/code_prod.go cmd/scd/code_gate.go
  services/codeagent/workspace.go services/codeagent/mirror.go                       clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  24/24 subtests PASS, including GCODEm (model-store root, app root, accept control) and GCODEo
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... ./gates/L3.9/...   ok, ok
sh scripts/citations.sh --check                                                      violations=0
sh scripts/lineage.sh --check                                                        violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                   ok
just tripwire (foreground, to completion)                                            deterministic subset GREEN
```

## Not mine to do this round

- **The acceptance mutant pass for `G-CODEm`/`G-CODEo`.** Reviewer instrument for green gates.
- **`24CODE-P3` items (3)–(6)** — boot-sweep/zeroize reach for the mirror root (C2), real `refs[]`/
  `check_id` values (C8). Still fully ungated, reviewer-first, unaffected by this round.
- **`24CODE-P4`'s `H-code-f` residual and `24CODE-P7`'s unrouted fork** — unchanged, carried.
- **`TODO-L5.8.md`'s SwiftUI follow-ons** — `REPORT-CODE-b14.md`'s HOLE about `Session: ""` is now
  moot server-side (the field is populated correctly), but `CodeModel` was written not to depend on
  it either way — nothing to change there unless a future SwiftUI round wants to read it directly.

## HOLES

- **`applianceAppRoot`'s "step past the run dir" rule is a heuristic, not an identity check** — it
  compares `filepath.Clean(dir) == filepath.Clean(runDir)` as plain strings, not `withinByIdentity`'s
  device+inode comparison. In the shipped composition (`code_prod.go`) and this gate harness, both
  paths are constructed as absolutes from the same flag/env values, so they always compare equal
  when they should; a caller that passes a symlinked or differently-spelled `-run-dir` would simply
  fall through to the ordinary "directory holding the executable" answer rather than matching this
  special case — never wrong, just a missed convenience in an edge case no test reaches today.
- **`applianceStoreRoot()`'s error in `code_gate.go` is logged and the store root is omitted from the
  forbidden set, non-fatal** — matches this round's measured need (the gate harness never hits this
  path on a normal box) but means a `$HOME`-less CI box would silently ship a gate build whose
  forbidden set has no store-root entry. Not observed failing on this box; named rather than assumed
  safe everywhere.
- **Carried, unchanged (`gates/code/CONTRACT.md` "What G-CODEm/G-CODEo cannot see"):** the `.app`-
  ancestor leg of the app-root rule has no lever inside a `just run` boot — only the fallback leg is
  exercised by any gate today.

## Verification commands

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...
gofmt -l cmd/scd/code.go cmd/scd/code_prod.go cmd/scd/code_gate.go services/codeagent/workspace.go services/codeagent/mirror.go
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
