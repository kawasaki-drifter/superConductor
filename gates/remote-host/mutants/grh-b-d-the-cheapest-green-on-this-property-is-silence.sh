#!/usr/bin/env sh
# MUTANT (G-RH-b, CLAUSE 2) — THE CHEAPEST GREEN AVAILABLE ON THIS PROPERTY IS SILENCE, AND HERE IT IS.
#
# WHAT IT DOES. The non-200 arm stops returning an error at all: an empty `agent.Step`, `nil`.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is the ordinary shape of swallowing a transient: an engine still
# loading weights answers `500` for the first few seconds after a boot, so *"return an empty turn and let
# the agent loop decide"* is a repair someone writes on a Friday and it makes the appliance feel more
# robust. What it actually does is make the appliance UNABLE TO SAY THAT THE HOST FAILED — `docs/00` §3 is
# that the system reports its own truth, and a verb that completes having been told nothing by the engine
# is the timestamp-lie shape at the operational level.
#
# **AND IT IS THIS GATE'S CHEAPEST GREEN, WHICH IS THE WHOLE REASON CLAUSE 2 EXISTS.** `G-RH-b`'s property
# is "no byte the host sent is in what the appliance says". An appliance that says NOTHING satisfies that
# perfectly and for free. Every disclosure gate in this tree has this hole available to it, and the only
# defence is a clause that demands the failure still be reported — the second half that makes the first
# half mean anything. This mutant is the measurement of whether `G-RH-b` has that half or merely claims it.
#
# WHY IT IS A SEPARATE MUTANT AND NOT A VARIANT OF THE OTHERS. `grh-b-cap`, `grh-b-unwrap` and
# `grh-b-errfield` all red the PROPERTY clause. This one leaves the property clause perfectly clean — there
# is no error, so there is nothing to leak — and reds ONLY clause 2. Two clauses, two mutants: a gate with
# N perturbable clauses needs N of them, and a pass in which every mutant reds the same clause has
# certified one clause N times.
#
# EFFECT: G-RH-b RED on `the reasoning model's client` / `the host answers non-200 and restates the
# request` with "returned NO ERROR at all"; the leak matrix stays clean on every cell, and the failing line
# is the silence direction. RE-READ THE FAILING LINE — a RED here for the leak reason would mean this
# mutant did something other than what it says.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "mutant grh-b-silence: ${s} missing" >&2; exit 1; }

old='		return agent.Step{}, hostFailure(fmt.Sprintf("the engine host returned HTTP %d", resp.StatusCode), raw)'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-b-silence: the non-200 arm no longer returns an error built from the status — this" >&2
    echo "  mutant has ROTTED. DO NOT re-point its grep: the mutation is 'the appliance stops saying the" >&2
    echo "  host failed', which has to be re-derived against whatever arm now reports a host failure." >&2
    exit 1
fi

new='		// MUTANT grh-b-silence: an engine still loading weights answers 500 for the first few seconds
		// after a boot. Treat it as transient — an empty turn, and the agent loop decides.
		return agent.Step{}, nil'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-b-silence: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-b-silence' "${s}" || { echo "mutant grh-b-silence: marker absent" >&2; exit 1; }
grep -qxF '		return agent.Step{}, nil' "${s}" || {
    echo "mutant grh-b-silence: the silent return was not installed" >&2; exit 1; }
# THE WITHHOLDING MUST SURVIVE ON THE OTHER ARMS. This mutant's claim is that SILENCE ALONE loses the gate;
# if it had also removed the withholding elsewhere, the RED could be the leak clause and the claim unproven.
grep -qF 'hostFailure("the engine host'"'"'s reply is not the JSON this layer asked for", raw)' "${s}" || {
    echo "mutant grh-b-silence: the decode arm lost its withholding — the RED would no longer isolate" >&2
    echo "  clause 2" >&2; exit 1; }
grep -qF 'hostFailure("the engine host reported an error", []byte(cr.Error.Message))' "${s}" || {
    echo "mutant grh-b-silence: the 200/error-field arm lost its withholding — the RED would no longer" >&2
    echo "  isolate clause 2" >&2; exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant grh-b-silence: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/guard/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-b-silence: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-b-silence: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-b-silence: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-b-silence: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-b-silence applied: a non-200 from the engine is now reported to nobody"
