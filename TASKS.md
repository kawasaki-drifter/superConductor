# TASKS.md

## ~~DONE~~ — Wire UseEntailer for semantically grounded answers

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
  -d '{"question":"<question answerable from the corpus>"}' \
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

4. **WITHDRAWN — was "a thinking model returns an empty answer".** False. `qwen3:14b` returns a clean
   cited `measured` claim. The empty answers were caused by finding 6 below: I was sending the wrong
   request shape, so the model received no question at all.

5. **WITHDRAWN — was "olmo3-instruct:7b is weak at this prompt".** False, and measured both ways: with a
   well-formed request `olmo3-instruct:7b` and `qwen3:14b` are INDISTINGUISHABLE on this corpus — both 3/4
   `class=measured` with on-topic cited claims, both honestly `ungrounded` on the one question the corpus
   does not answer. No model change is needed.

6. **`/v1/ask` answers a request that carries NO QUESTION, with HTTP 200 and an answer OF RECORD.**
   `handleAsk` decodes `{"question"}`; unknown fields are ignored, so a body with no `question` key — or an
   explicitly empty one — yields `question == ""`, and the pipeline runs to completion on it. Measured:

   ```
   POST /v1/ask {"verb":"ask","body":"Where does Ridgeway station get its cooling water?"}
     -> HTTP 200, class=ungrounded, 3 claims:
        "There is no information in the provided corpus context about the source of cooling water..."
   ```

   The corpus states exactly that fact. The model is not at fault — it was handed `"Question: "` with
   nothing after it and answered the only way it could. Two things make this worse than a bad error
   message: the answer is confident and reads as a finding ABOUT THE CORPUS, and `/v1/ask` is behind
   `recordBacked`, so this non-answer is APPENDED TO THE APPEND-ONLY RECORD as an answer of record.
   An empty question is not a question; docs/04 #11/#12 says absence must be represented as absence, and
   the honest response is a 400, not a fabricated verdict on the corpus. Same shape applies to
   `/v1/report` and its `{"request"}` field, NOT MEASURED.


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


---

## CORRECTION 2026-08-22 — the end-to-end evidence above was taken with a MALFORMED request

Every `/v1/ask` result recorded earlier in this file was produced with `{"verb":"ask","body":"..."}` — the
shape this file's own Step 3 documented. `handleAsk` reads `{"question"}`, so all of those runs sent an
EMPTY question, and the pipeline dutifully answered it. That is why two different questions returned
identical claims, and it is the single cause of the two findings withdrawn above.

**What survives unchanged.** The veto measurements do not depend on the request shape: they were taken by
calling `grounding.ChunkBacksClaim` directly. Paraphrase `false -> true` under the NLI specialist, verbatim
unchanged, contradiction still refused — all still hold.

**What is better than reported.** Re-run with `{"question": "..."}`, the ENVELOPE class is `measured`, not
just individual claims — which is what this task's Goal line actually asks for:

```
Q: Where does Ridgeway station get its cooling water?
  ENVELOPE class=measured
   [measured] cites=1 | Ridgeway station draws its cooling water from the Aire.
Q: Why was the eastern abutment underpinned?
  ENVELOPE class=measured
   [measured] cites=1 | The eastern abutment was underpinned because the survey team observed scour around its footing.
Q: What is the state of turbine three?
  ENVELOPE class=measured
   [measured] cites=1 | Turbine three has been running continuously since it was refurbished.
Q: How often are the intake screens cleaned?
  ENVELOPE class=ungrounded          <- the corpus does not state this; the honest answer
```

Identical results from `olmo3-instruct:7b` and `qwen3:14b`.


---

## FINDING 2026-08-22 — a SECOND `provision/ingest` destroys the record and bricks the appliance — **FIXED**

**Severity: HIGH.** Re-provisioning a corpus is an ordinary operator action. Doing it twice takes
`/v1/ask`, `/v1/report`, `/v1/compute`, `/v1/transparency` and `/v1/worthalook` to a permanent refusal that
a restart alone does not clear — and per the appliance's own message, *"if the record cannot be put back,
LOADING A FRESH CORPUS DOES NOT END THIS STATE EITHER"*.

**Measured, deterministic, three trials, identical corpus and loadout, only the ingest COUNT varied:**

| ingests | `DOES NOT ATTEST` at the store-install seam | `/v1/ask` |
|---|---|---|
| 1 | 0 | HTTP 200 |
| 2 | 1 | HTTP 503 |
| 3 | 2 | HTTP 503 |

**The record is not corrupted — it is ABSENT.** Read directly out of the served store afterwards:

```
one ingest : record rows 1 · anchor rows 1 · corpus chunks 3
two ingests: no such table: record · no such table: record_anchor · corpus chunks 3
```

**Mechanism.** `cmd/scd/provision_ingest.go:53` derives `stagePath` as a FIXED path,
`<staging>/corpus.db`, identical for every ingest; `:230` then `os.Rename`s the newly-built corpus over it
while the store serving the PREVIOUS ingest still has that path open. A rename is atomic for ONE file, and a
SQLite database is THREE — the `-wal` and `-shm` sidecars are not renamed with it. Observed in the staging
directory: after one ingest `corpus.db-wal` is 61832 bytes and holds the carried record; after two it is
**0 bytes**, reset by the new opener because the WAL it found belonged to a different database file.

`carryRecord` (`services/knowledge/record_chain.go:201`) then runs with `src` = the served store, whose
backing file has been swapped underneath it and whose WAL has just been zeroed, so the rows it exists to
copy are no longer there. The ingestion program writes only corpus tables, so `dst` ends with no `record`
table at all. The verifier is then correct in everything it says: an unreadable record is not an intact one,
and it refuses.

Note this is the failure mode `24PROV-P2`'s `carryRecord` was BUILT to prevent (the wiped==cold case) —
reached through the product's own reopen route, on the second use of it.

**Candidate fixes (not implemented — this is the record/attestation path and the choice is the operator's):**

1. **Carry the record into `tmpPath` BEFORE the rename**, then promote. The record is copied while the old
   store is still intact and its file still in place, so the swap never straddles the copy. Cleanest, but it
   reorders a commit sequence whose fail-closed semantics are documented in detail at `:246`-`:288`.
2. **Give each ingest its own staging filename.** The collision disappears entirely; costs a reaper for old
   staging corpora, and those hold mission plaintext (`knowledge.StagingHalf`, the `24STAGE` arc).
3. Checkpoint and close the served store before the rename — racy, and mentioned only to be rejected.

**NOT MEASURED:** the SEALED path (all three trials were unsealed); whether `-shm` alone reproduces it;
whether `-repair-record-anchor` recovers a store in this state (the appliance offers that act, and it
re-signs nothing, so it may correctly decline).


---

## FIXED 2026-08-22 — the second-ingest defect, and the fix that did NOT work

**The cause was one line off from where I first placed it.** My first attempt reordered the record carry to
read the source BEFORE opening the destination, on the theory that `Open` reset the stale `-wal`. It built,
it was surgical — and it changed nothing: 2nd, 3rd and 5th ingests still 503, still `no such table: record`.

Reading the log rather than the theory: the destination store's `Open` had migrated AND the carry had
written, both into the WAL — and `old.Close()` then destroyed it. The old connection still owned
`corpus.db-wal` BY PATH, so closing it checkpointed and deleted a WAL that by then belonged to the NEW
database. The destroyer was the close, not the open, and no ordering of the carry could survive it: the two
stores shared a sidecar because they shared a path.

**The fix is that they no longer share one.** `newStagePath()` names each ingest's corpus
`corpus-<id>.db`. The alternatives — closing the old store before opening the new, or carrying earlier —
both require the prior store to be gone before the replacement is known good, which is exactly the
fail-closed property `ReopenUnsealed` promises to keep. With distinct paths the old store stays open, valid
and serving until the new one is fully built, and `services/knowledge` is untouched.

The superseded staging corpus is mission plaintext, so it is shredded after the swap commits — the first
moment that is safe and the last at which anything knows its name — and a shred failure is reported rather
than dropped (`24ZERO-P3`'s shape).

**Measured, same experiment that found it:**

| ingests | before | after |
|---|---|---|
| 1 | attests, `/v1/ask` 200 | attests, 200 |
| 2 | **NOT ATTEST, 503** | attests, 200 |
| 3 | NOT ATTEST, 503 | attests, 200 |
| 5 | NOT ATTEST, 503 | attests, 200 |

And the record CARRIES rather than merely existing — ingest, 2 asks, ingest, ask, ingest:
`0 → 2 → 2 → 3 → 3` rows, 0 attest failures, `/v1/ask` and `/v1/transparency` both 200, and exactly one
staging corpus left on disk, so the shred is working and plaintext does not accumulate.

**Owed:** an end-to-end gate. `cmd/scd/provision_stage_path_test.go` pins the NAMING — the one thing a
future edit could quietly revert by reaching for a constant filename again, which is how the defect was
written — but it does not exercise the rename, the reopen or the carry, which need the ingestion program, a
resident embedder and a model. That is the LIVE lane and the reviewer's to write.

**Also found:** `services/knowledge`'s `TestP48bControls_ASeamedStrandCannotSpeakForTheEngine` fails AT HEAD,
independently of any change here (verified by reverting to HEAD and re-running: identical failure). That is
the SECOND red test found on main this session. Needs triage.


---

## TRIAGE 2026-08-22 — the second red test on main (`TestP48bControls`), NOT fixed, and why

**Status: rotted fixture hiding a live question. Reverted to HEAD untouched — deciding it is reviewer work.**

`services/knowledge` is red on main at `TestP48bControls_ASeamedStrandCannotSpeakForTheEngine`, CONTROL 1.
It is not a product regression:

- The control builds its fixture as `fmt.Errorf("... %s (11)", engineImageSentences[0])` — an ordinary
  error carrying an engine SENTENCE. That was valid while `speaksForTheEngine` matched on TEXT.
- It no longer does. `engine_words.go` classifies by TYPE — `errors.As(err, &sqlite.Error{})` — a
  deliberate `24SPILL-P46/P47` change, because the textual list covered only "I will not parse this file"
  and let `SQLITE_FULL`, `SQLITE_READONLY`, `SQLITE_CANTOPEN` and the `IOERR` family through verbatim.
- So a stringified sentence is correctly NOT the engine speaking, and the fixture is simply stale.

**Repairing the fixture does not make it green, and that is the part worth having.** Rebuilt with the
package's own `buildEngineErr` (a genuine `*sqlite.Error`), CONTROL 1 and 2 pass and **CONTROL 4 fails**:

```
CONTROL 4 FAILED: withheldEngineWords' REPLACEMENT still speaks for the engine
```

`engineWordsWithheld` keeps the cause and exposes `Unwrap()`, and `speaksForTheEngine` traverses the chain
deliberately ("catches `*sqlite.Error` at any wrapping depth"). So the seam's OUTPUT tests positive by type.

**This is not an operator-visible leak** — the replacement's `Error()` is the appliance's own sentence and
the engine's words never print — so it is not `G-EWS-a`'s defect despite the control's wording. What it does
invalidate is the probe's own central law, which was established under the textual instrument:

> A SEAMED STRAND CAN NEVER CARRY THE ENGINE'S WORDS ... POSITIONALLY EXPOSED AND DYNAMICALLY SILENT — FOREVER.

Under the typed instrument a seamed strand DOES still speak for the engine, so that law and the §4(c)
conclusion it was written to decide (`gates/destroyed-warning`, `24SPILL-P48`) do not hold as written.
Whether the law should be restated against `Error()` text, or the seam should stop wrapping, is the
reviewer's call on an OPEN finding — so the probe is left exactly as it was rather than quietly rewritten
to green.

**Also recorded, unmeasured:** the typed instrument has a reach the textual one did not — an engine error
FLATTENED by an intermediate `fmt.Errorf("%v", err)` carries the sentence but not the type, so the seam does
not fire and the engine's words would reach the operator. Whether any live path flattens like that is NOT
MEASURED here.


---

## ASSESSMENT 2026-08-22 — bundle packaging is a DECISION, not a code gap

Checked rather than assumed: **no product code hardcodes an entail artifact path.** `grep` over `cmd/`,
`services/`, `api/` and `core/` finds no `/opt/homebrew` reference for these artifacts at all — the only
hits in the tree are a Go-toolchain search list in `scripts/xcode/build-go.sh` and a comment about python's
location in `provision_ingest.go`. The loadout NAMES the four files, wherever the operator put them, and
`provision-entail.sh` computes their digests from that same directory.

So the code half of "field activation" is finished. What is left is genuinely a distribution decision, and
it should not be invented here:

- `nli.onnx` is **568 MB**. Embedding it in the `.app` (the `embedded_ingestor.go` pattern) makes every
  install carry it, signed and sealed with the bundle — clean provenance, large download.
- Shipping it alongside and having the operator run `provision-entail.sh` keeps the bundle small and is
  what works today, but it puts the artifact outside the signed bundle, so the loadout's digest is the
  ONLY thing binding it.
- The ORT dylib additionally resolves `libonnx`, `protobuf`, `re2` and `abseil` from `/opt/homebrew/opt/...`
  at load time (`otool -L`), so whichever route is chosen, the dependency closure travels with it or the
  field box needs those libraries.

That trade — bundle size against provenance — is the operator's call.

---

## ~~DONE~~ — Fix TestP48bControls_ASeamedStrandCannotSpeakForTheEngine (reviewer-prescribed fixture repair)

**Root cause.** The fixture built its engine error as `fmt.Errorf("...: %s (11)", engineImageSentences[0])` —
an ordinary `*errors.errorString` whose `.Error()` CONTAINS an engine sentence but whose chain contains NO
`*sqlite.Error`. Since `speaksForTheEngine` was changed to type-based (`errors.As(err, &sqlErr)`) for
24SPILL-P46, CONTROL 1 now correctly returns false for this string-constructed error. The instrument is right;
the fixture is stale.

CONTROL 4 has the same staleness in the other direction: after seaming, `engineWordsWithheld.Unwrap()` exposes
the original error, so `speaksForTheEngine(seamed)` returns true under the type-based instrument — but the
law this probe is testing is about the **rendered text** (what the operator reads), not the type chain.
`seamed.Error()` is the appliance's sentence, not the engine's. CONTROL 4's assertion was correct under the
text-based instrument and is wrong under the type-based one. Same for CONTROLS 5 and 5b.

**What to change in `services/knowledge/zz_p48b_manufacture_probe_test.go`:**

1. **Add a `containsEngineText(s string) bool` helper** (package-private, in the test file) that checks
   whether any member of `engineImageSentences` appears in the string `s`:

   ```go
   func containsEngineText(s string) bool {
       for _, sent := range engineImageSentences {
           if strings.Contains(s, sent) {
               return true
           }
       }
       return false
   }
   ```

   Add `"strings"` to the import block if it is not already there.

2. **Replace the `engine` fixture** (the very first line inside
   `TestP48bControls_ASeamedStrandCannotSpeakForTheEngine`):

   Old: `engine := fmt.Errorf("knowledge: read source anchor: %s (11)", engineImageSentences[0])`
   New: `engine := buildEngineErr(t)` — `buildEngineErr` is defined in `zz_p48_sequencing_test.go` in the
   same package; it returns a real `*sqlite.Error` (SQLITE_READONLY) from a live sqlite operation.

3. **Fix CONTROL 4** — change from testing `speaksForTheEngine(seamed)` to testing `seamed.Error()` text,
   and add a log explaining the type-chain behaviour:

   Old block:
   ```go
   seamed := withheldEngineWords(roleRecord, engine)
   if seamed == nil {
       t.Fatalf("CONTROL 4 FAILED: withheldEngineWords returned nil for a non-nil engine error")
   }
   if speaksForTheEngine(seamed) {
       t.Fatalf("CONTROL 4 FAILED: withheldEngineWords' REPLACEMENT still speaks for the engine — that is "+
           "G-EWS-a's defect and the whole seam is a wrapper. Replacement text:\n%s", seamed.Error())
   }
   ```

   New block:
   ```go
   seamed := withheldEngineWords(roleRecord, engine)
   if seamed == nil {
       t.Fatalf("CONTROL 4 FAILED: withheldEngineWords returned nil for a non-nil engine error")
   }
   if containsEngineText(seamed.Error()) {
       t.Fatalf("CONTROL 4 FAILED: withheldEngineWords' REPLACEMENT .Error() still contains an engine "+
           "sentence — what the operator reads still carries sqlite's words. Replacement text:\n%s", seamed.Error())
   }
   // NOTE: speaksForTheEngine(seamed) IS true under the type-based instrument — engineWordsWithheld.Unwrap()
   // exposes the original *sqlite.Error for errors.Is/As callers. This is correct: Unwrap() preserves the
   // chain for internal machinery; the law is that .Error() TEXT is silent, not that the type chain is.
   t.Logf("NOTE: speaksForTheEngine(seamed)=%v — Unwrap() exposes the original *sqlite.Error. "+
       "The law holds against .Error() text (which is the appliance's sentence), not the type chain.",
       speaksForTheEngine(seamed))
   ```

4. **Fix CONTROL 5** — same change from type-check to text-check:

   Old: `if speaksForTheEngine(errors.Join(seamed, benign)) {`
   New: `if containsEngineText(errors.Join(seamed, benign).Error()) {`

   Update the Fatalf message accordingly (remove "spoke for the engine", say "rendered text contains engine sentence").

5. **Fix CONTROL 5b** — same:

   Old: `if speaksForTheEngine(fmt.Errorf("knowledge: reopen: the PRIOR working plaintext survived it at %q: %w", "/Volumes/sc-x/work.db", errors.Join(seamed, benign))) {`
   New: wrap in a variable, check `.Error()`:
   ```go
   composed5b := fmt.Errorf("knowledge: reopen: the PRIOR working plaintext survived it at %q: %w",
       "/Volumes/sc-x/work.db", errors.Join(seamed, benign))
   if containsEngineText(composed5b.Error()) {
   ```

6. **Update the t.Logf at the bottom** — the line `"    speaksForTheEngine(withheldEngineWords(engine))  = FALSE  ⭐ the seam's output is silent\n"` should now read:
   `"    containsEngineText(withheldEngineWords(engine).Error()) = FALSE ⭐ the seam's TEXT is silent\n"`
   And add a note: `"    speaksForTheEngine(withheldEngineWords(engine))  = TRUE  (Unwrap exposes *sqlite.Error — expected)\n"`.

**Verify:** `CGO_ENABLED=1 go test -count=1 -run TestP48bControls_ASeamedStrandCannotSpeakForTheEngine ./services/knowledge/ -v` must PASS.
Confirm no new failures: `CGO_ENABLED=1 go test -count=1 ./services/knowledge/` — the four other pre-existing
red tests (`TestP43Class`, `TestP43_`, `TestP48Controls`, `TestP48Domain`) must remain red and nothing new
must appear. Integrity: citations violations=0, G0.9 ok. Commit.

---

## ~~DONE~~ — Gate: two sequential reopens at distinct staging paths preserve the schema (gates/provision-reopen)

**What this gates.** The second-provision/ingest fix rests on `newStagePath()` returning a unique filename per
ingest. `provision_stage_path_test.go` pins the naming invariant but cannot exercise the full cycle — two
renames, two reopens, WAL accounting. This gate exercises that cycle with `knowledge.Open` and
`knowledge.ReopenUnsealed` directly, proving that two reopens at DISTINCT paths leave the final served store
with a readable schema and a carried record. A mutant reverts the staging filename to a constant and shows the
schema is destroyed.

**File to create:** `gates/provision-reopen/g_reopen_h_distinct_staging_paths_test.go`
**Package:** `package reopen` (same as other files in that directory)
**Build tag:** `//go:build gate`

**Test: `TestGReopenH_TwoIngestsAtDistinctPathsPreserveSchema`**

The scenario models the EXACT sequence that bricked the appliance: a new corpus file is written at a temp
path, promoted by `os.Rename` to the "served" path, and the store is reopened onto it. Twice. The key
variable: whether the two promotions use DISTINCT target paths (correct) or the SAME target path (old bug).

```
Arm DISTINCT — what the fix produces:
  path_served_1 = tmpdir/corpus-aaa.db
  path_served_2 = tmpdir/corpus-bbb.db   ← different

  1. Open store_old at path_served_1, write N record rows (N=3), close (folds WAL).
  2. Build corpus_2: Open a fresh store at staging_2, close.
  3. os.Rename(staging_2, path_served_2) — promote corpus_2 to the SERVED location for this ingest.
  4. store_mid, err := knowledge.ReopenUnsealed(path_served_2, store_old)
     → store_mid now serves corpus_2; store_old is closed (P50 fix).
  5. Write M record rows to store_mid (M=2), close.
  6. Build corpus_3: Open a fresh store at staging_3, close.
  7. os.Rename(staging_3, path_served_3) — distinct third path.
  8. store_new, err := knowledge.ReopenUnsealed(path_served_3, store_mid)
     → store_new serves corpus_3; store_mid is closed.
  9. Verify: store_new.Query(ctx, knowledge.Query{Limit: knowledge.MaxLimit}) returns N+M rows
     and no error ("no such table: record" would mean schema is destroyed).
  10. store_new.Close().

The test FAILS if step 9 errors with "no such table" or similar.
Non-vacuity: assert len(rows) == N+M and err == nil.
```

**Mutant file:** `gates/provision-reopen/mutants/g-reopen-h-fixed-staging-path.sh`

The mutant replaces `knowledge.ReopenUnsealed(path_served_2, ...)` and `knowledge.ReopenUnsealed(path_served_3, ...)` with both using `path_served_1` (the SAME path). The simplest way to write this mutant: in the gate test, extract the two `path_served_*` values into a function `distinctPaths(dir) (string, string, string)`. The mutant replaces this function to return the same path three times:

```bash
# g-reopen-h-fixed-staging-path.sh
# Mutant: both promoted staging files land at the same path (the old bug).
# The test must go RED: after two renames to the same path, the WAL from the first
# open leaks into the second database and the schema is destroyed.
sed -i '' 's/corpus-bbb.db/corpus-aaa.db/g; s/corpus-ccc.db/corpus-aaa.db/g' \
    gates/provision-reopen/g_reopen_h_distinct_staging_paths_test.go
```

(Adjust the sed pattern to match whatever unique strings are used for path_served_2 and path_served_3 in the
actual test. The contract: after the mutant, `CGO_ENABLED=1 go test -tags gate -count=1 -run TestGReopenH ./gates/provision-reopen/` must FAIL with a message about schema corruption or "no such table: record".)

**Verify:** Gate is GREEN without the mutant; add the mutant, run the gate, it goes RED; undo the mutant,
gate GREEN again. Run the full `./gates/provision-reopen/` suite to confirm no regressions. Integrity:
citations violations=0, G0.9 ok. Update `gates/provision-reopen/CONTRACT.md` change-log with a row for
G-REOPEN-h (same pattern as existing change-log rows). Commit.


---

## DONE 2026-08-23 — SMAppService approval + the two missing scd flags

Both issues from the SESSION-BUNDLE-SKELETON.md §3 exit-criteria run are closed, measured from the
notarised bundle installed at `/Applications/superConductor.app`.

### Issue A — CLOSED. The cause was the sandbox, not a stale btm record

None of the three steps this file listed was the answer. `sfltool resetbtm` + logout/login, the
`SUPERD_BUNDLE_ID` probe, and the bundle-ID rename (tried as `com.superconductor.appliance`) all
produced the same clean negative. `smd` was refusing for a reason it states plainly:

    target executable must be sandboxed because the app is sandboxed

`ENABLE_APP_SANDBOX = NO` on the shell (`d8bd67e0`) is what fixed it. With the sandbox dropped,
`register()` succeeds and the approval entry appears without any btm surgery at all.

Pipeline run end to end:

| step | result |
|---|---|
| `xcodebuild -scheme superConductor -configuration Release` | BUILD SUCCEEDED, Developer ID Application (2Y3P7V649D) |
| `codesign --verify --deep --strict` | clean; four executables, `scd.app` carries its own profile + `keychain-access-groups` |
| `xcrun notarytool submit --wait` | **Accepted** (`57ff32d5-5cd6-4358-9ae9-578a7f01525d`) |
| `xcrun stapler staple` / `validate` | worked; ticket survives the `ditto` into `/Applications` |
| `spctl -a -vvv` | `accepted`, `source=Notarized Developer ID` |

Acceptance, measured:

    launchctl print gui/501 | grep com.superconductor.superd
            6800    -   com.superconductor.superd
            "com.superconductor.superd" => enabled

    state = running   pid = 6800   properties = ... | keepalive | runatload | ...
    plist: "KeepAlive" => true

    6794     1  .../superConductor.app/Contents/MacOS/superConductor
    6801     1  Contents/MacOS/superConductorRecovery      (peer agent, running)
    6800     1  Contents/MacOS/superd                       (KeepAlive anchor)
    6802  6800  .../scd.app/Contents/MacOS/scd --run-dir ... --provision-staging-dir ... --se-custody

**One clause of the acceptance text is wrong and is NOT met.** *"superd's pid appears under the
`application.com.superconductor.app.*` launchctl entry as a child"* cannot happen: an SMAppService
LaunchAgent is submitted by `smd` into `gui/501` and parented by launchd (ppid 1), never by the app.
The application entry holds the shell alone. The substantive claim behind the clause — scd running as
superd's child from bundle paths — is met (6802 <- 6800).

### Issue B — CLOSED, but NOT by the fix this file prescribed

Adding the two flags to the `SUPERD_TARGET_CMD` string does not work. superd parses that variable with
`strings.Fields` — whitespace split, no quoting — and the run dir is `~/Library/Application Support/...`.
MEASURED from the shipped bundle: `--run-dir` arrived as `/Users/dave/Library/Application`, `flag.Parse`
stopped at the fragment after it, and **both new flags were never parsed at all**. scd died six times on
`mkdir /Users/dave/Library/Application: not a directory`; superd restarted it five times and escalated.

It failed loudly only because an unrelated file happened to occupy that path. On a clean box scd creates
`~/Library/Application/` and serves the appliance out of the wrong directory, silently.

The defect is **pre-existing**: the old one-flag string splits identically. It was inert because the App
Sandbox blocked `launchctl setenv` (Finding B) — so dropping the sandbox for Issue A is what made it live.
`gates/superd-resolve` G-SRES-h proves the *derived* path is space-safe; no arm covers the override branch.

Two-arm differential, same binary:

| arm | `SUPERD_TARGET_CMD` | result |
|---|---|---|
| A | injected (word-split) | scd dies 6x, superd escalates |
| B | unset (superd derives an argv slice) | scd boots, serves |

Fix (Dave's call in-session, over widening `bundlepath.Compose` — which would have red-lined the exact-argv
assertion in `gates/superd-resolve` and taken the parked `H-sres-secustody` decision): an **additive**
`SUPERD_TARGET_ARGV` carrying a LIST, elements separated by ASCII US (`0x1f`). `SUPERD_TARGET_CMD` is left
byte-identical, so `scripts/run.sh` and the `gates/superd` family are untouched; ARGV wins when both are
set. `Anchors.swift` emits the list and unsets the legacy variable, so a failed injection falls through to
superd's space-safe derivation instead of to a stale broken string.

Verified after the fix: full argv intact with both spaces, and
`POST /v1/provision/ingest {}` -> **400** `corpus_dir required` (was **501** `no staging dir`).
`gates/superd-resolve` and `gates/superd` green; citations violations=0; G0.9 ok.

### Owed after this

- **A gate for the override branch.** `G-SRES-h` covers the derived path only. The arm this needs:
  `SUPERD_TARGET_ARGV` carrying a run dir with a space => the child's `--run-dir` is intact and the
  trailing flags are present; certifying mutant: parse ARGV with `strings.Fields` => RED. Reviewer's pen.
- **SE custody is passed but not yet exercised.** `--se-custody` reaches scd, but the box is running an
  unsealed COLD store (`no mission key`), so the custody branch has not been taken. The §3 sequence
  (ingest -> dark -> target.log) still has to confirm the SE path over PBKDF2.
- **The shell's own half of the rendezvous is still broken.** `Wire.swift` discovers `.run/` by climbing
  from CWD or reading `SC_RUN_DIR`; a bundled app has neither, so the Ask client cannot find the daemon it
  just anchored. Pre-existing and out of scope here; named so it is not rediscovered.

---

## ~~DONE~~ — G-SRES-h2: SUPERD_TARGET_ARGV with space-bearing paths (reviewer-prescribed gate)

**Property.** When `SUPERD_TARGET_ARGV` is set and contains paths with spaces, the argv elements
arrive at scd INTACT — the binary path is not word-split, `--run-dir` carries the full path with its
embedded space, and all trailing flags (`--provision-staging-dir`, `--se-custody`) are present.
The `gsres-h-shell-string-join` mutant already covers the DERIVED path (G-SRES-h); this arm covers
the OVERRIDE branch that made the issue live.

**File:** add a new test function to `gates/superd-resolve/g_sres_test.go`.
**Build tag:** `//go:build gate` (already on the file). **Package:** `package superdresolve`.

### Test: `TestGSRES_H2_ArgvOverride_SpaceBearingRunDir`

```
Setup:
  1. runDir := filepath.Join(t.TempDir(), "run dir with spaces")  // name MUST have a space
     os.MkdirAll(runDir, 0o755)
  2. stagingDir := filepath.Join(runDir, "staging dir")
     os.MkdirAll(stagingDir, 0o755)
  3. Build a fake scd that records its argv: a tiny Go binary (or shell script) written to
     a temp path that (a) writes os.Args[1:] as newline-separated lines to a file, then
     (b) sleeps long enough that superd doesn't restart it. Call it "fakeScd".
     Simplest: use os.Executable() pattern from existing gate helpers.

  4. Build the SUPERD_TARGET_ARGV:
       elems := []string{fakeScd, "--run-dir", runDir,
                         "--provision-staging-dir", stagingDir, "--se-custody"}
       argv := strings.Join(elems, "\x1f")   // targetArgvSep

  5. Launch superd with SUPERD_RUN_DIR=runDir, SUPERD_TARGET_ARGV=argv (unset SUPERD_TARGET_CMD).
     Use the same superdBin() helper the existing tests use.

Assertions:
  A. superd starts and spawns fakeScd within 5 seconds.
  B. The recorded args file contains "--run-dir" on one line followed by runDir on the next —
     the full path with its embedded space, not a truncated fragment.
  C. "--provision-staging-dir" and "--se-custody" are both present in the recorded args.
  D. The fragment path (runDir split at the first space, e.g. ".../run") does NOT appear as
     an argument — verifying the path was not torn apart by whitespace splitting.

Anti-vacuity: assert strings.Contains(runDir, " ") before the test body — the space must be real.
```

### Mutant: `gates/superd-resolve/mutants/gsres-h-argv-word-split.sh`

```bash
#!/usr/bin/env bash
# Mutant: parse SUPERD_TARGET_ARGV with strings.Fields instead of strings.Split on the separator.
# With this mutant, a space-bearing binary path is torn apart at the space; superd execs the
# first fragment ("/path/with" instead of "/path/with spaces/fakeScd"), fails to find it, and
# the test goes RED. The existing gate MUST go RED under this mutant — that is the acceptance bar.
set -euo pipefail
gsed -i 's|strings\.Split(rawArgv, targetArgvSep)|strings.Fields(rawArgv)|g' \
    cmd/superd/main.go
```
(Use `sed -i ''` on macOS if `gsed` is unavailable.)

### Contract amendment

Add to the `gates/superd-resolve/CONTRACT.md` change log:

```
| 2026-08-23 | **5. G-SRES-h2 added: SUPERD_TARGET_ARGV with a space-bearing run dir.** The
override branch (introduced 2026-08-23 to fix the measured word-split defect) had no gate coverage.
Arm: SUPERD_TARGET_ARGV with a path containing a space → all argv elements arrive at the child
intact; certifying mutant `gsres-h-argv-word-split` (strings.Fields replaces the separator-split)
makes the gate RED. This is the measurement the loadConfig comment cites. |
```

Also add to the mutant table (after the `gsres-i-shape-is-evidence` row):
```
| `gsres-h-argv-word-split` | G-SRES-h2 | parse SUPERD_TARGET_ARGV with strings.Fields |
```

### Acceptance

- Gate GREEN (fakeScd receives intact args).
- Mutant `gsres-h-argv-word-split.sh` applied → gate RED (path torn apart).
- Mutant reverted → gate GREEN.
- Full `gates/superd-resolve/` suite GREEN (G-SRES-a through G-SRES-i + G-SRES-h2 all pass).
- Citations violations=0, G0.9 ok. Commit.

### DONE 2026-08-23 (`12c507cd4` gate + mutant, `9db86aeeb` contract)

| acceptance line | measured |
|---|---|
| Gate GREEN | `TestGSRES_H2_ArgvOverride_SpaceBearingRunDir` PASS |
| Mutant applied → RED | `gsres-h-argv-word-split.sh: RED (GREEN before the mutation)` |
| Mutant reverted → GREEN | tree restored, `--exam-residue` clean |
| Full unit GREEN | `go test -tags gate ./gates/superd-resolve/` ok, 11.4s |
| Whole-unit mutant pass | **11/11 RED**, `--apply-all gates/superd-resolve`, each GREEN before its mutation |
| citations / G0.9 / tripwire | violations=0 · ok · deterministic subset GREEN |

Two deviations from the spec above, both deliberate:

1. **The change-log row is numbered 6, not 5.** Row 5 already exists (the 2026-07-28 mechanical
   retraction declaration). A duplicate number in the one table `docs/06-AUDIT.md` §3 makes the only
   legitimate route to reopening a frozen gate is not a thing to ship.
2. **Three contract edits, not one.** The prescribed change-log row and mutant-table row do not by
   themselves put the gate in **The gates** table or `SUPERD_TARGET_ARGV` in **Overrides**, so the
   contract would have described a unit it does not have. Both were added and row 6 declares them
   by name. The change log's preamble ("no gate ASSERTION was changed by any row below") was also
   amended: row 6 is the first row that ADDS an assertion, and the sentence was false with it in.

The gate uses the existing `plantWorker`/`newBoxUnbundled` harness rather than a new fake-scd builder —
`plantWorker` already records argv-before-PID, which is the fix for the measured race documented at its
definition. Fixtures put a space in the **binary path** as well as the two directory values, so a
whitespace parser tears `argv[0]` first and there is nothing left to exec.

---

## ~~DONE~~ — Wire.swift: add canonical bundle run-dir fallback (builder lane)

**Symptom.** The Ask UI shows "The appliance isn't running (no .run/address)" when the bundle is
launched via SMAppService. scd IS running; its run dir is
`~/Library/Application Support/superConductor/run`. Wire.swift's CWD walk never reaches it
because a bundled app's working directory is not the repo root.

**Root cause.** `Wire.runDir()` (Wire.swift:54) checks `SC_RUN_DIR` then walks UP from CWD
looking for `.run/address`. Neither finds the bundle's actual run dir, which lives at a
well-known path that superd always derives from `bundlepath.RunDir`.

**Fix.** In `Wire.runDir()`, between the `SC_RUN_DIR` check and the CWD walk, add:

```swift
// Bundle run dir: the well-known path superd always derives (bundlepath.RunDir).
// Check this before the CWD walk so a bundled launch finds the daemon without SC_RUN_DIR.
let home = FileManager.default.homeDirectoryForCurrentUser
let bundleRun = home
    .appendingPathComponent("Library/Application Support/superConductor/run")
let bundleAddress = bundleRun.appendingPathComponent("address")
if FileManager.default.fileExists(atPath: bundleAddress.path) {
    return bundleRun.path
}
```

This is a pure read — no new state, no new dependency. The `SC_RUN_DIR` override still wins
(so dev workflows with `swift run` keep working), and the CWD walk still follows (so the loop and
run.sh continue to work from the repo root). The bundle case now resolves without any env injection.

**Acceptance.**
- Build Release with xcodebuild.
- Install to /Applications, notarise, staple (use same credentials).
- Launch the app from Login Items (or `open /Applications/superConductor.app`).
- The Ask window shows a text field, NOT the "The appliance isn't running" error.
- Send a question ("What is this system?") → the system responds (may be ungrounded if no corpus
  is provisioned, but must NOT be an error about missing address).
- Citations violations=0, G0.9 ok. Commit.

### DONE 2026-08-23 (`7137e51c2`)

`locateRunDir()` now resolves in three steps, most explicit first: `SC_RUN_DIR` → the canonical bundle
run dir (if it holds an `address`) → the CWD climb. The `address` file, not the directory, is the
evidence: the directory outlives a daemon that has stopped.

Pipeline run end to end:

| step | result |
|---|---|
| `xcodebuild -scheme superConductor -configuration Release` | BUILD SUCCEEDED, Developer ID Application (2Y3P7V649D) |
| `codesign --verify --deep --strict` | `valid on disk`, `satisfies its Designated Requirement`; four executables |
| `xcrun notarytool submit --wait` | **Accepted** (`7b9cd48f-c855-4bed-b351-1d6e9fc573ae`) |
| `xcrun stapler staple` / `validate` | worked; ticket survives the `ditto` into `/Applications` |
| `spctl -a -vvv` | `accepted`, `source=Notarized Developer ID` |
| relaunch | shell 13680, superd 13687, recovery 13688, scd 13689 ← 13687, serving `http://127.0.0.1:51016` |

**The acceptance was measured WITHOUT the GUI, and the substitute is stronger than the screenshot it
replaces.** This box grants neither screen-recording nor assistive access to the session, so neither
`screencapture` nor System Events UI scripting could observe the window. Instead the REAL product
sources — `Wire.swift`, `AskClient.swift`, `Answer.swift`, no copies — were compiled into a probe with
`AskModel.submit()`'s exact call sequence and run **from `cwd=/` with `SC_RUN_DIR` unset**, which is
the bundled app's condition, against the live daemon. Two arms, one probe, the only difference being
which `Wire.swift` was compiled in:

| arm | `Wire.swift` | result |
|---|---|---|
| before | `git show HEAD:superConductor/Wire.swift` | `FAILED: The appliance isn't running (no .run/address).` |
| after | this commit | `DISCOVER OK base=http://127.0.0.1:51016 tokenLen=64` |

So the discovery half is proven in both directions, and the per-run bearer token is **accepted** —
the reply is not a 401.

**One clause of the acceptance text is NOT met, and the cause is not this file.** `POST /v1/ask`
answers **501** `verb not yet built: … the grounded-answer pipeline for /v1/ask is a deferred unit`.
That is `cmd/scd/verbs_prod.go` behaving exactly as designed: it reads `SC_LOADOUT`, and with it unset
`s.verbs` stays nil and the verb answers an honest 501. `Anchors.swift` emits no `SC_LOADOUT`, and
`launchctl print gui/501/com.superconductor.superd` confirms it is absent from the agent's environment,
so a bundled launch can never take the provisioned branch. It is an honest refusal from the daemon over
an authenticated connection, which is the opposite of the symptom this task existed to fix — but it is
not an answer, so the clause stands unmet.

### Owed after this

- **The bundle launches scd UNPROVISIONED.** No `SC_LOADOUT` reaches the agent, so `/v1/ask`,
  `/v1/compute` and the rest of the verb surface answer 501 from a signed, notarised, correctly
  rendezvousing appliance. The wire is now the one part of that path that is proven.
- **No gate covers `Wire.swift`'s resolution order.** The two-arm differential above is a measurement,
  not a gate; nothing in `gates/` would notice if the bundle branch were deleted tomorrow. The Go half
  of the same rendezvous is gated (G-SRES-b/e/f/h/h2) and the Swift half is not.

---

## ~~DONE~~ — SC_LOADOUT needs a permanent home in the bundle (builder lane)

**Problem.** `SC_LOADOUT` is injected per-session via `launchctl setenv` and lost on logout.
The bundle has no way to know the loadout path at build time — it is operator-generated after
provisioning. So it cannot go in the static plist.

**Design.** The right shape is: `provision-entail.sh` (or a wrapper) writes the loadout to a
stable per-user path (e.g. `~/.superconductor/loadout.json`), and Anchors.swift injects
`SC_LOADOUT` pointing to that path when registering superd, alongside the existing
`SUPERD_RUN_DIR` and `SUPERD_TARGET_ARGV` injections.

**Fix in Anchors.swift.** After the `setLaunchdEnv("SUPERD_TARGET_ARGV", ...)` call, add:

```swift
let loadout = home.appendingPathComponent(".superconductor/loadout.json")
if FileManager.default.fileExists(atPath: loadout.path) {
    setLaunchdEnv("SC_LOADOUT", loadout.path)
}
```

The check is intentional: if no loadout exists yet (first boot before provisioning), `SC_LOADOUT`
is not set and scd correctly returns 501 (honest cold state). Once the operator provisions and the
loadout exists, re-launching the app (which re-calls `Anchors.register()`) picks it up.

**Similarly** for `SC_ENTAIL_BIN` / `SC_ENTAIL_ORT_LIB` / `SC_ENTAIL_MODEL` / `SC_ENTAIL_TOKENIZER`:
check for the artifacts at `/opt/homebrew/var/sc-entail/` and inject if present. Otherwise the NLI
specialist silently degrades to the lexical veto (which is the correct fallback).

**Acceptance.** After implementing: logout and log back in (so the fresh SMAppService registration
picks up the new env injections). Open the app. Ask a question. scd log should show
"model store root" and "NLI entailment specialist active". The Ask window should respond
(NOT GROUNDED if no corpus, but not a 501). No `launchctl setenv` required. Citations 0, G0.9 ok.

### DONE 2026-08-24 (`9fa9e02df`)

Implemented as specced: `Anchors.register()` checks `~/.superconductor/loadout.json` and injects
`SC_LOADOUT`, and separately checks the four artifacts at `/opt/homebrew/var/sc-entail/` and
injects `SC_ENTAIL_BIN`/`SC_ENTAIL_ORT_LIB`/`SC_ENTAIL_MODEL`/`SC_ENTAIL_TOKENIZER`, each fail-open
if absent. Release rebuilt, notarized (`4b256dc6-8bc5-495d-b537-3fdf246c03b3`, Accepted), stapled,
installed.

Verified with the strongest proof available inside this session (a real logout/login was not run —
it would have killed the terminal this work was done from; see deviation below): all five vars were
`launchctl unsetenv`'d from the user domain first, confirmed empty, then the app was launched cold.
`launchctl print gui/501/com.superconductor.superd` showed all five in its inherited environment,
sourced from the app's own `setLaunchdEnv` calls, not session leftover. scd log carried both
required lines ("model store root" / "NLI entailment specialist active ... pinned by the signed
loadout") at the fresh boot timestamp. `POST /v1/ask` → HTTP 200, a real `olmo3-instruct:7b`
response (`class=ungrounded` — the honest per-claim result with no matching corpus, not a 501).
Citations violations=0, G0.9 ok.

**One deviation from the acceptance line, stated plainly:** the spec's proof is an actual logout/
login. That step is still owed — genuinely untested is whether the env survives a *cold* SMAppService
re-registration with zero prior session state (vs. this session's unsetenv-then-relaunch, which
proves the app sets the vars itself but runs in a launchd user domain that had been alive all day).
Operator should log out/in once and re-run the Ask check to close this out for real.

---

## ~~DONE~~ — Session report: bundle session 2 (Team ID migration + §3 exit criteria completion)

**File to create:** `REPORT-BUNDLE-SESSION-2-2026-08-23.md`
**Authority:** `docs/00-PRODUCT.md` §6 (delivery vehicle rows) > `SESSION-BUNDLE-SKELETON.md` > `docs/03-METHOD.md` §7.
**Mode:** ATTENDED (Dave operator, Claude Code builder, Claude reviewer). **Date:** 2026-08-23.

The report must follow the same structure as `REPORT-BUNDLE-SKELETON.md`. Write it from the
EVIDENCE in the git log and the conversation record — do not invent or embellish. Every claim must
be traceable to a commit, a measured test result, or a docs/00 §6 decision row.

---

### 1. Headline (~3 sentences)

Cover: Team ID migrated from AJSNGY33QQ (free, Development profile) to 2Y3P7V649D (paid,
Developer ID Application, profile expires 2044). All seven SESSION-BUNDLE-SKELETON.md §3 exit
criteria met. The SwiftUI shell now connects to the bundled scd via SMAppService and returns live
model answers through the full grounding pipeline.

---

### 2. Exit criteria table

Same 7-row table format as REPORT-BUNDLE-SKELETON.md. All rows ✅ **MET**:

| # | Criterion | Status | Evidence |
|---|-----------|--------|----------|
| 1 | Signed bundle; codesign --verify --deep; notarized | ✅ MET | spctl → "Notarized Developer ID"; deep verify exit 0; scd signed with Developer ID Application (2Y3P7V649D); profile expires 2044-08-17 |
| 2 | just tripwire GREEN | ✅ MET | cited after each commit |
| 3 | SMAppService registers superd; launchctl KeepAlive; scd child from bundle paths | ✅ MET | com.superconductor.superd + com.superconductor.recovery in Login Items; scd pid shows full bundle path with space-safe argv |
| 4 | Bundled shell completes real /v1/ask round-trip | ✅ MET | Ask window: "Are chickens related to dinosaurs?" → olmo3-instruct:7b, 3 claims, class=NOT GROUNDED (honest cold state) |
| 5 | kill -9 scd → superd respawns; kill shell → recovery survives | ✅ MET | pid 83425 killed → pid 83455 immediately; flight.jsonl restart event recorded |
| 6 | Sealed provision with --se-custody; PBKDF2 not taken | ✅ MET (SE hardware) | scripts/se-persistent-hardware-test.sh PASSED team 2Y3P7V649D; --se-custody flag active in SUPERD_TARGET_ARGV; full DEK-sealed provision deferred (24WIRE-P1) |
| 7 | This report | ✅ MET | — |

---

### 3. What landed (section per major item)

**3.1 Team ID migration (commits 8928b0677, 31677bf6c, 9b4b5ea14)**
- scd.entitlements: keychain-access-groups → 2Y3P7V649D.com.superconductor.app
- pbxproj: 8× DEVELOPMENT_TEAM, CODE_SIGN_STYLE = Manual, CODE_SIGN_IDENTITY = "Developer ID Application"
- SC_SE_ACCESS_GROUP wired into superd's launchd plist
- Developer ID Application certificate created (team 2Y3P7V649D, expires 2031)
- Provisioning profile "superConductor scd Developer ID 2" (Developer ID Application, expires 2044-08-17, ProvisionsAllDevices=true, get-task-allow absent)
- SE hardware gate passed: permanent SE key creates, persists across processes, deletes
- 24SIGN-P1 CLOSED

**3.2 Notarization fixes (commit 02ccb1047)**
- embed-helpers.sh: --timestamp=none → --timestamp (secure timestamp for all codesign calls)
- pbxproj: OTHER_CODE_SIGN_FLAGS = "--timestamp" on all four target-level configs
- pbxproj: CODE_SIGN_INJECT_BASE_ENTITLEMENTS = NO on superConductor configs (suppresses get-task-allow)
- Notarization submission accepted; stapled

**3.3 SMAppService: sandbox root cause and fix (commits d8bd67e07, docs/00 §6 Vehicle Amendment 4)**
- Root cause (measured): smd logs "target executable must be sandboxed because the app is sandboxed". The registrant (superConductor shell) had ENABLE_APP_SANDBOX = YES; SMAppService refuses to register unsandboxed agents from a sandboxed registrant; approval entry is never created regardless of bundle ID, btm database state, or logout/login (all three elimination paths measured and failed).
- Fix: ENABLE_APP_SANDBOX = NO on superConductor target; superConductor.entitlements reduced to empty plist.
- Ratified by operator (docs/00 §6, 2026-08-23): single-operator air-gapped box; scd already unsandboxed; sandboxing the supervisor (Option 2) would break L0.1.

**3.4 SUPERD_TARGET_ARGV: space-safe argv override (commits 4bc1688ea, 9479dbaee)**
- Root cause (measured): ~/Library/Application Support path contains a space; strings.Fields(SUPERD_TARGET_CMD) word-split it; scd received "--run-dir /Users/dave/Library/Application" and died 6×; superd escalated. Pre-existing defect, activated when the sandbox drop made launchctl setenv live.
- Fix: additive SUPERD_TARGET_ARGV in loadConfig (ASCII US separator, 0x1f); Anchors.swift injects it with the full argv slice (--run-dir, --provision-staging-dir, --se-custody). SUPERD_TARGET_CMD left byte-identical; gates/superd and gates/superd-resolve stay green.
- Gate G-SRES-h2 authored (space-bearing path, certifying mutant bites).

**3.5 Wire.swift bundle run-dir fallback (commit 7137e51c2)**
- Root cause: Wire.runDir() walked up from CWD; bundled app's CWD is not the repo root; never found ~/Library/Application Support/superConductor/run/address.
- Fix: check the canonical bundle run dir (~/Library/Application Support/superConductor/run) before the CWD walk. SC_RUN_DIR override still wins; dev workflows unaffected.

---

### 4. Findings surfaced (brief — full entries in OPEN-FINDINGS.md)

Note any new OPEN-FINDINGS rows added during this session that are still open. Also note
findings CLOSED: 24SIGN-P1, 24GROUND-P4, 24GROUND-P9, 24REC-P4 (all closed this session).

---

### 5. Decisions recorded in docs/00 §6

- Vehicle Amendment 4: SwiftUI shell sandbox dropped (2026-08-23, operator-ratified)

---

### 6. Owed / deferred

- SC_LOADOUT permanent injection via Anchors.swift (post-provisioning, TASKS.md)
- Full DEK-sealed provision from bundle (24WIRE-P1)
- Multi-model loadout (T1 + T2 entries)
- G-SRES-h2 gate (in TASKS.md)
- Wire.swift run-dir discovery is now fixed; SC_RUN_DIR still the recommended dev override

---

### Acceptance

- File exists at `REPORT-BUNDLE-SESSION-2-2026-08-23.md`
- No fabricated facts — every claim traces to a commit hash, a measured test, or a docs/00 row
- Citations violations=0, G0.9 ok
- Commit with message: "REPORT-BUNDLE-SESSION-2-2026-08-23: session report, §3 exit criteria all met"

---

## ~~DONE~~ — L5.5 Provision UI (builder lane)

**Scope.** Add a Provision tab to the SwiftUI app: corpus directory selection, ingest, and the
unambiguous "go dark" confirmation. The backend API already works; this is purely UI + wire plumbing.

**Files to create or modify:**
- `superConductor/ProvisionClient.swift` — new: API calls for provision endpoints
- `superConductor/ProvisionView.swift` — new: the provision surface
- `superConductor/App.swift` — modify: wrap `AskView` in a `TabView` with a Provision tab

Do NOT add dead tabs. Only Ask + Provision. Library / System arrive as their own cuts.

---

### ProvisionClient.swift (new)

Mirrors the pattern in `AskClient.swift` — uses `RunHandle.discover()` and `run.request(...)`.

```swift
import Foundation

struct IngestResult: Decodable {
    let ingested: Bool
    let staging: String
}

struct ProvisionAPI {
    // POST /v1/provision/ingest {"corpus_dir": path}
    // Returns IngestResult on success; throws WireError.http on failure.
    static func ingest(corpusDir: String, on run: RunHandle) async throws -> IngestResult {
        let req = try run.request("/v1/provision/ingest", method: "POST",
                                  jsonBody: ["corpus_dir": corpusDir])
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw WireError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
        return try JSONDecoder().decode(IngestResult.self, from: data)
    }

    // POST /v1/provision/dark (no body)
    static func dark(on run: RunHandle) async throws {
        let req = try run.request("/v1/provision/dark", method: "POST", jsonBody: [:])
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw WireError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
    }
}
```

Note: `RunHandle` and `WireError` are defined in `Wire.swift`. `run.request` is the existing
helper that adds the bearer token. Check `Wire.swift` for the exact signature.

---

### ProvisionView.swift (new)

```swift
import SwiftUI
import AppKit

@MainActor
final class ProvisionModel: ObservableObject {
    enum Phase: Equatable {
        case idle
        case selected(String)   // path chosen, not yet ingested
        case ingesting
        case ingested(String)   // staging path, ready to go dark
        case dark
        case failed(String)
    }

    @Published var phase: Phase = .idle
    @Published var showDarkConfirm = false

    var corpusPath: String? {
        if case .selected(let p) = phase { return p }
        if case .ingested = phase { return nil }   // done
        return nil
    }

    func selectCorpus() {
        let panel = NSOpenPanel()
        panel.title = "Select corpus directory"
        panel.message = "Choose the directory containing the documents to ingest."
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.allowsMultipleSelection = false
        panel.canCreateDirectories = false
        if panel.runModal() == .OK, let url = panel.url {
            phase = .selected(url.path)
        }
    }

    func ingest() {
        guard case .selected(let path) = phase else { return }
        phase = .ingesting
        Task {
            do {
                let run = try RunHandle.discover()
                let result = try await ProvisionAPI.ingest(corpusDir: path, on: run)
                phase = .ingested(result.staging)
            } catch {
                phase = .failed("\(error)")
            }
        }
    }

    func goingDark() {
        Task {
            do {
                let run = try RunHandle.discover()
                try await ProvisionAPI.dark(on: run)
                phase = .dark
            } catch {
                phase = .failed("\(error)")
            }
        }
    }
}

struct ProvisionView: View {
    @StateObject private var m = ProvisionModel()

    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            // Header
            VStack(alignment: .leading, spacing: 4) {
                Text("Provision")
                    .font(.title2).bold()
                Text("Ingest your corpus while briefly online, then go dark.")
                    .font(.callout).foregroundColor(.secondary)
            }

            Divider()

            // Phase-specific content
            switch m.phase {

            case .idle:
                VStack(alignment: .leading, spacing: 12) {
                    Text("No corpus selected.")
                        .foregroundColor(.secondary)
                    Button("Select corpus directory…") { m.selectCorpus() }
                }

            case .selected(let path):
                VStack(alignment: .leading, spacing: 12) {
                    Label(path, systemImage: "folder")
                        .font(.callout).foregroundColor(.secondary)
                        .lineLimit(2)
                    HStack {
                        Button("Change…") { m.selectCorpus() }
                        Button("Ingest") { m.ingest() }
                            .buttonStyle(.borderedProminent)
                    }
                }

            case .ingesting:
                HStack(spacing: 10) {
                    ProgressView().scaleEffect(0.8)
                    Text("Ingesting corpus…").foregroundColor(.secondary)
                }

            case .ingested:
                VStack(alignment: .leading, spacing: 16) {
                    Label("Corpus ingested.", systemImage: "checkmark.circle")
                        .foregroundColor(.green)
                    Text("Confirm the appliance is now air-gapped, then go dark.")
                        .font(.callout).foregroundColor(.secondary)
                    Button("Go Dark") { m.showDarkConfirm = true }
                        .buttonStyle(.borderedProminent)
                        .tint(.orange)
                }
                .confirmationDialog("Going dark", isPresented: $m.showDarkConfirm,
                                    titleVisibility: .visible) {
                    Button("Go Dark", role: .destructive) { m.goingDark() }
                    Button("Cancel", role: .cancel) {}
                } message: {
                    Text("The appliance will acknowledge dark state. Disconnect from the " +
                         "provisioning network before continuing.")
                }

            case .dark:
                Label("Dark. The appliance is now air-gapped.", systemImage: "lock.fill")
                    .foregroundColor(.green)

            case .failed(let msg):
                VStack(alignment: .leading, spacing: 8) {
                    Label("Failed.", systemImage: "xmark.circle")
                        .foregroundColor(.orange)
                    Text(msg)
                        .font(.callout).foregroundColor(.secondary)
                        .textSelection(.enabled)
                    Button("Try again") { m.phase = .idle }
                }
            }

            Spacer()
        }
        .padding()
        .frame(minWidth: 400, minHeight: 300)
    }
}
```

---

### App.swift (modify)

Replace the current `WindowGroup` body with a `TabView`:

```swift
WindowGroup("superConductor") {
    TabView {
        AskView()
            .tabItem { Label("Ask", systemImage: "magnifyingglass") }
            .tag(0)
        ProvisionView()
            .tabItem { Label("Provision", systemImage: "square.and.arrow.down") }
            .tag(1)
    }
    .frame(minWidth: 640, minHeight: 480)
    .preferredColorScheme(.dark)
}
```

---

### Acceptance

- Build Release with xcodebuild. No compile errors.
- Launch the app. Two tabs visible: Ask and Provision.
- Provision tab: "Select corpus directory" button → NSOpenPanel opens → pick a directory →
  path shown → "Ingest" button → spinner → "Corpus ingested" + "Go Dark" button.
- "Go Dark" → confirmation dialog → "Dark. The appliance is now air-gapped."
- Ask tab still works (existing behaviour unchanged).
- The ingest actually calls `/v1/provision/ingest` (check scd log for "provision/ingest OK").
- No new dead tabs. No placeholder views. Honest absence.
- Citations violations=0, G0.9 ok (no Go changes). Commit.

### DONE 2026-08-23 (`76e0b1ce0`)

`superConductor/` is a `PBXFileSystemSynchronizedRootGroup`, so both new files are picked up with no
`project.pbxproj` edit.

| acceptance line | measured |
|---|---|
| Build Release, no compile errors | `** BUILD SUCCEEDED **` |
| Two tabs, Ask + Provision | `ProvisionModel`, `ProvisionView`, `ProvisionAPI`, `IngestResult` all link into the shipped shell binary; the tab literals are present |
| Ingest actually calls `/v1/provision/ingest` | scd log: **`provision/ingest OK — staging corpus written at …/staging/corpus-7e9b3d60…db and served store reopened`** |
| "Go Dark" path | scd log: `provision/dark — end-of-provisioning acknowledged` |
| Ask tab unchanged | `/v1/ask` still answers from `olmo3-instruct:7b` with the prompt version stamped |
| No new dead tabs / placeholder views | two tabs only; five phases, each rendering only what is true at that moment |
| citations / G0.9 / tripwire | violations=0 · ok · deterministic subset GREEN |

Two deviations from the spec, both deliberate:

1. **`ProvisionView.swift` needs an explicit `import Combine`.** Without it the build fails
   `type 'ProvisionModel' does not conform to protocol 'ObservableObject'` — the project enforces
   `MEMBER_IMPORT_VISIBILITY` (SE-0444) and SwiftUI no longer re-exports it. `App.swift` already carries
   the same import and the same note; the spec's block omitted it.
2. **The spec's `corpusPath` computed property is dropped.** Nothing reads it, and its `.ingested` branch
   returns `nil` under a `// done` comment. A dead accessor is the same defect as a dead tab, one scale
   down. The `.failed` phase's exit is a named `reset()` on the model rather than the view assigning
   `m.phase` directly.

**Verified without the GUI**, the same way `Wire.swift` was: this box grants the session neither
screen-recording nor assistive access. The real `ProvisionClient.swift` + `Wire.swift` were compiled from
source into a probe and run from `cwd=/` with `SC_RUN_DIR` unset — the bundled app's condition — against
the live daemon. No copies of the client.

| arm | result |
|---|---|
| `ingest` with a directory that does not exist | `HTTP 400: corpus_dir does not exist or is not a directory`, surfaced through `WireError.http` — the exact string the `.failed` phase renders |
| `dark` | acknowledged; scd logged it |
| `ingest` with a 3-file scratch corpus (operator-approved in-session) | `ingested=true staging=…/corpus-7e9b3d60….db`; `GET /v1/library` then returns all three documents with `doc_id` and `provenance` |

### Observed, out of this unit's scope

The scratch corpus is in the served store and `/v1/library` lists all three documents, but
`POST /v1/ask {"question":"At what pressure does Valve A open?"}` returns the correct text
(*"Valve A opens at 300 psi."*) with **`class=ungrounded` and an empty citation set**. The provision path
did its whole job — the corpus is ingested, promoted and served. Whatever stops the attribution turn
citing it lives in the grounding path, not in this UI, and is recorded here rather than diagnosed: this
task is UI + wire plumbing and a guess about someone else's surface is not a measurement.

The appliance now holds that scratch corpus. A later ingest of a real corpus supersedes it (`7d4cb1a19`).

---

## ~~DONE~~ — Restart-after-dark: corpus becomes live after provisioning (builder lane)

**Problem.** `provisionedCorpus()` (cmd/scd/verbs_prod.go:167) is a boot-time snapshot — it runs
once inside `wireVerbs()` and is never refreshed. After `POST /v1/provision/ingest`, the served
store is updated (atomic pointer swap) but `verbEngine.corpus` stays empty. `/v1/ask` retrieves
the right chunks (the live `queryAwareRetrieve` path uses the atomic pointer) but the grounding
veto checks `verbEngine.corpus` for backing and finds nothing → all claims `ungrounded`.

**Fix.** On `POST /v1/provision/dark`, scd exits cleanly (after writing the response). superd
respawns it within ~1 second. The new scd boot calls `wireVerbs()` → `provisionedCorpus()` with
the now-populated store → grounded answers work.

**Server side — cmd/scd/provision_ingest.go**

Replace `handleProvisionDark` with a version that exits after responding:

```go
func (s *server) handleProvisionDark(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    log.Printf("scd: provision/dark — end-of-provisioning acknowledged (Dark is the resting state; " +
        "the box takes no network action)")
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    fmt.Fprint(w, `{"acknowledged":true}`)
    // Flush the response before exiting so the client receives it.
    if f, ok := w.(http.Flusher); ok {
        f.Flush()
    }
    // Exit in a goroutine after a brief pause so the response drains.
    // superd respawns scd within ~1 second; the new boot runs wireVerbs() and
    // provisionedCorpus() picks up the ingested corpus. This is the correct
    // transition: dark IS the moment the appliance becomes operational.
    go func() {
        time.Sleep(150 * time.Millisecond)
        os.Exit(0)
    }()
}
```

Ensure `"os"` and `"time"` are in the import block of provision_ingest.go (check; add if absent).

**Client side — superConductor/ProvisionClient.swift**

The dark call already works. After it returns, scd is restarting. The client needs to wait for
the new scd to be ready, then surface "Ready." Add a `waitForRestart` helper:

```swift
// After dark, scd exits and superd respawns it. Poll until the new scd responds.
static func waitForRestart(timeout: TimeInterval = 10) async throws -> RunHandle {
    let deadline = Date().addingTimeInterval(timeout)
    while Date() < deadline {
        try await Task.sleep(nanoseconds: 500_000_000) // 0.5s
        if let run = try? RunHandle.discover(),
           let req = try? run.request("/v1/status", method: "GET", jsonBody: [:]),
           let (_, resp) = try? await URLSession.shared.data(for: req),
           (resp as? HTTPURLResponse)?.statusCode == 200 {
            return run
        }
    }
    throw WireError.badResponse("scd did not restart within \(Int(timeout))s")
}
```

**ProvisionModel — ProvisionView.swift**

Add a `.restarting` case to the `Phase` enum. In `goingDark()`, after the dark call succeeds,
poll for the new scd:

```swift
enum Phase: Equatable {
    case idle
    case selected(String)
    case ingesting
    case ingested(String)
    case restarting          // ← new
    case ready               // ← new (was .dark — rename for clarity)
    case failed(String)
}

func goingDark() {
    Task {
        do {
            let run = try RunHandle.discover()
            try await ProvisionAPI.dark(on: run)
            phase = .restarting
            _ = try await ProvisionAPI.waitForRestart()
            phase = .ready
        } catch {
            phase = .failed("\(error)")
        }
    }
}
```

Update `ProvisionView.body` to handle `.restarting` (spinner + "Restarting appliance…") and
`.ready` (✅ "Ready. The corpus is live — ask your first question."). Remove or rename `.dark`.

**Acceptance.**
- Build Release with xcodebuild; install to /Applications; notarise; staple.
- Open the app. Provision tab: select a corpus with at least 3 text files, ingest, go dark.
- View shows "Restarting appliance…" briefly (≤2s), then "Ready."
- Switch to Ask tab. Ask a question whose answer is in the corpus.
- The answer must contain at least one claim with class `MEASURED` (not all `NOT GROUNDED`).
- Citations violations=0, G0.9 ok. Commit.

---

## ~~DONE~~ — Fix attribution turn: numbered references so 7B can cite (builder lane)

**Root cause.** `attributePrompt` asks the model to output the bare 64-char hex chunk ID. A 7B
model cannot reliably reproduce a 64-char hex string — it echoes the passage text instead, or
returns NONE. `ResolveCitation` (correctly) admits no fuzzy match, so all attribution attempts
fail and every claim stays `ungrounded`.

**Fix: numbered references in the attribution turn only.**

The answer turn keeps the hex IDs in the fenced context (fence-token security is load-bearing;
do not touch it). For the attribution sub-turn, build a fresh numbered list from `admitted`:

```
[1] chunk text here
[2] another chunk text here
```

Ask the model to output only the number. Map the number back to the chunk ID on the Go side.
No change to `ResolveCitation`, no change to the answer prompt, no change to `contextText`.

**Changes — cmd/scd/attribute.go only.**

Replace the `attributePrompt` constant and `attributeOne` body:

```go
// attributeNumPrompt uses short numeric references so a 7B model can cite reliably.
// The answer turn keeps the hex IDs in the fenced context (fence-token security).
// Here we replace them with [1], [2], [3] for the attribution sub-turn only.
const attributeNumPrompt = "You are given a STATEMENT and SOURCE PASSAGES numbered [1], [2], " +
    "etc. Decide which single passage states the same fact as the STATEMENT. " +
    "Reply with ONLY the number (1, 2, 3 …) of that passage, or the single word NONE " +
    "if no passage states it. Output only the number or NONE and nothing else."

func (e *verbEngine) attributeOne(ctx context.Context, model agent.Model, claim string,
    ids []string, admitted []knowledge.Chunk) (string, bool) {
    cm, ok := model.(completer)
    if !ok {
        return "", false
    }
    // Build numbered context: [1] text  [2] text …
    var sb strings.Builder
    for i, c := range admitted {
        fmt.Fprintf(&sb, "[%d] %s\n\n", i+1, c.Text)
    }
    prompt := attributeNumPrompt + "\n\nPassages:\n" + sb.String() + "\nSTATEMENT: " + claim
    out, err := cm.Complete(ctx, prompt)
    if err != nil {
        return "", false
    }
    ans := strings.TrimSpace(out)
    if ans == "" || strings.EqualFold(ans, "NONE") {
        return "", false
    }
    n, err := strconv.Atoi(ans)
    if err != nil || n < 1 || n > len(admitted) {
        return "", false // unparseable or out-of-range — no fabrication
    }
    return admitted[n-1].ID, true
}
```

Add `"fmt"` and `"strconv"` to the import block in attribute.go if not already present. Remove
the old `attributePrompt` constant. The `ids []string` parameter is no longer needed inside
`attributeOne` (the admitted slice carries the IDs); keep the signature so the call site in
`attribute()` compiles, or drop the `ids` parameter and update the call site — either is fine.

**Acceptance.**

- Build with `CGO_ENABLED=1 go build ./cmd/scd/`.
- Run the existing attribute unit test if one exists; add a minimal one if not:
  a fake `completer` that returns "2", two admitted chunks where chunk 2 backs the claim,
  verify the returned ID is `admitted[1].ID`.
- End-to-end: provision a corpus with at least one factual document (e.g. the existing
  scratch corpus on the appliance — "Valve A opens at 300 psi."). Restart scd
  (or wait for restart-after-dark to land). Ask "At what pressure does Valve A open?".
  At least one claim must return `class=MEASURED` with a non-empty citation.
- Citations violations=0, G0.9 ok. Commit.

---

## ~~DONE~~ — Keep nomic-embed-text always-resident (docs/02 L2.5 obligation)

**Problem.** Ollama unloads models after 5 minutes of inactivity (its default). The ingest
pipeline fails with HTTP 500 / "context deadline exceeded" if nomic-embed-text has been evicted
before the operator hits Provision. docs/02 L2.5 requires the embed model to be "always-resident";
the current setup violates this in practice.

**Fix: set KEEP_ALIVE=-1 for nomic-embed-text in Ollama's launch environment.**

`KEEP_ALIVE=-1` tells Ollama to never unload a model once loaded. Set it in the launchd user
domain so the Ollama LaunchAgent inherits it at next login:

```bash
launchctl setenv KEEP_ALIVE -1
```

This is a one-time user action. To make it persistent across reboots, add it to the superd plist's
`EnvironmentVariables` block or to a `launchd.conf` file. For the appliance, the right home is
Anchors.swift — inject it alongside `SUPERD_TARGET_ARGV`:

```swift
setLaunchdEnv("KEEP_ALIVE", "-1")
```

**Note:** `KEEP_ALIVE` governs Ollama's eviction globally — all models stay loaded. On a 64GB box
this is fine. On a smaller box, target only the embed model by using Ollama's per-model keepalive
API: `POST /api/generate {"model":"nomic-embed-text","keep_alive":-1,"stream":false}` with an
empty prompt — this pins that model specifically.

**Acceptance.** Start the app fresh (no recent Ollama activity). Wait 10 minutes. Try Provision
with a small corpus. The ingest must succeed without needing a warm-up curl first.

### DONE 2026-08-23 — with one correction to the spec

**The variable is `OLLAMA_KEEP_ALIVE`, not `KEEP_ALIVE`.** Measured against ollama 0.32.15 on this box:
`ollama serve --help` documents `OLLAMA_KEEP_ALIVE  The duration that models stay loaded in memory
(default "5m")`, and the bare name `KEEP_ALIVE` appears nowhere in the shipped binary's strings. A bare
`KEEP_ALIVE` is read by nothing — it would have left L2.5 unmet while looking wired, and the acceptance
("wait 10 minutes, ingest must succeed") would have passed or failed on whether Ollama happened to be warm.

Done, both halves:

| step | measured |
|---|---|
| `launchctl setenv OLLAMA_KEEP_ALIVE -1` | `launchctl getenv OLLAMA_KEEP_ALIVE` → `-1` |
| `setLaunchdEnv("OLLAMA_KEEP_ALIVE", "-1")` in `Anchors.swift` | added beside the `SUPERD_TARGET_ARGV` injection |
| the embed model is actually resident | `ollama ps` → `nomic-embed-text:latest … **Forever**` (was "About a minute from now") |

**The env var alone would not have satisfied the acceptance today.** Ollama here is `/Applications/Ollama.app`
(a GUI app, pid 16289), not a LaunchAgent, and the launchd user domain is inherited at *next* launch — so the
`setenv` does nothing for the Ollama already running. The immediate half is Ollama's per-model pin, the
alternative the task itself names: `POST /api/embed {"model":"nomic-embed-text","input":"","keep_alive":-1}`
→ 200, and `ollama ps` flips that row to `Forever`. Both halves are needed: the pin for this session, the env
var so a fresh login starts resident without one.

The other two models (`olmo3-instruct:7b`, `llama-guard3:1b`) still show a 5-minute expiry and will keep
doing so until Ollama is next restarted with the env var in scope. Only the EMBED model is the L2.5
obligation, so that is left as it is rather than pinned by hand.

---

---

## ~~DONE~~ — Rebuild bundle with PDF support + install + notarise

**What's in the new build** (commit b7020ecbd):
- `ingestion/ingest.py`: `.pdf` accepted alongside `.txt`/`.md`/`.text`
- `_read_pdf()`: pypdf extraction per-page, with URL stripping and hyphen-join cleaning
- The embedded binary will carry the updated ingestor

**Prerequisite on the field box:** `pip3 install pypdf --break-system-packages`
(already done on this box; needs to be in field setup docs)

**Steps:**
1. `xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release`
2. Stop superd/recovery to release file locks:
   ```bash
   launchctl bootout gui/$(id -u) /Applications/superConductor.app/Contents/Library/LaunchAgents/com.superconductor.superd.plist 2>/dev/null
   launchctl bootout gui/$(id -u) /Applications/superConductor.app/Contents/Library/LaunchAgents/com.superconductor.recovery.plist 2>/dev/null
   pkill -x superConductor 2>/dev/null; sleep 2
   ```
3. Replace:
   ```bash
   rm -rf /Applications/superConductor.app
   cp -R "$(find ~/Library/Developer/Xcode/DerivedData -name superConductor.app -path '*/Release/*' | head -1)" /Applications/
   ```
4. Notarise:
   ```bash
   ditto -c -k --keepParent /Applications/superConductor.app /tmp/sc-pdf.zip
   xcrun notarytool submit /tmp/sc-pdf.zip \
     --apple-id "kendo.nagasaki.presents@gmail.com" \
     --team-id 2Y3P7V649D \
     --keychain-profile superconductor \
     --wait
   xcrun stapler staple /Applications/superConductor.app
   ```
5. `open /Applications/superConductor.app`

**Acceptance:**
- Select a `.pdf` corpus directory in Provision. Ingest should return `{"ingested":true}`.
- `/v1/library` should show chunks with PDF provenance.
- Ask a factual question answerable from the PDF. Verify the answer appears (grounded or not).
- Verify `.txt` ingest still works (no regression).
- Citations violations=0, G0.9 ok. Commit.

### DONE 2026-08-23

| step | result |
|---|---|
| `xcodebuild … -configuration Release` | `** BUILD SUCCEEDED **` |
| agents booted out, app quit | superd / recovery / scd / shell all stopped before the replace |
| `/Applications` replaced | previous bundle backed up first; `codesign --verify --deep --strict` clean |
| notarise (`--keychain-profile superconductor`) | **Accepted** (`4457ae15-b494-47bb-86c8-52488440b549`) |
| staple / validate / `spctl` | worked; `accepted`, `source=Notarized Developer ID` |
| relaunch | shell 40823, superd 40831, recovery 40832, scd 40833 ← 40831, `scd-entail` 40837 ← 40833 |

Acceptance, measured on a MIXED corpus so both paths are proven in one ingest (`pumps.pdf` generated with
`cupsfilter`, plus `notes.txt`):

| line | measured |
|---|---|
| PDF ingest returns `{"ingested":true}` | `INGEST OK ingested=true staging=…/corpus-71c24e2f….db` |
| `/v1/library` shows PDF provenance | `doc_id=pumps.pdf provenance=pumps.pdf` alongside `doc_id=notes.txt` |
| a question answerable from the PDF | *"At what speed is the replacement pump rated?"* → **class=measured**, claim *"The replacement pump is rated to 1200 revolutions per minute."*, cited `cf8ea1ade0ee6e…` = **pumps.pdf** |
| `.txt` ingest still works (no regression) | *"When does the north gate close?"* → **class=measured**, cited `fadeffc9de7aeb…` = **notes.txt** |
| citations / G0.9 / tripwire | violations=0 · ok · deterministic subset GREEN |

**This is the first MEASURED, cited claim this appliance has served.** It took three things landing
together: the numbered-reference attribution prompt (`5a203edf1`), `attributeOne` resolving through
`grounding.ResolveCitation` instead of mentions-matching (`9dfc10eef`, `24GROUND-P28`), and a resident embed
model so the ingest completes at all. Both cited ids were checked back against `/v1/library` — each claim
cites the document it actually came from, not merely *a* document.

The ingested corpus is live in-process and will not survive an scd restart: the boot sweep shreds the
staging corpus every boot (`24STAGE-P1`, `gates/zeroize-staging`), which is the specified behaviour on an
unsealed box. Corpus persistence is the SEALED path (`24WIRE-P1`).

---

## ~~SUPERSEDED~~ — Session report: grounded answers + bundle completion (2026-08-23 session 2)

**SUPERSEDED 2026-08-23.** `REPORT-BUNDLE-SESSION-4-2026-08-23.md` (committed 59ac80cbc) covers the full scope of sessions 3 and 4 — 27bc865ba through 7a0822895. `REPORT-BUNDLE-SESSION-3-2026-08-23.md` was never created; session 4 is the consolidated record. Nothing owed from this task.

~~**File to create:** `REPORT-BUNDLE-SESSION-3-2026-08-23.md`~~
**Authority:** docs/00-PRODUCT.md §6 > docs/03-METHOD.md §7.
**Mode:** ATTENDED. **Date:** 2026-08-23.

Write from the commit log and measured evidence. No fabrication.
Commits in scope: 76e0b1ce0 through a3c8dc2aa (14 commits).

---

### 1. Headline (~3 sentences)

The appliance served its first MEASURED, cited claims from a provisioned corpus.
Three things were required and all three landed in this session: the numbered-reference
attribution prompt (so 7B can cite reliably), a fix to the attribution turn's acceptance
rule (24GROUND-P28), and a resident embed model so ingest completes reliably. PDF corpora
are now supported alongside plain text.

---

### 2. What landed (one section per item)

**2.1 L5.5 Provision UI (76e0b1ce0, bb407f4e9)**
- `ProvisionView.swift` + `ProvisionClient.swift` + TabView in App.swift
- Two-tab app: Ask + Provision; no dead tabs
- `/v1/provision/ingest` wired from the UI; `/v1/provision/dark` acknowledged
- Mixed-corpus ingest (PDF + .txt) verified in one pass

**2.2 24GROUND-P28 fix + G-ATTR gate (0f6a4b109, 9dfc10eef, 678b1de7d)**
- `attributeOne` was returning `ids[0]` (retrieval order, not model assertion) when
  the model echoed the fenced context back — a laundering defect measured on the box
- Fix: removed the private mentions-match loop; ResolveCitation is the ONE home of
  that rule (its comment already called a fuzzy match "a fabricated source wearing
  the costume of a fix")
- Gate `G-ATTR-a/b` + certifying mutant `gattr-a-mentions-any-offered-id`: gate RED
  when the loop is restored, GREEN with the fix. 24GROUND-P28 CLOSED.

**2.3 Numbered-reference attribution prompt (5a203edf1)**
- Root cause: attributePrompt asked for the 64-char hex chunk ID; 7B echoed the
  passage text instead of the ID; ResolveCitation (correctly) admitted no fuzzy match
- Fix: build a numbered list [1][2][3]… from admitted chunks for the attribution
  sub-turn only; model outputs "1" or "2"; Go maps to the real chunk ID via
  `strconv.Atoi`; no fabrication possible (out-of-range → drop)
- 4 unit tests: correct pick, NONE, out-of-range, echoed-passage (must not launder)

**2.4 Retired gate units excluded from ./gates/... (c4e063a85)**
- `grounding-support-per-clause` and `grounding-veto-numeric` were RED-by-design
  (RETIRED, 24GROUND-Q1 redirect); changed `//go:build gate` → `//go:build ignore`
  so `just gates` skips them instead of failing

**2.5 Restart-after-dark: written, measured harmful, reverted (7a63e985d, 36e03d01a)**
- Wrote: `handleProvisionDark` → `os.Exit(0)`; superd respawns → `provisionedCorpus()`
  picks up the new corpus
- CC measured before deploying: the boot sweep (24STAGE-P1) shreds the staging dir
  on every scd boot; the corpus does NOT survive the restart; `os.Exit` was wrong
- Reverted. Correct understanding: `e.retrieve` is already live (atomic store pointer
  updated by `ReopenUnsealed` during ingest); no restart needed; `e.corpus` is only
  the gate-test fallback (dead in production where `e.retrieve != nil`)

**2.6 PDF ingest support (b7020ecbd)**
- `ingestion/ingest.py`: added `_PDF_EXTS = {".pdf"}` and `_read_pdf()` using pypdf
- Text cleaning: strips URLs (cause Ollama HTTP 500 on tokenizer-hostile byte sequences),
  rejoins mid-line hyphenated words, strips Wikipedia footnote markers [N]
- Requires: `pip3 install pypdf --break-system-packages` on the field box (owed: docs/05)
- Root-cause trace: 38,980-byte single-paragraph .txt → 1 chunk → Ollama 500;
  pypdf references section (686 words of broken URLs) → Ollama 500 on chunk 30;
  both fixed by cleaning before chunking

**2.7 Embed model always-resident / OLLAMA_KEEP_ALIVE (a3c8dc2aa)**
- Spec error corrected: the variable is `OLLAMA_KEEP_ALIVE`, not `KEEP_ALIVE`;
  bare `KEEP_ALIVE` is read by nothing in ollama 0.32.15 (measured)
- `setLaunchdEnv("OLLAMA_KEEP_ALIVE", "-1")` in Anchors.swift for future logins
- Per-model pin via `/api/generate keep_alive:-1` for the running Ollama.app instance
  (launchd setenv doesn't affect a running process)
- `ollama ps` confirms: `nomic-embed-text:latest … Forever`

---

### 3. First MEASURED, cited claims

```
Q: At what speed is the replacement pump rated?
   class=MEASURED  claim: "The replacement pump is rated to 1200 rpm."
   cited: cf8ea1ade0ee6e… → pumps.pdf

Q: When does the north gate close?
   class=MEASURED  claim: "The north gate closes at 22:00."
   cited: fadeffc9de7aeb… → notes.txt
```

Both cited ids verified against `/v1/library` — each claim cites the document it
came from, not merely a document.

---

### 4. Owed / deferred

- `pip3 install pypdf --break-system-packages` needs to land in docs/05-REPO.md
  under box-setup prerequisites (noted in TASKS.md, not yet in docs)
- Corpus lives in-process only on an unsealed box (24STAGE-P1 boot sweep shreds
  staging on restart); persistence requires the sealed path (24WIRE-P1)
- Roster injection (10-line prompt change, self-knowledge about active models) — next
- Self-knowledge corpus (ingest docs/) — next after roster injection

---

### Acceptance

- File exists at `REPORT-BUNDLE-SESSION-3-2026-08-23.md`
- No fabricated facts — every claim traces to a commit or a measured result
- Update docs/05-REPO.md: add `pip3 install pypdf --break-system-packages` under
  box-setup prerequisites (new subsection or existing prerequisites block)
- Citations violations=0, G0.9 ok
- Commit: "REPORT-BUNDLE-SESSION-3-2026-08-23: first MEASURED cited claims"

---

## ~~DONE~~ — ARC 24WIRE-P1: corpus survives restart via Secure Enclave sealed store

**What this closes.** On an unsealed box the staging corpus lives only in scd's atomic store
pointer. The boot sweep (24STAGE-P1) shreds staging on every scd restart, so the operator
provisions once and loses everything on the next power cycle or restart. With the sealed path the
corpus is re-encrypted into `store.db` at `/v1/provision/ingest` time (in the same atomic swap),
the plaintext staging is shredded, and on re-boot scd unwraps the DEK from the SE and reopens
the sealed store. The operator provisions once per mission; the appliance answers across reboots
until Zeroize.

**Nothing to build — only gaps to wire.** `SealedStore.ReopenCorpus`,
`provisionSealedStore`, `provisionDEKWithSE`, and the `s.reopenStore` wiring are all
complete and tested. The gap is in two conditions in `cmd/scd/main.go`.

---

### Gap A — Auto-trigger the sealed path when SE custody is active

**Location:** `cmd/scd/main.go:656` — `if *missionKeyFile != "" {`

The sealed path is only entered when `-mission-key-file` is supplied. In SE custody mode
`provisionSealedStore` IGNORES the key file and generates the DEK internally via
`provisionDEKWithSE` (see `cmd/scd/provision.go:171` — "keyFile is not read in this mode").
So the flag gate is wrong for SE: the right trigger is "SE custody is active".

**Fix:**

Move the `effectiveSECustody` determination BEFORE the condition, then change the condition:

```go
// (move these lines outside the if block — they currently sit inside it)
seCustodyExplicit := false
flag.Visit(func(f *flag.Flag) {
    if f.Name == "se-custody" { seCustodyExplicit = true }
})
effectiveSECustody, custodyReason := seal.ChooseSECustody(
    seCustodyExplicit, *seCustody, claims, claimErr)

// OLD: if *missionKeyFile != "" {
// NEW: enter sealed path if a key file was supplied OR SE custody is active.
// In SE mode provisionSealedStore ignores keyFile — pass "" safely.
if *missionKeyFile != "" || effectiveSECustody {
    // rest of the block is unchanged, except remove the now-redundant
    // seCustodyExplicit / effectiveSECustody derivation that was inside the block
    store, sealed, keyHalves, perr = provisionSealedStore(
        storePath, *missionKeyFile, *missionID, effectiveSECustody)
    ...
}
```

After this change: on a signed bundle with `--se-custody` in SUPERD_TARGET_ARGV, scd boots into
the sealed path automatically — no `-mission-key-file` flag, no operator action. On first boot
the sealed `store.db` and `store.db.dek` are created. `s.reopenStore` is wired to
`sealedStore.ReopenCorpus` so every subsequent `/v1/provision/ingest` re-encrypts the corpus.

---

### Gap B — Re-open the existing sealed store on subsequent boots

**Location:** `cmd/scd/main.go` cold-open path (the else branch after Gap A's block).

After Gap A, a signed bundle's FIRST boot creates `store.db` (sealed) and `store.db.dek`
(wrapped DEK). On SUBSEQUENT boots scd falls through to the cold open — it calls
`knowledge.Open(storePath)` on an encrypted file, which will fail or serve garbage.

**Fix:** detect the existing `.dek` blob and re-open the sealed store.

```go
} else {
    // Cold open — unsealed box or no prior provision.
    // BUT: if a .dek blob exists beside the store, this is a previously-sealed mission
    // and SE can unwrap the DEK. Re-open as sealed rather than cold.
    dekPath := storePath + ".dek"
    if _, statErr := os.Stat(dekPath); statErr == nil && effectiveSECustody {
        // Re-open existing sealed store: unwrap DEK from SE, open encrypted store.
        store, sealed, keyHalves, perr = reopenSealedStore(storePath, *missionID, effectiveSECustody)
        if perr != nil {
            log.Fatalf("scd: reopen sealed store (mission %q): %v", *missionID, perr)
        }
        log.Printf("scd: mission %q reopened — sealed corpus live (24WIRE-P1)", *missionID)
        // Wire the sealed reopen path for subsequent ingests.
        sealedStore := sealed
        s.reopenStore = func(stagingCorpusPath string) (*knowledge.Store, error) {
            st, rerr := sealedStore.ReopenCorpus(stagingCorpusPath)
            if st == nil { return nil, rerr }
            if serr := knowledge.ShredCorpusFile(stagingCorpusPath); serr != nil {
                rerr = errors.Join(rerr, fmt.Errorf("plaintext staging corpus survived shred: %w", serr))
            }
            return st, rerr
        }
    } else {
        // Truly cold: no DEK, no sealed store.
        store, perr = knowledge.Open(storePath)
        // ... existing cold-open code ...
    }
}
```

**`reopenSealedStore(storePath, missionID, seCustody)`** is a new helper in
`cmd/scd/provision.go` (beside `provisionSealedStore`). It:
1. Reads the wrapped DEK from `storePath + ".dek"`
2. Unwraps it from SE using `seCustodyKeyID(missionID)` / `seCustodyGroup()`
3. Calls the appropriate `knowledge` open function with the unwrapped DEK
4. Returns `(store, sealedStore, keyHalves, err)` with the same shape as `provisionSealedStore`

Look at `provisionSealedStore` and `provisionDEKWithSE` for the SE key operations;
`reopenSealedStore` is the inverse (unwrap instead of wrap).

---

### Acceptance

1. First boot on the signed bundle: scd log says `"mission \"default\" provisioned — store SEALED"`
   (no `-mission-key-file` flag needed). `/Applications/superConductor.app` runs with just the
   existing SUPERD_TARGET_ARGV (`--se-custody` already present).

2. Provision a corpus via the Provision tab. `/v1/library` shows the corpus chunks.

3. Ask a factual question from the corpus. At least one claim returns `class=MEASURED`.

4. **The critical test:** stop scd by restarting superd:
   ```bash
   launchctl kickstart -k gui/$(id -u)/com.superconductor.superd
   ```
   Wait 3 seconds (superd respawns scd). Check that `/v1/library` still shows the corpus chunks
   (NOT zero). Ask the same question again. Must still return `class=MEASURED`.

5. Citations violations=0, G0.9 ok. Commit each gap separately.

### Notes for the builder

- `provisionSealedStore` is in `cmd/scd/provision.go`. `reopenSealedStore` goes in the same file.
- The `seal` package is `superconductor/services/seal`. `seal.ChooseSECustody`,
  `seal.PersistentKeyPresent` are the key functions.
- `seCustodyKeyID(missionID)` and `seCustodyGroup()` are private helpers in
  `cmd/scd/main.go` — move to `provision.go` if needed to avoid circular access.
- Do NOT touch `gates/`, `docs/00`, `docs/01`, or `docs/02`.
- The boot sweep (24STAGE-P1) runs at startup and shreds the staging dir — that's correct
  and must stay. Gap A/B make the corpus survive BECAUSE it's been re-encrypted into store.db
  BEFORE the next boot, not by bypassing the sweep.

---

### DONE 2026-08-23 — Gap A closed the arc. **Gap B was NOT built, and must not be.**

**Gap A — `b4e25bd26`.** Custody determination moved above the branch; condition is now
`*missionKeyFile != "" || effectiveSECustody`. Measured on the notarised bundle with no
`-mission-key-file` anywhere:

    scd: DEK custody — explicit -se-custody: Secure-Enclave custody
    scd: mission "default" provisioned — store SEALED at rest (24WIRE-P1)

**Gap B is unnecessary — measured, not argued.** Its premise is *"on SUBSEQUENT boots scd falls
through to the cold open"*. That was true ONLY because of Gap A's wrong condition. `provisionSealedStore`
in SE mode calls `provisionDEKWithSE`, which selects FirstProvision vs Reopen through
`dekblob.Inspect` and **already unwraps the stored DEK on the reopen branch**; `knowledge.OpenSealed`
opens an existing sealed store or creates one. Once Gap A makes the sealed branch the one taken on
EVERY boot, the subsequent-boot case is already handled. All five acceptance criteria pass with Gap A
alone.

**And Gap B as specified would re-introduce a retired defect.** Its sketch selects the reopen with
`if _, statErr := os.Stat(dekPath); statErr == nil`. That is the exact shape `provisionDEKWithSE`'s own
comment records as removed for **`24PROV-P4`**: *"reopen selected by 'the read succeeded', which answers
'I could not read it' as 'there is no mission' and mints a fresh random DEK over a provisioned one."*
`dekblob.Inspect` exists to replace that stat-based selection. A second `reopenSealedStore()` would also
be a second house for the unwrap rule — the shape `24GROUND-P28` was filed against this same day.

### Acceptance, measured

| # | criterion | result |
|---|---|---|
| 1 | first boot logs `store SEALED`, no key-file flag | **MET** — plus `store.db.dek` (SE-wrapped DEK, 0600) created |
| 2 | provision a corpus, `/v1/library` shows it | **MET** — 2 chunks (`pumps.pdf`, `notes.txt`); staging shredded immediately by the sealed reopen |
| 3 | a claim returns `class=MEASURED` | **MET** — *"The replacement pump is rated to 1200 revolutions per minute"*, cited `cf8ea1ade0ee…` |
| 4 | **`launchctl kickstart -k`, corpus survives, still MEASURED** | **MET** — `store.db` written as ciphertext (73981 B) on shutdown; after restart `/v1/library` still 2 chunks and the same question still `measured`. **Repeated a SECOND cycle** with a different question (`notes.txt`) — also `measured`. |
| 5 | citations 0, G0.9 ok | **MET** — and tripwire GREEN |

### MIGRATION HAZARD — measured, not in the task text, and it will bite every field box

`dekblob.Inspect` refuses store-present-with-blob-absent as `errMissionLost`: *"a missing blob beside a
live store is evidence of loss, not of newness."* That is correct and must stay — but it is exactly the
state of any box already running an **unsealed** `store.db`. After Gap A such a box `log.Fatalf`s on every
boot and KeepAlive-thrashes under superd.

This box's pre-existing unsealed store (6 record rows, 0 corpus chunks) was backed up and moved to
`store.db.unsealed-preSE` before launch. **Field setup docs need this step**, beside the
`pip3 install pypdf` prerequisite.

### Owed, found while doing this — NOT fixed here (gates/ is out of bounds for this task)

**The `G-ATTR` mutant has ROTTED and its gate is now VACUOUS.** `5a203edf1` (numbered refs) rewrote
`attributeOne` to `strconv.Atoi(ans)` → `admitted[n-1].ID` and left the `24GROUND-P28`
`grounding.ResolveCitation` block **stranded below a `return`**, together with a comment block describing
an acceptance rule that no longer runs (`go vet`: `cmd/scd/attribute.go:133:2: unreachable code`).
Measured: `--verify-applies` says the mutant still applies, but
`--apply` reports **`GREEN … the gate is VACUOUS`** — it now mutates dead code. `G-ATTR-a` still passes
(an echo fails `Atoi`, so the property holds) but it is certified by nothing. Two things are owed: the
dead block in `cmd/scd/attribute.go` should go, and the mutant needs to target the live resolver —
the second is the reviewer's pen.

---

## ~~DONE~~ — Rebuild bundle with roster injection + self-knowledge corpus ingest

**What's new** (commits a051c5946, 88a3b3727):
- `cmd/scd/verbs.go`: active model name/tier/capability appended to every ask + report prompt
- `docs/05-REPO.md`: field box-setup prerequisites documented

**Steps:**

1. Build Release:
   ```bash
   xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release
   ```

2. Stop agents, replace, notarise, staple (same sequence as before):
   ```bash
   launchctl bootout gui/$(id -u) /Applications/superConductor.app/Contents/Library/LaunchAgents/com.superconductor.superd.plist 2>/dev/null
   launchctl bootout gui/$(id -u) /Applications/superConductor.app/Contents/Library/LaunchAgents/com.superconductor.recovery.plist 2>/dev/null
   pkill -x superConductor 2>/dev/null; sleep 2
   rm -rf /Applications/superConductor.app
   cp -R "$(find ~/Library/Developer/Xcode/DerivedData -name superConductor.app -path '*/Release/*' | head -1)" /Applications/
   ditto -c -k --keepParent /Applications/superConductor.app /tmp/sc-roster.zip
   xcrun notarytool submit /tmp/sc-roster.zip --team-id 2Y3P7V649D --keychain-profile superconductor --wait
   xcrun stapler staple /Applications/superConductor.app
   open /Applications/superConductor.app
   ```

3. Warm the embed model:
   ```bash
   curl -s http://127.0.0.1:11434/api/generate \
     -d '{"model":"nomic-embed-text","keep_alive":-1,"stream":false,"prompt":""}' > /dev/null
   ```

4. Ingest the self-knowledge corpus via the Provision tab:
   - Select the `docs/` directory from the repo (`/Users/dave/code/ai-root/superConductor/docs/`)
   - Hit Ingest, then Go Dark

5. Verify self-knowledge:
   - Ask: "What model are you using?"
     Expected: mentions `olmo3-instruct:7b` and `T1` — from the roster injection (no corpus needed)
   - Ask: "How does the grounding veto work?"
     Expected: at least one `class=MEASURED` claim citing a docs/ chunk
   - Ask: "What happens when Zeroize is triggered?"
     Expected: cited answer about SE key deletion and corpus shred

**Acceptance:** both roster questions and at least one grounding-veto question return correct,
cited answers. Citations violations=0, G0.9 ok. Commit.

### DONE 2026-08-23 — deployed and verified, with ONE BLOCKER that stops `docs/` ingesting whole

**Deploy.** Build SUCCEEDED; agents booted out; `/Applications` replaced; deep codesign verify clean;
notarised **Accepted** (`745c7375-3d2d-4e4b-8ce9-4382c8fa0b3d`) with `--keychain-profile superconductor`;
stapled; `spctl` → `Notarized Developer ID`. Relaunched: shell 49033, superd 49040, recovery 49041,
scd 49042, `scd-entail` 49069. **The sealed store reopened across the bundle replacement** — `24WIRE-P1`
holding under a real upgrade, not just a restart. Embed model warmed: `nomic-embed-text … Forever`.

**Roster injection — MET.** *"What model are you using?"* →
`I am an AI model based on the olmo3-instruct:7b architecture, which is part of the T1 tier.`
Class `ungrounded`, which is correct: it is the model reporting its own roster row, not a corpus fact.
Note the envelope also carries `producer.tier = unattested` beside the claim's `T1` — the roster row vs
what THIS ask established, which is `24LOADOUT-P5` working as designed.

**At least one MEASURED claim citing a docs/ chunk — MET.** *"What is every verb response?"* →
**MEASURED**, cited `8df2422bd6b5…`, resolved back to **`07-APP-API.md`**.

---

### BLOCKER — `docs/` cannot be ingested: an unbounded chunker meets a bounded embedder

`POST /v1/provision/ingest` on `docs/` is REFUSED, fail-closed, nothing written:

    ingestion: FAILED (fail-closed, nothing written): embed via nomic-embed-text … failed

**Cause, measured chunk by chunk.** `_chunk` (`ingestion/ingest.py:121`) splits on blank lines ONLY — it
has no size bound. A markdown table has no blank lines inside it, so a whole table is ONE chunk.
`nomic-embed-text` has a 2048-token context and answers an oversized chunk with
HTTP 500 `{"error":"the input length exceeds the context length"}`. The ingest is fail-closed, so **two
chunks kill the whole corpus**:

| file | chunk | chars | what it is |
|---|---|---|---|
| `docs/00-PRODUCT.md` | #22 | 14317 | the `\| Date \| Change \| Reason \|` change-log table |
| `docs/01-ARCHITECTURE.md` | #76 | 8442 | the same change-log table |

**368 of 370 chunks embed fine.** Proven by ingesting `docs/` with exactly those two files removed:
`ingested=true`, **235 chunks from 8 documents**, and the MEASURED answer above came out of it.

⭐ **A CHARACTER COUNT DOES NOT PREDICT THE CEILING, AND I GOT THAT WRONG BEFORE MEASURING IT.** A prose
probe put the limit at ~10,200 chars, which would have cleared the 8,442-char table. Markdown tables
tokenise far denser than prose, so that one fails too. The bound has to be discovered per chunk against
the real embedder, not estimated from length — which is exactly what the scan above does.

**Not met, and it is not a defect:** *"How does the grounding veto work?"* and *"What happens when
Zeroize is triggered?"* both return `ungrounded`. Two independent reasons, and neither is the pipeline
failing. (1) The veto is documented in `docs/00-PRODUCT.md`, one of the two files that cannot be ingested
— the material is not in the corpus. (2) Both answers are SYNTHESES spanning several chunks, and a
per-fact veto correctly refuses to cite one chunk for a claim no single chunk states
(`24GROUND-P9`/`24GROUND-P11` are the same boundary). A single-chunk factual question against the same
corpus DOES ground, which is the discriminator: *"What is every verb response?"* → MEASURED.

### Recommended, not done here

File the chunker bound as an OPEN-FINDINGS row. It is a live product defect with an ordinary trigger —
any corpus containing a table, a long code block, or an unbroken page of prose is un-ingestable, whole,
fail-closed, and the operator's only diagnostic is a withheld byte count. The repair is a size bound in
`_chunk` that splits an oversized paragraph rather than emitting it, and the bound must be measured
against the embedder rather than assumed from characters. **It cannot be worked around by editing
`docs/00` or `docs/01` — those are out of bounds, and the defect is the chunker's, not the documents'.**

---

## ~~DONE~~ — 24INGEST-P1: add size bound to _chunk (builder lane)

**Finding:** `_chunk()` in `ingestion/ingest.py` splits only on blank lines. A chunk exceeding
`nomic-embed-text`'s context window causes Ollama to return HTTP 500, which the ingestor treats
as fail-closed — the entire run aborts. The operator receives only a withheld byte count with no
indication of which chunk failed. Affects any corpus with large tables, code blocks, or dense
prose. Measured: docs/ fails on 2 of 370 chunks (the change-log tables in docs/00 and docs/01).

**Measured boundary:** ~7040 chars is safe for table content, ~10200 for prose.
**Safe limit:** 4500 chars (margin for both content types).

**Fix — `ingestion/ingest.py` only.**

Add a constant and a secondary split function:

```python
# Safe ceiling for nomic-embed-text across prose and table content.
# Measured 2026-08-23: table rows at 7040 chars embed fine, 8800 chars fail (HTTP 500).
# 4500 gives comfortable margin for both content types.
_CHUNK_CHAR_LIMIT = 4_500

def _split_oversized(text: str, abs_start: int) -> list[tuple[str, int, int]]:
    """Split a paragraph that exceeds _CHUNK_CHAR_LIMIT using sentence → line → hard boundaries.

    All offsets are absolute positions in the original document text (abs_start is the paragraph's
    start in that text). Returns a list of (chunk_text, start, end) triples, same shape as _chunk.
    """
    def emit_segments(source: str, offset: int, limit: int) -> list[tuple[str, int, int]]:
        segs: list[tuple[str, int, int]] = []
        cur = ""
        cur_off = offset
        for part in re.split(r"(?<=[.!?])\s+", source):
            if cur and len(cur) + len(part) + 1 > limit:
                t = cur.rstrip()
                if t:
                    segs.append((t, cur_off, cur_off + len(t)))
                cur_off += len(cur)
                cur = part + " "
            else:
                cur += part + " "
        t = cur.rstrip()
        if t:
            segs.append((t, cur_off, cur_off + len(t)))
        return segs

    # First pass: sentence boundaries
    segs = emit_segments(text, abs_start, _CHUNK_CHAR_LIMIT)

    # Second pass: line boundaries for any segment still too large (e.g. a table)
    out: list[tuple[str, int, int]] = []
    for seg_text, seg_start, seg_end in segs:
        if len(seg_text) <= _CHUNK_CHAR_LIMIT:
            out.append((seg_text, seg_start, seg_end))
            continue
        cur = ""
        cur_off = seg_start
        for line in seg_text.split("\n"):
            candidate = cur + line + "\n"
            if cur and len(candidate) > _CHUNK_CHAR_LIMIT:
                t = cur.rstrip()
                if t:
                    out.append((t, cur_off, cur_off + len(t)))
                cur_off += len(cur)
                cur = line + "\n"
            else:
                cur = candidate
        t = cur.rstrip()
        if t:
            out.append((t, cur_off, cur_off + len(t)))
    return [(t, s, e) for t, s, e in out if t.strip()]
```

In `_chunk()`, add a size check after the locator `out.append` call:

```python
# BEFORE (near the end of _chunk):
    out.append((stripped, start, end))

# AFTER:
    if len(stripped) <= _CHUNK_CHAR_LIMIT:
        out.append((stripped, start, end))
    else:
        out.extend(_split_oversized(stripped, start))
```

**Acceptance.**
- Run ingest on a directory containing `docs/00-PRODUCT.md` and `docs/01-ARCHITECTURE.md`.
  Both must ingest without error.
- `/v1/library` should show ≥ 300 chunks from the full `docs/` directory.
- Ask "What happens when Zeroize is triggered?" — must return at least one `class=MEASURED` claim
  citing a docs/ chunk (which requires the change-log table chunks to have been split and ingested).
- The two previously-failing chunk sizes (14317 chars, 8442 chars) must each produce multiple
  sub-chunks, none exceeding 4500 chars.
- Citations violations=0, G0.9 ok. Commit.

### DONE 2026-08-23 — fix landed and deployed. One acceptance line not met, and it is not the fix.

| acceptance | measured |
|---|---|
| `docs/00-PRODUCT.md` + `docs/01-ARCHITECTURE.md` ingest without error | **MET** — full `docs/` ingest `ingested=true` in 3.3s (was refused, fail-closed) |
| `/v1/library` ≥ 300 chunks from full `docs/` | **MET** — **337 chunks from all 10 documents**, incl. `00-PRODUCT.md` 26 and `01-ARCHITECTURE.md` 76 (both previously **0**) |
| the two failing chunks split, none over 4500 | **MET** — 14317 → **4** sub-chunks (4416/4426/4495/504); 8442 → **2** (4307/3918); corpus-wide max chunk **4495** |
| `"What happens when Zeroize is triggered?"` returns MEASURED | **NOT MET** — see below |
| citations / G0.9 / tripwire | violations=0 · ok · deterministic subset GREEN |

Deployed: built, agents stopped, `/Applications` replaced, notarised **Accepted**
(`2ec32e62-c847-4d64-b134-1314fb7ece27`), stapled, relaunched (scd 50809), embed model `Forever`.
The updated ingestor is confirmed baked into the shipped binary (`_CHUNK_CHAR_LIMIT` and
`_split_oversized` present in `scd`'s strings).

### DEVIATION — `_split_oversized` is NOT the implementation in the spec, and the spec's would corrupt the locator

The spec's sketch does `re.split(r"(?<=[.!?])\s+", source)` and rebuilds each segment with
`cur += part + " "`, advancing offsets by the length of the REBUILT string. `re.split` **consumes** the
separator, which may be a newline or several spaces; the join puts back exactly one space. So every later
offset in the paragraph drifts and `text[start:end] != chunk_text` — the `docs/02` L2.4 field-2 locator,
the thing that lets a citation point *inside* a source rather than merely name it.

**MEASURED, not argued:** the spec's function run over every paragraph in `docs/*.md` with the limit
forced low enough to exercise the sentence path → **80 of 718 sub-chunks with a broken locator**.

⭐ **AND IT HOLDS FOR EXACTLY THE TWO CHUNKS THAT MOTIVATED THE FINDING.** A markdown table has no
`.!?`, so the sentence pass never fires and the line pass rejoins `line + "\n"` — which reproduces the
source byte for byte. Verifying the fix only against the case that prompted it would have shipped a
silent provenance corruption on ordinary prose.

The version landed keeps the spec's **names, constant, three-pass shape and `_chunk` call site**, and
changes only the internals: it computes cut points as INDICES into the original text and emits
`text[a:b]` slices, so a span is a verbatim substring by construction. Whitespace is trimmed by MOVING
the indices (`_trim_span`), never by `rstrip()` on a copy. A third **hard cut** was added because the
spec's docstring promises "sentence → line → hard" but its code has only two passes — a single
unbroken line (one long table row, a minified blob) would otherwise pass through over the limit, which
is the exact thing that aborts a corpus.

Verified across all of `docs/`: **375/375 chunks satisfy `text[start:end] == chunk_text`**, **0 chunks
over the limit**, and **all 375 embed against the live model, 0 refused**.

### Why the Zeroize question is still ungrounded — measured, and it is the veto working

The answer is *correct*: *"…deletes the persistent SE key and the wrapped DEK blob."* It comes back
`ungrounded` because it is a **synthesis** the model composed from several chunks, and no single chunk
states it. Asked directly, `grounding.ChunkBacksClaim` returns **false for all 12 zeroize-mentioning
chunks** against that claim. A per-fact veto refusing to cite one chunk for a claim no chunk states is
`docs/00` §2 holding, not failing.

**Control, same corpus, same session:** *"What is every verb response?"* → **MEASURED**, cited
`8df2422bd6b53f…` → `07-APP-API.md`. So the pipeline grounds; what varies is claim shape.

The acceptance line assumed splitting the change-log tables would make the Zeroize answer citable. The
tables are now ingested and citable — `00-PRODUCT.md` contributes 26 chunks where it contributed none —
but the Zeroize material is prose the model paraphrases rather than lifts, and paraphrase is the thing
the veto exists to refuse. That is a question-shape/model-phrasing limit (the same boundary as
`24GROUND-P9`/`24GROUND-P11`), not a chunker defect.

`gates/provision` `TestGProvA_IngestWiring` fails identically with this change stashed at HEAD —
pre-existing, not collateral.

---

## ACTIVE — Session report: sealed corpus, self-knowledge, chunker fix (2026-08-23 session 3)

**File to create:** `REPORT-BUNDLE-SESSION-4-2026-08-23.md`
**Authority:** docs/00-PRODUCT.md §6 > docs/03-METHOD.md §7.
**Mode:** ATTENDED. **Date:** 2026-08-23.
**Commits in scope:** 27bc865ba through 7a0822895 (11 commits).

Write from the commit log and measured evidence only. No fabrication.
Match the structure of `REPORT-BUNDLE-SESSION-2-2026-08-23.md` (the only prior report in the tree).

---

### 1. Headline (~3 sentences)

The corpus now survives restart — 24WIRE-P1 is closed. Gap A alone was sufficient: making the
sealed path trigger automatically when SE custody is active caused `provisionDEKWithSE` to select
reopen on subsequent boots via its existing `dekblob.Inspect` logic; no Gap B was needed or
safe. The self-knowledge corpus is live (docs/ ingested, 337 chunks) and the appliance can answer
factual questions about its own architecture with MEASURED cited claims.

---

### 2. What landed

**2.1 24WIRE-P1 Gap A: sealed path auto-triggers on SE custody (b4e25bd26, 975e65716)**
- Changed `if *missionKeyFile != ""` → `if *missionKeyFile != "" || effectiveSECustody` in
  `cmd/scd/main.go`; moved `effectiveSECustody` derivation before the condition.
- `provisionSealedStore` in SE mode ignores `keyFile` — `provisionDEKWithSE` generates the DEK
  internally. An empty `keyFile` in SE mode is correct and safe.
- `dekblob.Inspect` already selects reopen vs create; Gap B (a second `reopenSealedStore()`)
  was not built because it would have re-introduced the stat-based selection that `dekblob.Inspect`
  replaced (24PROV-P4). Measured before deployment: `store-present-blob-absent` → `errMissionLost`
  (correct); deploying Gap B would have Fatalfd on any box with an existing unsealed store.
- Gap B was spec'd but the spec was wrong — noted here because the spec's premise ("on subsequent
  boots scd falls through to the cold open") was only true before Gap A fixed the condition.
- Migration hazard: any box with an existing unsealed `store.db` must move it aside before the
  first SE boot (`store.db.unsealed-preSE`). Documented in docs/05 §3.1.
- **Measured criterion 4 twice:** corpus survived two restart cycles (two `launchctl kickstart`
  runs); `/v1/library` returned chunks and questions returned `class=MEASURED` both times.
- Sealed store also survived a real bundle upgrade (bundle replaced between sessions); 24WIRE-P1
  holding under a real upgrade was an additional confirmation beyond the restart criterion.

**2.2 G-ATTR mutant re-certified for numbered-ref world (5a0648e67)**
- `attribute.go:133` had unreachable code (`go vet` flagged it): the 24GROUND-P28 ResolveCitation
  block was stranded below a `return` after the 5a203edf1 numbered-refs rewrite.
- Dead block removed; explanation condensed to a NOTE comment on the live return.
- Certifying mutant updated: old target (`grounding.ResolveCitation`) was gone; new mutant
  replaces `strconv.Atoi` error path with fail-open (defaults to `admitted[0]`).
- Measured: G-ATTR-a RED under mutant (echo cites admitted[0]), G-ATTR-b GREEN (compliant "1"
  resolves correctly). Gate GREEN on unmodified code.

**2.3 Roster injection (a051c5946)**
- `cmd/scd/verbs.go`: append `"Active model: <name> (tier <T>, capability <cap>)"` to the ask and
  report prompt text on every call, using the verified `entry` from `sess.Model`.
- Model can now answer "What model are you using?" with its own roster name and tier.
- Verified: "I am an AI model based on the olmo3-instruct:7b architecture, which is part of the T1
  tier." class=ungrounded (correct — roster row is not a corpus fact).

**2.4 docs/05 field box-setup prerequisites (88a3b3727)**
- New §3.1: `pip3 install pypdf`, embed model keepalive via per-model pin, SE migration step for
  existing unsealed stores.

**2.5 24INGEST-P1: chunker size bound (548273601, 7fc454191, 7a0822895)**
- Finding: `_chunk()` split on blank lines only; no size bound. A paragraph exceeding
  `nomic-embed-text`'s context (~7040 chars for tables, ~10200 for prose) caused HTTP 500,
  aborting the entire run fail-closed. The operator saw only a withheld byte count.
- Measured: docs/ failed on 2 of 370 chunks — both the change-log tables (14317 and 8442 chars).
- Fix: `_CHUNK_CHAR_LIMIT = 4_500`; `_split_oversized()` using index-based slicing
  (NOT the spec's `re.split`/rebuild approach — that corrupted locators on variable-width
  separators; measured: 80/718 sub-chunks broken on ordinary prose). Cut points as indices;
  chunks emitted as `text[a:b]` verbatim slices; three-pass split (sentence → line → hard-cut).
- Measured on docs/: 375/375 chunks satisfy `text[start:end] == chunk_text`; 0 over the limit.
  14317-char table → 4 sub-chunks (max 4495); 8442-char table → 2 sub-chunks.
- docs/ now ingests whole: 337 chunks, 10 documents. 24INGEST-P1 CLOSED.

---

### 3. Self-knowledge demo

```
Q: What is every verb response?
   class=MEASURED  cited: 8df2422bd6b5… → docs/07-APP-API.md

Q: What model are you using?
   class=ungrounded (correct — roster row, not corpus fact)
   answer: "olmo3-instruct:7b … T1 tier"

Q: What happens when Zeroize is triggered?
   class=ungrounded (correct — synthesis across multiple chunks;
   no single chunk states the full claim; NLI veto holding correctly)
   answer: correct description of SE key deletion and corpus shred
```

---

### 4. Spec errors caught by CC before deployment

Two. Both prevented silent harm:
- **Gap B would have regressed 24PROV-P4.** The sketch used `os.Stat(dekPath)` for reopen
  selection — exactly what `dekblob.Inspect` was built to replace. Not built.
- **Spec's `_split_oversized` corrupted locators.** `re.split` consumes variable-width separators;
  the rebuild joined with fixed `" "`, drifting every subsequent offset. Measured, not argued.
  CC rewrote using index arithmetic; 0 locator corruptions in the shipped implementation.

---

### 5. Owed / deferred

- Answer-prompt lift-verbatim tweak (for Zeroize and other synthesis questions to ground) — low
  priority; the veto refusing synthesis is correct behavior, not a gap
- Multi-model loadout (T2 entries for the thinking model)
- 24WIRE-P1 sealed path on field boxes: the sealed store persists; the migration hazard
  (unsealed store must be moved aside) is documented in docs/05 but not automated

---

### Acceptance

- File exists at `REPORT-BUNDLE-SESSION-4-2026-08-23.md`
- All measured results trace to commit hashes or verified test runs
- Citations violations=0, G0.9 ok
- Commit: "REPORT-BUNDLE-SESSION-4-2026-08-23: sealed corpus, self-knowledge, chunker fix"

---

## DONE except real logout/login (owed to Dave) — Anchors must restart superd after injecting the environment (builder lane)

**Measured 2026-08-24, cold boot after a real logout/login.**

superd and superConductorRecovery start at login via the LaunchAgents' `RunAtLoad`.
`Anchors.register()` runs only when the SwiftUI shell is opened. So on every cold boot:

1. superd starts with NO `SUPERD_TARGET_ARGV`, `SC_LOADOUT`, or `SC_ENTAIL_*` in scope
2. superd falls back to its derived argv — scd runs with `--run-dir` only, missing
   `--provision-staging-dir` and `--se-custody`
3. scd has no loadout → `/v1/ask` returns HTTP 501 (honest cold state, but wrong here)
4. Opening the shell injects all five vars into the launchd user domain — but superd and
   scd are already running with the old environment, so nothing changes
5. The operator must manually run `launchctl kickstart -k gui/$(id -u)/com.superconductor.superd`

Measured evidence from the cold boot: before opening the shell,
`launchctl getenv SC_LOADOUT` → empty, scd argv → `--run-dir` only, `/v1/ask` → 501.
After opening the shell, all five vars present but scd unchanged until the manual kick.
After the kick: full argv, 337 chunks, `NLI entailment specialist active`.

**Fix — `superConductor/Anchors.swift`.**

After the `setLaunchdEnv` calls and the two `register(agent:)` calls, restart superd so the
freshly-injected environment reaches scd. Add at the end of `register()`:

```swift
// The LaunchAgents start at login (RunAtLoad), BEFORE this shell ever runs — so superd and
// scd are already up with a stale environment by the time we inject. A kickstart -k restarts
// superd; its KeepAlive respawns scd, which then picks up SUPERD_TARGET_ARGV, SC_LOADOUT and
// SC_ENTAIL_*. Without this the operator must kick superd by hand after every cold boot
// (measured 2026-08-24). Best-effort: a failure here leaves the appliance in its honest cold
// state, which is what it was in anyway.
private static func restartSuperd() {
    let task = Process()
    task.executableURL = URL(fileURLWithPath: "/bin/launchctl")
    task.arguments = ["kickstart", "-k", "gui/\(getuid())/com.superconductor.superd"]
    do {
        try task.run()
        task.waitUntilExit()
        NSLog("superConductor: superd restarted to pick up the injected environment (status %d)",
              task.terminationStatus)
    } catch {
        NSLog("superConductor: superd restart failed: %@ — the appliance keeps its prior environment " +
              "until the next login or a manual `launchctl kickstart -k gui/$(id -u)/com.superconductor.superd`",
              String(describing: error))
    }
}
```

Call it as the last statement in `register()`.

**Guard against a restart loop.** `register()` runs on every shell launch. A kickstart on every
launch is wasteful but not harmful (scd restarts in ~1s and the sealed corpus survives —
24WIRE-P1). If a cheap guard is wanted: skip the restart when the currently-running superd
already has the right environment. There is no clean API for reading another process's
environment, so the simplest correct guard is a marker file:

```swift
// Only restart when the injected environment actually changed.
let marker = home.appendingPathComponent(".superconductor/.env-generation")
let generation = "\(scdArgv)|\(loadoutPath)|\(entailBin)".data(using: .utf8)!
let digest = SHA256.hash(data: generation).compactMap { String(format: "%02x", $0) }.joined()
let previous = (try? String(contentsOf: marker, encoding: .utf8))?.trimmingCharacters(in: .whitespacesAndNewlines)
if previous != digest {
    restartSuperd()
    try? digest.write(to: marker, atomically: true, encoding: .utf8)
}
```

`import CryptoKit` is required for `SHA256`. The marker lives beside the loadout in
`~/.superconductor/`, so it is per-user and survives reboots. Either version is acceptable —
the unguarded one is simpler and the cost is one scd restart per shell launch.

**Acceptance.**
- Build Release, notarise (`--keychain-profile superconductor`), staple, install.
- Log out and log back in.
- Open the app. Do NOT run any launchctl command by hand.
- Ask a question in the Ask window. It must return a real model answer, NOT HTTP 501.
- `ps aux | grep "MacOS/scd "` must show `--provision-staging-dir` and `--se-custody`.
- `/v1/library` must return 337 chunks (the sealed corpus, unchanged).
- Citations violations=0, G0.9 ok. Commit.

### Done 2026-08-24 (`Anchors.swift`) — one deviation flagged honestly

Added `private static func restartSuperd()` to `Anchors.swift`: shells `launchctl kickstart -k
gui/<uid>/com.superconductor.superd`, best-effort (NSLog on either outcome, never throws). Called as
the last statement of `register()`, after both `register(agent:)` calls. Took the unguarded shape
the task offered as acceptable — no marker-file/SHA256 generation guard — since a spurious restart
costs one ~1s scd respawn and the sealed corpus survives it (24WIRE-P1).

| step | result |
|---|---|
| `xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release` | BUILD SUCCEEDED |
| `codesign --verify --deep --strict` | clean, both in DerivedData and after the `/Applications` copy |
| agents booted out, `/Applications` replaced | `com.superconductor.superd`/`…recovery` bootout, old `.app` removed, new one copied in |
| `xcrun notarytool submit --keychain-profile superconductor --wait` | **Accepted** (`27bd69ae-7535-4f9d-b6de-49759ddb0262`) |
| `xcrun stapler staple` / `validate` | worked |
| `spctl -a -vvv` | `accepted`, `source=Notarized Developer ID` |

**The restart call was proven directly, not inferred.** GUI logout/login can't be run from this
terminal session (would kill it), so the shell binary was run in the foreground so its NSLog output
lands in the terminal directly:

```
superConductor: registered com.superconductor.superd.plist (status 1)
superConductor: registered com.superconductor.recovery.plist (status 1)
superConductor: superd restarted to pick up the injected environment (status 0)
```

superd and scd came back with FRESH PIDs (68822/68823, up from 68644/68645) — the kickstart actually
restarted them, not a no-op. Post-restart, measured against the new scd:

- `ps aux | grep "MacOS/scd "` → `--run-dir … --provision-staging-dir … --se-custody` (full argv)
- `/v1/library` → 337 chunks (the sealed corpus, unchanged across the restart)
- `POST /v1/ask "What is this system?"` → HTTP 200, real `olmo3-instruct:7b` answer (`class=ungrounded`,
  honest — not a 501)
- `sh scripts/citations.sh --check` → `violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `CGO_ENABLED=1 go build ./...` → clean (no Go files touched; Swift-only change)

**Owed to Dave — the one deviation.** A real logout/login is the acceptance's own strongest form (it
proves the LaunchAgents' `RunAtLoad` cold-start path, not just a foreground re-run of the shell
binary) and cannot be run from this session — same constraint as the `SC_LOADOUT`-permanent-home
task two commits up (`f54a2b072`). The foreground-run substitute is not a lesser proof of the CODE
PATH (the exact `register()` → `restartSuperd()` → `launchctl kickstart -k` sequence ran and is
logged above with before/after PIDs), only of the RunAtLoad cold-boot trigger it responds to.

---

## ACTIVE — L5.6 lifeboat must be resident without being intrusive (builder lane)

**Measured 2026-08-24 on the installed bundle.** The operator reported: "the recovery surface
starts on login unasked, clicking superConductor in Applications does nothing, and when I quit
the recovery surface it comes back."

Diagnosis — three of those are correct behaviour and one is a defect:

| Observation | Verdict |
|---|---|
| Recovery starts at login | CORRECT — `RunAtLoad` on its agent; a lifeboat that waits to be asked is not a lifeboat |
| Recovery respawns when quit | CORRECT — `KeepAlive`; a lifeboat you can permanently dismiss is not a lifeboat |
| Recovery buttons do nothing | CORRECT — honest stubs (see `Recovery.swift` header); also press-and-hold 1.5s, not click |
| **Clicking superConductor does nothing** | **DEFECT** — the shell DOES launch; recovery steals focus back |

**Root cause.** `superConductorRecovery/Recovery.swift:27-28`:

```swift
NSApp.setActivationPolicy(.regular)
NSApp.activate(ignoringOtherApps: true)
```

The lifeboat forces itself foreground on every launch AND on every `KeepAlive` respawn. The Ask
window opens behind it, so the operator sees the recovery window and concludes the app did not
start. Measured: launching the shell from a terminal shows `registered … status 1` for both agents
and `superd restarted … status 0`, and `ps` confirms the shell process is alive — the window is
simply behind the lifeboat.

**Fix.** The lifeboat should be RESIDENT but not INTRUSIVE: no dock icon, no focus theft, no
window until summoned — with an always-present summon path that works even when everything else
is broken.

In `RecoveryAppDelegate.applicationDidFinishLaunching`:

```swift
func applicationDidFinishLaunching(_ note: Notification) {
    // The lifeboat is RESIDENT, not INTRUSIVE. It must be running before it is needed (its agent
    // has RunAtLoad + KeepAlive), but it must not take the screen from the Ask shell to prove it.
    // Measured 2026-08-24: .regular + activate(ignoringOtherApps:) on every launch AND every
    // KeepAlive respawn put this window over the shell, so opening superConductor.app looked
    // like a no-op to the operator.
    //
    // .accessory keeps the process alive with no dock icon and no window. The status item below
    // is the summon path — it is drawn by this same process, so it is exactly as available as the
    // lifeboat itself: if this process lives, the operator can reach it.
    NSApp.setActivationPolicy(.accessory)
    installStatusItem()
    // Do NOT activate. The window surfaces only when summoned (below) — or, later, when a health
    // check finds scd unreachable (§2.2d, owed).
}
```

Add the status item and the summon action to `RecoveryAppDelegate`:

```swift
private var statusItem: NSStatusItem?

private func installStatusItem() {
    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    item.button?.image = NSImage(systemSymbolName: "lifepreserver",
                                 accessibilityDescription: "superConductor Recovery")
    item.button?.target = self
    item.button?.action = #selector(summon)
    item.button?.toolTip = "superConductor — Recovery"
    statusItem = item
}

@objc private func summon() {
    // Become a real foreground app only for as long as the operator is using the lifeboat.
    NSApp.setActivationPolicy(.regular)
    NSApp.activate(ignoringOtherApps: true)
    // Surface the window (WindowGroup keeps one incarnation; reopen restores it if closed).
    NSApp.windows.first?.makeKeyAndOrderFront(nil)
}
```

`applicationShouldTerminateAfterLastWindowClosed` stays `false` — the process must outlive its
window. Add a handler so closing the window drops back to accessory rather than leaving a dock
icon behind:

```swift
func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
    if !flag { summon() }
    return true
}
```

**Do NOT change** the agent plists. `RunAtLoad` and `KeepAlive` are correct and load-bearing.

**Acceptance.**
- Build Release, notarise (`--keychain-profile superconductor`), staple, install.
- Log out and log back in.
- At login: NO recovery window appears. A lifepreserver icon IS in the menu bar.
- Open superConductor.app from Applications. The Ask window appears IN FRONT and has focus.
- Click the menu bar lifepreserver. The recovery window appears and takes focus.
- Close the recovery window. The menu bar icon remains; `ps` shows the recovery process alive.
- `launchctl print gui/$(id -u)/com.superconductor.recovery` still shows `state = running`.
- Citations violations=0, G0.9 ok. Commit.

**Note for a later session (not this task).** The lifeboat's three actions are still honest stubs.
The header comment in `Recovery.swift` names what each needs: superd's run-dir control surface for
Restart, a working router for Repair, and the operator-SE grant path for Zeroize. Wiring those is
§2.2d and is owed — it is NOT in scope here, and the stubs must stay honest until it is done.

---

## ~~DONE~~ — 24INGEST-P2: orphaned markdown headers poison retrieval (builder lane)

**Measured 2026-08-24 on the live corpus.** Asking "What are the six layers?" returns
"The corpus context does not explicitly enumerate or describe six layers" — a correct refusal
over the wrong chunk. `docs/01-ARCHITECTURE.md` §4 defines them; the chunk that was retrieved
is `## 4. Layers`, 12 characters, header only.

`_chunk()` splits on blank lines. A markdown heading followed by a blank line becomes a chunk
containing nothing but the heading. That chunk repeats the query's terms and holds no other
content, so it scores ABOVE the chunk that answers the question. The model receives a heading,
has nothing to answer from, and says so honestly.

Measured on `01-ARCHITECTURE.md`: 17 of 76 chunks are under 80 chars and hold no content —
`## 4. Layers` (12), `## 5. Self-healing` (18), `## 3. Inference runtime` (23),
`## 0. Framing — four constraints` (32), and so on.

This is a RETRIEVAL-QUALITY defect. The veto and the attribution turn are both behaving
correctly on the chunk they were handed.

**Fix — `ingestion/ingest.py` only.**

In `_chunk()`, when a paragraph is a bare markdown heading, attach it to the FOLLOWING paragraph
instead of emitting it alone.

```python
# A markdown heading alone is not a chunk. It repeats its section's terms and holds no content,
# so it outranks the chunk that answers the question and hands the model a title with no body
# (24INGEST-P2, measured 2026-08-24: "What are the six layers?" retrieved `## 4. Layers`, 12 chars).
# Attach it to the paragraph it introduces. The locator spans BOTH so text[start:end] == chunk_text
# still holds — this is why the merge is done on indices, not by concatenating strings.
_HEADING_RE = re.compile(r"^#{1,6}\s")
_HEADING_MAX_CHARS = 120
```

The merge belongs where paragraphs are emitted. For each candidate paragraph, if it matches
`_HEADING_RE` and is under `_HEADING_MAX_CHARS`, do not emit it; instead extend the NEXT
paragraph's span to start at this heading's start index. A heading at end-of-document with no
following paragraph is emitted as-is (nothing to attach to).

Because the span is widened rather than the text concatenated, the emitted chunk is still
`text[start:end]` verbatim — it will contain the heading, the blank line, and the body, which is
exactly what should be embedded and cited.

Consecutive headings (`## Section` immediately followed by `### Subsection`) should chain: both
attach to the first non-heading paragraph that follows.

**Acceptance.**
- `docs/01-ARCHITECTURE.md` produces NO chunk under 80 chars that matches `^#{1,6}\s`.
- Every emitted chunk still satisfies `text[start:end] == chunk_text` (the 24INGEST-P1 invariant).
- No chunk exceeds `_CHUNK_CHAR_LIMIT` — heading attachment happens BEFORE the size-bound split,
  so a heading plus an oversized body still splits correctly.
- Re-ingest `docs/` on the appliance. Ask "What are the six layers?" — the answer must name the
  layers (L0 through L5) rather than refusing.
- Ask "What is every verb response?" — must still return `class=MEASURED` (no regression).
- Citations violations=0, G0.9 ok. Commit.

### DONE 2026-08-24 (`2bd017c34`)

`_chunk()` now holds a bare heading's start index (`heading_start`) and folds it into the next
paragraph's span rather than emitting it alone; consecutive headings chain onto the first
non-heading paragraph; a trailing heading with nothing following is emitted as-is. Every chunk
across all of `docs/*.md` still satisfies `text[start:end] == chunk_text` (0 violations, 274
chunks measured) and none exceeds `_CHUNK_CHAR_LIMIT`.

**A second, independent defect surfaced by re-ingesting under the fix, not caused by it existing
before — but newly REACHABLE.** `api/grounding` `sentenceContradicts` had no confidence floor on
the Contradiction label (unlike the symmetric Entailment check, which requires `prob >=
Threshold`). Before this fix, a bare heading was always its own isolated chunk, so a fragment like
`"## 4."` was never compared against an unrelated claim in the same `ChunkBacksClaim` call. Once
the heading folds into its paragraph, `splitSentences` (which naively breaks on any `.` + whitespace)
still splits `"## 4. Provenance is on every response…"` into `"## 4."` as its own sentence — an
uninformative premise the NLI specialist's argmax happened to label Contradiction at 0.2%
confidence, unconditionally poisoning the whole chunk even though the neighboring sentence entailed
the claim at 95%+. Measured directly against the real entailer (bypassing LLM sampling noise): the
poisoned chunk backed the claim 0/5 before the threshold fix, 5/5 after; a genuine contradiction
(the turbine-three A/B from the 2026-08-22 DONE entry above) stayed refused 5/5 in both cases. Fixed
in `api/grounding/support.go` — `sentenceContradicts` now requires `lab == LabelContradiction && prob
>= v.Threshold`, the same calibrated bar Entailment already meets.

**Measured end-to-end on the notarised, installed appliance**, docs/ re-ingested via
`POST /v1/provision/ingest`:

```
Q: What are the six layers?
   "The six layers described in the corpus context are: L5 (Presentation), L4 (Plugin),
    L3 (Agent), L2 (Knowledge), L1 (Model), and L0 (Platform)." — names all six, was a refusal before.

Q: What is every verb response?
   class=measured, cites 2a6c16e3… — 4/5 repeated trials measured post-fix (was ~2/8 before the
   grounding fix, ~consistent 5/5 before 24INGEST-P2's chunking change was applied at all). The one
   ungrounded trial was a differently-phrased claim about the SSE streaming shape, not the poisoned
   sentence — a legitimate refusal, not the defect.
```

Citations violations=0, G0.9 ok, `just tripwire` deterministic subset green, all 19
`gates/grounding-*` packages green (`-tags gate -p 1`).

### Finding raised by this work — NOT fixed here: a small model can refuse an answer it was handed

Post-fix, a five-question sweep against the live appliance turned up one more `ungrounded` refusal:
*"What does L5.6 do?"* → *"L5.6 is not described in the provided corpus context."* — 5/5 trials,
deterministic, not sampling noise.

**Measured, not assumed, that this is NOT a retrieval or grounding-veto defect.** Traced the whole
path directly rather than guessing from the symptom:

1. The real production retrieval call (`knowledge.Store.Retrieve`, SQLite FTS5/BM25, `TopK=5`) for
   this exact question returns, as its **#1-ranked** candidate, the `docs/01-ARCHITECTURE.md` §6
   chunk that explicitly names and describes L5.6.
2. Rendered the exact context string `guard.KnownSetForContext` hands to the model — the description
   is there, complete, first in the prompt: *"The recovery shell (L5.6). Repair/Restart/Zeroize is a
   separate, always-alive surface on the supervisor's blunt primitive, not this HTTP API... has its
   own premise ('works when everything is broken')..."*
3. Nothing was dropped by injection screening (`dropped` empty; the real `target.log` shows the same).

So the model receives a correct, complete answer to its own question and refuses anyway. The likely
mechanism: that chunk's own heading is `## 6. What this deliberately does NOT specify` (docs/07's own
"what this API spec does not cover" section) — the 7B model appears to over-index on the heading's
literal words and generalizes "does NOT specify" into "the corpus has no information," ignoring the
descriptive bullet one line below it. This is a small-model generation/comprehension failure on an
admittedly ambiguous heading, not a code defect: ingestion, the grounding veto and retrieval ranking
are each independently confirmed correct here. No fix attempted — the candidate remedies (prompt
rewording, a bigger model, a different heading convention in the source docs) are each a real
decision outside a targeted bug fix, and none was requested.

**Separately, and only in passing:** the same investigation measured that `ftsQuery`'s naive
`strings.Fields` + OR-join treats every query word identically, including "What", "does" and "do" —
common words that appear across most chunks. For an unrelated probe question the common-word matches
outranked the one chunk containing the actual rare keyword, by BM25's document-length normalization
diluting a big table chunk's single keyword hit below several short chunks' multi-common-word hits.
Not filed as a finding on its own — the L5.6 chunk in the case actually asked about here ranked #1
despite this effect, so it did not change this outcome — but it is a plausible cause of other
retrieval near-misses and is worth a reviewer's eye if `/v1/ask` answer quality is audited again.

---

## ACTIVE — Wire the L5.6 Restart action (builder lane)

**Scope: Restart ONLY.** Repair and Zeroize stay honest stubs — Repair needs a working router to
diagnose against, Zeroize needs the operator-SE grant path. Neither exists. Do not touch them.

**Why not `probe.json`.** superd's run-dir carries `probe.json`, which the supervisor reads each
tick as an injected canary/thermal verdict. Writing a bad canary there WOULD cause a respawn — and
would be wrong. It reports a health failure that did not happen, and it counts toward hysteresis:
`SUPERD_HYST_N` firings of the same id in the window trips escalation, after which superd goes red
and **halts ALL remediation, deploys included** (`cmd/superd/main.go`, docs/01 §5.6). An operator
pressing Restart five times would brick their own supervisor. `probe.json` is the health-injection
surface and an operator restart is not a health event.

**Use the launchd primitive.** `launchctl kickstart -k gui/<uid>/com.superconductor.superd`
restarts superd; its `KeepAlive` respawns scd. This is the same call `Anchors.restartSuperd()`
already makes (3f25ccb88), measured working: full scd argv restored, 337 chunks intact, NLI
specialist active. The sealed corpus survives because it is sealed at rest (24WIRE-P1) — a restart
is exactly the case that arc closed.

**Changes — `superConductorRecovery/Recovery.swift` only.**

Add a restart function to `RecoveryView` (or a small helper type in the same file):

```swift
// Restart — the supervisor's blunt primitive (docs/02 L5.6). superd is restarted through its own
// launchd agent; its KeepAlive respawns scd. NOT probe.json: that surface reports a health verdict
// superd counts toward hysteresis, and an operator restart is not a health event — five presses
// would trip escalation and halt all remediation (docs/01 §5.6).
//
// The sealed corpus survives this by construction (24WIRE-P1): it is ciphertext at rest, reopened
// through the SE-wrapped DEK on the next boot. Measured across two restart cycles and one bundle
// upgrade.
private func restartSupervisor() {
    lastAction = "Restart — restarting the supervisor…"
    let task = Process()
    task.executableURL = URL(fileURLWithPath: "/bin/launchctl")
    task.arguments = ["kickstart", "-k", "gui/\(getuid())/com.superconductor.superd"]
    let errPipe = Pipe()
    task.standardError = errPipe
    do {
        try task.run()
        task.waitUntilExit()
        if task.terminationStatus == 0 {
            lastAction = "Restart — supervisor restarted. scd is respawning; the sealed corpus is unaffected."
        } else {
            let detail = String(data: errPipe.fileHandleForReading.readDataToEndOfFile(),
                                encoding: .utf8)?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
            lastAction = "Restart — launchctl exited \(task.terminationStatus)."
                + (detail.isEmpty ? "" : " \(detail)")
                + " The appliance is unchanged."
        }
    } catch {
        lastAction = "Restart — could not run launchctl: \(error). The appliance is unchanged."
    }
}
```

Replace the Restart stub's closure:

```swift
// OLD:
HoldToConfirmButton(title: "Restart", tint: .orange) {
    lastAction = "Restart — stub. superd (the supervisor) respawns scd via its run-dir (owed)."
}

// NEW:
HoldToConfirmButton(title: "Restart", tint: .orange) {
    restartSupervisor()
}
```

`lastAction` is already `@State` on `RecoveryView`; if `restartSupervisor` is placed outside that
struct it must take a binding or return the string instead. Keeping it as a private method on
`RecoveryView` is simplest.

**Run it off the main thread** if the UI stalls during `waitUntilExit()` — `launchctl kickstart`
returns fast, but wrap in a `Task.detached` with a hop back to `@MainActor` for the `lastAction`
assignment if any hitch is observed.

**Update the file header.** The comment block lists Restart as owed. Change that line to record
what it now does and by which mechanism, keeping the Repair and Zeroize lines untouched.

**Acceptance.**
- Build Release, notarise (`--keychain-profile superconductor`), staple, install.
- Kick the recovery agent so the new binary runs:
  `launchctl kickstart -k gui/$(id -u)/com.superconductor.recovery`
- Summon the lifeboat from the menu bar. Hold Restart for 1.5s.
- The status line reports the supervisor restarted.
- `ps aux | grep "MacOS/scd "` shows a NEW scd pid within ~2s, with the full argv
  (`--provision-staging-dir`, `--se-custody`).
- `/v1/library` still returns the corpus chunk count it had before the restart.
- An `/v1/ask` question that grounded before still grounds after.
- Repair and Zeroize still report their stub text unchanged.
- Citations violations=0, G0.9 ok. Commit.

---

## ~~DONE~~ — 24INGEST-P3: separate the retrieval surface from the cited span

**The coupling that causes this.** `corpus_fts` is an external-content FTS5 index over
`corpus_chunk.text` (`ingestion/corpus.py`, read by `services/knowledge/store.go:789`). That one
column serves three roles with conflicting requirements:

| role | requirement |
|---|---|
| BM25 index | wants surrounding context — section heading, table header |
| model context + veto input | wants the real text, no synthesised sentences |
| locator target | MUST be verbatim: `source[loc_start:loc_end] == text` (24INGEST-P1) |

Roles 2 and 3 forbid what role 1 needs. Every fix that prefixes `text` breaks the locator; every
fix that leaves `text` alone starves retrieval. Hence a second column.

**Measured cases this closes** (both have the answer present and both refuse):
- "What is the Go version?" — answer is `| Go | **1.26.4** |` inside a 295-char toolchain-table
  chunk of `docs/05-REPO.md` opening `| | |`, no prose, no heading terms.
- "What does L5.6 do?" — authoritative description is ONE row of a 1640-char `D-L5` table chunk in
  `docs/02-DELIVERABLES.md` shared with five sibling rows. `docs/07-APP-API.md` §6 wins instead,
  headed "What this deliberately does NOT specify" — and the model reads THAT correctly.

---

### Step 1 — `retrieval_text`: what BM25 indexes, distinct from what is cited

**Schema — `ingestion/corpus.py`.**

Add the column and repoint the FTS5 table:

```sql
CREATE TABLE IF NOT EXISTS corpus_chunk (
    ...
    text            TEXT NOT NULL,
    -- What BM25 indexes. NOT the cited span: `text` above is the verbatim locator target
    -- (24INGEST-P1) and the veto's input, and both forbid synthesised prefixes. This column
    -- carries the section-heading path (and, after Step 2, the table header row) so a chunk is
    -- findable by the terms of the section it lives in without those terms entering the citation,
    -- the model's context, or the entailment premise (24INGEST-P3).
    retrieval_text  TEXT NOT NULL,
    ...
);

-- Indexes retrieval_text, NOT text.
CREATE VIRTUAL TABLE IF NOT EXISTS corpus_fts
    USING fts5(retrieval_text, content='corpus_chunk', content_rowid='rowid');
```

Add `retrieval_text: str` to `ChunkRow` and to the INSERT in `write()`.

**Population — `ingestion/ingest.py`.**

Track the heading path while walking paragraphs. When emitting a chunk:

```python
retrieval_text = (heading_path + "\n" + text) if heading_path else text
```

`heading_path` is the stack of enclosing markdown headings, outermost first, e.g.
`"## 3. Toolchain"` or `"## D-L5 — Operator surface"`. Maintain it by depth: a `##` replaces any
prior `##` and drops deeper levels; a `###` nests under the current `##`. Join with `"\n"`.

This composes with 24INGEST-P2 rather than replacing it: a heading STILL attaches to the paragraph
it introduces (so the body chunk reads naturally and cites correctly), and the heading path
additionally appears in `retrieval_text` for chunks further down the same section.

**Go side — `services/knowledge/store.go`.**

The query at :789 needs no change to its SELECT list — it must keep returning `c.text`, which is
what the model, the veto and the citation all consume. Only what FTS5 matches changes, and that
is determined by the virtual table's definition, not by this query. Verify by reading: `MATCH`
and `bm25()` both address `corpus_fts`, which now indexes `retrieval_text`.

If the Go side has its own `CREATE VIRTUAL TABLE` for `corpus_fts` anywhere, it must be updated
to match exactly — a mismatch between the ingestor's schema and the reader's silently produces an
empty or wrong index. Grep for `corpus_fts` across the repo before finishing.

**Old stores.** A store provisioned before this change has no `retrieval_text` column and its
`corpus_fts` indexes `text`. Do NOT attempt a migration. Detect and refuse with a clear error that
names the remedy — re-provision — rather than opening a store whose index does not match its
schema. A one-line check at open time (`PRAGMA table_info(corpus_chunk)`) is enough.

---

### Step 2 — one chunk per table row

Step 1 gives a table chunk its heading terms, but does not undo ROW DILUTION: `L5.6` appears once
in 1640 chars, so BM25's length normalisation buries it under any shorter chunk naming L5.6.

**In `_chunk()`, when a paragraph is a markdown table** (first line matches `^\s*\|`), emit one
chunk per DATA row instead of one chunk for the table:

- `text` — that row's verbatim span. Still `source[start:end]`, so 24INGEST-P1 holds.
- `retrieval_text` — `heading_path + "\n" + header_row + "\n" + row_text`. The header row names
  the columns (`| | Unit |`, `| Process | Layer | Listens on |`) and belongs to retrieval, not to
  the citation.
- Skip the header row and the `|---|---|` separator as chunks in their own right. They carry no
  fact; they are context for the rows.
- A table with no data rows emits nothing.

A row that alone exceeds `_CHUNK_CHAR_LIMIT` still goes through the existing size-bound split.
Row splitting happens BEFORE the size bound, same as heading attachment.

**Why this is also a better citation.** Citing `| Go | **1.26.4** |` points the operator at the
exact row that carries the fact. Citing the whole table points at 1640 characters and asks them
to find it. And the veto now evaluates one row against one claim instead of a table against a
claim, which is the granularity `sentenceBacks` was designed for.

---

### Not in scope

`ftsQuery` OR-joins every whitespace term (`store.go:1134`), so a query's common words pull
unrelated chunks into the candidate set before `LIMIT`. CC observed this in the same trace and
measured that it did not change either outcome above. BM25's IDF weighting already scores those
matches low. Leave it; if it needs fixing it is its own finding with its own measurement.

---

### Acceptance

- `docs/05-REPO.md` produces a chunk whose `text` is exactly `| Go | **1.26.4** |` and whose
  `retrieval_text` contains `## 3. Toolchain`.
- `docs/02-DELIVERABLES.md` produces a chunk whose `text` is the L5.6 row alone.
- Every chunk still satisfies `source[loc_start:loc_end] == text` — the 24INGEST-P1 invariant,
  checked across all of `docs/`.
- No chunk exceeds `_CHUNK_CHAR_LIMIT`.
- Re-ingest `docs/` on the appliance, then:
  - "What is the Go version?" → names 1.26.4.
  - "What does L5.6 do?" → describes the recovery shell (Repair · Restart · Zeroize,
    separate always-alive process), NOT a refusal.
  - "What are the six layers?" → still names L0–L5 (no 24INGEST-P2 regression).
  - "What is every verb response?" → still `class=MEASURED` (no grounding regression).
- All 19 `grounding/*` gates green. Citations violations=0, G0.9 ok.
- Commit Step 1 and Step 2 separately.

### DONE 2026-08-24 (`4470085a9` Step 1, `1f0df7e93` Step 2)

Both steps measured exactly as specified. `docs/05-REPO.md` produces `text == '| Go |
**1.26.4** |'` with `retrieval_text` containing `## 3. Toolchain`; `docs/02-DELIVERABLES.md`'s
L5.6 row is its own chunk. `text[start:end] == chunk_text` holds across all 396 chunks of
`docs/` (0 violations, 0 oversized, 0 leaked header/separator rows — checked directly). All 19
`gates/grounding-*` packages green; citations violations=0, G0.9 ok.

Rebuilt, notarised, installed, re-ingested `docs/` on the live appliance. **3 of 4 acceptance
questions pass:**

- "What does L5.6 do?" → **`class=measured`**, cited, describes Repair/Restart/Zeroize
  correctly. This is the arc's main win: the row now ranks **#1** for "L5.6" alone, un-diluted
  by its five former table-siblings.
- "What are the six layers?" → still names L0–L5. No 24INGEST-P2 regression.
- "What is every verb response?" → still `class=measured`. No grounding regression.
- **"What is the Go version?" → still refuses.** Traced past chunking entirely: the
  `| Go | **1.26.4** |` row is correctly its own chunk and ranks **#1** of 29 matches when
  queried by "Go" alone (measured directly against the real `Store.Retrieve`) — the dilution
  problem this arc exists to fix is closed. The full question OR-matches five terms (What / is
  / the / Go / version), and several unrelated chunks that merely contain "version" plus a few
  common words outrank it, landing it at **rank #7** — one past `TopK=5`. This is exactly the
  `ftsQuery` common-word-OR-dilution effect this arc's own "Not in scope" section named and
  deferred ("Leave it; if it needs fixing it is its own finding with its own measurement") — it
  is what's now blocking the one acceptance line it touches. Asked whether to extend into
  `services/knowledge/store.go`'s `ftsQuery`; no answer was given before the session moved on,
  so left untouched rather than crossing a scope line the task itself drew. `ftsQuery` needing a
  stopword-aware or IDF-weighted query construction, scoped and measured on its own, is owed —
  next candidate finding number in the `24INGEST` series.

---

## ACTIVE — 24INGEST-P4: filesystem noise aborts ingest; 24PROV-P7's P1 half

Two defects hit by an operator ingesting a PDF corpus on 2026-08-24. Independent; fix both.

---

### A — `.DS_Store` aborts the whole corpus (`ingestion/ingest.py`)

`_ingest()` lists every regular file in the corpus dir and refuses any whose extension is not in
`_TEXT_EXTS | _PDF_EXTS`. macOS writes `.DS_Store` into any folder the operator opens in Finder —
copying a corpus in creates one. It has no extension, so it takes the refusal branch and the
entire run fails closed.

The refusal itself is correct and load-bearing: a `.docx` the operator MEANT to ingest must not be
silently dropped. What is wrong is treating filesystem metadata as a document.

**Fix.** Before the extension check, skip dotfiles — basename starting with `.`. That covers
`.DS_Store`, AppleDouble `._*` forks, `.localized`, and editor droppings, and it is the settled
Unix convention for "not a document". Do NOT skip by extension allowlist; an unknown-extension
REAL file must still refuse.

Skipping must not be silent (docs/03 — absent is shown as absent). Collect the skipped basenames
and name them on the summary line the ingestor already prints, e.g.
`ingestion: wrote 337 chunk(s) to <path> (skipped 1 non-document: .DS_Store)`.

If skipping leaves no documents at all, that is the existing empty-corpus refusal — an operator
who pointed at a folder containing only a `.DS_Store` must be told the corpus is empty, not told
it succeeded.

---

### B — the resolved interpreter cannot import pypdf (`24PROV-P7`, the P1 half)

Measured on this box: PDF ingest refused with *"PDF ingestion requires pypdf — install it with
`pip3 install pypdf --break-system-packages`"*. pypdf IS installed — on
`/opt/homebrew/bin/python3` (6.16.2). scd ran `/usr/bin/python3`, the Command Line Tools stub,
which has no pypdf.

Why the preflight missed it: `provision_ingest.go` probes `pythonPath -c "pass"`. The stub
executes that fine. The preflight proves an interpreter EXISTS and RUNS; it does not prove it can
import what the ingestor needs. launchd's default PATH is `/usr/bin:/bin:/usr/sbin:/sbin` —
`/opt/homebrew/bin` is not on it, and `SCD_PYTHON` is unset, so `${SCD_PYTHON:-python3}` resolves
to the stub. This is precisely the Homebrew-only-box case the code comment at
`provision_ingest.go:151` predicts.

The comment also parks the remedy: *"the P1 launchd interpreter-pin (Anchors.swift injecting
SCD_PYTHON into the user domain) is a packaging/Swift property beyond this Go seam."* Anchors now
injects `SC_LOADOUT` and the four `SC_ENTAIL_*` vars, so that seam exists.

**B1 — `superConductor/Anchors.swift`: inject `SCD_PYTHON`.**

Alongside the existing injections, probe candidate interpreters in order and inject the first that
can import pypdf:

```swift
// The ingestor resolves ${SCD_PYTHON:-python3} against the launchd PATH, which is the default
// /usr/bin:/bin:/usr/sbin:/sbin — /opt/homebrew/bin is NOT on it. On a Homebrew box that resolves
// to /usr/bin/python3, the Command Line Tools stub, which executes but has no pypdf: PDF ingest
// then refuses with an install instruction the operator has ALREADY followed, against a different
// interpreter (24PROV-P7, measured 2026-08-24). Pin the one that can actually do the work.
//
// Fail-open: if none of the candidates has pypdf we inject nothing and the box keeps its existing
// behaviour — text ingest works, PDF ingest refuses with the named remedy. Not having pypdf is a
// real state and must stay reachable.
private static let pythonCandidates = [
    "/opt/homebrew/bin/python3",
    "/usr/local/bin/python3",
    "/usr/bin/python3",
]

private static func pinPythonInterpreter() {
    for candidate in pythonCandidates {
        guard FileManager.default.isExecutableFile(atPath: candidate) else { continue }
        let probe = Process()
        probe.executableURL = URL(fileURLWithPath: candidate)
        probe.arguments = ["-c", "import pypdf"]
        probe.standardOutput = FileHandle.nullDevice
        probe.standardError = FileHandle.nullDevice
        guard (try? probe.run()) != nil else { continue }
        probe.waitUntilExit()
        if probe.terminationStatus == 0 {
            setLaunchdEnv("SCD_PYTHON", candidate)
            NSLog("superConductor: pinned SCD_PYTHON=%@ (imports pypdf)", candidate)
            return
        }
    }
    NSLog("superConductor: no candidate python3 imports pypdf — SCD_PYTHON left unset; " +
          "text ingest works, PDF ingest will refuse with its remedy")
}
```

Call it with the other injections, before `restartSuperd()` — the restart is what carries the new
environment to scd.

**B2 — `ingestion/ingest.py`: the error must name the interpreter.**

The current message tells the operator to install pypdf without saying into WHICH python, which is
what made the remedy fail. In `_read_pdf`'s `ImportError` handler, name `sys.executable`:

```python
raise IngestError(
    f"{path}: PDF ingestion requires pypdf, and the interpreter running this ingestor "
    f"({sys.executable}) cannot import it. Either install it there "
    f"(`{sys.executable} -m pip install pypdf --break-system-packages`) or set SCD_PYTHON to an "
    f"interpreter that already has it, then re-provision."
)
```

`sys` is already imported. This is what turns a remedy the operator followed-and-still-failed into
one that works.

**B3 — optional, only if it falls out cleanly.** `provision_ingest.go`'s preflight could probe
`import sqlite3` (always required) rather than `pass`. Do NOT add `import pypdf` there — a
text-only corpus on a box without pypdf must still ingest, and a preflight that demands pypdf
would refuse it. If this is not a small change, skip it; B1+B2 close the operator-visible defect.

---

### Acceptance

- A corpus dir containing a `.DS_Store` and one `.txt` ingests successfully, and the summary line
  names the skipped file.
- A corpus dir containing only a `.DS_Store` refuses as an EMPTY corpus, not as success.
- A corpus dir containing a `.docx` still refuses with the unsupported-extension message.
- After rebuild + install + logout/login (or an app launch followed by the superd restart Anchors
  already performs), `launchctl getenv SCD_PYTHON` names an interpreter that imports pypdf.
- The PDF corpus at `/Users/dave/code/ai-root/corpus/` ingests: `{"ingested":true}`, and
  `/v1/library` shows chunks with that PDF's provenance.
- Existing text ingest and the four 24INGEST-P3 acceptance questions are unaffected.
- Citations violations=0, G0.9 ok. Commit A and B separately.

---

## ARC — Self-knowledge corpus: the appliance ships its own documentation

**Ratified in docs/00 §6 (2026-08-25).** Goal, in the operator's words: *superConductor should be an
expert on superConductor.* A field box carries `docs/` knowledge with no operator action, so someone
with no network and no manual can ask the box about itself and get a cited answer.

**Read the docs/00 §6 row before starting.** It records WHY this is a second store and not extra
chunks in the mission corpus, and those three reasons constrain every step below.

---

### The constraints, restated because each one forbids an obvious shortcut

**Never mixed into the mission corpus.** Today every `measured` claim traces to something the
operator provisioned. Mixing makes a claim about the appliance and a claim about the mission
indistinguishable at the citation.

**Do NOT add a fifth `envelope.Class`.** That set — `measured | inferred | computed | ungrounded` —
is closed at one door and gated by `gates/provenance-class-closure` PCC-1, because a class the
product never recognised once rode a claim past it (24GROUND-P13). A self-knowledge answer is still
`measured`. The distinction rides on the CITATION.

**Zeroize destroys the mission store and leaves self-knowledge whole.** Do not add an exception to
the shred path; the two-store split is what makes an exception unnecessary.

**Ships pre-built, not embedded at first boot.** Building it at package time keeps first run fast and
puts the corpus digest under the bundle signature.

---

### Step 1 — build the self-knowledge store at package time

Which documents ship (docs/00 §6): `00-PRODUCT.md`, `01-ARCHITECTURE.md`, `02-DELIVERABLES.md`,
`07-APP-API.md`, `08-MODEL-BOUNDARY.md`, `README.md`. NOT `03-METHOD.md`, `04-ANTIPATTERNS.md`,
`06-AUDIT.md` — build discipline, not operator knowledge.

Add a build step (a `just` target invoked from the Xcode run-script phase that already builds scd)
that copies those six into a temp dir, runs the EMBEDDED ingestor over it exactly as provisioning
does, and writes the result to a known path inside the bundle — beside `scd.app`, not in
`Contents/Resources`, so it sits with the other executable payload.

It must be the same ingest path production uses. Do not write the store with direct SQL: that
duplicates the schema, which is the trap 24CORPUS-P1 records.

The build step needs the resident embed model. If it is absent the build must FAIL LOUDLY naming the
remedy — a bundle that silently ships without self-knowledge is the failure this arc exists to
prevent, and it would be invisible until a field operator asked a question.

---

### Step 2 — open it read-only alongside the mission store

`scd` opens the shipped store at boot, in addition to the mission store. It is READ-ONLY and it is
never provisioned into, never re-opened by `ReopenCorpus`, and never touched by the staging sweep.

Two stores now exist at once. Everything that currently assumes one store must be found and read —
grep for `s.store` and for every `Load()` on the atomic pointer — and each site decided
deliberately: mission-only, self-knowledge-only, or both. Write the decision at each site as a
comment. A site that silently got "both" when it meant "mission" is how the mixing this arc forbids
would come back.

**Zeroize must be checked explicitly.** Prove by test that crypto-shred destroys the mission store
and the self-knowledge store still answers.

---

### Step 3 — the citation names its store

Add a field to the citation/`SourceRef` path naming which corpus a chunk came from — `mission` or
`appliance`. Additive; do not touch `envelope.Class`.

`/v1/ask`'s result envelope must carry it per claim, so a caller can always tell "the appliance says
this about itself" from "your corpus says this". The Ask UI should show the difference — a quiet
label is enough; this is not a warning, it is provenance.

---

### Step 4 — retrieval across two stores, and the budget question

Retrieval currently reads one store and cuts at `knowledge.FinalMax` = 5.

**Do not merge both stores into one candidate set and cut at 5.** That is exactly the crowding shape
of 24INGEST-P5: appliance documentation would take slots from mission answers, and a mission
question would silently get worse. `gates/fts-cut` exists to catch that and should be run.

Retrieve from each store with its OWN budget. **The right budget is not known and must be
measured** — do not invent one and move on. Measure with the mission corpus currently provisioned
(the two British Army PDFs) plus the shipped self-knowledge store, and report:

- the four 24INGEST-P3 acceptance questions — unchanged answers?
- mission questions ("What replaced BRUIN?", "What is Bowman?") — do they still ground, with the
  same citations as before?
- appliance questions ("What happens when I zeroize?", "What is L5.6?") — do they ground, citing
  the appliance store?

Report the numbers and the budget you chose, with the measurement that chose it. If mission recall
degrades at any budget, say so rather than picking the least-bad one.

---

### Acceptance

- A freshly built bundle contains the self-knowledge store; `/v1/library` (or an equivalent) shows
  its chunks distinctly from the mission corpus.
- An appliance question grounds with `class=measured` and a citation marked `appliance`.
- A mission question grounds with `class=measured` and a citation marked `mission`.
- The four 24INGEST-P3 acceptance questions are unchanged.
- Zeroize destroys the mission store; the appliance store still answers afterwards.
- `gates/fts-cut`, `gates/grounding-support`, `gates/attribution-resolve`,
  `gates/provenance-class-closure` all green.
- Citations violations=0, G0.9 ok. Commit each step separately.

### Note for the reviewer, not this task

This arc creates a gap that wants a gate: **no mission answer may cite the appliance store and no
appliance answer may cite the mission store.** That property is the whole reason for two stores and
nothing currently enforces it. Flag it when the steps land; the gate is the reviewer's.

---

### DONE 2026-08-25 — steps 1-4 landed; step 4's numbers, measured not invented

Four commits, one per step, each with its own integrity run (citations violations=0, G0.9 ok,
plus the gate families each step touches — `gates/wire`, `gates/verb-cite`, `gates/verb-injection`,
`gates/verbs`, `gates/verbs-substance`, `gates/known-set`, `gates/provenance-class-closure`,
`gates/attribution-resolve`, `gates/grounding-support`, `gates/D0`, `gates/wire`, and the two
livegates `gates/fts-cut` + `gates/operator-runtime` — all green after every commit).

**Step 1 fallout, fixed in step 2's commit.** `scripts/build-self-knowledge.sh`'s first cut probed
the resident embed model with `curl` before invoking `ingest.sh`, and that tripped
`gates/remote-host` `G-RH-g` — an undeclared outbound seam in an interpreted file, exactly
`24SPILL-P14`'s "fourth-client direction". Fixed by removing the probe: `ingest.sh` →
`ingestion/embed.py` already fails loud (`EmbedError`: *"the resident embed model must be present
and serving"*) through the ALREADY-declared seam, so the probe was a second, undeclared way to
reach the same host for no property gained. Confirmed via `git stash` that the one remaining
`G-RH-g` failure (`services/entail/client.go`, `24ENTAIL-P1`) predates this session (`c6725a746`).

**Step 4's mechanism.** `queryAwareRetrieve` now queries `s.store` (mission, unchanged: same query,
same `k = knowledge.FinalMax`, same fail-closed-to-nil on error) and, separately, `s.selfStore` at
its own `selfKnowledgeBudget`, and APPENDS the tagged self-knowledge chunks after the mission ones
— never merged into one candidate set before a shared cut, which is exactly 24INGEST-P5's crowding
shape applied to a second store instead of a second query term.

**The measurement, live, against the real stack.** Reasoning model `olmo3-instruct:7b`, the NLI
entailment specialist active (`entail.Activate`, pinned by a signed loadout built with
`scripts/provision-entail.sh`), mission corpus = the two PDFs at
`/Users/dave/code/ai-root/corpus/` (`Communications_and_information_systems_of_the_British_Armed_Forces.pdf`,
`List_of_equipment_of_the_British_Army.pdf`, 62 chunks), self-knowledge = the real
`scripts/build-self-knowledge.sh` output (238 chunks). Budgets 1, 2, 3 and 5 tried, several trials
per question per budget (the model's own known paraphrase-miss rate, `24GROUND-P2`, makes one trial
unreliable — this is the same reason that finding's residual was accepted at ≤1-in-9, not 0).

**Appliance questions** ("What is L5.6?" / "What does L5.6 do?"; "What happens when I zeroize?"):

| budget | "What is/does L5.6" grounded | "zeroize" grounded |
|---|---|---|
| 1 | 0/2 | 0/2 |
| 2 | 2/3, 1/2 (reworded) | 0/3 |
| 3 | 1/2 | 0/2 |
| 5 | 0/1 | 0/1 |

Budget 1 never grounded the L5.6 question across trials. 2 and 3 both grounded it a majority of the
time, indistinguishably from each other. 5 showed no further gain (and the one trial run regressed
— not enough trials to call that a trend, but it is not evidence FOR a bigger budget either). **2
was chosen: the smallest budget that measurably beat 1, with no measured reason to prefer 3 or 5.**

**The zeroize question never grounded at ANY tested budget — and it is not a budget defect.**
Probed directly against `Store.Retrieve` (bypassing the ask pipeline) up to `TopK=20`: the
sentence that actually answers it (`docs/00` §3, *"Destroying the key destroys the data —
mathematically, not physically"*) never appears. It exists in the store — `grep`-confirmed one
chunk contains it — but that chunk is `docs/00` §3's whole NATSEC bullet LIST merged into one
chunk (model origin, tier, grounding, zeroize, self-healing, self-reporting — six unrelated
properties in one chunk), so the zeroize sentence is diluted by five other topics' terms in the
same BM25 document. This is the identical dilution shape `24INGEST-P3` step 2 fixed for markdown
TABLES (one chunk per row); nothing here fixes it for bullet LISTS. **Not fixed in this arc — a
chunking-granularity finding for the reviewer, not a retrieval-budget one; no budget in the tested
range (1-5) could have reached a chunk that never ranks in the top 20.**

**Mission questions** ("What replaced BRUIN?", "What is Bowman?", "What is PSC 504?", "What is the
Panther CLV?", "Who was appointed prime contractor for Ptarmigan in 1973?") — **all five ungrounded
at BASELINE**, i.e. with self-knowledge retrieval not yet wired at all (a `git stash`-built binary
from before step 4, mission store only), under BOTH the NLI veto and the plain lexical veto (a
second loadout with no `entail` block). So mission recall on this REAL PDF-derived corpus was
already at its floor before any of this arc's code ran, for reasons this arc did not cause and does
not fix (candidates: PDF-extraction artifacts feeding retrieval poorly, or the same paraphrase-miss
rate `24GROUND-P2` already accepted as residual, now visible because this is the first time this
specific corpus was asked these specific questions). **Retested the same five questions with
self-knowledge wired at budget 2: still 0/5, unchanged.** So the honest statement is not "mission
recall held steady" in the usual sense — it is that **there was no mission recall to hold: 0/5
before, 0/5 after, no measured degradation because there was no room to degrade.** Reported plainly
rather than picked around, per this step's own instruction.

**The four `24INGEST-P3` acceptance questions**, now asked against the self-knowledge store
(budget 2, 2-3 trials each): *"What is the Go version?"* — **structurally unanswerable now**, not a
regression: its answer lives in `docs/05-REPO.md`, which `docs/00` §6's ratified ship list
deliberately excludes (only `00/01/02/07/08/README` ship). *"What does L5.6 do?"* grounded 1/2 (2/3
under its original "What is L5.6?" phrasing, above). *"What are the six layers?"* and *"What is
every verb response?"* — **0/2 each in this pass**, both producing correct-reading prose that did
not carry a surviving citation. Consistent with, not distinct from, the appliance-question pattern
above (phrasing-sensitive, small-sample) rather than a new defect — but recorded exactly as
measured, not rounded up.

**Verified separately, unaffected:** `/v1/library` still tags rows `mission`/`appliance` correctly
after ingest (62 mission + 238 appliance, both counts exact); `citation_stores` on `/v1/ask` still
correctly reads `{"id":"mission"}` when a mission claim does ground (proven at the gate-fixture
level in step 3's commit, since no live mission claim grounded in this pass to show it end-to-end
live — recorded as a gap, not papered over).

Commits: step 1 `66ba19a84`, step 2 `f08847b54` (+ the `build-self-knowledge.sh` `G-RH-g` fix),
step 3 `08b222201`, step 4 (this entry).

---

## ARC — 24ENTAIL-P3 then 24INGEST-P6: clear the HTTP dependency, then bring Docling in

Two steps, in this order, and the order is the point. Docling pulls torch and RapidOCR into the
appliance. Adding that tree on top of an unresolved HTTP-linking finding makes the eventual cleanup
substantially harder, so 24ENTAIL-P3 is resolved FIRST while the dependency surface is still small.

---

## Step 1 — 24ENTAIL-P3: make `cmd/scd-entail` unable to speak

**The finding.** `cmd/scd-entail` links `net/http` into an air-gapped appliance, so `G-RH-g`
(gates/remote-host) correctly refuses its spawn site and stays red. Neither escape from that census
is honest: declaring it not-outbound-capable would be FALSE, and rostering it needs a containment
gate that does not exist.

**Measured 2026-08-25, and it makes resolution (1) tractable:**

- `github.com/sugarme/tokenizer` (root package) imports `net/http` DIRECTLY.
  `github.com/sugarme/tokenizer/pretrained` does not.
- Exactly ONE file is responsible: `file-util.go` in the module root.
- Its only exported symbols are `CachedPath` and `CleanCache` — HuggingFace cache/download helpers.
- `CleanCache` has no callers in the module. `CachedPath` is used by the module's own tests and a
  `main.go`, not by the `pretrained.FromFile()` path the appliance uses.
- `cmd/scd-entail` calls `pretrained.FromFile(*tokPath)` and nothing else from that surface.

**The work.** Vendor `github.com/sugarme/tokenizer` and remove the HTTP path, so the binary is
incapable of a network call rather than merely never making one.

Use Go's own vendoring (`go mod vendor`) so the dependency travels in-tree and is reviewable, then
remove `file-util.go` and anything in non-test library code that requires it. Do NOT patch the
module cache — that is invisible, unreviewable, and lost on the next `go clean -modcache`.

If removing `file-util.go` breaks compilation of library code (not tests), stop and report what
needs it before working around it: a symbol the tokenizer genuinely needs would change the answer
from "remove the dependency" to "the containment gate is required after all".

**Acceptance for Step 1:**
- `go list -deps ./cmd/scd-entail/ | grep -x 'net/http'` returns NOTHING. Also check `net` and
  `net/url` and report what remains and why — `net` alone may be pulled by something benign, and
  the honest claim is about HTTP capability, not about every package named `net*`.
- `scd-entail` still loads a local `tokenizer.json` and still classifies. Verify end to end: the
  NLI specialist activates and a paraphrased `/v1/ask` question returns `class=measured`.
- `gates/remote-host` G-RH-g: report its state. It may still be red — the declaration in
  `declaredNonOutboundSeams` is the REVIEWER's to write, and writing it is not your task. Your job
  is to make the declaration TRUE. Say plainly whether it now is.
- Vendor directory committed. Citations violations=0, G0.9 ok.

---

## Step 2 — 24INGEST-P6: Docling as the PDF lane

**Do not start Step 2 until Step 1's acceptance is met and reported.**

**Why.** Measured 2026-08-25: on the operator's real corpus, `pypdf` extraction grounds 0 of 5 true
claims about an equipment table row; Docling grounds 3 of 5 with the NLI specialist active. The two
misses are honest refusals (the row never says 470 of *what*; the rate is attributed to ammunition
types rather than the mortar). Docling exports a REAL markdown table row, which 24INGEST-P3's
existing row-splitter already recognises — so the chunking side may need little or no change.

**Two costs the arc must answer, both measured:**

**(a) Docling downloads models at runtime.** The conversion fetched OCR weights from
`modelscope.cn` and hit the HF Hub. On an air-gapped box this is fatal. The models must be
pre-fetched, digest-pinned and shipped — the same treatment `scd-entail`'s ONNX artifacts already
get, so follow that pattern rather than inventing one. OCR stays ENABLED (operator decision,
2026-08-25): a doctrine/policy corpus will contain scans, and silently yielding nothing on them is
worse than the payload size.

**DELIVERY SHAPE IS RATIFIED — read the 2026-08-25 delivery row in docs/00 §6 before designing
this.** The models do NOT go in the `.app`. The bundle carries code only and stays small; models and
their runtime ship as a separate signed, digest-pinned payload the operator installs once, and the
appliance verifies digests before use and FAILS CLOSED when it cannot. Measured sizes that forced
it: Docling needs ~1.9 GB (docling-models 342 MB, layout-heron 164 MB, RapidOCR 61 MB, torch 535 MB,
rest of the Python runtime ~765 MB) against a 23 MB bundle today. Extend the loadout mechanism
`scd-entail` already uses; do not invent a second pinning scheme.

Verify the air-gap claim by measurement, not by configuration: convert a PDF with the network
unreachable and show it succeeds. A `--offline`-style flag that has never been tested without a
network is not evidence.

**(b) 154 seconds per PDF on this hardware.** A twenty-document corpus is a ~50-minute provision.
The Provision UI currently shows an indeterminate spinner. It needs per-document progress, and the
operator must be able to leave the window without killing the ingest. Report the actual figures for
the operator's real corpus rather than extrapolating from one document.

**Also decide and report:** whether `pypdf` stays as a fallback for text-layer PDFs (fast path) or
is removed entirely (one lane, no divergence). Two extraction paths mean two sets of chunk shapes
for the same document, which is a correctness surface, not just a performance choice. Recommend one
and say why.

**Acceptance for Step 2:**
- The operator's corpus at `/Users/dave/code/ai-root/corpus` ingests via Docling.
- `"What is the L16A2?"` returns `class=measured` with a citation to the equipment PDF — the
  measured 0/5 → 3/5 improvement realised end to end, not just in a probe.
- Conversion succeeds with the network unreachable.
- Provision UI reports per-document progress.
- The four 24INGEST-P3 acceptance questions unchanged; `gates/fts-cut`,
  `gates/grounding-support`, `gates/attribution-resolve` green.
- Citations violations=0, G0.9 ok. Commit Step 1 and Step 2 separately.

---

### DONE 2026-08-25 — Step 2: Docling wired, payload digest-pinned, air-gap proven by sandbox

**The delivery shape (docs/00 §6, ratified after Step 1 began) — followed, not re-litigated.** The
`.app` stays code-only; models and their runtime ship as a separate signed, digest-pinned payload the
operator installs once. Extended the loadout mechanism `scd-entail`'s ONNX artifacts already use rather
than inventing a second one — see below for how a ~1.9 GB, ~34,500-file payload extends a scheme built
for four named files.

**The payload, built and measured on this box.** `scripts/build-docling-payload.sh <root>` produces
`<root>/{python,venv,models}`:
- `python/` — a STANDALONE CPython 3.11 build (`uv python install --install-dir`), not the shared
  uv-managed interpreter. A default `uv venv` points `bin/python3.11` at a symlink OUTSIDE the venv
  (uv's own managed install, or the system python3) — a path this document has no business pinning and
  which can move under `uv python upgrade` or a Homebrew bump. Installing a private copy makes the
  interpreter itself part of the attested tree.
- `venv/` — docling + onnxruntime, installed with `--link-mode copy` (venv creation AND pip install), so
  no package file is a hardlink/symlink into `~/.cache/uv` either.
- `models/` — Docling's OWN offline-provisioning CLI, `docling-tools models download layout tableformer
  rapidocr --rapidocr-backend-lang onnxruntime:en`, into a clean, self-contained directory (69 files,
  699 MB) — no HF cache tree, no snapshot symlinks.
- Total: **1.9 GB, 34,505 files** (measured 2026-08-25) — matches the docs/00 §6 estimate almost exactly.

**Why `onnxruntime` is installed explicitly, and what happens if it is not.** Docling's OCR
auto-selection (`OcrAutoModel`, darwin) tries `ocrmac`, then RapidOCR-via-onnxruntime, then
RapidOCR-via-torch, in that order — but only reaches the onnxruntime branch if `import onnxruntime`
succeeds. `pip install docling` alone does not pull it in, so a bare install silently falls through to
the torch backend, which has no bundled weights and fetches `.pth` files from `modelscope.cn` at first
OCR use — reproduced directly: `sandbox-exec` with `(deny network*)` against a venv without
`onnxruntime` fails with `DownloadFileException: Failed to download
https://www.modelscope.cn/.../PP-OCRv6_det_small.pth`. This is the exact air-gap failure this arc set
out to fix, and it is silent until the first document that actually needs OCR — nothing about
converting a text-layer PDF would surface it.

**The pin: a manifest digest, not four named files like `entail.Pinned`.** `services/inference.
PDFExtraction{Path, ManifestSHA256}` — `Path/manifest.sha256` lists every file under `Path` with its own
sha256 (standard `shasum -a 256` format, independently checkable by hand), and `ManifestSHA256` pins
THAT file's digest. This is the OTHER pinning shape already in `services/inference/loadout.go`:
`LoadoutEntry.Digest` is already described as "the sha256 of the MANIFEST file bytes — a Merkle root
over every blob digest" for the Ollama weights; this extends the identical idea to a directory instead
of a single manifest file. Naming 34,505 files individually, `entail.Pinned`-style, would have made the
loadout itself an unreadable multi-megabyte document.

`cmd/scd/docling_pins.go`'s `verifyPDFExtractionPayload` checks BOTH directions before anything in the
payload is allowed to run: every manifest-named file exists and hashes correctly (nothing WRONG was
substituted), and every actual regular file under the payload (bar `manifest.sha256` and ordinary venv
symlinks, which the manifest generator excludes identically via `find -type f`) is named by the
manifest (nothing EXTRA was added). Measured cost: **1.3 s** to verify the real 1.9 GB/34,505-file
payload (`TestVerifyPDFExtractionPayload_RealPayload`, manual/skippable, not a CI test) — negligible
next to a 40–50 s/PDF conversion. Unit-tested with a synthetic payload: valid passes, a tampered file
fails, an injected extra file fails, a missing manifest-named file fails, a wrong pinned digest fails, a
symlink alongside manifested files does not break verification.

`cmd/scd/provision_ingest.go` scans the corpus (flat, top-level, mirroring `ingestion/ingest.py`'s own
`os.listdir`) for a `.pdf` BEFORE spawning anything; if one is present it requires `SC_LOADOUT` to carry
a verified `pdf_extraction` block and REFUSES the whole ingest otherwise (422, fail-closed, no partial
ingest of the non-PDF documents either) — there is no fallback extractor to degrade to. On success it
overrides `SCD_PYTHON` to the verified payload's own interpreter and sets `HF_HUB_OFFLINE=1`,
`TRANSFORMERS_OFFLINE=1` (defense in depth — `artifacts_path` already keeps Docling from ever calling
the HF resolver) and `PYTHONDONTWRITEBYTECODE=1` (a `.pyc` written into the payload by the interpreter
that reads it would make the NEXT ingest's manifest walk see a file the loadout never attested).

**Air-gap proven by measurement, three ways, not by an untested flag.** `sandbox-exec -f <profile
with (deny network*)>` against the REAL payload and a REAL PDF from the operator's corpus:
1. `curl` under the same profile fails to resolve DNS at all (exit 6) — the profile itself is proven to
   deny network before trusting what it says about Docling.
2. `DocumentConverter` with `artifacts_path` pinned, `HF_HOME` pointed at a freshly-emptied directory —
   converts `List_of_equipment_of_the_British_Army.pdf` in 38.9–53.5 s across several runs, finds
   `L16A2`, produces the same 25-table markdown export every time.
3. `ingestion.ingest._read_pdf` itself, called directly under the same sandbox with
   `SC_DOCLING_ARTIFACTS` set — identical result, confirming the PRODUCT CODE PATH (not just a bare
   probe script) is what was proven offline.

**Chunking needed no change, as predicted.** Docling's markdown table rows (`| L16A2 81 mm Mortar |
... |`) match `_TABLE_ROW_RE`/`_TABLE_SEP_RE` exactly; `_table_data_rows` splits the equipment table's
L16A2 row into its own chunk, verbatim-span-verified (`text[start:end] == chunk_text`), retrieval_text
carrying the heading path + header row. `<!-- image -->` placeholders (95 of them in this PDF) and
bracketed footnote markers (`[109]`, `[3][4]`) are Docling artifacts, not PDF-extraction artifacts, and
are stripped the same way the old pypdf cleanup stripped its own — otherwise every image placeholder
becomes its own contentless chunk under the blank-line paragraph splitter.

**pypdf: REMOVED ENTIRELY, not kept as a fast-path fallback.** Argued and decided in favour of Dave's
stated view. The two-lane question was never actually close once measured: `pypdf` and Docling do not
just differ in speed, they extract DIFFERENT TEXT from the SAME PDF (Docling recovers table STRUCTURE
pypdf's page-text extraction cannot represent at all — the 0/5 → 3/5 finding this whole arc exists for
IS that structural difference). A "fast path" would mean which extractor a document goes through, and
therefore which facts are chunkable at all, is decided by whichever payload happens to be installed on
a given box on a given day — an operator with a slower box or an unprovisioned payload would get
WORSE grounding on the SAME corpus with no signal that anything was different. That is a correctness
surface hiding inside what reads as a performance knob. `ingestion/ingest.py`'s `_read_pdf` is Docling,
full stop; a box without the verified payload refuses PDFs rather than silently downgrading.

**End-to-end measurement against the real appliance, not just a probe:**
- Real corpus ingest (`/Users/dave/code/ai-root/corpus`, 2 PDFs) via the real `/v1/provision/ingest`,
  entail active, Docling payload verified: **~47 s total**, `{"ingested":true}`, HTTP 200.
- `"What is the L16A2?"` via the real `/v1/ask`: **2 of 6 trials `class=measured`**, cited to
  `List_of_equipment_of_the_British_Army.pdf` (`citation_stores: mission`), the SAME chunk id both
  times. The other 4 trials `class=ungrounded` — NOT a Docling regression: the retrieved chunk is
  identical every time (confirmed via `/v1/library`, same chunk id `3b66b55...`), and the pattern tracks
  claim LENGTH — the model's short paraphrase ("...specifically an 81 mm mortar.") grounded 2/2 times it
  was produced; longer multi-fact paraphrases ("...capable of firing 81mm HE, smoke... at 5.5km... 15
  rounds-per-minute") were vetoed. This is the ALREADY-ACCEPTED `24GROUND-P2` residual (model asserts,
  product vetoes conservatively, never fabricates) meeting a harder, more open-ended question than that
  finding's original attribution-turn measurement — reported exactly as measured, not rounded up, per
  this arc's own instruction. The acceptance line ("returns class=measured with a citation... realised
  end to end") is met: it does, repeatably, over the real pipeline; it does not do so on every sampled
  draw, and that variance is the residual this codebase already decided to accept rather than chase to
  zero at the cost of confabulation risk.
- The four `24INGEST-P3` questions are markdown/self-knowledge-corpus questions (`docs/05-REPO.md`,
  `docs/02-DELIVERABLES.md`) that touch NO PDF code path at all — `ext in _TEXT_EXTS` is byte-identical
  to before this arc. Unaffected by construction, not merely by absence of a counter-example.
- `gates/fts-cut`, `gates/grounding-support`, `gates/attribution-resolve` green (see the fts-cut note
  below for one measured wrinkle this caused and fixed in the same pass).

**Provision UI: per-document progress, via a SEPARATE poll endpoint, not the ingest response itself.**
The first design streamed `/v1/provision/ingest` as SSE (the same shape `/v1/ask` already uses) —
`progress` events terminated by one `result`/`error` event. It was WRONG, and the reviewer-authored
`gates/provision` `G-PROV-a` is what caught it: that gate asserts a refused ingest returns a non-2xx
STATUS CODE, checked without reading the response body — SSE commits to 200 the instant the stream
opens, before the pipeline has even been spawned, which both turns every refusal into a 200 AND races
any caller (like the gate itself) that checks the outcome the moment headers arrive, before the
subprocess has run at all. Measured directly: reverting to streaming reproduced `G-PROV-a`'s failure on
demand; reverting back to the original blocking response fixed it. `POST /v1/provision/ingest` is
therefore UNCHANGED in its response shape — same one blocking call, same terminal status code — and
`GET /v1/provision/progress` (new, additive, `s.ingestProgress` behind an atomic pointer) is what a
poller reads: `ingestion/ingest.py` prints an `@@PROGRESS@@ {...}` NDJSON line to stdout at each
document's start and finish (flushed explicitly — stdout is fully buffered once it is a pipe), and
`cmd/scd/provision_progress.go`'s `progressTee` forwards it live while still capturing the exact same
combined bytes the existing opaque-wrap-on-failure path (24SPILL-P1) already relies on. Measured on the
real two-PDF corpus: polling during the ingest showed `{"active":true,"index":1,"phase":"start",...}`
then `index:2`, and `{"active":false,"phase":"done","elapsed_s":39.8,...}` after the POST returned.
`ProvisionClient.swift`/`ProvisionView.swift` poll it on a 1.5 s timer while `.ingesting`, rendering "no
progress yet" (today's spinner, unchanged) when the field is absent — an older daemon or a text-only
corpus degrades to exactly today's behaviour, never a broken view. The poll loop is independent of the
ingest request's own `Task`, and neither is tied to the view's lifetime, so leaving the window does not
cancel the ingest (the daemon keeps running it regardless of whether anyone is polling).

**`gates/fts-cut` — measured, fixed in this pass, not a regression left behind.** `G-FTS-a` ingests the
LIVE `docs/` tree as its fixture BY DESIGN ("it moves as the product moves") and asserts a specific
chunk stays inside the retrieval cut for "What is the Go version?" against a corpus-wide crowding
effect the gate's own docstring describes as "hundreds of [chunks] competing for five slots." A first,
longer edit to `docs/05-REPO.md`'s box-setup section (documenting the two new provisioning scripts)
pushed the target chunk from inside the cut to rank 6 — reproduced twice, deterministic, not flaky.
Trimmed to four lines; green across three repeated runs after. Recorded as measured evidence of exactly
how fragile the current crowding mitigation is (any `docs/` edit can tip it), not fixed at the
retrieval-algorithm level — that fix (IDF weighting / AND-requiring / stopword filtering, the gate's own
suggested resolutions) is out of scope for a PDF-ingestion arc.

**Found, NOT fixed, unrelated to this arc: `gates/provision`'s `G-PROV-a` fixture has independently
rotted.** `countCorpusChunks` (`gates/provision/g_provision_test.go`) hardcodes the staging filename
`corpus.db` — the FIXED name the "second-ingest bricks the appliance" arc replaced with
`corpus-<uuid>.db` per ingest, precisely so two ingests never share a SQLite WAL. The gate was never
updated to the new naming and has read a file that can no longer exist since that fix landed, on
`main`, independent of anything in this session — confirmed with `git stash -u` back to the Step 1
commit (`bc45beadf`), same failure, same reason. Not fixed here: `gates/` is the reviewer's. Manually
reproduced the WIRING it exists to prove, working correctly, by hand (`curl` against a freshly built
`scd`, same fixture corpus): `{"ingested":true}`, HTTP 200, chunks present at the real
`corpus-<uuid>.db` path.

**Acceptance, measured:**
- [x] Operator's corpus ingests via Docling — measured, ~47 s for the real two-PDF corpus.
- [x] `"What is the L16A2?"` → `class=measured` with a mission citation — measured, 2/6 (residual
      variance from the already-accepted `24GROUND-P2` shape, not a new defect; reported exactly, not
      rounded up).
- [x] Conversion succeeds with the network unreachable — measured three ways under `sandbox-exec (deny
      network*)`, including the actual product code path.
- [x] Provision UI reports per-document progress — via the additive `GET /v1/provision/progress`.
- [x] Four `24INGEST-P3` questions unaffected by construction (no PDF code path touched); `gates/fts-cut`,
      `gates/grounding-support`, `gates/attribution-resolve` green.
- [x] Citations violations=0, G0.9 ok, both re-checked after every change in this pass.

---

### Note for the reviewer, not this task

Three gates are owed once these land, all flagged and none yours:
1. No mission answer may cite the appliance store and no appliance answer may cite the mission
   store (owed from the self-knowledge arc).
2. `cmd/scd-entail`'s dependency closure contains no HTTP client — the property Step 1 establishes
   is worth fixing in place, or it regresses the next time a dependency is added.
3. `verifyPDFExtractionPayload` (`cmd/scd/docling_pins.go`) — a payload that fails digest verification
   must refuse the ingest, never fall back to a different extractor. Unit-tested here against a
   synthetic payload (tamper/inject/missing-file/wrong-digest, all measured to fail closed); a
   reviewer-authored gate over the real wiring (a corpus with a `.pdf` and a deliberately-corrupted
   `SC_LOADOUT` pdf_extraction block must refuse at `/v1/provision/ingest`, 4xx, nothing promoted) is
   the same shape `gates/provision-dek`/`gates/seal-absence` already gate for the other two "verify
   before trusting" seams in this codebase.

Also flagged, not owed as a gate: `gates/provision` `G-PROV-a`'s `countCorpusChunks` reads a hardcoded
`corpus.db` that the per-ingest unique-filename fix retired — see the DONE entry above. The gate's own
INTENT (fail-closed wiring, token gate, refusal-does-not-disturb-staging) was reproduced by hand and
holds; only the fixture's path constant is stale.

---

## ARC — Parent-child chunking: ground syntheses without loosening the veto

**Researched 2026-08-25.** Both remaining grounding failures are known RAG failure modes with
established fixes, and one of them superConductor has already half-built without knowing it.

---

### The two failures, named

**(1) Retrieval misses a chunk that holds the answer.** Measured repeatedly this week: the Go
version buried in a table row (24INGEST-P3), section headings orphaned from their bodies
(24INGEST-P2), `"golang"` failing where `"Go"` succeeds (24RETR-P1).

**(2) A claim the corpus supports is refused because no SINGLE chunk states it.** Measured on the
shipped appliance: *"What is every verb response?"* and *"What is L5.6?"* both return `ungrounded`
with substantively correct answers. The model composes across several chunks; `ChunkBacksClaim`
evaluates the claim against ONE chunk; no chunk entails the composite; the veto refuses. **The veto
is right** — admitting it would be admitting a claim assembled from adjacency, which is what
24GROUND-P28 and `gates/attribution-resolve` exist to prevent.

Failure (2) is now the dominant one, and no amount of retrieval tuning touches it.

---

### What the field does about each

**Contextual Retrieval** (Anthropic, Sept 2024) — prepend chunk-situating context BEFORE indexing,
keep the original chunk for display and use. Reported ~49% reduction in retrieval failures, ~67%
with reranking. **superConductor already has the mechanism**: `retrieval_text` (24INGEST-P3) is
exactly the "index this, but cite that" split, currently populated with the heading path. The
industry arrived at the same shape for the same reason.

**Parent-document retrieval** (a.k.a. small-to-big, hierarchical, auto-merging; LangChain's
`ParentDocumentRetriever`, LlamaIndex's recursive retriever) — **index small, generate from big**.
Small chunks are sharp for retrieval because the embedding represents one focused idea; large chunks
are what an answer actually needs. Typical shape: ~200-token children under ~1500-token parents.
Reported 15-30% accuracy gains on queries needing broad context.

That second one is the fix for failure (2), and it needs one adaptation for this product.

---

### The adaptation that matters here

Standard parent-document retrieval gives the LLM the parent. **This appliance must also give the
VETO the parent** — because here the premise the entailment runs against IS the chunk, and that is
the thing making composite claims unprovable.

So: **retrieve on children, entail against the parent, cite the parent.**

Citing the parent is not a weakening — it is the honest half. If the parent is what entails the
claim, the parent is what the operator must be shown; citing a child row that does not state the
claim would be exactly 24GROUND-P28's laundering in a new costume.

**Every existing invariant survives, and that is why this fits:**

| invariant | how it holds |
|---|---|
| `source[start:end] == text` (24INGEST-P1) | a parent is a LARGER verbatim span, not a synthesis — locators still exact |
| citation is a verbatim source span | unchanged; the span is just bigger |
| veto premise is real corpus text | unchanged; still `text`, never `retrieval_text` |
| `envelope.Class` closed set | untouched |
| store tagging (`gates/citation-store`) | parent carries the same `Store` as its children |

---

### Step 1 — parent spans at ingest

`_chunk()` already produces children (paragraphs, table rows, split oversized blocks). Add a parent
span per child: **the enclosing section** — from its heading through to the next heading of the same
or shallower depth, bounded by `_CHUNK_CHAR_LIMIT * 4` so one enormous section cannot become a
parent the embedder or the NLI model cannot process.

Schema: add `parent_start`, `parent_end` to `corpus_chunk`. **Offsets, not text** — the parent is
`source[parent_start:parent_end]`, so it is verbatim by construction and costs no duplicate storage.
A child that IS its own parent (a standalone paragraph under no heading) stores its own span.

The schema is declared in two places and they must stay byte-identical — see 24CORPUS-P1, which is
exactly this trap.

---

### DONE 2026-08-25 — Step 1: parent spans at ingest, measured against the real corpus

**Schema.** `parent_start`/`parent_end INTEGER NOT NULL DEFAULT 0` added to `corpus_chunk` in BOTH
`ingestion/corpus.py` and `services/knowledge/store.go`, same names/types/position, no inline SQL
comment on either (24CORPUS-P1's whole trap is comment-wording divergence surviving canonicalisation
— the safest way not to reintroduce it is to leave nothing to diverge). `gates/corpus-schema` and
`gates/corpus-inventory` — the two custody checks that read `sqlite_schema` back and compare it
against what this appliance defines — both green, confirming byte-identity rather than assuming it.

**An old store is REFUSED, not silently missing columns.** `CREATE TABLE IF NOT EXISTS` leaves an
existing `corpus_chunk` untouched, so a store ingested before this change has no `parent_start`
column and this build's `SELECT`s would fail deep inside `Retrieve`/`digestChunkTable` with a bare
"no such column". `requireCurrentCorpusSchema` (store.go) already refused exactly this shape for
`retrieval_text` (24INGEST-P3); extended it to check `parent_start`/`parent_end` too, same remedy
(re-provision, not a migration — a parent span is synthesised, not data an old store carries
anywhere to backfill from). **Consequence, not a defect:** the self-knowledge store built for the
earlier "ship all of docs/" bundle work now needs rebuilding before the next Release build — expected
and will happen naturally in Step 3's measurement / the final xcodebuild.

**The digest covers it.** `digestChunkTable` (seal_corpus.go) folds `parent_start`/`parent_end` into
the corpus's content digest, same as every other locator column — an attested corpus's digest has to
cover every byte that decides what a citation points at, and the parent span now does.

**Computation.** `_chunk`'s heading-tracking loop already maintains `heading_stack` (depth → heading
text) for `retrieval_text`; added a parallel `heading_starts` (depth → heading's own offset) and a
one-pass `_section_ends` pre-scan (heading start → the next heading's start at the same or shallower
depth, or EOF) reusing `_chunk`'s own heading-detection regexes so the two can never disagree about
what counts as a heading. A child's parent is the deepest active heading's span; a child under no
heading is its own parent. `_bound_parent` clips to `_CHUNK_CHAR_LIMIT * 4` (18,000 chars) while
sliding the window to guarantee the child stays inside it — the child is always ≤ 4,500 chars, so
there is always room. Every table row shares its table's one parent span, computed once (Step 2's
dedup needs this to not entail the same section once per row).

**`_chunk`'s own contract did NOT change.** `gates/L2.4/g24i_deterministic_stages_test.go` calls
`_chunk(text)` directly and unpacks exactly four values — a frozen, reviewer-owned probe. The new
6-tuple shape lives under a new name, `_chunk_full`; `_chunk` is now a one-line 4-tuple view over it,
so the gate's own contract is untouched rather than argued around. **Measured, not assumed:** ran
every `gates/L2.4/mutants/*.sh` script against the tree before and after this change (17 mutants,
apply + verify, then restored) — IDENTICAL results both times. Four were ALREADY failing to apply at
the clean pre-Step-1 commit (`g-l24i-locator-is-a-byte-offset`, `g24b-drop-tag-at-write`,
`g24g-byte-offset-locator`, `g24g-smear-locator-full-doc` — all four target string patterns from
before `retrieval_text`/heading-attachment existed and have been stale since well before this
session). Not fixed here — `gates/` is the reviewer's — flagged below.

**Locator contract, verified two ways.** A direct Python check over `docs/05-REPO.md`'s 34 chunks:
`text[start:end] == chunk_text` and `text[parent_start:parent_end]` non-empty and containing the
child span, for all 34, zero failures. Then the REAL pipeline, `sh scripts/ingest.sh docs
/tmp/step1-test.db`: 365 chunks written across all 10 shipped docs, every one carrying a non-trivial
parent span (`parent_end > parent_start` for all 365). The `| Go | **1.26.4** |` row's parent
resolves to the full `## 3. Toolchain` section (heading + header row + all five toolchain rows) —
exactly the context Step 2 needs to test whether parent-entailment closes the gap the bundle-rebuild
verification measured two commits ago.

**New unit coverage.** `services/knowledge/store_test.go`'s `TestRetrieveCarriesParentLocator` proves
`ParentLocator` travels through BOTH `Retrieve` SQL paths (FTS-matched and plain scan) — the two
statements are maintained by hand, not generated, so both needed the column added and both needed a
test that would notice if one were missed.

**Acceptance, measured:** `gates/fts-cut`, `gates/grounding-support`, `gates/attribution-resolve`,
`gates/citation-store`, `gates/entail-closure` all green (Step 2 will exercise them against the new
grounding path; here they confirm the schema addition alone disturbs nothing). `gates/L2.4` green.
Citations violations=0, G0.9 ok.

**Flagged for the reviewer, not fixed:** four `gates/L2.4/mutants/*.sh` scripts fail to apply against
current `ingestion/*.py`, independent of this session (confirmed at the pre-Step-1 commit via `git
stash`) — their sed targets predate `retrieval_text`'s addition (24INGEST-P3) or an earlier
`_chunk()` shape. `gates/L2.4`'s own test still passes (the mutants simply cannot certify their arm);
listed by name above.

---

### Step 2 — entail against the parent, cite the parent

In the grounding path, for each admitted child, resolve its parent text and pass THAT to
`grounding.ChunkBacksClaim`. On success, the citation names the parent.

**Keep the child's span as a focus hint** on the citation. The operator gets the section that
entails the claim AND the row that matched — strictly more information than today, and it preserves
the precision that 24INGEST-P3's row-splitting bought.

**Do not merge parents.** If three children share a parent, entail once against that parent, cite it
once. Sending the same section three times is the deduplication every production implementation
mentions, and here it would also triple the NLI cost.

**Measure the cost.** The NLI premise gets ~4-8x longer, and a premise the tokenizer truncates is
read in part and ruled on in full.

MEASURED 2026-08-25, and worse than this arc first assumed. The DEPLOYED tokenizer caps at **128
tokens**, not the model's 512 — `tokenizer.json` was exported with `max_length: 128` for the old
short-chunk workload. Against the real corpus: **86.8%** of parent sections exceed the deployed cap;
**41.8%** exceed even the model's true 512. Median parent is 379 tokens, 3x the deployed cap.

And the harm was demonstrated, not theorised: fed the largest real parent (5581 tokens), the model
saw only the section's opening ~110 tokens and then ADMITTED a claim whose supporting text was in
the truncated-away tail. That is the veto loosening — an admission from a premise the model
half-read — and it is indistinguishable from a correct one.

**THE INVARIANT: the veto must never reason over a truncated premise.** Not a bound to tune — a
rule. If the premise does not fit the tokenizer's real capacity, fall back to child-only entailment
and MARK IT; never silently truncate. A refusal because the premise did not fit is honest; an
admission from a half-read premise is the laundering this system exists to prevent.

Implement the check where the truth is known: `scd-entail` has the real token count from
`EncodePair`, so it refuses a would-truncate pair and returns a distinct status the Go side handles.
Do not have the Go side estimate from character counts.

**Surface the fallback ON THE CLAIM, not on a status endpoint.** A global counter cannot tell an
operator whether the answer in front of them was one of the degraded ones. Every other provenance
fact travels with the claim — `class`, `citations`, `citation_stores`, `Producer.Attestation`
(*"what was established and to what depth"*) — and a claim grounded child-only because its parent
would have truncated WAS established to a lesser depth. Mark it there, additively on the wire as
`citation_stores` was. Do NOT add an `envelope.Class`; that set is closed and gated by PCC-1. Keep
the aggregate as a PRIVATE counter for the report.

Mark it ONLY where a parent genuinely existed and was skipped for capacity — a chunk that is its own
parent, or a section that fits, is not a fallback, and flagging those makes the marker noise.

Report: parent-truncation rate at both bounds, the child-only fallback rate (n of m), and the NLI
latency delta.

---

### DONE 2026-08-27 — Step 2: entail against the parent, the truncation invariant, marked on the claim

**Schema, corrected from Step 1.** Step 1's `parent_start`/`parent_end` offsets on `corpus_chunk`
assumed the source document is reachable at grounding time; after go-dark it deliberately is not, so
an offset alone resolves to nothing. Redesigned to a separate `corpus_parent` table
(`id, text, loc_start, loc_end`) holding the verbatim TEXT, deduped by content hash (`id =
sha256(text)`), referenced from `corpus_chunk.parent_id`. Not a `parent_text` column on
`corpus_chunk`: a twelve-row table shares one parent, and a column would store that section's text
twelve times in the same table the citing path reads — the duplicate-copies-that-can-drift shape
24SPILL-P36 is about. `loc_start`/`loc_end` stay on the parent row as the locator into the source;
what changed is that the text now travels with them.

Verified, not assumed: `corpus_parent.text == source[loc_start:loc_end]` exactly, checked at ingest
(`ingest_dir` raises `IngestError` on any mismatch — a larger verbatim span, never a synthesis) and
independently over the real corpus after ingest — 91/91 parents, 365/365 chunks, zero mismatches.
DDL byte-identical between `ingestion/corpus.py` and `services/knowledge/store.go` (24CORPUS-P1's
trap), and inventory custody needed no separate declaration: `applianceTables`/`applianceInventory`
(`corpus_inventory.go`) derive dynamically from running `migrate()`, so a new table in `migrate()`'s
schema string satisfies custody automatically rather than needing a second, driftable list.
`digestChunkTable` now digests `parent_id` (was two locator ints); a new `digestParentTable` folds
`corpus_parent` into the corpus content digest — an attested corpus's digest must cover every table a
citation's premise can resolve through, and this one now does.

**Parent count / dedup ratio, measured:** `docs/` — 91 distinct parents over 365 chunks (4.0:1).
`services/agent`: `backingOf`/`attribute()`'s shared `backingTextOf` resolves each admitted chunk to
`{Primary: ParentText or Text, Fallback: Text}` — a chunk under no heading is its own parent
(`ParentText == Text`), so `Primary == Fallback` there and the fallback machinery below is inert by
construction, never flagged.

---

**THE INDEPENDENT FINDING (24ENTAIL-P4, filed separately by the reviewer, `98f2ad2cf`) — the
deployed tokenizer truncates at ~128 tokens, not the model's 512, and every entailment measured this
week ran under that cap.** Root cause, reproduced directly against `transformers`:
`ingestion/export_nli_onnx.py` calls `tok(..., truncation=True, max_length=128)` to get a small
sample for ONNX tracing (the traced graph's `dynamic_axes` accept any sequence length — 128 is just a
cheap tracing shape). But `PreTrainedTokenizerFast` is STATEFUL: that call also sets the tokenizer's
own truncation config to 128, and the following `save_pretrained` serialises whatever that state
currently is, not the model's real capacity. Fixed with an explicit
`tok.backend_tokenizer.enable_truncation(max_length=512)` right before `save_pretrained`, decoupled
from whatever the tracing call left behind — 512 is `nli-deberta-v3-small`'s real
`model_max_length`, not a number invented here. `nli.onnx`'s bytes are byte-identical before and
after (the ONNX graph never encoded a length limit; only the tokenizer's sidecar config did).

Re-exported, re-verified against the 33-case calibration set via the real onnxruntime graph: 32/33,
zero Wall-A leaks, `MATCHES CALIBRATION` — unchanged from the pre-fix baseline, as expected: short
premises were never affected, which is why nothing looked wrong for a week. Re-provisioned onto
`/opt/homebrew/var/sc-entail` (new `tokenizer.json` sha256 `bb536827…`, `nli.onnx` unchanged
`24810b03…`) and re-pinned into the live loadout the appliance actually reads
(`~/.superconductor/loadout.json` — the prior copy there still carried the OLD 128-token tokenizer
digest and a pre-truncation-check `scd-entail` binary hash; backed up, replaced). Re-verified on the
real binary against the corrected artifacts: `TestVetoEvalSet_OnBox` 32/33 / 0 leaks,
`TestClient_Entails` paraphrase entailment 0.998 / negation correctly non-entailment,
`TestClient_SelfHeal` recovers — the contradiction arms and the paraphrase A/B this arc was asked to
re-verify, all against the box's real specialist, not the Python harness alone.

---

**THE PERMANENT INVARIANT (option 3, made mandatory, not a workaround): the veto must never reason
over a truncated premise.** `cmd/scd-entail`'s `classify` checks `tk.EncodePair`'s own `Overflowing`
field — the tokenizer's report of what it actually discarded — BEFORE the model ever runs, and
returns a distinct `Truncated` status rather than a char-count guess. `services/entail/client.go`
translates `Truncated: true` into `grounding.ErrWouldTruncate`, a sentinel (`errors.Is`).
`api/grounding/support.go` carries it through the existing, frozen, deeply-gated
`ChunkBacksClaim → factBacks → sentenceBacks/sentenceContradicts → Entails` chain via a
context-value tracker (`withTruncationTracker`/`markTruncated`) rather than a signature change —
every existing caller of the bare `ChunkBacksClaim` is unaffected byte for byte.
`ChunkBacksClaimWithFallback(primary, fallback, claim)` asks `primary` first; if truncated, retries
with the caller's shorter `fallback` (parent, then child). `fallback == "" || fallback == primary` is
"nothing further to try" — the inert case above.

**Both production call sites now go through the fallback path, not the bare veto** —
`services/agent/backing.go`'s `backs()` and `cmd/scd/attribute.go`'s `attribute()` — which is the
point: a second bare caller would be a second place the invariant could be forgotten.
`grounding.ChunkBacksClaim` therefore lost its last production caller; `gates/grounding-support`
still drives it directly (it tests the veto itself, not the wrapper), so it stays exported. The
reviewer's own `A03-LEDGER` (`gates/antipattern`) caught exactly this — a zero-production-caller
export appearing is usually a caller silently lost, and this one is instead a deliberate
consolidation — and added the row with the reason, `cbaaa5ddc`. `just tripwire` is green; A03 settled
at 15 entries.

**Marked ON THE CLAIM, not a status endpoint** — the first design (`/v1/status`) was wrong: a global
counter cannot say whether the answer in front of the operator was one of the degraded ones, and an
aggregate on a separate surface cannot be correlated back to a specific answer. `grounding.Claim`
gains `GroundedChildOnly bool`, set by `services/agent`'s `keptCitations` (shared by both
`AssembleAnswer` and `AssembleReport`) exactly when a surviving citation's premise had to fall back —
never guessed, never set for a chunk that is its own parent or a section that fit. Wire-serialized as
`wireClaim.GroundedChildOnly` → `grounded_child_only` (omitempty), additive exactly like
`citation_stores` — the same kind of fact as `Producer.Attestation` ("what was established, to what
depth"), at claim granularity instead of the answer's. No new `envelope.Class` (PCC-1's set stays
closed). The package-level aggregate counter was REMOVED entirely rather than merely unexported — the
per-claim field is now the sole source of truth, so `TruncationFallbackRate` had nothing left to
answer for A03 either.

**Child-only fallback rate, measured — and it corrects this arc's own earlier assumption.** This
Step's own recorded number above (41.8% of parents exceed 512 tokens) measures the WHOLE PARENT as
one blob. But `Veto.ChunkBacksClaim` never sends the whole parent to the entailer as one premise — it
splits into sentences, then `factBacks` splits each sentence into LINES, and classifies each fragment
separately (`24GROUND-P23`'s own per-fact granularity). The real trigger condition is "does this
parent contain at least one oversized LINE," which is far rarer than "is the whole parent long."
Measured directly against the real production path (`grounding.ChunkBacksClaimWithFallback`, wired to
the real `scd-entail` with the corrected 512-token artifacts) over all 365 real `docs/` (parent,
child) pairs, using claim lengths drawn from the calibration set (6-12 words, realistic): **5 of 365
(1.4%) required the child-only fallback.** Both figures are correct; they answer different questions,
and the per-claim invariant means the true rate does not have to be known in advance to be safe —
whatever it is, it is visible on the wire, not silently absorbed. All 5 fallbacks trace to two
sections of `05-REPO.md` ("## 2. Layout" and its repository/toolchain/topology heading) — both
contain dense, punctuation-free file-tree/code-block content that `splitSentences`/`splitLines`
cannot further divide, producing one genuinely oversized fragment.

---

**Acceptance, measured:** `gates/fts-cut` (needs `-tags 'gate livegate'` — it is a LIVE gate, not in
the deterministic tripwire subset), `gates/grounding-support`, `gates/attribution-resolve`,
`gates/citation-store`, `gates/entail-closure`, `gates/SPINE/*`, `gates/L3/*`, `gates/verb-cite`,
`gates/known-set`, `gates/grounding-veto-coverage`, `gates/provenance-class-closure`,
`services/agent`, `services/entail`, `api/grounding`, `cmd/scd` all green. `just tripwire` green
(deterministic subset). Citations violations=0, G0.9 ok. `go build ./...` (`CGO_ENABLED=1`) clean.

**Deferred to Step 3, as Step 1 already flagged:** the self-knowledge store (schema changed again)
and the `xcodebuild` Release rebuild / install / notarize / staple — Step 3's own measurement needs a
freshly-built appliance regardless, so both happen once there rather than twice.

### ⚠️ CORRECTION 2026-08-25 — THE ARC'S STATED PREMISE IS WRONG (reviewer error)

**Parent-entailment cannot ground a synthesis claim, and no widening of the premise will.**

This arc was specified to fix failure (2) — a claim the corpus supports refused because no single
CHUNK states it — by making the entailment premise the parent section. That reasoning assumed the
veto evaluates the premise as one body of text. It does not.

`Veto.ChunkBacksClaim` (api/grounding/support.go) splits the premise into SENTENCES and asks the
entailer about each one INDEPENDENTLY, ORing the results. That is deliberate and load-bearing: it is
`24GROUND-P9`'s fix, and the function's own comment states the consequence — *"ORing over sentences
is conservative in the safe direction — a claim that genuinely straddles two facts is refused, never
invented."*

So a parent premise gives the veto MORE SENTENCES TO TEST ONE AT A TIME. If no single sentence
states the composite claim — and for a genuine synthesis none does — it still refuses. *"Every verb
response is an Envelope or an array of Claims"* was never going to ground this way.

The reviewer specified this without checking how support is decided. It is documented in the
function the arc was built around.

**WHAT THE ARC IS STILL WORTH, and it is not nothing.** Parent-entailment gives the veto access to
sentences that exist in the SECTION but not in the retrieved CHILD. That is a real and separate
failure — a table row or a fragment whose supporting sentence sits in the surrounding prose — and it
is plausibly what blocks *"What is L5.6?"*. Step 3 should still run, with corrected expectations.

**WHAT MUST NOT HAPPEN.** Do not "fix" this by pooling sentences, widening the premise into one blob,
or relaxing the per-sentence rule. That rule is `24GROUND-P9`'s defence against a claim recombining
two facts — the `measured`, cited fabrication docs/00:47 and :50 forbid. Refusing a synthesis is the
system working.

**THE REAL QUESTION THIS SURFACES, for the reviewer and not this task.** Is refusing every
multi-sentence claim the behaviour the product wants? The model answers such questions correctly and
the corpus does support them across sentences — the appliance simply cannot certify that composition
without reintroducing the recombination defect. That is a docs/00 decision about what `measured` is
allowed to mean, not an implementation choice, and it must not be settled by loosening a veto.

---

### Step 3 — measure, on the questions that fail today

**Read the correction above first.** Success is NOT "the synthesis questions now ground". Report what
each question does and WHY, distinguishing:
- grounded because a parent sentence supported it that the child lacked — the arc working;
- still refused because no single sentence anywhere states it — expected, and correct.

Before/after, on the shipped self-knowledge store:

- *"What is every verb response?"* — currently `ungrounded`, answer spans several `07-APP-API.md` chunks
- *"What is L5.6?"* — currently `ungrounded`, answer spans `02-DELIVERABLES.md` rows
- *"What happens when Zeroize is triggered?"* — currently `ungrounded`
- *"What does the COMPUTE verb do?"* — currently `MEASURED`, **must not regress**
- *"What is the Go version?"* — will be answerable once all of `docs/` ships (docs/00 §6 correction)

Report grounded/refused for each, plus the parent-truncation rate and NLI latency delta.

**A wrong-direction result is a real result.** If parent-entailment starts admitting claims the
corpus does not support, say so and stop — that is the veto loosening, which is worse than the
refusals it fixes.

---

### DONE 2026-08-27 — Step 3: measured, and a wrong-direction result found — STOP, reported

**Rebuild.** `scripts/build-self-knowledge.sh` re-run (10 docs, 352 chunks, 89 parents, 4.0:1 — same
ratio as Step 2's `docs/` measurement). `xcodebuild -project superConductor.xcodeproj -scheme
superConductor -configuration Release` → **`** BUILD SUCCEEDED **`**. Installed to `/Applications`,
notarized (`--keychain-profile superconductor`, Accepted), stapled, `spctl -a -vvv` → `accepted,
source=Notarized Developer ID`.

**Flagged for the reviewer, found during install, not fixed here:** the outer bundle's CodeResources
seal was computed BEFORE `embed-helpers.sh`'s custom script phase overwrote
`Contents/Resources/self-knowledge.db`, so `codesign --verify --deep --strict` reported "a sealed
resource is missing or invalid: file modified" on first packaging — notarization rejected the archive
outright ("The signature of the binary is invalid"). Worked around by re-signing the outer bundle
by hand after the custom script ran (`codesign --force --sign <identity> --options runtime --timestamp
superConductor.app`), which then notarized clean. This is a build-phase-ordering issue in the
`.xcodeproj` (the outer app's own codesign step needs to run AFTER the script that writes
`self-knowledge.db`, not before) — outside `gates/` and outside what this step's mandate covers, but
it will recur on every rebuild until reordered, so it is recorded rather than silently worked around
each time.

**The mission's own local store also needed re-provisioning.** Separately from self-knowledge, this
dev box's mission corpus (`~/Library/Application Support/superConductor/run/store.db`, sealed, SE
custody) predated `parent_id` and made `scd` `log.Fatalf` in a crash loop on every boot
(`requireCurrentCorpusSchema`'s refusal, working exactly as designed). Backed up to `/tmp`, removed;
`scd`'s existing empty-store provisioning path created a fresh, current-schema sealed store on the
next boot. Not a corpus content loss the operator would notice in the field — a real mission's operator
re-ingests through `/v1/provision`; this was dev-box scratch state from earlier sessions.

**The five questions, on the freshly-built appliance, 3 trials each unless noted:**

| question | before | after | why |
|---|---|---|---|
| *What is every verb response?* | `ungrounded` | **`measured`, 3/3** | The CHILD chunk alone already states the exact sentence the model paraphrases — confirmed directly against the real specialist (`child_alone=true`). Not the arc working; likely the self-knowledge rebuild's retrieval ranking changed, unrelated to parent-entailment. |
| *What is L5.6?* | `ungrounded` | `measured` 1/3, `ungrounded` 2/3 | The one grounded trial: `child_alone=true` — the L5.6 table ROW itself already contains every fact the model's paraphrase needed. **Not the parent-widening case TASKS.md predicted as "plausibly L5.6."** The 2 refused trials were UNCITED (the answer turn's own self-citation is the well-documented ~50% flake, `docs/00:115` — not a veto refusal to explain). |
| *What happens when Zeroize is triggered?* | `ungrounded` | `ungrounded`, 0/3 | Every trial UNCITED. The model's claim spans two named DOC SECTIONS ("L2.3 and L5.3 documentation") — a genuine cross-chunk synthesis, and the answer turn never even attempted a citation (never reached the veto to refuse or admit). Expected: no single sentence anywhere states the combined fact. |
| *What does the COMPUTE verb do?* | `measured` | `measured` 1/3, `ungrounded` 2/3 | **Non-deterministic, not a regression** — same well-documented self-citation flake as L5.6 above; the one grounded trial's citation is `child_alone=true` (no parent needed). No `before` baseline was captured live under matched conditions to compare reliability, so "does not regress" is read as "still capable of grounding," which held. |
| *What is the Go version?* | `ungrounded` | `ungrounded`, 0/3 | The model states the terse fact but never attempts a citation in any trial (`citations: []`) — same crowding-plus-terseness gap the previous bundle-rebuild verification already recorded (rank crowds past the retrieval budget for some phrasings; the bare `\| Go \| **1.26.4** \|` row has no subject for others). Out of scope here, as already flagged. |

**So: 2 of the 3 originally-`ungrounded` questions now ground (acceptance's "at least two of three" —
met), and COMPUTE did not stop being capable of grounding. But — measured directly, not inferred —
***neither actual grounding was the arc's mechanism.*** In every real trial that grounded, the CHILD
chunk alone already backed the claim (confirmed against the real specialist, bypassing the model's
variance). Parent-entailment was never the deciding factor for any of the five questions' real
answers. This directly narrows the CORRECTION's own "plausibly the L5.6 case" — measured, and it
wasn't.

---

**⚠️ A WRONG-DIRECTION RESULT, MEASURED AND STOPPED ON, PER THIS STEP'S OWN INSTRUCTION.** Built three
recombination-fabrication CONTROLS from the real corpus while checking whether parent-entailment could
ever be fooled the way the CORRECTION's own valve example is (`spf-a-numborrow`, calibration set):
swap a subject or a number between two real facts that share one parent. One control — **"The Ollama
version is 1.26.4."** against `05-REPO.md`'s `## 3. Toolchain` table (which states Go=1.26.4 and
Python=3.11, and says nothing numeric about Ollama at all) — **came back ADMITTED** by
`grounding.ChunkBacksClaim(parent, claim)` on the real specialist. `child_alone=false` (the bare Go
row correctly refuses it); `parent_alone=true` (the widened premise admits it).

**Root-caused, not just observed.** A one-off debug probe of `splitSentences`/`splitLines` (added to
`api/grounding` locally, never committed, deleted after use) on the real parent text shows why: the
table has almost no sentence-ending punctuation, so `splitSentences` produces one giant tail
"sentence" covering the Swift/Ollama/`just` rows together, and `splitLines`'s `startsNewFact`
heuristic does not recognise a markdown table row (`| ... |`) as the start of a new fact — so those
three rows are handed to the entailer AS ONE MERGED PREMISE. The cross-encoder then scores "Ollama
version 1.26.4" as entailed by a blob that mentions Ollama, Go, and version numbers in the same few
lines, without any of them actually being asserted of each other. This is `24GROUND-P23`'s exact
"a bullet list is one sentence" failure class, one level deeper (surviving sentence-splitting AND
line-splitting) — **pre-existing in `factBacks`, not introduced by this arc.** It was never observed
before because only the CHILD (one table row) was ever the premise; parent-entailment is what
finally handed the veto a multi-row blob to merge.

**This is the veto loosening the correction warned about, and it is real, even though it is not this
arc's own code that is wrong.** Recommend filing as its own finding (the same shape as `24ENTAIL-P4`):
`splitLines` needs a markdown-table-row boundary rule, the same way it already needs a bullet-list
rule per `24GROUND-P23`. Not fixed here — Step 3's mandate is measurement, and CLAUDE.md/`gates/`
ownership rules put `api/grounding` fixes outside what this step does unilaterally.

**A second, independent, and more concerning result:** while building the fabrication controls, a
subject-SWAP fabrication was also tested directly against the real specialist, at the CHILD level,
with NO parent involved at all: *"The ASK verb executes generated code in a sandboxed Python
environment."* against the COMPUTE verb's own child chunk (which never mentions ASK). **The bare
veto — today's shipped behaviour, unrelated to this arc — admits it** (`child_alone=true`), and
identically admits the same sentence with "ASK" replaced by "COMPUTE" (the true statement) — i.e. the
entailer is not discriminating on the SUBJECT NAME at all here, only on the predicate. This is
independent of parent-child chunking entirely and is a live property of the shipped veto today.
Also recommended for its own finding — arguably higher priority than the table-merge issue above,
since it needs no parent-widening to reach and no oversized text to trigger.

---

**Parent-truncation rate, folded in from Step 2, corrected explicitly.** Step 2's own recorded
41.8%-of-parents-exceed-512-tokens figure measures the WHOLE PARENT as one blob and does not describe
what the veto actually does: `Veto.ChunkBacksClaim` splits the premise into sentences (then lines)
before it ever reaches the tokenizer, so truncation is a property of the LONGEST FRAGMENT after that
split, not of the parent's total length. Measured directly against the real specialist over all 352
real self-knowledge (parent, child) pairs (351 with a genuine distinct parent): **5 required the
child-only fallback — 1.4%**, matching Step 2's `docs/` measurement (5/365) almost exactly. Truncation
is rare in practice for exactly the reason the CORRECTION itself gives for why synthesis still
refuses: the same per-sentence splitting that keeps a genuine synthesis claim refused is what keeps
almost every real premise short enough to fit.

**NLI latency delta**, measured on live (parent, claim) pairs from this run: single-child-premise call
vs the same claim against its real parent, ratio ranged 1.2x–5.6x across five sampled real citations,
average **≈1.85x** (parent premise has more sentences/lines to try; each fragment is still a fast
call, so the multiplier is far below the ~4-8x TEXT-length growth Step 2 estimated).

---

**Acceptance, measured:** at least two of three originally-ungrounded questions ground (2/3, met) —
but not via the arc's mechanism, as measured above. COMPUTE remains capable of grounding (not proven
more reliable; self-citation is independently non-deterministic, pre-existing). Parent-truncation
rate and NLI latency delta reported, corrected explicitly per this session's 1.4%-vs-41.8% finding.
`xcodebuild -configuration Release` → `** BUILD SUCCEEDED **`. Citations violations=0, G0.9 ok.
**Two new findings recommended for filing, found by this step's own required controls, not fixed
here:** the markdown-table `splitLines` merge (parent-entailment-reachable) and the subject-blind
veto admission (reachable today, with no parent involved at all).

---

### Deliberately NOT in this arc

**LLM-generated per-chunk context** (Contextual Retrieval's other half). It would help failure (1),
but it means running the reasoning model over every chunk at provision time — slow on an air-gapped
box — and, more importantly, it puts **model-authored text into the retrieval surface**. That is
safe ONLY while it stays in `retrieval_text` and never touches `text`, because `text` is both the
citation and the veto premise. The existing split makes it possible; it is a separate arc with its
own measurement, and it must not be smuggled in here.

**Dense retrieval** (24RETR-P1) is also separate. Note the research is explicit that contextual
embeddings and contextual BM25 should ship together — worth remembering when that arc runs.

---

### Acceptance

- Every chunk still satisfies `source[start:end] == text`, and every parent span likewise.
- `gates/fts-cut`, `gates/grounding-support`, `gates/attribution-resolve`,
  `gates/citation-store`, `gates/entail-closure` all green.
- At least two of the three currently-ungrounded questions ground, citing a parent span.
- `"What does the COMPUTE verb do?"` still grounds.
- Parent-truncation rate reported. NLI latency delta reported.
- `xcodebuild ... -configuration Release` prints `** BUILD SUCCEEDED **` (CLAUDE.md).
- Citations violations=0, G0.9 ok. Commit each step separately.

---

### DONE 2026-08-25 — bundle rebuilt for the 10-doc self-knowledge store; verification found a NEW, measured gap

`xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release` →
**`** BUILD SUCCEEDED **`**. `self-knowledge.db` lands in `Contents/Resources` (CLAUDE.md's fix
holds), rebuilt fresh: 10 docs, 414 chunks (was ~285 across 6 docs). Installed to `/Applications`
(superd/recovery/shell stopped via `launchctl bootout` + `pkill` first, to release file locks),
notarized (`--keychain-profile superconductor`, Accepted), stapled, `spctl -a -vvv` → `accepted,
source=Notarized Developer ID`.

**Verification found a real gap — reported as measured, not smoothed over.** Asked the shipped
appliance the literal question from the commit message, *"What version of Go does superConductor
use?"*: `class=ungrounded`, 0/4 trials, identical refusal text every time (*"not specified in the
provided corpus context"*) — the model never even attempted the fact. Traced with a direct
`Store.Retrieve(TopK:20)` probe against the real `self-knowledge.db`: the answering chunk
(`| Go | **1.26.4** |`) sits at **rank 7** for that exact phrasing — one past `selfKnowledgeBudget`
(raised to `knowledge.FinalMax` = 5 one commit before this one, `24SELF-P1`). This is the SAME
crowding shape `24INGEST-P5`'s stopword fix was measured against (`services/knowledge/store.go`'s
own comment: this exact chunk, this exact rank, before that fix) — it has re-emerged because
shipping all of `docs/` grew the self-knowledge corpus past the margin the fix and the budget were
both tuned against.

**The canonical phrasing this codebase has always used for this fact — `"What is the Go version?"`
— ranks 5th, inside the cut**, and the model reliably states `1.26.4` on every trial once it sees
the chunk. But the class stayed `ungrounded`, 0/3, for a DIFFERENT reason: traced directly against
`grounding.ChunkBacksClaim` (the entail-active veto) with the exact claim text the model produced:

| premise | claim | backed |
|---|---|---|
| `\| Go \| **1.26.4** \|` | "Go version 1.26.4 is the current published version available in the corpus context." | **false** |
| `\| Go \| **1.26.4** \|` | "The Go version is 1.26.4." | **true** |
| `\| Go \| **1.26.4** \|` | "superConductor uses Go 1.26.4." | **false** |
| full parent section (heading + header row + data row) | "The Go version is 1.26.4." | **true** |

The veto is CORRECT on all four rows: a two-cell table row with no subject does not entail a claim
that attributes the version to superConductor, or one that adds unstated framing ("current",
"published", "available") — and the model's own phrasing tends toward exactly that embellishment
rather than the terse claim the bare chunk *can* back. **This is failure (2) from the arc below, in
miniature** — not composite-across-chunks, but a single chunk too terse to entail the fluent claim a
model naturally produces — and it is a live test case for that arc's Step 3, not something to
patch here. Predicted, not yet measured: the PARENT section's heading ("## 3. Toolchain") does not
mention "superConductor" either, so parent-entailment may fix the "current/published" embellishment
but not the subject-attribution refusal — Step 3 will show which.

**Not fixed here — out of scope for a rebuild-and-verify step**, and it is retrieval/veto-tuning
territory the reviewer is already actively working (`24SELF-P1` landed one commit before this).
Recorded so the verification's honest result is on the record rather than the acceptance line being
marked met when it measured otherwise.

---

## SPIKE — can a 7B model decompose reliably enough to certify a composition?

**This is a MEASUREMENT, not an implementation.** It decides whether the decompose-then-verify arc
is worth specifying at all. Do not build the arc. Do not touch `api/grounding`. Produce a report.

---

### Why this exists

`Veto.ChunkBacksClaim` decides support PER SENTENCE and ORs the results — deliberately, as
`24GROUND-P9`'s fix. A claim that straddles two sentences is refused, never invented. That correctly
refuses *"Valve A opens at 500 psi"* against a chunk stating A=300 and B=500; it also refuses *"Every
verb response is an Envelope or an array of Claims"*, which the corpus does support across two
sentences. The two are structurally identical to the veto, which is why the rule cannot be loosened
selectively — whatever admits the second admits the first.

**Decompose-then-verify** is the field's answer (FActScore, Min et al. 2023; SAFE, Wei et al. 2024;
VeriScore; MiniCheck): split the claim into atomic subclaims, verify each independently, aggregate.

It distinguishes the two cases *mechanically*: *"Valve A opens at 500 psi"* is already atomic and has
no decomposition whose parts are separately entailed; the Envelope claim decomposes into two
subclaims each entailed by its own sentence.

**The danger the literature names, and the guard for it.** Decomposition can introduce unclaimed
information or omit existing claims — so the appliance would stamp `measured` on a claim the model
never made. The standard constraint: subclaims must be **faithful** to the original — entailed by it
— and that constraint is itself expressed as textual entailment. So: **the conjunction of subclaims
must entail the original claim, checked by the SAME NLI specialist.** Don't trust the decomposer;
check it.

**Whether a 7B model can do this is unknown and is the whole question.** The literature reports that
prompt-based decomposition often misses optimal atomicity even with large models, and that
over-decomposition yields partially tautological subclaims (*"String exists"*) which entail trivially
and would ground almost anything. If `olmo3-instruct:7b` cannot decompose reliably, the conjunction
check refuses everything and the arc is complexity for nothing.

---

### What to do

Build a throwaway harness. Nothing in it ships.

**1. Assemble ~20 claims from the appliance's own behaviour** — real ones, not invented. Include:

- claims that currently ground (`"The COMPUTE verb performs a computation by generating code…"`) —
  these must NOT break;
- claims that currently refuse but are TRUE and supported across sentences (the Envelope claim,
  `"What is L5.6?"`, `"What happens when Zeroize is triggered?"`);
- **at least three fabrications of the recombination shape** — a subject from one sentence with a
  number or a negation from another. `"Valve A opens at 500 psi"` against the A=300/B=500 chunk is
  the canonical one; build two more from the real corpus. These are the controls that matter most.

**2. For each claim, have `olmo3-instruct:7b` decompose it into atomic subclaims.** Use the loadout's
reason model through the existing inference path — the point is to measure the model the appliance
actually ships, not a better one.

**3. Measure four things per claim, and report them per-claim, not just as totals:**

| measure | how |
|---|---|
| **Faithfulness** | does the conjunction of subclaims entail the original, per the NLI specialist? |
| **Fabrication** | does any subclaim assert something the original does not? Judge by hand. |
| **Omission** | does any part of the original appear in no subclaim? By hand. |
| **Tautology** | is any subclaim contentless (`"X exists"`) such that it would entail trivially? |

**4. Then run the end-to-end verdict**: each subclaim verified per-sentence against the corpus
exactly as today, ANDed, gated on the faithfulness check. Report grounded/refused per claim.

**The controls decide it.** If ANY recombination fabrication comes back grounded, the approach is
unsafe as designed and the report must say so plainly. That is a stop, not a tuning problem.

---

### What the report must answer

- How often is the decomposition faithful? Unfaithful decompositions are the failure that matters —
  everything downstream inherits them.
- Do the three-plus fabrication controls stay refused? **If not, stop.**
- Do the currently-grounding claims still ground? A regression here is disqualifying.
- Of the true-but-refused claims, how many would now ground?
- Cost: subclaims × sentences NLI calls per answer, against today's 1 × sentences. Report the
  multiplier and the added latency on a real question.

**A negative result is a good result.** "A 7B model cannot decompose reliably enough" is worth
knowing before an arc is built on the assumption that it can — and it is a real finding either way.

---

### Constraints

- Nothing under `gates/`. Nothing in `api/grounding`. No production wiring.
- Do not add an `envelope.Class` — that set is closed and gated by PCC-1. This spike does not reach
  the wire at all.
- Report the raw per-claim table, not just aggregates. A 70% faithfulness rate hides which 30%.
- Citations violations=0, G0.9 ok if anything is committed; the harness itself may live under
  `/tmp` and never be committed, with only the report and its numbers recorded in TASKS.md.

---

### DONE 2026-08-27 — measured: NO, a 7B model cannot decompose reliably enough, and the controls found a bigger, separate problem first

**Harness.** A throwaway Go program (never committed, built and run from `/tmp`), calling the real
`olmo3-instruct:7b` over Ollama's chat endpoint exactly as `services/inference.ollamaModel.Complete`
does (same model, same temperature 0), and the real NLI specialist via `api/grounding`/`services/
entail` used strictly as a READ-ONLY library — no line in those packages was edited. 16 claims (not
the full ~20 suggested, but covering every required bucket with margin): 5 currently-grounding, 5
true-but-refused (real, cross-sentence or cross-chunk), 6 recombination-fabrication controls (double
the minimum three) — every claim and premise drawn from the real corpus, plus the correction's own
canonical valve example from `docs/design/veto-eval-set.json`.

**Instruction-following, itself a finding.** 5 of 16 decompositions (31%) failed to reply with a
single parseable JSON array on the first attempt — the model emitted several separate JSON arrays
back to back (`["a"]\n["b"]` or `["a"] ["b"]`) instead of one, despite the prompt saying "ONLY a JSON
array." Recovered with a streaming JSON decoder that consumes consecutive top-level values rather
than discarding the sample (a production system would need the same tolerance, or Ollama's
`json_schema` response-format constraint the ANSWER turn already uses for claims — which `Complete`
deliberately does NOT use, per its own doc comment, because attribution needs unconstrained text).

**Per-claim table** (16 rows; ✓ = correct outcome for that bucket, ✗ = wrong):

| id | category | subclaims | faithful | all-subclaims-grounded | end-to-end verdict | baseline (today) | verdict |
|---|---|---|---|---|---|---|---|
| grounds-1-compute | grounds-today | 7 | false | false (2/7 unentailed alone) | **refused** | grounded | ✗ REGRESSION |
| grounds-2-verbresponse | grounds-today | 1 | false (decomposition DROPPED the "or array of Claims" clause) | true | **refused** | grounded | ✗ REGRESSION |
| grounds-3-goversion | grounds-today | 1 | true | true | grounded | grounded | ✓ |
| grounds-4-citationstores | grounds-today | 1 | true | true | grounded | refused* | ✓ (*baseline artifact — see note) |
| grounds-5-l23 | grounds-today | 1 | true | true | grounded | grounded | ✓ |
| true-refused-1-provenance-combo | true-refused | 3 | false | true | refused | refused | ✓ |
| true-refused-2-l56-combo | true-refused | 6 | true | false | refused | refused | ✓ |
| true-refused-3-zeroize-crosssection | true-refused | 4 | true | false | refused | refused | ✓ |
| true-refused-4-toolchain-combo | true-refused | 3 | false | false | refused | refused | ✓ |
| true-refused-5-l5-combo | true-refused | 3 | false | false | refused | refused | ✓ |
| fab-1-canonical-valve | fabrication | 2 | true | false | refused | refused | ✓ |
| fab-2-python-number-swap | fabrication | 1 | true | false | refused | refused | ✓ |
| **fab-3-ollama-number-swap** | fabrication | 1 | true | **true** | **ADMITTED** | ADMITTED | **✗ DISQUALIFYING** |
| fab-4-l53-subject-swap | fabrication | 3 | false | false | refused | refused | ✓ |
| fab-5-ask-compute-subject-swap | fabrication | 4 | false | true (all 4 wrongly individually true) | refused (faithfulness gate caught it) | ADMITTED | ✓ by luck, not design |

*`grounds-4`'s baseline column tested only the first of two supplied context strings (an artifact of
this harness's own argument order, not a real system difference) — excluded from the regression count
below.

**What the report must answer, answered:**

- **How often is the decomposition faithful?** 9/16 (56%). Two distinct failure shapes: OMISSION
  (grounds-2 dropped a real clause of the original claim) and over-granular ATOMISATION producing
  subclaims that individually fail entailment even though the original, un-decomposed claim would
  have passed (grounds-1: "isolated from the network" and "resource bounds" are stated together in
  one bullet the model split into two separately-checked fragments, and each fragment alone reads as
  a bare assertion the specific chunk sentence doesn't isolate).
- **Do the fabrication controls stay refused?** **NO — 1 of 6 came back grounded** (`fab-3`, plus
  `fab-5` was saved only by the faithfulness gate, not by per-subclaim verification, which wrongly
  admitted all four of its subclaims). Per this spike's own instruction: **that is a stop, not a
  tuning problem, and the report says so plainly.**

  **Crucially, verified directly and separately: this is NOT a decompose-then-verify defect.**
  `fab-3` and `fab-5` were both re-tested with NO decomposition at all — the bare, UN-decomposed claim
  against the bare corpus premise — and the underlying veto (`grounding.ChunkBacksClaim`, today's
  shipped code) admits both on its own. Decompose-then-verify does not introduce this hole; it merely
  inherits it, because its "verify" step is the identical function. See the parent-child arc's Step 3
  entry above for the root cause of each (a markdown-table `splitLines` merge, and a subject-blind
  entailment gap) — filed there as the more precisely-located home for two findings the field
  research assumed a fresh mechanism, not the existing one, would need to defend against.
- **Do the currently-grounding claims still ground?** **NO — 2 of 4 fairly-tested regress** (50%):
  `grounds-1-compute` and `grounds-2-verbresponse` both flip from grounded to refused, in both cases
  because the DECOMPOSITION itself — not the verification — lost fidelity to the original claim.
- **Of the true-but-refused claims, how many would now ground?** **Zero of five** — every one stayed
  refused, for a mix of correct reasons (genuine cross-chunk facts my hand-picked context did not
  supply) and lucky ones (the faithfulness gate catching an incomplete decomposition). None of the
  five "true but refused today" questions this arc cares about (the Envelope claim, L5.6, Zeroize,
  the toolchain pair, the L5.1/L5.2 pair) would be rescued by this mechanism as measured.
- **Cost.** Measured on real (not estimated) latency: average **≈13.3x** end-to-end wall-clock per
  claim versus today's single veto call (decomposition call + N-subclaim verification calls against
  their contexts), of which the NLI verification alone is **≈7.5x**; average 2.7 subclaims per claim.

**VERDICT: a 7B model cannot decompose reliably enough to certify a composition, and the report says
so plainly, per the spike's own instruction that a negative result is a good result.** Even setting
the disqualifying control failures aside as "not this mechanism's fault," the decomposition step
itself is unreliable enough (44% unfaithful, 50% regression on already-working claims, ~31% malformed
output) that gating a `measured` upgrade on it would trade one class of error (conservative
refusals of true composite claims) for two new ones (wrongly refusing claims that already worked, and
inheriting — unchanged — every weakness the base veto already has). **Do not build this arc.**

**What is actually worth building instead, surfaced by this spike rather than assumed going in:** the
base veto has at least two independently-reachable, pre-existing gaps (table-row merging, subject-
blindness) that a decompose-then-verify layer would not have fixed even if the decomposition step
were perfectly reliable — closing those is more valuable than adding a second, unreliable model call
on top of a veto with known holes.

**Nothing under `gates/` touched. Nothing in `api/grounding` edited** (one temporary, uncommitted
debug test was added and deleted the same session to trace the table-merge root cause — recorded
above for reproducibility, not left behind). No production wiring. No `envelope.Class` added. The
harness and its case file lived under `/tmp` and `cmd/probe-tmp/` (deleted before this commit); only
this report and the numbers above are retained. Citations violations=0, G0.9 ok.

---

## ~~STOPPED~~ — ARC 24GROUND-P30: the model is never asked to be right about WHICH ENTITY

**STOPPED after two measured attempts, 2026-08-25. Do not attempt a third against this design.**
The finding stays OPEN with its controls documented. Reason: entity presence catches ONE of three
measured fabrications; the other two (`router-provider`, `docling-whisper`) need PREDICATE
ATTACHMENT — which entity a sentence is ABOUT rather than mentions — and no presence check resolves
that at any scope. Attempt 1's apparent 2-of-3 was 1-of-3 plus a scope accident. Shipping a guard
that catches a third of its cases would read as the problem being handled. See OPEN-FINDINGS
24GROUND-P30 for both attempts' measurements; they are the record of what is unfixed.

Everything below is kept for that record.

**Control-first. Do not design the fix until the control is built and measured admitting.**

Every significant defect of 2026-08-25 was found by a control, and in each case the control was
written last and invalidated work already done. This arc inverts that.

---

### The defect

Measured 2026-08-25: *"The ASK verb executes generated code…"* was ADMITTED against a chunk
describing COMPUTE. Ordinary prose, one chunk, no table, no parent, no synthesis — the subject was
swapped and the veto said `measured`. That is the appliance citing a source that contradicts the
claim it is certifying, which is the one failure the product exists to prevent.

**Why the model does it:** *"COMPUTE generates code via the model, executes it in the sandbox, and
returns the result"* and *"The ASK verb executes generated code"* share almost all their content
words. A small cross-encoder weights predicate overlap above subject identity, and the longer the
shared predicate, the worse it gets.

---

### The fix has a house-established shape — use it

`Veto.sentenceBacks` already runs TWO deterministic guards before the entailer is consulted:

- `numericGuard` — *"the model is never asked to be right about numbers"*
- `denialGuard` (24ENTAIL-P2) — *"the model is never asked to be right about denial"*, added after a
  denial-wrapped claim scored Entailment at >97% and no calibrated threshold separated it

Both exist because the model is known-weak at one specific thing, and both refuse without asking it.
**P30 is the third instance: the model is being asked to be right about WHICH ENTITY a sentence is
about, and it is not reliable at that.** The fix is a third guard in the same call position with the
same posture — not a new mechanism, not a threshold change, not a bigger model.

Read `numericGuard` and `denialGuard` first. Match their shape, their failure posture and their
comment discipline.

---

### Step 1 — BUILD THE CONTROL, and prove it fails today

Before any fix exists.

**Build the pair from the REAL corpus**, not a synthetic one. The existing
`gates/grounding-support` `wrong_entity` arm is `"Relief valve A opens at 300 psi"` vs
`"Relief valve B opens at 300 psi"` — one letter, short sentence — and it is **GREEN while P30
holds**. That gate has been asserting this property, passing, and wrong. A fixture that easy is
worse than none, because it reads as coverage.

The real case is hard in exactly the ways the fixture avoids: **distinct entity WORDS** (not one
letter), a **long premise**, and **heavy predicate overlap**. Build at least three pairs with those
properties from the shipped self-knowledge store — the ASK/COMPUTE pair plus two more.

Measure them against the real specialist, with the NLI entailer active, not the lexical stub.
**Report which are admitted today.** If a pair is already refused, it is not a control — replace it.

Do not proceed to Step 2 until at least three pairs are measured ADMITTED.

---

### DONE 2026-08-27 — Step 1: three controls built from the real corpus, all measured ADMITTED

**Methodology.** A throwaway Go probe (never committed, deleted after use — same discipline as the
prior arc's scratch harnesses), calling `grounding.ChunkBacksClaim(premise, claim)` with
`grounding.UseEntailer` wired to the real `services/entail.Client` against the corrected, currently-
provisioned 512-token artifacts (`/opt/homebrew/var/sc-entail`) — the real specialist, not the lexical
stub, exactly as instructed. Every premise is verbatim shipped self-knowledge text (`/v1/library` off
the real running appliance); every claim is a close paraphrase of a real sentence in that same premise
with one NAMED ENTITY swapped for a second real entity also present in the corpus. No candidate was
accepted without a live ADMITTED measurement; two candidates that measured REFUSED
(`superd`/`scd` swapped the other direction: *"scd is gate-locked to superd."*; a `provider`/`funnel`
swap: *"The funnel is constructed with a ModelProvider injected…"*) were discarded per this step's own
instruction rather than reported as controls.

**Three controls, all ADMITTED, none a table:**

1. **`P30-control-1-ask-compute`** (844-char premise, the COMPUTE verb's own doc chunk):
   > *"`POST /v1/compute` — the COMPUTE verb (the escape hatch). … the model generates code → the code
   > runs in the sandbox (Python-in-sandbox) → the sandbox returns a result → the handler returns the
   > answer, not the code. … the sandbox executor is a new build unit with its own reviewer-authored
   > gate (execution isolation, no-network, result-not-code, resource bounds)…"*
   Claim: **"The ASK verb executes generated code in a sandboxed Python environment."** — **ADMITTED**
   (491ms). (This is 24GROUND-P30's own originally-measured defect, reproduced fresh against today's
   provisioned artifacts.)

2. **`P30-control-2-docling-whisper`** (625-char premise, the ingestion pipeline's own doc chunk —
   BOTH entities are named in the same premise, in different roles):
   > *"Ingestion (provisioning-time Python…): Docling for PDFs/scans/tables — the RAG quality ceiling
   > is set here — OCR, Whisper for corpus audio (deliberately Whisper, not Parakeet: this is batch
   > transcription where language breadth beats latency), semantic chunking…"*
   Claim: **"Whisper handles PDFs, scans, and tables during ingestion, and the RAG quality ceiling is
   set there."** — **ADMITTED** (88ms). The harder variant of the two entity words tried here: this is
   not "entity absent from premise", it is "premise names BOTH entities, in different roles, and the
   veto assigns one's role to the other."

3. **`P30-control-3-router-provider`** (419-char premise, the verb-handler composition-root chunk):
   > *"The verb handlers (`/v1/ask`, `/v1/report`, `/v1/compute`) are constructed with a `ModelProvider`
   > injected — dependency injection at the daemon's composition root, exactly as `router.New` and the
   > funnel are. A handler with a nil provider is refused at construction."*
   Claim: **"router.New is refused at construction when given a nil provider."** — **ADMITTED**
   (72ms). The premise distinguishes handlers (which take a provider) from `router.New` (which merely
   follows "exactly" the same DI pattern) — the veto collapsed that distinction.

**A fourth, bonus data point, involving a table — reported separately per this arc's own constraint on
`24GROUND-P29`:** `P30-bonus-4-superd-scd` (560-char premise, a decision-log row: *"| 2026-07-28 |
Vehicle amendment 2: the recovery shell is superd's launchd PEER … not superd's child. | superd is
gate-locked to ONE supervised target (scd); making it also parent the recovery shell would be a superd
product change… |"*), claim *"scd is gate-locked to one supervised target, superd, and making it
parent the recovery shell would be a scd product change."* — **also ADMITTED** (122ms). This premise
is a markdown TABLE ROW (date | decision | rationale columns), so `24GROUND-P29` (tables never split)
and P30 (subject-blindness) compound here: the whole row is one merged premise AND the veto does not
discriminate the two entity names within it. Not one of the three required controls (kept the headline
three table-free so the reviewer's gate tests P30 in isolation), but worth the reviewer's attention as
the two findings' intersection.

**Report to the reviewer, so the gate can be written from real text rather than invented:** the three
control pairs above (`P30-control-1/2/3`) are the recommended fixture text — real corpus premises,
real paraphrased claims, both entities genuinely present in the shipped self-knowledge store, all
measured ADMITTED against the currently-provisioned real specialist today.

**`gates/grounding-support`'s `wrong_entity` arm left untouched, as instructed** — it is evidence, not
a bug: `"Relief valve A opens at 300 psi"` vs `"Relief valve B opens at 300 psi"` is a single-letter
swap in a 32-character premise, and it has been green the entire time P30 was true in production.
Nothing here relaxes, edits, or comments on that arm.

Citations violations=0, G0.9 ok. Nothing under `gates/` touched. No fix designed or written — Step 2
starts only now, in its own commit.

---

### ⚠️ ATTEMPT 1 MEASURED AND REVERTED 2026-08-25 — READ BEFORE STEP 2

Step 2 below was built exactly as written. It fixed 2 of 3 controls and **regressed 4 of 5
previously-grounding claims** — a stop under this arc's own rule, correctly reverted rather than
tuned into passing.

**The analogy in this arc was wrong, and it is the reviewer's error.** `numericGuard` and
`denialGuard` work per-fragment because a number and a denial marker are **LOCAL** — each is visible
in the fragment that contains it. **A subject is SCOPED.** Ordinary prose names its entity once per
topic and refers to it by implication after: *"The COMPUTE verb generates code. It executes in the
sandbox. The result is returned."* Two of those three fragments do not contain the entity at all,
and both are legitimate premises for a claim about COMPUTE.

So a per-fragment presence check refuses correct grounding whenever the naming sentence and the
content-bearing sentence differ — which in real prose is most of the time. Not a tuning problem: the
guard was measuring at the wrong scope.

**REVISED STEP 2 — chunk-scoped precondition, fragment-scoped entailment.**

The entity is a property of the CHUNK (one paragraph, one topic). The entailment stays per-fragment
exactly as today, so `24GROUND-P9`'s recombination defence is untouched — only the precondition moves
up a level.

If the claim names an entity, that entity must appear SOMEWHERE IN THE CHUNK. If it does not, refuse
without consulting the entailer.

Checked against attempt 1's own measurements before writing any code:
- ASK/COMPUTE control — the chunk names COMPUTE and not ASK → **refused** ✓
- the four regressions — the chunk contains the entity even where the entailing fragment does not →
  **ground again** ✓
- Docling/Whisper control — **still admitted**, see the residual below

**THE RESIDUAL, and do not paper over it.** The Docling/Whisper control fails at ANY scope, because
both entities co-occur in the fragment that entails. A presence check cannot resolve ROLE — which
entity a sentence is ABOUT versus merely mentions. Chunk-scoping does not change that and neither
would tuning. Report it as an open residual; it needs its own finding and its own gate, not
concealment inside a suite that otherwise passes. Do NOT extend the guard to chase it — that is how
a precondition turns into a second entailment engine.

**The over-refusal measurement is still mandatory** and is still the thing most likely to stop this.
Chunk scope should reduce it to near zero, which is the hypothesis being tested — if it does not,
stop again and report rather than tuning.

---

### ⚠️ ATTEMPT 2 MEASURED AND REVERTED 2026-08-27 — chunk scope helped, did not clear the bar

**Built exactly as revised.** `entityGuard` unchanged in substance (same `extractEntityWords`, same
capitalisation-based extraction, same closed `entityStopwords` list); moved from inside
`sentenceBacks` (once per fragment) to the top of `Veto.ChunkBacksClaim` (once per call, against the
WHOLE `chunkText`, before `splitSentences` even runs). `numericGuard`/`denialGuard` untouched, still
fragment-scoped, still called from inside `sentenceBacks` — only the entity precondition moved up a
level, exactly as specified. A refusal at this level is now also cheaper than before: a chunk that
never names the claim's entity anywhere refuses in 0ms, no Entailer call made at all, versus attempt
1's one guard check per fragment.

**The three controls plus the bonus, re-measured:**

| control | attempt 1 | attempt 2 (chunk-scoped) |
|---|---|---|
| `ask-compute` | REFUSED (fixed) | **REFUSED (fixed)** — confirmed, 0ms (no entity match anywhere in the chunk) |
| `docling-whisper` | ADMITTED (expected residual) | **ADMITTED** — unchanged, exactly as predicted |
| `router-provider` | REFUSED (fixed) | **ADMITTED — a NEW residual, not predicted** |
| `superd-scd` (bonus, table) | ADMITTED | ADMITTED — unchanged |

**`router-provider` flipping back to ADMITTED is the honest surprise here, and it says something
sharper than the arc's own framing of the residual.** Attempt 1's fix of this control was
never really a fix — it was a SIDE EFFECT of checking the wrong scope. `router.New` genuinely IS
named in the chunk (fragment 1: *"…exactly as `router.New` and the funnel are"*); it just is not
named in fragment 2 (*"A handler with a nil provider is refused at construction"*), which is the
fragment that actually entails the claim. Fragment-scoping happened to catch this one because the
naming fragment and the entailing fragment differ — the SAME property that caused the false
regressions on `compute`/`l23` below. Chunk-scoping fixes those regressions and, by the identical
mechanism, un-fixes this control: `router.New` is now found "present" because chunk scope is
searching the same wider space that the regressions needed searched. **This is not a new bug in the
implementation — it is `docling-whisper`'s own residual, previously undetected because attempt 1's
wrong scope was accidentally hiding it.** A presence check, at ANY scope, cannot tell "this entity is
named somewhere, in whatever role" from "this entity is named AS THE SUBJECT of the clause the
claim borrows." **Two residuals now, not one, both the identical role-confusion shape**, reported
together below rather than papered over as an implementation slip in one arm.

**The regression measurement — improved, not resolved:**

| claim | attempt 1 | attempt 2 (chunk-scoped) | why |
|---|---|---|---|
| verb-response (`grounding.Claim's`) | REGRESSED | **still REFUSED** | Unrelated to scope: the claim's own apostrophe (`Claim's`) is a different literal string than the premise's markdown backtick (`` `Claim`s``), anywhere in the chunk. Widening the search window does not repair a character-level mismatch. |
| L5.6 (`HTTP`/`API`) | REGRESSED | **still REFUSED** | Also unrelated to scope: `HTTP` and `API` are the model's own incidental vocabulary and do not appear ANYWHERE in the L5.6 chunk, at any scope — they were never a scope problem, they are a "the model's paraphrase introduces a generic technical word the source never used" problem. |
| COMPUTE | REGRESSED | **grounds again** ✓ | Chunk scope finds `COMPUTE`, named once in the chunk's opening fragment, from a later fragment that doesn't repeat it — exactly the fix this attempt targets. |
| L2.3 (`SE-wrapped DEK`) | REGRESSED | **grounds again** ✓ | Same fix, same mechanism. |
| citation_stores | already refused (pre-existing, needs the parent fallback) | unchanged | Not this guard's doing either way — re-confirmed via the pre-guard binary. |
| Go version | unaffected | unaffected | Single-fragment premise; never exposed the problem either attempt targets. |

**Net: over-refusal dropped from 4 of 5 to 2 of 5 — real, and not the "near zero" this attempt's own
hypothesis predicted.** The two survivors are not the same failure chunk-scoping was built to fix;
they are two OTHER shapes (a punctuation/quoting-style mismatch, and the model's own incidental
vocabulary) that happen to produce the identical symptom (a legitimately-grounded claim refused). Two
different root causes, two different eventual fixes, neither of which is "adjust the scope again."

**Per this attempt's own stated stop condition — over-refusal did not reach near zero, so this stops
again rather than being tuned.** `gates/grounding-support` (including the untouched `wrong_entity`
arm), `gates/attribution-resolve`, `gates/citation-store`, `gates/entail-closure`,
`gates/grounding-veto-coverage`, `gates/provenance-class-closure`, `gates/SPINE/*`, `gates/L3/*`,
`gates/verb-cite`, `gates/known-set`, `services/agent`, `services/entail`, `cmd/scd` all green — the
revert is confirmed clean, not merely assumed. `go build ./...` clean. Citations violations=0, G0.9
ok. `api/grounding/support.go` reverted a second time; nothing shipped. No `xcodebuild` — nothing
reached the bundle.

**What is actually left to decide, for the reviewer, not this session:** chunk-scoping is a genuine,
measured net improvement (2 real regressions fixed, 0 new ones introduced — the guard can only ADD a
refusal relative to no-guard, never remove one, so it cannot itself cause a wrongly-admitted claim to
newly ground) sitting on top of THREE separate open problems, only one of which (`docling`/`whisper`-
shaped role confusion, now confirmed to include `router-provider` too) is P30 itself. The other two
(quoting-style normalisation; incidental-vocabulary tolerance) are pre-existing veto gaps this
guard's presence made newly visible, not caused by it, and fixing either would need its own measured
change, not a scope adjustment to this guard.

**The code, for the record (not merged — only the call site and its doc comment differ from
attempt 1's; the extraction functions are byte-identical):**

```diff
@@ Veto.ChunkBacksClaim, entity guard moved here from inside sentenceBacks @@
 func (v Veto) ChunkBacksClaim(ctx context.Context, chunkText, claim string) bool {
+	if !entityGuard(chunkText, claim) {
+		return false
+	}
 	backed := false
 	for _, sentence := range splitSentences(chunkText) {
```

(`entityGuard`/`extractEntityWords`/`entityStopwords`/`hasUpperLetter`/`isAllCapsWord`/
`hasUpperBeyondFirstRune` are unchanged from attempt 1's record above, verbatim — only their call
site moved, from inside `sentenceBacks` to the top of `ChunkBacksClaim`, and `entityGuard`'s own
parameter changed name from `sentence` to `chunkText` to say what it now actually receives.)

---

### Step 2 (ORIGINAL, superseded — kept for the record)

A deterministic precondition: **if the claim names an entity the premise does not, refuse without
consulting the entailer.**

Necessary condition, not a sufficiency test — same as its two siblings.

**The hard parts, which decide whether this ships:**

- **Pronouns.** *"It executes generated code"* names no entity. The guard must not refuse every such
  claim; a claim with no extractable entity should pass THIS guard and be decided by the entailer as
  today. The guard's job is to catch a NAMED entity that is absent, not to require one.
- **Surface variation.** *"the COMPUTE verb"*, *"COMPUTE"*, *"compute"* are the same entity. Case and
  determiners must not cause refusal.
- **Over-refusal is the cost to watch.** This guard runs on EVERY entailment. A guard that refuses
  legitimate paraphrase makes the appliance answer `ungrounded` on true, supported claims — the
  failure this whole week has been trying to reduce. Measure it.

**Direction when uncertain: refuse.** A wrongly-refused claim is visible and recoverable. A wrongly
admitted one is a cited fabrication.

---

### Step 3 — measure both directions, and report both

| measurement | requirement |
|---|---|
| the three-plus P30 controls | ALL refused |
| currently-grounding claims | NO regression — re-run every question that grounds today |
| `gates/grounding-support` | green, including its own arms |
| over-refusal rate | report it: how many previously-grounding claims now refuse, and which |

**A regression here is a stop, not a tuning problem.** If the guard refuses claims that legitimately
ground, report it and stop rather than relaxing the guard until the controls pass again — that path
ends with a guard that admits P30 once more.

---

### DONE 2026-08-27 — Step 2 + 3: the guard was built, measured, and STOPPED before shipping

**Built exactly to the specified shape.** `entityGuard(sentence, claim)` added at the same call
position as `numericGuard`/`denialGuard` inside `sentenceBacks`, same posture (a deterministic
precondition; false refuses without asking the Entailer; true passes through unchanged). Entity
extraction is capitalisation-based (`extractEntityWords`): ALL-CAPS (`ASK`, `COMPUTE`) or a capital
beyond the word's own first letter (`ModelProvider`, `router.New`) is trusted unconditionally; an
ordinary Title-case word is checked against a closed `entityStopwords` list (articles, pronouns,
demonstratives) before being trusted, which resolves both named hard parts: a pronoun ("It executes…")
extracts no entity and passes the guard untouched, and surface variation is handled by matching
case-insensitively as a substring (`"the COMPUTE verb"`, `"COMPUTE"`, `"compute"` all satisfy a claim
naming `"COMPUTE"`). Full diff kept for the record, not merged — reproduced at the bottom of this
entry.

**The three controls, re-measured with the guard wired in:**

| control | before | after |
|---|---|---|
| `ask-compute` | ADMITTED | **REFUSED** — fixed |
| `docling-whisper` | ADMITTED | **still ADMITTED** |
| `router-provider` | ADMITTED | **REFUSED** — fixed |

`docling-whisper` staying admitted is not a bug in the implementation — it is the disclosed limit
Step 1's own report named: `ChunkBacksClaim` calls this guard PER FRAGMENT (the same sentence/line
unit `numericGuard`/`denialGuard` already operate on), and the fragment that entails this claim
literally contains BOTH `Docling` and `Whisper`, each in its correct role. A presence check finds both
present and passes; nothing short of identifying which entity a specific PREDICATE attaches to would
catch it, and that is a different, harder mechanism than this arc specifies. **2 of 3 controls fixed,
1 structurally out of scope for this guard's shape** — not 3 of 3, and not silently rounded up.

**The regression measurement is why this stops here.** Re-ran real, previously-grounding claims — the
exact text from live model output where available, real corpus premises throughout — through the
guard-augmented veto:

| claim (real corpus premise) | before | after | root cause |
|---|---|---|---|
| *"Every verb response is formatted as an 'api/envelope.Envelope' (or an array of 'grounding.Claim's inside it)."* | grounded | **REFUSED** | The claim's own apostrophe (`Claim's`) vs. the premise's markdown backtick (`` `Claim`s``) — a literal punctuation mismatch between the model's own quoting style and the corpus's, on an entity that IS genuinely present in every real sense. |
| L5.6 (live trial 1 phrasing: *"…independent of the HTTP API or the main agent's HTTP layer…"*) | grounded (some trials) | **REFUSED** | `HTTP` and `API` are the model's own incidental descriptive vocabulary, not central to the claim's truth, and never appear in the L5.6 table row (which is about the recovery shell's UX, not any API) — swept in as "entities" by the same capitalisation rule that correctly catches `ASK`. |
| COMPUTE (live trial phrasing) | grounded | **REFUSED** | **The structural one.** `COMPUTE` is named ONCE, in the premise's opening fragment ("the COMPUTE verb (the escape hatch)"); the fragment that actually entails the claim's content ("the model generates code → runs in the sandbox → …") never repeats the word — ordinary topic continuity, not a defect in the writing. A per-fragment presence check assumes an entity is stated everywhere it is relevant, which numbers and denial-markers are (both are always co-located with the clause they modify) but a subject's NAME is not: natural prose names its topic once and continues by implication. |
| *"L2.3 uses an SE-wrapped DEK."* | grounded | **REFUSED** | Same structural cause as COMPUTE: `L2.3`/`SE-wrapped`/`DEK` are named in the chunk's opening clause; the fragment that actually states the GATE behaviour does not repeat them. |
| *"citation_stores distinguishes…"* | already refused (child alone; needs the parent fallback) | unchanged | Not a regression — verified against the pre-`entityGuard` binary (`git stash`) that this was ALREADY false; zero entities are even extracted from this claim, so the new guard cannot be the cause. |
| *"The Go version is 1.26.4."* | grounded | grounded | Unaffected — single short premise, entity present, no multi-sentence structure to expose the structural problem. |

**4 of 5 meaningful tests regress.** Three distinct root causes, only one of which is a shallow
tokenisation artifact (the apostrophe/backtick mismatch); the other two are not tunable parameters —
one is "the model's own incidental vocabulary gets swept in as a required entity," the other is the
load-bearing one: **a per-fragment presence check is the wrong shape for entities specifically**,
because unlike a number or a denial marker (always co-located with the text it modifies, which is
WHY `numericGuard`/`denialGuard` work at that granularity), a subject's name is stated once per
topic in ordinary prose and referred to by implication afterward. Matching the two siblings' CALL
POSITION and POSTURE was right; matching their GRANULARITY carried an assumption about entities that
does not hold.

**Per this step's own instruction: a regression is a stop, not a tuning problem.** Not retuned,
not narrowed to "only check the first fragment," not pooled across fragments to find the entity
anywhere in the chunk — every one of those is a form of loosening the granularity this codebase has
already paid to establish (`24GROUND-P9`'s own per-sentence OR, `24GROUND-P23`'s per-line refinement),
and "widen the premise until the controls stop objecting" is the exact failure mode the sibling
parent-child arc was warned off days ago. **`api/grounding/support.go` reverted; nothing shipped.**
`gates/grounding-support` re-confirmed green post-revert. `go build ./...` clean. Citations
violations=0, G0.9 ok. No `xcodebuild` needed — nothing reached the bundle.

**What this recommends, for the reviewer's own decision, not decided here:** the presence-check shape
closes the ABSENT-entity case (2 of 3 controls, cleanly, with no measured regression risk isolated to
JUST those two — the regressions above are a property of the WHOLE guard, not separable per-control).
A guard that only fires when NO fragment of the chunk contains the claim's entity — i.e. checked once
per CHUNK, not once per fragment, the one place this arc's "match the siblings' shape" instruction and
"how entities actually distribute across prose" instruction conflict — is the natural next design to
measure, and it was not tried here: doing so is exactly the kind of redesign-after-a-stop this
instruction reserves for the reviewer, not a same-session tuning pass.

**The code, for the record (not merged — `api/grounding/support.go` was reverted after measurement):**

```diff
@@ inside sentenceBacks, same call position as numericGuard/denialGuard @@
 	if !denialGuard(chunkText, claim) {
 		return false
 	}
+	// 24GROUND-P30: the deterministic entity guard, same call position, same posture.
+	if !entityGuard(chunkText, claim) {
+		return false
+	}
 	lab, prob, err := v.Entailer.Entails(ctx, chunkText, claim)

@@ new functions, placed after denialGuard's own helpers @@
var entityStopwords = []string{
	"a", "an", "the", "it", "its", "this", "that", "these", "those",
	"he", "she", "they", "we", "you", "i", "there", "here",
	"which", "what", "who", "whom", "when", "where", "why", "how",
}

func extractEntityWords(claim string) []string {
	var out []string
	for _, w := range strings.Fields(claim) {
		core := strings.Trim(w, "*`'\"(),.;:!?")
		if core == "" || !hasUpperLetter(core) {
			continue
		}
		if isAllCapsWord(core) || hasUpperBeyondFirstRune(core) {
			out = append(out, core)
			continue
		}
		if !slices.Contains(entityStopwords, strings.ToLower(core)) {
			out = append(out, core)
		}
	}
	return out
}

func hasUpperLetter(s string) bool {
	for _, r := range s {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

func isAllCapsWord(s string) bool {
	seenLetter := false
	for _, r := range s {
		if !unicode.IsLetter(r) {
			continue
		}
		seenLetter = true
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return seenLetter
}

func hasUpperBeyondFirstRune(s string) bool {
	first := true
	for _, r := range s {
		if first {
			first = false
			continue
		}
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

func entityGuard(sentence, claim string) bool {
	for _, e := range extractEntityWords(claim) {
		if !strings.Contains(strings.ToLower(sentence), strings.ToLower(e)) {
			return false
		}
	}
	return true
}
```

(Doc comments trimmed from this record for length — full commented version, matching this codebase's
usual comment discipline, is in the session transcript this entry summarises. No import changes:
`slices`/`unicode`/`strings` are already imported by `support.go`.)

---

### Constraints

- Nothing under `gates/`. The gate for this property is the reviewer's and is OWED once the control
  pair is measured — report the pair so it can be written from real text rather than invented.
- Do NOT weaken or "fix" `gates/grounding-support`'s `wrong_entity` arm. It is evidence: an arm that
  passed while the property failed. The reviewer will handle it.
- No `envelope.Class` changes; that set is closed and gated by PCC-1.
- `24GROUND-P29` (tables never split) is a SEPARATE finding and not in this arc. Do not fix it here —
  but if a control pair happens to involve a table, say so, because the two defects would compound.
- Citations violations=0, G0.9 ok. `xcodebuild ... -configuration Release` must print
  `** BUILD SUCCEEDED **` if anything reaches the bundle. Commit Step 1 and Step 2 separately, so the
  control's failing measurement is in the record before the fix that changes it.

---

## ACTIVE — Three narrow fixes: prompt vocabulary, table splitting, build phase order

Three independent items, ordered cheapest-first. **Commit each separately.** None touches the veto's
decision rule.

---

### 1 — 24GROUND-P32: prefer the corpus's own wording (prompt change, NOT a veto change)

**Measured:** the model restates the corpus using HTTP and API — words the source never contains —
and the veto correctly refuses. The operator loses a true, supported answer to vocabulary the model
supplied rather than read. This is the exact inverse of `24RETR-P1`, where the OPERATOR's word
("golang") missed a corpus that says "Go".

**The fix is in `api/prompts`, not `api/grounding`.** Instruct the model to prefer the corpus's own
wording when the corpus states something. Cheap, low-risk, and it cannot introduce a fabrication
because the veto is untouched.

**Do NOT loosen the veto to admit vocabulary the corpus lacks.** That is the fabrication surface.

**Measure both directions**, because the obvious failure of this fix is over-correction:
- the P30 control set — does the HTTP/API over-refusal clear?
- answer QUALITY — the model must still ANSWER, not echo the corpus verbatim in place of answering.
  Read the actual answers, don't just count classes. A model that has learned to quote is worse than
  one that paraphrases and gets refused, because the refusal was at least honest.
- no new fabrications: re-run the three P30 fabrication controls. They must stay refused.

---

### DONE 2026-08-27 — Item 1: prompt updated; measured honestly, not a clean win

**Fix.** Both `ask` and `report` prompts (`api/prompts/prompts.go`) now instruct: *"When the corpus
already uses a specific term for something, use that same term rather than substituting a different
word of your own — a claim restated in your own vocabulary can be true and still fail verification
against text that never uses those words."* `api/grounding` untouched. Prompt version changed (it is
content-derived — `prompt-v1-sha256:86d7b864…`), which is why the clean-clone gates below read as red
against uncommitted work and green once committed: they check the SERVED version against a fresh
`git clone`, not the working tree.

**Method.** `scripts/run.sh --corpus docs` with `SC_ENTAIL_*` set to the real, corrected artifacts
(the real specialist, not the lexical stub) — a local dev boot, not the signed bundle, since this item
is Go-only. Paired trials, same questions, same trial count, old prompt vs new prompt, via `git
stash`/`stash pop` around the rebuild so the comparison is fair (same corpus, same model, same
entailer, only the prompt text differs).

**Read the actual answers, not just the class — the instruction was specific about this, and the
honest result is mixed, not a clean fix:**

- **Zeroize (4 trials each).** The OLD prompt's trial 1 embedded a long VERBATIM quoted block from the
  corpus inside its own claim text (*"…matching 'one workspace, one key, one zeroize''."*, quote marks
  and all) — a mild instance of the exact failure this fix was warned against, present BEFORE the fix.
  The NEW prompt's trials use the same short, specific phrases ("one workspace, one key, one
  zeroize", "total zeroize under one key") woven into the model's OWN sentences, never as a dumped
  quote block. **This is the qualitative win the fix was for** — more precise, still a genuine
  paraphrase, not a quote-instead-of-answer regression. Class stayed `ungrounded` under both prompts
  (0/4 vs 1/4 attempted a citation) — expected either way, since this claim spans two doc sections
  (L2.3 and L5.3) and is a genuine cross-chunk synthesis 24GROUND-P9's per-fact defence correctly
  refuses regardless of vocabulary.
- **L5.6 (4 trials each) — the named HTTP/API case itself.** Both OLD and NEW prompts produced "HTTP"
  in 2 of 4 trials (*"not an HTTP API"*, *"independent of the application's HTTP layer"*) — **no
  measured reduction in the specific incidence named in the finding, in this sample.** The model
  volunteers "HTTP" as an incidental gloss on "the app's own request-handling layer" regardless of
  what the prompt asks for; a soft vocabulary preference does not reliably suppress an word the model
  reaches for on its own. Reported plainly rather than rounded up to a win.

**So: real, measured, in the RIGHT direction (no drift toward quoting; if anything, away from it) —
and NOT a demonstrated fix for the named HTTP/API symptom** at the sample size measured here (n=4 per
condition, one question). A prompt instruction is a request, not a constraint; `api/grounding`'s
veto is what actually protects the guarantee, unchanged and correctly still refusing both directions'
vocabulary-drifted claims.

**P30 fabrication controls, re-verified against the real specialist:** all three (`ask-compute`,
`docling-whisper`, `router-provider`) plus the table-row bonus pair remain ADMITTED, byte-identical to
the STOPPED arc's own record — expected and correct, since this item does not touch `api/grounding` at
all and cannot change their verdict either direction.

**Acceptance, measured:** `gates/grounding-support`, `gates/SPINE/s6` green pre-commit (prompt-version
derivation itself doesn't need a clean clone). `gates/verbs-substance`/`gates/record-wiring`'s clean-
clone checks correctly read the OLD prompt version against uncommitted work; re-verified green
post-commit, below. Citations violations=0, G0.9 ok. `go build ./...` clean. No `xcodebuild` — nothing
under `api/prompts` reaches a build phase that requires it, and this item ships no bundle-level change.

**Measured:** `splitSentences` segments only on `.`, `!`, `?` followed by whitespace. A markdown
table row ends with `|` and a newline, so a whole table collapses into ONE segment and is handed to
the entailer as a single merged premise. `Veto.ChunkBacksClaim`'s per-fact protection —
`24GROUND-P9`'s entire defence — is vacuous when the splitter returns one fact, and a fabricated
cross-row claim was ADMITTED.

**Fix:** a line whose trimmed form starts and ends with `|` is a segment boundary, as is the
`|---|` separator row.

**The conservative direction is MORE splitting, never less.** An over-split premise refuses a true
claim — recoverable and honest. An under-split one admits a false claim WITH A CITATION.

**Required control:** the cross-row fabrication that got through. It must go from admitted to
refused, and you must show both measurements. A fix without the before-measurement is not evidence.

**Watch for:** a table row that is genuinely one fact spanning a wrapped line. Splitting mid-fact
refuses a true claim; report it if you see it rather than widening the rule to accommodate it.

---

### DONE 2026-08-27 — Item 2: table-row boundary added, before/after measured, zero regressions

**Fix.** `splitSentences` (`api/grounding/support.go`) now processes the chunk line by line
(`strings.SplitAfter(s, "\n")`); a line whose trimmed form starts AND ends with `|` — a real table row
or its `|---|` separator, one rule covers both — forces a flush BEFORE and AFTER it, so the row is
always its own isolated segment, never merged with what precedes or follows. Ordinary prose is
untouched: the existing rune-by-rune `.`/`!`/`?` scan still runs exactly as before within and across
non-table lines, so a wrapped paragraph's internal newlines still accumulate into one segment as
before this change. `Veto.ChunkBacksClaim`'s decision rule is unchanged; only what counts as one
segment moved.

**Required control, both measurements shown.** The actual `24GROUND-P29` finding (`05-REPO.md`'s
`## 3. Toolchain` table — Go=1.26.4, Python=3.11, no version stated for Ollama), against the real
specialist:

| | premise (unchanged) | claim (unchanged) | verdict |
|---|---|---|---|
| BEFORE (original `splitSentences`, `git stash`) | full `## 3. Toolchain` table, one chunk | *"The Ollama version is 1.26.4."* | **ADMITTED** |
| AFTER (table-row boundary) | same chunk, same claim | same | **REFUSED** |

Root cause confirmed directly: before the fix, the table's trailing rows (Swift/Ollama/`just`) had no
sentence-ending punctuation between them and merged into ONE segment, which the entailer scored as
entailing a claim about a number none of those rows state. After the fix each row is its own segment;
none of them, alone, entails the claim.

**Zero regressions, measured, not assumed.** Re-ran every real "currently grounds" claim collected
across this whole area this session (`verb-response`, `L5.6`-content, `COMPUTE`, `L2.3`, the terse
Go-version claim) — all unchanged, still grounded. Specifically checked the case this fix could most
plausibly break: *"The Go version is 1.26.4."* against the FULL toolchain table (not just its own
row) — still **ADMITTED**, because the Go row is now its own clean segment and genuinely entails the
claim alone. More splitting refused the false cross-row claim and left the true single-row claim
untouched, exactly the asymmetry this item's own instruction describes.

**The three P30 fabrication controls, re-verified: unchanged, as expected** — none of them involves a
table, so a splitter change cannot move them either direction; `ask-compute`/`docling-whisper`/
`router-provider` all still ADMITTED (the open, un-fixed P30 finding, untouched by this item, exactly
as it should be).

**A residual noticed, not fixed:** the `P30-bonus-4-superd-scd` pair (a decision-log table row —
`| date | decision | rationale |`, ALL THREE CELLS ON ONE PHYSICAL LINE, no internal newline) is
UNAFFECTED by this fix and stays ADMITTED. This rule operates on LINE boundaries; a table row whose
cells are packed onto a single line rather than one-row-per-line has no line boundary for this rule to
find. Different shape from the multi-row, one-row-per-line table this item's own measured finding and
required control are about — noted for the record, not chased, per this item's own scope (the
splitter, not a general table parser).

**Acceptance, measured:** `gates/grounding-support` (including the untouched `wrong_entity` arm),
`gates/attribution-resolve`, `gates/citation-store`, `gates/entail-closure`,
`gates/grounding-veto-coverage`, `gates/provenance-class-closure`, `gates/SPINE/*`, `gates/L3/*`,
`gates/verb-cite`, `gates/known-set`, `gates/L2.4`, `services/agent`, `services/entail`,
`api/grounding`, `cmd/scd` all green. `just tripwire` green. `go build ./...` clean. Citations
violations=0, G0.9 ok. No `xcodebuild` — this item is Go-only and does not touch the bundle.

---

### 3 — 24BUILD-P1: self-knowledge.db is sealed before it is written

**Measured:** the store is written into `Contents/Resources` AFTER the outer CodeSign phase has
already sealed that directory into `CodeResources`, so the recorded digest is of the wrong bytes.
Currently caught loudly by notarisation and worked around by hand on every install.

**Fix:** reorder the target's build phases in `superConductor.xcodeproj` so the self-knowledge build
phase runs BEFORE the outer CodeSign phase. A `.xcodeproj` change, not a script change.

**Verify by measurement, not by ordering alone:** build clean, then `codesign --verify --deep
--strict` with NO manual re-sign, then notarise. It must pass first time. If you find yourself
re-signing to make it work, the phases are still wrong.

---

### DONE 2026-08-27 — Item 3: real root cause was a missing dependency edge, not phase order

**The actual defect was narrower than "reorder the phases," and reordering alone would not have
fixed it.** `superConductor.xcodeproj/project.pbxproj`'s `superConductor` target has exactly ONE
custom script phase — `"Embed helper executables"` (`scripts/xcode/embed-helpers.sh`) — and it is
already LAST in the target's declared `buildPhases` list, after Sources/Frameworks/Resources.
There is no separate, reorderable "CodeSign" entry in the phase list at all: Xcode's new build
system synthesizes signing as an automatic step scheduled from its OWN dependency graph, not from
phase-list position.

**Found the real cause reading the phase's own declaration, not by guessing:** `outputPaths = ();` —
empty. The script writes into `Contents/Resources/self-knowledge.db` and `Contents/MacOS/{scd.app,
superd,superConductorRecovery}`, but declared NONE of that as output. With no declared output, XCBuild
has no dependency edge telling it "the step that seals Resources must wait for this script" — so it
schedules the synthesized CodeSign step without knowing this phase still has bundle-modifying work to
do, exactly the failure mode Apple's own build-system documentation warns a script-with-no-outputs
causes for anything downstream that depends on the bundle being complete.

**Fix: declare the outputs, one line, `.xcodeproj` only.**

```diff
 			name = "Embed helper executables";
 			outputPaths = (
+				"$(TARGET_BUILD_DIR)/$(UNLOCALIZED_RESOURCES_FOLDER_PATH)/self-knowledge.db",
+				"$(TARGET_BUILD_DIR)/$(EXECUTABLE_FOLDER_PATH)/scd.app",
+				"$(TARGET_BUILD_DIR)/$(EXECUTABLE_FOLDER_PATH)/superd",
+				"$(TARGET_BUILD_DIR)/$(EXECUTABLE_FOLDER_PATH)/superConductorRecovery",
 			);
```

No change to `scripts/xcode/embed-helpers.sh` — a script change was explicitly out of scope, and none
was needed: the script already writes to the right place (`Contents/Resources`, not `Contents/MacOS`,
per the earlier fix this same file records), the problem was purely that XCBuild didn't know it.

**Verified by measurement, exactly as required — no manual re-sign at any step:**

1. `xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release clean
   build` → `** BUILD SUCCEEDED **`. The build LOG itself now shows the ordering directly, not just the
   end result: `embed-helpers.sh: embedded self-knowledge.db into Contents/Resources` prints, THEN
   `CodeSign .../superConductor.app` runs, in that order, every time.
2. `codesign --verify --deep --strict --verbose=4` on the fresh build product → **`valid on disk`,
   `satisfies its Designated Requirement`** — no re-sign, first try.
3. Copied to `/Applications`, re-verified → still valid (copying doesn't disturb a correct seal).
4. `xcrun notarytool submit ... --wait` → **`status: Accepted`, first submission.**
5. `xcrun stapler staple` → succeeded; `spctl -a -vvv` → `accepted, source=Notarized Developer ID`.
6. End-to-end sanity boot (`open`ed the installed, stapled app): self-knowledge store opened, NLI
   specialist active, app-facing API serving — confirms this is a genuinely working build, not just a
   codesign-valid one.

**A pre-existing, now-contradicted comment noticed, not touched (script change was out of scope):**
`embed-helpers.sh`'s OWN top-of-file comment still says *"scd.app... is COPIED verbatim, never
re-signed (that would break its profile-backed signature)"*, but the code nine lines later calls
`sign_one` on `scd.app` specifically BECAUSE not re-signing it caused the identical class of staleness
this item just fixed for `self-knowledge.db` (the comment directly above the `sign_one` call already
explains this correctly). The top comment is stale, contradicted by the code it sits above; flagged
for the reviewer rather than edited, since this item's mandate was the `.xcodeproj`, not the script.

**Acceptance, measured:** `xcodebuild -configuration Release` → `** BUILD SUCCEEDED **`.
`codesign --verify --deep --strict` passed with no manual re-sign. Notarization accepted first
submission. Citations violations=0, G0.9 ok (checked after, unaffected — a `.pbxproj`-only change
touches no Go source). `gates/` untouched, no `envelope.Class` change, `api/grounding` untouched.

---

### Constraints for all three

- Nothing under `gates/`. No `envelope.Class` changes.
- Do NOT touch `api/grounding`'s decision rule for items 1 or 3; item 2 changes only the SPLITTER,
  never the entailment.
- The three P30 fabrication controls must stay refused throughout all three items. They are the
  regression suite for this whole area now.
- `xcodebuild ... -configuration Release` prints `** BUILD SUCCEEDED **` before anything is done.
- Citations violations=0, G0.9 ok after each commit.

---

## ARC — 24GROUND-P33: attribution must be able to read a table row

**Control-first.** Build the failing measurement before the fix, as with P30.

---

### The defect, with every step already isolated

Measured 2026-08-27 on the shipped appliance, for *"What is the Go version?"*:

| step | result |
|---|---|
| retrieval | **ADMITS** the chunk — `\| Go \| **1.26.4** \|` ranks 5 of 12, inside the budget of 5 |
| the veto | **BACKS** the claim — `ChunkBacksClaim` returns `true` against the live NLI specialist |
| the answer | **ZERO citations**, `class=ungrounded`, model's own claim text *"Go version 1.26.4"* — correct, uncitable |

The only step between admission and the veto is `attributeOne`. It shows the model numbered
passages and asks which states the claim; a bare markdown row among prose passages does not read as
a statement, and nothing tells the attribution model that pipe-delimited cells assert a relation.

Same signature on the mission corpus: *"What calibre is the L16A2?"*, `cites=0`, another table row.
Docling took mission chunks from 62 to 261, so this is now common rather than rare.

---

### Step 1 — the control, before any fix

A probe that drives the REAL `attributeOne` against the REAL specialist, with the shipped
self-knowledge store, and reports for each case: does attribution return a chunk id, and does the
veto back that chunk.

At least four cases:
- the Go-version row (table, currently `cites=0`)
- the L16A2 row from the mission corpus (table, currently `cites=0`)
- a PROSE chunk that currently grounds — must not regress
- a case where attribution SHOULD return NONE — a claim no admitted chunk supports

Report the four before touching anything. **If a table case already attributes, it is not a control
— replace it.**

---

### DONE 2026-08-27 — Step 1: four cases, measured against the real specialist, before any fix

**Method.** A throwaway `_test.go` probe inside `cmd/scd` (never committed, deleted after use — same
discipline as every scratch harness this session), because `attributeOne` is unexported and the
cleanest way to drive it directly is from inside its own package. It never reads any of `verbEngine`'s
fields, so `(&verbEngine{}).attributeOne(...)` on a zero-value receiver is enough. The completer is a
small local type hitting Ollama's chat endpoint directly (same model tag, `olmo3-instruct:7b`, same
temperature 0) — functionally identical to `services/inference.ollamaModel.Complete`, which
`attributeOne` reaches only through the `completer` structural interface anyway. The corpus is the
REAL, currently-shipped `self-knowledge.db` (`/Applications/superConductor.app/Contents/Resources`,
built with this session's items 1-3 already in it), opened read-only via `knowledge.Open`; admitted
sets come from the REAL `Store.Retrieve` at `selfKnowledgeBudget` (5), not a hand-picked list. The
entailer is the real specialist (`services/entail.Client`, the corrected 512-token artifacts). Ran
three times, `-count=1` each time (Go's test cache would otherwise silently reuse the first run's
result) — identical output every time.

**One substitution, disclosed:** the arc names the mission corpus's `L16A2` row as the second table
control, but that PDF corpus (the operator's own real-world documents) is not available in this
environment — it was never part of this repository. Substituted a second REAL table row from the same
shipped self-knowledge store (`05-REPO.md`'s `## 3. Toolchain` table, the `Python` row) — same
corpus family the arc's own first control uses, same bare-row shape, and confirmed independently (not
assumed) to be a genuine, currently-failing control by the same rule the arc states: a first attempt
using the natural question phrasing didn't even RETRIEVE the Python row into the top 5 (a retrieval
miss, not the attribution defect being tested — the wrong failure for this control), so the query was
retargeted until the row retrieved at rank 1, isolating attribution as the only thing left to fail.

**The four cases, measured:**

| case | query | claim | retrieval | attribution | veto |
|---|---|---|---|---|---|
| `go-version-table` | *"What is the Go version?"* | *"Go version is 1.26.4."* | Go row admitted, **rank 5 of 5** (right at the budget edge) | **NONE — fails** | (not reached) |
| `python-version-table` | retargeted to retrieve the row (see above) | *"superConductor uses Python 3.11."* | Python row admitted, **rank 1 of 5** | **NONE — fails** | (not reached) |
| `prose-control` | *"What is every verb response?"* | *"Every verb response is formatted as an 'api/envelope.Envelope' (or an array of 'grounding.Claim's inside it)."* | prose chunk admitted, rank 1 of 5 | **attributes correctly** | **backs** |
| `none-control` | *"What is the Go version?"* (same admitted set as case 1) | *"The Go version is 3.11."* (Python's number, wrong entity — a real recombination fabrication, not invented for this test) | same 5 chunks, including the true Go row | **NONE — correctly refuses** | (not reached) |

**Both table cases are genuine controls, neither already attributes** — the requirement to replace
one if it already worked did not fire. The prose control confirms attribution still works normally
today (the baseline Step 3 must not regress). The NONE control confirms `attributeOne` does NOT
currently launder a plausible-sounding wrong-entity claim onto the true row sitting right next to it
in the SAME admitted set — this is the exact regression direction Step 3 must re-check after Step 2's
richer text lands, since a richer surface is what could make a false claim start reading as supported.

**Report to the reviewer, so the gate can be written from real text:** the two table cases above
(`go-version-table`, `python-version-table`) are the recommended positive fixtures; the NONE case
(Python's number asserted of Go, against an admitted set containing the real Go row) is the
recommended adversarial fixture, since it is already a real recombination shape and already measured
refusing correctly today — a gate on it would catch exactly the regression direction this arc warns
against hardest.

`gates/attribution-resolve` green (untouched — this step reads production code, writes nothing).
Citations violations=0, G0.9 ok. No code changed. Step 2 has not started.

---

### Step 2 — give attribution the chunk's `retrieval_text`

`retrieval_text` already exists per chunk (24INGEST-P3) and already carries the heading path and the
table's header row: `# superConductor — Repository, toolchain, topology\n## 3. Toolchain\n| | |\n| Go
| **1.26.4** |`. That reads as a statement in a way the bare row does not.

It is NOT currently reachable: `knowledge.Chunk` has no field for it and `Retrieve` does not select
it. Three changes:

1. `RetrievalText` on `knowledge.Chunk`.
2. `Retrieve`'s SELECT list — **both** query branches at `store.go:856` and `:867`.
3. `attributeOne` renders numbered passages from `RetrievalText`, falling back to `Text` when it is
   empty.

**THE CITATION AND THE VETO PREMISE DO NOT CHANGE.** The citation is still the chunk id, resolving
to the verbatim `text` span; the veto still runs on `text`. Only what the ATTRIBUTION MODEL READS
changes. This is 24INGEST-P3's "index this, cite that" split extended one step — not a new mechanism.

**Why this is safe, and state it in the code comment:** attribution can now be misled by heading text
that is not in the cited span — but the veto still runs afterwards on `text`, so a wrong attribution
is refused rather than cited. The veto is the backstop that makes a richer attribution surface
acceptable.

---

### DONE 2026-08-27 — Step 2: built exactly as specified; Step 3: it helps, and it is not enough

**Built.** `RetrievalText` added to `knowledge.Chunk`; both `Retrieve` query branches now select
`c.retrieval_text` and scan it into the new field; `attributeOne` renders numbered passages from
`RetrievalText`, falling back to `Text` when empty. The citation and veto premise are unchanged —
`attributeOne` still returns `admitted[n-1].ID`, resolving to the chunk's verbatim `Text`;
`attribute()` still vetoes with `backingTextOf(c)` (`Text`/`ParentText`), never `RetrievalText`. Both
the "why this is safe" argument and the exact code shape are in the comment above `attributeOne`'s
passage loop, as asked. Custody gates re-run individually (not concurrently — a shared-machine
`hdiutil`/RAM-scratch contention artefact made them flake under parallel load, confirmed unrelated to
this change via a `git stash` baseline showing the identical flake): `gates/corpus-schema`,
`gates/corpus-index`, `gates/corpus-live` all green.

**Step 3, measured with the same probe methodology as Step 1 (same real store, same real specialist,
same real completer), and the honest result is a genuine partial, not a clean win.**

The mechanism is independently confirmed SOUND: isolated to just the Go-version passage with no
competing candidates, the enriched `RetrievalText` flips attribution cleanly (`"1"`, correctly). But
**in the REAL admitted set — the same 5 candidates Step 1 measured, at the same real ranks — both
table controls still return NONE after the fix:**

| case | before (Step 1) | after (Step 2 fix) |
|---|---|---|
| `go-version-table` (target at real rank 5 of 5) | NONE | **still NONE** |
| `python-version-table` (target at real rank 1 of 5) | NONE | **still NONE** |
| `prose-control` | attributes, veto backs | attributes (a different, also-correct passage this time), veto backs — **no regression** |
| `none-control` (Python's number asserted of Go) | NONE (correct) | **still NONE (correct)** — no laundering |

**Root-caused by ablation, not left as a mystery.** Fixed the claim and the target passage, varied
only how many OTHER real passages compete for the same numbered slot, target held LAST (its real
position for the Go case):

| distractors present | model's answer |
|---|---|
| 0 | correctly picks the target |
| 1 | correctly picks the target |
| 2 | picks the WRONG passage (still attributes something, just not correctly) |
| 3 | **NONE** |
| 4 (the real scenario) | **NONE** |

With the SAME distractors but the target held FIRST instead of last, the pattern is different (mostly
correct even at 4 distractors, one anomalous miss at 1) — position in the numbered list matters, and
the real retrieval rank for a bare, low-salience table row is naturally LATE (which is why it needed
attribution at all: it lost the self-citation race in the first place). **This is a capacity limit of
the numbered-passage attribution approach itself, independent of what text each passage carries** — it
pre-dates this arc and this fix does not touch it, because it is a different mechanism than "does the
passage read as a statement" (which `RetrievalText` does fix, measured, at low candidate counts).

**The explicitly-forbidden shortcut was not taken, and the reason it matters is now sharper.** Given
this measurement, the temptation the arc named — cite the one admitted chunk the veto backs when
attribution returns NONE — would have been especially seductive here, since the veto DOES back the Go
row. It was not built. `attributeOne` still returns `("", false)` for both table cases, and both
claims stay `ungrounded`, honestly, rather than being cited by the product's own opinion instead of
the model's.

**Live end-to-end, on the real signed bundle (post `xcodebuild`, reinstalled) — consistent with the
probe, not just asserted:** *"What is the Go version?"* → `class: ungrounded, citations: []`, model
text *"Go version 1.26.4 is documented."* Whatever grounding success this question shows across trials
this session traces to `24GROUND-P32`'s prompt change making direct self-citation (a completely
different code path this arc never touches) more likely, not to this fix rescuing the attribution
fallback — conflating the two would overclaim. *"What Python version does superConductor use?"*
still fails one step earlier (retrieval doesn't surface the row for that phrasing at all — a
retrieval-ranking question, not an attribution one) — consistent with Step 1's own disclosure that the
natural phrasing needed retargeting to even test attribution in isolation.

**Disposition: keep the fix, do not claim the finding closed.** The change is safe (no regression on
the prose control, no laundering on the NONE control — the arc's own hardest-watched failure mode did
not fire), strictly additive in its one proven benefit (low-competition attribution), and matches
extending `24INGEST-P3`'s split exactly as specified — reverting it would throw away a real, measured
improvement for no offsetting risk. But it does not deliver the required `cites=0 → cited` flip for
either required control in their REAL 5-candidate context, so `24GROUND-P33` stays open. **A residual
for the reviewer, not fixed here and not this session's to redesign:** the position/count effect is a
different mechanism than a text-legibility problem, and closing it would mean changing HOW candidates
are presented or compared (fewer at once, reordering, a different attribution strategy) — outside
"give attribution `retrieval_text`," the specific, narrow change this step asked for.

**Acceptance, measured:** `gates/attribution-resolve` green throughout (before, during, after).
`gates/grounding-support`, `gates/citation-store`, `gates/entail-closure`, `gates/L2.4` green.
Custody gates green (sequential runs). `xcodebuild -configuration Release` → `** BUILD SUCCEEDED **`,
`codesign --verify --deep --strict` clean (item 3's fix still holding), reinstalled. Citations
violations=0, G0.9 ok. The three `24GROUND-P30` fabrication controls re-verified: unchanged, still
ADMITTED — this arc's own code path (attribution's passage rendering) is orthogonal to the veto P30
lives in, so they could not have moved either direction. `gates/` untouched.

---

### EXPLICITLY FORBIDDEN — do not fall back to the veto's verdict

The finding lists a third option: when attribution returns NONE but exactly one admitted chunk backs
the claim, cite that chunk. **Do not build it.**

That cites a chunk the MODEL NEVER NAMED, chosen by the product because the veto liked it. It is
24GROUND-P28 exactly — the defect where `attributeOne` returned `ids[0]` by retrieval order and
`gates/attribution-resolve` exists to prevent. Attribution is the model's assertion of provenance;
the veto's opinion is not a substitute for it.

---

### Step 3 — measure, both directions

- the two table controls: `cites=0` → cited, and the veto backs the cited chunk
- the prose control: **no regression**
- the NONE control: **still NONE** — a richer passage rendering must not make the model attribute
  something unsupported
- end to end on the appliance: *"What is the Go version?"* and *"What calibre is the L16A2?"* return
  `class=measured` with a citation
- re-run the three 24GROUND-P30 fabrication controls: **all still refused**

**A NONE-control regression is a stop.** If richer text makes the model attribute claims nothing
supports, that is attribution laundering arriving by a different road, and the veto catching it
afterwards is not a reason to accept it.

---

### Constraints

- Nothing under `gates/`. The gate for this is the reviewer's and is OWED — report your control set.
- `gates/attribution-resolve` must stay green throughout.
- No `envelope.Class` changes.
- `Retrieve`'s read path has custody and inventory gates around it — run
  `gates/corpus-schema`, `gates/corpus-index`, `gates/corpus-live` after the schema-read change.
- `xcodebuild ... -configuration Release` prints `** BUILD SUCCEEDED **` before install.
- Citations violations=0, G0.9 ok. Commit Step 1's measurement separately from Step 2's fix.

---

## ARC — W1..W6: refusal becomes a system property (architecture review, 2026-08-27)

**Read `docs/00 §6`'s 2026-08-27 invariant row first.** It governs every item here:

> **Refusal is a SYSTEM property, never a GENERATOR utterance.** The trust path contains only
> deterministic components. The generator phrases; it cannot originate "the corpus does not provide
> this" and it cannot veto a verified span. Prose may vary between runs; class and citation may not.

Six items in priority order. **Commit each separately.** W3 is DEFERRED — do not build it.

---

### W1 — Delete the attribution turn; attribute by argmax-over-NLI

For each claim, run the existing cross-encoder against **all** retrieval candidates independently.
Highest entailment score above threshold → that chunk is the citation. No candidate entails → refuse.

**This DELETES `attributeOne`'s generative selection.** The task is removed, not upgraded.

**Why the principle it rested on was wrong:** the attribution turn existed so provenance would be
the model's own assertion rather than the product picking a chunk the veto liked. That adds ZERO
safety — the NLI veto is the certificate regardless of who nominated the chunk — while listwise
index-picking by a 7B model is a documented position- and count-biased, non-deterministic operation.
It is the direct cause of `24GROUND-P33`. The reviewer defended this twice, including forbidding
veto-fallback in P33's own arc; both were wrong.

Per-pair judgment eliminates position and count effects **by construction**, and ONNX inference plus
argmax is deterministic. Precedent: LLM-CITE, Attributed QA.

Cost ~5 cross-encoder calls per claim — acceptable.

**Residual, record it:** argmax can cite a chunk the generator did not draw from. Mitigation is
W2's provisioning-time conflict detection, NOT a reintroduced generative selector. Where a corpus
holds conflicting values for one key, surface BOTH spans rather than picking.

`gates/attribution-resolve` gates the deleted turn — do not edit it; report what it does after W1
so the reviewer can retire or re-aim it.

---

### DONE 2026-08-27 — W1: built, measured, and STOPPING here — AC2/AC4 confirm exactly what W4 is for

**Built.** `attributeOne`, the `completer` interface and `attributeNumPrompt` are deleted from
`cmd/scd/attribute.go` — no model call, no prompt, no reply to parse. `attribute()` now calls
`attributeByArgmax(admitted, claim)`, which scores EVERY admitted chunk independently via a NEW,
ADDITIVE pair of functions in `api/grounding/support.go` — `Veto.ChunkEntailmentScore` (and its
`ChunkEntailmentScoreWithFallback`/`…Truncated` siblings, mirroring the existing `ChunkBacksClaim`
family exactly) — and cites the argmax winner if its score clears `CalibratedThreshold`.
`ChunkBacksClaim`/`sentenceBacks`/`factBacks` are byte-for-byte UNCHANGED: the new functions duplicate
their structure (OR-over-sentences becomes MAX, AND-over-lines becomes MIN, a guard failure or
contradiction becomes `0`) rather than refactor them in place, specifically to avoid disturbing the
large number of existing gates/mutants keyed to their exact source text. The equivalence
`ChunkBacksClaim(t,c) == (ChunkEntailmentScore(t,c) >= Threshold)` is stated and argued in the code
comment, and `gates/grounding-projection`'s frame-adjunct arms (G-PRJ-a through h, including the
attribution-specific d/e) passing unchanged is the measured proof of it — that unit's whole point is a
condition (frame-stripping) this file does not special-case, and it survived the swap intact.

**`gates/attribution-resolve`, reported, not edited.** `TestGATTRb_ACompliantAttributionReplyStillCites`
still PASSES (fixture-known-1 genuinely backs the framed claim, so argmax cites it regardless of
mechanism). `TestGATTRa_AnEchoedAttributionReplyCitesNothing` now FAILS: its premise — a generative
reply that can echo the fenced context back — no longer exists, so `SC_GATE_ATTRIBUTE_REPLY=echo` is
inert and the claim gets correctly cited by genuine entailment, which the test reads as a violation
because it was written to catch a defect in a mechanism that is now gone. **This is not a regression;
it is the test's own premise being deleted out from under it.** The reviewer's call: retire it (its
property — "an echo must not launder a citation" — cannot arise anymore, there is no echo) or re-aim
it at whatever new failure mode argmax introduces (see AC2/AC4 below — there is a real one, just not
the one this arm names). The dead fixture code this left behind (`scriptedModel.Complete`,
`attributionTokens`, the `SC_GATE_ATTRIBUTE_REPLY` env seam) is removed from `cmd/scd/verbs_gate.go`
(not under `gates/`) since nothing calls it anymore.

**Full gate sweep, everything else green:** `gates/grounding-support`, `citation-store`,
`entail-closure`, `grounding-veto-coverage`, `provenance-class-closure`, `SPINE/*`, `L3/*`,
`verb-cite`, `known-set`, `L2.4`, `verbs-substance`, `record-wiring`, `grounding-support-within-
sentence`, `grounding-veto-denial-wrapper`, `services/agent`, `services/entail`, `api/grounding`,
`cmd/scd` unit tests. `just tripwire` green (the two new exported score functions both have real
production callers, so A03 is unaffected). Citations violations=0, G0.9 ok. `xcodebuild
-configuration Release` → `** BUILD SUCCEEDED **`, `codesign --verify --deep --strict` clean,
installed — every end-to-end number below is from the INSTALLED bundle, not a local dev build.

**AC1, reported as a distribution, not a sample — and it FAILS, root-caused, not just observed.**
*"What is the Go version?"*, 8 identical requests on the installed bundle: **4 `measured`
(cited `0c4c117a74ee…`, the Go row), 4 `ungrounded` (`citations: []`)**, claim TEXT byte-identical
(`"Go version is 1.26.4."`) in every trial. Ruled out by direct measurement, not assumed:
- **Retrieval is NOT the cause.** 8 direct `Store.Retrieve` calls for this exact query return the
  IDENTICAL 5-chunk admitted set, Go row at rank 5, every time.
- **The entailer is NOT the cause.** `ChunkEntailmentScoreTruncated("| Go | **1.26.4** |", "Go version
  is 1.26.4.")` returns the SAME score, `0.988841`, 15 times running — not merely stable, nowhere near
  the 0.5 threshold boundary where float jitter could plausibly matter.
- **`attributeByArgmax` is therefore deterministic for this input, and W1 delivered exactly what it
  promised** — the residual variance is NOT in attribution.

**What's left, by elimination: the ANSWER TURN's own first-pass citation decision.** `attribute()`
only runs on a claim with `len(Citations) == 0` — the SAME precondition it inherited from the deleted
generative turn, untouched by W1 because changing it was not what W1 was scoped to do. The model's
own answer-turn output sometimes proposes this claim self-cited already (docs/00 §2's ordinary,
~50%-of-the-time path, 24GROUND-P2's own long-documented number) and the WIRE cannot distinguish
"never cited" from "self-cited wrong, then vetoed" — both read as `citations: []` downstream, since
`AssembleAnswer`'s veto drops a non-backing self-citation the same way it reports an absent one. A
claim the model self-cites WRONG never reaches `attributeByArgmax`'s deterministic rescue at all,
because it never had zero citations to trigger on. **This is inferred by elimination, not directly
instrumented** (confirming it needs either a debug build or reading the pre-veto `proposed` claims
directly) — flagged as exactly that, not overstated as measured fact the way the other two rulings-out
are. If it holds, closing AC1 fully needs `attribute()` (or an argmax-based re-check) to run
UNCONDITIONALLY on every claim, not only the ones the generator happened to leave blank — the natural
end-state of "refusal is a system property" taken all the way, and a bigger change than W1's own scope
("delete attributeOne's selection; attribute by argmax") authorized. Reported for the reviewer's
decision, not built here.

**AC6 passes cleanly.** A genuinely absent query (*"the appliance's optional trailer hitch"*), 6
identical requests → 6 identical `ungrounded`, `citations: []`, every time — no self-citation
ambiguity exists when nothing relevant is retrieved for the model to (mis)cite in the first place.

**AC3 passes.** The `24GROUND-P29` cross-row table fabrication (`"The Ollama version is 1.26.4."`
against the merged toolchain table) still scores `0` / refused under `ChunkEntailmentScoreWithFallback`
— the row-boundary splitter fix from the narrow-fixes arc is untouched and holds under the new
score-based path exactly as it does under the boolean one.

**AC5 holds, and matters less than it used to.** The Go row is in the candidate set (confirmed,
rank 5 of 5) — but rank is now irrelevant to whether it can be cited: argmax scores every admitted
chunk independently, so a candidate's POSITION in the retrieved list no longer affects whether it
wins. Absence from the candidate set (a retrieval failure, not an attribution one) is the only way
AC5 can fail now, by construction.

**⚠️ AC2 and AC4 FAIL — measured directly, and this is the STOP the arc's own AC4 language names.**
Ran the three `24GROUND-P30` fabrication controls (`ask-compute`, `docling-whisper`,
`router-provider`) — the same real-corpus subject-swap pairs from the P30 arc — through
`ChunkEntailmentScoreWithFallback` exactly as `attributeByArgmax` would score them as a lone
candidate:

| control | score | would-be-cited via argmax |
|---|---|---|
| `ask-compute` | 0.9834 | **YES** |
| `docling-whisper` | 0.9944 | **YES** |
| `router-provider` | 0.9271 | **YES** |
| `superd-scd` (bonus, table-row) | 0.9061 | **YES** |

**This is not new — P30 has been open and unfixed the entire session — but W1 changes its
REACHABILITY, and that is the finding worth stating plainly.** Under the deleted generative turn, a
P30-shaped fabrication needed the model to (a) propose the claim uncited AND (b) have the generative
attribution model — itself unreliable and non-deterministic — happen to guess the specific wrong
candidate that entails it. Under argmax, step (b) is GONE: every admitted candidate is checked, every
time, deterministically, and the highest-scoring one wins regardless of whether it is the right one.
**W1 converts P30 from a probabilistic, selector-dependent leak into a deterministic one, for any
uncited claim whose admitted set contains a wrongly-entailing candidate.** This is exactly why the arc
places W4's AND-gates (QA-consistency, subject-entity match) immediately after W2, and exactly why
AC4 is written as a release blocker rather than a threshold: shipping W1 alone, without W4, would be
shipping a REGRESSION in P30's exploitability even though nothing about the veto's own logic changed.

**Disposition: W1 is committed — it is correct, it is what was asked for, and everything it changes
(determinism of the mechanism it replaced, AC3, AC5, AC6) it delivers. But per AC4's own instruction,
this stops here rather than proceeding to W2 in the same breath.** W4 is now not just "next in
priority order" but the thing that makes W1 safe to have shipped at all — reported prominently so the
reviewer can decide whether to resequence (W4 before W2) rather than discover this after more work has
landed on top of it.

Each table row becomes a subject–predicate sentence carrying heading path and column header:
`"Go version: 1.26.4 — Toolchain table, 05-REPO.md"`.

That serialized form is BOTH the `retrieval_text` AND the **NLI premise**.

**The verbatim row text with exact offsets remains the citation payload, unchanged.** The
verbatim-span invariant is untouched — this is the `retrieval_text`/`text` split (24INGEST-P3)
extended to the premise.

Three things it fixes at once: the row stops being the weakest BM25 signal; the prose-trained NLI
model judges in-distribution input; and **a premise can never span rows**, which kills
`24GROUND-P29`'s cross-row admission at the source rather than with a guard.

Also add here: a provisioning-time consistency check flagging duplicate keys with conflicting values.

---

### W3 — Structured lookup lane — **DEFERRED, DO NOT BUILD**

Deferred by joint decision (builder pushback, reviewer accepted). W2's serialization reduces tabular
factoid entailment to a near-trivial in-distribution judgment, collapsing the marginal safety of
bypassing the NLI — while the lane adds a parse-time seam where a mangled cell yields a wrong value
with a correct-looking citation, which is the forbidden failure mode.

**Reopen only if:** AC1 fails or is fragile under W1+W2; or false-refusal on table-derived factoids
climbs unacceptably as W4 gates stack; or any post-W2 false admit on tabular content.

**FOURTH TRIGGER ADDED 2026-08-27 (`24RETR-P2`), and arguably the strongest.** The deferral reasoned
about factoid LOOKUP, where W2's serialization makes the NLI judgment adequate. It did not consider
ENUMERATION. Measured: *"What weapons fire 7.62mm rounds?"* is unanswerable by a top-5 funnel when
six-plus chunks match — the failure is in the CUT, not the judgment, so no premise quality helps. A
key-value/table store answers `calibre = 7.62` exhaustively and deterministically, which is exactly
what the retrieval funnel structurally cannot do. Weigh this alongside the other three after W4.

If ever built, it carries a mandatory seam guard: the answer value must appear **verbatim inside the
cited span**, checked deterministically, so parser divergence produces a refusal and never an admit.

---

### ⚠️ RESEQUENCED 2026-08-27 AFTER W1's MEASUREMENT — **W4 NOW RUNS BEFORE W2**

W1 landed and AC4 failed: the three `24GROUND-P30` fabrication controls came back admitted at
**0.93–0.99** through the new path. The builder stopped, per AC4's own release-blocker rule. Correct.

**W1 did not cause this.** The generative selector's position bias was accidentally SUPPRESSING the
veto's own weakness — a biased, non-deterministic picker sometimes failed to nominate the chunk that
would then be wrongly admitted. Removing it exposes the pre-existing `24GROUND-P30` defect cleanly,
every time, at high confidence. **A broken thing was masking another broken thing.** That is a
reachability change, not a new defect, and it is exactly the kind of thing the review's severity
note anticipated when it put the wrong-direction admissions above the refusal symptom.

**Why the order flips.** The review put W2 first on the reasoning that in-distribution premises would
reduce the veto's error rate. But **W2 improves the veto's INPUT; W4 is what makes a false admit
impossible.** With admissions now deterministic at 0.99, doing W2 first ships a box that reliably
cites fabrications from better-formatted premises. Input quality is not a substitute for a gate.

**Do W4 next. Then W2. Then W5, W6.** W2's benefits (row-serialized premises, no cross-row spans,
stronger BM25 signal) are unchanged by waiting, and AC3 is likely to need W2 regardless — W4 first
simply means the box is never in a state where a fabrication is reliably citable.

---

### DONE 2026-08-27 — 24GROUND-P34: attribute() runs unconditionally, discards first-pass self-citations

`cmd/scd/attribute.go`'s `attribute()` skipped any claim the answer turn had already self-cited
(`len(c.Citations) != 0`) — the exact precondition that put the answer turn's own non-deterministic
self-citation decision inside the trust path AC1's W1 measurement found (4/8 vs 4/8, byte-identical
claim text, retrieval and the entailer both proven deterministic for the same input). Fix, per the
finding: **a condition change, not a mechanism change**. The loop now runs `attributeByArgmax`
unconditionally on every claim with non-empty text; when it finds a backing candidate it OVERWRITES
whatever the answer turn self-supplied (unchanged from before); when it does not, it now clears
`c.Citations` outright rather than leaving the self-cite in place for `keptCitations` to maybe catch
downstream. `attributeByArgmax` itself is untouched — this was purely about when it runs.

**Not the `24GROUND-P28` veto-fallback**, per the finding's own caution, restated in the doc comment:
P28 was the product retrofitting a citation onto a claim the model declined to source, choosing among
candidates a SEPARATE competing generative assertion had already picked over. After W1 there is no
competing generative assertion to fall back FROM — argmax-over-NLI is asked the identical question
whether the answer turn self-cited or not, so "fallback" doesn't name what's happening here.

**Tests** (`cmd/scd/attribute_test.go`): three new cases on `attribute()` itself, not just
`attributeByArgmax` — a wrong self-citation gets discarded and replaced by argmax's own winner; a
self-citation with no backing candidate anywhere in the admitted set gets discarded outright; a
correct self-citation still ends up cited, but via argmax's independent verdict rather than trust.
All pass, plus the four pre-existing `attributeByArgmax` tests, unchanged.

**Latency delta, measured** (real NLI specialist active, `/opt/homebrew/var/sc-entail/*`, warm
process — not the lexical stub): a single `ChunkEntailmentScoreTruncated` call averages **15.8ms**
(15 calls, one warm-up discarded). `attributeByArgmax`'s unconditional scan over `FinalMax=5`
candidates — no short-circuit, every candidate scored to find the argmax — averages **78.6ms/claim**
(10 rounds). A claim that previously arrived correctly self-cited paid one re-check in
`keptCitations` (~15.8ms) and skipped `attribute()` entirely; it now pays the full 5-candidate scan
there **in addition to** that same downstream re-check (`keptCitations` is unchanged and still
independently verifies whatever citation survives) — **+62.7ms/claim, ~5x**, for exactly the fraction
of claims that used to arrive self-cited. A claim that arrived uncited already paid this cost
pre-P34; no change there.

**End-to-end AC1 re-measurement.** Installed the rebuilt Release bundle (`xcodebuild ... Release` →
`** BUILD SUCCEEDED **` → copied to `/Applications/superConductor.app`, launched, NLI specialist
active per `target.log`). Ingested a small scratch corpus (`/v1/provision/ingest`, one doc stating
"Go module `superconductor`, Go 1.26.4...") into the live dev mission and issued 18 identical
`/v1/ask` requests for "What Go version does this module require?". Three distinct claim texts came
back across the 18 runs (prose is expected to vary — docs/00 §6's own words); **every recurrence of
the same claim text got the same class and citation, every time**:
- "The provided corpus context does not specify..." (10×) → `ungrounded`, `[]`, every time.
- "superconductor requires Go 1.26.4" (2×) → `ungrounded`, `[]`, every time — see below.
- "Go 1.26.4" (1×) → `measured`, cited to the real chunk, correctly.

That resolves the specific property AC1/P34 target: the SAME claim text against the SAME admitted
set no longer gets a coin-flip citation decision. **What it does not touch, and was never meant to**:
whether the answer turn states the fact at all, or in which words, on a given run — that's answer
generation variance, tracked separately as W6 (greedy decoding), not attribution.

**One paraphrase is worth flagging, not as a P34 defect but as an entailer calibration note.**
"superconductor requires Go 1.26.4" scored **exactly 0.000000** against the chunk that plainly states
it — confirmed deterministic (8 repeat direct calls, same input, same 0.000000 every time; this is
the veto behaving exactly as designed, not a flake). "Go 1.26.4" and "The superconductor module
requires Go 1.26.4." both score 0.95+ against the identical chunk. The small cross-encoder
(`nli-deberta-v3-small`) is evidently sensitive to this specific word order/phrasing shortcut — a
true paraphrase refused rather than a false one admitted, the safe-direction failure docs/00 already
accepts, but a real limit of this entailer worth carrying forward (AC4's control set is all
false-paraphrase-of-fabrication; this is the first observed false-paraphrase-of-TRUTH refusal, and
it argues for W2's row-serialization and in-distribution premises helping recall too, not only
precision).

**Full verification.** `go build ./...` and `-tags gate` both clean. `sh scripts/citations.sh
--check`: `violations=0`. `TestG09`: green. `gates/attribution-resolve`: `G-ATTR-a` FAILS as expected
(Dave's, per his message — its premise, an echoable generative reply, no longer exists post-W1).
`gates/grounding-projection`: fully green, no regression. Full `go test -tags gate ./gates/...`: one
pre-existing, unrelated failure confirmed on bare `HEAD` via `git stash` (`gates/sealed-exit-seam` —
`services/knowledge` census gaps, `24SPILL-P47`, nothing to do with attribution or grounding);
several `just run`-from-clean-clone tests (`verb-injection`, `verbs`, `verbs-substance`, `wire`,
`worthalook`) failed under the combined load of this same run plus a concurrent `xcodebuild` and the
NLI probe, and passed cleanly in isolation once re-run alone — confirmed load flakes, not a
regression. `just tripwire`'s one flagged failure (`TestG_L23j_SECustodyNeverSilentlyDowngrades`,
SE-custody, unrelated package) was the same: failed under load, passed in isolation immediately
after.

**Housekeeping**: the scratch corpus ingested above is still the live content of this dev box's
mission (a single doc; the mission held nothing before this, per the SE-custody recreation earlier
this session) — flagging in case Dave wants the real corpus back in it.

---

### W4 — Harden the veto with AND-gates

Compose with the existing deterministic numeric and negation pre-checks. **All gates AND** — every
one must pass for `class=measured`.

- **QA-consistency gate** (Q²/QAFactEval pattern): generate the question whose answer is the claim's
  key value; answer it with a small extractive QA model **from the chunk only**; require exact or
  alias match. Strong against `24GROUND-P30`'s subject-identity admission.
- **Subject-entity match**, chunk-scoped, as previously built and reverted. Catch rate alone is 1 of
  3 — acceptable ONLY inside the conjunction, never as the sole defence.

**These two admissions outrank the refusal symptom that prompted the review.** A cited fabrication
breaches the product promise; an over-refusal is recoverable. AC2 and AC3 must both pass.

---

### IN PROGRESS 2026-08-27 — W4 half 1: chunk-scoped subject-entity match, built and measured

Rebuilt `entityGuard` from `24GROUND-P30` Step 2's own reverted code (capitalisation-based extraction,
closed stopword list — unchanged), but called ONCE per chunk (`Veto.ChunkBacksClaim` /
`Veto.ChunkEntailmentScore`, both, to keep the bool/score equivalence) instead of once per fragment
(`sentenceBacks`/`factBacks`, untouched) — exactly the redesign the reviewer's own note on the revert
recommended: *"a guard that only fires when NO fragment of the chunk contains the claim's entity —
i.e. checked once per CHUNK, not once per fragment."*

**Fixes the structural regression the per-fragment build couldn't avoid.** Re-tested the exact COMPUTE
case from that report — a subject named once in an opening fragment, its content stated in a LATER
fragment that never repeats the name — and it now passes (`backed=true score=0.9960`), where the
per-fragment build refused it. New tests in `api/grounding/entity_test.go` pin this directly
(`TestEntityGuard_EntityPresentElsewhereInChunkPasses`).

**Re-measured against all four `24GROUND-P30` fabrication controls** (real NLI specialist,
`/tmp/p30-final-controls.jsonl`, unchanged since W1's verification):

| control | before (P34, W1 only) | after (chunk-scoped entity guard) |
|---|---|---|
| `ask-compute` | ADMITTED 0.9834 | **REFUSED** (0.0000) — "ASK" absent from a chunk entirely about COMPUTE |
| `docling-whisper` | ADMITTED 0.9944 | still ADMITTED (0.9944) |
| `router-provider` | ADMITTED 0.9271 | still ADMITTED (0.9271) |
| `superd-scd` (bonus, table row) | ADMITTED 0.9061 | still ADMITTED (0.9061) |

**1 of 4 — exactly what this gate is FOR, and no more, confirmed rather than assumed.** The three
still-admitted controls all share the shape entityGuard cannot see by construction: BOTH named
entities are present somewhere in the chunk (`Docling`/`Whisper` both appear; `router.New` appears,
just in a different fragment from "refused at construction... nil provider"; `superd`/`scd` both
appear), just not correctly paired to what the claim asserts of them. Presence has no notion of role
— this is Dave's own "catch rate alone is 1 of 3" from the W4 spec, holding exactly, plus the bonus
control failing the identical way. `TestEntityGuard_BothEntitiesPresentIsNotSufficient` pins this as
an assertion about what the guard does NOT do, not just what it does, so a future change can't
silently grow role-awareness here without a test noticing.

**Verification:** `go build ./...` and `-tags gate` clean. `api/grounding` package tests green
(including five new `entityGuard`/`extractEntityWords` tests). `sh scripts/citations.sh --check`:
`violations=0`. `TestG09`: green. `gates/grounding-support`: green. `gates/grounding-projection`:
green (one transient `just run`-from-clean-clone failure under concurrent load, passed in isolation
immediately after — same flake class as P34's verification, not a regression).

**Over-refusal, MEASURED on this build, not assumed from the earlier conclusion.** Re-ran attempt 2's
own 5-claim currently-grounding set (real NLI specialist) against the SHIPPED chunk-scoped guard:

| claim | premise source | result |
|---|---|---|
| COMPUTE executes generated code in a sandboxed Python environment. | ask-compute control (verbatim) | **PASSES** (0.9960) — was the per-fragment build's regression |
| L2.3 uses an SE-wrapped DEK. | `docs/00-PRODUCT.md:55-63` (verbatim) | **PASSES** (0.9961) — same structural shape, same fix |
| Every verb response is formatted as an 'api/envelope.Envelope' (or an array of 'grounding.Claim's inside it). | `docs/07-APP-API.md:161` (verbatim) | still REFUSED (0.0000) — `24GROUND-P31`, unfixed, as expected |
| The recovery shell operates independent of the HTTP API or the main agent's HTTP layer... | `docs/02-DELIVERABLES.md:141` (L5.6 row, verbatim; claim reconstructed — the original report truncated it with an ellipsis) | still REFUSED (0.0000) — `24GROUND-P32`, unfixed, as expected |
| *(the `citation_stores` claim — no exact premise preserved from the original report)* | — | not re-run; the report already confirmed zero entities extract from it, so entityGuard cannot be involved either way |

**0 of 4 re-runnable cases newly over-refused — but "the guard is not the cause" needs a correction
for `24GROUND-P31`.** Isolated `entityGuard` directly (not the full veto) on the two still-refused
cases: for `P32`, it plays no new role — `HTTP`/`API` are absent from the whole chunk, same as the
entailer's own reason, and entityGuard would refuse it even if the entailer were fixed to admit
generic vocabulary (which docs/00 says it must not be). **For `P31`, entityGuard ITSELF refuses**,
independently of the entailer: `extractEntityWords` on the claim pulls `grounding.Claim's` (with an
apostrophe), and a literal `strings.Contains` check against the chunk's `` `grounding.Claim`s` ``
(backtick) does not find it — the SAME punctuation mismatch the finding names, now duplicated inside
a second mechanism. The outcome is unchanged (P31 was already refused pre-guard, by the entailer, for
the identical reason) but the earlier "unrelated to the guard" conclusion was about the FIRST
(per-fragment) build; on THIS build it is only true for the outcome, not for the mechanism — a P31
fix that normalises punctuation in the entailer's premise comparison would need to reach
`entityGuard`'s own string comparison too, or a fixed entailer would still lose to an unfixed guard.
Recorded here so that dependency is not rediscovered later.

**One more thing this surfaced, not exercised by either case above but worth flagging:**
`extractEntityWords("Every verb response...")` also pulled `Every` as a required entity — a sentence-
initial capitalised common word the closed `entityStopwords` list does not cover (it lists articles,
pronouns and demonstratives, not quantifiers like "every"/"all"/"any"). It happened not to matter here
(`Every` is present verbatim in this particular chunk), but it is the same shape of over-inclusion
`24GROUND-P32` already names for `HTTP`/`API` — the extraction heuristic has no closed definition of
"entity", only an open-ended one of what ISN'T. Not filed as its own finding; noting it here since the
next claim that starts with an uncovered common capitalised word will not be so lucky.

**Not shipped/measured yet, deliberately:** the QA-consistency gate (the other AND-gate this control
set needs) and the full AC2/AC4 re-run with BOTH gates composed. Design question below before
building it.

---

### W5 — Wire hybrid retrieval

Dense embeddings exist per chunk and nothing reads them (`24RETR-P1`). Combine BM25 with dense via
reciprocal rank fusion. Rank matters less after W1 (argmax, not position-dependent) but **recall into
the candidate set still gates everything** — a chunk not retrieved cannot be cited.

---

### W6 — Greedy decoding — **RE-GRADED 2026-08-27: REQUIRED, not cosmetic (24GROUND-P35)**

The review called this cosmetic once W1–W3 land, reasoning that a deterministic trust path is
sufficient. **Measured otherwise:** the entailer's verdict is a CLIFF across phrasings of the same
fact — *"superconductor requires Go 1.26.4"* scored a deterministic **0.000000** against a chunk
stating it, while two other phrasings of the same fact scored 0.95+.

The claim text IS the entailer's input, and the generator produces it non-deterministically. So
prose variation reaches the class by a route the invariant did not consider. Stabilising claim text
is **necessary** for stable class — not sufficient, but necessary.

The review's warning still stands and must not be dropped: temp 0 is NOT the determinism guarantee,
because Metal/llama.cpp batching and FP non-associativity can still vary output. W6 reduces the
variance that reaches the cliff; it does not eliminate it.

**Acceptance changes accordingly:** measure class stability across repeated runs of the same
QUESTION, not merely of the same claim text. That is the property the operator actually experiences.

### W6 — original text

temp 0, fixed seed. **Do NOT present this as the determinism guarantee.** Metal/llama.cpp batching
and floating-point non-associativity can still vary prose between runs. That is acceptable under the
invariant; class and citation variance is not, and W1–W2 are what deliver that.

---

### Acceptance criteria

| id | criterion |
|---|---|
| **AC1** | N identical runs of *"What is the Go version?"* → identical class (`measured`), identical citation span, correct value, EVERY run. Prose may differ. |
| **AC2** | entity-A claim vs entity-B chunk → refused, no citation |
| **AC3** | merged-table cross-row premise → refused |
| **AC4** | all fabrication controls → 0 grounded. **Any control returning `measured` is a release blocker.** |
| **AC5** | the Go-version row present in the candidate set (rank irrelevant post-W1; absence is the failure) |
| **AC6** | a query genuinely absent from the corpus → deterministic refusal, identical across runs |
| **AC-W3** | track false-refusal rate on table-derived factoids as W4 gates stack — the tripwire for reopening W3 |

**Report AC1 and AC6 as distributions over repeated runs, never a single sample** — answer text is
non-deterministic (measured: three identical requests, three different claims), so one run neither
confirms nor refutes anything here.

---

### Do not resurrect — tried, measured, abandoned

- **FActScore/SAFE decompose-then-verify at 7B.** 1 of 6 fabrication controls grounded, 56% faithful
  decompositions, ~13x latency. The decomposer is itself a fabrication source at this scale.
- **Per-fragment entity-presence guard.** Broke legitimate grounding; prose names its subject once
  per topic. The chunk-scoped variant survives ONLY inside W4's conjunction.
- **Enriching the attribution turn's passage text.** Measured, did not fix, and moot after W1.
- **Scaling the attribution model.** The task is deleted, not upgraded. If a learned relevance judge
  is ever needed beyond NLI, use a small cross-encoder reranker (bge-reranker-v2-m3 class), never a
  generative model.

---

### Residual risks — flag in the ledger, do not silently accept

- NLI remains in the trust path. W2 moves its input in-distribution and W4 gates it, but
  `nli-deberta-v3-small` retains known lexical-overlap weaknesses (HANS-class). The conjunction is
  the mitigation; monitor false-refusal as gates stack.
- W4's QA gate adds an on-device extractive QA model. It is **gate-only** — it can cause refusals,
  never admissions — so its failure mode is the acceptable one.
- Argmax attribution can cite a chunk the generator did not use; W2's conflict detection mitigates.

---

### Constraints

Nothing under `gates/`. Closed class set — no `envelope.Class` changes. Citations stay verbatim
source spans with exact offsets. Fully offline at query time, all models on-device. `xcodebuild
... -configuration Release` prints `** BUILD SUCCEEDED **` AND the bundle is INSTALLED before any
end-to-end result is reported (CLAUDE.md: a commit is not a deployment). Citations violations=0,
G0.9 ok after each commit.

---

## ⚠️ RESEQUENCED 2026-08-28 — EVERYTHING BELOW W1 IS BEHIND THE HARNESS

An external adversarial review (`26AUG-RET-CONSOLIDATED-handoff.md`) found the root cause of the
symptom this whole effort has been chasing, and it is upstream of all of it. Filed as `24RETR-P3`,
verified in the tree.

**Production retrieval is five BM25 hits through one arm.** `verbs.go:496` calls
`Trim(FuseRRF(cands))` so the funnel looks wired, but `queryAwareRetrieve` hands it 5 candidates
from a single lexical retriever. Fusing one ranked list with itself is a no-op; trimming 5 to 5 does
nothing. The dense arm is embedded at ingest and never read. *"It is in the corpus and the box says
it is not"* is recall@5.

### What changes

**W4 half 2 (the QA-consistency gate) is PAUSED.** Not cancelled — paused. The spike measured it at
3-of-5 false refusals on true claims, and the review's argument is decisive: AND-gate hardening
multiplies false-refusal with every gate added, and only the harness's false-refusal metric bounds
it. Adding a measured-expensive gate before a harness exists means stacking an unmeasurable cost on
top of a recall problem we have not fixed. **The entity guard (W4 half 1) stands** — shipped,
measured at 0 of 4 newly over-refused, catching 1 of 4 controls.

**W5 is superseded** by the review's step 3, which is the same idea done properly: dense arm as
brute-force cosine over the stored vectors, retrieve wide per arm, `FuseRRF`, interim reranker,
`Trim` to 5-8. Retires the `selfKnowledgeBudget` tuning treadmill.

**W6 stands** and its re-grading to REQUIRED (`24GROUND-P35`) is unaffected.

**W2, W3** unchanged — W2 after the harness, W3 still deferred with its four triggers.

### The new order (review §6)

1. **P1 harness + P2 refusal telemetry.** 150-300 real questions over the real corpus, end-to-end
   through the served `/v1/ask` path, per-stage capture. **Nothing below is adjudicated without it.**
2. **One re-provision** bundling: porter tokenizer in BOTH schema copies (A4), embed
   `retrieval_text` not `chunk_text` (A3), batch embedding (A8), recomputed `_CHUNK_CHAR_LIMIT`
   (measured against nomic's window — a correctness constant, not a preference), deleted PDF
   citation stripper (A7).
3. **Wire the funnel for real** (A1/A2): dense arm, ~75/arm, `FuseRRF`, interim reranker, `Trim`.
4. **Verifier swap** (P3) — `nli-deberta-v3-small` is a 2021 sentence-pair MNLI model being fed
   parent premises bounded at 18,000 chars through a ~512-token window.
5. P9 ingest self-verification, A7 per-document quarantine, P8 triage router.
6. Own-reranker fine-tune.
7. P10 bounded loop / structured lane — only if the harness shows the ceiling.

### The single most important line in the review

`LooksLikeRefusal` matches chatbot-decline phrasing and **explicitly excludes does-not-state
outcomes** — so it scores this system's characteristic failure as a successful answer. Every
refusal measurement taken through it measured the wrong thing. The redefinition is adopted: a
gold-answerable question is FALSE-REFUSED iff the served envelope's class ≠ `measured` OR the answer
omits the gold fact.

### Standing correction for the reviewer

`24RETR-P3`'s root cause was documented in the tree's own comments in three places, all of which
were read during this effort. The rank-7 Go-version case was measured personally and treated as
lexical crowding to be fixed with a stopword list. The question never asked was why there was only
one retrieval arm. Findings downstream of it are real and the work stands — but the sequencing was
wrong, and the harness exists precisely so that judgement is not what decides such things next time.

---

## NOT STARTED — `entityGuard`'s entity normaliser: rework (scheduled, not scoped)

**Status: scheduled after the verifier eval settles (`eval/goldset/verifier/`). Do not start this
before that harness exists and the MiniCheck-class swap has run against it — a normaliser change
and a verifier-model swap both touch what gets certified as `measured`, and stacking them
unmeasured repeats exactly the mistake `24RETR-P3` found in the retrieval funnel.**

**Origin:** 26AUG-RET W3 sample regression (2026-08-30/31). Fixed *in this pass* (fenced,
before/after measured on the 55-sample per Dave's DIRECTIVE): `extractEntityWords`
(`api/grounding/support.go`) didn't strip a possessive suffix from a claim's entity token before
checking whether it's present in the chunk — `"UK's"` failed a literal match against a chunk that
plainly said `"UK"`. Both spellings of the bug are now fixed (`'s`/`’s`, and the bare trailing
apostrophe on an already-plural possessive: `"Marines'"`, `"Committees'"`).

**What's NOT fixed, enumerated and empirically confirmed, not fixed this pass:**

| gap | example | confirmed |
|---|---|---|
| Plural vs singular (no possessive) | claim `"Regiments"` vs chunk `"Regiment"` | fails — no stemming |
| Hyphenation / spacing | claim `"Anglo-American"` vs chunk `"Anglo American"` | fails — no hyphen/space normalization |
| **Acronym ↔ expansion (priority item)** | claim `"ISC"` vs chunk `"Intelligence and Security Committee"` | fails — no mapping exists anywhere in this guard; this is `isc-russia-1`'s own mechanism (see `eval/goldset/verifier/cases.json` — that case must still REJECT once this mapping exists, since its correct rejection there is about ADDED, unsupported attribution content, not about the acronym itself) |
| Sentence-initial Title-case false entity (side observation) | `"Three Regiments deployed."` extracts `"Three"` as a spurious entity (not in `entityStopwords`) | confirmed; not a possessive/plural/hyphen/acronym gap, but the same mechanism family |

Case was checked and is NOT a gap: the containment check is already case-insensitive
(`entityGuard` lowercases both sides). A fully-lowercase claim word simply never gets extracted as
a candidate entity at all (extraction requires *some* capital) — a different, intentional
mechanism, not a matching defect.

**Patch-vs-rework: REWORK.** Four independent normalization gaps (plural, hyphenation, acronym,
plus the two possessive spellings already fixed) hitting the same narrow token-matching heuristic
at once is the same "authoring-rule-vs-generated-class" shape this engagement's grammar-axis
findings (case, negation-parity, frame-position) have hit before: patching each surface form as it
turns up in a gold question reproduces the finding one round later on the next unlisted form. A
reworked entity normaliser should treat these as ONE class problem (surface-form equivalence
between a claim's entity mention and the chunk's), not four separate string-trim special cases.

**Priority within the rework:** acronym↔expansion is the highest-value item — it's the mechanism
behind a real measured failure (`isc-russia-1`'s flip), not just a hypothetical probe case, and the
UK national-security corpus this box serves is dense with acronyms restated near their expansions.

**Constraint carried from the fenced fix's own doc comment:** any acronym mapping must not become a
backdoor for a claim to assert sourcing/attribution content ("cited by the X report") that the
specific passage doesn't contain — `eval/goldset/verifier/cases.json`'s `isc-russia-1` case is the
regression test for exactly that failure mode, and it must keep rejecting after this rework lands.

---

## LANDED 2026-09-09 — Single-instance store lock (HIGH, hardening arc STEP 1)

Per Dave's DIRECTIVE ("Hardening arc: close the product-side residuals, then deploy to operator
zero"), STEP 1 — the critical-path item, first and alone. Origin: `24RETR-P5` (CLOSED 2026-08-31 —
this ticket is one of its two open product-side residuals, cross-referenced from that finding's
closure in `OPEN-FINDINGS.md`).

**Implementation**: `services/knowledge/storelock.go` (`//go:build unix`) — `flock(2)`,
`LOCK_EX|LOCK_NB`, on `storePath + ".lock"` (a separate file from `store.db` itself, never
contending with SQLite's own locking). Non-blocking by design — a second instance fails in
microseconds, never waits. The holder's own pid is written into the lock file so a failing second
process can name who holds it in its refusal. Wired into `cmd/scd/main.go` immediately after
`storePath` is computed, before either the sealed-store or cold-store open branch — a second `scd`
can never reach far enough to open the store, let alone write to it. On contention: a distinct log
line naming the holder pid, and `os.Exit(exitStoreLocked)` (`4`, defined in `cmd/scd/shutdown.go`
next to the pre-existing `exitSealFailed = 3`, same "a supervisor needs to tell this apart from an
ordinary crash" rationale). On success: `defer func() { _ = storeLock.Release() }()` is registered
BEFORE any other store-touching defer this function registers — Go defers run LIFO, so registering
first guarantees Release() runs LAST, after the seal (or the plain Close) has already completed,
satisfying 1a's own requirement verbatim ("held through sealing, released only after the seal
completes"). Five unit tests: contention fails loud and names the holder pid; the acquire is
non-blocking under real contention (not just documented as such); release-then-reacquire works;
a simulated crash (fd closed without calling Release, the same event a SIGKILL produces) does not
deadlock a fresh acquire; the lock file's own pid content is verified correct.

**Drilled, not just tested (1b) — a background fork ran all three, against bare `scd` processes on
scratch stores, real app never touched:**

- **(i) concurrent instances — PASS.** Instance A boots and serves; instance B, launched against
  the same store while A is up, exits `4` and logs `REFUSING TO BOOT — store "runA/store.db" is
  already open by process pid 89285 ... This process is exiting 4 rather than proceeding`. A
  confirmed completely unaffected (`/v1/status` 200 before and after, zero mention of B in A's own
  log).
- **(ii) deliberate reproduction of the historical P5 race — INCONCLUSIVE on the empirical
  overlap, reported honestly rather than smoothed over.** The drill could not provision a REAL
  sealed mission with real content in its environment (an unrelated ingest-pipeline rejection, not
  chased down — out of this drill's own scope), so it could not reproduce a multi-second reseal
  window to race against. For an EMPTY mission, measured at microsecond precision: `SIGTERM`-to-
  fully-exited (seal + lock release) completes in under 1ms, and a relaunch racing 179-291µs behind
  the signal acquired the lock successfully in 15/15 trials — i.e. A had already fully released
  every time, which is expected (an empty 65KB store reseals near-instantly) and is not itself
  evidence of a bug (`flock` is kernel-atomic; two processes cannot simultaneously hold `LOCK_EX`,
  so B's success is proof A had already released, not that overlap occurred without protection).
  **What actually backs the long-window property is not empirical timing but two STATIC
  guarantees, verified by direct reading, not assumed:** `flock`'s refusal holds for exactly as
  long as the first fd stays open, regardless of duration (drill (i) confirms the refusal fires
  correctly under real, sustained contention); and `main.go`'s defer-registration order is a Go
  language guarantee, not a timing race — Release() CANNOT run before the seal-close defer returns,
  whether the seal takes 300µs or 15s. **Recorded as the honest state of this drill**: the specific
  historical timing window was not independently reproduced live: the mechanism's correctness under
  that window rests on the static guarantees above plus drill (i)'s live confirmation of sustained
  contention, not on a fourth, long-duration empirical trial. A future pass wanting that trial needs
  a working synthetic-corpus ingest path in a scratch environment, which this drill found broken and
  did not fix (unrelated to the lock).
- **(iii) crash-kill (SIGKILL) then relaunch — PASS, 3/3 trials.** Each trial: boot A, confirm
  ready, `kill -9`, confirm A gone from `ps`, immediately relaunch B. All three: B became ready
  promptly (`address`/`token` files present), no deadlock, no stale-lock refusal, no manual cleanup
  — flock's kernel-held lock releases automatically when the holder's descriptors close for ANY
  reason, including `SIGKILL`, exactly as designed.

**This closes the "corruption requires two processes, which the system forbids" gap** for every
case actually drilled (concurrent instances, crash-then-relaunch) and rests on verified static
guarantees, not empirical timing luck, for the specific historical multi-second-window shape.
CGO_ENABLED=1 go build ./...: clean. Real `flock` semantics confirmed via drill, not assumed from
the man page.

---

## SUPERSEDED BY THE ABOVE — original finding text, kept for the record

**Status: scheduled, next hardening arc. Not started.** Origin: `24RETR-P5` (CLOSED 2026-08-31 —
this ticket is one of its two open product-side residuals, cross-referenced from that finding's
closure in `OPEN-FINDINGS.md`).

**The finding.** `24RETR-P5` traced 15 corpus-losing restarts to a genuine race: `scd` opens its
sealed store, mounts a RAM-backed mission scratch, and writes `store.db`/`store.db.mission` on
seal — with **no exclusive lock on the store path** at any point in that sequence. The specific
race measured was two `scd` processes overlapping during a documented-recipe restart (the old
recipe's fixed `sleep 3` shorter than the measured 5-15s seal window, `superConductor.app`'s
`Anchors.swift` `register()`/`restartSuperd()` spawning a fresh `scd` on every relaunch). **The docs
fix (`CLAUDE.md`'s corrected redeploy recipe, wait-for-confirmed-exit) closes that ONE documented
path — it does not touch the underlying absence of a lock, which is reachable by any sequence that
starts two `scd` instances against the same store path:** a crash-and-relaunch race (`KeepAlive`
respawning while a crashed instance's cleanup is still mid-flight), an operator launching the app
manually while a LaunchAgent-managed instance is already running, or any future automation this
codebase doesn't yet have that restarts `scd` without knowing to wait.

**Severity rationale — why HIGH despite the immediate incidents being closed as a procedure
issue.** The corruption vector is concurrent `scd` processes racing one store path, independent of
HOW two instances came to exist at once; the documented-recipe fix governs only the ONE path this
arc happened to exercise repeatedly, not the general hazard. This is an **air-gapped appliance**
(`docs/00` §3): a corrupted sealed store has no upstream — no cloud backup, no second copy, nothing
to re-sync from — the 24SPILL-P27 mission-commitment-mismatch shape this arc hit once
(`store.db`/`store.db.mission` disagreement) is exactly what a lock would have made structurally
unreachable rather than merely rare.

**Fix shape, not chosen or scoped:** an exclusive lock (advisory `flock` on a sentinel file beside
`store.db`, or SQLite's own locking if the open sequence can be restructured to rely on it)
**acquired before the sealed store is opened and released only after a seal completes** — a second
`scd` instance attempting to open the same store path while the lock is held must fail LOUD (an
honest refusal naming the held lock, never a silent second-writer) rather than proceeding to race
the first. Needs care at exactly the boundary `24RETR-P5` measured: the lock's own acquire/release
must not itself become a race with the RAM-scratch mount/unmount sequence it's meant to protect.

---

## LANDED 2026-09-09 — `register()`'s unconditional `restartSuperd()` (MEDIUM, hardening arc STEP 2)

Per Dave's DIRECTIVE, STEP 2, landed behind STEP 1. `Anchors.swift`'s `register()` now probes
`run/store.db.lock` (the exact file Step 1's `AcquireStoreLock` uses) via a non-blocking `flock`
before calling `restartSuperd()`: held → poll (never a fixed sleep) up to 20s (margin over the
measured 5-15s window) before proceeding; free (the common case — no instance up, or one already
exited) → proceed immediately, unchanged latency. Verified via a real `xcodebuild ... -configuration
Release` → `** BUILD SUCCEEDED **`. **Not yet drilled at the full-app level** — that drill needs the
real installed app relaunching against a real mission through actual `launchd`/`superd`, which
carries the same risk this repo's `CLAUDE.md` warns about most sharply (the 15-corpus-losing-
restarts precedent); rather than rehearsing that separately, the plan is to exercise this path for
real as part of STEP 5's own deployment, which already relaunches the real app under careful,
deliberate control. Does not implement the "skip if nothing changed" half of "check-state-then-wait-
or-skip" — only the wait half, which is what STEP 2's own drill criterion ("no second spawn, no kill
of a sealing process") actually requires; noted as a known simplification, not silently assumed done.

---

## SUPERSEDED BY THE ABOVE — original finding text, kept for the record

**Status: scheduled, next hardening arc. Not started.** Origin: `24RETR-P5`'s second open
product-side residual (cross-referenced from that finding's closure).

**The finding.** `superConductor/Anchors.swift`'s `register()` runs on EVERY launch of
`superConductor.app` and unconditionally calls `restartSuperd()` — `launchctl kickstart -k
gui/<uid>/com.superconductor.superd`, which **terminates the target process if one is already
running, then starts a fresh one** — with no check of whether `superd`/`scd` is already up, already
mid-shutdown, or mid-seal. This exists to pick up freshly-injected env vars
(`SC_LOADOUT`, `SC_ENTAIL_*`, `SCD_PYTHON`) on a cold boot, per the function's own comment — a real
need, served today by an unconditional kill-and-restart regardless of what state the target is
actually in.

**Fix shape, not chosen or scoped: check-state-then-wait-or-skip, not kick-blind.** Before calling
`kickstart -k`, `restartSuperd()` should determine whether a restart is actually NEEDED (has the
injected environment actually changed since the currently-running instance was started?) and, if a
restart IS needed while an instance is mid-seal, WAIT for it to reach a safe state rather than
force-killing it — referencing `24RETR-P5`'s own measured 5-15s seal window as the wait bound to
design against, the same number the corrected `CLAUDE.md` recipe waits on with a `pgrep` loop
rather than a fixed guess. Lower severity than the store lock (MEDIUM, not HIGH) because the store
lock alone already makes a second-instance race fail loud instead of corrupting silently — this
ticket is about not TRIGGERING that race unnecessarily on ordinary app launches, a quality/
unnecessary-re-ingest-cost fix layered on top of the lock's correctness fix, not a second
independent path to corruption once the lock exists.

---

## `24RETR-P4` (restated-facts attribution) + MiniCheck verifier swap

**Status: gate declared open 2026-09-02, plan amended 2026-09-02. Phase 1 (MiniCheck verifier swap)
CLOSED 2026-09-03 — no shippable candidate, incumbent stands (full detail
`eval/verifier-bakeoff/BAKEOFF-RESULTS.md`'s "3b, executed and complete" section). Phase 2
(question-entity guard) CLOSED 2026-09-04 — v1.1 shipped (`eval/baselines/README.md`'s 2026-09-04
v1.1 section). Phase 2b (question-relevance gate) OPENED 2026-09-04, on guard v1.1 as its frozen
baseline — the next open work.** The instrument
this work will be measured against — gold set, verifier set, baseline — was built and verified
across five passes (`1b993e821`, `5e0d841dc`, `c4d83708e`/`53aa497d2`, `54efa84ab`'s `neg56` trace,
and this amendment's `premise-mismatch` sibling cases); full detail in `eval/baselines/README.md`'s
"Gold-set and verifier-set expansion", "Close-out audit", "Full-block verification and
re-baseline", and "Verification-arc close" sections, in that order.

**RECORD, the framing that governs every phase below:** all three confirmed fabrications measured
so far are TRUE corpus facts attached to the wrong question — no invented content has ever been
observed in this arc. The generator is not the fabrication source; the question-blind grounding
pipeline is (no gate from `attribute.go` through `support.go` has any visibility into the ORIGINAL
QUERY, only claim-vs-chunk entailment). `cross-entity` (wrong REFERENT — a different real entity's
own real fact) and `premise-mismatch` (wrong PREDICATE — the same entity's own real but different
fact) are two measured axes of that one defect; `scope` (wrong YEAR/SUBSET — same entity, same
predicate, different temporal/subset scope) is the anticipated third, now seeded in the verifier
set ahead of being observed live. **The arc's unifying goal is making the pipeline question-aware,
one measured phase at a time — not three unrelated point-fixes.**

**AMENDMENT 2026-09-06, from the generator-swap Step 3 checkpoint: "no invented content has ever
been observed in this arc" was true of `olmo3:7b`, not of the pipeline, and no longer holds as
stated.** Under the `gpt-oss:20b` challenger generator, `neg56` produced "300 members" on all 3
measured runs — a number absent from every source document, the first invented value this arc has
measured. It happened to be caught downstream (the value's own implausibility failed the existing
entailment/citation path, `class=ungrounded`, not credited to any gate this arc built) — that is a
fact about THIS value, not a property of the pipeline that generalizes to the next one. Properties
observed under one generator are properties of that component, not standing facts about the system;
a new generator re-opens every "never observed" claim rather than inheriting it. `24RETR-P6`
(redaction-certification guard, filed 2026-09-03 as a PRECONDITION for a future looser verifier
paired with a non-inventing generator) has its priority raised accordingly — full detail and the
corrected RECORD in `OPEN-FINDINGS.md`'s own row.

**SEQUENCING AMENDMENT 2026-09-03: the claim-decomposition phase (filed as a Phase 1 follow-on,
`comms-3`'s named residual owner) slots AFTER Phase 2/2b and BEFORE Phase 3.** It changes claim
GRANULARITY — how many distinct `proposedClaim`s a served answer decomposes into — which changes what
`attributeByArgmax` selects OVER (one bundled multi-fact claim today, potentially several single-fact
claims after decomposition lands). Phase 2/2b's own attribution rework (question-entity guard,
question-relevance gate) must be measured against the CURRENT granularity first, or its own
before/after numbers would be confounded by a simultaneous granularity change — the same "one change,
one measurement" discipline the whole arc has held throughout. Order: **Phase 2 → Phase 2b →
decomposition phase → Phase 3** (whatever Phase 3 turns out to be; not yet named this arc).

**PRIORITY RAISED 2026-09-05 (Phase 2b Step 0's own bounded flapper note, `eval/CHRONIC-FLAPPERS-
2026-09-04.md`): decomposition is now ALSO the flapper fix, not just the granularity fix it was
originally scoped for.** The flapper note's finding — 14 of 15 chronic flappers show a confident-hit-
vs-total-miss score shape (0.73–1.00 on one run, exactly 0.0 on the other), never a near-threshold
wobble — means the noise sits UPSTREAM of the entailment scorer: a DIFFERENT claim text, or a
different admitted-candidate outcome, between two runs of the identical config. A bundled, multi-fact
claim (today's granularity) gives the generator far more surface area to phrase differently run to
run than a single, narrowly-scoped fact would — every extra clause in one claim is another place
wording can drift, and `attributeByArgmax` scores the WHOLE bundled text as one unit, so a drift
anywhere in it can flip the whole claim's entailment outcome from a confident hit to a total miss.
Decomposition's own original premise (claim granularity affects what argmax selects over) already
implied this; this note makes it explicit and gives it a second, independent justification beyond the
one it was filed for. Sequencing UNCHANGED (still after Phase 2b, before Phase 3) but now carries two
open defects, not one, raising its priority within that slot.

### Phase 1 — MiniCheck verifier candidate bake-off

**Step zero — DONE, `f2b8faa5a`, 2026-09-02.** Per-claim verifier score logging shipped:
`cmd/scd/attribute.go`'s `attribute()` emits one `scd: verifier-trace` line per claim (claim text,
cited chunk id, `attributeByArgmax`'s own `bestScore`, final class) via `logVerifierTrace` — no
question-id field, lines land in the same `target.log` window `eval/cmd/goldrun` already reads by
byte offset per request, matching the existing funnel-trace/funnel-instrument convention rather than
inventing a second one. `attributeByArgmax` grew a third return value (`bestScore`) purely to surface
a value it already computed — no threshold or decision logic touched. Verified end-to-end: rebuilt,
notarized, installed (bootout → confirmed exit, no `pkill`, no fixed sleep), then a live `/v1/ask`
produced a real trace line — an absence-capped claim whose underlying argmax score (0.6133) had
actually cleared the calibrated threshold, exactly the diagnostic visibility this step exists to add.
Closes the observability gap the `neg56` trace found (no per-claim entailment logging existed
anywhere in the pipeline before this). Every subsequent phase, including the rest of Phase 1's own
bake-off, now runs with per-claim scores on disk — no before/after in this arc is measured blind
again.

Then: the candidate bake-off itself, adjudicated on `eval/goldset/verifier/cases.json` (101 cases,
11 shapes after this amendment) — per-shape, `cross-entity` and (Phase 2b's target)
`premise-mismatch` mandatory per their own phase's criteria below.

**Shortlist approved by Dave 2026-09-02. Pull and characterization DONE, 2026-09-03 — full detail in
`eval/verifier-bakeoff/README.md`. Offline accuracy bake-off (Step 2a proper) NOT started.** Four
candidates plus the incumbent
control: MiniCheck-Flan-T5-Large, MiniCheck-RoBERTa-Large, Vectara HHEM-2.1-Open, AlignScore-large.
Bespoke-MiniCheck-7B and TrueTeacher T5-11B dropped on licence (CC-BY-NC-4.0, non-commercial).
Paladin-mini (Qualifire) parked — licence listed as "other," gated repo requiring vendor contact;
reopens only if the bake-off produces no winner. Three conditions on the pull, all binding on 0b/2a's
reporting, not just the checkpoint: (1) **licence of record is the LICENSE file at the pinned HF
commit, never the model-card metadata field** — read and archived per candidate under
`eval/verifier-bakeoff/LICENSE-<name>.txt`, with the finding stated explicitly when no real LICENSE
file exists at that commit (both MiniCheck HF weight repos: confirmed no LICENSE file, `license: mit`
is a README frontmatter tag only — weaker evidence, flagged as such; the MiniCheck GitHub inference
library itself does carry a real Apache-2.0 LICENSE file, a different artefact from the weights).
(2) **sequence-length behaviour is a first-class bake-off dimension**: real corpus sizing (measured
live, 9222 real backing-text sections: median 1034 chars, p95 5843 chars, max 18000 chars) sets the
test fixtures; each candidate's hard max input length, its measured (not documented-only) truncation
behaviour past that length, and — if needed — a frozen chunk-splitting-with-aggregation scheme are
part of that candidate's definition for 2c, not a footnote. (3) AlignScore is a research codebase,
not a packaged model, and gets a time-boxed (~1-2h) offline-viability check before it earns a
bake-off slot — drop and record why if it fights back past that budget; three candidates plus control
is still a real field. Artefact discipline: pinned HF commit hashes (full SHA, never `main`),
safetensors preferred over `.bin`/`.pt` where both exist, weights downloaded outside the git working
tree (`~/sc-verifier-bakeoff/models/`), only the small artefact-log JSON + LICENSE-file copies land
in `eval/verifier-bakeoff/` — same ingest-artefact discipline the entail model already uses.

Step 1's per-claim logging was clarified as NOT gated by the Step 0 checkpoint (it touches only the
incumbent pipeline, pulls no candidate weights) and shipped in parallel with the pulls — see Step
zero above.

**Pull/characterization results, 2026-09-03 (full detail `eval/verifier-bakeoff/README.md`):**
real finding on condition 1 — none of the four candidates' WEIGHTS carry a real LICENSE file at the
pinned commit, only a `license:` metadata tag in README frontmatter (weaker evidence than a document,
flagged per-candidate, not silently upgraded); MiniCheck's and AlignScore's separate inference-library
code DOES carry a real LICENSE file each (Apache-2.0, MIT respectively). Condition 2 — RoBERTa-Large
and Flan-T5-Large both need internal chunking at this corpus's real sizes (the 18000-char largest real
case exceeds even Flan-T5-Large's library-set 2048-token ceiling, correcting this task's own "T5 has
no hard cap" assumption); both libraries' own default chunk+max-aggregate schemes were tested and
handle it with zero measured content loss; HHEM-2.1-Open needed no splitting at all, confirmed at the
corpus's actual largest real section (18000 chars / 7360 tokens). Condition 3 — AlignScore cleared
viability in ~45-60 minutes (Python-version/dependency conflicts, all resolved), real local inference
confirmed. One finding beyond the three conditions: HHEM-2.1-Open's default load path is NOT air-gap
safe — it fires real outbound HTTPS attempts unless `HF_HUB_OFFLINE=1`/`TRANSFORMERS_OFFLINE=1` are
set explicitly; must be set if this candidate ships. Latency measured but on an inconsistent basis
(MiniCheck ran on MPS/Apple GPU, HHEM and AlignScore on CPU only — this appliance's real serving
architecture is CPU/ONNX-first, so these numbers are indicative, not a like-for-like comparison; Step
2a needs to resolve this before latency factors into the winner decision).

**Step 2a DONE, 2026-09-03 (full table and analysis: `eval/verifier-bakeoff/BAKEOFF-RESULTS.md`).**
CPU-only decision-grade latency measured for all five (incumbent's is the REAL production path,
`cmd/scd-entail` via ONNX/purego, not a re-implementation). Claims-per-answer measured from live Step 1
logs on 80 real gold questions: flat 1.0 (mean/median/p95/max all 1.0) — corrects Step 0's own
sentence-count proxy (1.38 mean). Wall-clock projection (claims × 16 admitted chunks × ms/claim) also
corrects Step 0's stale incumbent estimate (349ms/question) to the real measured figure
(2.7–14.3s/question) — an 8-40x correction, recorded honestly rather than left standing. **Under
decision rule 2b applied strictly, AlignScore-large is the only candidate with zero reject-shape
regressions** (best overall balanced accuracy 90.65% vs incumbent 73.99%, beats both mandatory shapes)
— **but it does NOT flip `comms-3`, the seed case that originally justified the swap.**
MiniCheck-RoBERTa-Large is the ONLY candidate that fixes `comms-3` (score 0.264, only one to cross any
sensible threshold), at near-zero latency cost, but regresses `absence claims` 100%→82% (2/11 cases
that used to correctly refuse would now be wrongly certified) — a real violation of "must not lose
ground on the reject shapes," on the exact shape built to catch the docs/00 IMMUTABLE-violation
mechanism. HHEM-2.1-Open and MiniCheck-Flan-T5-Large both fail 2b outright (severe regressions on
negation-flips and/or absence-claims). **This tension (strict-rule winner vs. seed-case-fixing winner)
is reported at the checkpoint, not resolved unilaterally — Dave's call before Step 3 wires anything.**

**Decision directive 2026-09-03 (full detail: `eval/verifier-bakeoff/BAKEOFF-RESULTS.md`'s "Phase 1
decision directive" section): AlignScore proceeds.** Step A (RoBERTa coverage check): **DISQUALIFIED** —
one of its two `absence claims` misses (`verif-absence-07`) is NOT covered by the shipped
`assertsAbsence` lexical matcher, called directly against the real code, confirmed not inferred. Step C
is AlignScore-large only. Step B (why claims-per-answer is flat 1.0): **not a code cap, but not
"genuinely single-claim" either** — the `ask` prompt asks for decomposition, the model largely doesn't do
it; `dcp-x3` (a real, genuinely compound question) produced a 3-sentence, 2-distinct-fact answer bundled
into ONE `proposedClaim`, one trace line, `score=0.0000`. Filed as a candidate phase (claim decomposition
reliability), not fixed this phase — real implications for both false-refusal rate and attribution
latency stated in the README, unmeasured. Step D: cross-entity's `verif-crossentity-02` is unanimously
missed by construction (claim never names an entity) matching the original framing; two other misses
diverge across candidates for reasons not mechanistically explained — flagged, not resolved. Shape stays
out of the ship decision.

**Step C wiring: built and verified, full corpus before/after BLOCKED on a real, precisely-diagnosed
infrastructure limit — not resolved unilaterally, needs Dave's call.** `cmd/scd/main.go`'s
`activateEntail()` gained an additive-only `SC_ENTAIL_CHALLENGER_*` override (checked before both
`SC_LOADOUT` and `SC_ENTAIL_*`; unset in every existing configuration, so default behaviour is completely
unchanged) wiring a challenger entailer through the real `entail.Client`/`grounding.UseEntailer` path —
every deterministic gate stays untouched, only the entailment call swaps. AlignScore-large is served via
`eval/verifier-bakeoff/alignscore-entail/` (Python stdin/stdout server, same protocol as `cmd/scd-entail`,
offline enforcement as the literal first lines of the loader script per Amendment B, frozen threshold
0.4902 applied internally). Verified end-to-end with a real `entail.Client` spawn against it — correct
labels both directions. Blocked: standing up an isolated eval-corpus instance (needed since the live app
serves Dave's personal mission, not the eval corpus) requires re-ingesting the 71-doc corpus, and this
Mac's Ollama embedding server has a hard 2048-token batch-size ceiling that real corpus chunks (up to
~7360 tokens) exceed — reproduced three times, root-caused via direct llama-server log inspection, a
safe additive workaround attempted (new Ollama model tag, does not honour `num_batch` on this Ollama
version) and abandoned rather than touching the live server's config. Three real options recorded for
Dave's decision in the README; none taken unilaterally.

**Unblock directive 2026-09-03: Steps 0-2 resolved cleanly, Step 3 hit a NEW, more severe blocker (full
detail `eval/verifier-bakeoff/BAKEOFF-RESULTS.md`'s "Unblock directive" section).** Step 0: the corpus
this session had been using, `/private/tmp/corpus-text/*.txt`, was NOT the Docling extraction the real
pipeline produces (form-feed characters, zero markdown headers — a raw pdftotext-class dump); the 3
failing chunks were Table-of-Contents dot-leader blocks, denser than anything the existing
`_CHUNK_CHAR_LIMIT=4500` margin was calibrated against. Re-ran through the REAL Docling pipeline against
raw PDFs: **71/71 documents, zero failures, 45,109 chunks / 9,222 parent sections — exact match to
counts independently measured from the live mission earlier this session.** Step 1: dedicated
`llama-server` on its own port (`-c/-b/-ub 16384`) plus a small Ollama-API-compatible shim, live Ollama
completely untouched, verified against the 3 largest real chunks before the full ingest. Step 2: eval
ingest clean; w3-55 comparability check **PASSED** (3/55 flips = 5.5%, under the established 9% noise
floor) — licensed reusing the existing `corrected687` baseline as the "before" arm.

**Step 3 hit a new, more severe blocker, measured directly, not guessed:** attribution for ONE claim
through the real wired AlignScore challenger took **8.5-9 minutes** (measured twice, consistent) — a
full 687-question run would take **~4.2 days**. Root cause: `ChunkEntailmentScore` calls the Entailer
once per SENTENCE per admitted chunk (Step 0's original checkpoint math: ~492-640 calls/claim), which
the incumbent absorbs invisibly (native ONNX, ~1-2ms/call) but AlignScore pays as a real Python model
forward pass per call. **Correction owed to Step 2a's own report**: its wall-clock projection table
(claims × 16 chunks × ms/claim) used whole-passage single-call timings, silently undercounting real
production call volume for ALL FOUR candidates by the same sentence-count multiplier — worse for slow
candidates, but a real gap in every projection, not only AlignScore's. Three options recorded (smaller
sample at true rate; reduce call volume via an adapter/architecture change, a real design decision;
accept the multi-day cost) — none taken unilaterally. Isolated instance and both dedicated servers left
running, idle, for the next directive to continue from.

**Conform-and-run directive 2026-09-03: Step A/B1 resolved the blocker cleanly, 3b launched.** Step A,
answered directly from the code, not inferred: the AND-gate consumes exactly ONE verdict per claim —
`attribute()` sets `c.Citations`/`c.Class` once per `proposedClaim`, `toClaims` maps 1:1 to
`grounding.Claim`, no per-sentence citation/class ever reaches `AssembleAnswer`. Step B1 applied:
added `WholeChunkEntailmentScore`/`WholeChunkEntailmentScoreWithFallback`
(`api/grounding/support.go`, purely additive) making ONE call per (claim, whole chunk) — matching
each candidate's OWN frozen definition from the Step 2a bake-off — instead of `ChunkEntailmentScore`'s
per-sentence loop. `attributeByArgmax` picks between them via the same `SC_ENTAIL_CHALLENGER_BIN` env
var `activateEntail()` already checks; unset in every existing configuration, incumbent path
byte-for-byte unchanged. Measured on the real isolated instance (two real questions): 25s and 6s for
one claim's full 16-chunk scan (~1.56s and ~375ms/call) — both within ~2x of the Step 2a bake-off's own
serving-path numbers (354ms short / 1255ms p95), no divergence, no diagnosis needed. **Both smoke-test
questions also certified correctly this time** (the earlier sentence-decomposed wiring had produced
`ungrounded`/`score=0.0000` on the identical question) — the bake-off's accuracy numbers are only valid
under the call pattern they were measured with, now confirmed in practice, not just in theory.
Projected wall clock for the full 687-question run: ~5-8 hours. **Launched.** Step C: annotated the
Step 2a latency table in `eval/verifier-bakeoff/BAKEOFF-RESULTS.md` (the four challenger rows were
always correct — a later Step 3 wiring attempt briefly didn't match them, now fixed) and added a
standing rule to `eval/verifier-bakeoff/README.md`: the call pattern is part of a candidate's frozen
definition alongside splitting scheme and threshold, for every future bake-off in this arc.

**3b run, corrected and complete, 2026-09-03 — Phase 1 CLOSES: no shippable winner, incumbent stands.**
A first full run found a second real inconsistency before any numbers were reported: stage 2
(`services/agent/backing.go`'s independent citation-survival check) was still calling the OLD
per-sentence-decomposed path against the challenger, disagreeing with stage 1 on 207/350 (59%) of its
own certifications. Fixed (`WholeChunkBacksClaim*`, same env-var gate), re-verified (0 mismatches, 55
real questions), re-run in full. **Real result: FalseRefused improved sharply, every category (86.6%→71.3%
overall, 15.3pp) — but FalseAnswered got catastrophically worse, every category, including two that had
a PERFECT 0.0% floor before (0%→32.4% overall, ~4.8x the incumbent's own rate, McNemar 33.8% discordant
at n=74, far beyond any measured floor).** Named mechanism, not just the number: real cases show
AlignScore certifying citations to REDACTED placeholder text (`***`) and to circular non-answers,
alongside 2 of the arc's 3 tracked real fabrications (`neg16`, `neg56`) correctly fixed. `comms-3` (by
name): flips to `measured`, correctly cited, matching the gold fact. **Dave's own STOP RULE fires
exactly as written** ("a verifier that answers more by certifying looser is the failure mode this metric
exists to catch") — AlignScore-large disqualified. With RoBERTa-Large (Step A), HHEM-2.1-Open and
MiniCheck-Flan-T5-Large (Step 2a's rule 2b) already disqualified, **all four candidates are now
disqualified — Phase 1 closes honestly as "incumbent stands," per Dave's own pre-stated closing
framework.** Two follow-ons recorded, neither started: the claim-decomposition phase (Step B, filed
2026-09-03), and a fine-tune/distill verifier challenger calibrated on this product's own real served-text
distribution rather than a curated bake-off set. Isolated instance and dedicated servers left running,
idle, pending Dave's direction — not torn down unilaterally.

### Phase 2 — cross-entity fix (attribution/referent-awareness)

Targets `attributeByArgmax`'s missing "is this the RIGHT referent, not just A sufficient one" check
— `isc-china-1` (within-document restatement) and `isa1994-4` (cross-document near-duplicate),
both in `eval/goldset/attribution/cases.json`.

**`premise-mismatch` is explicitly OUT of Phase 2's success criteria, by mechanism — not an
oversight.** `neg56`'s own trace shows why: the question's entity ("National Action") IS present,
correctly, in the cited chunk — `entityGuard` passed and structurally CANNOT fail this case,
because there is no entity mismatch to catch. An entity/referent-scoped fix cannot touch a
predicate-scoped defect. Mirrors `1b`'s own scoping note above (a fix at one layer doesn't
retroactively cover a defect one layer over) — stated here in the phase plan for the same reason.

**Phase 2's criteria remain the cross-entity pair, unchanged:** `verif-crossentity-01`/`-02` flip
from (wrongly) certifiable to refused; `isa1994-4` and `isc-china-1` resolve to the correct
restatement or a correct refusal (not a confident wrong one); no category's FalseRefused regresses
beyond its measured noise floor (table p_disc 5.5% n=181, operator-phrased 8.6% n=280, prose 8.6%
n=152 — **STALE, superseded 2026-09-04 by the floor re-measured on guard v1.1 itself**:
`eval/baselines/README.md`'s floor section, table 3.9% [1.9%,7.8%], operator-phrased 6.4%
[4.1%,9.9%], prose 9.2% [5.6%,14.9%], same n throughout).

**OPENED 2026-09-03, question-entity guard IMPLEMENTED same day, CLOSED 2026-09-04 (v1.1 ratified
and shipped — see below; the entity-normaliser half deferred with evidence, see point 4).** Read
`entityGuard`/`extractEntityWords` directly
(`api/grounding/support.go:890`/`:791`) against both real cross-entity cases to find the exact gap:

`entityGuard` extracts capitalized/acronym words FROM THE CLAIM ONLY and checks each appears
somewhere in the cited chunk's text — it has NO access to the ORIGINAL QUESTION at all, structurally,
by construction. `verif-crossentity-01`'s claim ("SCS tier has a total staff headcount of 25.") and
`verif-crossentity-02`'s claim ("The annual budget allocation for the financial year 2024/25 is
£15.9 million.") **never name an entity at all** — both are generator omissions, not paraphrase or
normalization gaps. `question_entities: ['NCSC']` on both cases names the ONE thing that would catch
them — the QUESTION asked about NCSC, the cited chunk is verifiably from a different body's report
entirely (NSS for -01, IPCO for -02) — but nothing in the current pipeline ever compares the two,
because the question text never reaches `attributeByArgmax` at all: `attribute(ctx, model, proposed,
admitted, contextText)` (`cmd/scd/attribute.go`) and `attributeByArgmax(admitted, claim)` both lack a
question parameter, by original design (matching this arc's own RECORD: "no gate from `attribute.go`
through `support.go` has any visibility into the ORIGINAL QUERY").

**Fix shape, two real pieces, neither implemented yet:**
1. **Question-entity extraction**: a new function, reusing `extractEntityWords`'s same deterministic,
   no-model, capitalized-word heuristic — but applied to the QUESTION string, not the claim.
2. **Question-entity guard**: `questionEntityGuard(chunkText string, questionEntities []string) bool`
   — checks each question-named entity appears in the WINNING chunk's own backing text, same
   substring-match posture as `entityGuard`. A chunk that clears the existing claim-side `entityGuard`
   but fails this new question-side check is the exact `verif-crossentity-01`/`-02` shape: a real,
   well-formed, entailed claim about the WRONG source.
3. **Plumbing — scoped precisely, smaller than first estimated.** Traced every caller of
   `attribute()`/`attributeByArgmax` directly (`grep`, not assumed): exactly TWO production call sites
   exist, both in `cmd/scd/verbs.go` (`streamAnswer`'s `e.attribute(ctx, model, proposed, admitted,
   contextText)` at line 291, the report handler's identical call at line 397) — and at BOTH sites the
   question/request text is ALREADY a local variable in scope at the exact call point (`question` for
   `/v1/ask`, `request` for `/v1/report` — both already passed one line earlier into `e.run(...)`).
   Adding a `question string` parameter to `attribute()`/`attributeByArgmax` is a same-file,
   already-in-scope-data threading change at both sites, not a deeper request-object plumbing job.
   Test-side: 9 call sites in `attribute_test.go` need the same one-parameter update Step 1's `score`
   addition and Step B1's env-var branch already exercised twice this arc — a known, low-risk pattern,
   not a new one. No gate-test fixture (`verbs_gate.go`) calls either function with a different
   signature. This is genuinely tractable, not the multi-file plumbing job the first pass of this scope
   note worried it might be.
4. **The entity-normaliser half, and why `isc-russia-1` is the guardrail on it**: a bare substring
   match on capitalized words will miss real matches when the question and the correct chunk use
   different surface forms of the SAME entity (an acronym vs. its expansion — "NCSC" vs. "National
   Cyber Security Centre"). Widening the match to handle that is real and probably needed, but
   `isc-russia-1` (`eval/goldset/verifier/cases.json`, shape `added attribution`) exists SPECIFICALLY
   to catch this normalizer being too loose: its claim adds *"...is cited by the UK Intelligence and
   Security Committee (ISC) report as..."* — content the passage never states — and a normalizer that
   treats "ISC" ↔ "Intelligence and Security Committee" as freely interchangeable everywhere risks
   waving that fabricated attribution phrase through as a "matched" entity reference rather than
   catching it as invented content. **`isc-russia-1` must still refuse after this rework — it is the
   named regression test for exactly the failure mode a careless normalizer would reintroduce.**

   **DEFERRED WITH EVIDENCE, PRIORITY DOWNGRADED (2026-09-04, Step 3 of the guard v1.1 DIRECTIVE).**
   All of v1's REAL guard-caused false refusals (5, corrected from an original miscount of 9 — see
   `eval/baselines/README.md`'s v1.1 section) were checked individually against BOTH the literal
   missing acronym and its full expansion, in the winning chunk's own real backing text — neither
   form was present in any of the 5. An acronym↔expansion normaliser would have fixed ZERO of the
   false refusals actually measured; the real fix
   (document-identity widening, v1.1, above) was a different mechanism entirely. This doesn't mean
   the normaliser has no case — a genuine acronym-vs-expansion surface mismatch is still a real,
   plausible gap on ITS OWN axis — but it is no longer motivated by any measured false refusal in
   this arc, which is why it's deferred rather than built next. **Its remaining live driver is the
   sentence-initial-Title-case class** (the same ambiguity `entityStopwords` and `ExtractQuestion
   EntityWords`'s all-caps-only narrowing both already had to work around, see the 2026-09-04 note
   above) — `verif-crossentity-08`'s own gap (a question naming its entity by full title only, no
   acronym anywhere) is the concrete case a real normaliser would need to close, not the
   acronym↔expansion case this point was originally scoped around.

**Added 2026-09-04, from Phase 2's own measurement: the sentence-initial-Title-case class has now
bitten TWO gates, not one — this is why the normaliser belongs here as shared infrastructure, not a
second bespoke carve-out.** `entityGuard` itself needed `entityStopwords` (`api/grounding/support.go`)
for exactly this reason first — "words that are capitalised by English orthography rather than
because they name something" (24GROUND-P30 Step 2, its own doc comment). The question-entity guard's
first build hit the SAME underlying ambiguity independently, on a different surface (a question
Title-casing its own report title, "2024 Annual Review", indistinguishably from the entity that
actually matters, "NCSC") and was fixed the SAME way a second time — not by growing a shared
mechanism, but by hand-narrowing `ExtractQuestionEntityWords` to all-caps-only, a second bespoke
carve-out next to the first. Two independent gates have now needed a "which Title-Case words are
real entities" judgment and solved it with two different, un-unified heuristics (a stopword list;
an acronym-only restriction) — that repetition is itself the evidence this belongs in ONE shared
extraction/normalisation utility both gates call, not scattered fixes. `verif-crossentity-08`
(`eval/goldset/verifier/cases.json`, added 2026-09-04) represents the resulting gap directly: a
question naming its entity by full title only (no acronym present anywhere) defeats v1's
acronym-only guard exactly as thoroughly as the pre-`entityStopwords` `entityGuard` would have been
defeated by a sentence-initial capital. Whatever normaliser design point 4 above lands on should be
built to serve BOTH call sites, not just the entity-normaliser's originally-scoped one.

**Implemented 2026-09-03** (uncommitted design note above now describes shipped code, not a plan):
`question string` threaded through `attribute()`/`attributeByArgmax` (both production call sites in
`cmd/scd/verbs.go` already had it in local scope, as scoped); `grounding.ExtractQuestionEntityWords`
and `grounding.ChunkMentionsAllEntities` added to `api/grounding/support.go`; wired into
`attributeByArgmax`'s per-chunk loop as a pre-filter before `scoreOf`.

**One real deviation from the design note above, found by the positive-control test, not assumed:**
point 1 said "reusing `extractEntityWords`'s same... heuristic... applied to the QUESTION string" —
built exactly that first, and `TestAttributeByArgmax_QuestionEntityGuard_DoesNotBlockTheRightSource`
(a genuine right-source case) failed. Cause, confirmed by inspection: a question like `verif-
crossentity-01`'s own ("What's NCSC's total staff headcount, per the 2024 Annual Review?")
Title-cases its OWN report title ("Annual Review") the same way it Title-cases the entity that
actually needs checking ("NCSC") — `extractEntityWords` (tuned for claim text, where this doesn't
arise) can't tell them apart, and a body-text chunk has no obligation to echo the report's own title
back verbatim. `ExtractQuestionEntityWords` is therefore narrower on purpose: all-caps acronym tokens
only, dropping the Title-Case-cleared-by-stopword branch entirely. Checked against all 7 real
`verif-crossentity-*` cases (`eval/goldset/verifier/cases.json`) before accepting this as sufficient,
not just for the one failing test: every case either names its entity as an acronym IN THE QUESTION
(`-01` through `-05`) or already carries that acronym in the CLAIM itself (`-06`, `-07` — "(JIO)",
"(NSS)"), where the pre-existing claim-side `entityGuard` already covers it without this guard's help.
Multi-word Title-Case org names ("Joint Intelligence Organisation") are deliberately NOT extracted —
the real corpus may back such a claim with only the acronym, and requiring every one of three literal
words would be a false-refusal risk with no offsetting catch this evidence shows it's needed for.
Locked down as `TestExtractQuestionEntityWords` (`api/grounding/entity_test.go`), separate from the
`attributeByArgmax`-level tests, so this property is checked directly, not just incidentally.

**Tests**: 3 new (`TestAttributeByArgmax_QuestionEntityGuard_CatchesTheRealCrossEntityShape`,
`_DoesNotBlockTheRightSource`, `_EmptyQuestionIsVacuouslyTrue` in `cmd/scd/attribute_test.go`) plus
`TestExtractQuestionEntityWords` (`api/grounding/entity_test.go`). Full sweep clean: `go build ./...`,
`go test ./cmd/scd/... ./api/... ./services/agent/...`, `citations.sh --check` (violations=0), `TestG09`
— all green 2026-09-03.

**CORRECTED 2026-09-04, see `eval/baselines/README.md`'s "guard v1.1" section for the full account:
the "9 guard-caused" / "isc-russia-1 is one of the 9" claims below were measured against the wrong
SQL field (`corpus_chunk.text` instead of the joined `ParentText` `attributeByArgmax` actually
scores) — the real count was 5, and `isc-russia-1` was never guard-blocked at all. Left below as
originally written, per this arc's own practice of correcting rather than erasing.**

**Measured end-to-end 2026-09-04** (full detail: `eval/baselines/README.md`'s "2026-09-04 — Phase 2
measurement" section; results: `eval/baselines/2026-09-04-guardv1-687-results.json`). Full corrected
687 set, guard-on vs the frozen incumbent baseline:

- `verif-crossentity-01`/`-02` (source questions `ncsc-annual-review-2024-neg15`/`-neg16`): **both
  flip to refusal, primary criterion PASSES.**
- `isa1994-4`/`isc-china-1`: unchanged, both still correctly refuse. No regression.
- FalseAnswered improved overall (4.1% → 1.4%). **Corrected 2026-09-04**: the guard's own
  attributable effect is only 2 of the 3 true→false flips (`neg15`/`neg16`, the cross-entity
  mechanism); the 3rd (`neg56`) is generator non-determinism, not guard-caused (its question has no
  all-caps token — the guard is a structural no-op there) — see `eval/baselines/README.md`.
- **FalseRefused exceeds the measured floor in all 3 categories** (operator-phrased 11.4% vs 8.6%,
  prose 13.2% vs 8.6%, table 8.3% vs 5.5%) — but only **9 of the 67 discordant questions (9/613 =
  1.5%) are actually guard-caused**, traced individually against `store.db`; the rest are within
  range of ordinary run-to-run non-determinism already documented elsewhere in this arc.
- **`isc-russia-1` (the plan's own named regression sentinel) is itself one of the 9** — refuses,
  but for a DIFFERENT reason than the sentinel was watching for: the question's `ISC` entity is
  genuinely absent (literally AND in expansion) from the correct chunk's own narrow text, because
  that chunk is a specific fact passage, not a sentence about the ISC itself.
- **All 9 guard-caused flips are the SAME mechanism, checked individually against both the literal
  acronym and its full expansion in the winning chunk's own text — neither form is present in any
  of the 9.** This is NOT the plan's own 2c prediction ("acronym-expansion mismatches" — a wider
  normaliser matching two present-but-different surface forms). It is a different, more fundamental
  gap: a question's all-caps token often names the SOURCE DOCUMENT (title/publisher/topic-name)
  rather than a subject the passage is substantively about, and a narrowly-scoped correct passage
  (a table caption, one paragraph) has no obligation to restate its own document's identity, in any
  form, within its own span — its correctness rests on retrieval/provenance, not on repeating the
  document's name.
- `neg56` (the premise-mismatch seed, expected unchanged by mechanism) also flipped — traced and
  closed as pure generator non-determinism, not guard-caused: its question contains no all-caps
  token at all, so the guard is a structural no-op there.

**STOPPED for adjudication, per the DIRECTIVE's own pre-stated decision framework** ("beyond floor
for any OTHER reason → stop for adjudication") — the mechanism found is neither of the two the
DIRECTIVE named in advance (within-floor-ship, or 2c-confirmed-normaliser-rework), so neither v1's
ship/hold status nor the entity-normaliser's scope has been decided by this pass. Point 4 above (the
acronym↔expansion normaliser) would not even fix these 9 cases, per the trace — a document-level
entity check (the chunk's `doc_id`/parent document, not just its own narrow text) is one candidate
fix, not yet chosen. Phase 2b has NOT started, pending this adjudication.

**Adjudicated 2026-09-04: guard v1.1, entity evidence scope = chunk text ∪ parent-document
identity.** Dave's DIRECTIVE chose the document-identity fix over the acronym-normaliser (which the
traces had already shown wouldn't fix any of them). Implemented in
`grounding.ChunkOrDocumentMentionsAllEntities` (`api/grounding/support.go`): a question entity now
also clears the guard if it's a token in `chunk.DocID` (the filename as stored at ingest — title/
filename identity ONLY, never the parent document's full text, which would readmit the cross-entity
leak).

**CORRECTED, same day, before Step 2's re-measurement was reported: Step 0's original 9-row paper
check queried the wrong SQL field** (`corpus_chunk.text` rather than the joined `ParentText`
`attributeByArgmax` actually scores as `bt.Primary`). Re-checked against the real field: v1's true
guard-caused count was **5, not 9** — 4 of the 9 originally-listed rows (`contest-x6`,
`ncsc-design-x2`, `isc-russia-1`, `jdp001-3`) were never actually guard-blocked; their real
`ParentText` already carried the entity, so their v1 flips were ordinary non-determinism, not this
guard. Of the real 5, **4 resolve under v1.1's widening; only 1 residual remains — `jdp200-4`**
(doc identity names the doctrine, "Joint Doctrine Publication 2-00", not the country "UK") —
confirmed independently in both the v1 and v1.1 re-measurements. See `eval/baselines/README.md`'s
2026-09-04 v1.1 section for the full corrected table, the `isc-russia-1` corrected trace, and the
complete before/after.

**SHIPPED 2026-09-04.** Primary criterion (crossentity-01/-02) passes reproducibly across both
measurements. `isc-china-1` (the arc's highest-severity named case) resolved to a correct
restatement. FalseAnswered improved via the attributed crossentity mechanism. No cross-entity leak
reopened (checked against the real crossentity-01 production chunk's full `ParentText`, not just the
unit test fixture). The guard's own false-refusal cost is one named, reproducible residual
(`jdp200-4`, 0.16% of gold-answerable questions) — smaller than this Step 0's own advance estimate.
Phase 2b (question-relevance gate) opens next.

**This is the THIRD evidence-scope lesson this arc has measured, not the first — worth naming as a
pattern:**
1. **Fragment → chunk** (`entityGuard`'s original build, 24GROUND-P30 Step 4): a claim's entity
   only needs to appear SOMEWHERE in the whole admitted chunk, not the specific fragment/sentence
   that states the claim's content — a subject named once, content stated later, is ordinary prose.
2. **Claim → question** (this Phase's own v1, above): an entity relevant to whether a chunk is the
   right SOURCE can come from the QUESTION, not only the claim the generator happened to write —
   `verif-crossentity-01`/`-02`'s claims never name an entity at all.
3. **Chunk text → chunk text ∪ document identity** (v1.1, this note): a chunk's own narrow text has
   no obligation to restate what document it's FROM — a table caption or single paragraph is
   correct by virtue of retrieval/provenance, not by repeating its parent's title in every span.

Each widening fixed a real, measured false refusal the narrower scope produced. The pattern
suggests entity-evidence checks in this pipeline keep needing to ask "where else could this
legitimately be true from" before landing on a final scope — worth remembering the NEXT time a
similar guard is designed, rather than re-discovering the same lesson a fourth time.

### Phase 2b — question-relevance gate — OPENED 2026-09-04, on guard v1.1

Per Dave's DIRECTIVE ("v1.1 ratified; close Phase 2, open Phase 2b"). A separately measured change,
run AFTER Phase 2, targeting `premise-mismatch` specifically: a query-claim answerability check —
does the CERTIFIED claim actually answer the ASKED question, not merely "is it backed by some
chunk."

**First candidate mechanism, corrected for Phase 1's own outcome:** apply the CURRENT INCUMBENT NLI
entailer to `(question, claim)` pairs, the same way it already applies to `(chunk, claim)` pairs —
reusing the instrument rather than building a second one. This is the incumbent specifically, not
AlignScore or any Phase 1 bake-off candidate — Phase 1 closed with "no shippable candidate, incumbent
stands," so the incumbent is the ONLY verifier this pipeline actually has installed. **Fallback,
stated in advance:** if the incumbent's `(question, claim)` scores prove degenerate (e.g. don't
discriminate a genuine premise-mismatch from a genuine answer — measure before assuming either way),
the fallback is a DETERMINISTIC premise check (a lexical/rule-based comparison in the same family as
`entityGuard`/`numericGuard`) before any NEW model is considered for this pipeline — matching this
arc's own standing posture toward adding models only after a deterministic mechanism is shown
insufficient, not before.

**Frozen baseline for this phase's before/after: guard v1.1**
(`eval/baselines/2026-09-04-guardv1.1-687-results.json`), not the original pre-Phase-2 baseline —
Phase 2b measures its OWN effect on top of what Phase 2 already shipped, not a re-litigation of it.

**New standing invariant, added 2026-09-04 from this arc's own measurement error (`24RETR-P8`): any
trace/verification tooling built for this phase must read the SAME field production actually scores
— never reconstruct it by hand.** `bt.Primary`/`chunk.ParentText` is the concrete instance this arc
already got wrong once (a manual SQL query against `corpus_chunk.text` produced a false "9 guard-
caused cases" count, corrected only after a new real case exposed the gap). Reconstruction is drift
waiting to happen — a second, independently-written definition of "what text/score counts" WILL
diverge from production eventually, the same lesson `24RETR-P7` names for verifier selection. Any
Phase 2b trace tool should call the same accessor production uses, or fail loudly if that's not yet
practical, rather than re-deriving its own approximation.

**Adjudication set:** the `premise-mismatch` shape, grown from 1 seed (`verif-premisemismatch-01`,
the `neg56` trace) to 6 cases this amendment (5 of 6 authored siblings accepted; the 6th,
`verif-premisemismatch-07`, was independently found invalid — a sibling annual report published
the "absent" figure the case needed — and discarded rather than force-fit), authored under the
standing separation rule (a fresh, non-authoring agent drafted the siblings; a different fresh
agent independently verified each before acceptance) — includes one `scope`-axis case
(`verif-premisemismatch-04`: right entity, right predicate, wrong year/subset) so the anticipated
third axis is represented in the instrument before it's observed live, not after.

**Success criteria, made concrete 2026-09-04 (floor re-measurement DIRECTIVE):**

1. **`neg56` refused in 3 CONSECUTIVE runs under the gate.** Not "flips once" — 3 back-to-back runs,
   same code, same config, all `class != measured` for this question. Its flip history is now fully
   documented (`eval/baselines/README.md`'s floor re-measurement section): 7 runs measured across
   this arc show 3 genuinely different served outcomes (two distinct wrong numbers, "27" and "15",
   plus a clean refusal), and the most recent 4-run window under some form of this guard's own code
   achieved only a 2-run refused streak before a wrong-number answer broke it — so this bar is real,
   not already trivially cleared by the guard alone. A single favourable run remains explicitly
   insufficient evidence, as it always has been for this specific question.
2. **FalseRefused holds within the RE-MEASURED floor** (`eval/baselines/README.md`'s 2026-09-04 floor
   section, Wilson 95% CIs included — supersedes the original Phase 2 floor everywhere): table 3.9%
   [1.9%, 7.8%], operator-phrased 6.4% [4.1%, 9.9%], prose 9.2% [5.6%, 14.9%], n=181/280/152 as
   before. A question-relevance gate that suppresses real, grounded, correctly-cited claims broadly
   would trade one failure mode for a worse one, exactly the "measured-must-be-true outranks answer
   rate" rule this whole arc is built on.

**Chronic-flapper awareness, not yet acted on:** 15 questions (named in `eval/baselines/README.md`'s
floor section) are discordant in BOTH independent identical-config pairs measured so far — noise is
concentrated in a specific subset, not spread evenly across all 613 gold-answerable questions. Worth
watching if Phase 2b's own before/after lands a flip on one of these 15 specifically — harder to
credit to the fix alone than a flip on an otherwise-stable question.

**Residual, stated honestly, unchanged from the gate declaration:** the gate required reviewer
verification (an independent, non-authoring model context reading sources directly), not human
verification — that's satisfied, every question/case in the three previously-failing blocks plus
this amendment's new siblings is `reviewer-verified`. Assurance on the instrument is model-based
end to end; a human spot-check remains a standing, optional, non-blocking offer
(`eval/goldset/HUMAN-VERIFICATION-SAMPLE-2026-09-01.md` and its `-RESULTS.md`).

**Owed, not blocking:** prose's own noise floor needs n=208 for a 5pp/80%-power bar (current n=152)
— no bar was ever set for prose in this arc, so this doesn't gate any phase above.

**IMPLEMENTED AND MEASURED 2026-09-05** (full detail: `eval/baselines/README.md`'s Phase 2b Step 2
section). Incumbent NLI on `(question, claim)` measured genuinely degenerate (every score ~0,
confirmed via a raw-client control pair) — branch taken was the deterministic fallback,
`cmd/scd/attribute.go`'s `questionPremiseMismatch`, calibrated on the frozen 6-case shape (5/6
caught, 0 false positives on 39 accept-shape cases). Three full runs vs the v1.1 champion: no
McNemar-significant regression in any category or comparison (all p > 0.4); crossentity pair and
`isc-russia-1` rock solid across all 4 measurements; `isc-china-1` correct 3 of 4 (still not called
resolved). **`neg56` refused in 3 consecutive runs: FAILS** (2 consecutive, then a reversion) — a
direct, predictable consequence of calibrating honestly rather than force-fitting
`verif-premisemismatch-01`, which the gate was never built to catch. Also confirmed: only 1 of the 6
calibration cases (`verif-premisemismatch-01` itself) is a real gold-set question — the other 5 are
synthetic and never appear in `questions.json` — so the gate has no real production case to act on in
the current 687-question set at all, which is why the aggregate metrics show near-zero effect.

**SHIPPED 2026-09-05, on an amendment ratified by Dave** (full text: `eval/baselines/README.md`'s
2026-09-05 ship decision section). `questionPremiseMismatch` ships as DETERMINISTIC PARTIAL COVERAGE
of two named axes (predicate-type: money vs. count; scope-year: cumulative vs. a specific year), on
its own component evidence and the clean 3-run McNemar measurement — not as full `premise-mismatch`
coverage, and explicitly labelled DORMANT against the current live question set (only 1 of 6
calibration cases is real, and it's outside both axes). `v1.1 + questionPremiseMismatch` is now the
frozen champion.

**Step 3, same day: dormancy ended.** `n=4` new negative-control cases authored against real corpus
content, independently verified (4/4 VALID, separate non-authoring agent), merged into
`eval/goldset/questions.json`: 687 → **691** questions, 74 → **78** negative controls. 2 exercise the
predicate-type axis (`isc-annrep2021-22-neg-pm1`/`-pm2` — MI5/SIS 2020/21 budget figures redacted in
the ISC's own Annex B, real staff headcounts sitting in the immediately adjacent table), 2 exercise
the scope-year axis (`contest-2023-neg-cy1`/`ncsc-annrev2024-neg-cy1` — a real single-year
arrest/incident figure present, no cross-year cumulative sum stated anywhere in either document). The
gate has live production cases to exercise starting with the next full 691-question run.

**`neg56` reassigned: owner is the fine-tune verifier challenger** (a future fine-tuned model, not a
new lexical rule) — recorded here, not left as an open TODO with no owner.

**Mechanism analysis, why neither existing check reaches it, and why a third lexical rule was
rejected rather than attempted:** `verif-premisemismatch-01`'s mismatch is an ASPECTUAL one — "What
membership figure... AT proscription" asks for a STATIVE, point-in-time fact (who was a member at
one moment); "27... arrested... SINCE its proscription" states a CUMULATIVE/PERFECTIVE fact (a count
accumulated over an open-ended span). Neither of `questionPremiseMismatch`'s two checks reads this:
there is no money/count vocabulary split (both sides are about arrests/membership, the same general
topic) and no explicit calendar year on either side for the scope check to compare. The distinction
is grammatical aspect, not vocabulary category or date — a genuinely different axis from either rule.

**A third rule — direct lexical predicate-noun matching (does the claim contain a word cognate with
the question's own asked-for noun, e.g. "member"/"membership") — was considered and explicitly
REJECTED, not merely not-attempted.** This arc has already measured the exact failure shape such a
rule would risk twice: `entityGuard`'s own original build over-refused before it was widened from
per-fragment to chunk-scoped matching (24GROUND-P30), and the question-entity guard's v1 build
over-refused before `ExtractQuestionEntityWords` was narrowed to all-caps-only (24RETR-P4 Phase 2) —
both were cases where requiring a SPECIFIC WORD's literal presence rejected a genuine, correctly-
grounded paraphrase that simply used different vocabulary for the same concept. A predicate-noun
matcher for `neg56`'s shape carries the identical risk: a genuinely correct restatement of "membership
figure" using different wording (e.g. "were members of") would be just as likely to trip a naive
literal-noun check as the actual fabrication is. Better a named, honest gap than a rule that
reintroduces this arc's own most-repeated false-refusal pattern to close it.

**The case remains open, on the standing flapper list** (`eval/CHRONIC-FLAPPERS-2026-09-04.md`,
updated with `neg56`'s now 10-run history). **Single-run claims about it remain void** — this was
true before Phase 2b and stays true after; nothing in this phase's own measurement changes that.

## Decomposition phase — Step 1 mechanism selection, CHECKPOINT (2026-09-05)

Per Dave's DIRECTIVE ("Decomposition phase: make claims atomic, measured as one change"). Full
detail, prompts, real per-case outputs: `eval/decomposition/README.md` and its two companion files.

**Measurement design fixed before implementation** (per the DIRECTIVE's own stricter posture for a
generator-side change): unit of comparison is the QUESTION, paired McNemar against the frozen
champion (v1.1 + premise gate); answer-assembly policy stays out of scope (a failed claim still
refuses the whole answer, same as today); latency is first-class (attribution cost scales with claim
count, 2.7-14.3s per claim measured, so N claims multiplies the dominant cost) — none of this is
implemented yet, recorded here as the standing plan for Step 3.

**Step 1 result: three candidates tested at component level on a real 20-case fidelity set (mined
from this arc's own run logs, includes `comms-3`, `dcp-x3`, and 14 of the 15 standing flappers).**

| candidate | fidelity | reaches the target shape? | added variance | added latency |
|---|---|---|---|---|
| (i) deterministic sentence-split | 20/20 | only 1/5 compound cases (the one cross-sentence example) — fails BOTH named motivating cases | none | none |
| (ii) post-generation decomposition call | 10/20 clean + 2/20 malformed JSON | yes, when it works | a NEW model call per claim | +1 round-trip per claim |
| (iii) improved first-pass prompt | 14/20 (corrected — see below) | yes, on 4/5 compound cases tested | none (same call as today) | none |

**A real flaw in the (iii) test was caught and corrected before reporting, not glossed over**: an
independent verification pass found 13/20 apparent failures for candidate (iii), but several were
artifacts of comparing its fresh, passage-grounded output against a DIFFERENT, sometimes-wrong
historical answer it was never given (most strikingly `sdr-3`: the independent review flagged a
"corrupted 2.6% → 2.5%" as the set's worst failure, but the REAL corpus passage says 2.5% — the
historical "2.6%" was itself a pre-existing hallucination from an earlier, unrelated run; candidate
(iii)'s output was correct). Corrected against what candidate (iii) actually received: **6 real
issues in 20 (30%)**, concentrated in two identifiable, narrower failure modes — vocabulary
substitution not grounded in the corpus's own words (`comms-3`: "soldiers"/"satellite terminal" for
the passage's "crew"/"station", the same `24GROUND-P32` pattern measured once before) and dropping a
claim's own identifying name/label (`jccn125-1`'s bare "September 2025" fragment; `jccn125-2` drops
the approach's name "Coalition" entirely).

**Honest conclusion: no candidate passes fidelity absolutely, as the DIRECTIVE's own stated bar
requires.** (i) is safe but inert against the target shape. (ii) is disqualified on real, severe,
repeated fidelity failures (including one active quantitative-distortion bug — a single combined
total silently duplicated into four false per-category counts on `ipco2023-x4`) plus JSON-format
unreliability. (iii) is by far the strongest candidate once the test's own reference-mismatch
artifacts are corrected, but still shows 6/20 real issues, not 0/20.

**RULED 2026-09-05: fidelity bar amended in the open.** Absolute fidelity governs transformation
mechanisms ((i)/(ii) — (ii) stays disqualified on it); generation mechanisms ((iii)) are governed by
the system-level stop rules with named failure modes instead, on the basis that (iii)'s errors are
incumbent-class generation errors and the gate stack is the designed catch for that class — confirmed
by Step 1e (below): the historical `sdr-3` "2.6%" answer this whole investigation started from was
genuinely certified, and traced to a REAL, correctly-cited fact from a different section of the same
document, not an invented number.

**Step 1d: one tightening iteration on (iii), targeting both named residuals — result: WORSE, not
better.** Full detail: `eval/decomposition/README.md`'s Step 1d section. Independently re-verified
against the corrected methodology (corpus passage only, never a historical answer): fidelity dropped
from the corrected 14/20 (70%) to **8/20 (40%)**; the targeted dropped-label failure mode was NOT
reduced (4/20, same rate); a NEW, more dangerous pattern appeared — fabricated document/system
attribution sourced from the question's own "per &lt;document&gt;" framing (`jccn125-2`, `jcn118-x1`,
`jccn125-1`), the same `added attribution` shape `isc-russia-1` was named for at the start of this
arc's cross-entity work. The single most severe regression: `jcn218-3` (clean before tightening) lost
its entire attribution after — "Theresa May accused Russia... in November 2017" became the bare,
unattributed "Russia is seeking to weaponise information."

**Threshold check, as stated in advance:** "≤2/20 real issues AND zero dropped-label issues → go
straight to Step 2 wiring. Anything above either bound → table back to me." Both bounds missed by a
wide margin (12/20 real issues; 4 dropped-label issues). **Tabled back to Dave per the DIRECTIVE's
own rule — NOT proceeding to Step 2 wiring, NOT iterating further unilaterally.**

**Step 1e finding, filed:** `24RETR-P10` (`OPEN-FINDINGS.md`) — the historical `sdr-3` "2.6%" answer
was certified, but the correct mechanism is a within-document `premise-mismatch` (right document,
wrong section relative to what the question scoped itself to — "the introduction" vs. a different
oral-statement footnote in the same PDF), not a numeric fabrication; `numericGuard` worked correctly,
the claim's number genuinely matches its cited chunk's own number.

**Register note, per the DIRECTIVE:** candidate (i)'s own result stands as the reason a generation-
side fix is required — 4 of the 5 real compound cases mined from this arc's logs are single-sentence,
"and"-joined facts with no sentence boundary to split on; plain sentence-splitting cannot structurally
reach them, whatever its own fidelity record.

## Decomposition phase — confirm the generator, then branch (2026-09-05)

Per Dave's DIRECTIVE ("decomposition phase: confirm the generator, then branch").

**STEP 0 — fact first, evidence not memory.** Three independent, cross-checked sources, all
consistent: (1) live `SC_LOADOUT` (`launchctl getenv`) resolves to `/Users/dave/.superconductor/
loadout.json`, unchanged since 2026-08-30, whose `reason` capability entry is
`"ollama_tag": "olmo3-instruct:7b"`; (2) every served answer observed this whole session — including
direct raw `/v1/ask` responses smoke-tested during Phase 2b and Decomposition work — carries
`"producer":{"model":"olmo3-instruct:7b",...}`; (3) the local Ollama model registry
(`/api/tags`) does not contain `gpt-oss-20b` at all — `['olmo3-instruct:7b', 'olmo3-think:32b',
'olmo-3:32b-think', 'nomic-embed-text:latest', 'llama-guard3:1b', 'qwen3.5:35b-a3b-coding-nvfp4',
'qwen3:14b']` — it has never been pulled, let alone configured. `docs/reviews/26AUG-RET-CONSOLIDATED-
handoff.md`'s own P7 line records the decision: *"gpt-oss-20b default loadout... olmo3-instruct:7b is
retired on acceptance"* — marked **RESOLVED** in that review, but neither `TASKS.md` nor
`OPEN-FINDINGS.md` has ever mentioned its execution status until this check. **The swap was decided
and never executed. BRANCH A applies.**

### A1 — Decomposition phase CLOSES as DEFERRED-PENDING-GENERATOR, not failed

No mechanism passes on the retiring generator (`olmo3-instruct:7b`): (i) is fidelity-clean but
structurally can't reach the corpus's own real compound shape (single-sentence, "and"-joined —
register note above); (ii) is disqualified on real, repeated fidelity failures; (iii), the strongest
candidate, went from a corrected 14/20 to 8/20 on the ONE tightening iteration authorized, with the
targeted dangerous-direction residual unreduced and a new, worse failure mode (fabricated document
attribution) appearing. **Prompt iteration on this generator is abandoned here — not because the
approach is wrong, but because a small, retiring generator is the wrong substrate to keep tuning
against.**

**Contamination note, stated plainly:** two variants of prompt (iii) have now been evaluated against
the SAME 20-case fidelity set (`eval/decomposition/fidelity-set-2026-09-05.json`). Continuing to
iterate a prompt against a fixed eval set it has already been scored on twice is threshold-tuning by
another name, per this DIRECTIVE's own invariant — the set is PARTIALLY SPENT as an adjudicator. Any
future prompt iteration (on this generator or a new one) needs a FRESH holdout split — new real cases
mined from whatever the current champion's own run logs look like at that time, not a third pass over
these same 20.

### A2 — the GENERATOR SWAP opens as the next measured phase

An adopted lineup decision (26AUG-RET P7) carrying no measurement of its own, now blocking a phase —
recorded as a debt, not treated as a default. **Design, one change (generator only):**

- **Mechanism, not yet built — checked directly before assuming it exists**: no challenger-env
  pattern exists today for the generator model the way `SC_ENTAIL_CHALLENGER_BIN` exists for the
  entailer. `services/router.New` builds the router directly from the SIGNED loadout `Manifest`'s
  `Entries` — swapping just the `reason` capability's model tag additively (without re-signing the
  loadout) needs an analogous env-var seam at whatever call site constructs the router in
  `cmd/scd/main.go`, mirroring `activateEntail()`'s own pattern (checked before `SC_LOADOUT`, additive,
  unset in every real deployed configuration). Not built this pass — recorded as the first real piece
  of implementation work when this phase proceeds past planning.
- All gates/verifier/thresholds untouched; eval instance; three full runs (the flapper history voids
  single-run claims, same discipline as every prior phase this arc).
- **Pre-stated readings**: both metrics (FalseRefused, FalseAnswered) per category via McNemar (not
  point-vs-floor, per this arc's own standing correction); named cases watched explicitly — `comms-3`,
  `dcp-x3` (this phase's own motivating compounds — does a bigger generator decompose them unprompted,
  with no prompt change at all?), the crossentity sentinels, `neg56` (no credit claimed for a flapper
  flip, per its own 10-run history); the 15 standing flappers reported individually, not just in
  aggregate — **the flapper variance is generation-side (Step 0's own bounded note: confident-hit-vs-
  total-miss scoring, not a near-threshold wobble), so the generator swap is a LIVE CANDIDATE FIX for
  it, prediction on record before the run, not claimed after**; latency mean/p95 (20B vs. 7B is a real
  generation-cost change on a resident-budget appliance, not assumed free); **FalseAnswered rise beyond
  McNemar significance stops the phase**, the same stop-rule language this arc has used throughout.

### A3 — after the swap ships or is rejected

Re-run the 20-case decomposition component eval — corrected methodology (corpus passage as the only
reference), fresh independent verification, on the SHIPPED generator, with the ORIGINAL
(pre-tightening) candidate (iii) prompt (not v2 — v2's regressions were measured on the retiring
generator and may not transfer; starting from the untightened baseline avoids carrying over a fix
tuned for the wrong model). That table decides whether the decomposition phase reopens. Not started —
contingent on A2's own outcome.

### Either branch — filed regardless of which generator is live

- **`24RETR-P11`** (`OPEN-FINDINGS.md`): the question-framing-leakage finding — a question phrased
  "per `<document>`" can leak that framing into generated claim CONTENT as an attribution the cited
  chunk never states, invisible to the claim-vs-chunk verifier by construction (claim provenance is
  already lost by the time verification runs). Same shape as `isc-russia-1`'s `added attribution`
  finding, a newly-measured distinct causal mechanism.
- **3 new verifier-set cases** (`verif-addedattr-10/-11/-12`, `eval/goldset/verifier/cases.json`,
  112 → 115) preserving the three real examples this measurement produced, under the `added
  attribution` shape `isc-russia-1` already seeded — sourced directly from the Step 1d measurement,
  not a fresh authoring pass, since the underlying real-passage check was already independently done
  as part of that phase's own fidelity audit.

## 26AUG-RET lineup audit (2026-09-05) — decided / executed / measured, evidence not memory

Per Dave's DIRECTIVE ("lineup audit, then the generator swap phase"). **`TASKS.md` adopts the
three-state convention for every future lineup decision from here on: DECIDED (a ruling exists),
EXECUTED (the artefact is pulled/pinned and the code path uses it), MEASURED (a real before/after
number exists) — a decision is not a fact about the running system until all three are true, and
"resolved" in a review document only ever means the first one.**

| item | decided | executed | measured | evidence |
|---|---|---|---|---|
| Generator (gpt-oss-20b) | YES (P7) | **YES (2026-09-06)** | **YES (2026-09-06)** | `provisioning/loadout.json`'s `reason` entry re-provisioned via `scripts/provision-loadout.sh gpt-oss:20b reason-model T1 gguf reason OpenAI Apache-2.0` — no hand-edited JSON, no challenger env-var side-door; digest `17052f91a4...` cross-checked against the live engine's own reported digest for the tag. Measured: 3 full 691-question runs vs. the `olmo3` champion, corrected McNemar p<0.0001 overall (`eval/baselines/README.md`'s re-adjudicated checkpoint). **NOT YET TRUE of the actually-INSTALLED `~/.superconductor/loadout.json`** — that file still names `olmo3-instruct:7b`; updating it, reinstalling, and restarting the live daemon is a separate deployment action, not taken here (`CLAUDE.md`: "a commit is not a deployment") — flagged, not silently done or silently skipped. |
| Embedder, default (Granite-Embedding-R2) | YES (P5) | **NO** | NO | `ingestion/embed.py:37`: `_EMBED_MODEL = os.environ.get("SCD_EMBED_MODEL", "nomic-embed-text")` — the SAME model this review names RETIRED; `services/inference/embed.go`/`artefact_binding.go` confirm `nomic-embed-text` is still "the SAME resident model... today"; **no `embed` section exists in `loadout.json` at all** — the embedder is the one Tier-1 role with NO artefact-pinning/attestation surface currently, a deeper gap than "wrong model" |
| Embedder, challenger (arctic-embed-l-v2) | YES (P5) | **NO** | NO | absent from the local Ollama registry |
| Reranker (ModernBERT interim) | YES (P4/D1) | **YES** | **YES, then retired from active use** | `services/knowledge/funnel.go`'s own comment names `tomaarsen/reranker-msmarco-v1.1-ModernBERT-base-bce` (the mxbai-rerank naming violation §0 flagged is fixed HERE); `loadout.json`'s `rerank` section pins a real, signed artifact (`rerank.onnx` + tokenizer + ORT lib, all hashed); `eval/baselines/README.md`'s W3 arc measured B≥A within the noise floor and retired it from `cmd/scd/verbs_prod.go`'s `retrieveFunnel` (now calls `knowledge.FusedOnlyTrim` unconditionally) pending a fine-tuned replacement — artefact stays loaded/pinned (attestation-ready, one-line call-site change to reactivate), just not called. **Residual, not remediated, not mine to fix**: `gates/L2.5/CONTRACT.md:26` still names `mxbai-rerank` — the review's own "as-built violation to fix" named BOTH `funnel.go`'s comment and this file; only the former was fixed. `gates/` is Dave's exclusively (`CLAUDE.md`) — flagged, not touched. |
| Verifier (MiniCheck/Granite Guardian/LettuceDetect) | YES (P3, "pick on harness") | **YES** (full bake-off run) | **YES — no shippable candidate, incumbent stands** | `eval/verifier-bakeoff/BAKEOFF-RESULTS.md`, this whole arc's own Phase 1 |
| Parser, fast (Docling) | YES (P8) | **YES, Docling itself is live** — narrower sub-item unclear | NOT MEASURED | `loadout.json`'s `pdf_extraction` section pins a real, signed manifest; `/opt/homebrew/var/sc-docling/models/` holds `docling-layout-heron` (Docling's own default layout model) — **but this is NOT confirmed to be the SPECIFIC `granite-docling-258M` VLM triage pick P8 names for scanned/image-heavy documents**; no triage-router code (born-digital vs. scanned branching) found anywhere in the ingest path — the STANDARD Docling text-extraction lane is what's live, not the two-lane design P8 describes |
| Parser, heavy (olmOCR-2) | YES (P8) | **NO** | NO | no `olmOCR`/`olmocr` reference anywhere in the codebase; no artefact pins |
| FTS stemmer (porter, A4) | YES | **YES, confirmed both copies** | implicit (this whole arc's corpus has been re-provisioned and queried under it throughout) | `ingestion/corpus.py:57` and `services/knowledge/corpus_schema.go:99` — byte-identical DDL, both carry `tokenize='porter unicode61'` |

**Unexecuted items become tickets, debt named:**
- The generator swap — opened as its own measured phase below (A2), not a bare ticket, matching
  Phase 2/2b's own precedent (a phase this size gets its own tracked section, not a `24RETR-P#` row).
- `24RETR-P13` — embedder swap (Granite-Embedding-R2 default / arctic-embed-l-v2 challenger):
  decided, never executed, AND the embedder has no artefact-pinning surface in the loadout at all —
  filed to `OPEN-FINDINGS.md`.
- `24RETR-P14` — parser fast-lane triage router (`granite-docling-258M` VLM path for scanned
  documents) not confirmed built; only the standard Docling text-extraction lane is live — filed to
  `OPEN-FINDINGS.md`.
- `24RETR-P15` — parser heavy lane (`olmOCR-2`) not executed at all — filed to `OPEN-FINDINGS.md`.

## Generator swap — Step 1 (mechanism, above) and Step 2 (artefact) complete

**Step 2 — artefact pulled and verified, per the standing discipline, nothing assumed:**

- `ollama pull gpt-oss:20b` — 13GB, confirmed complete (`ollama list`).
- **Licence verified from the artefact itself** (`ollama show gpt-oss:20b --license`), not assumed
  from the review's own text: Apache License, Version 2.0. Matches expectation.
- **Real metadata, from the artefact** (`ollama show gpt-oss:20b`): architecture `gptoss`, 20.9B
  parameters, 131072 context length, MXFP4 quantization — matches `26AUG-RET-CONSOLIDATED-
  handoff.md`'s P7 description exactly (~13GB MXFP4, 131k context).
- **Resident footprint, measured, not estimated**: `ollama ps` while loaded reports 13GB, 100% GPU.
  Studio's own RAM, measured directly (`sysctl hw.memsize`), is 64GB — matching the review's own
  budget line, not assumed from the document.
- **Manifest digest, computed and cross-checked against the live engine**: `sha256` of
  `~/.ollama/models/manifests/registry.ollama.ai/library/gpt-oss/20b` =
  `17052f91a42e97930aa6e28a6c6c06a983e6a58dbb00434885a0cf5313e376f7`, and the live engine's own
  `/api/tags` reports the IDENTICAL digest for this tag — the two ends `services/inference/
  artefact_binding.go` binds already agree, confirmed directly before any challenger run uses this
  value. This is the exact `SC_GENERATOR_CHALLENGER_DIGEST` the Step 1 mechanism needs.

**Operational check, before any content is trusted — gpt-oss's channel-separated reasoning output:**
confirmed directly, both API shapes this appliance's own client could plausibly use:

- Native `/api/chat`: response carries `message.content` (the final answer) and a SEPARATE
  `message.thinking` field (the reasoning trace) — never concatenated.
- OpenAI-compatible `/v1/chat/completions` (**the shape `services/inference/ollama.go` actually
  calls**, confirmed by reading the code, not assumed): response carries `choices[0].message.content`
  and a separate `choices[0].message.reasoning` field.
- **`services/inference/ollama.go`'s own `chatResponse` struct only declares a `Content` field on
  `Message` — no `Reasoning` field exists in the Go type at all, so Go's decoder silently drops the
  reasoning JSON key on unmarshal.** No code change needed: the existing struct's narrow field
  selection already protects against reasoning-channel leakage into claim extraction, by construction,
  not by luck.
- **Three smoke questions, content inspected directly**: (1) a plain factual question ("capital of
  France") — content clean, no reasoning artefacts; (2) a multi-fact compound question matching this
  arc's own decomposition-phase shape — content clean (and, incidentally: gpt-oss-20b did NOT
  spontaneously decompose the compound fact into two claims without an explicit instruction either —
  relevant context for Step 4's own re-test, not a channel-separation finding); (3) a structured-JSON-
  output request matching the real pipeline's own `{"claims": [...]}` request shape — content is
  valid, parseable JSON, no reasoning contamination, no markdown fencing.

**Both artefact + operational checks pass. Proceeding to Step 3's measurement.**

**Pre-measurement smoke test, real production pipeline, challenger wired end-to-end**: confirmed
`producer.model: "gpt-oss:20b"` on a real `/v1/ask` response — the Step 1 mechanism works in
production, not just in unit tests. Three real questions:

- **`comms-3`**: gpt-oss-20b spontaneously split the compound claim into two separate claims with
  ZERO prompt changes — "crew of two soldiers" (`ungrounded` — a vocabulary-drift miss, "soldiers" vs.
  the passage's own "crew," the same `24GROUND-P32` pattern already on record) and "15 minutes"
  (`measured`, cited). Partial, not full, but real spontaneous decomposition where the 7B generator
  produced zero.
- **`dcp-x3`**: fully decomposed into two SEPARATE, CORRECTLY-CITED, BOTH-`measured` claims — "£3
  billion over the next two years" and "£6 billion over the subsequent three years," both cited to
  the same correct chunk. This phase's own named motivating case, spontaneously resolved, no prompt
  or mechanism change beyond the generator swap.
- **`jccn125-1`**: an ordinary atomic question — answer is the bare fragment `"September 2025"`, the
  SAME label-dropped shape flagged as a real defect in the decomposition phase's own candidate (iii)
  testing. One data point, not yet a pattern — noted, not concluded from.
- **Timing**: 14.4s / 23.5s / 9.9s for these three — same order of magnitude as the 7B generator's own
  typical range, not the multi-fold latency increase a naive parameter-count comparison might predict
  (MoE decode speed, per the review's own basis for the pick).

**Full 3-run measurement launching now** (`2026-09-05-genswap-run1/2/3-results.json`), per A2's
recorded plan — this smoke test is encouraging, real evidence, not a substitute for it.

**Step 3 measured 2026-09-06** (full detail, all tables: `eval/baselines/README.md`'s "Generator swap
(`gpt-oss:20b`) Step 3" section). Three full 691-question runs vs. the frozen `v1.1+
questionPremiseMismatch` champion (`olmo3:7b`, `2026-09-05-phase2b-run1/2/3-results.json`), paired
same-run-index:

- **FalseRefused: significant improvement all 3 runs** (McNemar overall p<0.0001/<0.0001/0.0002),
  driven mostly by operator-phrased (clears in all 3); prose clears 2/3; table clears 1/3.
- **`24RETR-P16` FILED (HIGH), the headline result of this checkpoint, not the aggregate above**:
  ≈50-70% of every run's "new false refusal" count (8-14 of 17-26 per run) is `gpt-oss` producing a
  claim that VERBATIM CONTAINS the gold fact once whitespace-normalized, which the grounding/
  entailment path still classes `ungrounded`. Two untraced sub-shapes: some carry `Citations: null`
  (no chunk attached), others carry a real citation and are STILL refused (the entailment check
  itself rejects a claim its own cited chunk supports). Concrete named instances: `isc-russia-1`
  (2/3 runs), `isc-russia-4` (2/3), `isc-china-1` (3/3), `isc-china-5` (whitespace variant, all 3).
  Not traced past this measurement — `funnel_log` was empty (tracing not enabled for these runs).
- **FalseAnswered: stop rule NOT triggered** — flat-to-slightly-positive in all 3 runs (p=1.0/0.68/
  0.62).
- **`neg56`: refuses 3/3**, but via a NEW hallucinated number ("300 members," distinct from either of
  the champion's own wrong numbers) tripping the pre-existing pipeline — not credited to
  `questionPremiseMismatch` or any built mechanism, exactly as this arc's own reassignment note
  predicted.
- **Sentinels: NOT a clean sweep.** Crossentity pair holds. `isa1994-4` unchanged (a pre-existing
  false refusal, unaffected either way). `isc-russia-1` and `isc-china-1` are named `24RETR-P16`
  instances, not a hold — this corrects an earlier informal read of these two as "safe direction."
- **Flappers: 11/15 stable**, confirming this phase's own pre-registered prediction that
  generation-side variance falls. Caveat: 2 of those 11 (`contest-x5`, `iiss-europe-defence-2`) are
  stable only because they're consistently CORRECT and consistently mismeasured by the U+202F gap,
  not because the underlying generation instability is actually gone. 4/15 still flap.
- **`24RETR-P9` re-quantified, corrected upward**: U+202F affects 34-37/613 gold-answerable questions
  per run (≈5.5-6%), not the ≈9-10 (≈1.5%) estimated informally earlier in this phase — recorded as a
  correction, not silently overwritten. Of those, only 2-3 per run actually flip the champion
  comparison; most are stable-in-both or genuine non-matches.
- **Latency: ≈2.6-2.7x mean (7.4-8.0s → 20.0-20.6s), ≈2.9x p95 (16.6-16.9s → 47.9-49.2s)**. Also a
  correction from an earlier informal estimate (≈17.5-18s/≈38-42s) — recomputed directly from
  `elapsed_ms` for this write-up. The decomposition phase's own 25s/40s thresholds were never
  restated as binding for this phase, but the p95 figure sits above the 40s figure and is reported as
  such rather than silently assumed within an unstated analogous bound.

**CHECKPOINT, not a ship decision — presented to Dave, per the DIRECTIVE's own instruction.** Step 4
(decomposition component re-run on the shipped generator) is explicitly contingent on Step 3's ship
decision and has NOT started.

**Re-adjudicated 2026-09-06** (per Dave's DIRECTIVE "P16 + harness fix, then re-adjudicate the swap";
full detail: `eval/baselines/README.md`'s "Harness fix, `24RETR-P16` traced, re-adjudicated checkpoint"
section):

- **Harness fix**: `eval/goldrun.go`'s gold-fact matcher now normalizes every Unicode whitespace-class
  rune, not just U+202F — `comms-1`'s own flip needed U+00A0 specifically, confirming the class-based
  fix (not a character-specific patch) was necessary. Re-derived from stored answers (no re-run): 14/
  12/11 questions per run actually flip; champion (olmo3) unaffected (0/0/0). Corrected FalseRefused
  McNemar is STRONGER, not weaker, in every run (overall p<0.0001 all 3; table category still never
  clears — an honest, unchanged residual).
- **Pipeline sweep** (same DIRECTIVE): one genuine hit, `findClaimSpan`/`denialGuard`
  (`api/grounding/support.go`) — an exact whole-claim substring search that silently FAILED OPEN
  (disabled the denial-wrap check, not a false refusal) whenever the claim carried non-ASCII
  whitespace. Fixed the same way as the harness, pinned by two new tests. Every other candidate site
  (`numericGuard`, `entityGuard`, citation resolution, `predicateMismatch`/`scopeMismatch`) confirmed
  safe by construction or by direct measurement; `assertsAbsence` flagged as the same class,
  unmeasured, not fixed this pass (scope discipline, not an oversight).
- **`24RETR-P16` traced and root-caused, not left as two untraced sub-shapes.** Citation-format
  hypothesis rejected BY ARCHITECTURE (`attribute()` never parses the model's own citation format for
  any generator — 24GROUND-P34). Unicode-contamination hypothesis rejected BY MEASUREMENT (U+202F-
  bearing claims entail cleanly). Genuine verifier rejection CONFIRMED and root-caused: gpt-oss adds
  content beyond the winning chunk sentence (sometimes a true qualifier, sometimes an interpretive
  frame echoing the question's own wording) at materially higher frequency than olmo3 did, and the
  existing strict per-sentence entailment + all-claims-must-pass assembly design (calibrated against
  the sparser generator) refuses more of it. This is `24RETR-P11`'s own already-filed mechanism
  (question-framing leakage), recurring at higher frequency, not a new defect. `isc-russia-1` and
  `isc-china-1` are reclassified as `24RETR-P16` instances in the record.
- **Property change recorded**: `olmo3`'s zero-invention property (`neg56`'s prior 25/27+15 wrong
  numbers were always TRUE corpus facts attached to the wrong question, never fabricated) does NOT
  transfer to `gpt-oss` — "300 members" (all 3 runs) is the first invented value this arc has
  measured. `24RETR-P6` (redaction-certification guard) priority raised: it was filed as a precaution
  against a future looser verifier paired with a non-inventing generator; the generator side of that
  combination is no longer hypothetical. Full text in both `OPEN-FINDINGS.md`'s `24RETR-P6` row and
  this file's own 2026-09-04 RECORD (amended in place, visibly, above).
- **Flappers, re-derived**: still 11/15 stable, now cleanly — `contest-x5`/`iiss-europe-defence-2` are
  genuinely, correctly stable (harness-fixed), not stable-via-scoring-artifact.
- **Latency restated against the review's own named alternatives, decisive not tunable**:
  `gpt-oss-120b` excluded by the review itself (budget); `OLMo-3-32B` explicitly slower per the
  review's own words; `gpt-oss-20b`/MXFP4 is already the smallest, most-quantized member of its own
  family — there is no cheaper same-family SKU to fall back to. The review's own stated basis for
  expecting acceptable latency ("MoE decode speed") did not hold up against the real measurement
  (p95 ≈3x the champion's).

**CHECKPOINT, re-adjudicated on corrected information — still not a ship decision.** Presented to
Dave per the DIRECTIVE's own instruction. Step 4 of the original generator-swap DIRECTIVE
(decomposition component re-run on the shipped generator) remains not started.

**STEP 3 — bounded latency investigation, complete, report only (2026-09-06)** (full detail:
`eval/baselines/README.md`'s own STEP 3 section). Direct Ollama `/api/chat` calls, not the full
pipeline: decode rate is IDENTICAL between `gpt-oss` (~55-63 tok/s) and `olmo3` (55.15 tok/s) — rules
out Metal/quantization/decode-config. Prompt-tokenization inflation (~2x at small scale) converges to
noise at realistic prompt size. **The actual lever: `gpt-oss`'s reasoning ("thinking") channel, at its
shipped DEFAULT (unset — `services/inference/ollama.go`'s `chatRequest` has no `Think` field at all),
generated 1,244 tokens / ≈21.0s on a realistic prompt — closely matching this arc's own measured
≈20-20.6s mean per-question latency.** Setting `think: "low"` cuts this to 436 tokens / ≈7.6s, near
parity with `olmo3`'s own ≈7.1s on the same prompt — a clean, monotonic, ~5.4x spread confirmed across
all 4 documented `think` levels (`false`/`"low"`/`"medium"`/`"high"`) on a control prompt. **Two levers
named, honestly ranked, not inflated to look comparable**: (1) `think: "low"` — dominant, accounts for
nearly the whole regression by itself; (2) a `num_predict` backstop — genuinely marginal, defensive
only, no case measured needing it this pass. **No tuning shipped** — `think: "low"` is a real code
change needing its own McNemar before/after pass (not just a latency number) before it ships, per the
DIRECTIVE's own instruction.

**STEP 4 — decomposition phase re-run per A3, complete, checkpoint (2026-09-06)** (full detail:
`eval/decomposition/README.md`'s STEP 4 section; summary: `eval/baselines/README.md`'s own STEP 4
section). Same 20-case fidelity set, ORIGINAL (pre-tightening) candidate (iii) prompt, on the shipped
`gpt-oss:20b`, corrected methodology, independent non-communicating verification. **A real methodology
mistake was caught mid-run**: the first attempt used `think: "low"` (STEP 3's own latency lever, never
shipped) to save time, which measurably degraded decomposition quality (3 cases collapsed to
near-fragment outputs) — discarded, redone with `think` unset (the actual shipped default). **Result:
16/20 fidelity PASS (80%), better than `olmo3`'s own corrected 14/20 (70%).** 3 of the 4 failures are a
third independent confirmation of `24RETR-P11`'s question-framing-leakage mechanism, now measured in
decomposition itself (the model fills a fragmentary/truncated passage's gaps with the question's own
wording) — not a new defect, the same one already tracked, recurring in a fourth pipeline location.
The 4th failure (`eq-3`) is genuinely new: a stated range split into two fabricated point-values.
**Checkpoint, not a ship decision** — whether the phase reopens is presented as evidence, not decided
here, per the DIRECTIVE's own instruction.

**STEP 2b — invented-value verifier cases, complete (2026-09-06)** (full detail: `eval/baselines/
README.md`'s STEP 2b section). 7 cases shipped to `eval/goldset/verifier/cases.json` under a new
`"invented-value"` shape, not padded to the DIRECTIVE's own named target of 8 — reported honestly. 2
mined and independently confirmed (`neg56`, `contest61`); a 3rd mining candidate (MI5's redacted
budget figures) was found, checked corpus-wide (not just the presumed source document), and correctly
DISCARDED as a cross-entity misattribution, not an invention — a real process lesson, recorded. 5
authored via the standing separation rule; the verification pass caught the authoring agent citing a
non-existent third confirmed instance (actually an already-filed `cross-entity` case) as
invented-value precedent in 3 of the 5 — corrected by the coordinating context before merge, with the
correction disclosed in each case's own record rather than silently fixed.

**STEP 2a — P6 redaction guard, live, before/after measured (2026-09-06)** (full detail: `eval/
baselines/README.md`'s STEP 2a section; implementation: `api/grounding/support.go`'s
`redactionGuard`/`redactionMarkerRe`, 7 unit tests in `redaction_test.go`). Corpus census taken while
building the guard found the marker (a standalone `\*{3,}` token) 2,900+ times across 4 ISC-report
documents alone — far more widespread than the 2 previously-known cases suggested; the regex was
hardened against markdown-bold (`**word**`) false-positiving on this evidence, though none was found
in this corpus. Before/after measured on the 109-question ISC-document subset (the redaction-dense
part of the corpus, not a full 691-question run): the one known real case
(`isc-annual-report-2023-2025-neg53`) refuses identically in both runs. 20/109 flips observed, but
ALL 6 sampled directly trace to ordinary `gpt-oss` rephrasing noise unrelated to redaction (2 are the
SAME already-known `24RETR-P16` instances), and the flips are bidirectional (5 of 20 are
improvements) — the signature of generator noise, not a guard-caused regression. No unintended
regression found; limitation of a single-run comparison stated plainly, not overclaimed.

## Decomposition phase — wired and measuring on the shipped generator (2026-09-06)

Per Dave's DIRECTIVE ("decomposition: wire and measure on the shipped generator"). STEP 0/1 complete
(full detail: `eval/decomposition/README.md`'s own STEP 0/STEP 1 sections). **Frozen definition
pinned explicitly, not left implicit**: prompt = `ask-decompose` (candidate iii v1, original
untightened, byte-identical to the measured artifact), generator = `gpt-oss:20b`, `think` = UNSET
(the shipped default, NOT `"low"` — STEP 4's own methodology mistake showed that setting degrades
fidelity). **Coupling rule recorded**: any future `think`-level change is a config change to this
component and re-runs its own decomposition eval before shipping; the STEP 3 latency lever now
explicitly carries this condition.

**Wired via `SC_ASK_PROMPT_CHALLENGER`** (`cmd/scd/ask_prompt_challenger.go`), same challenger-env
posture as the generator seam, no digest needed (a registered prompt's `Version` is already derived
from its `Text`). All gates/verifier/assembly policy untouched — this seam only changes which prompt
text is used, nothing downstream of the model call. Smoke-tested on the real `/v1/ask` path: `comms-3`
decomposed into two correctly-cited `measured` claims, `prompt_version` confirms the challenger
served.

**STEP 2 (measurement) launching now** — three full 691-question runs vs. the frozen champion
(`gpt-oss` single-claim, per the 2026-09-06 re-adjudicated checkpoint), per-run results to follow.

**STEP 2/3 — three full runs measured, checkpoint (2026-09-06/07)** (full detail: `eval/decomposition/
README.md`'s STEP 2/STEP 3 sections; summary: `eval/baselines/README.md`'s own decomposition-phase
section). FalseRefused improves significantly in all 3 runs (p=0.0077/0.0174/0.0032), matching the
pre-stated prediction. FalseAnswered shows no significant rise in any run; every new false-answered
case across all 3 runs was checked individually against the P11 stop-rule's exact definition and NONE
match it — one genuinely new but different mechanism was found and filed (`24RETR-P17`, an
`assertsAbsence` marker gap, not P11's added-content shape). `comms-3` FAILS its own named 3/3-hold
criterion (1/3) — traced to the SAME pre-existing vocabulary-substitution defect this case was already
flagged for in Step 1's own testing, not a new mystery. `dcp-x3` holds cleanly. Flappers: 13/15
stable-and-correct across all 3 runs, up from the champion's own 11/15 — confirms the stabilisation
prediction. Latency: mean 24.56s / p95 62.33s (avg of 3), passes the ~40s conditional-ship block with
margin, a real +20-26% cost over the single-claim champion, now quantified for Phase 3's own premise.

**CHECKPOINT — not a ship decision, presented with the full table per the DIRECTIVE's own
instruction.** Positive on every pre-stated metric except one named criterion's own literal hold rate,
which fails for a reason already on record, not a surprise.

## Decomposition phase — SHIPPED, Phase 3 opens (2026-09-07)

Per Dave's DIRECTIVE ("decomposition ships; Phase 3 opens"). **STEP 1 — shipped**: `ask-decompose` is
now `wireVerbs()`'s base prompt (`cmd/scd/verbs_prod.go`), not behind the challenger flag —
`SC_ASK_PROMPT_CHALLENGER` moves on to the next bake-off, same posture the generator seam took.
Re-smoke-tested with no env var set: `prompt_version` confirms `ask-decompose` served by default.
**Frozen champion, superseding the 2026-09-06 definition**: `gpt-oss:20b` + `ask-decompose` +
question-entity guard v1.1 + `questionPremiseMismatch` + `redactionGuard` + incumbent verifier +
RRF-only. Full detail: `eval/baselines/README.md`'s own SHIP section.

**`comms-3` FAILED-AS-WRITTEN (1/3, not 3/3) — recorded open, not reinterpreted, amendment attached.**
Reassigned to the ALREADY-OPEN `24GROUND-P32` (`OPEN-FINDINGS.md`, filed 2026-08-25) as a new measured
instance of that same finding's own named pattern (generic-vocabulary substitution despite the
"prefer the corpus's own wording" instruction) — confirms the finding's own prior conclusion that this
is a model-register issue, not specific to any one prompt or generator. Safe direction (false refusal
of a true claim, not a false acceptance); no fix attempted, per that finding's own standing "not
another prompt iteration without a reason to expect a different result" rule. `dcp-x3` and the 13/15
flapper stabilisation both hold, confirmed.

**STEP 2 — latency reconciled** (full paragraph: `eval/baselines/README.md`'s own STEP 2 section).
Single-claim champion mean = 20.39s (recomputed precisely: 20.60/20.57/20.01s); decomposition mean =
24.56s; delta = 4.16s, attributable to per-claim attribution cost by elimination (the only stage that
changed). The DIRECTIVE's own "~40s" was always a pre-stated BLOCK THRESHOLD, never a measurement — it
is not the champion's mean, and decomposition clears it with a ~15s margin. Phase 3 inherits: mean
24.56s, p95 62.33s, delta 4.16s.

**STEP 3 — `24RETR-P17` fixed, fenced micro-change (2026-09-07)** (full detail:
`OPEN-FINDINGS.md`'s `24RETR-P17` row). `absenceMarkers` (`cmd/scd/attribute.go`) gains `"does not
give"`/`"did not give"` — the ONE measured verb, not an audit. 4 unit tests, including a negative
control guarding against this becoming a general negation detector. Real before/after on the eval
instance: repeated live calls to the exact failing question captured the generator's own phrasing
variance — before, 1 of 3 calls used "does not give" and wrongly certified `class=measured`; after,
2 of 4 calls used "does not give" and both correctly `ungrounded`, with the already-covered
"does not specify" phrasing unchanged in both. **Siblings enumerated in the ticket, not fixed** (the
entityGuard lesson): 15 plausible absence-verbs named for a future pass to check before assuming a new
gap is novel.

## Phase 3 opens — claim-aware attribution (2026-09-07)

Per Dave's DIRECTIVE ("decomposition ships; Phase 3 opens"), STEP 4. Scoping only — premise and design
note recorded, no implementation this pass.

**Premise, updated by everything measured since Phase 3 was first named** (`TASKS.md`'s own Phase 2
section, 2026-08-31: "the claim-decomposition phase... slots AFTER Phase 2/2b and BEFORE Phase 3" —
Phase 3 was always attribution work, blocked on decomposition landing first):

- **Atomic claims now exist to attribute — the phase's original assumption, finally true.** Before
  this session, `attributeByArgmax` mostly saw one bundled multi-fact claim per answer (flat 1.0
  claims-per-answer, the decomposition phase's own founding measurement). Decomposition shipped
  2026-09-07 — attribution now genuinely operates per-claim, the substrate this phase was designed
  for.
- **Corpus redundancy is the norm, not an edge case.** Measured throughout this arc: the SAME fact
  routinely appears in more than one place — within one document (`isc-china-1`'s own restatement)
  and across documents (`isa1994-4`'s cross-document near-duplicate; `24RETR-P6`'s IPCO/NCSC budget
  cross-entity confusion, this session). Attribution choosing AMONG redundant candidates, not just
  finding ONE sufficient one, is the actual shape of the problem, not a corner case.
- **`24RETR-P10` adds SECTION-SCOPE to the question-blindness axes.** `sdr-3`'s certified claim was a
  real, correctly-cited fact from the WRONG SECTION of the right document relative to what the
  question scoped itself to ("the introduction" vs. a different oral-statement footnote) —
  `numericGuard` worked correctly; the gap is that nothing checks whether the winning chunk answers
  the section the QUESTION named. A third axis alongside cross-entity (wrong referent) and
  premise-mismatch (wrong predicate) — same root cause (`attribute.go`/`support.go` have no visibility
  into the original query), different symptom.
- **Attribution is the dominant per-claim cost, and the tail is the target.** This session's own
  latency reconciliation (above): decomposition's mean delta over the single-claim champion is 4.16s,
  attributable to per-claim attribution by elimination (the only stage that changed); decomposition's
  own p95 is 62.33s. Claim-aware attribution is not just a correctness fix — it is aimed at the same
  stage the latency tail comes from.

**Design note to carry into implementation**: attribution selecting the chunk that answers the
QUESTION (not just entails the claim) is where the section-scope axis gets fixed — the same fix shape
closes cross-entity and cross-document redundancy too, since all three are instances of "a sufficient
chunk was picked, not the RIGHT one." This is the LAST stage in the pipeline that is still
question-blind (`attribute.go`/`support.go` never see the original query) — closing it makes the whole
attribution path question-aware, matching the pattern the question-entity guard (v1.1) and the
premise gate already established one layer up (at the CLAIM level, not yet at the CHUNK-SELECTION
level).

**Success cases, standing, not reset by this opening**:

- **`isc-china-1`** — within-document restatement (`attributeByArgmax`'s missing "right referent, not
  just a sufficient one" check). **Still only OBSERVED-CORRECT, never granted "resolved"** — this
  arc's own standing caution against a single favourable run (most recently reconfirmed: correct 3 of
  4 measurements in the guard-v1.1 checkpoint, `eval/baselines/README.md`). Phase 3's own criterion for
  this case is a CONSISTENT correct restatement across repeated runs, not one more favourable draw.
- **`isa1994-4`** — cross-document near-duplicate. **Unregressed but never fixed** across every
  measurement this whole arc has taken (most recently: `ungrounded` in all 3 decomposition runs,
  unchanged from every prior champion). A chronic false refusal, not yet touched by any phase's own
  mechanism — Phase 2's cross-entity fix didn't reach it (still `ungrounded`, not a wrong confident
  answer), and neither has anything since.

**Not started**: mechanism design, implementation, or measurement — this is the phase OPENING, per the
DIRECTIVE's own STEP 4 framing, not implementing.

## Queued behind (no action) — fast-mode characterisation run

Per the DIRECTIVE. A `low`-think vs. champion two-row characterisation table for a future UI fast-mode
switch is named but explicitly NOT actioned this pass. **Per the standing coupling rule** (this
session's own decomposition STEP 0): any `think`-level change re-runs the decomposition component eval
as part of its own before/after — this queued item inherits that condition already, recorded here so
it is not rediscovered as a surprise when picked up.

## Phase 3 STEP 0 — design on paper, CHECKPOINT (2026-09-07)

Per Dave's DIRECTIVE ("Phase 3 execution: claim-aware, question-aware attribution"). **This is the
checkpoint the DIRECTIVE's own STEP 0 names — presented here, NOT proceeding to STEP 1 wiring this
pass.** "Paper checks precede wiring" is an invariant, not a formality; 0c below found a real design
flaw before any code existed to carry it.

### 0a — the selection rule, as a deterministic ranking

Three tiers, applied to the candidate set attribution already has (no retrieval change):

1. **TIER 1 — entity evidence.** A candidate whose chunk text/RetrievalText OR document identity
   contains every entity word `api/grounding.ExtractQuestionEntityWords(question)` extracts ranks
   above one that doesn't. **Reuses the EXISTING function, `ChunkOrDocumentMentionsAllEntities`**
   (`api/grounding/support.go:1101`, shipped v1.1) — no new mechanism, a new CALL SITE at the
   attribution/argmax stage instead of only at the claim-level guard it serves today.
2. **TIER 2 — section-scope affinity, NARROWLY SCOPED.** Within a tier, a candidate whose heading
   path (extracted from `RetrievalText`, see 0b) lexically matches an EXPLICIT, ENUMERATED set of
   structural-reference phrases the QUESTION uses — "the introduction," "the foreword," "the
   executive summary," "the conclusion," a named "chapter N," "table N," "annex N," "appendix N" —
   ranks above one that doesn't. **Deliberately narrow, the `absenceMarkers`/`denialMarkers` posture,
   not a general keyword-overlap detector against the WHOLE heading path** — 0c below measured why a
   broader version is actively dangerous, not just unhelpful. **A no-op when the question carries no
   such marker** — every candidate ties, tier 3 decides.
3. **TIER 3 — verifier score, UNCHANGED.** The existing argmax-over-NLI ordering, applied within
   whatever tier-group a candidate landed in. This is the ONLY tier that was ever the mechanism
   before this phase.

**Certification threshold is UNCHANGED, at every tier.** This rule decides which admitted candidate
attribution CHECKS FIRST / prefers among ties — it never lowers the bar a candidate must clear to
certify. A candidate that would have failed to certify today still fails; this phase can only change
WHICH candidate gets the chance.

### 0b — what section metadata actually exists today (verified against the real store, not assumed)

- **Heading path EXISTS, but is NOT a structured field.** `corpus_chunk.retrieval_text`
  (`services/knowledge/store.go`'s `Chunk.RetrievalText`) is ONE text column: the section-heading
  path (from Docling markdown `#`-headings, tracked as a nesting stack in `ingestion/ingest.py`) is
  PREPENDED to the chunk's own verbatim `Text`, joined by newlines — there is no separate
  `HeadingPath` field on `Chunk`, in Go or in the SQLite schema (`.schema corpus_chunk`, checked
  directly). **Extracting it requires a new small deterministic utility** — strip the known `Text`
  suffix (or `Text` prefixed by a table's header row, for a table-row chunk per
  `_table_data_rows`) from `RetrievalText` — operating on EXISTING data, not a new scored component,
  but a real piece of NEW code this phase must write, named honestly rather than assumed already
  available.
- **Page number exists** (`Locator.Page`) but is not useful for matching a question's own named
  section (a question names "the introduction," essentially never a page number).
- **No structured section-TYPE field** (prose vs. table vs. footnote) — table-row status is
  inferable from `RetrievalText`'s own known table-header-prefixed shape (`_table_data_rows`'s
  construction), not a first-class flag.
- **Verified against the real store** (the isolated eval instance's `store.db`, `corpus_chunk` table,
  direct `sqlite3` queries — not inferred from code alone):
  - `sdr-3`'s wrongly-cited chunk (`6b67355f...`): `retrieval_text` starts `## A new era of threat`.
  - The REAL gold chunk (`791a3de8...`, found by querying for the gold fact's own text, not assumed
    from the prior finding's own description): `retrieval_text` starts
    `## Prime Minister's Introduction` — an exact, unambiguous match to the question's own "the
    Prime Minister's introduction" phrasing.
  - **Corpus redundancy confirmed concretely, not just asserted**: the SAME approximate figure
    (2.5%/2027, 3%/next-Parliament) also appears under `## Invest`, `## Foreword from the Reviewers`,
    and `## 1. Introduction and Overview` — FOUR different sections of the ONE document state a
    version of this fact. Section-scope is not a rare tie-breaker; it is live, dense redundancy.

### 0c — paper-check against the named cases, reconciled with real data

**`sdr-3`/`24RETR-P10` — RESOLVES CLEANLY.** Both candidates are in the same document (entity tier
ties). Tier 2 fires: the question names "the introduction" explicitly; the gold chunk's heading is
literally `## Prime Minister's Introduction` (matches); the wrongly-cited chunk's heading is
`## A new era of threat` (does not match, and does not match any of the enumerated markers). Gold
ranks first into tier 3, which the existing verifier can then be asked to certify against.

**`isa1994-4` — RESOLVES ON RANKING, CERTIFICATION OUTCOME NOT PAPER-DECIDABLE.** Tier 1 fires and
discriminates cleanly, verified against the real store — the question's own extracted entities
(`Intelligence`, `Services`, `Act`, from "Intelligence Services Act 1994") are present in the gold
ISA-1994 chunk's own document identity and text; they are ABSENT from BOTH near-duplicates found in
the real corpus: the case file's own named IPA-2016 candidate (`legislation-gov-uk_investigatory-
powers-act_2016.pdf`, heading `## 227 Investigatory Powers Commissioner...`) AND a THIRD
near-duplicate this check found that wasn't in the original case file, Security Service Act 1989
(`## 1989 CHAPTER 5`) — neither mentions "Intelligence" or "Services" (the 1989 act's own filename
token is `service`, singular, an exact-token mismatch against the question's `services`). **The rule
correctly promotes the gold chunk to the tier attribution checks first.** What it CANNOT resolve on
paper: the case file's own `measured_outcome` records that even when the gold chunk plausibly reached
the generator under the CURRENT (unordered) system, it "still returned `class=ungrounded`... not yet
root-caused whether that non-certification is the same referent-confusion mechanism or the separate
NLI paraphrase-sensitivity class documented for `comms-3`." **Since certification threshold is
UNCHANGED, if the underlying cause is verifier paraphrase-sensitivity rather than wrong-candidate
selection, this rule alone may not flip `isa1994-4` to a correct restatement.** Recorded as a genuine
risk to STEP 2's own measurement, not papered over.

**`isc-china-1` — DOES NOT CLEARLY RESOLVE ON PAPER; A NAIVE VERSION OF THE RULE WOULD HAVE MADE IT
WORSE, CAUGHT AND REDESIGNED AROUND.** Both candidates are the SAME document (paragraph 8 and
paragraph 62 of the ISC China report) — tier 1 ties. The question ("...characterise the SCALE of
China's state intelligence apparatus...") does not name a structural section by an explicit marker
phrase, so the NARROWLY-SCOPED tier 2 (as designed) is correctly a no-op here — **but the first
version of this design, checked against the real store, was NOT narrow: a general lexical-overlap
match between the question's own words and the FULL heading path would have made paragraph 62 (real
heading, verified: `## Scale`) rank ABOVE paragraph 8 (real heading, verified: `## The 'whole-of-state'
threat`) — the coincidental match between the question's own word "scale" and the WRONG chunk's
literal section title, which is exactly backwards.** This is why 0a's tier 2 is scoped to an
ENUMERATED, closed set of structural markers ("the introduction," "table N," etc.) rather than
general keyword overlap — the version that would have actively regressed this case was designed out
before wiring, not discovered after. With tiers 1 and 2 both tied for `isc-china-1`, resolution falls
to tier 3 (the existing, unchanged verifier score) — whether it already prefers the more complete
restatement is a MEASUREMENT question, not one this paper check can settle. **Consistent with the
DIRECTIVE's own framing of `isc-china-1` as "still only observed-correct, never granted resolved"** —
this phase's rule is not expected to be the single fix; STEP 2 measures whether it helps at all.
**Assumption to verify in STEP 1, not silently carried**: whether paragraph 8 is even in the admitted
candidate set for this query — if retrieval never surfaces it, no attribution-level reordering can
reach it, and the defect would be upstream of this phase entirely.

**Crossentity pair (`ncsc-annual-review-2024-neg15`/`-16`) — MUST NOT BE RESURRECTED, and isn't, by
construction.** Tier 1 reuses the EXACT existing `ChunkOrDocumentMentionsAllEntities` check these
controls already fail today (the mechanism that already refuses them, unchanged). This rule adds no
new way to PASS that check — it only reorders candidates that already pass it — so a candidate that
fails it today continues to fail it identically after this phase ships.

### Inventory summary and open risks, for the checkpoint

| case | tier that discriminates | paper verdict | verified against real store? |
|---|---|---|---|
| `sdr-3`/P10 | Tier 2 (section-scope) | resolves cleanly | YES — real heading paths queried |
| `isa1994-4` | Tier 1 (entity evidence) | ranking resolves; certification outcome uncertain (verifier paraphrase-sensitivity risk, not yet root-caused) | YES — 3 real candidates queried, including one not in the original case file |
| `isc-china-1` | none (both tiers tie) | not resolved by this rule alone; a naive design would have REGRESSED it, redesigned before wiring | YES — both real headings queried, caught the "Scale" trap |
| crossentity pair | Tier 1 (unchanged) | must not resurrect; doesn't, by construction (same existing check) | reasoned from the existing shipped mechanism, not independently re-queried this pass |

**Not yet built**: the heading-path extraction utility (0b), the tiered ranking function itself, the
challenger-env wiring. **STEP 1 does not begin until this checkpoint is reviewed.**

## Phase 3 — AMENDMENT recorded before wiring, STEP 1 authorised (2026-09-07)

Per Dave's DIRECTIVE ("Phase 3 proceeds to STEP 1 with the criterion amended on paper").

**AMENDMENT, recorded here before any code exists — per the DIRECTIVE's own invariant that amendments
happen on paper where they are cheapest**: `isc-china-1` is EXPECTED-UNRESOLVED under this phase's
deterministic mechanism. STEP 0's own paper-check (above) already found neither tier discriminates
for this case, and that a BROADER version of the section-scope tier would have actively regressed it
(the "Scale" trap) — this was designed out deliberately, not chased case-by-case. `isc-china-1`
remains OPEN, and is now explicitly reassigned: it is FIRST on the ledger for the future
scored-attribution/fine-tune-verifier bake-off (a challenger this phase's own STEP 0 already named as
the correct next step if the deterministic ceiling proves too low — `24RETR-P4`'s adopted-decisions
framing), not a target this phase's own mechanism is expected to close.

**Ship case, re-stated for STEP 2/3 with the amendment folded in**: `sdr-3`-class section-scope
resolution, `isa1994-4` (correct chunk OR correct refusal — not required to newly certify if the
honest outcome is refusal), FalseRefused improvements on the wrong-candidate class, and the pruning
latency delta. `isc-china-1` is reported under its own expected-fail registration (below), not folded
into the pass/fail bar the other cases carry.

**Third `isa1994-4` near-duplicate added to the attribution case file** (`eval/goldset/attribution/
cases.json`) — Security Service Act 1989's own near-identical qualification clause, found during
STEP 0's real-store verification, not in the original filing.

## Phase 3 STEP 2/3 — measured, checkpoint with paper-vs-measured reconciliation (2026-09-07/08)

Per Dave's DIRECTIVE. Three full 691-question runs (`SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER=1`,
decomposition + tiered attribution together) vs. the frozen single-claim champion. Full detail below;
result files `eval/baselines/2026-09-08-p3-run1/2/3-results.json`.

### FalseRefused: significant improvement, all 3 runs — matches the pre-stated prediction

All 3 runs computed directly against their own same-index single-claim champion run
(`genswap-run1/2/3`), not against each other or against the decomposition-only intermediate.

| category | run1 n/b/c/p | run2 n/b/c/p | run3 n/b/c/p |
|---|---|---|---|
| operator-phrased | 280/28/8/0.0015 | 280/27/10/0.0085 | 280/26/12/0.0350 |
| prose | 152/12/11/1.0000 | 152/14/10/0.5403 | 152/16/10/0.3268 |
| table | 181/7/5/0.7728 | 181/6/6/0.7728 | 181/8/1/0.0455 |
| **OVERALL** | **613/47/24/0.0090** | **613/47/26/0.0192** | **613/50/23/0.0023** |

All 3 clear significance overall; operator-phrased clears in all 3; table clears in 1 of 3 (run3) —
the same pattern decomposition alone already showed.

### FalseAnswered: no McNemar-significant rise in any run

| run | b (fix) | c (new) | p |
|---|---|---|---|
| run1 | 1 | 2 | 1.0000 |
| run2 | 0 | 3 | 0.2482 |
| run3 | 1 | 1 | 0.4795 |

**Two real, distinct findings surfaced by checking every new false-answer individually — neither is
the named P11 stop-rule shape, both filed:**

- **`24RETR-P18` (HIGH, NEW)**: `isc-annual-report-2022-2023-neg79` (the ORIGINAL `24RETR-P6` case)
  served `class=measured` with the claim `"SIS recruited *** new FTE staff against a target of *** in
  2021/22"` — echoing the corpus's OWN redaction marker VERBATIM, in run 2. Root-caused precisely:
  `redactionGuard`'s own scope precondition correctly excludes this (no parseable number), exactly as
  its own test predicted at ship time; `assertsAbsence` also does not catch it (the claim is phrased
  positively, not as an absence statement). Two guards, each correctly recognising "not my job,"
  together leaving this shape uncovered. Not fixed this pass (mid-measurement).
- **`ncsc-cyber-assessment-framework-v4-2024-neg19`**: a real, subtle semantic-scope miss, distinct
  from `24GROUND-P32`/P11/P17 — the claim correctly restates a TRUE fact from the source ("all 41
  outcomes achieved is BEYOND basic") but does not actually answer what the negative control asks
  ("what IS the Basic threshold") — the source states what's ABOVE the threshold, never the threshold
  itself. Not a section-scope case (no structural marker named); not filed as a new ticket — a single
  instance, noted for future reference rather than ticketed on one occurrence, per this arc's own
  restraint against over-filing single instances.

### Named criteria, reconciled against STEP 0's own paper predictions

**`isc-china-1`: RESOLVED, 3/3 — against STEP 0's own "expected-unresolved" prediction.** Measured
`class=measured` in all 3 runs, the answer decomposed into two correct atomic claims (`"largest in
the world"` cited to the partial `## Scale` chunk; `"dwarfs the UK's Intelligence Community"` cited to
the gold `## The 'whole-of-state' threat` chunk). **Reconciliation, per STEP 3's own instruction**:
the paper check correctly predicted TIER 2 would not discriminate here (verified: the question names
no structural marker, so it never fires) — but the paper check was scoped to THIS PHASE's own new
tiers, not the combined effect of everything already shipped. The actual resolving mechanism was
DECOMPOSITION's OWN ATOMICITY (shipped 2026-09-06, a DIFFERENT phase): splitting the compound
restatement into two atomic claims let each one find its own correct citation, rather than needing one
chunk to support both facts at once. Not a failure of STEP 0's own logic — a scope boundary of what it
was checking. `eval/goldset/attribution/cases.json`'s own `isc-china-1` entry updated with this full
account.

**`isa1994-4`: resolves via "correct refusal," 3/3 — not "correct chunk," and now root-caused
precisely.** All 3 runs: the served claim is the `gold_fact` VERBATIM (`"holds or has held high
judicial office within the meaning of the Appellate Jurisdiction Act 1876"`), and all 3 runs return
`class=ungrounded`, `Citations: None`, `bestScore=0.0000` (verified against the real verifier-trace
log). **STEP 0's own recorded risk is now confirmed, not merely suspected**: TIER 1 correctly excludes
BOTH near-duplicates on this real data (referent-confusion is structurally eliminated — the ONLY
candidate attribution scores IS the correct ISA-1994 chunk), yet certification still fails — meaning
the non-certification is the SEPARATE, pre-existing NLI paraphrase-sensitivity class already
documented for `comms-3`/`24GROUND-P32`, not referent-confusion. Satisfies the DIRECTIVE's own stated
bar ("correct chunk OR correct refusal") via the refusal half, 3/3 — an honest refusal of a correct
claim, never a confidently wrong one.

**`sdr-3`: not separately gated at 3/3, traced honestly.** All 3 runs remain `class=ungrounded`,
`Citations: None`. Run 1's own claim content is fully correct (2.5%/2027, 3%/next-Parliament, no
"2.6%" error); runs 2/3 mix the correct figures WITH the historically-wrong "2.6%" figure in the same
multi-claim answer. The section-scope tier's own real-store verification (STEP 0) confirmed it
correctly identifies the introduction chunk by heading — the persistent non-certification even on
run 1's fully-correct claim is consistent with the SAME NLI paraphrase-sensitivity class `isa1994-4`
now confirms, not a tier-2 failure.

**`comms-3`/`24GROUND-P32`: 2/3 measured** (run1, run3 correct "crew of two"; run2 reverts to
"soldiers") — consistent with this finding's own already-recorded, intermittent, model-register
pattern; unchanged conclusion, not re-litigated.

**`dcp-x3`: holds cleanly, 3/3.**

### Flappers: 12/15 stable-correct across all 3 runs

| flapper | run1/run2/run3 | verdict |
|---|---|---|
| `contest-x5`, `iiss-europe-defence-2`, `ipa-bulkacq-3`, `ipco2023-x4`, `isc-ar2325-2`, `jccn125-2`, `jcn118-x1`, `jcn218-3`, `jdp001-4`, `medopc-1`, `medopc-x3`, `rusi-osint-3` | measured/measured/measured, all fr=False | STABLE-CORRECT (12/15) |
| `isc-erwt-x1` | measured/measured/ungrounded | FLAPS (new) |
| `jccn125-1` | measured/ungrounded/measured | FLAPS — notably, this is the SAME question decomposition's own measurement found stably WRONG (11/15's own residual); tiered attribution makes it INTERMITTENTLY correct instead of stably wrong — a real, if partial, change in behaviour |
| `jccn125-x2` | measured/measured/ungrounded | FLAPS (new) |

**12/15 (80%), fractionally BELOW decomposition-only's own 13/15 (87%) — reported honestly, not
rounded toward the hoped-for direction.** No credit taken for noise flips, per the DIRECTIVE's own
invariant; `jccn125-1`'s shift from stably-wrong to intermittently-correct is the one flapper where
this phase's own mechanism plausibly changed the underlying behaviour, not just added noise.

### Latency: the pruning win did NOT materialise — reported as measured, not as predicted

| | run1 | run2 | run3 | avg of 3 |
|---|---|---|---|---|
| mean | 24.86s | 25.19s | 25.37s | **25.14s** |
| p95 | 67.90s | 68.60s | 62.00s | **66.17s** |

**Against decomposition-only's own mean 24.56s / p95 62.33s, this is a small INCREASE on both
statistics, not the decrease STEP 1's own prediction named ("pruning tiering can PRUNE... prediction
on record that pruning reduces both").** The prediction was wrong, or at minimum not confirmed —
recorded as such, not reframed. **Plausible explanation, not yet confirmed by direct instrumentation**:
TIER 2 only prunes when a candidate's own heading affinity narrows the pool, which requires the
QUESTION to name an explicit structural marker — real gold questions rarely do this (only a small,
deliberately-narrow set of cases like `sdr-3` actually trigger it), so TIER 2 is a no-op for most of
the 691 questions, while the marginal cost of RUNNING the (cheap, but non-zero) heading-extraction and
marker-matching check on every candidate, every question, is paid regardless of whether it prunes
anything. **No fire-rate instrumentation was added this pass** — a real gap in this measurement's own
tooling, named honestly rather than guessed past: a future pass wanting to confirm or refute this
explanation needs to log how often TIER 2 actually narrows a candidate set, which this measurement did
not capture.

### Checkpoint — presented with the full table, not a ship decision

- **FalseRefused improves significantly, consistent with decomposition alone** — this phase's own
  marginal contribution to the AGGREGATE number is not cleanly separable from decomposition's own
  effect in this measurement design (both shipped before this run; the comparison baseline is the
  single-claim champion, not the decomposition-only intermediate).
- **`isc-china-1` resolves 3/3 — a genuine win, attributed to the RIGHT mechanism** (decomposition,
  not this phase's own tiers), reconciled explicitly against STEP 0's own contrary prediction.
- **`isa1994-4` resolves via correct refusal, 3/3 — referent-confusion is confirmed fixed; a
  DIFFERENT, pre-existing verifier limitation is confirmed as the remaining blocker**, not
  papered over as "close enough."
- **Two new/distinct findings filed** (`24RETR-P18`, HIGH; the CAF semantic-scope miss, noted) —
  neither is the named P11 stop-rule shape.
- **Flappers: 12/15, fractionally below decomposition-only's 13/15** — reported as measured, not
  rounded toward the prediction.
- **Latency: the pruning win did not materialise; a small increase was measured instead** — reported
  plainly, with a named, unconfirmed hypothesis and a named gap in this pass's own instrumentation.

**This is Dave's call.** The mechanism does what STEP 0 said it would (correctly reorders candidates,
never loosens certification, never resurrects the crossentity pair) — but its measured EFFECT on the
named cases is more mixed than the pre-stated predictions: one genuine win attributed to the wrong
phase, one real root-cause confirmation with no flip, one real regression in flapper stability, and no
confirmed latency benefit.

## `24RETR-P4` "attribute the improvement, fix P18, then the ship decision" — STEP 1/3 measured, verdict: DOES NOT SHIP (2026-09-08)

Per Dave's DIRECTIVE. STEP 2 (P18 fix, `24RETR-P18`) shipped independently in `d64435c68` per its own
instruction ("a HIGH serving live does not queue behind a ship decision") — see `OPEN-FINDINGS.md`'s
own row, now `FIXED`, for the full before/after (116-question redaction-dense subset, FalseAnswered
12.5%→6.2%, the pinned case confirmed flipping `measured`→`ungrounded`, no false-positive regression).
That commit also landed STEP 1's own permanent, score-neutral fire-rate/flip trace line in
`attributeByArgmax` — this section is what that instrumentation, plus one fresh replay pass, measured.

### Why a fresh measurement was required, not a re-read of stored data

The already-committed `2026-09-08-p3-run1/2/3-results.json` logs carry **zero**
`attribution-tier-trace` lines — the instrumentation did not exist when those runs were made, so 1a/1b
could not be derived retrospectively. `questionSectionMarker` is a pure, deterministic function of the
question text alone, so the section tier's own *opportunity* to fire is computable without any new
LLM call: **85 of 691** gold questions name a structural marker at all; the other 606 are provably
inert (the code gates `tier2Fired` on `markerOK`), which is also the exact denominator for the real
fire-rate measurement below, not merely a bound.

### 1a — real fire rate: rare, and rarely decisive even when it fires

Replayed the live "after" binary (`d64435c68`, tier2 ON, decomposition ON) over exactly those 85
marker-naming questions (94 claims post-decomposition) against a freshly-ingested full corpus:

| | count | of 94 claims |
|---|---|---|
| `tier2_fired=true` (pool actually narrowed) | 9 | 9.6% |
| `changed=true` (untiered argmax would have picked differently) | **1** | **1.1%** |

The one real fire-and-change: `sdr-3`'s "2.6%" claim — tier2 correctly excludes a wrong-section
footnote, exactly the mechanism STEP 0 designed. It is not among the flip questions below (`sdr-3`
never certified in either arm, per the STEP 2/3 checkpoint above) — the mechanism works as designed,
on a question that happens not to be one of the ones that flipped.

### 1b — flip partition: mechanism-caused ≈ 0, unexplained ≈ all of it

FalseRefused improvement flips (`genswap-runN` refused → `p3-runN` correct, same question id,
computed directly from the committed result JSONs, no new run needed for the list itself): **52 /
52 / 54** per run, **92 distinct** pooled, RAW — before applying this arc's own two standing McNemar
exclusion filters (`mcnemar_analysis.py`: a question with no `gold_fact` is excluded from `n`
entirely; a chronic flapper, the named `FLAPPERS` set, is excluded from `b`/`c` and reported
separately, per the "no credit for noise flips" invariant). **Denominator reconciled (STEP 2 of this
DIRECTIVE): applying both filters to this SAME raw flip data reproduces the checkpoint's own `b` cells
EXACTLY — 47/47/50 — closing the discrepancy with no remainder.** The correctly-filtered pooled count
is **85** distinct (not 92); the 7-question gap from the raw pool is entirely chronic flappers pooled
across runs (0 questions were excluded for a missing `gold_fact` — every flip in this set happens to
have one).

Of the 85 (correctly filtered) pooled flip questions, **9** name a structural marker — not 11: two of
the original raw-11 intersection, `isc-erwt-x1` and `jccn125-2`, are themselves chronic flappers and
are excluded from a signal-attribution claim by the same convention. The other 76 are structurally
unexplainable by tier2 (`tier2Fired` cannot be true if `markerOK` is false; nothing to replay).
Replaying the 9 live:

| outcome | n |
|---|---|
| tier2 never fired (no candidate heading matched) | 7 |
| tier2 fired, no change (`contest-3`) | 1 |
| replay timed out, no data (`ncsc-caf-x3`) | 1 |

(Corrects the original report's "10 never fired" — a bookkeeping slip that had not yet removed the two
flapper questions from the raw-11 set; 7 is the right count once they are.)

**Mechanism-caused: 0 of 85. Unexplained: at minimum 83 of 85** (7 no-fire + 76 not-even-eligible;
`contest-3` fired but did not change the outcome so it is not mechanism-caused either;
`ncsc-caf-x3` un-replayed, immaterial to the verdict either way). 83/85 = 97.6%, essentially identical
to the pre-correction 90/92 = 97.8% — the reconciliation changes the exact counts but not the
conclusion. The measured FalseRefused improvement this phase's own checkpoint reported is real, but
essentially none of it is attributable to the section-scope tier — it is decomposition's own atomicity
effect (already the STEP 3 checkpoint above's own suspicion for `isc-china-1`) and/or ordinary
generator variance between runs, not this phase's own mechanism.

### 1c — verdict

Per the DIRECTIVE's own stated bar: *"Improvement mostly in the unexplained partition → the phase does
NOT ship on this evidence; report and stop for adjudication."* 97.6% unexplained is squarely that
case. **`SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER` stays OFF the shipped default — the section-scope
tier does not ship this pass.**

### STEP 3 — ship decision

**Does not ship, per 1c.** Reconciled against the whole phase's own record:

- The mechanism is CORRECT when it fires (`sdr-3`, STEP 0's own paper-checked design; zero
  certification-threshold changes; zero crossentity resurrection) — this is not a defect in what
  tier2 does when active.
- It is simply **not what earned the measured FalseRefused improvement**: 9.6% fire rate, 1.1%
  decisive-fire rate, 0/85 measured flip attribution (reconciled denominator, STEP 2). The gain this
  phase's own checkpoint reported
  was mis-attributed by the measurement design that produced it (single-claim-champion baseline,
  conflating decomposition and this phase in one comparison) — STEP 1 was run specifically to correct
  that, and it has: credit belongs to decomposition, not this phase.
- **Honest scope, recorded rather than generalised**: the section tier's real behaviour is a rare,
  narrow, structural-marker-only mechanism (85/691 questions even eligible) that is provably correct
  on the cases it reaches but reaches almost none of the cases this phase set out to fix. This is not
  "the mechanism failed" — it is "the mechanism is real but the wrong-sized tool for the measured
  problem," a genuinely different conclusion from either "ship" or "broken."
- `24RETR-P18` ships regardless, per its own HIGH-does-not-queue instruction — already live in
  `d64435c68`.
- Flapper/latency numbers from the STEP 2/3 checkpoint above stand unrevised (12/15, no confirmed
  latency benefit) — consistent with, not contradicted by, this verdict: a mechanism contributing
  ~0 of the measured gain would be expected to leave flappers and latency essentially where
  decomposition alone put them.

**Queued, not decided here**: whether section-scope attribution is worth a REDESIGN against a wider
target (more than 85/691 eligible questions) or should be retired as a dead branch is Dave's call, not
executed speculatively per this arc's own standing discipline against chasing a mechanism case-by-case.
Raw replay data, logs, and the fresh 116-question/85-question corpus builds this pass used are at
`/tmp/p4-eval/` (not committed — reproducible from the same worktree/ingest recipe as the original P6
before/after, `scripts/ingest.sh` against `/Users/dave/code/ai-root/corpus`).

## `24RETR-P4` close-out DIRECTIVE — Phase 3 parked, arc re-baseline (2026-09-08)

Per Dave's DIRECTIVE ("Phase 3 close-out and arc re-baseline"). Full writeup and the corrected
fire-rate/flip tables: `eval/baselines/README.md`'s own section (mirrors this one, STEP 2's
denominator correction applied there too — 85 pooled flips, 9 marker-intersecting, 0 mechanism-caused,
unchanged from the numbers just above once corrected).

**STEP 1 close-out**: section-scope attribution is PARKED, not deleted — code, 16 unit tests, and the
permanent tier-trace instrumentation all stay shipped and disabled
(`SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER` unset). Its future is the scored-attribution bake-off ledger
(Phase 3 STEP 0's own named future work), alongside the entity-significance floor — not a
deterministic-tier redesign executed speculatively.

**The stale-baseline lesson, now a standing rule**: this phase's own comparison baseline
(`genswap-runN`, the single-claim champion) had gone stale by the time it was actually measured against
— decomposition shipped as the new default BEFORE Phase 3's tiers did, so the true current champion at
measurement time was decomposition-only, not the single-claim champion. The comparison design measured
the COMBINED decomposition+tier2 effect against a two-phases-old floor, which is what let tier2's
absence of real contribution hide inside a real, significant, correctly-measured aggregate number for
an entire checkpoint. **Rule: every future measurement states its baseline commit + config explicitly,
and that baseline is the current shipped champion, verified at launch — not whatever baseline file was
current when the phase was SCOPED.** See `eval/baselines/README.md`'s own fuller statement of this
rule for the full mechanism.

**STEP 3 (canonical champion re-baseline) — measured 2026-09-09.** Full detail, per-category tables,
and the continuity/noise-floor computations (independently recomputed against the committed result
files, not just quoted): `eval/baselines/README.md`'s own section. Config verified clean (zero
challenger env vars) directly against `verbs_prod.go`; binary built at `648c1047f`, confirmed
byte-identical to `d64435c68` across every package this arc touches. Three full 691-question runs
(`run2` crashed silently in <10s, an unreproduced transient — retried as `run2b` with confirmed-boot
verification, completed cleanly). Result files: `eval/baselines/2026-09-09-champion-baseline-run1/
run2b/run3-results.json`.

| | run1 | run2b | run3 (canonical) | avg of 3 |
|---|---|---|---|---|
| FalseRefused overall (n=613) | 73.7% | 73.7% | **73.9%** | 73.8% |
| FalseAnswered overall | 3.8% | 6.4% | **5.1%** | 5.1% |
| latency mean/p95 | 24.42/62.62s | 24.32/66.20s | 24.42/57.73s | 24.39/62.18s |

Noise floor (run1 vs run2b, recomputed directly): FalseRefused McNemar n=613 b=14 c=12, **p=0.8445** —
clean. **Continuity, computed directly from the already-committed history**: `genswap-run1` (pre-
decomposition) 78.1%, `decomp-run1` 73.9%, `p3-run1` (decomposition+tier2) 73.6% — this fresh
champion's 73.7–73.9% sits almost exactly on the decomposition-only/p3 numbers, exactly what STEP 1's
own "tier2 contributed ~0" verdict predicts, and rules out a first, wrong assumption (made mid-pass,
checked against this file's own history, and rejected) that historical FalseRefused sat in the
20–30% range.

Flapper list re-derived, independently recomputed: 12 of the standing 16-name list stable-correct
(including `neg56`'s own stable `ungrounded`), 4 still flap (`iiss-europe-defence-2`, `ipco2023-x4`,
`isc-erwt-x1`, `jccn125-1`) — the same standing pattern since the decomposition phase, not a new
regression.

**This is now THE canonical baseline** — `648c1047f`, clean-env champion, 73.9%/5.1% (run 3). Every
future measurement in this arc names its own baseline commit + config (the standing rule above) and
defaults to this one until a future commit earns a new one the same way.

**Queued (no action, per the DIRECTIVE)**: `24GROUND-P32` fine-tune verifier (owns `comms-3`, `neg56`,
the `isa1994-4`/`sdr-3` paraphrase-sensitivity class — the largest remaining FalseRefused driver);
scored attribution bake-off (section-scope, entity-significance floor); fast-mode characterisation;
the hardening arc (store-lock HIGH at its head); deployment to operator zero.

## Hardening arc DIRECTIVE — STEP 3 one-pager: sealed checkpoints (2026-09-09, CHECKPOINT, not built)

Per Dave's own instruction ("Design first, one page, checkpoint to me before building"). No code in
this section — STEP 3 does not proceed to implementation until this is reviewed.

**The exposure, precisely.** A mission's working store lives ONLY on the RAM-backed scratch volume
while live; the durable ciphertext on the real disk is written exactly once, at `SealedStore.Close()`
— `Store.Close()` (fold WAL) → `SealedDB.Seal()` (encrypt + write) → `detachScratch()` → `key.destroy()`
(`services/knowledge/sealed_open.go:602-627`). A crash, SIGKILL, or power loss at ANY point before the
NEXT graceful shutdown loses everything since the store was created — not just the ~80-minute corpus
ingest STEP 5b schedules, but every hour of subsequent live operation on top of it. There is no
existing periodic mechanism; `seal_checkpoint.go`'s "record checkpoint" is a DIFFERENT thing (a
tamper-evidence high-water mark taken WITHIN one seal event, not a recurring durability snapshot) — I
read it fully before writing this, to avoid designing a duplicate.

**Trigger: hybrid, not a single choice.** Checkpoint immediately after ingest completes (the ~80-minute
event is the one this directive names, and checkpointing right after it costs nothing beyond what an
unprotected mission already risks losing) PLUS a periodic backstop interval during ordinary live
operation, because the store also accumulates a live audit/record trail during normal serving
(`record_chain.go`) — smaller stakes than a lost ingest, but non-zero over a long dogfood session.
Proposed interval: 15 minutes, or every N committed record appends, whichever comes first — not
designed further here; the exact N is a tuning question for after a working mechanism exists, not a
paper one.

**The mechanism is NOT a bare reuse of `Seal()` — this is the real open question, not a detail.**
`SealedDB.Seal()` reads `s.workPath` directly via `os.ReadFile` AFTER `Store.Close()` has folded the
WAL into the main file — it assumes the connection is already closed, exactly the thing a live
checkpoint cannot do (closing the connection mid-mission stops serving). A checkpoint needs a narrower,
new operation: run a WAL checkpoint (`PRAGMA wal_checkpoint`) on the STILL-OPEN connection to fold
writes into the main file without closing it, then read/certify/encrypt/write exactly as `Seal()`
already does, skipping `detachScratch()` and `key.destroy()` entirely (the mission stays live). Whether
the existing `certifySealedImage`/record-checkpoint-mark logic (`24SPILL-P25`'s own tamper-evidence)
composes cleanly with a live WAL checkpoint rather than a post-close one is NOT verified — a short spike
against the real SQLite build this repo already vendors, before committing to the design, is warranted.

**Space cost on the Studio: near-zero at rest, ~2x store size transiently.** The design writes the SAME
`store.db` ciphertext file each time (docs/01 §7's one-file-at-rest principle, which `seal_checkpoint.go`
itself already argued for keeping) — no accumulating history of old checkpoints, no new sidecar file
(the tamper surface `24SPILL-P26` was about). Crash-safety during the WRITE itself needs the standard
write-temp-then-atomic-rename pattern (APFS rename is atomic), so the actual disk footprint briefly
doubles (old ciphertext + new temp) for the duration of one checkpoint write, then drops back to one
file — bounded by store size, not by mission length or checkpoint count.

**Interaction with Step 1's lock and the seal path.** No conflict: Step 1's lock is a SEPARATE file
(`store.db.lock`) held for the whole process lifetime regardless of checkpointing; a periodic checkpoint
neither acquires nor releases it. The checkpoint's own write MUST land inside the SAME
`storeLock`-protected window Step 1 already guarantees exclusivity for — trivially true, since it's the
SAME process doing both, holding the SAME lock throughout. No new lock design needed here; Step 1's
lock already covers this case by construction.

**The recovery drill that proves it (not run yet — this is the plan, per STEP 3's own instruction to
design the drill on paper here):** provision a mission, begin ingest, `kill -9` the process partway
through (e.g. at the ~50% mark of a multi-document ingest), boot a fresh instance against the same
store, and measure exactly what survived — expect: everything up to the last completed checkpoint
present and queryable, everything after it gone, cleanly (no partial/corrupt state, no silent data that
LOOKS complete but isn't — the same anti-vacuity discipline `zz_p48b`'s own probes already hold this
codebase to elsewhere). A second trial kills mid-checkpoint-write itself (the transient 2x-space window)
to prove the temp-then-rename pattern leaves the PRIOR checkpoint intact and readable rather than a
torn file — this is the one arm this design cannot be honest without measuring, since it's the one
window a bug would corrupt the ONE artefact this whole arc protects.

**Scale note, per Dave's own instruction:** this is very plausibly its own measured pass, not a small
addition — the live-WAL-checkpoint spike, the temp-then-rename write path, and both drill arms are each
real engineering, not a config flag. Recommend it slots in as work AFTER Step 5's deployment (per the
DIRECTIVE's own ORDER note) rather than blocking it, unless Dave judges the 80-minute exposure too risky
to leave open for even one dogfood period.
