#!/usr/bin/env sh
# MUTANT (G-KS-c, arm 1) — THE SURVIVOR'S ID GOES INTO THE OPERATOR'S LINE HAND-QUOTED INSTEAD OF ESCAPED.
#
# `strconv.Quote` is replaced by a pair of literal quote characters, and the `strconv` import goes with it.
# THE STRING STILL LOOKS QUOTED IN THE SOURCE AND IN THE OUTPUT, which is the entire reason this is the
# defect worth freezing rather than a bare deletion: a reviewer reading `"\"" + survivor[i] + "\""` sees
# quoting and moves on. What is gone is ESCAPING. A corpus id carrying a newline and a forged
# `scd: corpus chunk "…" NOT shown to the model` line reaches the operator's log verbatim, one refused chunk
# renders as three physical lines, two of them authored entirely by the corpus, and an attacker can
# symmetrically bury their own real refusal in noise. That is `24GROUND-P6` as measured (r40 §3).
#
# IT IS A REAL SHIPPABLE DEFECT AND NOT AN EXAM TRICK: hand-rolled quoting is what gets written when someone
# wants to drop a dependency, and `ID`'s own `%q` two files over is the reason it looks equivalent.
#
# RE-ANCHORED 2026-08-01 (r42) AFTER KS-4 ROTTED IT, AND THE ROT WAS THE HONEST KIND. This mutant anchored on
# `strconv.Quote(canonicalOf[i])`, and `24GROUND-P7`'s whole finding is that `canonicalOf[i]` IS THE WRONG
# ID — the chunk this one collided with, which in a chain was itself refused. No fix for that row could have
# left this anchor standing; b42 said so, left it rotted, and did not reshape the product around it. The
# escaped expression is now `survivor[i]`, the id the walk resolved. THE MUTATION IS UNCHANGED IN SUBSTANCE:
# the same call, the same two anchors, the same defect.
#
# RE-ANCHORED AGAIN 2026-08-01 (r43) AFTER KS-5 ROTTED THE GUARD, AND ONLY THE GUARD. `24GROUND-P8` DELETED
# the walk outright — `survivingCanonical` answered the wrong question, so the fix was a deletion — and this
# mutant's "the walk was not disturbed" check went with it. THE MUTATION ITSELF DID NOT MOVE ONE BYTE:
# `strconv.Quote(survivor[i])` still exists exactly once, at the composition site above the switch, and the
# import still has exactly one use. The guard now names the RESOLVER CALL that decides which id is escaped,
# which is the same role the walk held. r42 wrote of this file's last re-anchoring that "no fix for that row
# could have left this anchor standing"; that is now true twice, for the same reason, and both times the
# builder predicted the rot before editing and left it for this bench.
#
# TWO ANCHORS, AND BOTH ARE PRE-CHECKED — `H-b41-2`, the rot this unit already paid for once. The import
# cannot stay: Go refuses to compile an unused one, so a mutation that only touched the call site would fail
# to build and read as ROT rather than as a defect. Where a mutation genuinely needs two anchors, the rule is
# that EVERY anchor is checked, on the same text the substitution uses.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-c-hand-roll-the-quoting: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'strconv.Quote(survivor[i])' "${f}")" != "1" ]; then
    echo "g-ks-c-hand-roll-the-quoting: the escaped survivor id is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	"strconv"' "${f}")" != "1" ]; then
    echo "g-ks-c-hand-roll-the-quoting: the strconv import is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# ONE escaping call in the file, so removing the import cannot be masked by a second user of it.
if [ "$(grep -cF 'strconv.' "${f}")" != "1" ]; then
    echo "g-ks-c-hand-roll-the-quoting: strconv has more than one use — this mutant would leave the tree" >&2
    echo "                              uncompilable for a reason that is not the defect — ROTTED" >&2
    exit 1
fi

BEFORE='strconv.Quote(survivor[i])' \
AFTER='"\"" + survivor[i] + "\"" /* MUTANT g-ks-c-hand-roll-the-quoting */' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"
BEFORE='	"strconv"
' \
AFTER='' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-c-hand-roll-the-quoting' "${f}" || {
    echo "g-ks-c-hand-roll-the-quoting: marker absent" >&2; exit 1; }
# BOTH SUBSTITUTIONS LANDED. The half-application this checks for is exactly what rotted g-ks-a-silent-drop:
# the first perl applied, the second did not, and every other self-check passed.
if [ "$(grep -cF 'strconv.Quote' "${f}")" != "0" ]; then
    echo "g-ks-c-hand-roll-the-quoting: the escaping survived — substitution 1 did not land" >&2
    exit 1
fi
if [ "$(grep -cF '"strconv"' "${f}")" != "0" ]; then
    echo "g-ks-c-hand-roll-the-quoting: the strconv import survived — substitution 2 did not land" >&2
    exit 1
fi
# THE MUTATION IS ABOUT THE ESCAPING, SO THE INTERPOLATION MUST SURVIVE — and this check names the CODE that
# carries it rather than counting occurrences of the identifier. Written that way at the second attempt: the
# first counted lines matching `canonicalOf[i]` and expected two, and there are THREE, because the source
# names it IN A COMMENT. A self-check that a comment can satisfy or break is the project's own law arriving
# at my expense — VERIFY AGAINST CODE, COMMENTS ARE NOT EVIDENCE — and it reported ROT against a mutation
# that had applied perfectly.
if [ "$(grep -cF '"\"" + survivor[i] + "\""' "${f}")" != "1" ]; then
    echo "g-ks-c-hand-roll-the-quoting: the hand-quoted interpolation was not written exactly once" >&2
    exit 1
fi
# GUARD THE DIFF: the RESOLUTION that decides WHICH id is escaped must be untouched, or this would be
# g-ks-d-name-the-partner wearing another name and it would red a different gate for another reason.
if [ "$(grep -cF 'survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' "${f}")" != "1" ]; then
    echo "g-ks-c-hand-roll-the-quoting: over-applied — the resolution of the named survivor was disturbed" >&2
    exit 1
fi
# The reason must still be COMPOSED and still name the collision, or this would red arm 2 (anti-vacuity)
# instead of arm 1 and certify the wrong property.
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-c-hand-roll-the-quoting: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
# The DECISION must be untouched: this mutant is about the record's rendering alone.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-c-hand-roll-the-quoting: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-c-hand-roll-the-quoting: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
