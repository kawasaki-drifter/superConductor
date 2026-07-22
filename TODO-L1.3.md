# TODO-L1.3 — LIVE serving: the Ollama engine provider (`services/inference`)

Gate: `gates/L1.3/` (`//go:build livegate`). Black-box: boots `just run` with `SC_LOADOUT=<path>` +
`SC_LIVE=1`, hits `/v1/status` + `/v1/ask`. Contract: `NewOllamaProvider(endpoint) (agent.ModelProvider, error)`.

**This box HAS Ollama running with `olmo3-instruct:7b`, `llama-guard3:1b`, `nomic-embed-text`** — so the
livegate is *executable here*, not just compile-checkable. Model-layer blob for olmo3-instruct:7b =
`sha256-f3aff5cb9fa3cabd9d6a221aa3de75a8cedd9e8230ae696d03a20fe815b08717`; `shasum` of the file == the
manifest digest (content-addressed) → the §2.3 binding recomputes correctly.

## Plan (prioritised)

1. **`services/inference` package** — the production `agent.ModelProvider`.
   - `ollama_store.go`: `OllamaStore` resolving an Ollama tag → its **model-layer blob** on disk
     (`~/.ollama/models`), for the router's injected `open`/`available` seams. Parse manifest
     (`manifests/registry.ollama.ai/<ns>/<name>/<tag>`), find the layer whose mediaType is
     `application/vnd.ollama.image.model`, open `blobs/sha256-<hex>`. `Available` = manifest exists.
   - `loadout.go`: JSON loadout schema + `LoadManifest(path) (router.Manifest, error)`. Maps JSON
     `ollama_tag` → `router.Entry.Name` (the thing `open()` resolves AND what `producer.model` shows —
     must contain "olmo3" per G1.3a). JSON `name` ("reason-model") is the nickname the gate's
     `pointLoadoutAtTag` rewrites; `engine` is descriptive (G1.3d: never a security branch).
   - `ollama.go`: `NewOllamaProvider(endpoint)`; `For(sess)` → `ollamaModel{tag: sess.Model.Name}`;
     `Turn` POSTs `<endpoint>/chat/completions` (OpenAI-compat) with a JSON-schema `response_format`
     forcing `{claims:[{text,citations,class}]}`, returns `Step{Final: <json>}`.

2. **`cmd/scd/verbs_prod.go`** — rewrite `wireVerbs()`: if `SC_LOADOUT` set, load loadout → router
   (Ollama open/available) + `NewOllamaProvider` + corpus snapshot from `s.store` → real verbEngine.
   Else nil → honest 501 (unchanged production default). Endpoint default `http://127.0.0.1:11434/v1`,
   override `SC_OLLAMA_ENDPOINT`.

3. **`verbs.go`** — split `generate` into `bind` (Serve+provider.For, BEFORE the SSE stream) and `run`
   (loop+parse). A router **refusal** (artefact mismatch, §2.3) is a non-200 (503), never a 200-SSE — so
   G1.3b sees `code != 200`. Fixture happy-path unchanged → `gates/verbs-substance` stays green.

4. **`scripts/provision-loadout.sh`** — operator step the gate prints if the fixture is absent:
   `provision-loadout.sh <ollama_tag> <name> <tier> <engine>` → loadout JSON on stdout, digest = real
   model-layer blob sha (from `~/.ollama/models`, never synthesised).

5. Generate `gates/L1.3/fixtures/loadout.json` (operator step, on this box).

6. Run the livegate: `go test -tags livegate ./gates/L1.3/`. Confirm `go build ./...`,
   `go test -tags gate ./gates/verbs-substance/` still green.

## STATUS: BUILT + LIVEGATE GREEN + RUNNER FIXED, MECHANICAL LIVE PASS GREEN (2026-07-22)
`go test -tags livegate ./gates/L1.3/` → G1.3a/b/c all PASS against real olmo3-instruct:7b. verbs-substance
still green, `go build ./...` + `-tags gate` both compile, inference unit tests bite.

**Runner hand-back RESOLVED** (REVIEW-L1.3-runner-livegate.md). `scripts/mutants.sh` (commit 9ba8369):
- classifies each mutant's gate via `go test -list` under `-tags gate` vs `gate livegate`; runs it under
  exactly the tags it compiles under. Closes the wrong-build-tag hole (livegate gate ran under -tags gate →
  0 tests → false VACUOUS).
- zero-tests-matched under any tag set ⇒ return 4 "GATE DID NOT EXECUTE", fails the pass loudly; never
  green/vacuous. Also asserted at run time via `=== RUN` count (backstop).
- `--apply-all` = CI pass (defers livegate mutants VISIBLY, exit 0, "MUTANT PASS (CI) … N DEFERRED").
  `--apply-live` = box pass (runs everything).
- MECHANICAL RESULTS on this box:
  - `--apply-all gates/L1.3` → g13d RED, g13b/g13c DEFERRED, "MUTANT PASS (CI)".
  - `--apply-live gates/L1.3` → **g13b, g13c, g13d ALL RED**, "MUTANT PASS", tree clean, router.go:280 restored.
  - calibration: a `.gate` with a no-match pattern → exit 4, FAILS loudly (never green). ✅ acceptance case.
  - backward-compat: `--apply-all gates/L5` (all gate-tagged) → 5/5 RED, unchanged.
- GOTCHA (recorded in-script): a mutant pass restores EVERY dirty non-gates file to HEAD — my own uncommitted
  edit to mutants.sh got reverted by the first g13d run. Commit before running a pass. (Cost one re-do.)
L1.3 is now certifiable by the reviewer's mechanical pass; formal acceptance is the reviewer's call.

## HOLES
- **G1.3d has no test in `gates/L1.3/g13_live_serving_test.go`** — the file implements only G1.3a/b/c; the
  CONTRACT lists G1.3d (engine recorded, not switched; grep no `if Engine ==` in a security path). Built to
  honor it regardless (no Engine security branch exists), but the gate does not observe it. Reviewer's call.
- **`engine` is recorded in the loadout but read by nothing at runtime.** The contract says engine is "read
  by the provider"; in practice Ollama selects the runtime (gguf/mlx) from the model blob's own format, so
  the provider has nothing to switch on — which is exactly why G1.3d holds (descriptive, not a control). The
  field is carried for provenance/measurement; acting on it would be inventing a control the docs forbid.
- **Entry.Name = the ollama_tag, not the loadout nickname.** producer.model must carry the served identity
  (G1.3a wants "olmo3"), and open() resolves a tag — so the nickname ("reason-model") is dropped at load and
  /v1/roster shows "olmo3-instruct:7b". Honest (the served identity) but the nickname is gate-only metadata.
- **corpus is a boot snapshot** (`s.store.Retrieve` once in wireVerbs), not a live view — post-boot Phase-4
  provisioning needs a restart to be retrievable. Fine for the gate (provision precedes run); a real limit.
- **provision-loadout.sh hardcodes origin=AI2/license=Apache-2.0.** Correct for the olmo3 reason anchor;
  wrong for an arbitrary model. Those fields belong in a provisioning catalog, not the script. L1.3 doesn't
  gate them, so parked.
- **The LIVE Ollama provider now compiles into the shippable `just build` binary** (it is the production
  engine, docs/08 §2 — NOT the fixture). It only produces answers when SC_LOADOUT points at a real signed
  loadout; unprovisioned it stays nil → honest 501. The NATSEC invariant (docs/08 §3) is about FABRICATION
  paths (the scripted model), which remain `//go:build gate` and out of this binary. Called out for review.
