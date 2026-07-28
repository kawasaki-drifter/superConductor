#!/usr/bin/env sh
# MUTANT (G-Q4-a) — THE defect this unit exists for, re-committed: the banner tells the developer to
# `cd` into a directory that is not there. `app/` was retired in 35ccdca and the instruction outlived it
# by months. This is the pre-registered mutant from CONTRACT.md ("re-add a `cd <missing-dir>`").
#
# It deliberately does NOT say `swift run` — so it is G-Q4-a's mutant alone, and a red here cannot be
# credited to G-Q4-b's scanner catching the same line by accident.
#
# G-Q4-a must go RED: `app/` does not exist, and the line is a printf, which is instruction text.
set -eu

perl -pi -e "s{^printf '  log}{printf '  cd app \&\& ./scd-ui\\\\n'\nprintf '  log}" scripts/run.sh

# Verify against the FILE, not against perl's exit status (a no-op substitution exits 0).
if ! grep -qF "printf '  cd app && ./scd-ui" scripts/run.sh; then
    echo "gq4a-readd-dead-cd: mutation did not apply — no 'cd app' instruction in scripts/run.sh" >&2
    exit 1
fi
# ...and the premise the gate rests on: the directory really is absent. If someone recreates app/, this
# mutant silently stops being a defect, and a green gate would be honest instead of vacuous.
if [ -d app ]; then
    echo "gq4a-readd-dead-cd: app/ EXISTS — this mutant is not a defect on this tree; it certifies nothing" >&2
    exit 1
fi
exit 0
