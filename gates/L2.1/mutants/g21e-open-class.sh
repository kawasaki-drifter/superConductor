#!/usr/bin/env sh
# MUTANT (G2.1e, Class half) — the CLASS closed set accepts any string.
#
# G2.1e guards two closed sets (Kind and Class); g21e-open-kind opens the Kind half, this opens
# the Class half so both assertions of the gate are exercised by a real mutant. The four classes
# ARE the laundering boundary (docs/00 §3): open them and "probably" is a valid provenance class.
# This neuters the Class predicate to `return true`, so New accepts Class("probably"). G2.1e must go RED.
#
# RE-AUTHORED 2026-08-14 (r130): 24GROUND-P13 (`b3d81302`) EXPORTED the predicate, `known()` → `Known()`,
# so this script's anchor stopped matching. It failed HONESTLY where its sibling g21d did not — its
# post-check greps for the closed-set CASE LINE, which survives a substitution that never fired, so it
# exited 1 and `--verify-applies` reported it ROTTED rather than green. That asymmetry is the whole lesson
# of the pair and is written up in g21d: a post-check spelled in the same vocabulary as the mutation fails
# in the same direction as the mutation, and only a check anchored on what must SURVIVE (or a pre-count)
# escapes it. A pre-count is added here too, so the refusal names the cause instead of the symptom.
#
# BLAST RADIUS, STATED RATHER THAN DISCOVERED. This predicate was unexported when this mutant was first
# written and it is the ONE HOME of the closed set now (24GROUND-P13, gates/provenance-class-closure
# PCC-1): api/grounding's closeClass asks it, so neutering it can red G-PCC arms as well as G2.1e. That is
# a property of the fix, not a fault in this mutation — the alternative, a second copy of the four tokens
# to mutate locally, is the drift the export exists to prevent. The runner grades the arm this mutant's
# .gate names; the incidental reach is recorded here so a future round reads it as intended.
#
# Verified against CODE: the Class closed-set case line is counted before and is gone after (Kind.known
# keeps its own `case Question, ...`). The doc comment above the function is LEFT IN PLACE ON PURPOSE — it
# still describes a closed set the body no longer enumerates, which is docs/04 #5 and is exactly what a
# self-check must not read. Explicit if/then.
set -eu

f=api/envelope/envelope.go
[ -f "${f}" ] || { echo "g21e-open-class: ${f} missing" >&2; exit 1; }

before='	case Measured, Inferred, Computed, Ungrounded:'
n="$(grep -cxF "${before}" "${f}" || true)"
if [ "${n}" != "1" ]; then
    echo "g21e-open-class: expected the Class closed set enumerated exactly once, found ${n} in ${f} —" >&2
    echo "  this mutant has ROTTED. Re-author it against whatever predicate now decides membership of the" >&2
    echo "  four classes, rather than re-spelling this grep." >&2
    exit 1
fi

perl -0pi -e 's/func \(c Class\) Known\(\) bool \{\n\tswitch c \{\n\tcase Measured, Inferred, Computed, Ungrounded:\n\t\treturn true\n\t\}\n\treturn false\n\}/func (c Class) Known() bool {\n\treturn true \/\/ MUTANT g21e-open-class: the closed set accepts any string\n}/' "${f}"

if grep -qxF "${before}" "${f}"; then
    echo "g21e-open-class: Class.Known() still enumerates the closed set — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'MUTANT g21e-open-class' "${f}"; then
    echo "g21e-open-class: the replacement is not present — mutation did not apply" >&2
    exit 1
fi
# The KIND closed set must survive: g21e-open-kind is the mutant for that half, and a mutation that took
# both would red G2.1e without saying which assertion it perturbed.
#
# RE-AUTHORED 2026-10-12 (REVIEW-CODE-r5, this round): the 2026-10-11 L3.9/C8 amendment
# (gates/L2.1/CONTRACT.md change log) added `Code` to Kind.known()'s case line, so the line this
# check looked for no longer exists verbatim — ROT measured directly (this mutant's own guard
# failed honestly, "over-applied", rather than silently passing). The amendment added a MEMBER to
# the Kind set; it did not change which mutation g21e-open-class targets (Class.Known() alone), so
# the fix is this literal's text, nothing about the mutation itself.
if ! grep -qF 'case Question, Answer, Report, Computation, Code:' "${f}"; then
    echo "g21e-open-class: over-applied — the Kind closed set went with it. This mutation opens CLASS only." >&2
    exit 1
fi
if ! buildout=$(go build ./api/envelope/ 2>&1); then
    echo "g21e-open-class: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
