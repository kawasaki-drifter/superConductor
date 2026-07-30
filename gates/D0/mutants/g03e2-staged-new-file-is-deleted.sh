#!/usr/bin/env sh
# MUTANT (G0.3e, half 2) — the created-path arm stops asking whether the SNAPSHOT already holds the
# path, so every path absent at base is deleted and unstaged: including the operator's own staged-new
# file, which was dirty before the mutant ran and is not the mutant's to remove.
#
# This is the exact failure `snapshot_dirty` was added to prevent, and the carve-out this mutant deletes
# is the only thing standing between "restore the tree" and "delete the operator's uncommitted work".
# The two halves of half 2 are DIFFERENT MECHANISMS — the copy-back (mutant
# g03e2-restore-reverts-to-head) returns MODIFIED content; this carve-out protects CREATED content — and
# an applying sibling certifies its own half and nothing else.
#
# A REAL BUG SOMEONE COULD SHIP: "a path that does not exist at base was created by the mutation" is a
# true sentence about every mutant and a false one about the tree, and the three-line carve-out that
# separates them reads like a fast path.
#
# Verified against CODE: the anchor is the carve-out's condition line with its eight-space indent.
set -eu

before="$(grep -cF '        if [ -n "${rt_sd}" ] && [ -f "${rt_sd}/${rt_p}" ]; then' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03e2-staged-new-file-is-deleted: expected exactly 1 snapshot carve-out in the created-path" >&2
    echo "                                  arm of scripts/mutants.sh, found ${before}. restore_tree" >&2
    echo "                                  has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/        if \[ -n "\$\{rt_sd\}" \] && \[ -f "\$\{rt_sd\}\/\$\{rt_p\}" \]; then/        if false; then # MUTANT g03e2-staged-new-file-is-deleted/' scripts/mutants.sh

if grep -qF '        if [ -n "${rt_sd}" ] && [ -f "${rt_sd}/${rt_p}" ]; then' scripts/mutants.sh; then
    echo "g03e2-staged-new-file-is-deleted: the carve-out survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if false; then # MUTANT g03e2-staged-new-file-is-deleted' scripts/mutants.sh; then
    echo "g03e2-staged-new-file-is-deleted: the replacement is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
