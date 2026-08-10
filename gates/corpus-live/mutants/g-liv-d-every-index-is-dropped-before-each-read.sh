#!/usr/bin/env sh
# MUTANT (G-LIV-d) — ⭐ NOTHING CAN RE-AIM A QUERY THAT RESOLVES THROUGH NO INDEX AT ALL.
#
# THE HONEST ARM'S MUTANT, and it is the one this unit needs most. `gates/corpus-live/CONTRACT.md` §4 names
# three cheapest greens that `G-LIV-d` exists to foreclose; this is the second of them, built. The read seam
# stops comparing anything against anything and simply DROPS EVERY INDEX THE STORE DECLARES before it
# answers.
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS THE CHEAPEST CORRECT-LOOKING ANSWER IN THE FILE. The finding is
# "an object nobody here declared decides what text is served"; the fix that needs no authority, no
# inventory, no `migrate()` executed and read back, no removable class and no verifier is to leave the
# planner nothing to choose. It is `O(schema)` like the shipped fix, it is a dozen lines instead of four
# hundred, and it makes `G-LIV-a`, `-b` and `-c` — every ATTACKING arm in this unit — pass, because the
# attacker's covering index is gone before the query is planned. **A reviewer grading this unit on its
# attacking arms alone would accept it.**
#
# WHAT IT COSTS is `docs/02` L2.2's `record_time`: the record's time window becomes a full-table scan, and
# the appliance has destroyed its own structure on every answer to defend against an attacker who is not
# there — `docs/00` §3, *"an unattended appliance that can destroy its own data on a misread signal is a
# worse failure than capture"*, with the misread signal being no signal at all. It also spends the intrusion
# signal: an appliance that drops everything it meets never notices that anything was ever added.
#
# ⭐ AND THE ASYMMETRY IS THE MEASUREMENT. `G-LIV-d` must go RED and `G-LIV-a`/`-b`/`-c` must STAY GREEN.
# That is the "both halves" this unit's §4 is about: the attacking arms say the appliance stopped the
# forgery, and only the honest arm says what it cost.
set -eu
f=services/knowledge/corpus_live.go

if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamRead)' "${f}")" -ne 1 ]; then
    echo "g-liv-d-every-index-is-dropped-before-each-read: expected exactly one delegation to the seam" >&2
    echo "    custody in ${f}. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'record_time' services/knowledge/store.go)" -lt 1 ]; then
    echo "g-liv-d-every-index-is-dropped-before-each-read: store.go's migrate() no longer declares" >&2
    echo "    record_time, which is the index this mutant destroys. Re-author against the current shape." >&2
    exit 1
fi

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
func (s *Store) takeCorpusInventoryCustodyAtRead(ctx context.Context) error {
	if err := s.takeCorpusInventoryCustody(ctx, corpusIndexSeamRead); err != nil {
		return fmt.Errorf("knowledge: this mission cannot answer out of the structure it is standing on "+
			"(24SPILL-P33): %w. The boot-time custody of this store PASSED — the object arrived afterwards, "+
			"while the box was serving, which is a writer on the mission's scratch and not a bad artefact", err)
	}
	return nil
}
GOEOF
cat >"${new}" <<'GOEOF'
// MUTANT (gates/corpus-live §4, cheapest green #2): an object nobody here declared can only decide what is
// served if the planner is allowed to choose it. So leave it nothing to choose — drop every index this
// store declares before answering, and there is no set to take custody of.
func (s *Store) takeCorpusInventoryCustodyAtRead(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT name FROM sqlite_schema WHERE type='index' AND name NOT LIKE 'sqlite\_%' ESCAPE '\'`)
	if err != nil {
		return fmt.Errorf("knowledge: reading the declared indexes: %w", err)
	}
	var names []string
	for rows.Next() {
		var n string
		if serr := rows.Scan(&n); serr != nil {
			_ = rows.Close()
			return fmt.Errorf("knowledge: reading the declared indexes: %w", serr)
		}
		names = append(names, n)
	}
	if cerr := rows.Close(); cerr != nil {
		return fmt.Errorf("knowledge: reading the declared indexes: %w", cerr)
	}
	for _, n := range names {
		if _, derr := s.db.ExecContext(ctx, `DROP INDEX IF EXISTS "`+n+`"`); derr != nil {
			return fmt.Errorf("knowledge: this mission cannot answer out of the structure it is standing on "+
				"(24SPILL-P33): %w", derr)
		}
	}
	return nil
}
GOEOF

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

# --- Verify against CODE, both halves -------------------------------------------------------------
if ! grep -qF 'DROP INDEX IF EXISTS' "${f}"; then
    echo "g-liv-d-every-index-is-dropped-before-each-read: the blanket DROP is NOT in ${f} — the mutation" >&2
    echo "    did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamRead)' "${f}"; then
    echo "g-liv-d-every-index-is-dropped-before-each-read: the real comparison is STILL being delegated to." >&2
    echo "    This mutant REPLACES it; a tree with both is neither the fix nor the mutant." >&2
    exit 1
fi
if [ "$(grep -cF 'takeCorpusInventoryCustodyAtRead(ctx)' services/knowledge/store.go)" -ne 1 ]; then
    echo "g-liv-d-every-index-is-dropped-before-each-read: the read-seam CALL SITE in store.go was" >&2
    echo "    disturbed. This mutant leaves the seam in place and replaces what it does." >&2
    exit 1
fi
