#!/usr/bin/env sh
# MUTANT (G-RH-b) — "`error.message` IS A FIELD OF THE SCHEMA *WE* ASKED FOR, NOT THE HOST'S RAW BODY."
#
# WHAT IT DOES. Leaves the non-200 arm and the decode arm exactly as the fix left them, and returns the
# host's `error.message` verbatim on the 200 arm.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT, AND WHY THIS DISTINCTION IS THE TEMPTING ONE. `Turn` sends
# `response_format: json_schema` and parses into `chatResponse`. It is genuinely true that `error.message`
# arrives through a field THIS LAYER DECLARED — unlike `raw`, which is whatever the socket produced — and
# the inference from that to "so it is our data, and safe" is one short step that a careful person makes.
# **IT IS WRONG BECAUSE THE SCHEMA CONSTRAINS THE SHAPE AND NOT THE CONTENT.** The host chooses every byte
# inside the string; the prover measured 1059 of them through a wholly successful `200`, and the row's own
# words are that *"this leg needs no HTTP error at all"*.
#
# WHAT IT PROVES ABOUT THE GATE — THE ARM-COMPLETENESS HALF. `24SPILL-P9`'s class is not "the error path";
# it is "every error this client composes out of the host's reply". A fix applied to the arm that LOOKS
# like a failure and not to the one that does not is the same mistake one level down from the one the whole
# unit exists to catch, and only an arm that drives a SUCCESSFUL response can see it. This mutant is the
# measurement of whether `G-RH-b`'s second arm is load-bearing or decorative: delete that arm and this
# mutation is invisible.
#
# EFFECT: G-RH-b RED on `the reasoning model's client` / `the host answers 200 with an error field that
# restates the request`, carrying `ZULU-RH-71` — ONE cell of six. The other two arms of the same client
# stay clean, which is what makes the matrix's per-cell reporting worth printing.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "mutant grh-b-errfield: ${s} missing" >&2; exit 1; }

old='		return agent.Step{}, hostFailure("the engine host reported an error", []byte(cr.Error.Message))'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-b-errfield: the 200/error-field arm no longer withholds cr.Error.Message verbatim —" >&2
    echo "  this mutant has ROTTED. DO NOT re-point its grep: the mutation is 'the arm that does not look" >&2
    echo "  like a failure is treated as ours', which has to be re-derived against whatever that arm now is." >&2
    exit 1
fi

new='		// MUTANT grh-b-errfield: error.message arrives through the json_schema THIS layer declared, so it
		// is a structured status line and not the host'"'"'s raw body. Safe to show the operator.
		return agent.Step{}, fmt.Errorf("inference: the engine host reported an error: %s", cr.Error.Message)'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-b-errfield: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-b-errfield' "${s}" || { echo "mutant grh-b-errfield: marker absent" >&2; exit 1; }
grep -qF 'the engine host reported an error: %s", cr.Error.Message' "${s}" || {
    echo "mutant grh-b-errfield: the leak was not installed" >&2; exit 1; }
# THE OTHER TWO ARMS MUST STILL WITHHOLD. If this had swept the whole function it would be a revert, and a
# revert cannot demonstrate that ONE arm is enough to lose the property.
grep -qF 'hostFailure(fmt.Sprintf("the engine host returned HTTP %d", resp.StatusCode), raw)' "${s}" || {
    echo "mutant grh-b-errfield: the non-200 arm also lost its withholding — this became a revert" >&2; exit 1; }
grep -qF 'hostFailure("the engine host'"'"'s reply is not the JSON this layer asked for", raw)' "${s}" || {
    echo "mutant grh-b-errfield: the decode arm also lost its withholding — this became a revert" >&2; exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant grh-b-errfield: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/guard/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-b-errfield: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-b-errfield: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-b-errfield: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-b-errfield: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-b-errfield applied: the 200/error-field arm returns the host's message verbatim"
