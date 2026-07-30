#!/usr/bin/env sh
# MUTANT for G-STG-m (the boot sweep cannot stop the appliance coming up — 24STAGE-P5 obligation 9), on the
# SHIPPED BINARY. This is the row's worst measured outcome, restored exactly.
#
# THE DEFECT is the same two lines g-stg-l-as-shipped removes — the window clamp and the feasibility refusal —
# and the reason this mutant exists SEPARATELY is that the two gates observe different things and only one of
# them can see this: G-STG-l drives the composition at the importable layer, and what died at boot was the
# PROCESS. Measured on the shipped binary (prover pass 40): scd dies at the boot sweep — before the registry,
# before /v1/status, BEFORE IT BINDS. Run dir empty, no `address` file, the artefact untouched. Under superd's
# launchd KeepAlive that is a PERMANENT CRASH LOOP with the mission plaintext still readable, self-sustaining
# because the one artefact that kills the process is the one the process would have had to destroy to stop
# killing itself.
#
# It is also the outcome the comment eleven lines above that call claims to have avoided — "it is deliberately
# NOT log.Fatalf … it converts a leak into an appliance that can never come up — the worse version". A panic
# in the sweep is that log.Fatalf reached by another route, and nothing observed the property that comment
# asserts until this gate: G-STG-e boots the binary and asks whether the plaintext is GONE, which is
# scale-invariant, and G-STG-i treats a daemon that does not come up as a log line.
#
# EFFECT: the daemon never binds over a staging dir holding one sparse artefact, while an identical boot over
# an ordinary staging dir binds in ~2.4 s -> G-STG-m RED (and its control is what makes that a finding rather
# than an unfit host).
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-stg-m-kills-the-daemon: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'window := int64(shredWindowBytes)' "${f}")" != "1" ]; then
    echo "mutant g-stg-m-kills-the-daemon: the fixed window is not where this mutant expects it — ROTTED; re-author" >&2
    exit 1
fi
if [ "$(grep -cF 'if need := fi.Size() - allocated; need > available {' "${f}")" != "1" ]; then
    echo "mutant g-stg-m-kills-the-daemon: the feasibility refusal is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -0pi -e 's#\Q	window := int64(shredWindowBytes)\E\n\Q	if size < window {\E\n\Q		window = size\E\n\Q	}\E#\twindow := size // MUTANT g-stg-m-kills-the-daemon: the window IS the artefact#' "${f}"
perl -0pi -e 's#\Q	if need := fi.Size() - allocated; need > available {\E#\tif need := fi.Size() - allocated; false \&\& need > available { // MUTANT g-stg-m-kills-the-daemon: nothing is unprocessable#' "${f}"

# --- Verify against CODE, both halves -----------------------------------------------------------------
if [ "$(grep -cF 'MUTANT g-stg-m-kills-the-daemon' "${f}")" != "2" ]; then
    echo "mutant g-stg-m-kills-the-daemon: both halves of the mutation must land; markers found:" >&2
    grep -nF 'MUTANT g-stg-m-kills-the-daemon' "${f}" >&2 || true
    exit 1
fi
if grep -qF 'window := int64(shredWindowBytes)' "${f}"; then
    echo "mutant g-stg-m-kills-the-daemon: the fixed window SURVIVES — half the mutation did not land." >&2
    exit 1
fi
if ! grep -qF 'false && need > available' "${f}"; then
    echo "mutant g-stg-m-kills-the-daemon: the feasibility refusal is still live — half the mutation did not land." >&2
    exit 1
fi

# Over-application: the BOOT SEAM must be untouched. This mutant is about a destruction that dies, not about a
# sweep that is missing (g-stg-e) or one whose failure is discarded (g-stg-m-fails-silently) — and the boot
# line is the one place where confusing the three would certify the wrong thing.
if [ -n "$(git diff --name-only HEAD -- cmd/scd/main.go)" ]; then
    echo "mutant g-stg-m-kills-the-daemon: over-applied — cmd/scd/main.go was modified" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- core/cryptoshred/cryptoshred.go)" ]; then
    echo "mutant g-stg-m-kills-the-daemon: over-applied — the composition's own recovery was modified" >&2
    exit 1
fi

# GUARD THE DIFF: five lines out, two in, in this file only.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "5" ] || [ "${added}" != "2" ]; then
    echo "mutant g-stg-m-kills-the-daemon: the mutation's diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build -tags gate ./cmd/scd/ 2>&1); then
    echo "mutant g-stg-m-kills-the-daemon: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-stg-m-kills-the-daemon applied: the boot sweep dies in the allocator again"
