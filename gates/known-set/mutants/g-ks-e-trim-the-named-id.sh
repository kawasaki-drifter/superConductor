#!/usr/bin/env sh
# MUTANT (G-KS-e, arm 3 — THE PADDED COLLISION) — THE OPERATOR'S RECORD TIDIES THE WHITESPACE OFF THE ID IT
# NAMES, AND NAMES A DIFFERENT CHUNK.
#
# `strconv.Quote(survivor[i])` becomes `strconv.Quote(strings.TrimSpace(survivor[i]))`. On every fixture in
# this unit before r43 THAT IS A NO-OP — the ids are 64-hex and a bracket wrap, and TrimSpace changes not one
# byte of them. It is the mutant that measures whether arm 3 is real.
#
# ON THE PADDED CORPUS IT IS A WRONG FOOTNOTE. Over {" X", "  X", "[  X]"}, `citationForms` TRIMS and does not
# PAD, so `" X"` and `"  X"` are not derived from each other and BOTH are admitted; `"[  X]"` unwraps to
# `"  X"`, collides, and goes. A citation of `"[  X]"` designates `"  X"` — and the mutated record names
# `"X"`, which is not in the known-set at all. The operator is sent to a chunk that is not there, past a
# chunk that is, and `ResolveCitation("X", known)` would refuse. That is `24GROUND-P7`'s harm reached through
# `24GROUND-P5`'s half of the relation.
#
# IT IS A REAL SHIPPABLE DEFECT AND NOT AN EXAM TRICK, and it is the most ordinary change in this directory:
# "ids print with stray whitespace, trim them for the log line" is a one-word diff that reads as tidying and
# passes review. `CitableID` admits any non-blank id on purpose (`24GROUND-P1`), so padded ids are legal
# corpus ids and not a contrived shape — `G-KS-b` is the unit's whole gate about them.
#
# WHY THIS MUTANT EXISTS AT ALL, WHICH IS THE PART WORTH READING. Arm 1(a) was WEAKENED at r43 because it
# would have RED A CORRECT PRODUCT on exactly this corpus (`H-b43-6`, the builder's finding, upheld and
# re-measured): `ksdNames` is a substring test and `" X"` is a substring of `"  X"`, so the arm read a true
# record as also naming a chunk that is not the resolver's target. A weakening that buys nothing is a
# smaller gate wearing a repair's clothes. THIS is what it bought: the fixture that exposed the bias is now
# IN the gate, at the level where the padding class of defect can fail, and this mutant is the measurement
# that the amended arm still bites there.
#
# ONE ANCHOR. `strings` is already imported by the file (the context builder uses it), so there is no import
# surgery and no half-application to guard against.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-e-trim-the-named-id: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE SUBSTITUTION USES (`H-b41-2`).
if [ "$(grep -cF 'named = strconv.Quote(survivor[i])' "${f}")" != "1" ]; then
    echo "g-ks-e-trim-the-named-id: the escaping of the named id is not where this mutant expects it" >&2
    echo "                          — ROTTED" >&2
    exit 1
fi
# `strings` must ALREADY be imported, or the mutated tree fails to build for a reason that is not the defect.
if [ "$(grep -cF '	"strings"' "${f}")" != "1" ]; then
    echo "g-ks-e-trim-the-named-id: the strings import is not present, so this mutation would not compile" >&2
    echo "                          for a reason that is not the defect — ROTTED" >&2
    exit 1
fi

BEFORE='named = strconv.Quote(survivor[i])' \
AFTER='named = strconv.Quote(strings.TrimSpace(survivor[i])) // MUTANT g-ks-e-trim-the-named-id' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-e-trim-the-named-id' "${f}" || {
    echo "g-ks-e-trim-the-named-id: marker absent" >&2; exit 1; }
# THE SUBSTITUTION LANDED WHERE IT WAS AIMED.
if [ "$(grep -cF 'strconv.Quote(strings.TrimSpace(survivor[i]))' "${f}")" != "1" ]; then
    echo "g-ks-e-trim-the-named-id: the trimmed escaping was not written exactly once" >&2
    exit 1
fi
if [ "$(grep -cF 'named = strconv.Quote(survivor[i])' "${f}")" != "0" ]; then
    echo "g-ks-e-trim-the-named-id: the untrimmed escaping survived — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF. THE ESCAPING ITSELF MUST SURVIVE — this is a mutation of WHICH id is named, never of
# whether it is escaped, or it would be g-ks-c-hand-roll-the-quoting and would red G-KS-c instead.
if [ "$(grep -cF 'strconv.Quote' "${f}")" != "1" ]; then
    echo "g-ks-e-trim-the-named-id: over-applied — the escaping was disturbed" >&2
    exit 1
fi
# The RESOLUTION must be untouched: the product still asks the right question and still gets the right
# answer. What changes is only the rendering of the answer, which is why every other arm stays green.
if [ "$(grep -cF 'survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' "${f}")" != "1" ]; then
    echo "g-ks-e-trim-the-named-id: over-applied — the resolution of the named survivor was disturbed" >&2
    exit 1
fi
# Both clauses that read the escaped id must survive, or this would be one of the silencing mutants.
if [ "$(grep -cF '+ named +' "${f}")" != "2" ]; then
    echo "g-ks-e-trim-the-named-id: over-applied — a clause that names the survivor was disturbed" >&2
    exit 1
fi
# The PARTITION must be untouched: not one chunk may move.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-e-trim-the-named-id: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'if shown(label) {' "${f}")" != "1" ]; then
    echo "g-ks-e-trim-the-named-id: over-applied — the projection of the known-set was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-e-trim-the-named-id: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
