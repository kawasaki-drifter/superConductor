#!/usr/bin/env sh
# MUTANT (G1.2e) — the RSS-polling watchdog kills an over-budget process.
#
# Neuter the SIGKILL on MaxRSSKB breach by making the breach condition unreachable (`if false`). The
# allocator past the cap is then never killed by the RSS watchdog; the wall timer (still active) or a
# Python MemoryError ends it instead, so the outcome is NOT `oom` and G1.2e goes red. Darwin ignores
# setrlimit AS/DATA (spike Caveat 1), so this poll IS the memory enforcement — removing it must be
# visible.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L1.2  (livegate)
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g12e: ${target} missing — L1.2 unbuilt." >&2
    exit 1
fi

perl -i -pe 's/if rssKB\(pid\) > lim\.MaxRSSKB \{/if false { \/\/ MUTANT-me rss kill neutered/' "${target}"

# Verify against CODE (docs/04 #5).
if ! grep -q 'MUTANT-me rss kill neutered' "${target}"; then
    echo "g12e: the skip-rss-kill mutation did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if grep -q 'rssKB(pid) > lim.MaxRSSKB' "${target}"; then
    echo "g12e: the RSS breach condition is still present — arm not neutered" >&2
    exit 1
fi
exit 0
