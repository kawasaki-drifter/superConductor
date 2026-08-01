#!/usr/bin/env sh
# MUTANT (G0.3s, `head-refuses-even-when-named` arm) — the new escape reaches the narrow control it
# was never allowed to reach: name the residue you are STANDING ON and the repository is declared
# clean over it.
#
# THE DEFECT — the widened control quietly eating the narrow one. `exam_clear`'s HEAD-subject
# refusal is the control the code got RIGHT before this round, and `24RUN-P13` widened the guard
# around it. This project's recorded failure mode is exactly that: a refactor that widens a check
# replaces the line the old check lived on, the old mutant goes vacuous or rots, and the narrow
# property disappears with it. Here the widening is `--dismiss`, and the tempting simplification is
# to treat "the operator named this commit" as a general statement about inspection — one condition,
# one place, and the HEAD case falls out of it for free.
#
# A REAL BUG SOMEONE COULD SHIP. It is not a typo: it is a coherent reading of the feature. And it
# reinstates a control that cannot fail — declaring the mutation you are currently standing on
# inspected does not remove it; the tree is still mutated, the clean point now says otherwise, and
# `--exam-residue` is green forever about a live mutation. That is worse than the state the round
# started in, because the operator performed a deliberate act and got a false receipt for it.
#
# WHICH ARM, AND WHY IT REDS EXACTLY ONE. Only `head-refuses-even-when-named` combines a residue AT
# HEAD with a `--dismiss` naming it. `head-refuses` names nothing, so ec_named_count is 0 and the
# refusal is untouched — that arm stays GREEN, which is what makes this mutant's red mean "the
# escape reached the narrow control" rather than "the HEAD refusal broke". `buried-*` and
# `clean-records` have honest work at HEAD, whose subject never matched the marker prefix in the
# first place. Measured one arm at a time: 5 GREEN, 1 RED.
#
# Verified against CODE: the HEAD-subject read that feeds the refusal case, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='  ec_subject="$(cd "${root}" && git log -1 --format=%s 2>/dev/null)"'
after='  ec_subject="$(cd "${root}" && git log -1 --format=%s 2>/dev/null)"
  # MUTANT g03s-dismissal-overrides-the-head-refusal — a named HEAD residue is inspected too
  if [ "${ec_named_count}" -gt 0 ]; then ec_subject="named by --dismiss"; fi'

n="$(grep -cF 'ec_subject="$(cd "${root}" && git log -1 --format=%s 2>/dev/null)"' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03s-dismissal-overrides-the-head-refusal: expected exactly 1 HEAD-subject read in" >&2
    echo "                                          exam_clear, found ${n} in ${f}. Re-author." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

if ! grep -qF '# MUTANT g03s-dismissal-overrides-the-head-refusal' "${f}"; then
    echo "g03s-dismissal-overrides-the-head-refusal: the override is not present — mutation did" >&2
    echo "                                          not apply" >&2
    exit 1
fi
if ! grep -qF 'if [ "${ec_named_count}" -gt 0 ]; then ec_subject="named by --dismiss"; fi' "${f}"; then
    echo "g03s-dismissal-overrides-the-head-refusal: the subject is not being overwritten —" >&2
    echo "                                          mutation did not apply" >&2
    exit 1
fi
exit 0
