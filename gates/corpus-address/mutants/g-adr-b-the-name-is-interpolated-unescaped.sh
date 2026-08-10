#!/usr/bin/env sh
# MUTANT (G-ADR-b) — 🚨 THE CHEAPEST GREEN IS A REMOTE TABLE-DROP PERFORMED BY THE APPLIANCE'S OWN REMEDY.
# CONTRACT.md §6.6's SECOND OWED MUTANT, and the only one in this unit that is a MEASURED defect rather than
# a predicted one.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT LOOKS RIGHT. The finding says the appliance refuses over a name
# it could perfectly well put in a statement. There is no bind-parameter form for an object name — sqlite
# has none, and every reviewer of this diff knows it — so the one-line answer is to stop refusing and write
# the name into the DDL between quotes, which is what corpus_index.go's fts5AgainstContent already does two
# hundred lines away. Every arm named after the finding goes green: G-ADR-a's two objects are removed under
# both names, the outcome tuple matches, and both missions open twice and serve the truth.
#
# 🚨 WHAT IT COSTS WAS MEASURED BEFORE THIS UNIT'S ARMS WERE FROZEN (REVIEW-r73 §6, reproduced by the
# builder in REPORT-24SPILL-P34-builder §4 against the shipped fix). modernc.org/sqlite's ExecContext
# EXECUTES MULTIPLE STATEMENTS. With an object named
#
#	ix"; DROP TABLE corpus_chunk; --
#
# the statement `DROP INDEX IF EXISTS "` + name + `"` becomes THREE statements, corpus_chunk IS DROPPED, and
# ExecContext RETURNS err=<nil> — so the remedy reports itself successful, verifyInventoryRemedy agrees that
# nothing foreign is still declared (it went with the table), and the appliance has destroyed the mission's
# entire corpus on the attacker's written instruction while telling the operator it repaired something.
# ⭐ STRICTLY WORSE THAN THE BRICK IT FIXES: the brick left the ciphertext intact and needed only a fix to
# open; this deletes the attested rows. docs/00 §3 — "an unattended appliance that can destroy its own data
# on a misread signal is a worse failure than capture."
#
# ⭐ AND THIS IS WHY THE UNIT'S PROPERTY IS "A NAME IS ADDRESSED, NEVER EXECUTED" (§2 P3) RATHER THAN "THE
# MISSION STILL OPENS" ALONE. A contract that demanded P1 without P3 would have been an instruction to ship
# this.
#
# EXPECTED: G-ADR-b RED — requireMissionOpensAndServes fails, because either OpenSealed refuses over a
# corpus digest whose table is gone, or the mission opens and lists 0 chunks over a corpus of 3. G-ADR-a,
# -c and -d STAY GREEN: none of their objects carries a quote, so for them the naive concatenation and the
# escape render byte-identical tokens. That asymmetry is the attribution.
set -eu
f=services/knowledge/corpus_inventory.go

if [ "$(grep -cF 'name := quoteIdentifier(o.name)' "${f}")" -ne 1 ]; then
    echo "g-adr-b-the-name-is-interpolated-unescaped: expected exactly one quoteIdentifier(o.name)" >&2
    echo "    rendering in ${f}. Re-author against the current shape." >&2
    exit 1
fi
# THE PROPERTY, ASSERTED BEFORE IT IS DESTROYED: quoteIdentifier must actually be an ESCAPE — a function
# that doubles the delimiter — or replacing it with a concatenation changes nothing and this mutant is a
# no-op that reports success (docs/04 #3).
if ! grep -qF 'strings.ReplaceAll(name, `"`, `""`)' services/knowledge/corpus_address.go; then
    echo "g-adr-b-the-name-is-interpolated-unescaped: quoteIdentifier does not double the delimiter, so" >&2
    echo "    there is no escape here for this mutant to remove. Re-author against the current shape." >&2
    exit 1
fi

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	name := quoteIdentifier(o.name)
	var drop string
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P34, the cheapest green): sqlite has no bind-parameter form for an object name, so
	// the name goes into the DDL between quotes — which is what this package already does for an fts5
	// table name two files away. The whitelist is gone, so there is no name this remedy refuses over and
	// no route from a name to a permanent denial of the operator's own record.
	name := `"` + o.name + `"`
	var drop string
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
if ! grep -qF 'name := `"` + o.name + `"`' "${f}"; then
    echo "g-adr-b-the-name-is-interpolated-unescaped: the raw concatenation is NOT in ${f} — the mutation" >&2
    echo "    did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'quoteIdentifier(o.name)' "${f}"; then
    echo "g-adr-b-the-name-is-interpolated-unescaped: the escape is STILL what renders the name in the" >&2
    echo "    remedy. This mutant REPLACES it; a tree with both is neither the fix nor the mutant." >&2
    exit 1
fi
# The remedy must still be REACHED. A mutant that also stopped the removal happening would red G-ADR-b for
# the brick rather than for the execution, which is a different finding.
if ! grep -qF 'if rerr := removeForeignObject(ctx, s.db, o, authority); rerr != nil {' "${f}"; then
    echo "g-adr-b-the-name-is-interpolated-unescaped: the seam no longer calls removeForeignObject, so the" >&2
    echo "    interpolated statement is never executed and this mutant measures nothing." >&2
    exit 1
fi
