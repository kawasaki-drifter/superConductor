#!/usr/bin/env sh
# MUTANT (G-RFT-a) — the boot verifier's VERDICT stops being classifiable, and every sentence it emits
# stays byte-for-byte what it was.
#
# THE STORY, AND IT IS AN ORDINARY ONE. `unattested` exists for exactly one reason: `Error()` renders the
# caller's sentence and `Unwrap()` carries the classification, because the classification could not travel
# in the prose without prepending the WRITER's sentence to the VERIFIER's. Somebody reading
# `Unwrap() []error` two rounds from now — a linter, a refactor to `Unwrap() error`, a reviewer who thinks
# the second element is a leftover — takes the sentinel out of the slice. Nothing looks wrong afterwards.
# The type still exists, `unattestedf` still wraps every verdict branch, all seven verdict returns still
# read exactly as they read today, `go vet` is clean, and EVERY OPERATOR SENTENCE IS UNCHANGED, because the
# sentinel was never in any of them.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS, AND NOTHING ELSE. `errors.Is(err,
# ErrRecordUnattested)` — cmd/scd/main.go's guard at BOTH detectors, frozen by gates/L2.2 G-L2.2j — goes
# false for every verdict `VerifyRecord` reaches, so a record that was genuinely wiped, truncated,
# edited-in-place or re-anchored becomes indistinguishable from a closed laptop. That is 24REC-P10 with its
# sign flipped: not "a failed read publishes as a tamper" but "a tamper publishes as nothing at all", which
# is the fail-OPEN direction and the one 24REC-P8 already cost this project once.
#
# THE WRITER'S OWN PATH IS DELIBERATELY LEFT STANDING. `anchorAgreementTx` and `chainAgreementTx` use
# `fmt.Errorf("%w: …", ErrRecordUnattested, …)` and are untouched, so `Append` still classifies. That is
# what makes the RED attribute to the VERIFIER's boundary rather than to "the sentinel is gone" — and it is
# also what keeps G-RFT-a's anti-vacuity clause 1 satisfied, so the arm FAILS on its assertion instead of
# reporting INCONCLUSIVE.
#
# Verified against CODE, not against comments: the anchor is the `return` STATEMENT of Unwrap, with its
# braces and its `[]error{...}` composite literal. The doc comment above it is not matched at all, so
# rewording it does not rot this mutant.
set -eu
f=services/knowledge/record_chain.go

before="$(grep -c 'func (u \*unattested) Unwrap() \[\]error { return \[\]error{u.err, ErrRecordUnattested} }' "${f}")"
if [ "${before}" -ne 1 ]; then
    echo "g-rft-a-the-verdict-stops-carrying-the-sentinel: expected exactly one Unwrap carrying the" >&2
    echo "                                                sentinel in ${f}; found ${before}. The" >&2
    echo "                                                classification has moved — re-author." >&2
    exit 1
fi

# The writer's own %w sites must exist BEFORE, or the "left standing" claim below means nothing.
writer="$(grep -c 'ErrRecordUnattested,' "${f}")"
if [ "${writer}" -lt 1 ]; then
    echo "g-rft-a-the-verdict-stops-carrying-the-sentinel: the writer's %w sites are not in ${f}, so this" >&2
    echo "                                                mutant cannot leave them standing and a RED" >&2
    echo "                                                could not be attributed. Re-author." >&2
    exit 1
fi

perl -0pi -e 's/func \(u \*unattested\) Unwrap\(\) \[\]error \{ return \[\]error\{u\.err, ErrRecordUnattested\} \}/func (u *unattested) Unwrap() []error { return []error{u.err} }/' "${f}"

if grep -q 'return \[\]error{u.err, ErrRecordUnattested}' "${f}"; then
    echo "g-rft-a-the-verdict-stops-carrying-the-sentinel: the sentinel survived in Unwrap — mutation did" >&2
    echo "                                                not apply." >&2
    exit 1
fi
if ! grep -q 'return \[\]error{u.err}' "${f}"; then
    echo "g-rft-a-the-verdict-stops-carrying-the-sentinel: the mutated Unwrap is not there either — the" >&2
    echo "                                                edit landed somewhere unintended." >&2
    exit 1
fi
after="$(grep -c 'ErrRecordUnattested,' "${f}")"
if [ "${after}" -ne "${writer}" ]; then
    echo "g-rft-a-the-verdict-stops-carrying-the-sentinel: the WRITER's %w sites moved (${writer} -> " >&2
    echo "                                                ${after}). This mutant must leave them standing" >&2
    echo "                                                or the arm reports INCONCLUSIVE, not FAILED." >&2
    exit 1
fi
exit 0
