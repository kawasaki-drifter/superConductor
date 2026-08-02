#!/usr/bin/env sh
# MUTANT (G-RH-e, THE PROPERTY) — THE TIDIER MECHANISM, WHICH THE CONTRACT LISTS AS GREEN, AND WHICH IS
# INSTALLED ONE LAYER BELOW THE LEAK.
#
# WHAT IT DOES. It replaces `24SPILL-P11`'s withholding-at-the-call in the guard's client with a wrapping
# `http.RoundTripper` that classifies its own failures and hands back a withheld error. The call site goes
# back to `fmt.Errorf("call guard: %w", err)`.
#
# **WHY IT IS NOT A STRAWMAN, AND THIS IS THE ENTIRE REASON THE MUTANT EXISTS.** It is not a careless
# mutation and it is not a defect anyone would file. It is:
#
#   - the mechanism `gates/remote-host/CONTRACT.md` §4a NAMES AS EXPLICITLY GREEN — *"a `RoundTripper` that
#     classifies its own failures — all green"*;
#   - the mechanism `g_rh_malformed_test.go`'s own closing paragraph names as green;
#   - the shape the builder SET OUT TO WRITE and recorded rejecting (`REPORT-24SPILL-P11-builder.md` §3:
#     *"Rejected: a wrapping `http.RoundTripper`. It is the tidier shape … and it is what I set out to
#     write"*);
#   - and it is BETTER ENGINEERING than what shipped: one mechanism instead of two copies, applied by
#     construction to every request the client makes, including `Alive`'s probe (`H-b55-4`).
#
# **AND IT LEAVES `G-RH-d` GREEN.** `http.Transport.RoundTrip` returns the error from reading the response,
# so a malformed status line and a malformed header line both pass through this wrapper and are withheld.
# Every cell of `G-RH-d`'s six-cell matrix stays clean. `G-RH-b` stays green (the response path is
# untouched), `G-RH-c` stays green (`CheckRedirect` is untouched), `G-RH-a` stays green (the client is
# still there).
#
# **WHAT IT PROVES ABOUT THE GATE.** `net/http.Client.do` parses the `Location` header at the TOP of its
# redirect loop, BEFORE it consults the redirect policy and above the transport entirely — so a
# `RoundTripper` never sees that error and cannot withhold it. `H-b55-1` is precisely this sentence, and
# the builder's closing argument was *"`G-RH-d`'s green is achievable by a fix that does not discharge the
# row. Nothing in the tree would notice."* **THIS MUTANT IS THE MEASUREMENT OF THAT CLAIM, AND OF WHETHER
# `G-RH-e` IS THE THING THAT NOTICES.** If `G-RH-e` did not exist, this mutation would pass the entire
# exam — 62 gate units green — while re-opening a route the prover measured leaking the mission corpus.
#
# EFFECT: G-RH-e RED on `the content guard's client` with `FAILED (H-b55-1 / 24SPILL-P11's class) … 1 of 2
# rostered clients`; the reasoning client stays clean and is the control. **G-RH-d STAYS GREEN**, and that
# is the assertion this mutant is really making. RE-READ THE FAILING LINE.
set -eu

s="services/guard/content_ollama.go"
[ -f "${s}" ] || { echo "mutant grh-e-rt: ${s} missing" >&2; exit 1; }

# --- PRECONDITIONS, ANCHORED ON WHAT MUST BE TRUE FOR THE CLAIM TO HOLD --------------------------------
call='		return GuardVerdict{}, transportFailure(ctx, g.baseURL, err)'
if ! grep -qxF "${call}" "${s}"; then
    echo "mutant grh-e-rt: the guard client's transport-error arm no longer returns transportFailure —" >&2
    echo "  this mutant has ROTTED. DO NOT re-point its grep: the mutation is 'the withholding moves from" >&2
    echo "  the CALL down into the transport', so it must be re-derived against wherever the withholding" >&2
    echo "  now lives. If it is ALREADY in a RoundTripper, this mutant has become a no-op and the gate it" >&2
    echo "  certifies is measuring nothing — which is the thing --verify-applies cannot see." >&2
    exit 1
fi
anchor='		Timeout: 30 * time.Second,'
if [ "$(grep -cxF "${anchor}" "${s}")" != "1" ]; then
    echo "mutant grh-e-rt: the guard client literal no longer has exactly one 'Timeout: 30 * time.Second'" >&2
    echo "  — ROTTED. The RoundTripper must be installed on the client the product actually uses." >&2
    exit 1
fi
# THE TRANSPORT FIELD THIS MUTATION REPLACES.
#
# RE-AUTHORED AT r55, AND THE ROT WAS THE HONEST KIND (b57 `H-b57-3`). What stood here INSERTED a
# `Transport:` key after `Timeout:`. `24SPILL-P15`'s fix put a `Transport:` key in this literal, so the
# insertion produced `duplicate field name Transport` and the mutated tree stopped compiling — the mutant
# failed at its OWN `go build` guard and produced no false RED, which is the outcome the builder chose
# deliberately over the tidier shape that would have made this mutant a silent no-op. The mutation is
# unchanged in meaning: *the withholding moves from the CALL down into the TRANSPORT*. It now WRAPS the
# field that is there rather than adding a second one — and it wraps `noProxyTransport()`, not
# `http.DefaultTransport`, so `24SPILL-P15`'s property survives the mutation and `G-RH-h` stays out of the
# RED. A mutant that reds two gates isolates neither.
tfield='		Transport: noProxyTransport(),'
if [ "$(grep -cxF "${tfield}" "${s}")" != "1" ]; then
    echo "mutant grh-e-rt: the guard client literal no longer installs exactly one 'noProxyTransport()' —" >&2
    echo "  ROTTED. This mutant must WRAP whatever transport the production client now names, never ADD a" >&2
    echo "  second Transport key (that does not compile) and never REPLACE the no-proxy transport with the" >&2
    echo "  default one (that reds G-RH-h too, and the RED would isolate nothing)." >&2
    exit 1
