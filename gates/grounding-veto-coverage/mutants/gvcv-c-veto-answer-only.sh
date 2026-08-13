#!/usr/bin/env sh
# MUTANT (G-VCV-c) — the veto is applied in the ANSWER and not in the REPORT.
#
# THE STORY, AND IT IS THE ORDINARY ONE. A fix lands where the finding was measured. `24GROUND-P12`'s
# headline evidence was an `/v1/ask` on the box, four draws of four, so `AssembleAnswer` is where anyone
# would start — and `AssembleReport` is the sibling that gets done "next", or gets done and then lost in a
# rebase. Nothing about the result looks wrong: the ask is honest, the report still streams, still emits one
# authoritative envelope, still carries `UNKNOWN` lines for its dangling citations. Only the line whose
# citation RESOLVES but whose chunk says something else keeps its drafted prose and its footnote — which
# `docs/00` §2 names as the worst failure of the two, because a report line states itself as sourced fact.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. `G-VCV-c`'s own contract row: *"a fix applied only to
# `AssembleAnswer` greens `a` and leaves `c` red; `docs/07` §3 gives Report the same guarantee, and
# 24GROUND-P12 names both assemblers."* The shipped fix shares ONE predicate (`keptCitations`) between the
# two assemblers precisely so they cannot drift apart again — so the faithful way to reproduce the
# one-assembler fix is to hand the report path an EMPTY option list, i.e. a `backing` that was never
# supplied. `backing.backs` then returns true for everything ("nothing was established about the chunks"),
# which is the documented meaning of an omitted option and therefore a mutation a real caller could make by
# simply forgetting to pass it — builder HOLE 1, reproduced as a defect.
#
# THE ANSWER ARM IS DELIBERATELY LEFT STANDING, and asserted so: a RED here attributes to the REPORT half
# rather than to "the veto is gone", which is what `gvcv-a` already covers.
#
# `back` becomes unused once it stops being passed, so its binding goes to `_` in the same edit — otherwise
# the package fails to COMPILE and the gate reds for a compile error rather than for the property, which
# certifies nothing. That is exactly the edit a compiler-following developer would make.
#
# Verified against CODE, never comments: both anchors are call/assignment forms with their punctuation.
set -eu
f=services/agent/report.go
a=services/agent/answer.go

ncall="$(grep -c 'kept := keptCitations(l, known, back)' "${f}")"
nsplit="$(grep -c 'from, back := splitInputs(in)' "${f}")"
nanswer="$(grep -c 'kept := keptCitations(c, known, back)' "${a}")"
if [ "${ncall}" -ne 1 ] || [ "${nsplit}" -ne 1 ] || [ "${nanswer}" -ne 1 ]; then
    echo "gvcv-c-veto-answer-only: expected exactly one shared-predicate call and one splitInputs in" >&2
    echo "                         ${f}, and one call in ${a}; found ${ncall}, ${nsplit} and ${nanswer}." >&2
    echo "                         The assemblers have been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\tkept := keptCitations\(l, known, back\)/\tkept := keptCitations(l, known, backing{})/' "${f}"
perl -pi -e 's/\tfrom, back := splitInputs\(in\)/\tfrom, _ := splitInputs(in)/' "${f}"

if ! grep -q 'kept := keptCitations(l, known, backing{})' "${f}"; then
    echo "gvcv-c-veto-answer-only: the report path still receives the supplied backing — mutation did not" >&2
    echo "                         apply." >&2
    exit 1
fi
if grep -q 'from, back := splitInputs(in)' "${f}"; then
    echo "gvcv-c-veto-answer-only: the unused binding survived; the package would fail to compile and the" >&2
    echo "                         gate would red for the wrong reason." >&2
    exit 1
fi
if ! grep -q 'kept := keptCitations(c, known, back)' "${a}"; then
    echo "gvcv-c-veto-answer-only: the ANSWER arm was mutated too. This mutant must leave it standing, or" >&2
    echo "                         a RED cannot attribute to the report half." >&2
    exit 1
fi
exit 0
