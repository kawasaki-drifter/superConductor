#!/usr/bin/env sh
# MUTANT (G-SWT-a) — the appliance owns its watchdog tool: rssKB NAMES `ps` (pinned absolute), not looks it up.
#
# Certifying mutant for the FINDING arm (24SBOX-P4, CONTRACT §"Owed at acceptance" #1). The fix pinned the
# watchdog's process-table tool: `const psBinary = "/bin/ps"` and rssKB reads it —
# `exec.Command(psBinary, "-axo", "pgid=,rss=")` — instead of the pre-fix bare-name
# `exec.Command("ps", "-axo", "pgid=,rss=")` off the daemon's ambient PATH. Reverting rssKB to the bare name
# reintroduces the defect: under G-SWT-a's decoy PATH, the bare-name lookup finds the FIRST `ps` (the decoy),
# the watchdog reads a poisoned process table (bogus pgid, never matching the run's group), the per-pgid RSS
# sum stays 0, the OOM kill never fires, and the sustained ~400 MB hold completes — Outcome==ok, NOT oom.
#
# The load-bearing site is rssKB, NOT NewRunner's os.Stat(psBinary) guard (the builder's bite-check proved
# this: the os.Stat guard passes because the real /bin/ps still exists — it never sees the decoy earlier on
# PATH). So this mutant deliberately touches ONLY the rssKB call and LEAVES the construction guard intact,
# reproducing prover pass 142 verbatim (outcome=ok / ~10s / decoyRan=true). If G-SWT-a stays GREEN under this,
# it observed nothing — the pin was unguarded.
#
# G-SWT-b (control, genuine PATH, no decoy) must STAY GREEN under this mutant — the bare-name lookup on the
# real PATH still finds the genuine /bin/ps, so the real RSS watchdog still OOM-kills.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/sandbox-owns-its-watchdog-tool
#                  (livegate: needs the genuine /usr/bin/sandbox-exec + /usr/bin/python3 + /bin/ps)
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g-swt-a: ${target} missing — sandbox unbuilt." >&2
    exit 1
fi

# Revert ONLY rssKB's resolution: the pinned const back to the bare-name ambient lookup (the pre-fix defect).
perl -i -pe 's/exec\.Command\(psBinary, "-axo", "pgid=,rss="\)/exec.Command("ps", "-axo", "pgid=,rss=")/' "${target}"

# Verify against CODE (docs/04 #5), not a comment: the pinned read in rssKB is gone and the bare-name is back.
if grep -q 'exec.Command(psBinary, "-axo"' "${target}"; then
    echo "g-swt-a: exec.Command(psBinary, ...) still present — the pin was not reverted; mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'exec.Command("ps", "-axo", "pgid=,rss=")' "${target}"; then
    echo "g-swt-a: bare-name exec.Command(\"ps\", ...) not present — the ambient lookup was not reintroduced" >&2
    exit 1
fi
exit 0
