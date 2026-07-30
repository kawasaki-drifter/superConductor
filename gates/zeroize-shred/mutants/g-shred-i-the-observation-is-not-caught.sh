#!/usr/bin/env sh
# MUTANT for G-SHRED-i (a half that DIES does not take the report with it — 24STAGE-P5). The builder's defect
# class 9: "Gone unguarded again — only Destroy recovered".
#
# THE DEFECT: the destruction is protected and the OBSERVATION is not. It is the more likely half of this fix
# to be written and the more dangerous half to omit, for two reasons. It arrives naturally — a panic was
# measured in a Destroy, so a Destroy is what gets wrapped — and by the time Gone runs, THE DESTRUCTION HAS
# ALREADY HAPPENED: the box is in the exact state the confirm boundary exists to report on, and the report is
# what stops being made. On this product both surviving Gone implementations re-walk a filesystem and stat
# every entry (stagingPlaintextGone, WorkingPlaintextGone), which is the same code the measured panic was in.
#
# EFFECT: a panic in a half's Gone escapes cryptoshred.Shred after its Destroy ran -> G-SHRED-i RED on the
# `an_observation_that_panics_is_never_an_absence` subtest.
set -eu

f="core/cryptoshred/cryptoshred.go"
[ -f "${f}" ] || { echo "mutant g-shred-i-observe: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'gone, err = false, &deathError{name: name, stage: "observation", value: r}' "${f}")" != "1" ]; then
    echo "mutant g-shred-i-observe: observe()'s recovery is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	defer func() {\E\n\Q		if r := recover(); r != nil {\E\n\Q			gone, err = false, &deathError{name: name, stage: "observation", value: r}\E\n\Q		}\E\n\Q	}()\E\n#\t// MUTANT g-shred-i-observe: an OBSERVATION that dies unwinds past the composition — the destruction has\n\t// already run, so the box is in the one state the report exists to describe and no report is made.\n#' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
grep -qF 'MUTANT g-shred-i-observe' "${f}" || { echo "mutant g-shred-i-observe: marker not present after mutation" >&2; exit 1; }
if grep -qF 'gone, err = false, &deathError{name: name, stage: "observation", value: r}' "${f}"; then
    echo "mutant g-shred-i-observe: observe()'s recovery SURVIVES — the mutation did not land." >&2
    exit 1
fi

# Over-application: the DESTRUCTION's recovery must survive — that is g-shred-i-destroy's subject, and a
# mutant that deleted both would red the gate without naming which half it was about.
if ! grep -qF 'err = &deathError{name: name, stage: stage, value: r}' "${f}"; then
    echo "mutant g-shred-i-observe: over-applied — the DESTRUCTION's recovery was disturbed" >&2
    exit 1
fi
if ! grep -qF 'gone, gerr := observe(name, h.Gone)' "${f}"; then
    echo "mutant g-shred-i-observe: over-applied — the observation is no longer made per half" >&2
    exit 1
fi
if ! grep -qF 'case gerr != nil:' "${f}"; then
    echo "mutant g-shred-i-observe: over-applied — the unobservable arm (G-SHRED-e) was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: five lines out, two in, nothing else in the file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "5" ] || [ "${added}" != "2" ]; then
    echo "mutant g-shred-i-observe: the mutation's diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation removes observe()'s five-line deferred recover and adds a two-line marker:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "mutant g-shred-i-observe: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-shred-i-observe applied: an observation that dies unwinds past the report"
