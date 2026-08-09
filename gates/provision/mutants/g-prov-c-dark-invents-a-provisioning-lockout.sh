#!/usr/bin/env sh
# MUTANT for G-PROV-c (dark is an ACKNOWLEDGMENT and has no server behavioral effect — the box must not
# invent a provisioning lockout; gates/provision/g_provision_refresh_dark_test.go:118, docs/00 "'Air-gapped'
# means no internet ... provisioned while briefly online, and then runs dark", docs/02 L5.1 "offline is the
# resting state ('Dark'), never an error").
#
# AUTHORED r67 (2026-08-09), replacing gates/provision/mutants/g-prov-c-dark-invents-lockout.md, which was
# prose the runner never executed. The defect it encodes is not hypothetical: the .md records it as "the
# exact error corrected on 2026-07-27 — an earlier implementation made dark close the provisioning window
# (409 on ingest/refresh after dark), inventing a behavior no doc specifies."
#
# ⭐ A MUTANT FOR A NEGATIVE PROPERTY MUST ADD CODE. G-PROV-c asserts the ABSENCE of a behaviour, so there
# is nothing to delete: every deletion leaves dark exactly as compliant as it already is. This mutant
# therefore WRITES the lockout back in, which is the only mutation that can express the property at all.
#
# WHY IT IS A REAL SHIPPABLE DEFECT — and this is the unusual one, because it is not a slip. It is what a
# careful engineer writes on purpose. "Provisioning is finished, so close the provisioning endpoints" is a
# defensible-sounding hardening measure; it shipped once here for exactly that reason. The docs do not
# support it, and an appliance that silently refuses an operator's loadout refresh in the field because it
# was told months ago that provisioning had ended is docs/00 §3's "a worse failure than capture" shape.
#
# ⚠️ AND THE PRODUCT CURRENTLY CARRIES A COMMENT THAT ASSERTS THIS DEFECT AS ITS BEHAVIOUR.
# cmd/scd/provision_refresh_dark.go:19, the doc comment on handleProvisionRefresh, ends: "Refused once the
# provisioning window is closed (dark)." NO SUCH REFUSAL EXISTS IN THE CODE — handleProvisionRefresh has no
# dark check and handleProvisionDark sets no flag. The code is RIGHT and the comment describes the very
# defect this mutant reintroduces. That is a live invitation to a future builder to "fix" the code to match
# its own comment, and G-PROV-c would only catch it on a box. Filed by r67 as a product finding (REVIEW-r67
# §5); the reviewer does not edit product code, and this mutant does not repair it either — it is anchored
# so that the comment's presence or absence cannot affect whether the mutation lands.
set -eu

f="cmd/scd/provision_refresh_dark.go"
[ -f "${f}" ] || { echo "mutant g-prov-c-dark-lockout: ${f} missing" >&2; exit 1; }

# --- ANCHORS, on SITES: both handlers, and the two lines the insertions attach to ------------------------
if [ "$(grep -cF 'func (s *server) handleProvisionRefresh(' "${f}")" != "1" ]; then
    echo "mutant g-prov-c-dark-lockout: handleProvisionRefresh is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF 'func (s *server) handleProvisionDark(' "${f}")" != "1" ]; then
    echo "mutant g-prov-c-dark-lockout: handleProvisionDark is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	if s.loadoutPath == "" {' "${f}")" != "1" ]; then
    echo "mutant g-prov-c-dark-lockout: the refresh's not-configured guard is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	log.Printf("scd: provision/dark — end-of-provisioning acknowledged' "${f}")" != "1" ]; then
    echo "mutant g-prov-c-dark-lockout: the dark acknowledgment is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# THE PROPERTY MUST BE ABSENT BEFORE THIS MUTANT ADDS IT. A mutant that "adds" a lockout to a tree that
# already has one would apply, compile, and certify nothing — the no-op failure mode this exam's own
# G0.3f exists for.
if grep -qF 'darkLockout' "${f}"; then
    echo "mutant g-prov-c-dark-lockout: a dark lockout ALREADY EXISTS in ${f} — this mutant would be a no-op" >&2
    echo "  and would certify nothing. Either the product grew the defect G-PROV-c forbids, or this mutant" >&2
    echo "  has ROTTED against a rename. Re-author it." >&2
    exit 1
fi

