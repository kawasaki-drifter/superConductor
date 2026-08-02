# TODO — `24LOADOUT-P5` / `-P6` / `-P7` · `gates/artefact-attestation`

*Builder round b60. Gated by REVIEW r57 (`60dda4f1`). `gates/artefact-attestation` is RED at HEAD with
three gates and a contract; `docs/00` §3 and `docs/01` §2.3 own the sentences it serves.*

---

## 0. THE SHAPE, MEASURED AT HEAD

```
$ go test -tags gate -count=1 ./gates/artefact-attestation/      FAIL 2.867s
G-AA-a  RED   ARM CHANGED serves ask #2 from ARTEFACT-B
G-AA-b  RED   LAUNDERED serves 200, tokens from B, "tier":"T1"
G-AA-c  RED   two artefacts under one tag ⇒ byte-identical producer, on the answer AND the record
```

⭐ **A BINDING HAS TWO ENDS, AND THEY CAN BE VERIFIED TO DIFFERENT DEPTHS AND ON DIFFERENT CLOCKS.**
`24LOADOUT-P4`'s fix put BOTH ends inside ONE seam — `router.NewVerifying`'s — and that seam is cached by
`router.verifyOnce` for the process lifetime because the LOCAL end costs ~9 s. So the cheap end (a ~1 ms
`GET /api/tags`) inherited the expensive end's clock (P6), it is a self-report at whatever depth the peer
chooses (P5), and nothing about either end reaches the record (P7).

---

## 1. THE PLAN — three items, in dependency order

### ITEM 1 (P6, the CLOCK) — SEPARATE THE TWO CLOCKS AT THE ROUTER · unblocks G-AA-a

**Do NOT drop `router.verifyOnce`** (r57 §9; `gates/loadverify` LV-3/LV-4 own it and it is the 9 s hash).
The two lifetimes are separable, so separate them:

- `services/inference/artefact_binding.go`: `BindStoreToEngine` returns an `*ArtefactBinding` with TWO
  methods instead of one closure —
  - `VerifyOnDisk(name, pinnedDigest)` = §2.3 step (2) ONLY (`store.VerifyArtefact`), the ~9 s half. Wired
    to the router's EXISTING cached `verify` seam. Unchanged behaviour, unchanged cost.
  - `EstablishAtEngine(name, pinnedDigest)` = `heldByEngine` + the digest equality. The ~1 ms half.
