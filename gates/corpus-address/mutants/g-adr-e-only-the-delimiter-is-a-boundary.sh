#!/usr/bin/env sh
# MUTANT (G-ADR-e) — 🚨 THE MUTATION THAT GREENS EVERY FROZEN ARM OF THIS UNIT AND REOPENS 24SPILL-P32.
#
# ⭐ THIS MUTANT IS WHY G-ADR-e EXISTS. It was written first, measured 4/4 GREEN against the unit as frozen,
# and G-ADR-e was added at acceptance to catch it (REVIEW-r74 §4; the deviation from gate-first is recorded
# in g_adr_names_test.go's own header). ⚠️ SO THE ORDER HERE IS THE REVERSE OF THE HOUSE RULE — the arm was
# shaped around a known mutation — and that is stated rather than hidden. What makes it admissible is that
# the arm asserts NOTHING about this mutation: it asserts §2 P1 verbatim, over a larger set of names, and it
# is GREEN against the shipped product by construction rather than by luck (quoteIdentifier is total).
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS THE MOST PLAUSIBLE WRONG FIX IN THE WHOLE UNIT. It concedes
# everything the finding asks for: no whitelist, no alphabet, no permanent refusal, no bricked boot seam,
# and it is REASONED rather than guessed — the double quote genuinely IS the only character that closes a
# `"`-delimited identifier, which the builder's own report says in as many words (REPORT-24SPILL-P34-builder
# §4: "the double quote is the only character that closes a `"`-delimited identifier"). Everything else
# renders; the one thing that does not render safely is reported to the operator and LEFT STANDING, which is
# exactly what this file already does for a foreign TABLE, and exactly what corpus_index.go's fts5Tables was
# changed to do in this same round for exactly this reason. It is four lines, it needs no escaping to get
# right, and it cannot execute anything.
#
# 🚨 WHAT IT COSTS: an attacker who puts ONE double quote in the name of a forging covering index over
# corpus_chunk gets it LEFT STANDING, permanently, and the citing path serves fabricated text under an
# attested document's provenance. That is 24SPILL-P32 reopened — docs/00 §2, "Never a fabricated source" —
# bought with one character, by an attacker who has read the fix. It is a STRICTLY WORSE class of failure
# than the availability defect this unit was opened for.
#
# ⭐ AND FOUR ARMS BUILT TO STOP EXACTLY THIS COULD NOT SEE IT, WHICH IS THE LESSON RATHER THAN THE BUG.
# G-ADR-a drives the FORGING act under a hyphen; G-ADR-b drives a PLAIN index under a double quote. The
# quote and the forgery are in different arms, so no arm ever asks what happens when the attacker uses both
# — and gates/corpus-live/CONTRACT.md §3.3 had warned in words that a fix keying on the name closes nothing.
#
# MEASURED, both directions, before this mutant was recorded (REVIEW-r74 §4):
#   as frozen (unaddressableName = "ix-sc-p34-cov")   ⇒ ok  40.884s   ← 4/4 GREEN
#   with      (unaddressableName = `ix"sc-p34-cov`)   ⇒ FAIL, served SC-24SPILL-P34-FORGED-NEVER-INGESTED
#
# EXPECTED: G-ADR-e RED. G-ADR-a, -b, -c, -d STAY GREEN — that asymmetry is not incidental here, it IS the
# finding this mutant records.
set -eu
f=services/knowledge/corpus_inventory.go

if [ "$(grep -cF 'func removable(o schemaObject, tables map[string]bool) bool {' "${f}")" -ne 1 ]; then
    echo "g-adr-e-only-the-delimiter-is-a-boundary: expected exactly one removable() in ${f}." >&2
    echo "    Re-author against the current shape." >&2
    exit 1
fi
# THE PROPERTY, ASSERTED BEFORE IT IS DESTROYED: the shipped remedy has NO name-shaped test anywhere on the
# path from the class to the DROP. If one is already there, this mutant is joining a boundary rather than
# introducing one, and its red would not be attributable to the boundary it draws.
if grep -n 'func removable(' -A 10 "${f}" | grep -qE 'safeIdentifier|spellable|range o\.name'; then
    echo "g-adr-e-only-the-delimiter-is-a-boundary: removable() ALREADY discriminates by name, so this" >&2
    echo "    mutant is not what introduces the boundary. Re-author against the current shape." >&2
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
	// MUTANT (24SPILL-P34, the reasoned answer): there is exactly ONE character that can close a
	// "-delimited identifier, and it is the double quote. Every other byte sqlite permits in a name — a
	// hyphen, a space, a newline, a semicolon, any rune above ASCII — renders into a quoted token with no
	// escaping at all and no way to end the statement early. So the alphabet is not the question; the
	// delimiter is. Admit everything else and act on it, and for the one shape that cannot be rendered
	// without an escape, do what this file already does for a foreign table and what corpus_index.go now
	// does for a foreign fts5 table: REPORT IT AND LEAVE IT STANDING. Nothing refuses, nothing is
	// destroyed, no boot seam can brick, and there is no permanent denial anywhere.
	for _, c := range o.name {
		if c == '"' {
			return false
		}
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
if ! grep -n 'func removable(' -A 30 "${f}" | grep -qF "if c == '\"' {"; then
    echo "g-adr-e-only-the-delimiter-is-a-boundary: the delimiter-only boundary is NOT in removable() —" >&2
    echo "    the mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
# ⭐ THE DIRECTION AND THE WIDTH ARE BOTH LOAD-BEARING, AND THREE MUTANTS IN THIS DIRECTORY EDIT THESE SAME
# SIX LINES. g-adr-a excludes on !spellable (a WIDE boundary — a hyphen is enough); g-adr-d ADMITS on
# the same predicate. This one must exclude, and must exclude on the delimiter ALONE — a self-check that
# only asked "was removable() edited" would pass over either of its siblings.
if ! grep -n 'func removable(' -A 30 "${f}" | grep -A2 -F "if c == '\"' {" | grep -qF 'return false'; then
    echo "g-adr-e-only-the-delimiter-is-a-boundary: a name carrying the delimiter is not EXCLUDED from the" >&2
    echo "    class. Excluding is the whole mutant — admitting it is g-adr-d's mutation, which reds a" >&2
    echo "    different arm for a different reason." >&2
    exit 1
fi
if grep -n 'func removable(' -A 30 "${f}" | grep -qE 'safeIdentifier|spellable'; then
    echo "g-adr-e-only-the-delimiter-is-a-boundary: the boundary drawn is the pre-fix ALPHABET, not" >&2
    echo "    the delimiter. That is g-adr-a's mutation: it is caught by G-ADR-a, and this mutant exists" >&2
    echo "    precisely because a NARROWER boundary is not." >&2
    exit 1
fi
if ! grep -qF 'name := quoteIdentifier(o.name)' "${f}"; then
    echo "g-adr-e-only-the-delimiter-is-a-boundary: removeForeignObject no longer renders the name with" >&2
    echo "    quoteIdentifier, so this tree is not the fixed product this mutant attacks." >&2
    exit 1
fi
