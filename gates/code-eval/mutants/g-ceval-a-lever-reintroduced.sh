#!/usr/bin/env sh
# MUTANT (G-CEVAL-a control (c), CONTRACT.md §0/§4) -- the withdrawn `codeeval` diagnostic route is
# reintroduced directly in wireVerbs, under NO build tag, answering 200 instead of 404. A real
# ship-able bug: a future round re-adds a "quick status probe" route at the same path without
# realising 24CODE-P31 retired it for being tautological, undoing the withdrawal the control exists
# to hold the line on.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-a-lever-reintroduced.sh
set -eu

target=cmd/scd/main.go
if [ ! -f "${target}" ]; then
    echo "g-ceval-a-lever-reintroduced: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/(\tmux\.HandleFunc\("\/v1\/code", requireMethod\(http\.MethodGet, s\.product\(s\.handleCodeStatus\)\)\)\n)/$1\tmux.HandleFunc("\/v1\/code\/_codeeval_models", s.product(s.handleCodeStatus)) \/\/ MUTANT g-ceval-a-lever-reintroduced\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-a-lever-reintroduced' "${target}"; then
    echo "g-ceval-a-lever-reintroduced: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
