#!/usr/bin/env sh
# MUTANT (G-RH-a) — A THIRD OUTBOUND CLIENT, IN A PACKAGE THIS UNIT HAS NEVER HEARD OF.
#
# WHAT IT DOES. Adds an `http.Client` and a fetch helper to `cmd/scd/provision_refresh_dark.go` — the
# provisioning-refresh handler's file, which already imports `net/http` because it serves one. No existing
# line is touched.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. It is `24SPILL-P9` and `24SPILL-P10` happening AGAIN, which is the only
# thing this gate exists to catch. The refresh handler takes a loadout in the request body today; *fetch it
# from the provisioning host instead* is an ordinary next feature, and the person writing it gets an
# `http.Client` with the standard library's defaults: **follows redirects, and composes the peer's URL and
# reply into whatever error it returns.** Both fixed properties are lost at a stroke, in a package no
# behavioural gate in this tree drives.
#
# AND IT IS DELIBERATELY NOT WIRED TO A LIVE PATH, WHICH IS THE POINT. The helper is defined and not called
# — the state a client is in for exactly one commit before it is. `24SPILL-P9`'s own row grades a leg that is
# *"latent for the DURABLE channel (no logger takes it today)"*; a census that only counted clients already
# on a live path would report clean during the window in which the fix is cheapest. **MEMBERSHIP is the
# question here. `G-RH-b` and `G-RH-c` ask what the member DOES.**
#
# WHY NOTHING ELSE IN THE TREE CAN SEE IT. `gates/durable-channel` imports `services/guard` and uses only
# this (`CONTRACT.md:70`). `gates/opaque` is about a type. `G-RH-b`/`-c` drive a roster, and the roster is
# the very thing that has stopped being complete. **The only observer that can object is one whose perimeter
# comes from the LINKER**, and this mutant is the measurement of whether that is what `G-RH-a` is.
#
# EFFECT: `go list -deps ./cmd/...` still reports `superconductor/cmd/scd`, and the census finds a
# client-surface reference in it -> G-RH-a RED naming `cmd/scd/provision_refresh_dark.go` and its line.
#
# [r52, 24SPILL-P12: THE DIRECTION THIS REDS ON HAS CHANGED AND THE REASON ABOVE HAS NOT. It used to red as
# UN-ROSTERED. `cmd/scd` is now DECLARED server-only in `serverOnlyPackages()` — because membership is
# triggered by the IMPORT and `cmd/scd` imports net/http to LISTEN — so this mutation now reds on the
# DECLARATION direction: the written reason ("references nothing on the client surface") has stopped being
# true and the gate re-derives it every run. THE MUTATION IS UNCHANGED AND SO IS ITS ARGUMENT; only the
# clause that catches it moved. Recorded rather than silently re-pointed, because `H-b54-5` is exactly
# this: a mutant can APPLY, RED, and still carry a reason nothing re-examines.]
set -eu

s="cmd/scd/provision_refresh_dark.go"
[ -f "${s}" ] || { echo "mutant grh-a-third-client: ${s} missing" >&2; exit 1; }

# Anchored on the PRECONDITIONS, not on a line to be replaced: the file must already import net/http (so the
# mutation needs no import surgery) and must not already construct a client (so the RED is attributable to
# what this script added).
if ! grep -qxF '	"net/http"' "${s}"; then
    echo "mutant grh-a-third-client: ${s} no longer imports net/http — this mutant has ROTTED against the" >&2
    echo "  source it targets; re-author it against a linked package that does" >&2
    exit 1
fi
if grep -qF 'http.Client{' "${s}"; then
    echo "mutant grh-a-third-client: ${s} ALREADY constructs an http.Client, so a RED here would not be" >&2
    echo "  attributable to this mutation. Re-author against a package that has none." >&2
    exit 1
fi
if ! grep -qxF '	"io"' "${s}"; then
    echo "mutant grh-a-third-client: ${s} no longer imports io; the added helper would not compile and a" >&2
    echo "  compile-fail RED certifies nothing" >&2
    exit 1
fi

cat >> "${s}" <<'MUTANT'

// MUTANT grh-a-third-client: the refresh fetches the loadout from the provisioning host instead of taking
// it in the request body. Defined here, wired in the next commit — which is the window this gate is about.
var provisionFetchClient = &http.Client{}

func fetchLoadoutFromProvisioner(url string) ([]byte, error) {
	resp, err := provisionFetchClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	return io.ReadAll(resp.Body)
}
MUTANT

# --- Verify against CODE, never against a comment -------------------------------------------------------
grep -qF 'MUTANT grh-a-third-client' "${s}" || {
    echo "mutant grh-a-third-client: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'http.Client{}' "${s}")" != "1" ]; then
    echo "mutant grh-a-third-client: the third client was not installed exactly once" >&2
    exit 1
fi
# THE PACKAGE MUST STILL BE ONE THE SHIPPED COMMANDS LINK, or the census is right to ignore it and the RED
# would be measuring nothing. Asked of the TOOLCHAIN, which is the same oracle the gate uses.
if ! go list -deps ./cmd/... 2>/dev/null | grep -qxF 'superconductor/cmd/scd'; then
    echo "mutant grh-a-third-client: superconductor/cmd/scd is not linked into any shipped command, so this" >&2
    echo "  mutation is outside the census's perimeter by construction and its RED would prove nothing" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE TWO ROSTERED CLIENTS MUST BE UNTOUCHED. If the mutation had also changed one of them, the census
#    could red on the OTHER direction (a roster entry whose package no longer constructs a client) and the
#    RED would stop being evidence about discovery.
if ! git diff --quiet HEAD -- services/guard/ services/inference/; then
    echo "mutant grh-a-third-client: over-applied — a rostered client's package was modified:" >&2
    git diff --name-only HEAD -- services/guard/ services/inference/ >&2
    exit 1
fi
#  - AND NO EXISTING LINE OF THE TARGET MAY MOVE: this mutant only ADDS. A removal would make it a mutation
#    of the provisioning path, which is another unit's subject.
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ]; then
    echo "mutant grh-a-third-client: the diff removes ${removed} line(s); this mutation only appends:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-a-third-client: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant grh-a-third-client: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-a-third-client: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-a-third-client applied: cmd/scd now constructs an outbound HTTP client that no gate drives"
