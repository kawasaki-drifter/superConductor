#!/usr/bin/env sh
# MUTANT (G-SXS-b, §2 Q2) — 🚨 A NEW OPERATOR-FACING EXIT JOINS THE PACKAGE AND NOBODY PUTS IT ON THE SEAM.
# `Store.CorpusChunkCount` is added for a status endpoint. It reads the mission's database, it returns an
# error, it wraps that error in this appliance's prefix — and on a damaged image it hands the caller
# `database disk image is malformed (11)`.
#
# ⭐ A MUTANT FOR A CENSUS MUST *ADD* CODE, NOT DELETE IT. The property `G-SXS-b` holds is a NEGATIVE over a
# population — *no exported error-returning exit of this package is ungraded* — and the only way to falsify a
# negative is to produce a member. This is the recorded law from the `24SPILL` seal arc (`REVIEW-r67`: *"a
# mutant for a NEGATIVE property must ADD code"*), and it is why the deletions elsewhere in this directory
# cannot certify this arm.
#
# ⚠️ AND IT IS INVISIBLE TO EVERY OTHER ARM OF THIS UNIT, BY CONSTRUCTION. `G-SXS-a` drives `drivenExits`;
# a new exit is not on it, so the sweep never calls it and thirteen pages × twenty exits stay green. THAT IS
# THE ENTIRE POINT: the sweep is a list, the census is a rule, and a list cannot notice a member that was
# added after it was written. `24SPILL-P43` was filed because `Store.Append` was off the seam; `24SPILL-P47`
# because `OpenSealed` was; both were found by a human, twice, after the arm that was supposed to cover them
# had gone green.
#
# WHY A REAL PERSON SHIPS THIS: it is four lines, it is read-only, it does not touch the seal, and every
# reviewer's attention is on the three exits that were just fixed. `gates/engine-words-seam`'s P3 reflection
# over `*knowledge.Store` DOES see a new method — so if this mutant is caught only there, the census here is
# certifying nothing new; the arm must name it itself.
#
# WHAT IT COSTS: exactly what the last two findings in this family cost, on the next exit anyone adds.
set -eu
f=services/knowledge/store.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if old != nil {
		if err := carryRecord(context.Background(), st, old); err != nil {
			_ = st.Close()
			return nil, fmt.Errorf("knowledge: reopen (unsealed): carry record: %w", err)
		}
	}
	return st, nil
}
GOEOF
cat >"${new}" <<'GOEOF'
	if old != nil {
		if err := carryRecord(context.Background(), st, old); err != nil {
			_ = st.Close()
			return nil, fmt.Errorf("knowledge: reopen (unsealed): carry record: %w", err)
		}
	}
	return st, nil
}

// CorpusChunkCount reports how many chunks the served corpus holds, for the operator's status view.
//
// MUTANT (24SPILL-P47 / CONTRACT §2 Q2): a new exported, error-returning, operator-facing exit of
// services/knowledge, added without being driven by any arm, without a declared exclusion, and without the
// seam. On a damaged working image it returns sqlite's own sentence to whoever asked how big the corpus is.
func (s *Store) CorpusChunkCount(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM corpus_chunk`).Scan(&n); err != nil {
		return 0, fmt.Errorf("knowledge: corpus chunk count: %w", err)
	}
	return n, nil
}
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'return nil, fmt.Errorf("knowledge: reopen (unsealed): carry record: %w", err)' "${f}")" -ne 1 ]; then
    echo "g-sxs-b-a-new-exit-joins-the-package-unseamed: ReopenUnsealed's carry-record return — this" >&2
    echo "    mutant's insertion anchor — is not in ${f} exactly once. Re-author it." >&2
    exit 1
fi
if grep -qF 'func (s *Store) CorpusChunkCount(' "${f}"; then
    echo "g-sxs-b-a-new-exit-joins-the-package-unseamed: CorpusChunkCount ALREADY EXISTS in ${f}. This" >&2
    echo "    mutant adds an exit that the census has never seen; if the product now has one by this name," >&2
    echo "    the mutation would be a no-op and would certify nothing." >&2
    exit 1
fi

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if ! grep -qF 'func (s *Store) CorpusChunkCount(ctx context.Context) (int, error) {' "${f}"; then
    echo "g-sxs-b-a-new-exit-joins-the-package-unseamed: THE MUTATION DID NOT APPLY — the new exit is not" >&2
    echo "    in ${f} (docs/04 #3: a mutant that mutates nothing and reports success)." >&2
    exit 1
fi
if ! grep -qF 'return 0, fmt.Errorf("knowledge: corpus chunk count: %w", err)' "${f}"; then
    echo "g-sxs-b-a-new-exit-joins-the-package-unseamed: the new exit does not return a wrapped engine" >&2
    echo "    error, so it is not the defect this mutant claims to be." >&2
    exit 1
fi
if grep -qF 'withheldEngineWords(roleCorpus, s.corpusChunkCount' "${f}"; then
    echo "g-sxs-b-a-new-exit-joins-the-package-unseamed: the new exit appears to be seamed. It must NOT be:" >&2
    echo "    the census's claim is that it names an exit nothing grades." >&2
    exit 1
fi
