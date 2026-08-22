# TASKS.md

## ACTIVE — Wire UseEntailer for semantically grounded answers

**Goal:** `/v1/ask` returns `class=measured` (not `class=ungrounded`) when the answer is supported
by the provisioned corpus. The lexical veto (exact token overlap) currently rejects paraphrased
claims; the NLI specialist (`cross-encoder/nli-deberta-v3-small`) correctly handles paraphrase.

**The gap:** `entail.Activate()` is never called. `grounding.defaultVeto` stays as the lexical stub.

### Step 1 — Provision the ONNX artifacts (one-time setup)

All four artifacts must exist at stable, absolute paths before scd starts.

**1a. Install ONNX Runtime:**
```bash
brew install onnxruntime
```
Homebrew installs onnxruntime 1.29.0. BOTH `/opt/homebrew/lib/libonnxruntime.dylib` AND
`/opt/homebrew/lib/libonnxruntime.1.29.0.dylib` are SYMLINKS into the Cellar, and neither can be pinned:
`entail.sha256NoFollow` opens via `artefact.OpenRegularNoFollow` (O_NOFOLLOW), so hashing a symlink fails
with ELOOP and activation always falls back to lexical. COPY the real file next to the other artifacts:

```bash
cp /opt/homebrew/Cellar/onnxruntime/1.29.0_2/lib/libonnxruntime.1.29.0.dylib \
   /opt/homebrew/var/sc-entail/libonnxruntime.1.29.0.dylib
```

Copy rather than pin the Cellar path directly: the Cellar path embeds the version AND the brew revision
(`1.29.0_2`), so a `brew upgrade` moves it and the appliance silently drops to the lexical veto. The copy is
operator-owned and brew never touches it. NOTE it is not fully hermetic — `otool -L` shows the dylib still
resolves `libonnx`, `protobuf`, `re2` and `abseil` from `/opt/homebrew/opt/...` at load time; pinning the
whole dependency closure belongs with the signed-loadout work, not here.

**1b. Install Python deps for export:**
```bash
# Prefer an isolated venv over --break-system-packages (this is a one-shot export tool):
uv venv --python 3.12 /tmp/nli-venv
uv pip install --python /tmp/nli-venv/bin/python transformers torch onnxruntime onnx sentencepiece protobuf
# then run the export with /tmp/nli-venv/bin/python (step 1c)
```

**1c. Export the NLI model:**
```bash
mkdir -p /opt/homebrew/var/sc-entail
/tmp/nli-venv/bin/python ingestion/export_nli_onnx.py   # prints MATCHES CALIBRATION on success
# This writes to /tmp/veto-poc/nli-onnx/ — copy the results:
cp /tmp/veto-poc/nli-onnx/nli.onnx /opt/homebrew/var/sc-entail/nli.onnx
cp /tmp/veto-poc/nli-onnx/tokenizer.json /opt/homebrew/var/sc-entail/tokenizer.json
```
If the export script has a hardcoded OUT path, adjust accordingly.

**1d. Build scd-entail:**
```bash
go build -o /opt/homebrew/var/sc-entail/scd-entail ./cmd/scd-entail/
```

**1e. Compute SHA256s** of all four artifacts (for the Pinned structs):
```bash
shasum -a 256 /opt/homebrew/var/sc-entail/scd-entail \
              /opt/homebrew/var/sc-entail/libonnxruntime.1.29.0.dylib \
              /opt/homebrew/var/sc-entail/nli.onnx \
              /opt/homebrew/var/sc-entail/tokenizer.json
# (macOS has no sha256sum.) All four MUST be regular files — a symlink fails the O_NOFOLLOW open.
# Provisioned 2026-08-22 on this box:
#   343ac77be50c13f7db6ec8c32429cf5466c2ec7ab62460846e53db609762025c  scd-entail
#   70568a2fdf7be410976244cc113276d0345c5e04835154fc7e447be5ecacc46b  libonnxruntime.1.29.0.dylib
#   24810b03d645fe7d38b235c4c199105356df5bcbb136fdb3a0e1dfe6c17e989f  nli.onnx
#   298cfc3cfab3feef390df1f1a23f04cf27d12138d94535f1b57fbda3de22f569  tokenizer.json
```

