#!/usr/bin/env sh
# MUTANT (G-CEVAL-b, CONTRACT.md §1/§4) -- --selfcheck still PRINTS the violating task's SELFCHECK
# line correctly, but the exit code calculation is dropped: it always returns 0 regardless of
# whether any task's check.py failed to discriminate. A real ship-able bug: a developer adds the
# stderr diagnostic line and forgets the `return 1` it used to guard, so a CI step that trusts the
# exit code (exactly what --selfcheck exists to be trusted for) sees green over a broken task.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-b-violation-swallowed.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-b-violation-swallowed: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/\n    if violations:\n        print\("selfcheck: violation\(s\): %s" % ", "\.join\(violations\), file=sys\.stderr\)\n        return 1\n    return 0\n/\n    if violations:  # MUTANT g-ceval-b-violation-swallowed: the nonzero exit never fires\n        print("selfcheck: violation(s): %s" % ", ".join(violations), file=sys.stderr)\n    return 0\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-b-violation-swallowed' "${target}"; then
    echo "g-ceval-b-violation-swallowed: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
