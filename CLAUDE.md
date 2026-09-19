# CLAUDE.md — context for Claude Code sessions in this repo

## Identity

Go module `superconductor`, Go 1.26.4. Mixed-cgo repo (product needs CGO_ENABLED=1 on darwin for
the SE/keychain path). The entail runner (`cmd/scd-entail`) explicitly does NOT use CGO — it loads
the ONNX Runtime dylib at runtime via `purego` (dlopen). Build all other packages with
`CGO_ENABLED=1`; build `cmd/scd-entail` with plain `go build`.

Repo root: `/Users/dave/code/ai-root/superConductor`. Default shell: zsh.

## Standing rulings — operator-decided, binding on every session

**Full-lineage model rule (2026-09-19, docs/00 §3 + §6):** NO Chinese-origin model anywhere in the
lineage — backbone OR distillation teacher — of any rostered model (any capability, `compute`
included), any trust-path component (generator, entailer, reranker, embedder), or any
teacher/voter/judge/labelling role in eval tooling. Excluded families include qwen, deepseek, glm,
kimi, minicpm, internlm, baichuan, yi, bge, gte. An older docs/00 sentence recovered PRC-origin
models via trust tiers — it is DELETED; tiers govern what a rostered model may touch, they do not
admit excluded lineage. Hostile-model FIXTURES in `gates/` and frozen `ops/*-evidence/` are exempt:
they are the rule being tested, not broken. Do not `ollama pull` excluded weights onto this box and
do not default any script or probe to them. The census is `sh scripts/lineage.sh --check`
(violations=0; add `--live` to also judge the local ollama registry). If a task seems to need an
excluded model, that is an operator question, not a builder decision — stop and surface it.

**Build autonomy delegated (2026-09-19, docs/00 §6):** the build runs unattended via `conduct.sh`
(runbook: `ops/CONDUCTOR-RUNBOOK.md`). If you are running under it (`CONDUCTOR=1`), the addendum
appended to your prompt governs decisions: file D-items, never rule on your own, reserved set parks
to the operator. Every closure or acceptance made under it is labelled `delegated`. The constitution
docs (00/02/03/04) are operator-pen only; hooks enforce this and the other rails.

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
sh scripts/lineage.sh --check         # must print violations=0 (model-lineage census, docs/00 §3)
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

**`pkill -x superConductor` before `launchctl bootout` is FORBIDDEN — it is the confirmed cause of
15 corpus-losing restarts (24RETR-P5, CLOSED).** Never chain them; never shorten the wait below with
a fixed `sleep`.

**Why, mechanistically, not just correlationally.** `superd` supervises `scd` as its child
(`superConductor/Anchors.swift`); `launchctl bootout` INITIATES `scd`'s graceful shutdown
(`cmd/scd/main.go`'s `SIGTERM` handler → seal → exit) but does **not block until the process has
actually exited** — it can return control to the shell while `scd` is still mid-seal (measured:
5–15s to fully exit and reseal `store.db`/`store.db.mission`). Separately, `Anchors.register()` —
called on EVERY launch of `superConductor.app` — unconditionally calls `restartSuperd()`, which runs
`launchctl kickstart -k gui/<uid>/com.superconductor.superd`: `kickstart -k` **terminates the
target process if one is already running**, then starts a fresh one, so relaunching the app always
forces a new `scd` to spawn against the SAME store path. **The failure is a race, not a wrong
command**: the old recipe's fixed `sleep 3` is shorter than the measured 5–15s seal time, so
`rm -rf`+relaunch could fire while the OLD `scd` was still holding the RAM-backed mission scratch
mounted and still writing `store.db` — a second `scd`, spawned by the relaunch's own
`register()`/`kickstart -k`, then opens against the same store path while the first is still live,
producing exactly the "orphaned mission scratch device… crashed predecessor" signature and, in one
case, a `store.db`/`store.db.mission` generation mismatch. `pkill -x superConductor` itself does
nothing to `scd` (they are independently supervised, not parent/child) — it is inert cruft, not
actively harmful — but it encouraged treating the sequence as "kill everything, then wait a fixed
guess," which is the part that actually races. **The fix is not a different stop command; it is
waiting for CONFIRMED exit instead of a fixed sleep.** Verified clean four separate times this way
(`eval/baselines/README.md`'s Step 4/5).

**If a change alters runtime behaviour the operator will look at, install it before reporting:**

```bash
launchctl bootout gui/$(id -u)/com.superconductor.superd 2>/dev/null
launchctl bootout gui/$(id -u)/com.superconductor.recovery 2>/dev/null
# Wait for CONFIRMED exit — NOT a fixed sleep. bootout returns once the stop is initiated, not once
# scd has actually finished sealing (measured 5-15s); relaunching before it fully exits races a
# second scd against the same store path (24RETR-P5).
while pgrep -f 'scd\.app/Contents/MacOS/scd' > /dev/null; do sleep 1; done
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
