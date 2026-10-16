# REVIEW r348 — gate `24CODE-P67` (Ollama ≥ 0.40 wrapped-manifest-layer shape)

## Context — which phase, and why this finding

Phase C (gate the next unit). Acceptance debt: none — `24CODE-P65` was accepted and closed last round
(`5e812050e`), and `--verify-applies gates/code` was already clean at that commit (98/98). No broken
mutants found this round.

Arc-slot-2's "keep the builder fed" count: one unit sat RED-and-unbuilt at the top of this round
(`gates/grounding-contradiction-wire`/`24GROUND-P66` amendment #6, gated r346) — fewer than two, so this
round authors a second.

Choice of finding: `REVIEW-r347`'s own "Next" section named the remaining merge-brought items in severity
order — `24CODE-P67` (HIGH), `24CODE-P63` (MED, informational, not blocking anything), and the five
pre-existing `main` unit-test reds (already filed as `24TEST-P2`/`P3` by the operator, no row owed).
`24CODE-P67` is the only actionable HIGH among them: it blocks every future model pull on this box
(including re-pulls of the roster models), its root cause is isolated to `services/inference`, and the
merge prompt explicitly carries it to "the main-tree conductor" — this session.

## What I did

1. Read `services/inference/artefact_binding.go` (`EstablishAtEngine`/`heldByEngine`) and
   `ollama_store.go` end to end. Confirmed the mechanism: `heldByEngine` reads `/api/tags`'s `digest` for
   the tag and `EstablishAtEngine` compares it, unconditionally, against the manifest FILE's own sha256
   (the loadout pin, `VerifyOnDisk`'s own value). Ollama ≥ 0.40 adds a layer whose `mediaType` is
   `application/vnd.docker.distribution.manifest.v2+json` (the wrapped original registry manifest) and
   `/api/tags` reports THAT layer's digest, not the file hash — so a correctly-pulled, fully
   hash-verified artefact under this shape fails the comparison and refuses to serve.
2. Confirmed both `gates/artefact-binding` (`24LOADOUT-P4`, AB-1/AB-2/AB-3) and `gates/artefact-attestation`
   (`24LOADOUT-P5`/`P6`/`P7`, AA-1..4) are ACCEPTED, green, mutant-certified, and — by their own fixtures'
   construction — structurally unable to express this shape: every manifest either fixture plants has no
   wrapped layer, and every fixture engine reports the manifest-file hash. Per their own precedent
   (`gates/artefact-attestation/CONTRACT.md` §1, "a hermetic fixture cannot express the defect its own
   absence creates"), this is a new unit, not a reopening of either frozen one.
3. Authored `gates/artefact-manifest-wrap/CONTRACT.md` (properties AMW-1/AMW-2/AMW-3) and
   `g_amw_wrap_test.go` (`//go:build gate`, gate `G-AMW-a`). The gate calls the real, exported
   `inference.NewOllamaStore` / `BindStoreToEngine` / `VerifyOnDisk` / `EstablishAtEngine` directly against
   a real on-disk Ollama-layout store and a real `httptest` engine — no `scd` binary boot, because this
   defect is not a wiring gap (that is already proven, frozen, by `gates/artefact-binding`) but a wrong
   comparison value entirely inside `services/inference`.
4. Four cells: two AB-1 controls (old shape, matching/non-matching), the property cell (wrapped shape,
   engine reports the wrapped layer's own digest — must bind) and a mirror (wrapped shape, engine reports
   something else — must still refuse, so the fix cannot be "accept anything once wrapped").
5. `go vet -tags gate ./gates/artefact-manifest-wrap/...` clean.
6. `go test -tags gate -run TestGAMWa_WrappedManifestLayerShapeBinds -v ./gates/artefact-manifest-wrap/...`
   → **FAIL**, exactly one cell: *"THE PROPERTY — wrapped shape (Ollama >= 0.40); engine reports the WRAPPED
   LAYER's digest, consistent with disk"* — `EstablishAtEngine` refused with the exact "artefact this
   appliance VERIFIED is not the artefact the engine ANSWERS with" prose the row quoted from the real
   reproduction. Both controls and the mirror passed silently. **RED, for the stated reason, at HEAD.**
7. `CGO_ENABLED=1 go build ./...` clean (additive-only change). `sh scripts/citations.sh --check` →
   violations=0. `sh scripts/lineage.sh --check` → violations=0. `go test -tags gate -run TestG09
   ./gates/D0/` → `ok`.
8. Appended a `GATED at REVIEW-r348` note to `24CODE-P67`'s own row in `OPEN-FINDINGS.md` (in place, no
   row added or removed — `wc -l` unchanged at 567 before/after; `citations.sh --check` re-run clean
   after).

## Mutant debt

**Owed at acceptance**, same shape as `gates/artefact-binding`'s `H-r56-1` and
`gates/artefact-attestation`'s `H-r57-1`: `G-AMW-a` is RED at HEAD, so per `docs/03` §3 it cannot carry a
mutant yet. Recorded in `CONTRACT.md` §4.

## The builder's HOLES

None — there is no builder report to carry forward this round; this is net-new gate authoring against a
finding filed by the operator's hand, not an acceptance of existing builder work.

## Anything the builder was right about

Not applicable this round (no builder work under review).

## My own errors, named

None surfaced yet. One judgment call, recorded rather than hidden: I chose NOT to gate the `GET /v1/code`
diagnosability half or touch `provision-loadout.sh` this round, even though `24CODE-P67`'s own row names
both as part of "the fix." `CONTRACT.md` §5 records both as deliberately NOT observed here — the wire
diagnosability question is a different locus (`cmd/scd/code.go`) from the identity comparison this gate
targets, and bundling the two would make one gate answer two questions; the loadout-pin question is
left as builder mechanism latitude since the fix is expressible entirely inside `services/inference`
without it. If that reading is wrong, `CONTRACT.md` §5 is where to say so.

## Next

Builder: green `G-AMW-a` (mechanism is the builder's, per CONTRACT §2's latitude note) — then this
reviewer's mutant pass. Still queued behind it: `24GROUND-P66` amendment #6 (gated r346, builder work
owed, unaffected by this round). `24CODE-P63` (MED) stays informational, not blocking. `24TEST-P2`/`P3`
(pre-existing main unit-test reds) have no reviewer-gate action owed per the D-46 green-list record.
