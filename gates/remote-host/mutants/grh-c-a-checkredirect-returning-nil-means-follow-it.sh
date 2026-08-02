#!/usr/bin/env sh
# MUTANT (G-RH-c) — `CheckRedirect` IS STILL THERE, AND IT RETURNS `nil`, WHICH MEANS *FOLLOW IT*.
#
# WHAT IT DOES. One token in `services/inference/ollama.go`: `http.ErrUseLastResponse` becomes `nil`. The
# field is present, the twenty lines of comment above it are untouched, and the appliance follows the
# redirect.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. `net/http`'s contract is inverted from every other callback in the
# standard library: returning an ERROR is how you REFUSE, and returning `nil` is how you CONSENT. A
# developer who reads `CheckRedirect` as a validation hook — *"check the redirect; nil means no problem"* —
# writes exactly this, and so does anyone stubbing the function during a refactor. It is one of the most
# ordinary mistakes available in Go's HTTP client, and its consequence here is `24SPILL-P10` restored in
# full: the mission prompt posted to a host chosen by whatever answered at the endpoint.
#
# **WHAT IT PROVES ABOUT THE GATE, AND THIS IS THE ONE THAT MATTERS.** `G-RH-a`'s census REPORTS a
# `CheckRedirect` column and DELIBERATELY DOES NOT ASSERT ON IT — the contract says *"a field being present
# says nothing about what it returns; `G-RH-c` measures the effect."* This mutant is that sentence made
# mechanical. Under it, the census still prints `declares CheckRedirect: true` and stays green, and every
# source-reading check anyone might reach for — grep the field, grep the constructor, diff the client — is
# satisfied. **ONLY A GATE THAT DRIVES THE CLIENT AT A HOST THAT ACTUALLY REDIRECTS CAN SEE IT.** That is
# `docs/03`'s effect-not-proxy rule with a one-token diff standing in for the whole argument.
#
# EFFECT: G-RH-c RED on `the reasoning model's client`, on BOTH detectors at once — the away-host receives
# the request and its body, AND `AWAY-HOST-ANSWER-C7` comes back through `Turn` as the appliance's own
# completed answer. The guard's client, same process, same 307, delivers nothing.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "mutant grh-c-nil: ${s} missing" >&2; exit 1; }

old='			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-c-nil: the reasoning client's CheckRedirect is not the line this mutant edits — this" >&2
    echo "  mutant has ROTTED. DO NOT re-point its grep: the mutation is 'the refusal is still WRITTEN and" >&2
    echo "  it now CONSENTS', and it has to be re-derived against whatever mechanism now refuses the peer's" >&2
    echo "  destination — a transport that pins the host, a dialler, a policy. If the mechanism is no" >&2
    echo "  longer a CheckRedirect, this mutant is the wrong shape and needs re-authoring, not re-pointing." >&2
    exit 1
fi
# THE CONTROL MUST BE REFUSING BEFORE WE START. G-RH-c's matrix means "the difference is the fix, not the
# fixture" only while the OTHER rostered client still holds — asked of the control's own source.
if ! grep -qF 'CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }' services/guard/content_ollama.go; then
    echo "mutant grh-c-nil: the CONTROL client (services/guard) no longer refuses peer-chosen destinations," >&2
    echo "  so a RED here would not distinguish this client from the tree. ROTTED." >&2
    exit 1
fi

new='			CheckRedirect: func(*http.Request, []*http.Request) error { return nil }, // MUTANT grh-c-nil: checked, no problem'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-c-nil: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-c-nil' "${s}" || { echo "mutant grh-c-nil: marker absent" >&2; exit 1; }
grep -qF 'CheckRedirect: func(*http.Request, []*http.Request) error { return nil }' "${s}" || {
    echo "mutant grh-c-nil: the consenting CheckRedirect was not installed" >&2; exit 1; }
# ErrUseLastResponse MUST BE GONE FROM THIS FILE, or the refusal is still somewhere and the mutation is a
# NO-OP THAT REPORTS SUCCESS — docs/04 #3, the defect this project has shipped inside its own mutants.
if grep -qF 'http.ErrUseLastResponse' "${s}"; then
    echo "mutant grh-c-nil: ErrUseLastResponse is STILL in ${s} — the refusal was not removed and this" >&2
    echo "  mutant would certify nothing" >&2
    exit 1
fi
# AND THE FIELD MUST STILL BE THERE. The whole claim is that a presence check cannot see this.
if [ "$(grep -cF 'CheckRedirect:' "${s}")" != "1" ]; then
    echo "mutant grh-c-nil: the CheckRedirect field is not present exactly once — this became a removal," >&2
    echo "  which is a weaker mutant (a grep for the field would catch it)" >&2
    exit 1
fi

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
#  - THE CONTROL, RE-MEASURED AFTER THE MUTATION: it must still refuse, in its own file, untouched.
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant grh-c-nil: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/guard/ >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-c-nil: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
#  - EXACTLY ONE LINE. The withholding fix (24SPILL-P9) lives in the same file and must be untouched: this
#    mutant is about WHERE the appliance talks, not about WHAT IT SAYS, and a diff that moved both would
#    red G-RH-b too and stop isolating anything.
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-c-nil: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ "$(grep -cF 'hostFailure(' "${s}")" != "4" ]; then
    echo "mutant grh-c-nil: the withholding call sites moved (expected 3 calls + 1 definition); this" >&2
    echo "  mutation must leave 24SPILL-P9's fix exactly as it found it" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-c-nil: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-c-nil: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-c-nil applied: CheckRedirect is present, declared, commented — and it consents"
