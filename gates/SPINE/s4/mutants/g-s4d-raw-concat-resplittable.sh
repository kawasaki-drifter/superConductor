#!/usr/bin/env sh
# MUTANT (G-S4d) — LENGTH DELIMITING dropped: appendField emits a raw concatenation.
#
# The classic signing-scheme bug. appendField still COMPUTES the 8-byte length prefix (so `n` and the
# `binary` import stay used and the package compiles) but no longer EMITS it — fields are appended
# raw. Now the field boundaries can be re-split: gate="a",payload="bc" and gate="ab",payload="c"
# both encode to scheme‖"abc"‖nonce and collide, so an attacker who controls one field forges
# another. G-S4d must go RED. Domain separation, payload and nonce binding still hold for
# non-re-split inputs (different gate/payload/nonce strings still differ), so G-S4a/b/c stay green.
#
# This isolates the effect rather than reddening via a build break: keeping `n`/`binary` used means
# only the re-split-collision test can see the mutation.
#
# Verified against CODE: the `dst = append(dst, n[:]...)` length-prefix emission is deleted from
# appendField; the `dst = append(dst, field...)` payload emission and the PutUint64 that keeps `n`
# used both remain.
set -eu

perl -0pi -e 's/\tdst = append\(dst, n\[:\]\.\.\.\)\n//' core/auth/auth.go

if grep -qF 'dst = append(dst, n[:]...)' core/auth/auth.go; then
    echo "g-s4d: the length prefix is still emitted — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'dst = append(dst, field...)' core/auth/auth.go; then
    echo "g-s4d: appendField field-emission not found — wrong file or code moved, refusing" >&2
    exit 1
fi
if ! grep -qF 'binary.BigEndian.PutUint64(n[:]' core/auth/auth.go; then
    echo "g-s4d: PutUint64 gone — n/binary would be unused and the package would fail to compile" >&2
    exit 1
fi
exit 0
