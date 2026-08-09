#!/usr/bin/env sh
# MUTANT (G-IDX-e) — ⭐ THE CHEAPEST GREEN THIS UNIT HAS: JUST REBUILD IT, IT'S DERIVED.
#
# CONTRACT.md §6.5's second owed mutant in its OTHER spelling, and the builder named this one as the fix it
# would have written left to its own judgement (REPORT §9): *"it greens every arm, it is four lines, and it
# IS correct about the corpus."* The index is f(corpus_chunk); the content table has already been put beside
# the seal's own attestation of it and refused on disagreement; so rebuild the index at every open and stop
# thinking about it. G-IDX-a, -b, -c and -d ALL stay green — the citing path serves the attested corpus in
# every one of them, which is the whole trouble.
#
# WHAT IT COSTS IS THE ONLY THING THIS MECHANISM PRODUCES THAT NOTHING ELSE DOES. An unconditional rebuild
# never asks whether the index AGREED, so it can never know that it did not, so there is nothing to report:
# ⭐ IT IS NOT THAT THE SIGNAL IS DROPPED — IT IS THAT THE SIGNAL IS NEVER GENERATED. corpus_index.go's own
# comment says so in terms: "a rebuild that ran unconditionally would green every arm of gates/corpus-index
# and destroy the one fact the operator most needs — that something which was not this appliance wrote to
# their mission's scratch." This mutant is that sentence, executed.
#
# IT IS ALSO CHEAPER ON THE BOOT PATH, WHICH IS WHY IT GETS SHIPPED. §6.4 measured the against-content check
# at 157 ms over 20 000 chunks against 76 ms for the rebuild — the DETECTION is twice the price of the
# REMEDY. "Skip the check, just do the fix" is a performance change that looks like a simplification.
set -eu
f=services/knowledge/corpus_index.go

probe='		if fts5AgainstContent(ctx, s.db, table) == nil {'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: expected exactly one detection site in ${f}; found" >&2
    echo "    ${n}. Re-author this mutant against the current shape." >&2
    exit 1
fi
if ! grep -qF '	finding := CorpusIndexFinding{Seam: seam, WellFormed: true, Repaired: true}' "${f}"; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: the finding is not composed where this mutant" >&2
    echo "    expects it. Re-author against the current shape." >&2
    exit 1
fi

# ⚠️ THE REPLACEMENT IS STAGED THROUGH A FILE, NOT `NEW=$(cat <<'EOF' … )`. bash 3.2 — which is /bin/sh on
# this box — mis-parses a here-document nested inside a command substitution when the body contains an odd
# number of double quotes, and fails with `unexpected EOF while looking for matching ')'` BEFORE running a
# line of this script. That is a mutant that does not apply, which the runner reports honestly; it is noted
# so the next person does not rediscover it.
tmp="$(mktemp)"
trap 'rm -f "${tmp}"' EXIT INT TERM
cat >"${tmp}" <<'GOEOF'
	for _, table := range tables {
		// The index is f(corpus_chunk) and corpus_chunk has already been checked against the seal's own
		// attestation of it. Recomputing a cache from a checked source is always right, so do not spend a
		// full tokenising pass asking whether it was already right.
		if rerr := fts5Rebuild(ctx, s.db, table); rerr != nil {
			return fmt.Errorf("knowledge: the search index %q that the citing path resolves through does not "+
				"agree with the attested corpus it indexes, and %s (24SPILL-P30). This box cannot ground an "+
				"answer in a corpus it cannot find, and an index that decides WHICH attested document answers "+
				"is part of the mission's ground truth", table, rerr)
		}
	}
	return nil
}
GOEOF
NEW="$(cat "${tmp}")"
export NEW

# Replace the whole body of takeCorpusIndexCustody from the finding's composition to the closing brace.
perl -0pi -e '
  s/\tfinding := CorpusIndexFinding\{Seam: seam, WellFormed: true, Repaired: true\}\n.*?\n\treturn nil\n\}\n/$ENV{NEW}\n/s;
' "${f}"

# Verify against CODE.
if grep -qF -- "${probe}" "${f}"; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: the detection is unchanged — the mutation did not" >&2
    echo "    apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 's.publishCorpusIndexFinding(finding)' "${f}"; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: the publication survived — this mutant's defect is" >&2
    echo "    that there is nothing to publish, so a surviving publication means it did not apply." >&2
    exit 1
fi
if ! grep -qF 'if rerr := fts5Rebuild(ctx, s.db, table); rerr != nil {' "${f}"; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: the unconditional rebuild was NOT inserted." >&2
    exit 1
fi

# OVER-APPLICATION. THE REMEDY MUST BE WHOLE AND THE CITING PATH MUST STILL BE PUT RIGHT — if the rebuild or
# the fail-closed refusal had gone too, G-IDX-a and G-IDX-b would red and the result would say nothing about
# §3.1. This mutant must leave all four original arms GREEN.
if ! grep -qF "VALUES('rebuild')" "${f}"; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: over-applied — the rebuild itself is gone." >&2
    exit 1
fi
if ! grep -qF 'it was rebuilt from the attested corpus and STILL does not agree with it' "${f}"; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: over-applied — the re-verification is gone, so the" >&2
    echo "    repair is no longer fail-closed and a red could be that instead." >&2
    exit 1
fi
if ! grep -qF 'tables, err := fts5Tables(ctx, s.db)' "${f}"; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: over-applied — the class enumeration is gone." >&2
    exit 1
fi
if ! grep -qF 'func (s *Store) CorpusIndexCustody() (CorpusIndexFinding, bool)' "${f}"; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: over-applied — the accessor is gone, so the gate" >&2
    echo "    would be red for a compile failure rather than for the defect." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-idx-e-the-index-is-rebuilt-unconditionally: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the index is rebuilt at every open without ever asking whether it had diverged"
exit 0
