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
The dylib will be at `/opt/homebrew/lib/libonnxruntime.dylib` (symlink) and
`/opt/homebrew/lib/libonnxruntime.1.29.0.dylib` (versioned). Use the versioned path for pinning.

**1b. Install Python deps for export:**
```bash
pip3 install transformers torch onnxruntime onnx --break-system-packages
# OR via uv if available:
# uv pip install transformers torch onnxruntime onnx
```

**1c. Export the NLI model:**
```bash
mkdir -p /opt/homebrew/var/sc-entail
python3 ingestion/export_nli_onnx.py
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
sha256sum /opt/homebrew/var/sc-entail/scd-entail \
          /opt/homebrew/lib/libonnxruntime.1.29.0.dylib \
          /opt/homebrew/var/sc-entail/nli.onnx \
          /opt/homebrew/var/sc-entail/tokenizer.json
# macOS: use `shasum -a 256` instead of sha256sum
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
SC_ENTAIL_ORT_LIB=/opt/homebrew/lib/libonnxruntime.1.29.0.dylib \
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

- [ ] `go build ./...` clean (CGO_ENABLED=1 for all packages except scd-entail)
- [ ] `sh scripts/citations.sh --check` → violations=0
- [ ] `go test -tags gate -count=1 -run TestG09 ./gates/D0/` → ok
- [ ] scd log shows `NLI entailment specialist active` when env vars are set
- [ ] scd log shows `lexical fallback` (not a crash) when env vars are absent
- [ ] At least one ask returns a claim with `class=measured` and a non-empty `citations` array

### Notes

- `entail.Activate` is in `services/entail/activate.go`. `entail.Pinned` is the struct type.
- The NLI model labels are `["contradiction", "entailment", "neutral"]` — confirmed in
  `cmd/scd-entail/main.go` and `ingestion/export_nli_onnx.py`.
- The tokenizer arg to scd-entail is the path to `tokenizer.json` (single file), not a directory.
- `grounding.UseEntailer` is a package-level global swap — thread-safe via sync.Once-style init in
  `api/grounding/support.go`. Call `entail.Activate()` once at startup.
- Do NOT touch `gates/`, `docs/00`, `docs/01`, or `docs/02`.
- Commit each logical step with the usual integrity checks.
