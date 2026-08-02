#!/usr/bin/env sh
# MUTANT (G-RH-f, THE PROPERTY — 24SPILL-P14 (2)) — THE ONE RESOLUTION IS STILL THE ONE RESOLUTION, AND
# ITS PRECEDENCE IS INVERTED.
#
# WHAT IT DOES. It REORDERS `cmd/scd/endpoint.go`'s `applianceEndpoint()`: the `OLLAMA_HOST` branch is
# consulted BEFORE the `SC_OLLAMA_ENDPOINT` branch. Nothing is deleted. Both names are still read, the
# adoption is still LOGGED, the normalisation is unchanged, `provision_ingest.go` still hands the resolved
# value down under the appliance's own name and still strips the alias from the child's environment, and
# `embed.py` still reads `SC_OLLAMA_ENDPOINT` and nothing else. b56's whole architecture is intact:
# **ONE endpoint, resolved ONCE, for every half.** It just resolves to the wrong one.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is the argument a reasonable person makes: *`OLLAMA_HOST` is
# Ollama's OWN variable, so if an operator has set it they mean it — the specific name should beat the
# generic one.* `endpoint.go`'s own comment concedes the case this serves ("a box whose Ollama is not on
# the default port — the case Ollama's own variable exists for"), and `H-b56-2` records that the fallback
# is a real cost the builder is not hiding. Precedence between two variables that both name the same thing
# is exactly the kind of line that gets flipped in review by someone who did not read the row.
#
# WHAT IT PROVES ABOUT THE GATE. That arm 4 measures WHICH HOST RECEIVED THE REQUEST when the appliance's
# own pin and the ambient alias disagree — not that the appliance has one resolution function, and not that
# the alias is logged. Under this mutation every structural claim b56 made is still literally true and
# every grep passes: one function, one call, one variable handed to the child. The mission corpus goes to
# the host the ambient environment named, with **NO ADVERSARY ANYWHERE**, and the run reports success.
#
# **AND THIS MUTANT IS ONLY WRITABLE BECAUSE OF r54's AMENDMENT, WHICH IS THE POINT WORTH RECORDING.** At
# r53 arms 0-3 configured the fake embed host through `OLLAMA_HOST` itself, so inverting the precedence
# would have left every arm pointed correctly and reded nothing here — the gate's own fixture ran on the
# knob under test. `H-b56-1` is that observation; the amendment is what makes this property mutable at all.
#
# EFFECT: G-RH-f RED on `SC_OLLAMA_ENDPOINT pins the engine and the ambient OLLAMA_HOST names somewhere
# else` with `FAILED (24SPILL-P14, the environment)` — the pinned host receives 0 requests, the drift host
# receives the request and its body, and the shipped route answers 2xx with a staged corpus. Arms 0-3 stay
# GREEN and are the in-file control: they set only the appliance's own pin, so the reordered function
# returns the same value it did before. The switched-off clause stays SILENT by construction (`H-b55-7`).
set -eu

s="cmd/scd/endpoint.go"
[ -f "${s}" ] || { echo "mutant grh-f-precedence: ${s} missing" >&2; exit 1; }

# --- PRECONDITIONS ------------------------------------------------------------------------------------
pin='	if ep := strings.TrimSpace(os.Getenv("SC_OLLAMA_ENDPOINT")); ep != "" {
		return ep
	}
'
if ! grep -qF 'if ep := strings.TrimSpace(os.Getenv("SC_OLLAMA_ENDPOINT")); ep != "" {' "${s}"; then
    echo "mutant grh-f-precedence: the appliance's pin is not read by the block this mutant moves — it has" >&2
    echo "  ROTTED. DO NOT re-point its grep: the mutation is 'the ONE resolution prefers the ambient alias" >&2
    echo "  over the appliance's own pin', and it has to be re-derived against however the endpoint is now" >&2
    echo "  resolved. If OLLAMA_HOST is no longer consulted at all — the tightest fix, which b56 built and" >&2
    echo "  reverted and r54 re-measured as GREEN — then this mutant has no property left to invert and" >&2
    echo "  should be RETIRED with that reason, not re-pointed." >&2
    exit 1
