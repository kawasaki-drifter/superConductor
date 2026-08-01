#!/usr/bin/env sh
# MUTANT (G-KS-a, arm 1) — THE COLLISION IS REFUSED CORRECTLY AND NOTHING SAYS SO. The drop branch keeps its
# decision and loses its record: the chunk simply never reaches the model and `dropped` stays empty.
#
# This is the half of KS-1(a) that is easiest to lose in a refactor and impossible to notice from the outside
# — the answer of record is IDENTICAL either way, because the victim grounds in both. What changes is that a
# corpus chunk silently never reaches the model, which is how an operator ends up debugging a retrieval they
# cannot see; `docs/00` §5 says they cannot build software, and known_set.go's own fix comment calls this
# channel "the half of KS-1 that makes the other half honest". A slice nobody appends to is docs/04's
# never-fired shape, and the contract named the risk as `H-ks-3` before the code existed.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-a-silent-drop: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'case derived[i]:' "${f}")" != "1" ]; then
    echo "g-ks-a-silent-drop: the drop branch is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}")" != "1" ]; then
    echo "g-ks-a-silent-drop: the collision reason is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='case derived[i]:' \
AFTER='case derived[i]: // MUTANT g-ks-a-silent-drop: refused, and not recorded
			if false {' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"
BEFORE='"chunks, and the resolver would then refuse a citation of " + canonicalOf[i] +
					" that is correct. The canonical chunk keeps its place and this one is not shown.",
			})' \
AFTER='"chunks, and the resolver would then refuse a citation of " + canonicalOf[i] +
					" that is correct. The canonical chunk keeps its place and this one is not shown.",
			})
			}' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-a-silent-drop' "${f}" || { echo "g-ks-a-silent-drop: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'case derived[i]: // MUTANT g-ks-a-silent-drop' "${f}")" != "1" ]; then
    echo "g-ks-a-silent-drop: the branch marker was not written exactly once" >&2
    exit 1
fi
if [ "$(grep -cF 'if false {' "${f}")" != "1" ]; then
    echo "g-ks-a-silent-drop: the dead-record guard was not written exactly once" >&2
    exit 1
fi
# GUARD THE DIFF: the DECISION must survive — only the RECORD goes. If the drop itself were disabled this
# would be g-ks-a-admit-collision wearing another name, and it would red a different arm for another reason.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-a-silent-drop: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
# The per-chunk refusal record must also survive: this mutant is about the COLLISION reason alone.
if ! grep -qF 'the guard did not admit this chunk for the model context' "${f}"; then
    echo "g-ks-a-silent-drop: over-applied — pass 1's refusal record was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-a-silent-drop: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
