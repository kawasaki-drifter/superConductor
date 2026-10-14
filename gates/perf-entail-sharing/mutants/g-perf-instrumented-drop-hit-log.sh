#!/usr/bin/env sh
# MUTANT for G-PERF-instrumented (control 1): the `backing-verdict-trace` line is REQUIRED on EVERY
# invocation of backs(), including the memo-hit path — CONTRACT.md's own words, "unconditional, not
# only-on-miss". This mutant drops exactly that one log.Printf call from the hit branch, so a hit is
# served silently: the function still returns the cached verdict (no behaviour change, no safety
# regression), but the ONE thing G-PERF-instrumented exists to force — that a hit cannot hide as
# "nothing happened" — is gone. This is the "or that never logs" half of the CONTRACT's own warning,
# not a hand-picked synthetic break: a developer adding the hit-path short-circuit and forgetting the
# trace line (the mirror of forgetting to log a cache miss) is exactly this.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/agent/backing.go"

unique='		log.Printf("scd: backing-verdict-trace chunk=%s claim_hash=%s cache_hit=%v", id, ClaimHash(claim), true)'
if ! grep -qF "${unique}" "${f}"; then
  echo "mutant g-perf-instrumented-drop-hit-log: hit-branch trace line not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -i -ne 'print unless /^\t\tlog\.Printf\("scd: backing-verdict-trace chunk=%s claim_hash=%s cache_hit=%v", id, ClaimHash\(claim\), true\)$/' "${f}"

if grep -qF "${unique}" "${f}"; then
  echo "mutant g-perf-instrumented-drop-hit-log: the hit-branch trace line is still present — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: backs()'s memo-hit branch no longer logs backing-verdict-trace"
