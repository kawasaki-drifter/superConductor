#!/usr/bin/env sh
# MUTANT for G-PERF-verdict (control 2): a fix can satisfy G-PERF-share's letter — stage 2 serves a
# CACHED answer instead of re-dispatching the backend, cache_hit stays true — while still being wrong,
# if what gets cached is not the real verdict. This mutant keeps the sharing mechanism fully intact
# (the memo is still seeded, backs() still hits it, the trace line still fires with cache_hit=true) and
# corrupts only the VALUE being shared: scoreCandidates's own stage-1 AttributionVerdict.Backed field is
# hard-coded false instead of the CONTRACT-cited invariant (score >= grounding.CalibratedThreshold). The
# fixture's one measured claim's citation (fixture-known-1, score 1.0000) is genuinely backed; this
# mutant makes the shared verdict say otherwise, so the citation veto incorrectly strips it and the
# claim is downgraded to ungrounded — changing what gets served, exactly what G-PERF-verdict exists to
# catch.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/attribute.go"

unique='			Backed:       score >= grounding.CalibratedThreshold,'
if ! grep -qF "${unique}" "${f}"; then
  echo "mutant g-perf-verdict-corrupt-cached-verdict: AttributionVerdict.Backed assignment not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -pi -e 's/^\t\t\tBacked:       score >= grounding\.CalibratedThreshold,$/\t\t\tBacked:       false,/' "${f}"

if grep -qF "${unique}" "${f}"; then
  echo "mutant g-perf-verdict-corrupt-cached-verdict: the real threshold comparison is still present — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF '			Backed:       false,' "${f}"; then
  echo "mutant g-perf-verdict-corrupt-cached-verdict: the hard-coded false is not present after mutation — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: every stage-1 AttributionVerdict now reports Backed=false regardless of score"
