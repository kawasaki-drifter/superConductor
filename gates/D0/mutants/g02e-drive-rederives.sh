#!/usr/bin/env sh
# MUTANT (G0.2e) — the builder guard re-derives the comparison instead of asking the one rule.
#
# drive.sh is THE ONE LIVE ENFORCEMENT of "the builder cannot write the exam". MEASURED at 7d3c9544:
# `.git/hooks/pre-commit` does not exist and core.hooksPath is unset, so the --staged guard the
# pre-commit config declares has never run; and the worktree mode's only caller in the tree is G0.2a,
# inside a scratch repo. So this line is the whole control, and this mutation is 24EXAM-P1 at the
# site that actually matters: a builder landing `gates/D0/café_test.go` walks straight past, the loop
# carries on, and the file it authored really does decide done — `go test -tags gate ./gates/...`
# runs it.
#
# A REAL BUG SOMEONE COULD SHIP: this is not a regression, it is what the line said until 4be26bf8.
# Re-deriving a comparison at the call site is the default thing to write; the whole point of
# gates_touched() is that the rule has ONE implementation, and nothing but this mutant notices when
# a fifth one grows back.
#
# It must NOT red the `ordinary-code` arm: an anchored grep still accepts core/new.go, so the loop
# still runs. A guard that stops on everything has stopped the project, not protected the exam.
#
# Verified against CODE: the builder guard's condition, exactly one occurrence.
set -eu

before='  if [ "$before" != "$after" ] && gates_touched --range "$before" "$after"; then'
n="$(grep -cF "${before}" drive.sh)"
if [ "${n}" -ne 1 ]; then
    echo "g02e-drive-rederives: expected exactly 1 builder guard condition in drive.sh, found ${n}." >&2
    echo "                      The guard has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's{  if \[ "\$before" != "\$after" \] && gates_touched --range "\$before" "\$after"; then}{  if [ "\$before" != "\$after" ] && git diff --name-only "\$before" "\$after" | grep -q '"'"'^gates/'"'"'; then # MUTANT g02e-drive-rederives}' drive.sh

if grep -qF "${before}" drive.sh; then
    echo "g02e-drive-rederives: the gates_touched call survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g02e-drive-rederives' drive.sh; then
    echo "g02e-drive-rederives: the inline grep is not present — mutation did not apply" >&2
    exit 1
fi
if ! bash -n drive.sh 2>/dev/null; then
    echo "g02e-drive-rederives: the mutated driver is not valid shell — it would red every arm" >&2
    exit 1
fi
exit 0
