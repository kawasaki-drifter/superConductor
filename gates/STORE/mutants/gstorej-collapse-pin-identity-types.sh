#!/usr/bin/env sh
# MUTANT (G-STOREj) — collapse the pin/identity type distinction back into one type.
#
# 23STORE-F5: LoadoutPin (the operator's bare-hex attestation VerifyArtefact wants) and ManifestDigest
# (the "sha256:"+hex identity Resolve COMPUTES) are DISTINCT named types, so the natural mis-wire
# `VerifyArtefact(tag, Resolve(tag).ManifestDigest)` — feeding a computed prefixed identity where a
# bare-hex attestation is wanted (23STORE-F4/F5, a fail-closed-on-every-real-loadout runtime bug) — is
# a COMPILE ERROR the compiler refuses. That "make the mismatch impossible to write" is the operator's
# F5 decision.
#
# This mutant reverts the distinction the cheapest way a real regression would: it makes ManifestDigest
# a type ALIAS for LoadoutPin (`type ManifestDigest = LoadoutPin`). An alias is NOT a distinct type — it
# is the same type under another name — so `a.ManifestDigest` (now a LoadoutPin) is assignable straight
# into VerifyArtefact(pin LoadoutPin), and the mis-wire compiles again. This is a plausible ship: a
# developer "simplifying" the two same-underlying-string types into one alias silently re-opens the
# whole class of bug F5 closed. Product `go build ./...` stays clean (both are `string` underneath, and
# the alias converts identically), so G-STOREj reds because its `witness/miswire` NOW BUILDS — the EFFECT
# it guards — not because the package fails to compile (docs/04 #3, a compile-red mutant proves nothing).
#
# G-STOREj must red: its anti-vacuous half (witness/correct, a genuine LoadoutPin) still builds, and its
# negative half (witness/miswire, Resolve(tag).ManifestDigest) — which MUST NOT build — now DOES,
# tripping the `if built { t.Fatal }`.
set -eu

f=services/inference/ollama_store.go

perl -0pi -e 's/^type ManifestDigest string$/type ManifestDigest = LoadoutPin/m' "$f"

# Verify against CODE (docs/04 #5): the distinct-type decl must be gone, replaced by the alias. Comments
# are not evidence — grep the actual declaration.
if grep -qE '^type ManifestDigest string$' "$f"; then
    echo "gstorej: ManifestDigest is still a distinct named type — mutation did not apply" >&2
    exit 1
fi
if ! grep -qE '^type ManifestDigest = LoadoutPin$' "$f"; then
    echo "gstorej: the alias collapse was not written — mutation did not apply" >&2
    exit 1
fi
exit 0
