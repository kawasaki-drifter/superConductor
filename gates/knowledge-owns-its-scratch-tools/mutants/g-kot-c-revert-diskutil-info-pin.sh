#!/usr/bin/env sh
# MUTANT (G-KOT-c) — the sweep NAMES its ownership tool too (24SWEEP-P5, the "six-spawn fix" residual).
#
# Certifying mutant for the diskutil-substitution arm. The fix pinned `const diskutilBinary = "/usr/sbin/diskutil"`
# and uses it at the `diskutil info <dev>` ownership test (deviceVolumeName, which reads the Volume Name that
# decides whether a device is a mission scratch). Reverting THAT CALL SITE to bare `exec.Command("diskutil",
# "info", dev)` reintroduces the substitution defect: the os.Stat guard still passes on the (absolute) const,
# but the exec now searches PATH, so under G-KOT-c's decoy PATH the decoy `diskutil` binds and returns an
# empty Volume Name, the prefix test `HasPrefix(name, "sc-")` fails, the real orphan is skipped silently, and
# the sweep returns no error while the orphan survives mounted. If G-KOT-c stays GREEN under this, the diskutil
# pin was never observed by anything — exactly 24SWEEP-P5's "blind" measurement.
#
# The .gate targets G-KOT-c specifically. This mutant leaves the hdiutil pins intact, so a/b/d are unaffected.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/knowledge-owns-its-scratch-tools
set -eu

target=services/knowledge/scratch_sweep_darwin.go
if [ ! -f "${target}" ]; then
    echo "g-kot-c: ${target} missing — knowledge scratch sweep unbuilt." >&2
    exit 1
fi

perl -i -pe 's/\Qexec.Command(diskutilBinary, "info", dev)\E/exec.Command("diskutil", "info", dev)/' "${target}"

# Verify against CODE (docs/04 #5): the pinned ownership-test exec is gone, the bare-name is back.
if grep -q 'exec.Command(diskutilBinary, "info", dev)' "${target}"; then
    echo "g-kot-c: exec.Command(diskutilBinary, \"info\", dev) still present — the pin was not reverted" >&2
    exit 1
fi
if ! grep -q 'exec.Command("diskutil", "info", dev)' "${target}"; then
    echo "g-kot-c: bare exec.Command(\"diskutil\", \"info\", dev) not present — mutation did not apply" >&2
    exit 1
fi
exit 0
