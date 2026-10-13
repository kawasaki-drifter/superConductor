#!/usr/bin/env sh
# MUTANT (G-P41-ORPHAN) — the sweep walks every matching orphan and reports it, but the removal itself
# is dropped. This is `24SPILL-P41`'s own shipped shape one refactor over: a predicate that correctly
# FINDS the orphan is not the same thing as a predicate that RECLAIMS it, and the fix this gate guards is
# exactly the line that closes that gap (`services/knowledge/publish_sweep.go`'s `os.Remove(m)` call).
#
# A REAL BUG SOMEONE COULD SHIP: nothing about the mutated function looks wrong by inspection — it still
# globs the right pattern, still Lstats every match, still refuses non-regular files, still reports per-file
# errors. It simply never calls Remove and never records anything in `removed`. `TestP41_...` catches this
# at `len(removed) == 0`, which is exactly the observable the fixture exists to drive: a 2 MB, non-zero,
# kill-produced orphan that the sweep walks straight past.
#
# `strings` goes with the deleted line — its only use in this file was `strings.TrimPrefix` on the line
# being removed, so leaving the import would fail the build, and a compile-error red certifies nothing.
#
# Verified against CODE: the anchor is the exact `os.Remove`/`removed = append` block and the `strings`
# import path, both matched with their punctuation; the post-conditions assert the removal call is gone,
# the glob/Lstat/non-regular-file checks survive, and the package still compiles (no stray `strings` use).
set -eu
f=services/knowledge/publish_sweep.go

nremove="$(grep -c 'if rerr := os.Remove(m); rerr != nil {' "${f}")"
nglob="$(grep -c 'matches, err := filepath.Glob(filepath.Join(dir, pattern))' "${f}")"
nimport="$(grep -c '"strings"' "${f}")"
if [ "${nremove}" -ne 1 ] || [ "${nglob}" -ne 1 ] || [ "${nimport}" -ne 1 ]; then
    echo "gp41-sweep-finds-but-never-removes: expected exactly one Remove call, one Glob call and one" >&2
    echo "                                    strings import in ${f}; found ${nremove}, ${nglob}," >&2
    echo "                                    ${nimport}. SweepOrphanedPublish has been reshaped —" >&2
    echo "                                    re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\tif rerr := os\.Remove\(m\); rerr != nil \{\n\t\t\terrs = append\(errs, fmt\.Errorf\("orphan publish sweep: removing %q \(%d bytes\): %w",\n\t\t\t\tm, fi\.Size\(\), rerr\)\)\n\t\t\tcontinue\n\t\t\}\n\t\tremoved = append\(removed, strings\.TrimPrefix\(m, dir\+string\(filepath\.Separator\)\)\)\n//' "${f}"
perl -0pi -e 's/\t"strings"\n//' "${f}"

if grep -q 'os.Remove(m)' "${f}"; then
    echo "gp41-sweep-finds-but-never-removes: the Remove call survived — mutation did not apply" >&2
    exit 1
fi
if grep -q '"strings"' "${f}"; then
    echo "gp41-sweep-finds-but-never-removes: the now-unused strings import survived; the package would" >&2
    echo "                                    fail to compile and the gate would red for the wrong" >&2
    echo "                                    reason." >&2
    exit 1
fi
if ! grep -q 'matches, err := filepath.Glob(filepath.Join(dir, pattern))' "${f}"; then
    echo "gp41-sweep-finds-but-never-removes: the glob discovery was removed too. This mutant must leave" >&2
    echo "                                    it standing, or a RED cannot attribute to the missing" >&2
    echo "                                    removal specifically." >&2
    exit 1
fi
if ! grep -q 'if !fi.Mode().IsRegular() {' "${f}"; then
    echo "gp41-sweep-finds-but-never-removes: the non-regular-file refusal was removed too — re-author" >&2
    echo "                                    this mutant to isolate the removal step alone." >&2
    exit 1
fi
exit 0
