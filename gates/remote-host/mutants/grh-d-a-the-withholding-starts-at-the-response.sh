#!/usr/bin/env sh
# MUTANT (G-RH-d, THE PROPERTY) — THE WITHHOLDING STARTS AT THE RESPONSE AGAIN, WHICH IS WHERE IT WAS.
#
# WHAT IT DOES. The guard client's transport-error arm goes back to the line that stood there for three
# accepted rounds: `fmt.Errorf("call guard: %w", err)`. Everything below it — the non-200 arm, the
# error-field arm, the decoder arm — keeps its withholding untouched.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is not a hypothetical: **IT IS WHAT SHIPPED.** It was written at
# b52, accepted; re-stated at b54, re-accepted; and the reason given for it — *"`http.Client`'s own
# `*url.Error` carries the request URL"* — was quoted approvingly inside `24SPILL-P11`'s own row text as
# the reason the line was thought safe. A `*url.Error` carries `.URL` AND `.Err`, and `net/http` fills
# `.Err` with bytes it read off the socket. Pass 85 measured 522 B through this client from a host that
# planted nothing, uncapped at 60000.
#
# WHAT IT PROVES ABOUT THE GATE — AND THIS IS WHY IT IS THE PROPERTY MUTANT. `G-RH-d`'s claim is an
# EQUALITY, not a predicate: the same host, over the same socket, in the same run, sends the same mission
# fragment two ways. Under this mutation the WELL-FORMED arm stays clean (the response path's withholding
# is untouched) and the MALFORMED arms leak — which is exactly the shape the row measured and exactly the
# shape a predicate over "does this client withhold?" would call green. If this mutant did not red, the
# gate would be asserting something weaker than the finding.
#
# AND IT IS INVISIBLE TO EVERY OTHER GATE IN THIS UNIT, WHICH IS THE ARGUMENT FOR G-RH-d EXISTING.
# `G-RH-b` stays GREEN: all three of its arms are *the host ANSWERED*, served by an `httptest.Server`,
# which is a correct HTTP speaker and structurally incapable of producing a transport error at all — so
# this line is never reached under it. `G-RH-c` stays GREEN: the away-host still receives nothing.
# `G-RH-a` stays GREEN: the client is still there and still on the roster. **FALSIFY A FIXTURE'S
# EXPRESSIVE RANGE, NOT ONLY THE PRODUCT** — this mutant is the measurement of that sentence.
#
# EFFECT: G-RH-d RED on `the content guard's client` on BOTH malformed arms, with
# `FAILED (24SPILL-P11) … IN 2 OF 6 CLIENT×MALFORMED-ARM COMBINATIONS`. The reasoning model's client stays
# clean on every cell — it is the CONTROL and it is untouched — and clause 3's well-formed row stays clean
# on both clients. RE-READ THE FAILING LINE: a red on the control direction or the silence direction would
# mean this mutant did something other than what it says.
#
# It also reds `G-RH-e` (the `Location` route travels the same line). That is honest and not a defect in
# either gate: `grh-e-a` is the mutant that separates them, by reding `G-RH-e` while leaving `G-RH-d`
# green.
set -eu

s="services/guard/content_ollama.go"
[ -f "${s}" ] || { echo "mutant grh-d-response: ${s} missing" >&2; exit 1; }

old='		return GuardVerdict{}, transportFailure(ctx, g.baseURL, err)'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-d-response: the guard client's transport-error arm no longer returns transportFailure" >&2
    echo "  — this mutant has ROTTED. DO NOT re-point its grep: the mutation is 'the error composed about" >&2
    echo "  the CALL carries what the transport read off the socket', and it must be re-derived against" >&2
    echo "  whatever line now composes the error on the arm where client.Do FAILED. If the withholding has" >&2
    echo "  moved into a RoundTripper, this mutant is measuring a different mechanism and the anchor is a" >&2
    echo "  decision, not a search-and-replace." >&2
    exit 1
fi

new='		// MUTANT grh-d-response: http.Client'"'"'s own *url.Error carries the request URL, which this
		// package composed from its own configuration — so wrapping it discloses nothing the host chose.
		return GuardVerdict{}, fmt.Errorf("call guard: %w", err)'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-d-response: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-d-response' "${s}" || { echo "mutant grh-d-response: marker absent" >&2; exit 1; }
grep -qF 'return GuardVerdict{}, fmt.Errorf("call guard: %w", err)' "${s}" || {
    echo "mutant grh-d-response: the bare wrap was not installed" >&2; exit 1; }
if grep -qF 'transportFailure(ctx, g.baseURL, err)' "${s}"; then
    echo "mutant grh-d-response: the withholding at the CALL is still present — the mutation did not take" >&2
    exit 1
fi
# THE RESPONSE PATH'S WITHHOLDING MUST SURVIVE, AND THIS IS THE WHOLE POINT. The claim is that the leak
# reappears at the CALL while the RESPONSE stays clean — an equality broken on one side. If hostFailure had
# gone too, the well-formed arm would leak, clause 3 would fire, and the red would be `G-RH-b`'s property
# failing rather than this gate's.
if [ "$(grep -cF 'hostFailure(' "${s}")" -lt "3" ]; then
    echo "mutant grh-d-response: the response path lost its withholding — the RED would be clause 3's" >&2
    echo "  control direction and not the property. Re-derive." >&2
    exit 1
fi
# AND THE CONTROL CLIENT MUST BE UNTOUCHED, so `2 of 6` means "one client, both malformed arms".
grep -qF 'transportFailure(ctx, m.provider.endpoint, err)' services/inference/ollama.go || {
    echo "mutant grh-d-response: the CONTROL client no longer withholds at the call — the matrix would" >&2
    echo "  show 4 of 6 and this mutant would not isolate one client" >&2; exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/inference/; then
    echo "mutant grh-d-response: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/inference/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-d-response: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-d-response: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-d-response: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-d-response: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-d-response applied: the guard client publishes whatever net/http read off the socket"
