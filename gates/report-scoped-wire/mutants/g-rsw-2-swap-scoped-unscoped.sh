#!/usr/bin/env sh
# MUTANT (RSW-2 of CONTRACT.md §6) -- swap retrieveKnown's two retrieval calls across its own two case
# arms: a scoped request (len(docIDs) > 0) calls the UNSCOPED e.retrieve, and an unscoped request calls
# e.retrieveScoped with its own (empty) docIDs -- scoped to nothing, per G-RSR's own documented behaviour
# that an empty scope means zero rows, not "everything" (CONTRACT.md §2's own note on
# RetrieveDenseScoped). Measured directly (not assumed): this reddens RSW-1/RSW-3, the CORRECTLY-scoped
# arm, because a real request naming documents now retrieves the unscoped candidate set and the known
# chunk competes with every other fixture chunk for the rerank/trim cut, rather than being guaranteed by
# an explicit document filter.
set -eu
f=cmd/scd/verbs.go

before_a="$(grep -A1 'case len(docIDs) > 0:' "${f}" | tail -1)"
before_b="$(grep -A1 'case e.retrieve != nil:' "${f}" | tail -1)"
case "${before_a}" in
    *retrieveScoped*) ;;
    *) echo "g-rsw-2-swap-scoped-unscoped: expected retrieveScoped on the scoped case's own next line" >&2
       echo "                              in ${f}; found ${before_a}. retrieveKnown has been reshaped" >&2
       echo "                              -- re-author this mutant." >&2
       exit 1 ;;
esac
case "${before_b}" in
    *'e.retrieve(query'*) ;;
    *) echo "g-rsw-2-swap-scoped-unscoped: expected e.retrieve on the unscoped case's own next line in" >&2
       echo "                              ${f}; found ${before_b}. retrieveKnown has been reshaped --" >&2
       echo "                              re-author this mutant." >&2
       exit 1 ;;
esac

perl -0pi -e 's/kept = e\.retrieveScoped\(query, knowledge\.RerankedMax, docIDs\)\n\tcase e\.retrieve != nil:\n\t\tkept = e\.retrieve\(query, knowledge\.RerankedMax\)/kept = e.retrieve(query, knowledge.RerankedMax)\n\tcase e.retrieve != nil:\n\t\tkept = e.retrieveScoped(query, knowledge.RerankedMax, docIDs)/' "${f}"

after_a="$(grep -A1 'case len(docIDs) > 0:' "${f}" | tail -1)"
after_b="$(grep -A1 'case e.retrieve != nil:' "${f}" | tail -1)"
case "${after_a}" in
    *'e.retrieve(query'*) ;;
    *) echo "g-rsw-2-swap-scoped-unscoped: the scoped case still calls retrieveScoped -- mutation did" >&2
       echo "                              not apply" >&2
       exit 1 ;;
esac
case "${after_b}" in
    *retrieveScoped*) ;;
    *) echo "g-rsw-2-swap-scoped-unscoped: the unscoped case still calls e.retrieve -- mutation did not" >&2
       echo "                              apply as expected" >&2
       exit 1 ;;
esac
exit 0
