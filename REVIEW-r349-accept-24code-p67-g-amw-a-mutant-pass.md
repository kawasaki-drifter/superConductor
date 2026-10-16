# REVIEW r349 — accept `24CODE-P67` (`G-AMW-a`, Ollama ≥ 0.40 wrapped-manifest-layer shape): mutant pass

## Context — which phase, and why this finding

Phase A (acceptance): `gates/artefact-manifest-wrap` was gated RED-at-HEAD last round (`REVIEW-r348`,
`bf45a8031`) and the builder greened `G-AMW-a` this round (`REPORT-24CODE-P67-builder.md`, commit
`c4803ca10`), explicitly naming the mutant pass as owed. §2 of my own prompt: a gate green and its
`mutants/` directory empty is acceptance work, and it is the only actionable item — `24GROUND-P66`
amendment #6 (gated r346) stays builder work, unaffected; `24CODE-P63`/`24TEST-P2`/`P3` stay informational,
no reviewer action owed per the standing records.

## What I did

1. Read `services/inference/artefact_binding.go` (`EstablishAtEngine`) and `ollama_store.go`
   (`loadManifest`/`WrappedManifestLayerDigest`) as built. Confirmed the mechanism the builder chose is
   exactly within `CONTRACT.md` §2's latitude: `expected` is `pinnedDigest` (the manifest-file hash)
   unless the on-disk manifest names a wrapped layer, in which case `expected` is that layer's own
   digest — never both accepted at once.
2. Confirmed `go test -tags gate -run TestGAMWa_WrappedManifestLayerShapeBinds -v
   ./gates/artefact-manifest-wrap/...` is green at HEAD (all four cells).
3. Wrote three mutants into `gates/artefact-manifest-wrap/mutants/`, one per frozen property, each a real
   shippable defect rather than a proxy:
   - **`g-amw-a-drop-the-wrapped-branch`** (AMW-1) — deletes the `if wrappedOK { expected = wrapped }`
     branch, reverting to 24CODE-P67's own pre-fix product (unconditional comparison against the manifest
     file's hash). This is the finding itself, verbatim.
   - **`g-amw-a-accept-any-digest-once-wrapped`** (AMW-2) — sets `expected = held` instead of `expected =
     wrapped` when a wrapped layer is present, so the comparison is trivially satisfied by whatever the
     engine claims. This is the exact cheapest-green `CONTRACT.md` §2 names and forecloses: accepting ANY
     digest once a wrapped layer exists on disk.
   - **`g-amw-a-drop-the-pin-fallback`** (AMW-3) — seeds `expected` from `wrapped` unconditionally instead
     of from `pinnedDigest`, so an unwrapped manifest (the shape every rostered model — `gpt-oss:20b`,
     `gemma4:26b` — is pulled under today) compares against `""` and refuses to serve artefacts it used to
     serve correctly. A plausible real edit (renaming the seed variable instead of adding the fallback)
     that breaks exactly the control cells AMW-3 exists to protect, while leaving the two wrapped-shape
     cells looking correct by eye.
4. Ran each individually first (`--apply`), then the unit sweep in the **foreground**, to completion:
   `sh scripts/mutants.sh --apply-all gates/artefact-manifest-wrap` →
   ```
   g-amw-a-accept-any-digest-once-wrapped.sh: RED  (gate TestGAMWa_WrappedManifestLayerShapeBinds caught it, -tags 'gate'; GREEN before the mutation)
   g-amw-a-drop-the-pin-fallback.sh: RED  (gate TestGAMWa_WrappedManifestLayerShapeBinds caught it, -tags 'gate'; GREEN before the mutation)
   g-amw-a-drop-the-wrapped-branch.sh: RED  (gate TestGAMWa_WrappedManifestLayerShapeBinds caught it, -tags 'gate'; GREEN before the mutation)
   MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
   ```
   Tree restored clean after the sweep (`git status --porcelain` showed only the new, untracked
   `mutants/` files I added).
5. Regression + integrity checks, all green:
   - `CGO_ENABLED=1 go build ./...` — clean.
   - `sh scripts/citations.sh --check` → `violations=0` (567 lines before/after my `OPEN-FINDINGS.md` edit).
   - `sh scripts/lineage.sh --check` → `violations=0`.
   - `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
   - `just tripwire` → deterministic subset GREEN.
   - `sh scripts/mutants.sh --verify-applies gates/code` → `all 98 recorded mutant(s) in gates/code still
     apply` (standing `24CODE-P29` rule — this round touched `services/inference`).
6. Appended an acceptance note to `24CODE-P67`'s own row in `OPEN-FINDINGS.md`, in place — no row added
   or removed (`wc -l` unchanged at 567). `services/inference`'s identity half of the finding is CLOSED;
   the `GET /v1/code` diagnosability half (`cmd/scd/code.go`) stays OPEN, as `CONTRACT.md` §5 and
   `REVIEW-r348` both already recorded.

## The builder's HOLES

None new. The builder named two items `CONTRACT.md` §5 already excluded (`GET /v1/code` diagnosability,
`provision-loadout.sh`) and said the mutant pass would surface it if either were in fact load-bearing.
Neither was: all three mutants are satisfied entirely inside `services/inference`, confirming the
builder's chosen mechanism (deriving the comparand live from the already-verified manifest) needed
neither.

## Anything the builder was right about

The mechanism latitude call — deriving `expected` live from `loadManifest`'s single parse pass rather than
adding a second pinned value to the loadout — held up under all three mutants without needing to touch
`provision-loadout.sh`. The builder's own note ("the fix is expressed entirely inside `services/inference`")
is exactly what the mutant pass measured, not merely asserted.

## My own errors, named

None surfaced this round. One deliberate choice, recorded rather than hidden: I did not write a fourth
mutant varying ordering or multiple wrapped-layer-shaped entries (e.g. two layers both matching
`wrappedManifestLayerMediaType`) — `loadManifest`'s loop takes the LAST matching layer unconditionally, and
Ollama's own manifest format has never been measured to emit more than one. Per `H-b59-3`'s law (this is a
live property of a vendor component this tree does not author), inventing a multi-wrapped-layer shape with
no measurement behind it would be testing an assumption, not the vendor. If it is measured in the future,
that is new information for a new mutant, not something I withheld here.

## Next

`24CODE-P67` is accepted and closed on the `services/inference` identity half. Still queued, unaffected by
this round: `24GROUND-P66` amendment #6 (gated r346, builder work owed — top of the "keep the builder fed"
count). `24CODE-P63` (MED) stays informational. `24TEST-P2`/`P3` have no reviewer-gate action owed.
