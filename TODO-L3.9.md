# TODO-L3.9 — builder plan, round 2 (agent half: C4, C5, C6, C8, C13)

Jail half (C1, C2, C3, C7) is accepted (`REVIEW-CODE-r2.md`). `REVIEW-CODE-r3.md` froze the agent half's
CONTRACT (`gates/L3.9/CONTRACT.md` §C4–C6/§C8/§C13) plus a new unit `gates/code` (C9–C12, the verb wiring)
and amended `gates/L2.1/CONTRACT.md` for the `code` Kind. This round greens all of it.

## Plan, in order

1. **C8 first (smallest, no dependents inside the package but `api/envelope` needs it)** — add
   `envelope.Code` to the core's closed `Kind` set (`api/envelope/envelope.go`: const + `known()`), then
   `services/codeagent`'s own C8 surface: `Ref`, `CheckSummary`/`NewCheckSummary` (hardcoded `"computed"`),
   `ChangeSetView`, `Result`, `NewEnvelope` (hardcodes `envelope.Code`/`envelope.Inferred`, never reads a
   class off `Result`).
2. **C6 (ChangeSet/Apply/Revert)** — needed by C4's `edit` handler (`cs.Note`) and by C13's `Session`.
   `FileOp`/consts (shared with `EditOp`), `ChangeSet`/`NewChangeSet`/`Note`/`ChangeFile`/`Files`,
   `ApplyRefusal`/`ApplyRecord`, `Apply`, `Revert`. Per-file digest check BEFORE any write; atomic write
   (temp + rename); apply has no tool — enforced by construction (no `ToolHandler` closure ever holds a
   `*ChangeSet`'s `Apply`/`Revert`, only `Note`).
3. **C4 (tools + registry)** — `ToolEvent`, `EditOp`, `RegisterTools` building the closed
   `{list,read,search,edit,run_check}` set over `agent.ToolRegistry`. `read`/`search`/`run_check` stdout go
   through `guard.Spotlight` (C5 — no new constructor, just reuse). `edit` writes via `Mirror.WriteFile`/
   `Remove` then `cs.Note`, in that order. `run_check` calls `codeagent.RunCheck` (C7, existing) and
   spotlights `Result.Stdout`.
4. **C13 (Session/Sessions)** — `Turn`, `Session`, `Sessions`/`NewSessions`/`Open`/`Close`,
   `AppendTurn`/`Turns`. `Open` builds Mirror+ChangeSet, keyed one-per-root by file identity (reuse
   `withinByIdentity`/`confine`'s underlying `os.SameFile` comparison, not string equality).
5. **Verify `gates/L3.9`** deterministic (`-tags gate`) and LIVE (`-tags 'gate livegate'`) both green.
6. **`gates/code` — the verb wiring** (C9–C12), mirroring `cmd/scd/compute.go` /
   `compute_gate.go`/`compute_prod.go`'s split:
   - `cmd/scd/code.go` — route handlers: `POST /v1/code/workspace`, `POST /v1/code/task` (SSE:
     `stage`/`tool` events, exactly one terminal `result`/`error`, never `token`), `POST /v1/code/close`.
     Record-then-serve ordering for the terminal envelope (`24REC-P4` shape, reuse `recordEnvelope`).
   - `cmd/scd/code_gate.go` — the fixture `agent.Model` driving the frozen 3-turn script (edit a.py →
     run_check python.run → Final "CODE_GATE_DONE"), `//go:build gate`.
   - `cmd/scd/code_prod.go` — production wiring (real router-backed `agent.Model`), `//go:build !gate`.
   - `/v1/status` capability `code`: never-fired → exercised only after a `Finished:true` terminal.
   - Wire into `main.go`'s `s.wireVerbs()` (or the equivalent `verbs_prod.go`/`verbs_gate.go` split) —
     smallest possible hunk.
7. **Verify `gates/code`** (`//go:build gate && livegate`, real-binary `just run` harness) green.

## Status at end of round 3 (`REPORT-CODE-b3.md`)

Items 1–7 above are all built and green, including the real `gates/code` LIVE harness (first run
against a real committed binary — all six `GCODEa`–`GCODEg` pass) and the `24CODE-P1` regression fix
(`services/codeagent/mirror.go`'s `treeSize`/`copyTree` now skip a symlink entry rather than
dereferencing it — `G-L39-C2f`/`G-L39-C2g` green). Nothing left in this unit is builder-side work:
the acceptance mutant pass for C4/C5/C6/C8/C13 and for C2f/C2g is the reviewer's, per
`REVIEW-CODE-r4.md`'s own next-round order.

## HOLES carried from REVIEW-CODE-r3.md (not mine to resolve)

- C2's boot-sweep/zeroize reach — still `cmd/scd` wiring, may land here if obviously mine when reached.
- H-code-b — G-CODEc's fault-injection half (record append made to fail ⇒ nothing served) has no
  committed mechanism; the CONTRACT says the ordering half (append, check err, THEN serve) is always
  gateable without it — build the ordering, leave the fault-injection half as a hole unless a natural
  seam appears.
- H-code-c — `apply`'s own capability/state on `/v1/status` — not reachable from this round's one task
  call; `/v1/code/apply`'s handler is a later round's.
- C6's `ApplyRecord.before` map is unexported — no gate inspects it directly (recorded, not actionable
  from the builder side).

## Verification commands

```
CGO_ENABLED=1 go build ./...
gofmt -l services/codeagent/*.go cmd/scd/code*.go api/envelope/*.go
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/L3.9/...
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.1/...
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/code/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
