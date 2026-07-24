#!/usr/bin/env sh
# MUTANT (G-LVa, serve / anti-vacuous half) — the wired verify seam REFUSES the genuine artefact.
#
# G-LVa asserts the load path both REFUSES an in-place-corrupted blob AND SERVES the genuine one. The
# serve half is what stops a `verify` seam that refuses EVERYTHING from passing vacuously. This mutant
# makes the seam refuse everything by reintroducing 23STORE-F4 verbatim: VerifyArtefact compares
# `"sha256:" + hashBytes(raw)` against string(pin), which is BARE hex (provision-loadout.sh's
# hexdigest(), the form Entry.Digest / router.Serve already share). Every real loadout then fails closed
# on two identical-looking hex strings that differ only by the prefix.
#
# 23STORE-F5 re-typed VerifyArtefact's parameter from `pinnedManifestDigest string` to `pin LoadoutPin`
# and the compare from `got != pinnedManifestDigest` to `got != string(pin)`; this mutant is re-expressed
# against that re-typed surface (reviewer owe, REVIEW-23STORE-F5-gate.md).
#
# This is exactly the latent defect OPEN-FINDINGS 23STORE-F4 named — "it bites the instant 23STORE-F3
# wires it." Before F3 the prefix mismatch was invisible (VerifyArtefact had no caller); the wiring makes
# it bite, and this gate is where it surfaces. EFFECT the gate observes: NewVerifying's GENUINE serve is
# refused (the manifest-identity leg of step (2) fails on the genuine artefact) — G-LVa's first assertion
# ("genuine artefact refused by the load path") fires. G-LVb (router.New) never calls VerifyArtefact, so
# it stays green; the mutant is surgical to G-LVa's serve half.
set -eu

perl -0pi -e 's/if got := hashBytes\(raw\); got != string\(pin\) \{/if got := "sha256:" + hashBytes(raw); got != string(pin) {/' services/inference/ollama_store.go

# Verify against CODE (docs/04 #5): the manifest-identity compare must now prepend "sha256:".
if ! grep -q 'if got := "sha256:" + hashBytes(raw); got != string(pin) {' services/inference/ollama_store.go; then
    echo "glva: the 23STORE-F4 prefix was not reintroduced into VerifyArtefact — mutation did not apply" >&2
    exit 1
fi
exit 0
