#!/usr/bin/env sh
# MUTANT (G-RH-d, CLAUSE 3) — THE IN-FILE CONTROL LEAKS, AND THE GATE MUST SAY SO IN DIFFERENT WORDS.
#
# WHAT IT DOES. The reasoning client's NON-200 arm stops withholding: the host's reply body is formatted
# straight into the error. The transport-error arm — the one `24SPILL-P11` is about — is untouched.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is `24SPILL-P6`'s defect exactly, and it shipped for four rounds
# in this file: an operator debugging a 500 wants to see what the engine said, so the reply goes into the
# message. Pass 84 measured 1130 uncapped bytes of the corpus context arriving this way.
#
# **WHAT IT PROVES ABOUT THE GATE, AND IT IS NOT WHAT THE OTHER TWO PROVE.** `G-RH-d`'s finding is an
# EQUALITY: the well-formed reply is withheld and the malformed one is not, so the host chooses which side
# of the perimeter its bytes arrive on. That sentence is only meaningful while the WELL-FORMED side holds.
# Pass 84's law is that *a leak where the control ALSO leaks is a harness bug*, and clause 3 is that law
# written into the file so the equality cannot be misread as the narrower finding. This mutant breaks the
# control ONLY, and the gate must report it as the control direction — naming `G-RH-b`'s property and a
# different report — rather than as `24SPILL-P11`.
#
# **AND THIS IS THE ONE THAT CATCHES A GATE READING ITS OWN MATRIX WRONG.** A gate that simply counted
# "cells carrying the canary" would red here with the `24SPILL-P11` banner and send a builder to fix a line
# that is already correct. Clause 3 is the discrimination, and this mutant is the measurement of whether
# the discrimination is real or is a comment.
#
# EFFECT: G-RH-d RED on `the reasoning model's client` with `FAILED (the control direction) … leaked the
# host's bytes on the WELL-FORMED arm`, and the 24SPILL-P11 property banner does NOT fire (the malformed
# arms stay clean, because the transport arm still withholds). It also reds `G-RH-b`, which is expected and
# is exactly what the failure text tells the reader to go and read. RE-READ THE FAILING LINE.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "mutant grh-d-control: ${s} missing" >&2; exit 1; }

old='		return agent.Step{}, hostFailure(fmt.Sprintf("the engine host returned HTTP %d", resp.StatusCode), raw)'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-d-control: the reasoning client's non-200 arm no longer withholds via hostFailure —" >&2
    echo "  this mutant has ROTTED. DO NOT re-point its grep: the mutation is 'the WELL-FORMED reply's" >&2
    echo "  bytes reach the error', and it must be re-derived against whatever arm now handles a" >&2
    echo "  well-formed non-200 reply — because that is the arm G-RH-d's in-file control drives." >&2
    exit 1
fi

new='		// MUTANT grh-d-control: an operator debugging a 500 needs to see what the engine actually said.
		return agent.Step{}, fmt.Errorf("inference: the engine host returned HTTP %d: %s", resp.StatusCode, raw)'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-d-control: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-d-control' "${s}" || { echo "mutant grh-d-control: marker absent" >&2; exit 1; }
grep -qF 'fmt.Errorf("inference: the engine host returned HTTP %d: %s", resp.StatusCode, raw)' "${s}" || {
    echo "mutant grh-d-control: the disclosure was not installed" >&2; exit 1; }
# THE TRANSPORT ARM MUST SURVIVE UNTOUCHED, AND THIS IS THE WHOLE POINT OF THE MUTANT. If the withholding
# at the CALL had gone too, the malformed arms would leak, the 24SPILL-P11 property banner would fire, and
# the red would no longer isolate clause 3 from the property.
grep -qF 'transportFailure(ctx, m.provider.endpoint, err)' "${s}" || {
    echo "mutant grh-d-control: the withholding at the CALL is gone — the RED would be the property clause" >&2
    echo "  and not the control direction. Re-derive." >&2; exit 1; }
# THE ORDERING, MEASURED RATHER THAN GREPPED (r51). The disclosure must land AFTER the response exists; if
# it had landed above client.Do the host would never be reached and clause 1's INCONCLUSIVE would fire.
do_line="$(grep -nF 'resp, err := m.provider.client.Do(req)' "${s}" | head -1 | cut -d: -f1)"
leak_line="$(grep -nF 'fmt.Errorf("inference: the engine host returned HTTP %d: %s"' "${s}" | head -1 | cut -d: -f1)"
if [ -z "${do_line}" ] || [ -z "${leak_line}" ] || [ "${leak_line}" -le "${do_line}" ]; then
    echo "mutant grh-d-control: the disclosure did not land AFTER the outbound call (Do at ${do_line:-?}," >&2
    echo "  leak at ${leak_line:-?}). The host must be REACHED for this to measure clause 3." >&2
    exit 1
fi

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant grh-d-control: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/guard/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-d-control: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-d-control: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-d-control: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-d-control: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-d-control applied: G-RH-d's in-file control now leaks on the WELL-FORMED arm"
