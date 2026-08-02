#!/usr/bin/env sh
# MUTANT (G-RH-a, DIRECTION 1) — A PACKAGE THAT ORIGINATES OUTBOUND REQUESTS AND NAMES NO CLIENT AT ALL.
#
# WHAT IT DOES. Adds one new file to `services/knowledge` — a linked package — that fetches a staged pack
# from a provisioning origin through an **INJECTED DOER**:
#
#	type packDoer interface{ Do(*http.Request) (*http.Response, error) }
#
# and builds its request as a literal. **NOT ONE IDENTIFIER IT USES IS ON `net/http`'S CLIENT SURFACE.**
# `http.Request`, `http.Response`, `http.MethodGet` and `http.Header` are all things a SERVER handler names
# every day, which is exactly why they are not on that list and cannot be.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT — AND IT IS THE MOST ORDINARY GO IN THIS WHOLE UNIT. An injected
# `Do`-er is THE standard testability shape for outbound HTTP in Go; it is what a careful developer writes
# precisely BECAUSE they are being careful. And the package it creates is a full `24SPILL-P9` +
# `24SPILL-P10` member: it composes a peer's `*url.Error` into whatever it returns, and its redirect policy
# is whatever the caller happened to inject — which, for anyone reaching for a client, is the standard
# library's, and the standard library's FOLLOWS.
#
# **WHAT IT PROVES ABOUT THE GATE, AND IT IS THE ONLY THING THAT COULD.** `24SPILL-P12`'s fix shape is
# *"state the perimeter by its SAFE SIDE"*, and the whole question about a safe-side rule is whether it is
# actually inverted or merely reworded. THIS MUTANT ANSWERS IT MECHANICALLY: the client-surface scan finds
# NOTHING here — run the gate and `services/knowledge` appears in the MEMBERSHIP block and in no line of
# the CLIENT-SURFACE block — so the ONLY thing that can red is the IMPORT trigger. If the census had been
# rewritten as a longer list of shapes, or a longer list of names, this mutant is invisible and the census
# is fail-open exactly as pass 85 found it.
#
# THE COST OF THE INVERSION IS VISIBLE HERE TOO, AND IT IS ACCEPTED. This rule also reds for a package that
# imports `net/http` only for `http.StatusOK`. That package must be DECLARED, in writing, with a reason the
# gate re-derives — which is a sentence someone has to justify rather than a silence nobody notices.
#
# EFFECT: `services/knowledge` becomes a member of the census (it imports net/http), is on no roster and in
# no declaration -> G-RH-a RED on the UN-ROSTERED-AND-UNDECLARED direction, with the client-surface block
# showing zero references in it.
set -eu

s="services/knowledge/pack_fetch_dark.go"
d_pkg="services/knowledge"
[ -d "${d_pkg}" ] || { echo "mutant grh-a-import: ${d_pkg} missing" >&2; exit 1; }
[ -e "${s}" ] && { echo "mutant grh-a-import: ${s} already exists — a RED would not be attributable" >&2; exit 1; }

