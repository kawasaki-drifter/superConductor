# CLAUDE.md — context for Claude Code sessions in this repo

## Identity

Go module `superconductor`, Go 1.26.4. Mixed-cgo repo (product needs CGO_ENABLED=1 on darwin for
the SE/keychain path). The entail runner (`cmd/scd-entail`) explicitly does NOT use CGO — it loads
the ONNX Runtime dylib at runtime via `purego` (dlopen). Build all other packages with
`CGO_ENABLED=1`; build `cmd/scd-entail` with plain `go build`.

Repo root: `/Users/dave/code/ai-root/superConductor`. Default shell: zsh.

## Build commands

```
CGO_ENABLED=1 go build ./...          # full build check
CGO_ENABLED=1 go build ./cmd/scd/     # just scd
go build ./cmd/scd-entail/            # entail runner (no CGO)
just gates                            # run the gate suite (slow — skip unless validating)
just tripwire                         # deterministic subset only (fast — always run)
```

## Integrity checks — run after EVERY commit

```bash
sh scripts/citations.sh --check       # must print violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # must pass
```

After editing OPEN-FINDINGS.md:
```bash
cp OPEN-FINDINGS.md /tmp/bak
sh scripts/citations.sh --check       # violations=0
# diff line count unchanged: wc -l < /tmp/bak vs wc -l < OPEN-FINDINGS.md
```

## Methodology constraints (non-negotiable)

- **NEVER write to `gates/`** — the reviewer (Dave) owns that directory entirely
- **NEVER edit `docs/00-PRODUCT.md`, `docs/01-ARCHITECTURE.md`, or `docs/02-DELIVERABLES.md`**
- **NEVER use `git checkout` or `git reset --hard`** on files that may be needed — back up to /tmp first
- **No `timeout` command** — not available on macOS
- Go files use TABS for indentation
- `edit_block` (DC) hangs on this Mac — use python3 heredocs or DC write_file for file edits
- Commit discipline: every commit must leave citations.sh at violations=0 and G0.9 green

## Architecture snapshot (2026-08-22, HEAD 9b4b5ea14)

`scd` is the Go daemon serving the `/v1` API. Key files:
- `cmd/scd/main.go` — flags, boot sequence, `s.wireVerbs()` call at line 859
- `cmd/scd/verbs_prod.go` — production verb wiring (reads `SC_LOADOUT`, builds verbEngine)
- `services/entail/` — NLI entailment specialist: `client.go` (process manager), `activate.go`
  (calls `grounding.UseEntailer`)
- `api/grounding/support.go` — `UseEntailer()`, `ChunkBacksClaim()`, lexical fallback default
- `cmd/scd-entail/main.go` — the out-of-process NLI runner (purego onnxruntime, stdin/stdout JSON)
- `ingestion/export_nli_onnx.py` — exports `cross-encoder/nli-deberta-v3-small` to ONNX + tokenizer

## Current state

`/v1/ask` works and retrieves relevant chunks. The attribution turn correctly identifies which chunk
backs each claim. But `ChunkBacksClaim` uses a lexical veto (exact token overlap) so paraphrased
claims come back `class=ungrounded`. Wiring `entail.Activate()` swaps the lexical stub for the NLI
specialist, giving semantically grounded answers (`class=measured`).

The task queue is in TASKS.md.
