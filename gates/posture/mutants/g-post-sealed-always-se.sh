#!/usr/bin/env sh
# MUTANT for G-POST-sealed (booted with -mission-key-file set and -se-custody=false (forced PBKDF2)
# serves custody=="pbkdf2", never "se").
#
# THE DEFECT: the sealed branch's if/else on effectiveSECustody is collapsed to always report
# custody=="se", regardless of which mechanism actually sealed the store. This is the fabrication the
# CONTRACT exists to forbid: a box explicitly forced into PBKDF2 (-se-custody=false, the only mechanism
# this environment can exercise) would display Secure-Enclave custody on the rail/status strip — a
# materially stronger, false claim about what protects the data at rest. The cold/unsealed branch
# (main.go:860) is a separate assignment, untouched by this mutation, so G-POST-cold is unaffected.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/main.go"

if ! grep -qF 'if effectiveSECustody {' "${f}" || ! grep -qF 'custody = "pbkdf2"' "${f}"; then
  echo "mutant g-post-sealed-always-se: sealed-branch custody if/else not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\t\tif effectiveSECustody \{\n\t\t\tcustody = "se"\n\t\t\} else \{\n\t\t\tcustody = "pbkdf2"\n\t\t\}\n/\t\tcustody = "se"\n/' "${f}"

if grep -qF 'if effectiveSECustody {' "${f}"; then
  echo "mutant g-post-sealed-always-se: the effectiveSECustody if/else is still present — the mutation did not apply" >&2
  exit 1
fi
if grep -qF '		custody = "pbkdf2"' "${f}"; then
  echo "mutant g-post-sealed-always-se: a pbkdf2 assignment is still present in the sealed branch — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: the sealed branch now unconditionally reports custody==\"se\", regardless of effectiveSECustody"
