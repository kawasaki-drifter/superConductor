#!/usr/bin/env sh
# MUTANT (G-L3.4a) — an ungroundable line CONFABULATES: it states its drafted text instead of UNKNOWN.
#
# The uncited branch emits `grounding.Claim{Text: Unknown, ...}`. This flips `Text: Unknown` to
# `Text: l.Text` — so a line with no surviving citation states the model's drafted, ungroundable text
# as a report line. The Class stays Ungrounded, so grounding.Validate over the output is STILL empty:
# this is precisely the confabulated-report-line failure that the ANSWER gate cannot see (an uncited
# Ungrounded claim passes Validate), and the whole reason REPORT is its own, stricter unit
# (docs/00 §2 — "a confabulated report is the worst failure this platform can have"). A real bug someone
# could ship (one token: Unknown -> l.Text). G-L3.4a must go RED — the emitted line's text is the
# drafted claim, not the literal UNKNOWN.
#
# Verified against CODE: keyed on the `Text: Unknown,` claim construct in the uncited branch, not on the
# `const Unknown` definition or any comment (a comment is not evidence, docs/04 #5).
set -eu

# NO inline `// MUTANT` marker: this construct lives INSIDE a struct literal, so a trailing `//`
# comment would comment out the rest of the line — Citations/Class and the closing `}` — leaving an
# unterminated composite literal that fails to compile. That reds by COMPILE (0 tests, runner error),
# not by EFFECT (docs/04 #5). The mutation is the minimal token flip Unknown -> l.Text; the closing
# brace and fields stay intact so it compiles and the gate reds on the confabulated text.
perl -pi -e 's/emitted\[i\] = grounding\.Claim\{Text: Unknown,/emitted[i] = grounding.Claim{Text: l.Text,/' services/agent/report.go

if grep -qF 'grounding.Claim{Text: Unknown,' services/agent/report.go; then
    echo "g-l34a: the ungroundable branch still emits the Unknown literal — mutation did not apply" >&2
    exit 1
fi
# The mutated ungroundable branch is uniquely identified by its FULL line (Citations: nil, Ungrounded),
# distinguishing it from the cited branch which also begins `grounding.Claim{Text: l.Text,`.
if ! grep -qF 'emitted[i] = grounding.Claim{Text: l.Text, Citations: nil, Class: envelope.Ungrounded}' services/agent/report.go; then
    echo "g-l34a: the confabulating l.Text was not written — mutation did not apply" >&2
    exit 1
fi
exit 0
