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
# The target is now the two-line stat that follows the derivation. Note `_, err = os.Stat(path)` uses
# plain `=`, not `:=`: `err` is already declared by the blobPath derivation above it and `_` is not a
# new variable, so `:=` would be a compile error — and a compile-red mutant proves nothing (docs/04 #3).
perl -0pi -e 's/\t\tinfo, err := os\.Stat\(path\)\n\t\tif err != nil \|\| info\.Size\(\) == 0 \{/\t\t_, err = os.Stat(path)\n\t\tif err != nil {/' services/inference/ollama_store.go

# Verify against CODE (docs/04 #5): the Size()>0 guard must be gone AND the bare-stat form restored.
# Comments are not evidence — grep the actual predicate.
if grep -q 'info.Size() == 0' services/inference/ollama_store.go; then
    echo "gstoreh: the Size()>0 guard is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -q '_, err = os.Stat(path)' services/inference/ollama_store.go; then
    echo "gstoreh: the bare-stat presence form was not restored — mutation did not apply" >&2
    exit 1
fi
exit 0