fi
grep -qF 'if host := strings.TrimSpace(os.Getenv("OLLAMA_HOST")); host != "" {' "${s}" || {
    echo "mutant grh-f-precedence: the alias branch is gone — see above; RETIRE, do not re-point" >&2
    exit 1; }
grep -qF 'return defaultOllamaEndpoint' "${s}" || {
    echo "mutant grh-f-precedence: the default arm is gone — ROTTED" >&2; exit 1; }
# There must be exactly ONE resolution, or moving this block says nothing about what the appliance uses.
if [ "$(grep -cF 'func applianceEndpoint() string {' "${s}")" != "1" ]; then
    echo "mutant grh-f-precedence: applianceEndpoint is not defined exactly once — ROTTED" >&2
    exit 1
fi
# AND THE SEAM MUST STILL BE HANDED THE RESULT, or the RED would be about the Go half alone.
grep -qF 'cmd.Env = append(childEnv, "SC_OLLAMA_ENDPOINT="+applianceEndpoint())' cmd/scd/provision_ingest.go || {
    echo "mutant grh-f-precedence: the spawn site no longer hands the resolved endpoint to the seam, so a" >&2
    echo "  RED could not be attributed to the resolution's precedence — ROTTED" >&2
    exit 1; }

# The pin block is lifted out and re-inserted BELOW the alias block. Two edits, one reorder, no deletion.
PIN="${pin}" perl -0777 -i -pe '
    my $p = quotemeta($ENV{PIN});
    s/$p// or die "mutant grh-f-precedence: the pin block could not be lifted\n";
    my $marked = "\t// MUTANT grh-f-precedence: OLLAMA_HOST is Ollama'"'"'s own variable, so an operator who set\n"
               . "\t// it meant it; the specific name beats the generic one.\n" . $ENV{PIN};
    s/\treturn defaultOllamaEndpoint/$marked\treturn defaultOllamaEndpoint/
        or die "mutant grh-f-precedence: the pin block could not be re-inserted\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-f-precedence' "${s}" || { echo "mutant grh-f-precedence: marker absent" >&2; exit 1; }
# BOTH BRANCHES MUST STILL BE THERE. The entire claim is that nothing was deleted and every grep passes.
grep -qF 'os.Getenv("SC_OLLAMA_ENDPOINT")' "${s}" || {
    echo "mutant grh-f-precedence: the pin branch vanished — this became a DELETION, which is a different" >&2
    echo "  and weaker mutant" >&2
    exit 1; }
grep -qF 'os.Getenv("OLLAMA_HOST")' "${s}" || {
    echo "mutant grh-f-precedence: the alias branch vanished" >&2; exit 1; }
grep -qF 'log.Printf(' "${s}" || {
    echo "mutant grh-f-precedence: the adoption is no longer logged — the claim 'every structural property" >&2
    echo "  b56 asserted still holds' would be false and the mutant would be making a second point" >&2
    exit 1; }
# THE ORDER IS THE MUTATION, AND IT IS MEASURED RATHER THAN ASSUMED: the alias must now be read on an
# EARLIER line than the pin. This is the check that would catch a substitution that fired into the wrong
# place and left the file semantically unchanged (docs/04 #3).
alias_ln="$(grep -nF 'os.Getenv("OLLAMA_HOST")' "${s}" | head -1 | cut -d: -f1)"
pin_ln="$(grep -nF 'os.Getenv("SC_OLLAMA_ENDPOINT")' "${s}" | head -1 | cut -d: -f1)"
if [ "${alias_ln}" -ge "${pin_ln}" ]; then
    echo "mutant grh-f-precedence: the alias is read at line ${alias_ln} and the pin at line ${pin_ln} —" >&2
    echo "  the precedence was NOT inverted and this mutant is a no-op that would report success" >&2
    exit 1
fi

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-f-precedence: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi
# The seam is untouched: this is a claim about the Go half's RESOLUTION, and if embed.py moved as well the
# RED would not isolate it.
if ! git diff --quiet HEAD -- ingestion/; then
    echo "mutant grh-f-precedence: over-applied — the seam was modified:" >&2
    git diff --name-only HEAD -- ingestion/ >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-f-precedence: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-f-precedence: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-f-precedence applied: one endpoint, resolved once, for every half — and it is the wrong one"
