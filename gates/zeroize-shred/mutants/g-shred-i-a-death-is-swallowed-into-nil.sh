#!/usr/bin/env sh
# MUTANT for G-SHRED-i (a half that DIES is a SURVIVOR, with the cause the operator can act on — 24STAGE-P5).
# The builder's defect class 10: "a death swallowed into nil".
#
# THE DEFECT: the panic is caught and thrown away. `recover()` runs, the process survives, every half after
# the dying one is still attempted, the report is still assembled — and the half that DIED is reported as one
# that succeeded and was then found still there, with NO CAUSE. This is the worst-shaped version of the fix
# rather than the absence of it, and it is the shape a "make it not crash" commit arrives in: a bare
# `defer func() { _ = recover() }()`.
#
# WHAT IT COSTS is the only instruction the operator gets. `makeslice: len out of range` over a named artefact
# is a remedy; "the provisioned staging corpus is still there" with no reason, on a box whose SE key was
# destroyed by the previous half, is a 500 they cannot act on — gates/zeroize-shred/CONTRACT.md Forbidden #4,
# and the same defect one layer up as -25308 (locked keychain: unlock and retry) being indistinguishable from
# -34018 (missing entitlement: this binary can NEVER shred).
#
# EFFECT: the refusal no longer carries what killed the half -> G-SHRED-i RED.
set -eu

f="core/cryptoshred/cryptoshred.go"
[ -f "${f}" ] || { echo "mutant g-shred-i-swallow: ${f} missing" >&2; exit 1; }

anchor='			err = &deathError{name: name, stage: stage, value: r}'
if [ "$(grep -cxF "${anchor}" "${f}")" != "1" ]; then
    echo "mutant g-shred-i-swallow: attempt()'s recovery is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q			err = &deathError{name: name, stage: stage, value: r}\E#\t\t\terr = nil // MUTANT g-shred-i-swallow: the death is caught and DISCARDED — the half is reported with no cause#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-shred-i-swallow' "${f}" || { echo "mutant g-shred-i-swallow: marker not present after mutation" >&2; exit 1; }
if grep -qF 'err = &deathError{name: name, stage: stage, value: r}' "${f}"; then
    echo "mutant g-shred-i-swallow: the death is still converted into a cause — the mutation did not land." >&2
    exit 1
fi
# The recover itself must REMAIN: this mutant is about what is done with the death, not about catching it.
# Without this check it would be g-shred-i-destroy's mutation under a different name.
if ! grep -qF 'if r := recover(); r != nil {' "${f}"; then
    echo "mutant g-shred-i-swallow: over-applied — the recover itself was removed (that is g-shred-i-destroy)" >&2
    exit 1
fi
if ! grep -qF 'gone, err = false, &deathError{name: name, stage: "observation", value: r}' "${f}"; then
    echo "mutant g-shred-i-swallow: over-applied — the OBSERVATION's recovery was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-shred-i-swallow: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the line that converts a death into a cause:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "mutant g-shred-i-swallow: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-shred-i-swallow applied: a half that died is reported with no cause"
