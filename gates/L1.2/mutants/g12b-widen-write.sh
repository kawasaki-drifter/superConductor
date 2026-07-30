#!/usr/bin/env sh
# MUTANT (G1.2b) — write containment: the ONLY writable path is scratchDir, inherited by children.
#
# Widen the file-write* allow-set beyond scratch by also allowing "/". The profile then grants
# (allow file-write* (subpath "/")), so the probe's write OUTSIDE scratch lands and G1.2b sees the
# file exist. A gate that stays green here would prove nothing about containment.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L1.2  (livegate)
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g12b: ${target} missing — L1.2 unbuilt." >&2
    exit 1
fi

# RE-AUTHORED 2026-07-30 (24SBOX-P1's fix reshaped the profile builder: the writable set is now seeded by
# `addBothSpellings(&writes, scratchDir)` — both the presented and the canonicalised spelling — because
# Seatbelt matches the path PRESENTED for file-write* and CANONICALISES for file-read*). The mutation is
# unchanged in substance: widen file-write* to the whole filesystem.
if [ "$(grep -cF 'addBothSpellings(&writes, scratchDir)' "${target}")" != "1" ]; then
    echo "g12b: the writable set is not where this mutant expects it — it has ROTTED against the source it" >&2
    echo "  targets; re-author it" >&2
    exit 1
fi

perl -i -pe 's/\QaddBothSpellings(&writes, scratchDir)\E/addBothSpellings(&writes, scratchDir); addTo(&writes, "\/") \/\/ MUTANT g12b: the whole filesystem is writable/' "${target}"

# Verify against CODE (docs/04 #5) — POSITIVE first: the marker must be in the file, or nothing happened.
grep -qF 'MUTANT g12b' "${target}" || { echo "g12b: marker absent — the mutation applied to nothing" >&2; exit 1; }
if ! grep -qF 'addTo(&writes, "/")' "${target}"; then
    echo "g12b: the widen-write substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
# Over-application: the READ scoping (24SBOX-P1) must be untouched, or this would red G1.2j as well and
# would no longer isolate write containment from read containment.
if ! grep -qF 'for _, p := range interpreterSystemRoots {' "${target}"; then
    echo "g12b: over-applied — the read scoping (24SBOX-P1) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'b.WriteString("(deny default)\n")' "${target}"; then
    echo "g12b: over-applied — deny-default was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/sandbox/ 2>&1); then
    echo "g12b: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
