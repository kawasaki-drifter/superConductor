# REPORT-CODE-b40 — `Q-CODE-EVAL`: all four `gates/code-eval` gates green

**Tree:** `surface/code`. **Phase:** builder, round 40. **Starting point:** `9d8fcb5b8` (REVIEW-CODE-r41,
`gates/code-eval/` CONTRACT + four gates RED) at `HEAD`. Working tree clean on all product/gate paths
before this round's edits (`tmp-*.log` reviewer scratch files and the `ops/conductor/DIGEST-*` pair were
the only dirty paths, none touched here).

## What I built

Per `TODO-CODE-EVAL.md`'s builder bullets and `gates/code-eval/CONTRACT.md` §0/§1, exactly what the four
RED gates named:

1. **The `codeeval`-tagged override lever** — `cmd/scd/codeeval_models.go` (`//go:build codeeval`) and
   `cmd/scd/codeeval_models_stub.go` (`//go:build !codeeval`). Registers `GET
   /v1/code/_codeeval_models`, computed purely from `inference.LoadManifest(os.Getenv("SC_LOADOUT"))`
   (file read + JSON parse, no store/engine/attestation) with `SC_CODEEVAL_MODEL` overlaid onto the
   `code` capability's resolved tag alone, iff both the tag resolves and the env var is non-empty. The
   literal env var name and the route exist in no file compiled under any other tag combination.
   `cmd/scd/main.go` gained one hook line (`registerCodeEvalRoutes(mux, s)`) alongside the existing
   `/v1/code/*` route block — the stub's implementation is a no-op, so every other build is unchanged.
2. **`CODE_GATE_EVALSTRESS`** — a new marker in `cmd/scd/code_gate.go`'s scripted-model vocabulary
   (`codeScriptedModel.Turn`), named by CONTRACT.md §4 as a builder dependency. Its turn repeats the
   identical `read` call on `a.py` regardless of transcript length, so `services/agent.Loop.Run` exhausts
   `codeMaxSteps` (8) without a `Final` — firing both of `TODO-CODE-EVAL.md` item 5's loop triggers on
   one shape (the step-cap half, and the "same tool call 3+ times" half, since every one of the 8 calls
   is identical).
3. **`eval/code_bakeoff.py`** — the driver `eval/registry.json`'s `code-bakeoff-v1` entry already named
   (authored by the reviewer at r41; absent until now). All three frozen entry points (§1): `--selfcheck`
   (copy/run/overlay/run exactly as specified, capturing the task's own `check.py` stdout/stderr so only
   `SELFCHECK …` lines ever reach this driver's stdout), `--prep-workspace` (the bare copy step), and the
   attach-mode run (workspace → task → consume SSE → apply the terminal `change_set` if one exists →
   `check.py` → close → one JSONL row per §2). Two implementation choices not frozen by CONTRACT.md §5,
   made and documented in the file itself:
   - `schema_valid_tool_calls` := `tool_calls` — every `tool` SSE event this driver observes already
     passed the registry's dispatch (a malformed call aborts the whole loop instead of emitting a `tool`
     event, `services/agent/loop.go`), so the two are equal under this driver's own observation; the
     dedicated malformed-tool-call shape is CONTRACT.md's own named HOLE, not fabricated here.
   - `peak_rss_bytes`/`sample_interval_s` sample the `scd` process found listening on `--base`'s port
     (`lsof -ti tcp:<port> -sTCP:LISTEN`, then `ps -o rss=`), polled every 50ms for the span of the task's
     SSE stream — CONTRACT.md §5 explicitly leaves this unspecified ("the operator's-hand run script...
     only that the attach shape above is what both the gate and the real run share"). A fallback to this
     driver's own `resource.getrusage(RUSAGE_SELF).ru_maxrss` only fires if `lsof`/`ps` both come back
     empty, so the row's `>0` invariant never depends on an environment where neither tool is present —
     named in a code comment, not silently assumed.
   - "same tool name + same JSON arguments" (item 5's first loop trigger) is read off `(tool, path)` —
     the only two fields `codeagent.ToolEvent` actually carries on the wire — since the wire has no raw-args
     field to compare; recorded as the proxy it is, not invented around.

## Verified this round

```
CGO_ENABLED=1 go build ./cmd/scd/...                                       clean, untagged
CGO_ENABLED=1 go build -tags codeeval -o /tmp/scd-codeeval ./cmd/scd        clean
CGO_ENABLED=1 go build -tags gate -o /tmp/scd-gate ./cmd/scd               clean
CGO_ENABLED=1 go build ./...                                               clean
python3 eval/code_bakeoff.py --selfcheck                                  8/8 fixture=fail reference=pass
CGO_ENABLED=1 go test -tags gate -v ./gates/code-eval/...                  9/9 PASS (was 8 RED + 1 PASS at r41)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...                 ok (code_gate.go's shared fixture, unaffected by the new marker)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L5.8/...  both ok
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        ok
sh scripts/citations.sh --check                                           violations=0 (cited=426, resolving=421)
sh scripts/lineage.sh --check                                             violations=0 (files=454, json-bindings=9)
just tripwire                                                              deterministic subset GREEN
```

`xcodebuild` not re-run: no bundle layout, entitlements, signing, embedded payload, or Swift target
changed this round — every edit is `cmd/scd/*.go` (two new files, two one-hunk edits to shared files) and
one new Python file under `eval/`.

Mutants are explicitly not mine to write (`docs/03` §3: gates are reviewer-authored and
reviewer-accepted; this unit's own `REVIEW-CODE-r41.md` already named the mutant pass as deferred to
acceptance, after the implementation exists — which it now does).

## HOLES (carried from r41, none resolved here, none newly found)

- `schema_valid_tool_calls`'s own gate coverage is bound-only (CONTRACT.md §2/§5) — a dedicated
  malformed-tool-call scripted shape remains unbuilt. Named again above rather than silently assumed
  solved by this round's `:= tool_calls` choice.
- How a real (non-gate) run boots/tears down three `codeeval`-tagged `scd` processes in sequence stays
  unfrozen — the operator's hand runs it once per `TODO-CODE-EVAL.md`, not this lane.
- The RSS-sampling mechanism (`lsof`+`ps` against the resolved listener port) is a builder judgment call,
  not a CONTRACT-frozen shape (§5 says so explicitly) — if a future amendment wants a different sampling
  source (e.g. a dedicated `/v1/code/_codeeval_models`-adjacent pid field), that is a CONTRACT amendment,
  not a silent driver rewrite.
- The summary-table format at the end of a real (non-`--selfcheck`, non-gate) run is still unbuilt — not
  wire, not graded by any gate, `TODO-CODE-EVAL.md`'s own builder bullet names it but no gate forces it
  this round. Flagging it so it isn't mistaken for done.

## What I think CONTRACT.md got right (not a complaint, stated for the record)

G-CEVAL-c's `writeGateLocalTask` already drops an `a.py` into the workspace before either scripted shape
runs, which is exactly what `CODE_GATE_EVALSTRESS`'s repeated `read` call needed to succeed every time
(outcome `"ok"`, same path) rather than erroring on a missing file after the first call — no CONTRACT
amendment needed to land the marker.