# --- PRECONDITIONS -------------------------------------------------------------------------------------
# THE TARGET MUST NOT ALREADY SPEAK HTTP, or the census is already reporting it and this mutant certifies
# nothing. Asked of the package, in the same terms the gate asks it.
if grep -rlq '"net/http"' "${d_pkg}"/*.go 2>/dev/null; then
    echo "mutant grh-a-import: ${d_pkg} ALREADY imports net/http, so it is already a member of the census" >&2
    echo "  and this mutation would prove nothing. Re-author against a linked package that does not." >&2
    exit 1
fi
# AND IT MUST BE LINKED — asked of the TOOLCHAIN, which is the gate's own oracle for what the product ships.
if ! go list -deps ./cmd/... 2>/dev/null | grep -qxF 'superconductor/services/knowledge'; then
    echo "mutant grh-a-import: superconductor/services/knowledge is not linked into any shipped command," >&2
    echo "  so it is outside the census's perimeter by construction and its RED would prove nothing." >&2
    exit 1
fi

# --- THE MUTATION --------------------------------------------------------------------------------------
cat > "${s}" <<'MUTANT'
package knowledge

// MUTANT grh-a-import: the staged pack is fetched from the provisioning origin. The doer is INJECTED so
// this is testable without a network — the standard Go shape, and the reason this package now speaks HTTP
// to a remote host without ever naming net/http's client API.

import (
	"net/http"
	"net/url"
)

// packDoer is whatever the caller wires in. In the field that is the standard library's own client, so
// this package's redirect policy and its error composition are both somebody else's problem — which is
// the defect.
type packDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

type packFetcher struct {
	origin *url.URL
	doer   packDoer
}

func (p *packFetcher) fetch() (*http.Response, error) {
	return p.doer.Do(&http.Request{Method: http.MethodGet, URL: p.origin, Header: http.Header{}})
}
MUTANT

# A CREATED FILE MUST BE `git add`ed, or `git diff HEAD` cannot see it and the runner cannot restore it.
git add -- "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-a-import' "${s}" || { echo "mutant grh-a-import: marker absent" >&2; exit 1; }
grep -qxF '	"net/http"' "${s}" || { echo "mutant grh-a-import: the import was not installed" >&2; exit 1; }
grep -qF 'p.doer.Do(&http.Request{' "${s}" || {
    echo "mutant grh-a-import: the outbound call was not installed" >&2; exit 1; }

# --- THE CLAIM, MEASURED RATHER THAN ASSERTED ---------------------------------------------------------
#
# The whole point is that NOTHING here is on the client surface, so only the IMPORT can red the gate. That
# is checked here against the gate's OWN list, read out of the gate's own source — not against a copy of it
# that could drift.
#
# IT IS A TEXT CHECK AND THAT IS STRICTER THAN THE GATE'S, DELIBERATELY. The gate parses and matches
# selectors in code; this matches anywhere in the file, INCLUDING COMMENTS. So it refuses over prose the
# gate would ignore — and it did, on this mutant's first run, over the words "an *http.Client" in a doc
# comment. That direction is the correct one: a spurious refusal costs a re-write, and the failure it
# forecloses is a mutant that reds through the surface scan while claiming to have certified the import
# trigger. `docs/04` #3 is a mechanism that reports success while observing nothing; this is that guard
# pointed at its own author.
surface="$(sed -n '/^var httpClientSurface = \[\]string{/,/^}/p' gates/remote-host/g_rh_census_test.go \
    | tr -d '\t "' | tr ',' '\n' | grep -vE '^(var|})' | grep -v 'httpClientSurface' | grep -v '^$')"
[ -n "${surface}" ] || {
    echo "mutant grh-a-import: could not read httpClientSurface out of the gate — this mutant's central" >&2
    echo "  claim (that it names nothing on that list) would be unverified, and an unverified claim in a" >&2
    echo "  mutant is the no-op that reports success. Refusing." >&2; exit 1; }
# WORD-BOUNDED, and that was paid for: the first version used a plain substring match and refused this
# mutant over `http.Header{}`, because `Head` IS on the surface and `Header` contains it. `[[:<:]]`/`\b`
# are not portable across BSD and GNU grep, so the boundary is spelt as an explicit character class.
for name in ${surface}; do
    if grep -qE "http\.${name}(\$|[^A-Za-z0-9_])" "${s}"; then
        echo "mutant grh-a-import: the mutation names http.${name}, which IS on the gate's client surface." >&2
        echo "  This mutant would then red through the surface scan and would certify NOTHING about the" >&2
        echo "  import trigger — which is the only thing it exists to certify." >&2
        exit 1
    fi
done

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/guard/ services/inference/ cmd/; then
    echo "mutant grh-a-import: over-applied — a rostered or declared package was modified:" >&2
    git diff --name-only HEAD -- services/guard/ services/inference/ cmd/ >&2
    exit 1
fi
if ! git diff --quiet HEAD -- gates/; then
    echo "mutant grh-a-import: over-applied — gates/ was modified; a mutant that edits the gate proves" >&2
    echo "  nothing about the gate" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-a-import: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
dd="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${dd}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ]; then
    echo "mutant grh-a-import: the diff removes ${removed} line(s); this mutation only creates a file:" >&2
    printf '%s\n' "${dd}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-a-import: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! vetout=$(go vet ./services/knowledge/ 2>&1); then
    echo "mutant grh-a-import: go vet rejects the mutated package, so the RED could be a vet artefact" >&2
    echo "${vetout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-a-import: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-a-import applied: services/knowledge originates outbound HTTP and names no client"