### Step 2 — Wire entail.Activate() in cmd/scd/main.go

Add this block in `main.go` **immediately after `s.wireVerbs()` (line 859)**:

```go
// OPEN-FINDINGS UseEntailer (Phase 4): if the entail artifacts are provisioned, swap the lexical
// veto stub for the NLI specialist. Fail-open: if activation fails, log and continue with the
// lexical fallback — the veto is conservative so degrading to lexical is safe.
if binPath := os.Getenv("SC_ENTAIL_BIN"); binPath != "" {
    // Compute SHA256 of each artifact at boot: this binds the Pinned hash to what was present
    // at startup. On each entail-runner respawn the hash is re-verified, preventing runtime swap.
    // Phase 4 interim: in a later pass these hashes move to the signed loadout manifest.
    pinned, perr := entailPins(
        binPath,
        os.Getenv("SC_ENTAIL_ORT_LIB"),
        os.Getenv("SC_ENTAIL_MODEL"),
        os.Getenv("SC_ENTAIL_TOKENIZER"),
    )
    if perr != nil {
        log.Printf("scd: entail activation skipped — artifact pin failed (lexical fallback): %v", perr)
    } else if aerr := entail.Activate(pinned[0], pinned[1], pinned[2], pinned[3]); aerr != nil {
        log.Printf("scd: entail activation failed (lexical fallback): %v", aerr)
    } else {
        log.Printf("scd: NLI entailment specialist active (meaning-aware veto)")
    }
}
```

Add a helper function `entailPins` in `cmd/scd/main.go` (or a new `cmd/scd/entail_pins.go`):

```go
// entailPins computes the SHA256 of each entail artifact at startup and returns the four
// Pinned structs needed by entail.Activate. All four paths must be non-empty and the files
// must be readable; any failure returns an error and the lexical fallback is kept.
func entailPins(bin, ortLib, model, tokenizer string) ([4]entail.Pinned, error) {
    var pins [4]entail.Pinned
    paths := [4]string{bin, ortLib, model, tokenizer}
    for i, p := range paths {
        if p == "" {
            return pins, fmt.Errorf("entail: SC_ENTAIL_ env var %d is empty", i)
        }
        h, err := entailSHA256(p)
        if err != nil {
            return pins, fmt.Errorf("entail: hashing %q: %w", p, err)
        }
        pins[i] = entail.Pinned{Path: p, SHA256: h}
    }
    return pins, nil
}

func entailSHA256(path string) (string, error) {
    f, _, err := artefact.OpenRegularNoFollow(path)
    if err != nil {
        return "", err
    }
    defer f.Close()
    h := sha256.New()
    if _, err := io.Copy(h, f); err != nil {
        return "", err
    }
    return hex.EncodeToString(h.Sum(nil)), nil
}
```

Required imports to add: `"superconductor/core/artefact"`, `"superconductor/services/entail"`,
`"crypto/sha256"`, `"encoding/hex"`, `"io"`.

### Step 3 — Test end-to-end

```bash
# Start scd with loadout + entail artifacts:
SC_LOADOUT=/tmp/sc-loadout.json \
SC_ENTAIL_BIN=/opt/homebrew/var/sc-entail/scd-entail \
SC_ENTAIL_ORT_LIB=/opt/homebrew/var/sc-entail/libonnxruntime.1.29.0.dylib \
SC_ENTAIL_MODEL=/opt/homebrew/var/sc-entail/nli.onnx \
SC_ENTAIL_TOKENIZER=/opt/homebrew/var/sc-entail/tokenizer.json \
  ./scd -run-dir /tmp/sc-run -provision-staging-dir /tmp/sc-staging
```

The log should say: `scd: NLI entailment specialist active (meaning-aware veto)`

