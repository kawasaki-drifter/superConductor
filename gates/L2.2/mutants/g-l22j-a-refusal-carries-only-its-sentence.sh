#!/usr/bin/env sh
# MUTANT (G-L2.2j, THE TOO-NARROW DIRECTION) — one refusal keeps its sentence and loses its sentinel.
#
# The branch chosen is `!authentic`: the anchor's own MAC does not verify, which means the high-water
# anchor was rewritten by someone without the mission key. The error message is reproduced BYTE FOR BYTE —
# `%w: ` is replaced by the sentinel's own text, which is what `%w` was rendering — so nothing an operator
# or a log-reading gate can see changes at all. Only the wrapping goes.
#
# THAT IS THE ENTIRE POINT, AND IT IS WHY THE SENTINEL EXISTS RATHER THAN A MESSAGE MATCH. A verdict that
# reads correctly and classifies wrongly is invisible to every channel except `errors.Is`. `cmd/scd`'s
# recordEnvelope publishes on the sentinel and on nothing else, so this branch's verdict is COMPUTED, in
# full, in operator-legible prose — and then reaches nobody: /v1/transparency and /v1/worthalook keep
# serving the tampered record 200 as fact and `.run/scd.log` stays silent until a reboot that, on this
# appliance, may never come. That is 24REC-P8 (HIGH) exactly, re-opened one branch over.
#
# WHY A REAL PERSON SHIPS IT. This is what EVERY refusal in the function looked like before `112712a1`, and
# it is what the seventh one written by someone who did not read that commit will look like. The sentence
# is right, the message is right, the tests that read messages are green. Nothing in the file makes the
# wrapping look load-bearing from the branch's own line.
#
# WHY THIS BRANCH AND NOT THE COUNT ONE. `gates/record-wiring`'s fixtures forge ROWS and never touch the
# anchor, so no other gate in the tree reaches `!authentic`. The RED is G-L2.2j's alone, and it means
# precisely what G-L2.2j is for. Mutating the count branch instead would red G-REC-e as well and attribute
# to neither.
#
# Verified against CODE: the branch is matched on its full statement text including the format string and
# both arguments; the replacement is asserted present, the sentinel's definition and the OTHER refusals are
# asserted still wrapping, and the message is asserted unchanged — a mutant that also moved the operator's
# sentence would be measuring two things at once.
set -eu
c=services/knowledge/record_chain.go

probe='		return attestedTail{}, fmt.Errorf("%w: the anchor'\''s MAC does not verify (count=%d, tail=%q) — the high-water anchor was tampered, and appending would replace it with one that does verify", ErrRecordUnattested, signedCount, short(signedTail))'
n="$(grep -cF -- "${probe}" "${c}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-l22j-a-refusal-carries-only-its-sentence: expected exactly one !authentic refusal in ${c};" >&2
    echo "    found ${n}. anchorAgreementTx has been reshaped — re-author this mutant against it." >&2
    exit 1
fi

perl -0pi -e '
  my $old = qr/\t\treturn attestedTail\{\}, fmt\.Errorf\("%w: the anchor.s MAC does not verify \(count=%d, tail=%q\) — the high-water anchor was tampered, and appending would replace it with one that does verify", ErrRecordUnattested, signedCount, short\(signedTail\)\)\n/;
  my $new = "\t\treturn attestedTail{}, fmt.Errorf(\"REFUSING to extend an unattested record: the anchor\x27s MAC does not verify (count=%d, tail=%q) — the high-water anchor was tampered, and appending would replace it with one that does verify\", signedCount, short(signedTail))\n";
  s/$old/$new/;
' "${c}"

if grep -q '"%w: the anchor.s MAC does not verify' "${c}"; then
    echo "g-l22j-a-refusal-carries-only-its-sentence: the branch still wraps the sentinel — the mutation" >&2
    echo "    did not apply, and an unapplied mutant that reports success is docs/04 #3." >&2
    exit 1
fi
if ! grep -q '"REFUSING to extend an unattested record: the anchor.s MAC does not verify' "${c}"; then
    echo "g-l22j-a-refusal-carries-only-its-sentence: the untagged refusal was NOT inserted." >&2
    exit 1
fi
# The operator's sentence must be untouched: this mutant removes a CLASSIFICATION, not a message. If the
# words moved too, a RED could be a log-reading gate noticing the prose rather than this gate noticing the
# discrimination.
if ! grep -q 'the high-water anchor was tampered, and appending would replace it with one that does verify' "${c}"; then
    echo "g-l22j-a-refusal-carries-only-its-sentence: the operator's sentence changed. It must not." >&2
    exit 1
fi
if ! grep -q 'var ErrRecordUnattested = errors.New' "${c}"; then
    echo "g-l22j-a-refusal-carries-only-its-sentence: the sentinel's DEFINITION was removed. This mutant" >&2
    echo "    un-tags ONE branch; removing the definition would compile-red the package and measure" >&2
    echo "    nothing (a compile error reds every gate that imports it, for a reason that is not the" >&2
    echo "    property)." >&2
    exit 1
fi
nleft="$(grep -c '%w: ' "${c}" || true)"
if [ "${nleft}" -lt 4 ]; then
    echo "g-l22j-a-refusal-carries-only-its-sentence: only ${nleft} wrapped refusals left, expected the" >&2
    echo "    other five to stand. This mutant must un-tag exactly ONE branch, or the RED cannot" >&2
    echo "    attribute to it." >&2
    exit 1
fi
if ! gofmt -e "${c}" >/dev/null 2>&1; then
    echo "g-l22j-a-refusal-carries-only-its-sentence: ${c} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the anchor-MAC refusal keeps its sentence and no longer carries the sentinel"
exit 0