- `services/router/router.go`: a SECOND seam, `establish`, called by `Serve` on EVERY call, AFTER
  `verifyOnce` and BEFORE a `Session` exists. New constructor `NewAttesting` (nil `establish` ⇒ refuses to
  construct, mirroring `NewVerifying`'s nil rule). `NewVerifying` and `verifyOnce` are NOT touched.
- Order preserved: a store that fails step (2) still causes NO outbound call.
- `cmd/scd/verbs_prod.go` + `compute_prod.go` wire `NewAttesting`.

**Ordering clause comes free:** `Serve` refuses before returning a `Session`; `bind()` calls `Serve` before
`provider.For`, so a refusal has driven ZERO generations. Structural, as at `24LOADOUT-P4`.

### ITEM 2 (P5, the DEPTH) — CLAIM ONLY THE TIER THAT WAS ESTABLISHED · unblocks G-AA-b

The row's disjunction, verbatim: *either ESTABLISH co-location … or, where the engine is a peer the
appliance does not own, SAY SO on the answer rather than attest a tier it cannot establish.*

**Route (a) is not available and that is a measured fact, not a preference** — see `## HOLES` `H-b60-1`.
So route (b): `router.Session.AttestedTier()` returns `unattested`, and `Producer.Tier` carries THE CLAIM,
not the roster row. Not a caveat beside an unchanged `"tier":"T1"` — the claim itself is what changed.

### ITEM 3 (P7, the RECORD) — THE PRODUCER NAMES THE ARTEFACT · unblocks G-AA-c

`envelope.Producer` gains `Artefact` (the manifest sha256 the appliance verified, blob-deep) and
`Attestation` (one sentence: what was established at each end, and to what depth). `Session.Model.Digest`
already carries the value — it is the loadout pin `Serve` hashed against. `wireProducer` mirrors it, so the
answer and `/v1/transparency` carry the same fact.

`agent.AssembleAnswer`/`AssembleReport` take it through a VARIADIC option so the frozen positional
signature in `gates/L3/CONTRACT.md` still compiles and `gates/L3/l33`+`l34` stay green. **Two contract rows
are owed and I cannot write them** — see `## HOLES` `H-b60-2`.

---

## 1a. DONE — all three green at `98261c76`

```
$ go test -tags gate -count=1 ./gates/artefact-attestation/          ok 2.921s
G-AA-a  ARM UNCHANGED both serve · ARM CHANGED ask#2 503, generations UNMOVED
G-AA-b  HONEST 200 · LAUNDERED 200 from B, claims tier T1: FALSE
G-AA-c  two artefacts, two producers, on the ANSWER and on /v1/transparency
```

Detail, the rot measurement and eleven holes: `REPORT-24LOADOUT-P5-P6-P7-builder.md`.

## 2. ORDER OF WORK

1. ITEM 1 (router + binding split + both composition roots) → G-AA-a.
2. ITEM 3 (producer field + plumb `entry.Digest`) → G-AA-c.
3. ITEM 2 (attested tier) → G-AA-b.
4. Neighbours: `loadverify`, `artefact-binding`, `STORE`, `record-wiring`, `verbs-substance`,
   `remote-host`, `L1.1`, `L3/l33`, `L3/l34`, `L2.1`, `L2.2`, `compute`, `wire`.
5. `go build ./... && go vet ./...`; `go test ./...` (my own tests do not count, but a red one is a bug).
6. Commit; THEN `--verify-applies` on a CLEAN tree for the units this diff can rot (`H-r56-6`).

---

## HOLES

- **`H-b60-1` — ROUTE (a), "ESTABLISH co-location", IS NOT REACHABLE WITH OLLAMA'S SURFACES, AND THE
  CONTRACT SAYS SO IN ITS OWN §6.** The three candidates were considered and each is an ASSERTION, not an
  establishment: (i) `/api/show`'s `modelfile` carries a `FROM <blob path>` line — a path the peer chose to
  send; (ii) `OLLAMA_MODELS` shared with the engine's process — an ambient variable this appliance cannot
  observe in another process; (iii) the appliance spawning `ollama serve` itself with the store root
  pinned — a PROVISIONING/deployment decision `docs/` and `BUILD-QUEUE.md` own, and not a builder's to
  make (`docs/00` §6 / `docs/02` §5). A fourth — planting a probe artefact in the operator's store and
  asking the engine to list it — is a WRITE into the directory whose integrity this appliance attests, and
  is refused on that ground alone. **So the tier claim is `unattested` in EVERY configuration this
  appliance can currently reach.** That is a product-visible posture change and it is Dave's to ratify.
- **`H-b60-2` — TWO FROZEN CONTRACTS ARE OWED ROWS AND A BUILDER'S PEN MAY NOT TOUCH THEM.**
  (1) `gates/L2.1/CONTRACT.md` lists `Producer{Model, Tier, PromptVersion}`; AA-4 requires the producer to
  distinguish two artefacts served under one tag, so it grows two fields. The L2.1 gate still compiles and
  passes (keyed literals). Its "Forbidden" list forbids domain vocabulary and confidence scores; an
  artefact digest is neither, and `docs/01` §4's own classifier — *does a core package need this fact?* —
  answers yes, because `docs/00` §3 makes the record's tier claim rest on it.
  (2) `gates/L3/CONTRACT.md` freezes `AssembleAnswer`/`AssembleReport`'s positional signature; the artefact
  is passed as a trailing variadic so every frozen call site still compiles.
- **`H-b60-3` — `docs/07` §4's producer shape `{model, tier, prompt_version}` is now short two fields**,
  and `tier`'s value set is no longer the roster's three. `docs/` is not mine to edit.
- **`H-b60-4` — this diff is a candidate ROT EVENT for `gates/artefact-binding`'s five mutants**
  (`H-r46-1`). `g-ab-a-unwire-the-binding` anchors on `verbs_prod.go`'s exact
  `BindStoreToEngine`/`NewVerifying` lines and `g-ab-a-the-engine-holds-the-tag` on
  `if held != pinnedDigest {`. Measured after commit, on a clean tree, and REPORTED — never repaired here:
  mutants are `gates/`.