# --- THE MUTATION, THREE INSERTIONS ----------------------------------------------------------------------
# (1) the flag.
perl -0pi -e 's|\Q// handleProvisionRefresh atomically swaps the loadout manifest\E|// MUTANT g-prov-c-dark-lockout: the provisioning window the docs never gave the box\nvar darkLockout bool\n\n// handleProvisionRefresh atomically swaps the loadout manifest|' "${f}"
# (2) the refusal it powers, on the refresh path, ahead of everything.
perl -0pi -e 's|\Q	if s.loadoutPath == "" {\E|\tif darkLockout { // MUTANT g-prov-c-dark-lockout\n\t\thttp.Error(w, "provisioning window closed (dark)", http.StatusConflict)\n\t\treturn\n\t}\n\tif s.loadoutPath == "" {|' "${f}"
# (3) dark closes it.
perl -0pi -e 's|\Q	log.Printf("scd: provision/dark — end-of-provisioning acknowledged\E|\tdarkLockout = true // MUTANT g-prov-c-dark-lockout\n\tlog.Printf("scd: provision/dark — end-of-provisioning acknowledged|' "${f}"

# --- Verify against CODE ---------------------------------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-prov-c-dark-lockout' "${f}")" != "3" ]; then
    echo "mutant g-prov-c-dark-lockout: all three insertions must land; marker count is not 3" >&2
    exit 1
fi
if ! grep -qF 'var darkLockout bool' "${f}"; then
    echo "mutant g-prov-c-dark-lockout: the flag did not land" >&2
    exit 1
fi
if ! grep -qF 'http.StatusConflict' "${f}"; then
    echo "mutant g-prov-c-dark-lockout: the 409 refusal did not land" >&2
    exit 1
fi
if ! grep -qF 'darkLockout = true' "${f}"; then
    echo "mutant g-prov-c-dark-lockout: dark does not close the window — the third insertion did not land" >&2
    exit 1
fi

# --- Over-application ------------------------------------------------------------------------------------
#  - DARK MUST STILL ANSWER 200. The finding is that dark acquires a SIDE EFFECT, never that dark breaks.
#    If dark itself stopped acknowledging, G-PROV-c would red on the wrong assertion and the mutant would
#    be measuring something no operator would ever hit.
if ! grep -qF '`{"acknowledged":true}`' "${f}"; then
    echo "mutant g-prov-c-dark-lockout: over-applied — dark's own acknowledgment was disturbed" >&2
    exit 1
fi
#  - THE ATOMIC PROMOTE MUST SURVIVE UNTOUCHED: that is G-PROV-b's subject, and a RED in both arms would
#    make this mutant unable to isolate the property it is for.
if ! grep -qF 'if err := os.WriteFile(tmpPath, body, 0o600); err != nil {' "${f}"; then
    echo "mutant g-prov-c-dark-lockout: over-applied — G-PROV-b's staged write was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if err := os.Rename(tmpPath, s.loadoutPath); err != nil {' "${f}"; then
    echo "mutant g-prov-c-dark-lockout: over-applied — G-PROV-b's atomic promote was disturbed" >&2
    exit 1
fi
#  - THE REFUSAL MUST BE REACHED ONLY AFTER DARK. If it were unconditional, G-PROV-b would red too and the
#    RED would mean "refresh is broken" rather than "dark invented a lockout".
if grep -qF 'if true { // MUTANT g-prov-c-dark-lockout' "${f}"; then
    echo "mutant g-prov-c-dark-lockout: over-applied — the lockout is unconditional, not dark-gated" >&2
    exit 1
fi

# --- GUARD THE DIFF: NOTHING out, 7 in, one file ---------------------------------------------------------
# The zero is the load-bearing half and it is asserted, not assumed: this mutant expresses a NEGATIVE
# property, so a mutation that removed anything would be reaching for a deletion that cannot express it.
# (r67 authored this guard as -2/+10 by counting the perl substitutions rather than measuring the diff.
# --verify-applies reported it ROTTED on the first run. Corrected against the measured diff — which is the
# same law the mutation itself is written under: MEASURE THE MUTATION, NEVER REASON IT.)
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ] || [ "${added}" != "7" ]; then
    echo "mutant g-prov-c-dark-lockout: the diff against HEAD in ${f} is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation ADDS a flag, a dark-gated 409 on refresh, and the assignment that sets it:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- ':!'"${f}"; then
    echo "mutant g-prov-c-dark-lockout: over-applied — a file other than ${f} was modified" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-prov-c-dark-lockout: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-prov-c-dark-lockout applied: dark now closes the provisioning window and a post-dark refresh answers 409"
