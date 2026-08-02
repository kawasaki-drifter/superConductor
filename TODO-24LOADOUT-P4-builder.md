# TODO — `24LOADOUT-P4` (builder b59) — `gates/artefact-binding`

*Unit: `gates/artefact-binding` (`G-AB-a`, `G-AB-b`), gated by REVIEW r56 (`895622cb`). Contract §2 freezes
AB-1/AB-2/AB-3 and states the MECHANISM is mine.*

---

## 0. BASELINE, MEASURED BEFORE ANYTHING WAS WRITTEN

```
$ go test -tags gate -count=1 ./gates/artefact-binding/      FAIL 2.978s
  G-AB-a: all four cells HTTP 200; both divergent cells answered ARTEFACT-B while the loadout pinned
          ARTEFACT-A; clause 0/b (corrupt blob, engine agreeing) refused with 0 generations.
  G-AB-b: both arms served 200; the store root is named on NEITHER the daemon log NOR /v1/status.
```

Both RED for exactly the reasons `CONTRACT.md` §4 states. The gate is not green-at-head insurance and the
control clauses already pass, so the harness is measuring.

---

## 1. THE TWO ENDS, AS THEY STAND AT HEAD

| | |
|---|---|
| **the store end** | `verbs_prod.go:52` and `compute_prod.go:49` each call `inference.NewOllamaStore("")`. Each call independently re-reads `$OLLAMA_MODELS`, else `~/.ollama/models`. Nothing logs it. `router.NewVerifying(…, store.VerifyArtefact)` makes `router.Serve` hash the manifest (step 1) and every named blob (step 2) — **this machinery is alive, correct and fail-closed.** |
| **the engine end** | `applianceEndpoint()` (`endpoint.go`) — ONE resolution, `SC_OLLAMA_ENDPOINT` then `OLLAMA_HOST`, logged when the alias is adopted. `inference.NewOllamaProvider(endpoint)` → `For(ctx, sess)` → `ollamaModel{tag: s.Model.Name}` → `POST <endpoint>/chat/completions`. |
| **the join** | **The tag string. Nothing else.** `For`'s own doc claims *"the client drives exactly the artefact the router verified — no name-to-name indirection where a swap could hide."* That sentence is FALSE and `24LOADOUT-P4` is the measurement of it. It is struck, not quietly deleted. |

`Entry.Digest` is the bare-hex sha256 of the manifest FILE bytes (`provision-loadout.sh:56-59`
`hashlib.sha256(f.read()).hexdigest()`), which is the same value Ollama's own `/api/tags` reports per model
as `digest`. **So the two ends already speak a common identity; nobody asked.**

---

## 2. WHERE THE FIX GOES, AND THE THREE PLACES IT DELIBERATELY DOES NOT

**CHOSEN: the router's `verify` seam, composed in ONE home in `services/inference`, wired at both
composition roots.**

`router.Serve` already refuses on a non-nil `verify` BEFORE returning a `Session`, and `bind`
(`verbs.go:459`) / `compute.go:202` call `Serve` BEFORE the SSE stream opens. So a refusal is a 503 with
**zero generations**, which is AB-1's ordering clause, structurally, with no new ordering to get right.
`verifyOnce` caches per `(name, pinnedDigest)` for the process lifetime, so the engine is asked once per
artefact per boot, not per request.

- **NOT `ollamaProvider.For`**, though it is the semantically perfect seam and its own comment is the false
  claim. `gates/remote-host/g_rh_client_test.go:88` drives `For` with `router.Entry{Name: "qwen3:8b"}` — a
  **zero Digest** — against four hostile fixture hosts, and then asserts on what `Turn` returned. A `For`
  that consulted the engine and failed closed would return before `Turn` ran and would gut a frozen,
  25/25-mutant-certified unit. Skipping the check on an empty Digest instead is a fail-OPEN hole a mutant
  would walk through. **Neither is acceptable, so `For` is not touched.**
- **NOT a second check in `bind()` + `compute.go`.** Two sites on the shared untagged path, and the gate
  composition (`verbs_gate.go` `scriptedProvider`) has no engine — so the seam would have to be nil-able,
  which is the "wired into one composition only" failure `recordFunc`'s doc (`verbs.go:131`) exists to name.
- **NOT a new package.** `G-RH-a`'s membership rule is *a linked package importing `net/http`*, so a new
  package holding the engine client would enter the census as an un-rostered member. b54's law: ⭐ A SHARED
  HOME FOR A CLASS CAN RED THE VERY CENSUS THAT DEFINES THE CLASS. It goes in `services/inference`, which is
  already on the roster.

---

## 3. THE ITEMS, IN ORDER

