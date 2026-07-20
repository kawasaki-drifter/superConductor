#!/usr/bin/env sh
# MUTANT (G-L3.5c) — a surfaced entry carries a BLANK why: a Tier-3 alarm wearing a Tier-2 badge.
#
# The emit sets `Why: whySurfaced(now, e)`. This flips it to `Why: ""` — every surfaced record loses the
# reason that is the whole point of the ranked list (docs/01 §2.4): the operator can no longer see WHY a
# record rose, so a wrong one reads as an unexplained alarm rather than skippable noise. A real bug
# someone could ship (stub the reason, forget to fill it in). G-L3.5c (every surfaced entry carries a
# non-empty why) must go RED.
#
# No inline comment is written INTO the struct literal — a trailing `//` there would swallow the
# closing brace and turn a targeted mutation into a compile break. Verified against CODE: keyed on the
# `Why: whySurfaced(now, e)` construct in the emit, not a comment (docs/04 #5).
set -eu

perl -pi -e 's/Why: whySurfaced\(now, e\)/Why: ""/' services/agent/salience.go

if grep -qF 'Why: whySurfaced(now, e)' services/agent/salience.go; then
    echo "g-l35c: the computed why is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'Why: ""' services/agent/salience.go; then
    echo "g-l35c: the blank why was not written — mutation did not apply" >&2
    exit 1
fi
exit 0
