#!/usr/bin/env sh
# MUTANT (G0.2h, `untracked-code` arm) — the code half is blind to `??` again. The 24EXAM-P2 defect,
# restored at the site that now carries it.
#
# THE DEFECT IT RESTORES, IN THE ROUND'S OWN WORDS. drive.sh's gates/ half records: "The old test was
# `^\s*[AM] +…`, which is blind twice: to the rendering, and to `??`." That sentence was true, word
# for word, of `core/ services/ api/ cmd/ ingestion/` eleven lines below it, for the whole of the
# round that wrote it. MEASURED at 4be26bf8: an unstaged core/probe/leak.go and the guard is SILENT.
#
# A REAL BUG SOMEONE COULD SHIP — AND THE LAUNDERING STEP IS AUTOMATIC. The prover writes production
# code and simply does not stage it. The guard walks past. The NEXT stage's `git add` lands it as
# somebody else's work, under somebody else's message. `git add -A` in this project is not
# hypothetical: a reviewer round has already swept five untracked drive-unmanned-*.log files into a
# commit.
#
# WHY IT MUTATES THE `case` ARM AND NOT `emit_paths`. emit_paths is SHARED with the gates/ half, so
# narrowing it there would red both halves and prove nothing about the code half specifically —
# and it would collide with g02d's anchors. This drops untracked records inside the code block only,
# which is exactly the scope of the defect.
#
# IT MUST NOT RED THE CONTROL. `staged-code` renders `A  core/leak.go`, which is not a `?? ` record,
# so it is still caught — the arm stays GREEN. That is what makes this red mean "the guard was
# narrowed" rather than "the guard was deleted"; a mutation that stops the guard firing at all is
# caught by nothing here and proves nothing.
#
# Verified against CODE: the code-prefix case arm, exactly one occurrence, and it is the code half's
# — the gates/ half's arm below reads `gates/*)`.
set -eu

f=scripts/check-gates-protected.sh
before='        core/*|services/*|api/*|cmd/*|ingestion/*) printf "%s\n" "${p}" ;;'
after='        core/*|services/*|api/*|cmd/*|ingestion/*) case "${rec}" in "?? "*) : ;; *) printf "%s\n" "${p}" ;; esac ;; # MUTANT g02h-code-half-ignores-untracked'

# `|| true`: `grep -c` exits 1 at a count of ZERO, so under `set -e` the bare form dies here and the
# diagnostic that names the moved anchor never prints in the rot case it was written for.
n="$(grep -cF "${before}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g02h-code-half-ignores-untracked: expected exactly 1 code-prefix case arm," >&2
    echo "                                  found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g02h-code-half-ignores-untracked: the unconditional emit survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g02h-code-half-ignores-untracked' "${f}"; then
    echo "g02h-code-half-ignores-untracked: the untracked skip is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
