#!/usr/bin/env sh
# MUTANT for G-PEH-tally-a (24RETR-P21 Phase E harness, gates/phase-e-harness/CONTRACT.md §2).
#
# Swaps which counter a miss increments: a case the veto WRONGLY REFUSED (expected accept, got reject)
# increments FalseAccepted instead of FalseRefused, and vice versa. This is the exact "never conflated"
# failure the task named directly -- if this stays green, the harness's headline numbers (the ones the
# operator's go/no-go call reads) could be silently swapped between the two axes the campaign's whole
# safety framing depends on treating as DIFFERENT ("cliff recovery AND wrong-value safety").
set -eu

target=eval/phase2/gradelib/gradelib.go
[ -f "${target}" ] || { echo "g-peh-tally-a: ${target} missing" >&2; exit 1; }

if [ "$(grep -cF 'r.FalseRefused++' "${target}")" != "1" ] || [ "$(grep -cF 'r.FalseAccepted++' "${target}")" != "1" ]; then
    echo "g-peh-tally-a: the counter increments are not where this mutant expects them — ROTTED" >&2
    exit 1
fi

perl -0777 -pi -e 's/\t\t\tif wantAccept \{\n\t\t\t\tr\.FalseRefused\+\+\n\t\t\t\} else \{\n\t\t\t\tr\.FalseAccepted\+\+\n\t\t\t\}/\t\t\tif wantAccept {\n\t\t\t\tr.FalseAccepted++\n\t\t\t} else {\n\t\t\t\tr.FalseRefused++\n\t\t\t}/s' "${target}"

# --- Verify against CODE, never against a comment ---------------------------------------------------------
if [ "$(grep -cF 'r.FalseRefused++' "${target}")" != "1" ] || [ "$(grep -cF 'r.FalseAccepted++' "${target}")" != "1" ]; then
    echo "g-peh-tally-a: mutation did not land (increment lines missing or duplicated)" >&2
    exit 1
fi
# both increments must now be under the OPPOSITE branch condition than before: the "if wantAccept" branch
# must contain FalseAccepted++, and the "else" branch must contain FalseRefused++.
if ! perl -0777 -ne 'exit(1) unless /if wantAccept \{\n\t\t\t\tr\.FalseAccepted\+\+\n\t\t\t\} else \{\n\t\t\t\tr\.FalseRefused\+\+/' "${target}"; then
    echo "g-peh-tally-a: the increments were not actually swapped — mutation did not land as expected" >&2
    exit 1
fi

# --- Over-application guard: only the two increment targets changed, nothing else in the file -------------
if ! git diff --quiet HEAD -- ':!'"${target}"; then
    echo "g-peh-tally-a: over-applied — a file other than ${target} was modified" >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${target}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${added}" != "2" ] || [ "${removed}" != "2" ]; then
    echo "g-peh-tally-a: expected exactly 2 added / 2 removed lines (the two increment statements), got +${added}/-${removed}:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! grep -qF 'r.Correct++' "${target}"; then
    echo "g-peh-tally-a: over-applied — the Correct++ path was disturbed" >&2
    exit 1
fi
if ! grep -qF 'r.Misses = append(r.Misses,' "${target}"; then
    echo "g-peh-tally-a: over-applied — the Misses recording was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build -o /dev/null ./eval/phase2/gradelib/ 2>&1); then
    echo "g-peh-tally-a: mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-peh-tally-a applied: false-refused/false-accepted counters swapped — a wrongly-refused case now counts as false-accepted and vice versa"
