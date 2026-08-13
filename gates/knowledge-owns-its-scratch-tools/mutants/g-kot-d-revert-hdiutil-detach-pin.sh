#!/usr/bin/env sh
# MUTANT (G-KOT-d) — the sweep NAMES its RELEASE tool too (24SWEEP-P5, the "six-spawn fix" residual).
#
# Certifying mutant for the detach-substitution arm. The fix pins `hdiutilBinary` at the `hdiutil detach`
# release call. Reverting THAT CALL SITE to bare `exec.Command("hdiutil", "detach", img.dev)` reintroduces the
# substitution defect at the release step: the os.Stat guard still passes on the (absolute) const, the
# enumeration (`hdiutil info`) still uses the pin, so the orphan IS enumerated — but the detach now searches
# PATH, so under G-KOT-d's decoy PATH (a decoy `hdiutil` that passes `info` through to the genuine tool and
# NO-OPS `detach`) the release binds the decoy, exits 0 without acting, the orphan survives mounted, and the
# sweep reports no error. A poisoned box that "reports clean" while the plaintext stays attached. If G-KOT-d
# stays GREEN under this, the detach pin was never observed.
#
# The .gate targets G-KOT-d specifically. This mutant leaves the info/diskutil pins intact.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/knowledge-owns-its-scratch-tools
set -eu

target=services/knowledge/scratch_sweep_darwin.go
if [ ! -f "${target}" ]; then
    echo "g-kot-d: ${target} missing — knowledge scratch sweep unbuilt." >&2
    exit 1
fi

perl -i -pe 's/\Qexec.Command(hdiutilBinary, "detach", img.dev)\E/exec.Command("hdiutil", "detach", img.dev)/' "${target}"

# Verify against CODE (docs/04 #5): the pinned release exec is gone, the bare-name is back.
if grep -q 'exec.Command(hdiutilBinary, "detach", img.dev)' "${target}"; then
    echo "g-kot-d: exec.Command(hdiutilBinary, \"detach\", img.dev) still present — the pin was not reverted" >&2
    exit 1
fi
if ! grep -q 'exec.Command("hdiutil", "detach", img.dev)' "${target}"; then
    echo "g-kot-d: bare exec.Command(\"hdiutil\", \"detach\", img.dev) not present — mutation did not apply" >&2
    exit 1
fi
exit 0
