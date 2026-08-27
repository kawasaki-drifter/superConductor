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

### The bundle build is NOT covered by the checks above

`citations.sh` and `TestG09` do not touch Xcode, and `go build ./...` does not build the `.app`.
**Any change touching bundle layout, entitlements, signing, embedded payload, or the Swift targets
must be verified with a real build before it is called done:**

```bash
xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release 2>&1 | tail -2
```

It must print `** BUILD SUCCEEDED **`. Read the tail — a CodeSign failure appears as `(2 failures)`
with `** BUILD FAILED **`, and the useful line is often hundreds of lines up:

```bash
xcodebuild ... 2>&1 | grep -B4 -A8 "error\|failed" | tail -30
```

MEASURED 2026-08-25: `main` sat un-buildable across several commits because
`self-knowledge.db` was placed in `Contents/MacOS`. That directory is a CODE directory — codesign
requires every file in it to be signable as code — so the outer CodeSign step failed the whole
bundle with *"code object is not signed at all"*. Citations were 0, G0.9 was green, and the Go tests
passed the entire time. **Non-code payload belongs in `Contents/Resources`**, which CodeSign seals
into `CodeResources` by digest: still tamper-evident, without pretending to be a Mach-O.

### A COMMIT IS NOT A DEPLOYMENT

`xcodebuild` succeeding is not the same as the change being installed. Twice on 2026-08-27 the
operator tested against a `/Applications` bundle older than the fix and got a result that measured
nothing: once a `-1017` parse error from a stale daemon, once a `24GROUND-P33` answer from an `scd`
built two minutes before the commit that changed it.

**If a change alters runtime behaviour the operator will look at, install it before reporting:**

```bash
pkill -x superConductor 2>/dev/null; pkill -x superConductorRecovery 2>/dev/null
launchctl bootout gui/$(id -u)/com.superconductor.superd 2>/dev/null
launchctl bootout gui/$(id -u)/com.superconductor.recovery 2>/dev/null
sleep 3
rm -rf /Applications/superConductor.app
cp -R "$(find ~/Library/Developer/Xcode/DerivedData -name superConductor.app -path '*/Release/*' | head -1)" /Applications/
ditto -c -k --keepParent /Applications/superConductor.app /tmp/sc.zip
xcrun notarytool submit /tmp/sc.zip --team-id 2Y3P7V649D --keychain-profile superconductor --wait
xcrun stapler staple /Applications/superConductor.app
```

Then confirm what is actually running before quoting any end-to-end result:

```bash
stat -f "installed: %Sm" /Applications/superConductor.app/Contents/MacOS/scd.app/Contents/MacOS/scd
```

If that timestamp predates the commit under test, the measurement is void — say so rather than
reporting it.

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
