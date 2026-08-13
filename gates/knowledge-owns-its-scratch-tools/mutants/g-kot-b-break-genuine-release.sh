#!/usr/bin/env sh
# MUTANT (G-KOT-b) — the CONTROL is a LIVE assertion, not a rubber stamp (r107 --verify-coverage lesson,
# CONTRACT §"Owed at acceptance" #2).
#
# G-KOT-b runs the genuine hdiutil/diskutil on the real PATH and asserts the orphan IS force-detached — that
# is what proves G-KOT-a/c/d's substitution REDs are caused by the DECOY, not by this box being unable to
# sweep RAM scratch. But a control that cannot fail certifies nothing. This mutant breaks the genuine release
# by regressing the release VERB — `hdiutil detach` → `hdiutil info` (24SWEEP-P1's class, a verb that reports
# success without releasing) — so on the genuine PATH the orphan is NOT taken down. G-KOT-b must go RED (the
# orphan survives where it asserts released); if it stays GREEN, its release assertion observed absence, not a
# genuine detach, and the whole unit's RED-attribution is worthless.
#
# The .gate targets G-KOT-b specifically. (This verb regression would also red a/c/d, but those are scoped out
# by their own .gate patterns.)
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/knowledge-owns-its-scratch-tools
set -eu

target=services/knowledge/scratch_sweep_darwin.go
if [ ! -f "${target}" ]; then
    echo "g-kot-b: ${target} missing — knowledge scratch sweep unbuilt." >&2
    exit 1
fi

# Regress the release verb: detach → info. Keeps the pinned binary; changes what it is asked to do, so nothing
# is actually released on the genuine PATH.
perl -i -pe 's/\Qexec.Command(hdiutilBinary, "detach", img.dev)\E/exec.Command(hdiutilBinary, "info", img.dev)/' "${target}"

# Verify against CODE (docs/04 #5): the release verb is now the no-op `info`, the genuine `detach` call is gone.
if grep -q 'exec.Command(hdiutilBinary, "detach", img.dev)' "${target}"; then
    echo "g-kot-b: the genuine detach call is still present — the verb was not regressed" >&2
    exit 1
fi
if ! grep -q 'exec.Command(hdiutilBinary, "info", img.dev)' "${target}"; then
    echo "g-kot-b: the detach→info regression did not land — mutation did not apply" >&2
    exit 1
fi
exit 0
