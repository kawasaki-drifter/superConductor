#!/usr/bin/env sh
# MUTANT (G-HOS-over-narrow) — CONTRACT §6 item 2. Keeps the governsForDirectly guard intact (that is the
# builder's own fix, not what this mutant probes) but narrows the determiner scan to additionally require
# the noun phrase between the determiner and "for" be exactly ONE token — exactly the over-narrow bound
# HOS-2 forbids, and exactly the shape CONTRACT §1's corollary names admit_2 ("generator unit", a two-word
# noun phrase in apposition) as the counter-example to.
#
# Verified against CODE, never comments: the anchor is the exact scan loop in copulaPrecedesThroughDeterminer
# (api/grounding/support.go), unchanged since before the builder's fix — this mutant narrows it further.
#
# PREDICTED EFFECT: G-HOS-admit-2 goes RED (wrongly refused — two-word noun phrase, no participle, rejected
# solely for having more than one token between determiner and "for"). G-HOS-find-1 / G-HOS-find-2 stay
# green (still correctly refused — they are caught by the untouched governsForDirectly guard before this
# loop ever runs). G-HOS-admit-1 / G-HOS-ctl stay green (admit_1's single-token noun phrase still measures
# forIdx-detIdx==2; ctl has no determiner before its copula at all).
set -eu
s=api/grounding/support.go

anchor='	sawDeterminer := false
	for j := forIdx - 1; j >= 0; j-- {
		if copulaVerbs[clean[j]] {
			return sawDeterminer
		}
		if nominalDeterminers[clean[j]] {
			sawDeterminer = true
		}
		if endsClause(fields[j]) || clauseCoordinators[clean[j]] {
			return false // left the clause without reaching a copula
		}
	}
	return false'

n="$(grep -c 'sawDeterminer := false' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "g-hos-over-narrow: expected exactly one 'sawDeterminer := false' in ${s}; found ${n}." >&2
    echo "        The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='	// MUTANT g-hos-over-narrow: additionally requires exactly one token between the determiner and "for".
	sawDeterminer := false
	detIdx := -1
	for j := forIdx - 1; j >= 0; j-- {
		if copulaVerbs[clean[j]] {
			return sawDeterminer && detIdx >= 0 && forIdx-detIdx == 2
		}
		if nominalDeterminers[clean[j]] {
			sawDeterminer = true
			detIdx = j
		}
		if endsClause(fields[j]) || clauseCoordinators[clean[j]] {
			return false // left the clause without reaching a copula
		}
	}
	return false'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("g-hos-over-narrow: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT g-hos-over-narrow: additionally requires exactly one token' "${s}"; then
    echo "g-hos-over-narrow: mutation did not apply." >&2
    exit 1
fi
if grep -q 'return sawDeterminer$' "${s}"; then
    echo "g-hos-over-narrow: the original unconditional 'return sawDeterminer' survived." >&2
    exit 1
fi
