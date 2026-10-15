#!/usr/bin/env sh
# MUTANT (g21h-code-kind-dropped) — `code` must stay a member of the core Kind set added by the
# 2026-10-11 amendment (gates/L2.1/CONTRACT.md change log; gates/L3.9/CONTRACT.md §C8).
#
# Drop Code from Kind.known()'s switch (api/envelope/envelope.go) — envelope.New then refuses the
# `code` kind exactly as it refuses an arbitrary unknown string, undoing the amendment.
# TestG21h_CodeKindAcceptedUnknownKindStillRefused must go RED (its own accept-half: `envelope.New`
# with Code now errors).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L2.1/mutants/g21h-code-kind-dropped.sh   (gate, deterministic)
set -eu

target=api/envelope/envelope.go
if [ ! -f "${target}" ]; then
    echo "g21h-code-kind-dropped: ${target} missing." >&2
    exit 1
fi

if [ "$(grep -c 'case Question, Answer, Report, Computation, Code:' "${target}")" != "1" ]; then
    echo "g21h-code-kind-dropped: Kind.known()'s switch is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -i -pe 's/\Qcase Question, Answer, Report, Computation, Code:\E/case Question, Answer, Report, Computation: \/\/ MUTANT g21h-code-kind-dropped: Code removed from the known set/' "${target}"

grep -qF 'MUTANT g21h-code-kind-dropped' "${target}" || { echo "g21h-code-kind-dropped: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
