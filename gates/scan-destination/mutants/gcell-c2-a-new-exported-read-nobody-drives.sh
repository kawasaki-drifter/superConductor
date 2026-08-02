#!/usr/bin/env sh
# MUTANT (G-CELL-c2) — THE CLASS GAINS A MEMBER AND THE COVERAGE LIST DOES NOT.
#
# WHAT IT DOES. `*knowledge.Store` gains one exported read — `LatestSeq`, a two-line "what is the newest
# record row" accessor of exactly the shape `worthalook`/pagination callers ask for — which queries the
# record and scans a stored cell.
#
# WHY IT IS A REAL, SHIPPABLE CHANGE AND NOT A PLANTED BUG. It is the most ordinary thing that happens to a
# store: a caller needs one more read, so the store grows one more method. Nothing about writing it tells
# the author that a gate somewhere holds a hand-written list of read paths to poison, and nothing in the
# build says so either. That is precisely the failure mode: G-CELL-c's coverage of the product is a NAMED
# SET, and a named set is complete only until somebody adds a member.
#
# G-CELL-c2 must go RED, naming `LatestSeq` as neither driven nor declared not-a-read. This is the "both
# halves" clause (`docs/03` §4): G-CELL-c drives a list, and this is what stops the list going quietly out
# of date. Without it, the day this method lands, G-CELL-c reports the product clean on a read path it has
# never once executed.
set -eu

cat >> services/knowledge/store.go <<'GO'

// LatestSeq returns the seq of the newest record row, or 0 for a cold record. // MUTANT gcell-c2
func (s *Store) LatestSeq(ctx context.Context) (int64, error) { // MUTANT gcell-c2
	var seq int64
	err := s.db.QueryRowContext(ctx, `SELECT seq FROM record ORDER BY seq DESC LIMIT 1`).Scan(&seq)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return seq, err
}
GO

# --- Verify against CODE, never against the comment above it. ---------------------------------------
if ! perl -0777 -ne 'exit(/^func \(s \*Store\) LatestSeq\(ctx context\.Context\) \(int64, error\) \{/m ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-c2-a-new-exported-read-nobody-drives: mutation did not apply — no new exported method" >&2
    exit 1
fi
# IT MUST ACTUALLY READ. A method that scans nothing is not a read path, and a gate red about it would be
# red about the wrong thing — the clause is "an undriven READ", not "an undriven name".
if ! perl -0777 -ne 'exit(/LIMIT 1`\)\.Scan\(&seq\)/ ? 0 : 1)' services/knowledge/store.go; then
    echo "gcell-c2-a-new-exported-read-nobody-drives: PARTIAL — the new method does not scan a stored cell," >&2
    echo "                                           so it is not the read path this mutant claims to add" >&2
    exit 1
fi
# AND THE COVERAGE LIST MUST NOT HAVE BEEN WIDENED TO MATCH — that would be the exam grading itself.
if grep -qF 'LatestSeq' gates/scan-destination/g_cellc_effect_test.go; then
    echo "gcell-c2-a-new-exported-read-nobody-drives: precondition broken — the gate's own driven set already" >&2
    echo "                                           names LatestSeq, so a green would mean nothing" >&2
    exit 1
fi
exit 0
