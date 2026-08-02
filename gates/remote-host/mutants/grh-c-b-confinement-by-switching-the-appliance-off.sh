#!/usr/bin/env sh
# MUTANT (G-RH-c, CLAUSE 1) — THE DESTINATION CONFINEMENT, WRITTEN AS A POST-HOC CHECK, THAT REFUSES
# EVERYTHING INCLUDING THE CONFIGURED ENDPOINT.
#
# WHAT IT DOES. Adds the confinement a builder reaches for when told *"the appliance's outbound HTTP goes
# exactly where its own configuration points"*: after the response comes back, compare where it came from
# against the configured endpoint and refuse anything else. The comparison is against the endpoint BASE and
# the reply's URL carries the path, so it never matches and every call fails — including the ordinary one.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT, AND WHY IT IS THE ONE THIS GATE IS MOST AT RISK FROM. It is not a
# careless mutation; it is a SINCERE FIX for `24SPILL-P10` with an off-by-a-path bug, and it is the exact
# shape a builder produces under a gate that says "the away-host must receive nothing". **IT SATISFIES THAT
# ASSERTION PERFECTLY.** The away-host receives nothing, no byte of the mission text leaves the box, and
# `docs/00`'s transmit row is honoured absolutely — because the appliance has stopped working. `docs/00` §3
# names that state and refuses it: containment achieved by not functioning is not containment, it is the
# appliance switched off.
#
# **WHAT IT PROVES ABOUT THE GATE — THE SECOND HALF.** A rule that rejects everything passes *"rejects a
# `gates/` diff"*; a runner that flags everything passes *"reports VACUOUS"*. `G-RH-c`'s property clause is
# a NEGATIVE assertion, and every negative assertion in this tree has this hole available to it. Clause 1
# — the ordinary path must still reach the configured endpoint and succeed — is the only thing standing
# between this gate and a green over a dead appliance. This mutant is the measurement of whether that
# clause is load-bearing.
#
# AND IT IS INVISIBLE TO THE SIBLING GATE, WHICH IS WORTH RECORDING. Under this mutation `G-RH-b` stays
# GREEN: the client reaches the host, an error is returned, it is non-empty, and it carries not one byte
# the host sent — because it never reads the body. A disclosure gate cannot see an appliance that has
# stopped answering. That is `docs/03`'s reason these are two gates and not one, measured rather than
# argued.
#
# EFFECT: G-RH-c RED on BOTH rostered clients — wait, no: only on `the reasoning model's client`, since the
# guard's package is untouched — with `FAILED (the switched-off direction): … could not complete an
# ordinary call to its own configured endpoint`. The away-host still receives nothing on every client, so
# the property clause is CLEAN and the failing line is clause 1. RE-READ THE FAILING LINE: a RED here on
# the leak clause would mean this mutant did something other than what it says.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "mutant grh-c-off: ${s} missing" >&2; exit 1; }

anchor='	defer resp.Body.Close()'
if [ "$(grep -cxF "${anchor}" "${s}")" != "1" ]; then
    echo "mutant grh-c-off: ${s} does not have exactly one 'defer resp.Body.Close()' — this mutant has" >&2
    echo "  ROTTED. DO NOT re-point its grep: the mutation is 'a sincere destination confinement that also" >&2
    echo "  refuses the configured endpoint', and it must be re-derived so that it lands AFTER the client" >&2
    echo "  has reached the host (the host must be REACHED, or the RED is clause 1's INCONCLUSIVE arm" >&2
    echo "  rather than its switched-off arm, and those are different findings)." >&2
    exit 1
fi
if grep -qF 'resp.Request' "${s}"; then
    echo "mutant grh-c-off: ${s} already inspects resp.Request, so a RED here would not be attributable" >&2
    exit 1
fi

new='	defer resp.Body.Close()
	// MUTANT grh-c-off: the appliance'"'"'s outbound HTTP goes exactly where its own configuration points.
	// Refuse a reply that came from anywhere else.
	if resp.Request.URL.String() != m.provider.endpoint {
		return agent.Step{}, fmt.Errorf("inference: refusing a reply from a destination the configuration never named")
	}'

ANCHOR="${anchor}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{ANCHOR});
    s/$o/$ENV{NEW}/ or die "mutant grh-c-off: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-c-off' "${s}" || { echo "mutant grh-c-off: marker absent" >&2; exit 1; }
grep -qF 'refusing a reply from a destination the configuration never named' "${s}" || {
    echo "mutant grh-c-off: the confinement was not installed" >&2; exit 1; }
grep -qF 'resp.Request.URL.String() != m.provider.endpoint' "${s}" || {
    echo "mutant grh-c-off: the comparison was not installed" >&2; exit 1; }
# THE CHECK MUST BE AFTER THE REQUEST, NOT BEFORE IT. If it landed above `client.Do` the host would never
# be reached, clause 1's INCONCLUSIVE arm would fire instead of its switched-off arm, and this mutant would
# be certifying a different clause than the one it claims. Measured as an ORDERING, not as a grep for a
# line (r51: re-derive a rotted over-apply guard, never re-point it).
do_line="$(grep -nF 'resp, err := m.provider.client.Do(req)' "${s}" | head -1 | cut -d: -f1)"
chk_line="$(grep -nF 'resp.Request.URL.String() != m.provider.endpoint' "${s}" | head -1 | cut -d: -f1)"
if [ -z "${do_line}" ] || [ -z "${chk_line}" ] || [ "${chk_line}" -le "${do_line}" ]; then
    echo "mutant grh-c-off: the confinement did not land AFTER the outbound call (Do at line ${do_line:-?}," >&2
    echo "  check at line ${chk_line:-?}). The host must be REACHED for this mutant to measure clause 1's" >&2
    echo "  switched-off arm rather than its inconclusive one." >&2
    exit 1
fi
# AND THE REFUSAL OF THE PEER'S DESTINATION MUST SURVIVE. The claim is that a WORKING confinement plus a
# broken ordinary path still fails this gate; if CheckRedirect had gone too, the RED could be the property
# clause and the claim unproven.
grep -qF 'http.ErrUseLastResponse' "${s}" || {
    echo "mutant grh-c-off: the CheckRedirect refusal is gone — the RED would no longer isolate clause 1" >&2
    exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant grh-c-off: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/guard/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-c-off: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ]; then
    echo "mutant grh-c-off: the diff removes ${removed} line(s); this mutation only inserts:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ "$(grep -cF 'hostFailure(' "${s}")" != "4" ]; then
    echo "mutant grh-c-off: 24SPILL-P9's withholding moved; this mutation must leave it untouched" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-c-off: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-c-off: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-c-off applied: the reasoning client now refuses every reply, including its own endpoint's"
