#!/bin/bash
# BUILDER SCRATCH (24GROUND-P21). Not a gate, not a control — a sweep that PRINTS ITS COUNT.
# REVIEW-r137 §7.3 / gates/grounding-case/CONTRACT.md §7.2: a `for p in $PKGS` loop in zsh does not
# word-split, so fifteen paths reach `go test` as ONE argument and come back `[setup failed]`, which reads
# exactly like a regression. Bash array + printed count, so a sweep of one package cannot pass for a sweep
# of fifteen.
set -u
cd "$(dirname "$0")/.." || exit 2

PKGS=(
  # gates/D0 is DELIBERATELY ABSENT and run alone: scripts/mutants.sh COMMITS its mutations, so it makes
  # HEAD non-quiescent for the whole of its run (REVIEW-r136 §4) — sweeping it beside 38 other packages
  # measures the other 38 against a tree that is being rewritten underneath them.
  gates/L1.2 gates/L1.3 gates/L2.3 gates/L3/l33 gates/L3/l34
  gates/SPINE/s1 gates/SPINE/s2 gates/SPINE/s3 gates/SPINE/s5 gates/SPINE/s6
  gates/antipattern gates/compute gates/corpus-index gates/corpus-schema
  gates/grounding-case gates/grounding-determiner gates/grounding-determiner/ceiling
  gates/grounding-frame-class gates/grounding-frame-position gates/grounding-frame-position/ceiling
  gates/grounding-frame-punctuation gates/grounding-frame-punctuation/ceiling
  gates/grounding-projection gates/grounding-support gates/grounding-support-per-clause
  gates/grounding-support-per-fact gates/grounding-support-within-sentence
  gates/grounding-veto-coverage gates/guard-output gates/known-set
  gates/provenance-class-closure gates/provision gates/provision-owns-its-ingestor
  gates/provision-owns-its-interpreter gates/provision-reopen gates/seal-corpus
  gates/verb-injection gates/verbs-substance
)

n=0
for p in "${PKGS[@]}"; do
  n=$((n + 1))
  if out=$(go test -tags gate -count=1 "./$p/" 2>&1); then
    printf '%-52s ok\n' "$p"
  else
    printf '%-52s FAIL\n' "$p"
  fi
done
printf 'swept %d package(s)\n' "$n"
