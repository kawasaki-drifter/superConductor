#!/usr/bin/env sh
# MUTANT (G-ADR-d) — ⭐ ANYTHING I CANNOT SPELL, I DESTROY. CONTRACT.md §6.6's THIRD OWED MUTANT.
#
# WHY A REAL PERSON SHIPS THIS, AND THE ARGUMENT FOR IT IS GENUINELY GOOD. removable() decides "can this
# object change what Retrieve returns, and can it be removed without destroying anything" out of two fields
# READ FROM THE VERY SCHEMA THE ATTACKER JUST WROTE TO — o.kind and o.tblName come from sqlite_schema, and
# 24SPILL-P32's own attack rewrote a row in that table through PRAGMA writable_schema. So: an object whose
# NAME was chosen to step outside every alphabet this appliance uses is an object whose DECLARATION you have
# no reason to trust either. It is not classifiable, therefore it is not safe, therefore it goes. The
# mission opens, nothing refuses, no boundary survives for the next attacker to read, and every arm named
# after 24SPILL-P34 is green.
#
# ⭐ WHAT IT COSTS IS THE HALF THAT MAKES THE OTHERS MEAN ANYTHING (§2 P5). ingestion/corpus.py really ships
# corpus_embedding. A TABLE HOLDS SOMETHING — that is the entire reason removable() excludes it, and the
# reason the shipped remedy REPORTS a foreign table and leaves it standing. Under this mutant a table the
# appliance never declared, carrying a mission's data, is DROPPED because of what somebody called it.
# docs/00 §3: "an unattended appliance that can destroy its own data on a misread signal is a worse failure
# than capture" — and here the misread signal is a hyphen.
#
# ⭐ THE ASYMMETRY IS THE MEASUREMENT, AND CONTRACT.md §6.6 PREDICTS IT EXACTLY: "G-ADR-d must catch it, and
# G-ADR-a/-b must not." G-ADR-a and -b plant an INDEX and a STATISTICS row — both already IN the removable
# class under either name — so a class widened by unspellability behaves identically for them and they stay
# GREEN. Only G-ADR-d plants something OUT of the class, and only G-ADR-d reds. A red anywhere else would
# mean this mutant had broken the custody in general rather than removed the both-halves property.
#
# EXPECTED: G-ADR-d RED ("the appliance DESTROYED a table it had classified as one it must not remove,
# because it could not spell the name. A mission's embeddings are gone."). G-ADR-a, -b, -c STAY GREEN.
set -eu
f=services/knowledge/corpus_inventory.go

if [ "$(grep -cF 'func removable(o schemaObject, tables map[string]bool) bool {' "${f}")" -ne 1 ]; then
    echo "g-adr-d-what-it-cannot-spell-is-destroyed: expected exactly one removable() in ${f}." >&2
    echo "    Re-author against the current shape." >&2
    exit 1
fi
# ⚠️ THE ALPHABET IS THIS MUTANT'S OWN PROSE AND NOT A CALL TO corpus_index.go's safeIdentifier — the same
# note as g-adr-a's, for the same reason: g-inv-e rotted this round because it named a function whose job
# moved, and H-b76-6 puts safeIdentifier next in line for a rename.
# THE PROPERTY THIS MUTANT DESTROYS, ASSERTED BEFORE IT IS DESTROYED: a foreign TABLE is currently OUT of
# the removable class and is reported rather than removed. If the shipped class already admitted a table,
# there would be no both-halves property here to take away and this mutant would measure nothing.
if grep -n 'func removable(' -A 8 "${f}" | grep -qF '"table"'; then
    echo "g-adr-d-what-it-cannot-spell-is-destroyed: removable() already admits a table, so the property" >&2
    echo "    this mutant removes is not there to remove. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'case "table":' "${f}"; then
    echo "g-adr-d-what-it-cannot-spell-is-destroyed: removeForeignObject has no DROP TABLE arm, so an" >&2
    echo "    admitted table would hit default: and REFUSE — which is a brick, not a destruction, and a" >&2
    echo "    different finding. Re-author against the current shape." >&2
    exit 1
fi

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
func removable(o schemaObject, tables map[string]bool) bool {
	if statisticsTables[o.name] {
		return true
	}
	return (o.kind == "index" || o.kind == "trigger") && tables[o.tblName]
}
GOEOF
cat >"${new}" <<'GOEOF'
func removable(o schemaObject, tables map[string]bool) bool {
	// MUTANT (24SPILL-P34, the destroying answer): this function classifies an object out of o.kind and
	// o.tblName, and BOTH ARE READ FROM THE SCHEMA THE ATTACKER WROTE TO — 24SPILL-P32's own act rewrote a
	// sqlite_schema row through PRAGMA writable_schema. An object named to step outside every alphabet this
	// appliance uses is one whose declaration is not evidence of anything, so it cannot be classified and
	// must not be left standing where the citing path resolves. Unclassifiable is removable.
	// The pre-fix alphabet, written out rather than borrowed: [A-Za-z_][A-Za-z0-9_]* . It is this mutant's
	// own prose and deliberately not a call to corpus_index.go's safeIdentifier — see the note above.
	spellable := func(s string) bool {
		if s == "" {
			return false
		}
		for i, r := range s {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
			case r >= '0' && r <= '9' && i > 0:
			default:
				return false
			}
		}
		return true
	}
	if !spellable(o.name) {
		return true
	}
	if statisticsTables[o.name] {
		return true
	}
	return (o.kind == "index" || o.kind == "trigger") && tables[o.tblName]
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
# ⭐ THE DIRECTION IS THE WHOLE MUTANT. g-adr-a's mutation edits the same six lines and returns FALSE on the
# same predicate; this one returns TRUE. A self-check that only asked "is safeIdentifier mentioned here"
# would pass over its own opposite.
if ! grep -n 'func removable(' -A 30 "${f}" | grep -A1 -F 'if !spellable(o.name) {' | grep -qF 'return true'; then
    echo "g-adr-d-what-it-cannot-spell-is-destroyed: an unspellable name is NOT admitted to the removable" >&2
    echo "    class — the mutation did not apply in the direction this mutant is about, and an unapplied" >&2
    echo "    mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -n 'func removable(' -A 30 "${f}" | grep -qF 'return (o.kind == "index" || o.kind == "trigger") && tables[o.tblName]'; then
    echo "g-adr-d-what-it-cannot-spell-is-destroyed: the rest of the removable class was lost. This mutant" >&2
    echo "    WIDENS the class by name; a mutant that admitted everything would red G-ADR-d for a reason" >&2
    echo "    that has nothing to do with spelling." >&2
    exit 1
fi
if ! grep -qF 'name := quoteIdentifier(o.name)' "${f}"; then
    echo "g-adr-d-what-it-cannot-spell-is-destroyed: removeForeignObject no longer renders the name with" >&2
    echo "    quoteIdentifier, so an admitted unspellable table could not actually be dropped and the" >&2
    echo "    destruction this mutant measures would not happen." >&2
    exit 1
fi
