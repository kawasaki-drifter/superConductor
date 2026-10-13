#!/usr/bin/env sh
# REPAIRED 2026-10-13 (this reviewer, CWP-4 acceptance round): the builder's CWP-4 fix replaced the
# precondition call with sharesTopicalContentResolved(sentence, precedingSentence, claim) (a third
# parameter on sentenceContradicts, plus the pronoun-resolution wrapper) -- the old anchor
# (`sharesTopicalContent(sentence, claim)` as the precondition call, two-parameter signature) rotted
# (--apply-all reported "FAILED TO APPLY", not a false green -- the sweep caught its own rot). Anchor and
# signature updated to match; same net effect (delete the precondition call entirely, bare threshold
# check survives) and same predicted effect, since sharesTopicalContentResolved's own first branch is
# sharesTopicalContent(sentence, claim) unconditionally -- deleting the wrapper call removes exactly the
# same guard this mutant always targeted. Recorded per the "run the tree-wide rot check every round" rule.
#
# MUTANT (G-CWP) -- CONTRACT.md §5 item 3. Deletes sharesTopicalContentResolved's precondition entirely,
# reverting sentenceContradicts to the bare `lab == LabelContradiction && prob >= v.Threshold` check CWP-3
# was filed against -- no topicality/entity/pronoun-resolution gate at all before the Entailer's label is
# trusted.
#
# NOTE ON CONTRACT.md §5 item 3's OWN TEXT, surfaced here rather than silently "corrected": the CONTRACT
# as written predicts "G-CWP-ctl/G-CWP-ctl-genericword must both go RED while G-CWP-neg/G-CWP-ctl stay
# green" -- G-CWP-ctl named in both halves, which cannot both be true of the same mutant and the same
# gate run. CONTRACT.md's own change log (entry 2) already measured, directly, that client.Entails on
# G-CWP-ctl's pair ("The seal holds."/"The quarterly report ships on Friday.") returns LabelContradiction
# at prob=0.91 -- so removing the precondition that currently SHIELDS that row necessarily flips it to
# wrongly-poisoned too, same as G-CWP-ctl-genericword. The CONTRACT's own prose states the intent plainly
# ("proving the precondition is actually load-bearing and not dead code shadowed by something else") --
# dead-code-or-not is exactly what distinguishes "both controls flip" from "nothing changes", and only the
# former is possible given the measured 0.91. The stay-green half is therefore read as G-CWP-sanity (which
# calls the Entailer directly, bypassing sentenceContradicts, and so cannot be touched by this mutation) --
# the second "G-CWP-ctl" is a duplication typo for it, not a second, independent requirement. Recorded here
# and in REVIEW-*.md rather than silently edited into the frozen CONTRACT text.
#
# Verified against CODE, never comments: the anchor is the precondition's own literal if-block.
#
# PREDICTED EFFECT (as actually measured, see note above): G-CWP-ctl AND G-CWP-ctl-genericword both go RED
# (both rows flip to wrongly poisoned/REFUSED) while G-CWP-neg and G-CWP-sanity stay green.
set -eu
s=api/grounding/support.go

anchor='	if !sharesTopicalContentResolved(sentence, precedingSentence, claim) {
		return false // no genuine topical/entity overlap: a high-confidence Contradiction here is the
		// model'"'"'s own Neutral/Contradiction miscalibration on an unrelated pair, not evidence the sentence
		// denies the claim (CWP-3) — fails closed on the REFUSAL side, same as an Entailer error already does.
	}
'

n="$(grep -c 'if !sharesTopicalContentResolved(sentence, precedingSentence, claim) {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gcwp-delete-precondition: expected exactly one sharesTopicalContentResolved precondition in ${s};" >&2
    echo "        found ${n}. The guard has been reshaped -- re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    text = f.read()
sig = "func (v Veto) sentenceContradicts(ctx context.Context, sentence, precedingSentence, claim string) bool {\n"
start = text.index(sig) + len(sig)
needle = "\tif !sharesTopicalContentResolved(sentence, precedingSentence, claim) {\n"
if text[start:start + len(needle)] != needle:
    sys.stderr.write("gcwp-delete-precondition: precondition is not the function's first statement -- re-author.\n")
    sys.exit(1)
end_marker = "\t}\n"
end = text.index(end_marker, start) + len(end_marker)
block = text[start:end]
if block.count("sharesTopicalContentResolved") != 1 or "return false" not in block:
    sys.stderr.write("gcwp-delete-precondition: the extracted block doesn't look like the precondition -- re-author.\n")
    sys.exit(1)
text = text[:start] + "\t// MUTANT gcwp-delete-precondition: sharesTopicalContentResolved precondition removed entirely.\n" + text[end:]
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gcwp-delete-precondition' "${s}"; then
    echo "gcwp-delete-precondition: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if !sharesTopicalContentResolved(sentence, precedingSentence, claim) {' "${s}"; then
    echo "gcwp-delete-precondition: the original precondition survived." >&2
    exit 1
fi
if ! grep -q 'poisoned := lab == LabelContradiction && prob >= v.Threshold' "${s}"; then
    echo "gcwp-delete-precondition: the bare threshold comparison must survive unchanged -- re-author." >&2
    exit 1
fi
if ! grep -q '^func sharesTopicalContentResolved(' "${s}"; then
    echo "gcwp-delete-precondition: sharesTopicalContentResolved must SURVIVE as a function (unused funcs" >&2
    echo "        are not a Go compile error, but its disappearance would mean a different mutation happened)." >&2
    exit 1
fi
