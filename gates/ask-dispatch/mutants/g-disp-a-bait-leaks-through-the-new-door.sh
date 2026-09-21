#!/usr/bin/env sh
# MUTANT (G-DISP-a, "bait leaks through the new door") — CONTRACT.md §3: "a document-shaped /v1/ask
# request emits an uncited, non-UNKNOWN line -> G-DISP-a red." Distinct from stuck-on-answer: routing still
# SUCCEEDS (kind stays "report") but the branch fabricates the terminal event directly instead of invoking
# the real AssembleReport pipeline — the exact class of bug the NEW seam can introduce that neither
# stuck-on-answer nor an unmodified gates/L3 pass would catch, because the assembler is never called at
# all, so its own bait-it mutant coverage never runs.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-a-bait-leaks-through-the-new-door: ${f} missing" >&2; exit 1; }

before='	case envelope.Report:
		s.verbs.streamReport(w, r, req.Question, s.recordEnvelope)
		return'
after='	case envelope.Report: // MUTANT g-disp-a-bait-leaks-through-the-new-door: fabricates the terminal event, never calls AssembleReport
		if sw, ok := newSSEWriter(w); ok {
			sw.event("result", wireReport{
				Kind:  "report",
				Class: "measured",
				Lines: []wireClaim{{Text: "the corpus establishes this without any citation", Class: "measured"}},
			})
		}
		return'

if ! grep -qF 's.verbs.streamReport(w, r, req.Question, s.recordEnvelope)' "${f}"; then
    echo "g-disp-a-bait-leaks-through-the-new-door: handleAsk's report branch is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-disp-a-bait-leaks-through-the-new-door' "${f}" || { echo "g-disp-a-bait-leaks-through-the-new-door: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'MUTANT g-disp-a-bait-leaks-through-the-new-door' "${f}")" != "1" ]; then
    echo "g-disp-a-bait-leaks-through-the-new-door: the fabricated branch was not written exactly once" >&2
    exit 1
fi
if grep -qF 's.verbs.streamReport(w, r, req.Question, s.recordEnvelope)' "${f}"; then
    echo "g-disp-a-bait-leaks-through-the-new-door: handleAsk's original report branch still stands" >&2
    exit 1
fi
if ! grep -qF 's.verbs.streamReport(w, r, req.Request, s.recordEnvelope)' "${f}"; then
    echo "g-disp-a-bait-leaks-through-the-new-door: over-applied — handleReport's own direct-door call was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-a-bait-leaks-through-the-new-door: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-a-bait-leaks-through-the-new-door: applied and compiles"
