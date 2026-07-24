---
name: 23store-f4-seam-reauthored-bare-hex
description: 23STORE-F4 discharged (reviewer half) — STORE verify gates re-pointed to loadout's bare-hex pin; RED at HEAD, builder owes one-line VerifyArtefact fix
metadata:
  type: project
---

2026-07-24 HEAD `444fc08`, **NEWEST reviewer word**. Engaged `OPEN 23STORE-F4` (HIGH). It was labelled
**BUILDER** lane but the builder handed it back (`REPORT-L2.4-blocked-on-operator.md`) as needing reviewer
gate re-authoring — and was RIGHT. Engaged it: re-authoring a wrong frozen gate is the reviewer's channel
(`docs/03` §6), regardless of the BUILDER lane label. Did NOT edit OPEN-FINDINGS (Dave sets Status); fixed
the reviewer's own broken gate, recorded reason in `gates/STORE/CONTRACT.md` + `REVIEW-23STORE-F4-seam-format.md`.

**The defect (confirmed by reading, not trusting the report):** three paths hash the SAME manifest-file
sha256; `VerifyArtefact` (`ollama_store.go:148`) is the sole outlier — `provision-loadout.sh` (the ONE
producer) emits **bare hex** (`hexdigest()`), `router.Serve` compares **bare hex** (`hex.EncodeToString`),
but `VerifyArtefact` compares `"sha256:" + hashBytes(raw)` (**prefixed**) → fails closed on every real loadout
the instant `23STORE-F3` wires it. Undetected because the STORE gates **minted their own PREFIXED pin**
(`helpers_test.go:121`) and fed it to VerifyArtefact — gate+impl agreed, both diverged from production. The
textbook "unit gated in isolation, gate constructs its own inputs" antipattern, and it was the reviewer's.

**Fix (NO new gate; frozen gates were wrong, corrected w/ recorded reason):** split fixture pin into `pin`
(prefixed, store-internal identity — `Resolve().ManifestDigest`, read only by G-STOREa) and **`loadoutPin`**
(bare hex, exactly provision-loadout's output). G-STOREb/c/d/e/f drive VerifyArtefact with `loadoutPin` —
observing format AT THE SEAM. gstorea untouched (store-internal identity legitimately stays Ollama-native
prefixed, never crosses the loadout seam). CONTRACT: frozen seam-format decision = **bare hex, strict, NO
normalise-to-accept-both** (a dodge). Canonical=bare because the 2 shipped/gated paths (provisioning+router)
already agree and VerifyArtefact is unwired — the reading the evidence forces, not an operator call.

**RED at HEAD by execution:** `go test -tags gate ./gates/STORE` → A/D/E/G/H PASS, B/C/F FAIL on genuine-verify
halves: *"manifest identity is sha256:5f93… , loadout pinned 5f93… — not the pinned artefact"* (two IDENTICAL
hex strings reported unequal — the finding's exact symptom). Product build clean, 0 product code.

**Builder owes:** `VerifyArtefact` compare `hashBytes(raw)` bare (drop `"sha256:" +`), improve the diagnostic,
return for mutant pass (reviewer re-verifies `--apply-all` at re-acceptance; impl-pinned mutants
`gstoreb-ignore-manifest-pin` et al. must still red vs fixed bare-hex VerifyArtefact). **Unblocks `23STORE-F3`.**

GOTCHA: a BUILDER-lane row can require reviewer work FIRST when the builder-only fix would red a frozen gate —
engage the gate re-authoring by execution (don't leave it parked on the lane label). Supersedes
[[l24-build-blocked-operator-f4-gate-contradiction]] as the F4 state. L2.4 still gated-unbuilt
([[l24-injection-seam-gated]]); F3 blocked on F4; 23META-M1 + 24L24-P1 §6 OPERATOR.