Then:
```bash
# Ingest a test corpus:
curl -s -X POST -H "Authorization: Bearer $(cat /tmp/sc-run/token)" \
  -H "Content-Type: application/json" \
  -d '{"corpus_dir":"/path/to/docs"}' \
  "$(cat /tmp/sc-run/address)/v1/provision/ingest"

# Ask a question whose answer is directly in the corpus:
curl -s -X POST -H "Authorization: Bearer $(cat /tmp/sc-run/token)" \
  -H "Content-Type: application/json" \
  -d '{"verb":"ask","body":"<question answerable from the corpus>"}' \
  "$(cat /tmp/sc-run/address)/v1/ask"
```

**Expected result:** the `result` event should include at least one claim with `"class":"measured"` and
a non-empty `"citations"` array. `"class":"ungrounded"` for all claims means the NLI specialist is not
finding entailment (check the model was exported correctly) or the veto is too strict.

### Acceptance criteria

- [x] `go build ./...` clean (CGO_ENABLED=1 for all packages except scd-entail)
- [x] `sh scripts/citations.sh --check` → violations=0
- [x] `go test -tags gate -count=1 -run TestG09 ./gates/D0/` → ok
- [x] scd log shows `NLI entailment specialist active` when env vars are set
- [x] scd log shows `lexical fallback` (not a crash) when env vars are absent
- [x] At least one ask returns a claim with `class=measured` and a non-empty `citations` array

### Notes

- `entail.Activate` is in `services/entail/activate.go`. `entail.Pinned` is the struct type.
- The NLI model labels are `["contradiction", "entailment", "neutral"]` — confirmed in
  `cmd/scd-entail/main.go` and `ingestion/export_nli_onnx.py`.
- The tokenizer arg to scd-entail is the path to `tokenizer.json` (single file), not a directory.
- `grounding.UseEntailer` is a package-level global swap — thread-safe via sync.Once-style init in
  `api/grounding/support.go`. Call `entail.Activate()` once at startup.
- Do NOT touch `gates/`, `docs/00`, `docs/01`, or `docs/02`.
- Commit each logical step with the usual integrity checks.


---

## DONE 2026-08-22 — what was measured

Provisioned, wired and run end-to-end. `cmd/scd/entail_pins.go` (new) + the activation block at
`cmd/scd/main.go:860`. Verified on the real `/v1/ask` path with `SC_LOADOUT` pointing at a loadout built by
`scripts/provision-loadout.sh olmo3-instruct:7b reason-model T1 gguf`.

**The acceptance criterion, met.** An ask over a provisioned corpus returned, among its claims:

```
[measured  ] cites=[ec72c665...] Ridgeway station draws its cooling water from the Aire.
[measured  ] cites=[1903bf3d...] There is scour around the eastern abutment's footing.
[measured  ] cites=[ec72c665...] The Aire is a source of cooling water for Ridgeway station.
[ungrounded] cites=[]           Turbine three has not been continuously running since its refurbishment.
```

The 2nd and 3rd are PARAPHRASES — the exact shape the lexical veto refused. The 4th CONTRADICTS the corpus
and was correctly refused, so the upgrade did not come at the cost of the veto's safety direction.

**Controlled A/B at the veto itself** (same claims, `ChunkBacksClaim` before/after `entail.Activate`):

| claim shape (real pipeline claims) | lexical | NLI |
|---|---|---|
| paraphrase | false | **true** |
| paraphrase | false | **true** |
| verbatim | true | true |
| contradiction | false | false |

### Findings raised by this work — NOT fixed here

1. **`numericGuard`'s unit heuristic refuses claims that end in a number** (the delimiter/bare-value axis,
   same shape as `24GROUND-P27`). It takes the token AFTER a numeral as that numeral's "unit", so a chunk's
   `"1998 and"` never matches a claim's `"1998."`. Measured, on real corpus text:

   ```
   chunk: "The Kessel bridge was commissioned in 1998 and has carried unrestricted traffic ever since."
   claim: "The Kessel bridge was commissioned in 1998."     -> backed=false
   claim: "The Kessel bridge was commissioned in 1998 and"  -> backed=true   (only "and" added)
   ```

   It runs BEFORE the Entailer, so it silently discards paraphrases the NLI specialist would have admitted —
   it blunts the feature this task delivers. It is also the likely cause of finding 2.

