#!/usr/bin/env sh
# MUTANT (G-TRM-a) — THE WAY BACK IS TAKEN AWAY: A COLD BOX WHOSE RECORD IS EMPTY PUBLISHES A FAULT.
#
# ⭐⭐ THIS DELETES THE THING G-TRM-a GUARDS, AND NOTHING ADJACENT. That arm's whole claim is that a state
# this appliance calls terminal ENDS: discard what the mission has stored, start the box again, and
# /v1/transparency answers 200. The only reason it answers 200 is that a cold boot over an empty run
# directory provisions a fresh store whose record attests and therefore publishes no fault. This mutation
# removes exactly that and nothing else — the box still boots, still serves, still refuses the damaged
# member — so the ONLY thing it takes away is the way back.
#
# ⚠️ AND IT MUST NOT BE THE BLUNT VERSION. Publishing a fault unconditionally would red this arm at its
# FIRST control ("an UNDAMAGED record must serve /v1/transparency"), which measures nothing: an arm that
# reds because the box is broken has not shown it can see a state END. So the mutation discriminates on the
# one thing that separates a healthy box from a box that has just paid the price — the mission's history —
# and it fires only where the history is gone.
#
# WHY A REAL PERSON SHIPS IT. It is a TIGHTENING, and an appealing one: *a wiped record and a cold record
# are the same bytes*, which is the wiped==cold problem `24REC-P2`'s anchor exists to defeat and which
# `cmd/scd/main.go` names in its own prose. Someone hardening the boot verifier writes this on purpose,
# believing they are closing a laundering path — and what they actually ship is an appliance from which a
# mission that has paid everything can never come back. Nothing about it reads as a regression at the diff.
#
# ⭐ ANCHORED ON THE CODE, NOT ON A SENTENCE: the single `s.recordFault.Store(nil)` in `cmd/scd/main.go` —
# attestRecord's clear-the-verdict branch — verified unique before mutating.
#
# EXPECTED RED: G-TRM-a — "after the mission's stored content was discarded (N file(s), history 5 → 0
# row(s)) and the appliance restarted, /v1/transparency still answers 503". ⚠️ G-TRM-b is NOT expected to
# move: after `654f3c4a` no channel claims terminality, so its act-driving branch is not reached and it is
# SILENT on every member. That is the builder's HOLE 1 and it is why this unit needs BOTH kinds of mutant.
set -eu
f=cmd/scd/main.go

probe='s.recordFault.Store(nil)'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-trm-a-an-empty-record-is-published-as-a-fault: the anchor '${probe}' occurs ${n} time(s) in" >&2
    echo "    ${f}, expected exactly 1. Re-author this mutant against the current shape." >&2
    exit 1
fi

repl="$(mktemp)"
cat > "${repl}" <<'GOEOF'
if rows, qerr := st.Query(ctx, knowledge.Query{Limit: 1}); qerr == nil && len(rows) == 0 {
			s.publishRecordFault("the BOOT-TIME verifier found the append-only record EMPTY at a "+
				"store-install seam, and a record with no rows cannot be told apart from one that was "+
				"emptied (the wiped==cold case)", errors.New("the record carries no rows"))
			break
		}
		s.recordFault.Store(nil)
GOEOF

REPL="${repl}" perl -0pi -e 'BEGIN { local $/; open(my $fh, "<", $ENV{REPL}) or die $!; our $r = <$fh>; $r =~ s!\s+\z!!; }
    s{\Qs.recordFault.Store(nil)\E}{$r}' "${f}"
rm -f "${repl}"

# VERIFY AGAINST CODE. The region read here is attestRecord's own BODY, extracted from its signature to the
# first line-start `}` — never the whole file, whose comments quote this arc's every sentence (`docs/04` #5).
body="$(perl -0ne 'print $1 if /(func \(s \*server\) attestRecord\(.*?\n\})/s' "${f}")"
if [ -z "${body}" ]; then
    echo "g-trm-a-an-empty-record-is-published-as-a-fault: attestRecord could not be located after the" >&2
    echo "    mutation. Re-author this mutant." >&2
    exit 1
fi
for want in 'knowledge.Query{Limit: 1}' 'len(rows) == 0' 's.publishRecordFault('
do
    if ! printf '%s' "${body}" | grep -qF -- "${want}"; then
        echo "g-trm-a-an-empty-record-is-published-as-a-fault: attestRecord's body does not contain" >&2
        echo "    '${want}' after the mutation, so the fault is not published where this mutant says." >&2
        exit 1
    fi
done
# AND THE CLEAR IS STILL REACHABLE. A mutation that removed it outright would fault EVERY box, red the
# arm's first control, and measure nothing (see the header).
if ! printf '%s' "${body}" | grep -qF -- 's.recordFault.Store(nil)'; then
    echo "g-trm-a-an-empty-record-is-published-as-a-fault: the clear-the-verdict branch is GONE, so this" >&2
    echo "    mutation faults every box including the healthy control and would red the arm for a reason" >&2
    echo "    that is not the property. Re-author this mutant." >&2
    exit 1
fi

# ⭐ AND IT MUST BE A BEHAVIOURAL MUTATION, NOT A BROKEN BUILD. A gate that reds because the product does
# not compile has caught a typo, not a defect (`gates/README.md`: measure the mutation).
if ! go build -o /dev/null ./cmd/scd >/dev/null 2>&1; then
    echo "g-trm-a-an-empty-record-is-published-as-a-fault: ./cmd/scd does not BUILD after the mutation, so" >&2
    echo "    any red would be a compile failure rather than the way back being gone." >&2
    go build -o /dev/null ./cmd/scd >&2 || true
    exit 1
fi
