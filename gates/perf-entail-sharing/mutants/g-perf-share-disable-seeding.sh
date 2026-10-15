#!/usr/bin/env sh
# MUTANT for G-PERF-share: the finding's own property is that stage 2 REUSES stage 1's already-computed
# verdict instead of dispatching the entailment backend a second time for the identical (premise, claim)
# pair. This mutant disables exactly the seeding step splitInputs performs — the loop that copies each
# AttributionVerdict into b.memo before backs() is ever called — by making its one write a no-op. The
# loop still runs (no compile error, no shape change), backs() still exists and still logs, but it can
# never find a memo hit for a pair stage 1 already scored, so it always re-dispatches the backend: the
# EXACT regression 24PERF-P1 exists to close, reintroduced by one line.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/agent/backing.go"

unique='		b.memo[backingKey{premise: bt.Primary, claim: v.Claim}] = backVerdict{backed: v.Backed, usedFallback: v.UsedFallback, reason: v.Reason}'
if ! grep -qF "${unique}" "${f}"; then
  echo "mutant g-perf-share-disable-seeding: stage-1-seeding write not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -pi -e 's/^\t\tb\.memo\[backingKey\{premise: bt\.Primary, claim: v\.Claim\}\] = backVerdict\{backed: v\.Backed, usedFallback: v\.UsedFallback, reason: v\.Reason\}$/\t\t_ = v \/\/ mutant: seeding disabled/' "${f}"

if grep -qF "${unique}" "${f}"; then
  echo "mutant g-perf-share-disable-seeding: the seeding write is still present — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF '		_ = v // mutant: seeding disabled' "${f}"; then
  echo "mutant g-perf-share-disable-seeding: the no-op replacement is not present after mutation — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: splitInputs no longer seeds backing.memo from stage 1's AttributionVerdicts"
