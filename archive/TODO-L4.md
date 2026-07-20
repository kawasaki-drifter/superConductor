# TODO-L4 — Plugin / Pack tier (`services/plugin`)

Gated by REVIEW-L4.md. Contract: gates/L4/CONTRACT.md. Home: `services/plugin` (pkg `plugin`),
confirmed buildable — .golangci.yml depguard only constrains `core/**`, gates/ lint-excluded.

## Gap analysis vs GATES.md / CONTRACT.md

Package absent (correct RED start). Need to build to the frozen signatures:

- `DataScope` string + consts `CorpusRead`, `RecordRead`, `RecordAppend`. **NO `CorpusWrite`** (G-L4.2c).
- `Manifest` — unexported fields; `NewManifest(pack, caps, scopes) *Manifest`; `AddTool(agent.Tool) *Manifest`
  (agent.Tool ONLY, never a string — G-L4.1b); `Pack() string`; `Tools() []agent.Tool` (derived).
- `Load(m *Manifest, r *agent.ToolRegistry) (*Grant, error)` — validate-then-register, all-or-nothing:
  - refuse zero-tool pack (G-L4.1c)
  - refuse capability outside router's closed six (G-L4.2b)
  - atomic: check ALL tool names for collision BEFORE registering any (G-L4.1d — bravo must not leak)
  - success → every tool invokable through r; Names() from handler map (G-L4.1a)
- `Grant` — unexported sets; `Pack()`, `Allows(router.Capability) bool`, `MayTouch(DataScope) bool`.
  Fails CLOSED: declared→true, everything else→false; empty-declaration grants nothing (G-L4.2a).

## Build order (prioritised)

1. [ ] `DataScope` + consts (unblocks l42 compile: package-level var + fixture)
2. [ ] `Manifest` + `NewManifest`/`AddTool`/`Pack`/`Tools`
3. [ ] `Grant` + `Pack`/`Allows`/`MayTouch`
4. [ ] `Load` (validate-then-register, atomic)
5. [ ] Run `go test -tags gate ./gates/L4/...` → green
6. [ ] Confirm compile-negative fixtures fail for the RIGHT reason (agent.Tool / CorpusWrite)
7. [ ] REPORT-L4.md + /v1/status exercised check

## HOLES

- Six real capabilities are the closed router set: reason, code, embed, rerank, guard, asr.
- Load's stated refusals (CONTRACT) are: empty pack, off-vocab capability, name collision. Considering
  a defensive scope-vocab check (reject `DataScope("corpus:write")` cast) — strengthens L2.2 fail-closed
  beyond the literal enumeration. DECIDE + record in report if kept.
- H2/H3 (runtime enforcement consumer, LIVE) are deferred per contract — not this unit.
