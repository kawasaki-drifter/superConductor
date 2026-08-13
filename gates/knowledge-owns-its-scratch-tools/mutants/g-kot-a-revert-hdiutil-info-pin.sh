#!/usr/bin/env sh
# MUTANT (G-KOT-a) — the boot sweep NAMES its enumeration tool (pinned absolute), not looks it up.
#
# Certifying mutant for the FINDING arm (24SWEEP-P4, CONTRACT §"Owed at acceptance" #1). The fix pinned
# `const hdiutilBinary = "/usr/bin/hdiutil"` and uses it at the `hdiutil info` enumeration call. Reverting
# THAT CALL SITE to a bare-name `exec.Command("hdiutil", "info")` reintroduces the defect: the os.Stat guard
# still checks the (still-absolute) const and passes, but the exec now searches PATH, so under G-KOT-a's decoy
# PATH the decoy `hdiutil` binds, emits an empty device list, ramBackedDevices enumerates ZERO orphans, and the
# sweep returns detached=[] errs=[] — a reported-CLEAN boot sweep while a real orphan's plaintext survives
# mounted. The load-bearing site is the exec USE, not the guard (builder REPORT-24SWEEP-P4). If G-KOT-a stays
# GREEN under this, it observes nothing.
#
# G-KOT-b (control) and c/d must be unaffected by this mutant — the diskutil/detach pins are untouched — so
# only the enumeration substitution is exercised. The .gate targets G-KOT-a specifically.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/knowledge-owns-its-scratch-tools
#                  (livegate: needs the genuine /usr/bin/hdiutil + /usr/sbin/diskutil and RAM-disk attach)
set -eu

target=services/knowledge/scratch_sweep_darwin.go
if [ ! -f "${target}" ]; then
    echo "g-kot-a: ${target} missing — knowledge scratch sweep unbuilt." >&2
    exit 1
fi

perl -i -pe 's/\Qexec.Command(hdiutilBinary, "info")\E/exec.Command("hdiutil", "info")/' "${target}"

# Verify against CODE (docs/04 #5), not a comment: the pinned enumeration exec is gone, the bare-name is back.
if grep -q 'exec.Command(hdiutilBinary, "info")' "${target}"; then
    echo "g-kot-a: exec.Command(hdiutilBinary, \"info\") still present — the pin was not reverted" >&2
    exit 1
fi
if ! grep -q 'exec.Command("hdiutil", "info")' "${target}"; then
    echo "g-kot-a: bare exec.Command(\"hdiutil\", \"info\") not present — mutation did not apply" >&2
    exit 1
fi
exit 0
