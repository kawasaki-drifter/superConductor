#!/usr/bin/env sh
# MUTANT (G-Q4-a) — the SAME defect, written the way most shell is written: `echo` instead of `printf`.
#
# This is not a hypothetical spelling. scripts/run.sh already emits user-facing text with `echo` in three
# places (`:49` the unknown-argument message, `:164` the `--- scd.log ---` header, and the `echo` inside
# `:212`'s command substitution). A developer adding a line to the banner has a 50/50 chance of reaching
# for `echo`, and the resulting instruction is user-facing by exactly the same amount.
#
# G-Q4-a must go RED. If it stays green, the gate is keyed on the reviewer's choice of printf-spelling
# rather than on "text the script shows a human" — docs/03's named reviewer failure (a regex over source
# text that matched the shape the author happened to have in mind).
set -eu

perl -pi -e "s{^printf '  log}{echo '  cd app \&\& ./scd-ui'\nprintf '  log}" scripts/run.sh

if ! grep -qF "echo '  cd app && ./scd-ui'" scripts/run.sh; then
    echo "gq4a-echo-spelling: mutation did not apply — no echoed 'cd app' instruction in scripts/run.sh" >&2
    exit 1
fi
if [ -d app ]; then
    echo "gq4a-echo-spelling: app/ EXISTS — this mutant is not a defect on this tree" >&2
    exit 1
fi
exit 0
