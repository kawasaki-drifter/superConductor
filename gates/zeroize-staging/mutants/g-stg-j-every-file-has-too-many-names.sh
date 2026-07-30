#!/usr/bin/env sh
# MUTANT for G-STG-j's ANTI-VACUITY CONTROL (an ordinary staging directory still shreds clean and reports nil).
#
# THE DEFECT: the containment bound is off by one — `names > 1` becomes `names >= 1` — so EVERY regular file
# under the staging directory is refused, nothing is ever destroyed, and every zeroize and every boot reports a
# staging directory it could not certify. This is the too-strong direction, and on this appliance it is not the
# smaller failure: docs/00 §3 is "one zeroize renders the whole workspace unrecoverable", and an appliance that
# can never complete a zeroize is 24STAGE-P1's outcome reached deliberately (CONTRACT.md §7's anti-vacuity
# clause, and §5's obligation-3 sentence about a shred that is too strong).
#
# It is the cheapest possible way to pass the finding's own half — refuse everything and no hard link is ever
# followed — which is exactly why the control exists in the same gate file. This project has now measured the
# too-strong direction three times (24STAGE-P3's second effect overwrote 83 bytes of the operator's notes;
# 24SWEEP-P3 detached a live mission's scratch), and each time the gate that saw it was the anti-vacuity half.
#
# An off-by-one on a link count is also the most ordinary bug in this file: a hard-link count of 1 is a file
# with ONE name, and reading `> 1` as "more than none" is a single keystroke.
#
# EFFECT: the ordinary staging directory (four single-named artefacts) is refused wholesale and
# cryptoshred.Shred returns non-nil -> G-STG-j's control subtest RED.
set -eu

f="services/knowledge/staging_shred.go"
[ -f "${f}" ] || { echo "mutant g-stg-j: ${f} missing" >&2; exit 1; }

anchor='	if names > 1 {'
if ! grep -qxF "${anchor}" "${f}"; then
    echo "mutant g-stg-j-names: the link-count bound not found — the mutant has ROTTED against the source it" >&2
    echo "  targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	if names > 1 {\E#\t// MUTANT g-stg-j-names: the bound is off by one, so every regular file is refused and nothing is destroyed.\n\tif names >= 1 {#' "${f}"

# --- Verification, against CODE and by COUNT ------------------------------------------------------------
grep -qF 'MUTANT g-stg-j-names' "${f}" || { echo "mutant g-stg-j-names: marker not present after mutation" >&2; exit 1; }
if [ "$(grep -cxF '	if names >= 1 {' "${f}")" != "1" ]; then
    echo "mutant g-stg-j-names: the widened bound is not present exactly once — the mutation did not land." >&2
    exit 1
fi
if grep -qxF '	if names > 1 {' "${f}"; then
    echo "mutant g-stg-j-names: the original bound SURVIVES — the mutation did not land." >&2
    exit 1
fi
# The unreadable-count refusal is the OTHER half of this obligation and must be untouched, or this mutant
# reds the control for two reasons at once. It is the mutated function's own text, not another gate's subject.
if [ "$(grep -cF 'names, ok := hardLinkCount(info)' "${f}")" != "1" ]; then
    echo "mutant g-stg-j-names: the link-count read was disturbed — this mutant changes the BOUND only." >&2
    exit 1
fi
# GUARD THE DIFF: one line out, two in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-j-names: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the bound and adds a one-line marker comment:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-j-names: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-j-names applied: a file with one name has too many names, so nothing is ever destroyed"
