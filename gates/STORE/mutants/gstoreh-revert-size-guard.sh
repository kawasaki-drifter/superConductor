#!/usr/bin/env sh
# MUTANT (G-STOREh) — revert the Size()>0 guard so a zero-byte named blob reads Available again.
#
# 23GATE-F1 (measured at HEAD 84f0d1a): a manifest naming a present-but-ZERO-BYTE blob read
# Available==true, because Available's per-blob check was a bare os.Stat that sees the directory
# entry, not content (docs/04 #6, one level below G-STOREf's blobless-manifest guard). The builder's
# remediation captured os.Stat's FileInfo and added `|| info.Size() == 0` on the same one loadManifest
# path — no hash, no format branch. G-STOREh observes the effect on the routing oracle: a manifest
# naming a present-but-empty blob must NOT be Available.
#
# This mutant is the exact realistic regression the reopen row named: someone "reverting" the Size()>0
# addition (or never having it), leaving the bare presence stat. It drops `info.Size() == 0` AND
# reverts `info, err :=` back to `_, err :=` in ONE mutation, so `info` does not become an unused
# variable — the mutant reds because the GATE observes the effect (a zero-byte shard reads Available),
# NOT because the package fails to compile (docs/04 #3 — a compile-red mutant proves nothing about the
# gate). It leaves the err != nil presence check intact, so G-STOREe (a MISSING blob fails closed)
# stays green and G-STOREd (present-but-corrupt stays Available) stays green — only the zero-byte
# content-presence teeth are removed, exactly what G-STOREh guards.
set -eu

# RE-EXPRESSED at the 24SEC-2 acceptance (2026-07-31), INTENT UNCHANGED. blobPath now returns
# (string, error) — the containment half of 24SEC-2 — so `os.Stat(s.blobPath(b.Digest))` no longer
# exists as a line and this mutant had ROTTED (--verify-applies: "the Size()>0 guard is still present").
# The target is now the two-line stat that follows the derivation.
#
# RE-EXPRESSED AGAIN at the 24SEC-3 acceptance (2026-07-31), INTENT UNCHANGED, and the SHAPE of the
# re-expression is the point. 24SEC-3 replaced Available's inline derive-then-`os.Stat` block with a call
# to `statBlob`, which asks ONE question — what OBJECT is at this name — and the size clause stayed
# exactly where it was, byte-identical, BESIDE it. So this mutant is now a two-line target again and it
# is a NARROWER one than before: it removes the size clause and NOTHING ELSE. `statBlob` survives the
# mutation, which is deliberate and is builder r21's law from the other side — the sibling guard is left
# standing so the RED attributes to G-STOREh alone and not to G-STOREn, whose property (a link at a blob
# name) this mutation does not touch. MEASURED at this acceptance: G-STOREn stays green under it.
#
# `_, err := s.statBlob(...)` uses `:=` and not `=`, the opposite of the previous expression's note, and
# the reason is the block it now sits in: the derivation that declared `err` in the loop body is gone
# (it moved into statBlob), so `err` is NEW in this scope and `=` would not compile. A compile-red mutant
# proves nothing about the gate (docs/04 #3), so the operator is checked below by building the tree.
perl -0pi -e 's/\t\tinfo, err := s\.statBlob\(b\.Digest\)\n\t\tif err != nil \|\| info\.Size\(\) == 0 \{/\t\t_, err := s.statBlob(b.Digest)\n\t\tif err != nil {/' services/inference/ollama_store.go

# Verify against CODE (docs/04 #5): the Size()>0 guard must be gone AND the bare-presence form restored.
# Comments are not evidence — grep the actual predicate.
if grep -q 'info.Size() == 0' services/inference/ollama_store.go; then
    echo "gstoreh: the Size()>0 guard is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -q '_, err := s.statBlob(b.Digest)' services/inference/ollama_store.go; then
    echo "gstoreh: the bare-presence form was not restored — mutation did not apply" >&2
    exit 1
fi
# AND THE SIBLING MUST STILL STAND. This mutant removes the size clause ONLY; if it also removed the
# entry-KIND question it would red G-STOREn as well and the RED would no longer attribute to G-STOREh.
# Under defence in depth the mutant's unit is the INVARIANT, not the line (REVIEW-F-r13-1 §, docs/04 #6).
if ! sed -n '/^func (s \*OllamaStore) Available(/,/^}/p' services/inference/ollama_store.go | grep -q 's.statBlob(b.Digest)'; then
    echo "gstoreh: over-applied — Available no longer asks statBlob what the object IS; that is" >&2
    echo "         G-STOREn's property and this mutant must leave it standing" >&2
    exit 1
fi
if ! grep -q 'if !info.Mode().IsRegular() {' services/inference/ollama_store.go; then
    echo "gstoreh: over-applied — statBlob's entry-kind refusal (24SEC-3, G-STOREn) was disturbed" >&2
    exit 1
fi
# A compile-red mutant proves nothing about the gate (docs/04 #3) — so prove the tree still builds.
if ! buildout=$(go build ./... 2>&1); then
    echo "gstoreh: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
