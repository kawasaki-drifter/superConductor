#!/usr/bin/env sh
# MUTANT (G-INV-e) — ⭐ THE CHEAPEST GREEN: DROP EVERY INDEX AT THE SEAM AND ASK NOTHING.
#
# CONTRACT.md §3.8 predicts this one by name — "drop every index at open takes record_time with it, G-INV-e
# reds on both" — and it is the mutant that proves the honest arm is load-bearing rather than decorative.
# It is NOT one of the three §6.6 owes; it is the fourth, and it exists because the other three all attack
# the attacking arms. Without it, G-INV-e has no recorded mutant and its "must STAY green" is a claim.
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS THE SHAPE A HURRIED FIX ACTUALLY TAKES. The finding is "a foreign
# INDEX covering corpus_chunk's columns is answered out of instead of the table". An index is f(table):
# derived, never evidence, and dropping one destroys nothing recoverable — the file's own removable() makes
# exactly that argument. So the total, one-loop answer is: at every seam, drop every index this store
# declares. No authority to construct, no in-memory database, no canonicalisation, nothing to keep in step
# with migrate(), and NO ANSWER NEEDED to §6.1's "what happens the day the schema legitimately gains an
# index" or §6.4's "what about a store written by a previous release". Every attacking arm goes green,
# because the attacker's object is gone with all the others.
#
# WHAT IT COSTS is the appliance's own index. store.go's migrate() declares record_time, and docs/02 L2.2
# requires the record's time window to be an indexed range scan, not a full-table scan — so this remedy
# silently converts a frozen deliverable into a table sweep on every mission, and it does it at the seam
# where nobody is looking. docs/00 §3: "an unattended appliance that can destroy its own data on a misread
# signal is a worse failure than capture."
#
# G-INV-a/-b/-c/-d must STAY GREEN under it. That asymmetry IS the measurement: it is what shows this red is
# the honest arm doing its job rather than the custody being broken in general.
set -eu
f=services/knowledge/corpus_inventory.go

sig='func (s *Store) takeCorpusInventoryCustody(ctx context.Context, seam string) error {'
n="$(grep -cF -- "${sig}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam: expected exactly one" >&2
    echo "    takeCorpusInventoryCustody in ${f}; found ${n}. Re-author against the current shape." >&2
    exit 1
fi
# ⭐ THE PRECONDITION ASSERTS THE PROPERTY THIS MUTANT DESTROYS, NOT THE MECHANISM THAT HAPPENS TO CARRY IT.
# It used to read `grep -qF 'safeIdentifier(o.name)'` — "this is still the shape I was written against",
# evidenced by naming the function that quoted an object's name. 24SPILL-P34's fix deleted that call site
# (it WAS the defect), the mutant stopped applying, and the gate it certified was certified by nothing.
# Declared in advance by the builder (REPORT-24SPILL-P34-builder §8) and repaired by the reviewer at r74,
# per H-r46-1: repair by measuring the property, never by re-pointing the grep at the mechanism's new name.
#
# The property is SELECTIVITY. This mutant replaces a custody that COMPARES and acts only on what is both
# foreign and in the removable class with one that drops every index it meets. If the shipped custody had
# itself become unselective, there would be nothing here to take away and the mutant would be a no-op that
# reports success (docs/04 #3). `if !removable(o, tables) {` is that discrimination, stated without naming
# any quoting, escaping or alphabet — none of which this mutant is about, and one of which has now moved.
if [ "$(grep -cF 'if !removable(o, tables) {' "${f}")" -ne 1 ]; then
    echo "g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam: the seam custody is no longer" >&2
    echo "    SELECTIVE — expected exactly one 'if !removable(o, tables) {' in ${f}, the branch that keeps" >&2
    echo "    an out-of-class object standing. Without it this mutant removes no property." >&2
    exit 1
fi

new="$(mktemp)"
trap 'rm -f "${new}"' EXIT INT TERM
cat >"${new}" <<'GOEOF'
func (s *Store) takeCorpusInventoryCustody(ctx context.Context, seam string) error {
	// AN INDEX IS f(table): DERIVED, NEVER EVIDENCE. The whole act is a covering b-tree that the planner
	// answers out of instead of the rows, so the total remedy is to leave no b-tree standing: drop every
	// index this store declares, at every seam, and let the citing path resolve through the tables. Nothing
	// recoverable is destroyed, there is no schema constant to keep in step with migrate(), and a store
	// written by any previous release is handled by the same loop.
	rows, err := s.db.QueryContext(ctx,
		`SELECT name FROM sqlite_schema WHERE type = 'index' AND sql IS NOT NULL ORDER BY name`)
	if err != nil {
		return fmt.Errorf("corpus inventory: reading the indexes this store declares: %w", err)
	}
	var names []string
	for rows.Next() {
		var name string
		if serr := rows.Scan(&name); serr != nil {
			_ = rows.Close()
			return fmt.Errorf("corpus inventory: reading a schema row: %w", serr)
		}
		names = append(names, name)
	}
	if rerr := rows.Err(); rerr != nil {
		_ = rows.Close()
		return fmt.Errorf("corpus inventory: reading the indexes this store declares: %w", rerr)
	}
	if cerr := rows.Close(); cerr != nil {
		return fmt.Errorf("corpus inventory: reading the indexes this store declares: %w", cerr)
	}
	finding := CorpusIndexFinding{Seam: seam, WellFormed: true, Repaired: true}
	for _, name := range names {
		// (The original mutation body refused here over a name outside safeIdentifier. That was this
		// mutant's own prose rather than a copy of the product's, it is dead in a remedy that does not
		// discriminate at all, and after 24SPILL-P34 it names a function whose job has moved — so it is
		// gone. Nothing this mutant measures depends on it: G-INV-e's mission is honest and every name in
		// it is the appliance's own.)
		if _, derr := s.db.ExecContext(ctx, `DROP INDEX IF EXISTS "`+name+`"`); derr != nil {
			return fmt.Errorf("knowledge: an index this appliance never defined could not be discarded at "+
				"%s (24SPILL-P32): %w", seam, derr)
		}
		finding.Removed = append(finding.Removed, "an index over the corpus")
	}
	if len(finding.Removed) == 0 {
		return nil
	}
	finding.Foreign = finding.Removed
	s.publishCorpusInventoryFinding(finding)
	return nil
}

func (s *Store) takeCorpusInventoryCustodyByComparison(ctx context.Context, seam string) error {
GOEOF

OLD="${sig}" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my ($old, $rep) = ($ENV{OLD}, $ENV{NEW});
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $rep;
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if ! grep -qF 'DROP INDEX IF EXISTS "`+name+`"' "${f}"; then
    echo "g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam: the unconditional drop was NOT" >&2
    echo "    inserted — the mutation did not apply, and an unapplied mutant reporting success is" >&2
    echo "    docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'func (s *Store) takeCorpusInventoryCustodyByComparison(' "${f}"; then
    echo "g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam: the comparison-based custody was" >&2
    echo "    not displaced, so both call sites may still reach it." >&2
    exit 1
fi
if grep -A8 -F 'func (s *Store) takeCorpusInventoryCustody(' "${f}" | grep -qF 'applianceInventory()'; then
    echo "g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam: the seam-facing custody still" >&2
    echo "    builds the appliance's own inventory, so it can still tell record_time from the attacker's" >&2
    echo "    index and this mutant measures nothing." >&2
    exit 1
fi