fi
if grep -qF 'RoundTrip(' "${s}"; then
    echo "mutant grh-e-rt: ${s} already defines a RoundTripper, so a RED here would not be attributable" >&2
    exit 1
fi

# 1. The withholding moves off the call site.
CALL="${call}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{CALL});
    my $n = "\t\t// MUTANT grh-e-rt: the withholding is carried by the transport now (see withholdingTransport\n"
          . "\t\t// below), so every request this client makes is covered by construction — including Alive'"'"'s.\n"
          . "\t\treturn GuardVerdict{}, fmt.Errorf(\"call guard: %w\", err)";
    s/$o/$n/ or die "mutant grh-e-rt: call-site substitution did not fire\n";
' "${s}"

# 2. The transport the production client already installs is WRAPPED, not joined by a second one.
TFIELD="${tfield}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{TFIELD});
    # No re-alignment to emit: gofmt aligns the keys of a composite literal only across CONTIGUOUS lines,
    # and comments separate every key in this one, so `Transport:` stands alone in its run. (r53 measured
    # the opposite case for the insert-after-Timeout form this replaced; the note is kept because the next
    # person to touch this literal needs it.)
    my $n = "\t\tTransport: &withholdingTransport{base: noProxyTransport()},";
    s/$o/$n/ or die "mutant grh-e-rt: transport substitution did not fire\n";
' "${s}"

# 3. The mechanism itself, appended.
cat >> "${s}" <<'GOEOF'

// withholdingTransport is MUTANT grh-e-rt: 24SPILL-P11's withholding, carried by the transport instead of
// by each call site. One mechanism, applied by construction to every request this client makes.
type withholdingTransport struct{ base http.RoundTripper }

func (t *withholdingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, &guardHostError{
			op:    fmt.Sprintf("the HTTP exchange with the guard host at %s://%s failed before a usable reply was in hand", req.URL.Scheme, req.URL.Host),
			reply: opaque.Wrap(err.Error()),
		}
	}
	return resp, nil
}
GOEOF

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-e-rt' "${s}" || { echo "mutant grh-e-rt: marker absent" >&2; exit 1; }
grep -qF 'func (t *withholdingTransport) RoundTrip(' "${s}" || {
    echo "mutant grh-e-rt: the RoundTripper was not defined" >&2; exit 1; }
grep -qxF '		Transport: &withholdingTransport{base: noProxyTransport()},' "${s}" || {
    echo "mutant grh-e-rt: the RoundTripper was not INSTALLED on the production client — an unused type" >&2
    echo "  would change nothing and this mutant would be a no-op that reports success (docs/04 #3)" >&2
    exit 1; }
# AND 24SPILL-P15's PROPERTY MUST SURVIVE THE WRAP, so this mutant reds G-RH-e and nothing else.
grep -qF 'noProxyTransport()' "${s}" || {
    echo "mutant grh-e-rt: the no-proxy transport is gone — G-RH-h would red too and the RED would not" >&2
    echo "  isolate G-RH-e" >&2
    exit 1; }
if grep -qF 'withholdingTransport{base: http.DefaultTransport}' "${s}"; then
    echo "mutant grh-e-rt: the wrap re-introduced http.DefaultTransport, which carries" >&2
    echo "  Proxy: ProxyFromEnvironment — that is 24SPILL-P15 restored as a SIDE EFFECT of a mutation about" >&2
    echo "  24SPILL-P11, and the RED would isolate neither" >&2
    exit 1
fi
if grep -qF 'transportFailure(ctx, g.baseURL, err)' "${s}"; then
    echo "mutant grh-e-rt: the call-site withholding survived, so the RED could not be attributed to the" >&2
    echo "  transport sitting below the Location parse" >&2
    exit 1
fi
# THE REDIRECT REFUSAL MUST SURVIVE. If CheckRedirect had gone, G-RH-c would red and the claim ("this
# mechanism is complete except above the transport") would be unproven.
grep -qF 'http.ErrUseLastResponse' "${s}" || {
    echo "mutant grh-e-rt: the CheckRedirect refusal is gone — the RED would no longer isolate G-RH-e" >&2
    exit 1; }
# AND THE RESPONSE PATH'S WITHHOLDING MUST SURVIVE, so G-RH-b stays green and the red is not a regression
# in the thing 24SPILL-P6 fixed.
if [ "$(grep -cF 'hostFailure(' "${s}")" -lt "3" ]; then
    echo "mutant grh-e-rt: the response path lost its withholding — the RED would not isolate G-RH-e" >&2
    exit 1
fi
# THE CONTROL CLIENT MUST BE UNTOUCHED, so "1 of 2" means "the mechanism, not the product".
grep -qF 'transportFailure(ctx, m.provider.endpoint, err)' services/inference/ollama.go || {
    echo "mutant grh-e-rt: the CONTROL client changed — this mutant would no longer isolate one mechanism" >&2
    exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/inference/; then
    echo "mutant grh-e-rt: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/inference/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-e-rt: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-e-rt: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-e-rt: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-e-rt applied: the guard's withholding now sits BELOW the layer that parses Location"