2. **`api/grounding` `TestFrameStrippedProjectionsAreRefusedAcrossAllFiveClasses` fails AT HEAD**, confirmed
   in a clean worktree at `6b4ef7b88` — chunk `"...north at 0400 and halted..."` vs claim `"...north at 0400."`
   wants true, gets false. Same `"0400 and"` / `"0400."` shape as finding 1. Needs triage: rotted exam, or
   real regression.

3. **`scripts/provision-loadout.sh` stamps `origin: AI2` / `Apache-2.0` for any tag**, including `qwen3:14b`.
   Both fields are descriptive-only (docs/08 §2: never a control), so nothing gates on them — but the roster
   shows an operator a wrong provenance string.

4. **A thinking model returns an empty answer.** `qwen3:14b` through this pipeline yields `claims=[]` and no
   `token` events — its reasoning is stripped and nothing is left. The provider sets no `think:false`. Worth
   an honest refusal at provisioning rather than an empty answer at ask time.

5. **`olmo3-instruct:7b` is weak at this prompt.** Given the identical fenced context by hand it answers
   correctly and cites; through the pipeline it often emits "No information in the provided corpus context
   supports..." instead. It is sensitive to how many chunks are in the context (4 chunks answered, 5 refused
   on the same question). Not a wiring defect — worth a better rostered reason model.


---

## DONE 2026-08-22 (follow-on) — the pins moved into the signed loadout

The activation above read `SC_ENTAIL_*` and boot-hashed the four paths. That could never reach the FIELD:
the shipped LaunchAgent (`packaging/launchagents/com.superconductor.superd.plist`) carries only
`SC_SE_ACCESS_GROUP` and three cadence values, `Anchors.swift` injects only `SUPERD_RUN_DIR` /
`SUPERD_TARGET_CMD`, and superd spawns scd with the inherited environment — so an appliance started by
launchd had no `SC_ENTAIL_*` and never activated. A boot hash is also weaker than it looks: it attests that
the bytes have not changed SINCE boot, never that they were the right bytes.

The loadout now carries them (`services/inference.EntailArtifacts`, schema `entail.{bin,ort_lib,model,
tokenizer}.{path,sha256}`), generated by `scripts/provision-entail.sh <entail_dir> <tag> <name> <tier>
<engine>`, which refuses a symlink up front rather than letting it fail at boot with ELOOP.

`activateEntail()` in `cmd/scd/main.go` is the one place the decision is made. Four arms, all measured:

| provisioning | log line |
|---|---|
| loadout carries `entail` | `NLI entailment specialist active ... pinned by the signed loadout` |
| no block, `SC_ENTAIL_*` set | `... pinned by SC_ENTAIL_* at boot, NOT by the signed loadout` |
| neither | (silent — lexical veto stands) |
| loadout digest wrong | `activation failed against the signed loadout pins (lexical fallback): ... digest mismatch` |

A malformed `entail` block does NOT fall through to the environment: the operator asked for the specialist
in the signed document, and answering with a different set of pins is how attested and actual diverge.

### Still open after this

- **The artifacts are not in the bundle.** They live under `/opt/homebrew/var/sc-entail`, which a shipped
  `.app` cannot depend on. The loadout can now NAME them wherever they end up, so this is a packaging
  decision, not a wiring one — and `nli.onnx` is 568 MB, which is a real question for the bundle rather
  than something to slip in. The `embedded_ingestor.go` pattern is the precedent to weigh it against.
- **A gate is owed** for the numericGuard bare-value axis and for the loadout-pinned activation arms; both
  are the reviewer's to write.
