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

# add(scratchDir) seeds the writable set; append add("/") so the whole filesystem becomes writable.
perl -i -pe 's/\Qadd(scratchDir)\E/add(scratchDir); add("\/")/' "${target}"

# Verify against CODE (docs/04 #5).
if ! grep -q 'add("/")' "${target}"; then
    echo "g12b: the widen-write substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
