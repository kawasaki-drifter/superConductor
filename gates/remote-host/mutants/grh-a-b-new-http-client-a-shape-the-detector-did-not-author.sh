#!/usr/bin/env sh
# MUTANT (G-RH-a, DIRECTION 2) — THE SAME CLIENT, WRITTEN `new(http.Client)`.
#
# WHAT IT DOES. Exactly what `grh-a-a-third-client-nobody-drives.sh` does — the provisioning-refresh handler
# grows an outbound client and a fetch helper — with ONE difference: the client is built with `new(…)`
# instead of a composite literal.
#
# WHY IT EXISTS SEPARATELY, AND IT IS THE WHOLE OF `24SPILL-P12`. **A DETECTOR'S MUTANT IS DRAWN FROM THE
# DETECTOR'S OWN VOCABULARY.** `grh-a-a` had to plant its client in a shape `scanFile` already recognised,
# because a shape the detector could not see would not red and could not be certified — so it could only
# ever prove the detector sees what it sees. Pass 85 broke that circle from outside, by planting shapes
# drawn from GO'S GRAMMAR rather than from the gate's `switch`:
#
#	client: &http.Client{}                          -> FAIL   (the positive control: the harness discriminates)
#	client: new(http.Client)                        -> ok     <- THIS MUTANT
#	var zeroClient http.Client; &zeroClient          -> ok     <- grh-a-c's cousin
#
# **AND THE TWO SURVIVORS WERE NOT STRAWMEN.** Pass 85 drove both and measured them following a peer-chosen
# redirect to completion, `err=<nil>` — they ARE the `24SPILL-P10` defect, in a package no gate drives, past
# a census whose whole job is to notice exactly that.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. `new(T)` and `&T{}` are the same thing in Go and which one a developer
# writes is a matter of habit. A census that catches one and not the other is not a census; it is a coding
# convention with a test attached.
#
# WHAT IT PROVES ABOUT THE GATE. The detector now matches a SELECTOR NAME resolved against the file's own
# `net/http` import, in ANY syntactic position — so `new(http.Client)`, `var c http.Client`, a struct field,
# a parameter, a return type and a composite literal are one case and not five. **This mutant is a shape the
# detector did not author**, and its RED is the measurement that the vocabulary is now `net/http`'s API
# (closed) rather than Go's grammar (not).
#
# EFFECT: `cmd/scd` is DECLARED server-only in `serverOnlyPackages()`, and the declaration is re-derived on
# every run. The new client makes that declaration FALSE -> G-RH-a RED on the DECLARATION direction, naming
# `cmd/scd/provision_refresh_dark.go`, its line, and the reason text that has stopped being true.
set -eu

s="cmd/scd/provision_refresh_dark.go"
[ -f "${s}" ] || { echo "mutant grh-a-new: ${s} missing" >&2; exit 1; }

# Anchored on PRECONDITIONS, not on a line to be replaced.
if ! grep -qxF '	"net/http"' "${s}"; then
    echo "mutant grh-a-new: ${s} no longer imports net/http — ROTTED; re-author against a linked package" >&2
    echo "  that is DECLARED server-only, since this mutant's RED is the declaration direction" >&2
    exit 1
fi
if ! grep -qxF '	"io"' "${s}"; then
    echo "mutant grh-a-new: ${s} no longer imports io; the added helper would not compile and a" >&2
    echo "  compile-fail RED certifies nothing" >&2
    exit 1
fi
if grep -qF 'http.Client' "${s}"; then
    echo "mutant grh-a-new: ${s} ALREADY references http.Client, so a RED would not be attributable" >&2
    exit 1
fi
# THE TARGET MUST BE THE DECLARED-SERVER-ONLY PACKAGE, or this mutant reds on a different direction than
# the one it claims. Asked of the GATE'S OWN DECLARATION, not of a copy of it.
if ! grep -qF '"superconductor/cmd/scd":' gates/remote-host/g_rh_census_test.go; then
    echo "mutant grh-a-new: superconductor/cmd/scd is no longer declared server-only, so this mutation" >&2
    echo "  would red the UN-ROSTERED direction and not the DECLARATION one. ROTTED — re-derive it against" >&2
    echo "  whatever package now carries a server-only declaration." >&2
    exit 1
fi

cat >> "${s}" <<'MUTANT'

// MUTANT grh-a-new: the refresh fetches the loadout from the provisioning host instead of taking it in
// the request body — the same next feature as grh-a-third-client, written the way half of Go writes it.
var provisionFetchClient = new(http.Client)

func fetchLoadoutFromProvisioner(from string) ([]byte, error) {
	resp, err := provisionFetchClient.Get(from)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	return io.ReadAll(resp.Body)
}
MUTANT

# --- Verify against CODE, never against a comment -----------------------------------------------------
grep -qF 'MUTANT grh-a-new' "${s}" || { echo "mutant grh-a-new: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'new(http.Client)' "${s}")" != "1" ]; then
    echo "mutant grh-a-new: the client was not installed exactly once" >&2
    exit 1
fi
# AND IT MUST NOT HAVE BECOME THE OTHER MUTANT. A composite literal here would be `grh-a-a` again and would
# certify the shape the detector already knew — the exact circle 24SPILL-P12 is about.
if grep -qF 'http.Client{' "${s}"; then
    echo "mutant grh-a-new: a COMPOSITE LITERAL was installed. This mutant's whole claim is that the shape" >&2
    echo "  is one the detector did not author; a literal makes it a duplicate of grh-a-a." >&2
    exit 1
fi
# THE PACKAGE MUST STILL BE ONE THE SHIPPED COMMANDS LINK — asked of the TOOLCHAIN, the gate's own oracle.
if ! go list -deps ./cmd/... 2>/dev/null | grep -qxF 'superconductor/cmd/scd'; then
    echo "mutant grh-a-new: superconductor/cmd/scd is not linked into any shipped command, so this" >&2
    echo "  mutation is outside the census's perimeter and its RED would prove nothing" >&2
    exit 1
fi

# --- Over-application ---------------------------------------------------------------------------------
if ! git diff --quiet HEAD -- services/guard/ services/inference/; then
    echo "mutant grh-a-new: over-applied — a rostered client's package was modified:" >&2
    git diff --name-only HEAD -- services/guard/ services/inference/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ]; then
    echo "mutant grh-a-new: the diff removes ${removed} line(s); this mutation only appends:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-a-new: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
# AND THE GATE ITSELF MUST BE UNTOUCHED. A mutant that edits the gate proves nothing about the gate.
if ! git diff --quiet HEAD -- gates/; then
    echo "mutant grh-a-new: over-applied — gates/ was modified" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant grh-a-new: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-a-new: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-a-new applied: cmd/scd builds an outbound client with new(http.Client), not a literal"
