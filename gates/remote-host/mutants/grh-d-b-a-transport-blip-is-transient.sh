#!/usr/bin/env sh
# MUTANT (G-RH-d, CLAUSE 2) — THE CHEAPEST GREEN ON THIS PROPERTY IS SILENCE, AND HERE IT IS AGAIN.
#
# WHAT IT DOES. The reasoning client's transport-error arm stops returning an error at all: an empty
# `agent.Step`, `nil`.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is the ordinary shape of swallowing a transient. A connection
# reset while an engine is loading weights, a socket closed by a proxy, a reply the parser could not
# read — *"return an empty turn and let the agent loop retry"* is a repair someone writes on a Friday, and
# unlike `grh-b-silence` (which swallows a 500 the host DELIBERATELY sent) this one swallows the failure
# class that genuinely IS transient most of the time. That is what makes it the more tempting version.
#
# **AND IT IS THIS GATE'S CHEAPEST GREEN.** `G-RH-d`'s property is "no byte the host sent is in what the
# appliance says about the host". An appliance that says NOTHING satisfies that perfectly and for free —
# and here it is worse than in `G-RH-b`, because the failure being swallowed is one where the appliance has
# no reply at all: the operator is told a turn completed when nothing was ever read from the engine.
# `docs/00` §3 is that the system reports its own truth.
#
# WHY IT IS A SEPARATE MUTANT. `grh-d-response` reds the PROPERTY clause; `grh-d-control` reds clause 3.
# This one leaves the property clause perfectly clean — there is no error, so there is nothing to leak —
# and reds ONLY clause 2. A gate with N perturbable clauses needs N mutants; a pass in which every mutant
# reds the same clause has certified one clause N times.
#
# EFFECT: G-RH-d RED on `the reasoning model's client` on all three arms (both malformed and the
# well-formed one, since all three take the transport-error path only when the parse fails — the
# well-formed arm does NOT, so it is 2 cells) with `FAILED (the silence direction) … returned NO ERROR`.
# The leak matrix stays clean on every cell. RE-READ THE FAILING LINE — a red on the property clause here
# would mean this mutant did something other than what it says.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "mutant grh-d-silence: ${s} missing" >&2; exit 1; }

old='		return agent.Step{}, transportFailure(ctx, m.provider.endpoint, err)'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-d-silence: the reasoning client's transport-error arm no longer returns" >&2
    echo "  transportFailure — this mutant has ROTTED. DO NOT re-point its grep: the mutation is 'the" >&2
    echo "  appliance stops saying the exchange failed', which has to be re-derived against whatever arm" >&2
    echo "  now reports a failure of the CALL (as distinct from a failure the host described in a reply)." >&2
    exit 1
fi

new='		// MUTANT grh-d-silence: an engine loading weights drops connections for the first few seconds
		// after a boot. Treat an unreadable exchange as transient — an empty turn, and the loop retries.
		return agent.Step{}, nil'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-d-silence: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-d-silence' "${s}" || { echo "mutant grh-d-silence: marker absent" >&2; exit 1; }
grep -qxF '		return agent.Step{}, nil' "${s}" || {
    echo "mutant grh-d-silence: the silent return was not installed" >&2; exit 1; }
if grep -qF 'transportFailure(ctx, m.provider.endpoint, err)' "${s}"; then
    echo "mutant grh-d-silence: the transport-error arm still reports — the mutation did not take" >&2
    exit 1
fi
# THE WITHHOLDING MUST SURVIVE EVERYWHERE ELSE. This mutant's claim is that SILENCE ALONE loses the gate;
# if it had also removed a withholding, the RED could be the property clause and the claim unproven.
if [ "$(grep -cF 'hostFailure(' "${s}")" -lt "3" ]; then
    echo "mutant grh-d-silence: the response path lost its withholding — the RED would no longer isolate" >&2
    echo "  clause 2" >&2; exit 1
fi
# AND THE CONTROL CLIENT MUST STILL SPEAK. If the guard's client had gone silent too, every cell would be
# error-free and clause 2 would fire six times, which is a different measurement.
grep -qF 'transportFailure(ctx, g.baseURL, err)' services/guard/content_ollama.go || {
    echo "mutant grh-d-silence: the CONTROL client no longer withholds at the call — this mutant would no" >&2
    echo "  longer isolate one client" >&2; exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant grh-d-silence: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/guard/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-d-silence: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-d-silence: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-d-silence: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-d-silence: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-d-silence applied: an unreadable exchange with the engine is now reported to nobody"
