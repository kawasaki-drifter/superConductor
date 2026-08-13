#!/usr/bin/env sh
# MUTANT (G-SWT-b) — the CONTROL is a LIVE assertion, not a rubber stamp (r107 --verify-coverage lesson,
# CONTRACT §"Owed at acceptance" #2).
#
# G-SWT-b runs the genuine /bin/ps on the real PATH (no decoy) and asserts the sustained ~400 MB hold against
# a 100 MB cap is OOM-killed — that is what proves G-SWT-a's substitution RED is caused by the DECOY, not by
# this box being unable to OOM-kill or by a broken probe. But a control that cannot fail certifies nothing.
# This mutant DISABLES the RSS watchdog at the source the CONTRACT names ("never fire the OOM kill"): it raises
# the OOM comparison threshold by 1<<40 KB (~1 PB) so `rssKB(pid) > lim.MaxRSSKB + (1<<40)` is never true for
# any realistic resident set — the OOM branch never fires. G-SWT-b must go RED (Outcome==ok where it asserts
# oom); if it stays GREEN, its oom assertion observed absence, not enforcement, and G-SWT-a's RED-attribution
# is worthless.
#
# This mutation keeps rssKB genuinely measuring and every variable used (no unreachable code, no unused
# `rss`/`total`) — it is a real, shippable regression: a wrong unit / stray slack on the cap silently
# unenforces MaxRSSKB, exactly the containment failure docs/00 §3 forbids.
#
# (Neutering the OOM firing also reds G-SWT-a — with the watchdog defeated the decoy is moot and its hold also
# completes as ok. That overlap is expected, as G-SJB-b's network flip also reds L1.2's TestG12a; the .gate
# below targets G-SWT-b specifically, which is what this mutant certifies.)
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/sandbox-owns-its-watchdog-tool
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g-swt-b: ${target} missing — sandbox unbuilt." >&2
    exit 1
fi

# Raise the OOM comparison threshold so the watchdog never fires (the "never fire the OOM kill" form).
perl -i -pe 's/if rssKB\(pid\) > lim\.MaxRSSKB \{/if rssKB(pid) > lim.MaxRSSKB + (1<<40) {/' "${target}"

# Verify against CODE (docs/04 #5), not a comment: the genuine comparison is gone, the raised one is in.
if grep -qE 'if rssKB\(pid\) > lim\.MaxRSSKB \{' "${target}"; then
    echo "g-swt-b: the genuine OOM comparison is still present — the threshold was not raised; mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if rssKB(pid) > lim.MaxRSSKB + (1<<40) {' "${target}"; then
    echo "g-swt-b: the raised OOM threshold is not present — the watchdog was not disabled; mutation did not apply" >&2
    exit 1
fi
exit 0
