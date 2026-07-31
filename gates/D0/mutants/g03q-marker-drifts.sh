#!/usr/bin/env sh
# MUTANT (G0.3q) — THE ANTI-ROT TOOTH. The runner's temp-commit grows its own marker literal, and the
# detector is left reading the old one.
#
# CONTRACT.md requires the residue to be created by the runner's OWN temp-commit path rather than by
# a second implementation of it, and records why: a marker that drifts in one place and not the other
# must BREAK this gate instead of rotting it silently. That requirement is not observable from
# outside — "same code path, not a second implementation" has no runtime signature — so it is
# recorded as hole H-24EXAM-2 and THIS MUTANT IS THE ONLY THING THAT CLOSES IT.
#
# The mutation gives exam_temp_commit an inline message string instead of asking exam_marker(). The
# writer now stamps `temp-mutation <name>` while the reader still matches `temp-mutant `, so the
# detector reports CLEAN over a residue it created one line earlier. Nothing else in the tree would
# say a word: `--exam-mark` still succeeds, still moves HEAD, still leaves a clean worktree, and
# still prints its confirmation.
#
# A REAL BUG SOMEONE COULD SHIP: it is a refactor, not a mistake — inlining a two-line helper at its
# only two call sites is the sort of tidy-up that gets waved through, and the marker's single
# definition is the only thing making the round trip mean anything. This is the rot class H-r29-4 and
# 24MUT-P13 are already open on, aimed at the one seam where it would be silent.
#
# It must NOT red the clean half: a quiescent repository has no marker of either spelling.
#
# Verified against CODE: exam_temp_commit's commit invocation, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='      && git commit --no-verify -q -m "$(exam_marker "${etc_name}")" -- ${etc_paths} )'
n="$(grep -cF "${before}" "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g03q-marker-drifts: expected exactly 1 temp-commit invocation in exam_temp_commit," >&2
    echo "                    found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's{      && git commit --no-verify -q -m "\$\(exam_marker "\$\{etc_name\}"\)" -- \$\{etc_paths\} \)}{      && git commit --no-verify -q -m "temp-mutation \$\{etc_name\}" -- \$\{etc_paths\} ) # MUTANT g03q-marker-drifts}' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g03q-marker-drifts: the exam_marker call survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03q-marker-drifts' "${f}"; then
    echo "g03q-marker-drifts: the drifted literal is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
