# REPORT — L1.3 · LIVE serving: the Ollama engine provider (`services/inference`)

**Built the production `agent.ModelProvider` and its wiring, and RAN the livegate green on this box.** The
box has Ollama serving `olmo3-instruct:7b`, `llama-guard3:1b`, `nomic-embed-text` — so L1.3 was not merely
compiled-to; it was *executed* (docs/03 §4: CI green necessary, this is the sufficient live run).

## What I built

- **`services/inference/ollama_store.go`** — `OllamaStore`, the on-disk resolver supplying the router's
  injected `open`/`available` seams. It maps an Ollama tag to its **model-layer blob**
  (`~/.ollama/models/manifests/<reg>/<ns>/<name>/<tag>` → the layer whose mediaType is
  `application/vnd.ollama.image.model` → `blobs/sha256-<hex>`). `Open` resolves through the manifest EVERY
  call, so a mid-run `ollama cp` that repoints the tag is observed. Fails closed on any resolution error.
- **`services/inference/loadout.go`** — the signed-loadout JSON schema + `LoadManifest`. Maps loadout
  `ollama_tag` → `router.Entry.Name` (the string `open()` resolves and `producer.model` records — the served
  identity, never a nickname that could point elsewhere). `engine` is carried descriptively; NOT added to
  `router.Entry` (would reopen frozen L1.1). Refuses an empty loadout / blank tag.
- **`services/inference/ollama.go`** — `NewOllamaProvider(endpoint)` + `For(session) → agent.Model`. `Turn`
  POSTs the transcript to Ollama's OpenAI-compatible `/v1/chat/completions` with a `json_schema`
  `response_format` forcing the builder's `{claims:[{text,citations,class}]}` shape (verified olmo3 honors
  it), and returns `Step{Final}`. It NEVER re-verifies the blob (router.Serve already did, §2.3).
- **`cmd/scd/verbs_prod.go`** — rewrote the production `wireVerbs()`: `SC_LOADOUT` set → load loadout →
  Ollama-backed router + `NewOllamaProvider` + corpus snapshot from the store → real `verbEngine`; unset →
  nil → honest 501 (unchanged). Endpoint default `http://127.0.0.1:11434/v1`, override `SC_OLLAMA_ENDPOINT`.
- **`cmd/scd/verbs.go`** — split `generate` into `bind` (Serve + provider.For, run **before** the SSE stream)
  and `run` (loop + parse, after). A router **refusal** (the §2.3 artefact mismatch) is now a non-200 (503),
  not a 200-SSE with an error event — which is what G1.3b observes. The fixture happy-path is unchanged, so
  `gates/verbs-substance` stays green. Provenance now stamps from the verified `Entry` (`entry.Name/.Tier`).
- **`scripts/provision-loadout.sh`** — the operator step (the exact command the gate prints if its fixture is
  absent): reads `~/.ollama/models`, resolves the tag's model-layer blob, records its sha256 as
  `Entry.Digest`. Never synthesises a digest.
- **`gates/L1.3/fixtures/loadout.json`** — generated ON THIS BOX by that script. digest
  `f3aff5cb…b08717` == the real `shasum` of olmo3-instruct:7b's model-layer blob. Committed per the CONTRACT
  ("a committed `fixtures/loadout.json` the operator generates once"). Content-addressed, so portable to any
  box that pulled the same tag; regenerable via the script otherwise. *(Committed under `gates/L1.3/` because
  the contract designates it operator-provisioned data the gate consumes — I did not touch the gate's `.go`.)*

## Gates' state / exact commands

```
go test -tags livegate -count=1 -p 1 -v ./gates/L1.3/     # G1.3a PASS · G1.3b PASS · G1.3c PASS (7.9s)
go test -tags gate     -count=1 -p 1    ./gates/verbs-substance/   # ok (fixture path unbroken by verbs.go split)
go build ./...                                            # OK (production, LIVE provider compiled in)
go build -tags gate ./cmd/scd                             # OK (fixture provider path still compiles)
go test -count=1 ./services/inference/                    # ok (resolver/loadout/swap checks bite)
go test -p 1 -count=1 ./...                               # ok
```

- **G1.3a** — `/v1/ask` returned a real answer from olmo3: `kind:"answer"`, class in the closed set,
  `producer.model` carries "olmo3", no measured claim uncited.
- **G1.3b** — `ollama cp llama-guard3:1b` onto the reason tag (attested digest unchanged) → Serve REFUSED →
  non-200. The `ollama cp` swap fails closed against REAL Ollama storage, not a fixture blob.
- **G1.3c** — the genuine, unswapped model SERVES (200) — G1.3b's both-half, so it is not vacuous.
- Box left clean (probe tag removed by the gate's cleanup; verified `ollama list` shows 0 `sc-live-reason`).

## HOLES (highest-value output)

1. **G1.3d is in the CONTRACT but not in `g13_live_serving_test.go`** (only a/b/c are implemented). I built
   to honor it — there is no `if Engine ==` security branch and the provider does not override the engine —
   but the gate does not observe it. If the reviewer wants G1.3d enforced, it needs a test + a red mutant.
2. **`engine` is recorded, read by nothing at runtime.** Ollama picks gguf/mlx from the model blob itself, so
   the provider has nothing to switch on — which is *why* G1.3d holds (descriptive, not a control). The
   contract's "read by the provider" over-specifies; acting on engine would invent a control docs/08 forbids.
3. **Entry.Name = the ollama_tag, dropping the loadout nickname.** Forced by G1.3a (producer.model must carry
   "olmo3") and by `open()` needing a tag. `/v1/roster` now shows the served identity, not "reason-model".
   If a stable roster nickname is wanted, the envelope's `producer.model` and the roster `name` must diverge —
   a docs/07 §3 decision I did not make unilaterally.
4. **corpus is a boot snapshot** (`s.store.Retrieve` at wire time), not a live view — post-boot provisioning
   needs a restart. Acceptable for the gate; a real appliance limit worth a docs note.
5. **The LIVE provider compiles into `just build`.** It is the production engine (docs/08 §2), not a
   fabrication path (that stays `//go:build gate`); it produces answers only against a real provisioned
   `SC_LOADOUT`, else nil → 501. Flagging explicitly since it changes what the shippable binary contains.

## On `gates/`/`CONTRACT.md` I think may be wrong

- The CONTRACT and the prior handoff (`REVIEW-L1.3-preregister-handoff.md`) both state the livegate "will not
  compile until `services/inference` exists — that compile failure IS the gate's red." **That is not so:**
  `g13_live_serving_test.go` and `helpers_test.go` import only stdlib and drive the daemon black-box over
  `just run` + HTTP. They compiled and RAN red purely from the missing `SC_LOADOUT` wiring / honest 501, not
  from a missing symbol. Minor, but the "compile is the signature check" claim doesn't hold for this
  black-box livegate — its red was behavioral, not a build failure. (Not a defect in the gate; a note.)

Then stopped. The reviewer's live mutant pass on the box is what makes this green sufficient.
