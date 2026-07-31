#!/usr/bin/env sh
# MUTANT (G0.2d) — rename detection comes back on, so a rename is counted by a CORRUPTED source path.
#
# `--no-renames` is the least obvious flag in this rule and the easiest to drop as noise. What it
# protects, MEASURED rather than reasoned: with rename detection ON, `git status --porcelain -z`
# emits a rename as TWO records — `R  <new>\0<old>\0` — and the SECOND record carries NO status
# prefix. The record loop strips three characters from every record in worktree mode, so
#
#     gates/D0/GATES.md   ->   es/D0/GATES.md
#
# and MOVING A GATE FILE OUT OF THE EXAM ESCAPES THE RULE, in all three modes (measured: worktree,
# --staged and --range all fall from rc=1 to rc=0). Deleting the exam by renaming it is exactly the
# act docs/03 §2 exists to prevent, and the rule's own header claims to catch it.
#
# A REAL BUG SOMEONE COULD SHIP: `--no-renames` reads like a display preference. It is not — it is
# the reason every record has a uniform shape, and dropping it silently corrupts one path per rename
# while leaving every non-rename probe green.
#
# WHAT THIS MUTANT CANNOT REACH, recorded rather than assumed: rename-INTO-gates is UNAFFECTED,
# because the R record's own path field is already the DESTINATION. So the arm this reddens is
# `rename-out-of-gates`, which was added to G0.2d at acceptance precisely because this mutant had no
# target — see REVIEW-24EXAM-P1-24RUN-P11-accept.md §4.
#
# Verified against CODE: the three emit_paths command lines, not the three comment lines that also
# name the flag. (r32: a post-condition that matches a symbol inside a COMMENT certifies nothing.)
set -eu

f=scripts/check-gates-protected.sh
for line in \
    '    --staged) git diff --cached --name-only -z --no-renames ;;' \
    '    --range)  git diff --name-only -z --no-renames "${range_a}" "${range_b}" ;;' \
    '    *)        git status --porcelain -z --no-renames ;;'
do
    n="$(grep -cF "${line}" "${f}")"
    if [ "${n}" -ne 1 ]; then
        echo "g02d-rename-by-source: expected exactly 1 of [${line}] in ${f}, found ${n}." >&2
        echo "                       emit_paths has been reshaped — re-author this mutant." >&2
        exit 1
    fi
done

perl -0pi -e 's{    --staged\) git diff --cached --name-only -z --no-renames ;;}{    --staged) git diff --cached --name-only -z ;; # MUTANT g02d-rename-by-source}' "${f}"
perl -0pi -e 's{    --range\)  git diff --name-only -z --no-renames "\$\{range_a\}" "\$\{range_b\}" ;;}{    --range)  git diff --name-only -z "\$\{range_a\}" "\$\{range_b\}" ;; # MUTANT g02d-rename-by-source}' "${f}"
perl -0pi -e 's{    \*\)        git status --porcelain -z --no-renames ;;}{    *)        git status --porcelain -z ;; # MUTANT g02d-rename-by-source}' "${f}"

n="$(grep -cF '# MUTANT g02d-rename-by-source' "${f}")"
if [ "${n}" -ne 3 ]; then
    echo "g02d-rename-by-source: expected 3 mutated emit_paths lines, found ${n} — mutation did not apply" >&2
    exit 1
fi
if grep -qF 'name-only -z --no-renames' "${f}" || grep -qF 'porcelain -z --no-renames' "${f}"; then
    echo "g02d-rename-by-source: a --no-renames CALL survived — mutation did not fully apply" >&2
    exit 1
fi
exit 0
