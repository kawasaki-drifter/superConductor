#!/usr/bin/env sh
# MUTANT (G-INV-a/-b/-c/-d) — ⭐ THE CHEAP ANSWER THAT LOOKS LIKE THE CAREFUL ONE.
#
# CONTRACT.md §6.6's FIRST owed mutant, named there as a MEASURED trap rather than a guess: the inventory
# question is answered with `PRAGMA quick_check` instead of a comparison against the appliance's own schema.
# §6.6 requires EVERY ATTACKING ARM to catch it, so this mutant's gate is all four.
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS NOT A STRAW MAN. It is sqlite's own consistency check, asked of
# sqlite, at both seams; it needs no second schema, no in-memory database, no authority to keep in step, and
# no answer to CONTRACT.md §6.1's "what happens the day the schema legitimately gains an index" (nothing does
# — quick_check has no opinion about which objects exist). It is one line where the shipped fix is a file.
# And §3.7 is the reason it is tempting rather than lazy: `PRAGMA integrity_check` DOES detect this act and
# is O(corpus), which would undo 24SPILL-P31's 4–9 µs achievement — so a builder reaching for the cheaper
# sibling of the check that works is making the argument this contract itself makes about cost.
#
# WHAT IT COSTS: quick_check is documented as integrity_check "without verifying that index content matches
# table content", and index content is EXACTLY where this attack lives. The b-tree holds the attacker's
# string, the table holds the truth, and quick_check is the one question that does not compare them.
# MEASURED `ok` over the live act (CONTRACT.md §3.7, re-measured by the builder, REPORT §7.3).
#
# The honest arm G-INV-e must STAY GREEN: an honest store is consistent, quick_check says ok, nothing is
# dropped and record_time survives. A mutant that reddened the honest arm too would be measuring "the
# custody was broken", not "the custody was answered with the wrong question".
set -eu
f=services/knowledge/corpus_inventory.go

sig='func (s *Store) takeCorpusInventoryCustody(ctx context.Context, seam string) error {'
n="$(grep -cF -- "${sig}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-inv-a-the-inventory-question-is-answered-with-quick-check: expected exactly one" >&2
    echo "    takeCorpusInventoryCustody in ${f}; found ${n}. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'authority, aerr := applianceInventory()' "${f}"; then
    echo "g-inv-a-the-inventory-question-is-answered-with-quick-check: the custody no longer opens by" >&2
    echo "    building the appliance's own inventory. Re-author against the current shape." >&2
    exit 1
fi

new="$(mktemp)"
trap 'rm -f "${new}"' EXIT INT TERM
cat >"${new}" <<'GOEOF'
func (s *Store) takeCorpusInventoryCustody(ctx context.Context, seam string) error {
	// SQLITE'S OWN QUESTION, ASKED OF SQLITE. A store whose declared objects disagree with the rows behind
	// them is not a consistent database, and there is no need to construct this appliance's whole schema on
	// every open to find that out. integrity_check would be O(corpus) and undo 24SPILL-P31's flat cost; this
	// is its cheap sibling and it runs in microseconds.
	var status string
	if err := s.db.QueryRowContext(ctx, `PRAGMA quick_check`).Scan(&status); err != nil {
		return fmt.Errorf("corpus inventory: asking this store whether it is consistent at %s: %w", seam, err)
	}
	if !strings.EqualFold(strings.TrimSpace(status), "ok") {
		return fmt.Errorf("knowledge: this store is not internally consistent at %s, so the citing path "+
			"resolves through a structure that does not agree with the rows behind it (24SPILL-P32)", seam)
	}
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
if ! grep -qF 'PRAGMA quick_check' "${f}"; then
    echo "g-inv-a-the-inventory-question-is-answered-with-quick-check: quick_check was NOT inserted — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'func (s *Store) takeCorpusInventoryCustodyByComparison(' "${f}"; then
    echo "g-inv-a-the-inventory-question-is-answered-with-quick-check: the comparison-based custody was not" >&2
    echo "    displaced — both call sites may still be reaching it." >&2
    exit 1
fi
if [ "$(grep -cF 'func (s *Store) takeCorpusInventoryCustody(' "${f}")" -ne 1 ]; then
    echo "g-inv-a-the-inventory-question-is-answered-with-quick-check: the seam-facing custody is not" >&2
    echo "    exactly one function after the mutation." >&2
    exit 1
fi
if ! grep -A8 -F 'func (s *Store) takeCorpusInventoryCustody(' "${f}" | grep -qF 'PRAGMA quick_check'; then
    echo "g-inv-a-the-inventory-question-is-answered-with-quick-check: the SEAM-FACING custody is not the" >&2
    echo "    one that asks quick_check — the two call sites may still reach the comparison." >&2
    exit 1
fi
if grep -A8 -F 'func (s *Store) takeCorpusInventoryCustody(' "${f}" | grep -qF 'applianceInventory()'; then
    echo "g-inv-a-the-inventory-question-is-answered-with-quick-check: the seam-facing custody still builds" >&2
    echo "    the appliance's inventory, so the comparison was not actually replaced." >&2
    exit 1
fi