1. **`services/inference/artefact_binding.go` — the join, one home.**
   `BindStoreToEngine(store *OllamaStore, endpoint string) func(name, pinnedDigest string) error`, returning
   the router's step-(2) seam with the AB-1 obligation attached:
   (a) `store.VerifyArtefact(name, LoadoutPin(pinnedDigest))` — unchanged, first, so the local artefact is
   still the thing being talked about; (b) ask the engine what it holds under `name`; (c) refuse unless it
   is `pinnedDigest`.
2. **The engine question: `GET <native-root>/api/tags`.** The documented, stable surface that carries a
   per-model `digest`, and the one `CONTRACT.md` §2 names. `/api/show` is not used: real Ollama's `/api/show`
   is not documented to carry a top-level digest, and a mechanism that only works against this gate's
   fixture is not a mechanism. Base derivation: strip the `/v1` suffix, the same one `verbs_prod.go:95`
   already does for the guard.
3. **The client carries the class's two safety properties, spelt out in full at this member** — `Proxy: nil`
   (`24SPILL-P15`) and `CheckRedirect: ErrUseLastResponse` (`24SPILL-P10`) — per the standing rule that a
   two-line safety property is stated at each member and the CENSUS keeps the members enumerated.
4. **No engine byte reaches an error.** `24SPILL-P9`/`P11`: the refusal names the tag, the two digests and
   the endpoint (all appliance configuration, identical on a blank box) and NOTHING the host sent. A digest
   read out of `/api/tags` is host-chosen bytes — it is rendered only after it is confirmed to be 64 hex
   characters, and otherwise withheld through `opaque`.
5. **`inference.ResolveStoreRoot()` — ONE resolution for the store, and the disclosure.** Lift
   `NewOllamaStore`'s env derivation into an exported function (ONE home, no drift), call it ONCE in each
   composition root, LOG it, and pass the resolved root to `NewOllamaStore(root)` so the environment is read
   once and the two stores cannot disagree. This is `endpoint.go`'s shape applied to the store half — which
   is the argument `CONTRACT.md` §2 AB-3 makes in its own words.
6. **Run the gate. Commit at every green.**

---

## 4. RISKS I AM WATCHING

- **AB-2 is the trap.** The cheapest green is refusing whenever the engine cannot be asked, plus quietly
  dropping `$OLLAMA_MODELS`. Both control cells and both `G-AB-b` arms exist to kill that. Every arm must
  still SERVE and the engine must still GENERATE.
- **The router's step-(2) error prefix.** `router.go:397` wraps my error as *"failed load-time blob-content
  verification (§2.3 step 2)"*, which is not what an engine divergence is. The inner message says the truth;
  I am not editing the router's frozen sentence to suit a new caller. → HOLES.
- **A new outbound client that no `gates/remote-host` roster entry drives.** No gate reds (membership is by
  package import and `services/inference` is rostered), but `G-RH-b`/`c`/`d`/`e`/`h` drive
  `NewOllamaProvider→For→Turn` and will not reach this one. → HOLES, same shape as `H-b57-4`.

---

## 5. DONE — both gates GREEN (`68ac4968`)

All six items built. `G-AB-a` and `G-AB-b` `ok`; no `gates/` file written (`grep -c '^gates/'` over the
whole diff → `0`). Every risk in §4 landed as a hole rather than as a surprise, and **one of them was a live
defect in a commit I had already made** — see `REPORT-24LOADOUT-P4-builder.md` §1.2 (2): the two ends
defaulted a colon-less tag differently, so the appliance would have refused to serve on a correct
configuration with both gates green. Found by measuring the vendor, not by reasoning about it.

## HOLES

**Eleven, all in `REPORT-24LOADOUT-P4-builder.md` — do not re-inline them here.** The two that matter most:

- **`H-b59-1` — `H-r56-2` is an OPERATOR question and I could not avoid answering it. FOR DAVE.** What the
  appliance does when the engine will not say what it holds. `CONTRACT.md` §5 records that `docs/` has not
  decided and that the fixture engine always answers, so **neither posture is graded in either direction**.
  **I chose FAIL CLOSED** — the tree's own standing discipline — and pinned it in a named test so changing
  it is a change somebody has to read. The cost is the reviewer's stated one: an engine that predates
  `/api/tags` now stops serving.
- **`H-b59-4` — the content-refusal layer's model is unbound at BOTH ends**, checked only by `run.sh:136`'s
  name-prefix grep over the LOCAL store. `24LOADOUT-P4`'s own sentence at `docs/01` §6, and strictly worse
  than the row just fixed. **The row I would file if I could file rows.**
