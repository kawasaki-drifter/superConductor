#!/usr/bin/env sh
# MUTANT for G-SHRED-i (a half that DIES does not take the report with it — 24STAGE-P5, prover pass 40).
#
# THE DEFECT, and it is the state this package shipped in for its whole life: nothing catches a half that
# stops. `attempt` becomes a plain call. Every error path is intact, the switch below is untouched, the
# observation still runs for every half that returns — and the ONE outcome the composition had no vocabulary
# for goes back to being an unwind through the whole call stack.
#
# MEASURED on the real binaries before obligation 5 (prover pass 40): the fourth half's Destroy allocated an
# artefact's APPARENT size, so a sparse file killed it mid-flight. The staging half is LAST, so the key halves
# had ALREADY RUN — the key canary exists=false, irreversibly, moments earlier — and what the operator
# received at /v1/operator/zeroize was a bare `EOF`: no status, no body, no survivor list, ShredError never
# assembled at all. At the BOOT call site there is no recover anywhere, so scd dies before it binds and
# launchd KeepAlive restarts it into the same artefact forever.
#
# G-SHRED-a…G-SHRED-h cannot see this and that is the reviewer's blind spot, not an oversight in them: every
# fixture half in this package RETURNS, so the whole gated space was "which error did it return".
#
# EFFECT: the panic escapes cryptoshred.Shred -> G-SHRED-i RED (the fixture's own recover catches it and
# asserts on it, so the finding is reported rather than crashing the binary).
set -eu

f="core/cryptoshred/cryptoshred.go"
[ -f "${f}" ] || { echo "mutant g-shred-i-destroy: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'err = &deathError{name: name, stage: stage, value: r}' "${f}")" != "1" ]; then
    echo "mutant g-shred-i-destroy: attempt()'s recovery is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	defer func() {\E\n\Q		if r := recover(); r != nil {\E\n\Q			err = &deathError{name: name, stage: stage, value: r}\E\n\Q		}\E\n\Q	}()\E\n#\t// MUTANT g-shred-i-destroy: a half whose destruction DIES unwinds past the composition and the report is\n\t// never assembled — the operator gets a bare EOF, and at boot scd dies before it binds.\n#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-shred-i-destroy' "${f}" || { echo "mutant g-shred-i-destroy: marker not present after mutation" >&2; exit 1; }
# The DELETION post-check: the destruction's recovery must be GONE.
if grep -qF 'err = &deathError{name: name, stage: stage, value: r}' "${f}"; then
    echo "mutant g-shred-i-destroy: attempt()'s recovery SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application: the OBSERVATION's recovery must survive. This mutant is about the destruction half only;
# if both went, it would red G-SHRED-i for a reason it did not name and certify neither honestly.
if ! grep -qF 'gone, err = false, &deathError{name: name, stage: "observation", value: r}' "${f}"; then
    echo "mutant g-shred-i-destroy: over-applied — the OBSERVATION's recovery was disturbed" >&2
    exit 1
fi
# ...and every half is still attempted, and the report is still assembled from the observation.
if ! grep -qF 'derr := attempt(name, "destruction", h.Destroy)' "${f}"; then
    echo "mutant g-shred-i-destroy: over-applied — the destruction is no longer attempted per half" >&2
    exit 1
fi
if ! grep -qF 'case !gone:' "${f}"; then
    echo "mutant g-shred-i-destroy: over-applied — the still-there arm (G-SHRED-a) was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: five lines out, two in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "5" ] || [ "${added}" != "2" ]; then
    echo "mutant g-shred-i-destroy: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation removes attempt()'s five-line deferred recover and adds a two-line marker:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "mutant g-shred-i-destroy: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-shred-i-destroy applied: a destruction that dies unwinds past the report"
