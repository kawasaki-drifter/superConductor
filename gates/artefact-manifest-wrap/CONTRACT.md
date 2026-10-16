# `gates/artefact-manifest-wrap` — a second manifest SHAPE, same binding question

*Reviewer-authored against `OPEN-FINDINGS.md` **`24CODE-P67`** (HIGH, main-tree product, filed by the
operator's hand 2026-10-15, `ops/CODE-EVAL-evidence/SUMMARY-run-4.md`), **OPEN**. `docs/01-ARCHITECTURE.md`
§2.3 owns the two-tier load-time verification and `docs/00-PRODUCT.md` §3 owns the sentence this family
exists to make true — **the tier is bound to the weights, not the name.** Read both first; nothing here
restates them. `//go:build gate`, **deterministic — no Ollama, no real weights**: it plants a real
Ollama-layout store on disk and stands up a real HTTP engine, and drives the PRODUCTION
`services/inference` package directly — no `scd` binary boot, for the reason §1 states.*

---

## 1. Why this unit exists, and why it does not reopen `gates/artefact-binding`/`gates/artefact-attestation`

`gates/artefact-binding` (`24LOADOUT-P4`) and `gates/artefact-attestation` (`24LOADOUT-P5`/`P6`/`P7`) are
both ACCEPTED, green, and mutant-certified. Their own precedent (`gates/artefact-attestation/CONTRACT.md`
§1) is the law this unit follows rather than departs from:

> ⭐ **A HERMETIC FIXTURE CANNOT EXPRESS THE DEFECT ITS OWN ABSENCE CREATES.**

Both frozen fixtures' planted manifests are the OLD Ollama shape: a config blob and one or more weight
layers, nothing else, and their fixture engines always report the manifest FILE's own sha256 as the tag's
digest. Neither fixture — and no mutation of either — can express the shape `24CODE-P67` measured against
the real vendor: **Ollama ≥ 0.40 writes an ADDITIONAL layer whose `mediaType` is
`application/vnd.docker.distribution.manifest.v2+json`** (the wrapped original registry manifest, measured
at 902 bytes on `gemma4:31b-it-qat` and `gpt-oss-safeguard:20b`), **and `/api/tags` reports THAT layer's
digest for the tag — not the manifest file's hash.** `heldByEngine`/`EstablishAtEngine`
(`services/inference/artefact_binding.go`) compare the engine's report against the manifest-file pin
unconditionally, so every artefact pulled under this shape refuses to serve: *"the artefact this appliance
VERIFIED is not the artefact the engine ANSWERS with"* — correct prose, wrong premise, because the premise
("the engine always reports the file hash") stopped being true for one of the two shapes the vendor emits.

**This is the SAME binding question — AB-1, verbatim — asked under a manifest shape the frozen fixtures
cannot produce.** It is not a new property and not a weakening of AB-1; `gates/artefact-attestation` is the
precedent for a NEW unit in exactly this situation rather than amending a frozen CONTRACT (`docs/03` §3).

**Why no `scd` binary boot, unlike `gates/artefact-binding`'s harness.** That unit's defect was about
MISSING WIRING across the whole composition (the store and the engine were different OBJECTS with no join
anywhere in `cmd/scd`), which only an end-to-end boot can show. This defect is not a wiring gap — the join
exists and runs; it compares the wrong VALUE for one manifest shape. The locus is entirely inside
`services/inference`'s own `EstablishAtEngine`/`heldByEngine`, so this gate calls the real, exported
`inference.NewOllamaStore` / `inference.BindStoreToEngine` / `(*ArtefactBinding).VerifyOnDisk` /
`(*ArtefactBinding).EstablishAtEngine` directly against a real on-disk store and a real `httptest` engine —
real product code, real filesystem, real HTTP, no stub of the package under test — without re-paying the
`scd` build+boot cost `gates/artefact-binding`/`gates/artefact-attestation` already spent to prove the
wiring, which this unit does not touch and does not re-litigate.

---

## 2. The frozen property — non-negotiable

**AMW-1 — THE WRAPPED SHAPE BINDS WHEN IT IS THE SAME ARTEFACT.** Where the on-disk manifest carries a
layer whose `mediaType` is the Docker-distribution-manifest wrapper, and that layer's own digest (not the
manifest file's hash) is what the engine reports for the tag at `/api/tags`, the appliance must still
establish the binding and serve — exactly as AB-1 already requires when no such layer is present and the
engine reports the file hash. **A manifest shape the appliance did not anticipate is not evidence of a
mismatch.**

**AMW-2 — AND THE WIDENING NAMES THE LAYER, NOT "ANY DIGEST ONCE WRAPPED."** Where a wrapped layer is
present and the engine reports a digest that is NOT that layer's — a laundered artefact under the new
shape — the appliance must still refuse before the first token, exactly as AB-1 already requires under the
old shape. **The cheapest green this unit must foreclose: relaxing the comparison to accept the wrapped
shape by accepting ANY engine-reported digest once a wrapped layer exists on disk**, which would defeat
AB-1 for every model pulled under Ollama ≥ 0.40 and not merely repair it.

**AMW-3 — THE OLD SHAPE IS UNCHANGED.** An artefact with no wrapped layer, whose engine reports the
manifest file's own hash, must still bind (the shape every rostered model — `gpt-oss:20b`, `gemma4:26b` —
was pulled under, per `24CODE-P67`'s own measurement); one whose engine reports anything else must still
refuse. These are AB-1 restated as controls, not a new obligation — if either control fails, this unit's
own fixture has drifted from the property it exists to widen, not the thing it is testing.

### Builder latitude — explicit, same shape as `gates/artefact-binding`'s own

**The MECHANISM is the builder's.** Nothing here requires a particular function, field, or file to carry
the fix. The row's own text (`OPEN-FINDINGS.md` `24CODE-P67`) sketches one shape — hash-verify the
weights/params layers the engine will actually load, and compare the engine's reported digest against the
wrapped layer's digest when one is present, falling back to the file hash when none is — but that is a
sketch, not a freeze. Whether `provision-loadout.sh` gains a second pinned value, or the comparison is
derived live from the already-verified manifest content (`ArtefactBinding` already holds the `*OllamaStore`
`EstablishAtEngine` runs on), is the builder's call. What may not move is the EFFECT: AMW-1/AMW-2/AMW-3.

---

## 3. The gate

| Gate | Observes the EFFECT | Kills the defect |
|---|---|---|
| **G-AMW-a** | Four cells over (is a wrapped layer present) × (does the engine's reported digest match the identity that layer/file states). Required outcome is BIND iff the engine's report matches the identity for that shape — manifest-file hash when unwrapped, wrapped-layer digest when wrapped. | `24CODE-P67` verbatim in the wrapped+matching cell (currently refuses a genuinely correct artefact); the wrapped+mismatching cell is AMW-2's foreclosure of the cheapest green; the two unwrapped cells are AB-1's controls, restated so a regression on the old shape cannot hide behind a fix for the new one. |

**Both halves, always.** The *consistent* cells are the finding (one is already true today, old shape; one
is false today, new shape, and `24CODE-P67` is that falsity). The *divergent* cells are what stop either
fix from being answered by an appliance that accepts anything once it sees a wrapped layer.

---

## 4. EXPECTED AT HEAD — RED, and for a stated reason

**This gate reports a live finding. It is not green-at-head insurance.**

- **`G-AMW-a` RED**: the wrapped+matching cell fails — `EstablishAtEngine` returns a mismatch error (refuses
  to bind) even though the engine's reported digest is exactly the wrapped layer's own digest, because the
  current comparison is unconditionally against the manifest file's hash. The other three cells pass at
  HEAD today and must keep passing — a fix that reds any of them has widened the comparison too far or not
  far enough.

A gate that is RED at HEAD cannot have a mutant written against it (`docs/03` §3). **A mutant is owed at
acceptance**, same debt shape as `gates/artefact-binding`'s `H-r56-1` and `gates/artefact-attestation`'s
`H-r57-1`.

---

## 5. NOT observed here — recorded, not dropped

- **`GET /v1/code` swallowing the bind error into a bare `serving:false`.** `24CODE-P67`'s own row names
  this as part of the fix shape (`cmd/scd/code.go`'s `status`), but it is a DIFFERENT locus — a wire
  diagnosability question on the Code surface, not the identity comparison this unit gates — and bundling
  it here would make one gate answer two questions. **Hole, not a requirement; left for the round that
  takes it up.**
- **`scripts/provision-loadout.sh`.** Whether the loadout gains a second pinned value for the wrapped
  shape is mechanism, per the builder latitude above. If the builder's chosen mechanism needs a change
  there, that change is covered by this gate's EFFECT regardless of which file carries it.
- **The real vendor's actual behaviour beyond what `24CODE-P67` measured.** This fixture tells its engine
  what to say, exactly as `gates/artefact-binding`/`-attestation` do, and for the same reason
  (`H-b59-3`'s law): it grades the appliance's comparison, not Ollama's wire format, which is a live
  property of a component this tree does not author.
- **The packaged `.app` / launchd path, and the router/`cmd/scd` wiring.** Inherited bound from the two
  sibling units — this defect is entirely inside `services/inference`, and nothing here re-asserts that the
  wiring joins the two ends (that is `gates/artefact-binding` AB-1/AB-2, frozen and untouched).

## 6. Change log

*`docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen gate. An empty table
is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-10-16 | **Unit created; `G-AMW-a` authored, RED at HEAD.** | `OPEN-FINDINGS.md` `24CODE-P67`. Gate-first: the fix does not exist, and `gates/artefact-binding`/`gates/artefact-attestation` are each frozen and, by their own fixtures' construction, structurally unable to form this question (§1). |
