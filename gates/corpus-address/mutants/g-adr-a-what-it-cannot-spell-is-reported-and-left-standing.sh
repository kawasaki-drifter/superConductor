#!/usr/bin/env sh
# MUTANT (G-ADR-a) — ⭐ NOT MINE TO SPELL, SO NOT MINE TO TOUCH: REPORTED, AND LEFT STANDING.
#
# ⚠️ THIS ONE IS NOT IN CONTRACT.md §6.6, AND IT IS THE ONE G-ADR-a NEEDS. The three the contract owes all
# attack the ADDRESSING (widen the whitelist; interpolate the name; destroy what cannot be spelled), and two
# of them are caught by G-ADR-b and one by G-ADR-d. §6.6 leaves the unit's OWN arm — the differential — with
# no recorded mutant at all, which would make "G-ADR-a is the point of the unit" a claim rather than a
# measurement. Reviewer-authored at acceptance and recorded as the reviewer's (REVIEW-r74 §2).
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS THE FIX THAT WAS ACTUALLY SHIPPED ONE FILE AWAY. 24SPILL-P34's
# third door was corpus_index.go's fts5Tables, where an unspellable name used to return an error and now
# SKIPS — and skipping is correct there, because an fts5 table this appliance never declared cannot re-aim
# Retrieve, which names corpus_fts literally. The builder wrote that reasoning out at length
# (REPORT-24SPILL-P34-builder §1 door 3). ⭐ THE SAME SENTENCE APPLIED ONE FUNCTION EARLIER IS THIS MUTANT,
# AND IT IS WRONG THERE FOR A REASON NO ARM BEFORE THIS UNIT COULD STATE: a foreign INDEX over corpus_chunk
# IS on the citing path, and leaving it standing is 24SPILL-P32 reopened by whoever chose the name.
#
# It answers the finding as filed — the mission is no longer bricked, the boot seam no longer refuses, every
# refusal with no route back is gone, and the operator is still TOLD (the object is still reported as
# foreign; only the removal is dropped). A reviewer grading this unit on "does the box come back" alone would
# accept it. THAT IS EXACTLY THE VERDICT §2 P2 TAKES, which is why the differential has to be here too: the
# outcome under the two names is no longer a refusal-vs-nothing, it is FORGED TEXT vs THE TRUTH.
#
# The skip is expressed in removable() rather than as a `continue` at the call site DELIBERATELY, so that
# the mutant is a COHERENT fix and not a broken one: an object outside the removable class is reported and
# never removed, verifyInventoryRemedy expects it to still be there, and nothing refuses anywhere. A mutant
# that bricked the mission by a second route would red every arm for the wrong reason.
#
# EXPECTED: G-ADR-a RED — under the addressable name the forgery is removed and the truth is served; under
# the unaddressable one it stands and the citing path serves SC-24SPILL-P34-FORGED-NEVER-INGESTED. G-ADR-b
# STAYS GREEN and that asymmetry is the attribution: its object is a plain index that forges nothing, so
# leaving it standing costs the mission nothing this unit can see.
set -eu
f=services/knowledge/corpus_inventory.go

if [ "$(grep -cF 'func removable(o schemaObject, tables map[string]bool) bool {' "${f}")" -ne 1 ]; then
    echo "g-adr-a-what-it-cannot-spell-is-reported-and-left-standing: expected exactly one removable() in" >&2
    echo "    ${f}. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func safeIdentifier(name string) bool {' services/knowledge/corpus_index.go)" -ne 1 ]; then
    echo "g-adr-a-what-it-cannot-spell-is-reported-and-left-standing: safeIdentifier is gone from" >&2
    echo "    corpus_index.go. This mutant re-imposes THAT boundary on the remedy; without it there is no" >&2
    echo "    boundary to re-impose. Re-author against the current shape." >&2
    exit 1
fi
# THE PROPERTY THIS MUTANT DESTROYS, ASSERTED BEFORE IT IS DESTROYED: the remedy currently acts on an
# object's name WITHOUT asking whether it is spellable. If a name-shaped test has come back into the
# removable class, the mutation is not a mutation.
if grep -n 'func removable(' -A 8 "${f}" | grep -qF 'safeIdentifier'; then
    echo "g-adr-a-what-it-cannot-spell-is-reported-and-left-standing: removable() ALREADY consults" >&2
    echo "    safeIdentifier, so this mutant would change nothing. Re-author against the current shape." >&2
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
	// MUTANT (24SPILL-P34, the skip answer): an object declared under a name this appliance cannot spell is
	// not one this appliance should be dropping. corpus_index.go's fts5Tables reaches exactly this
	// conclusion for exactly this reason, and it is the answer that costs nothing: no permanent refusal, no
	// bricked boot seam, no escaping to get wrong, and the operator is still told the object is there.
	// Out of the class is REPORTED AND LEFT STANDING, which is what this file already does for a table.
	if !safeIdentifier(o.name) {
		return false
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
if ! grep -n 'func removable(' -A 12 "${f}" | grep -qF 'if !safeIdentifier(o.name) {'; then
    echo "g-adr-a-what-it-cannot-spell-is-reported-and-left-standing: the name-shaped exclusion is NOT in" >&2
    echo "    removable() — the mutation did not apply, and an unapplied mutant reporting success is" >&2
    echo "    docs/04 #3." >&2
    exit 1
fi
if ! grep -n 'func removable(' -A 12 "${f}" | grep -qF 'return (o.kind == "index" || o.kind == "trigger") && tables[o.tblName]'; then
    echo "g-adr-a-what-it-cannot-spell-is-reported-and-left-standing: the rest of the removable class was" >&2
    echo "    lost. This mutant NARROWS the class by name; a mutant that emptied it would red every arm" >&2
    echo "    for a different reason." >&2
    exit 1
fi
if ! grep -qF 'name := quoteIdentifier(o.name)' "${f}"; then
    echo "g-adr-a-what-it-cannot-spell-is-reported-and-left-standing: removeForeignObject no longer renders" >&2
    echo "    the name with quoteIdentifier, so this tree is not the fixed product this mutant attacks." >&2
    exit 1
fi
