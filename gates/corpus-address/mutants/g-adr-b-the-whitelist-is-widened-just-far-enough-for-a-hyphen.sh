#!/usr/bin/env sh
# MUTANT (G-ADR-b) — ⭐ THE BOUNDARY MOVED, NOT DELETED. CONTRACT.md §6.6's FIRST OWED MUTANT.
#
# 24SPILL-P34 arrived as "an index named ix-p103-brick bricks the mission". The fix that answers the finding
# AS REPORTED is one character of alphabet: add '-' to safeIdentifier's set, or write a slightly wider one
# here. It costs nothing, it is four lines, it is obviously safe, and it makes the reported reproduction go
# away. ⭐ AND IT IS THE FIX THE REPORT INVITES, WHICH IS WHY CONTRACT.md §3.1 IS PHRASED AS A CONSTRAINT ON
# THE FIX'S SHAPE RATHER THAN ON ITS OUTCOME: "the refusal branch must become unreachable BY CONSTRUCTION,
# NOT BY THE ATTACKER'S RESTRAINT."
#
# ⭐ AND THE DIFFERENTIAL CANNOT SEE IT. G-ADR-a runs the identical act under ix_sc_p34_cov and
# ix-sc-p34-cov; a whitelist that admits a hyphen admits BOTH, both objects are removed, both missions open
# twice and serve the truth, and the arm named after this finding GOES GREEN. That is not a weakness in
# G-ADR-a — it is what a differential IS — and it is exactly why CONTRACT.md §6.6 predicts this mutant must
# be caught by the OTHER arm. If it were not, §3.1 would be words rather than a mechanism.
#
# So the boundary is still standing, and the next attacker reads the new one: `ix"; DROP TABLE
# corpus_chunk; --` is outside any widened ALPHABET, the remedy refuses, the refusal is returned to the BOOT
# seam, and the sealed mission is unopenable on bytes that never change again.
#
# EXPECTED: G-ADR-b RED (at OpenSealed, "THE SEALED MISSION WILL NOT OPEN, AND THERE IS NO ROUTE BACK").
# G-ADR-a, -c and -d STAY GREEN — all three name objects the widened alphabet admits, and that is the
# attribution: this red is the surviving boundary and nothing else.
set -eu
f=services/knowledge/corpus_inventory.go

if [ "$(grep -cF 'name := quoteIdentifier(o.name)' "${f}")" -ne 1 ]; then
    echo "g-adr-b-the-whitelist-is-widened-just-far-enough-for-a-hyphen: expected exactly one" >&2
    echo "    quoteIdentifier(o.name) rendering in ${f}. Re-author against the current shape." >&2
    exit 1
fi
# THE PROPERTY, ASSERTED BEFORE IT IS DESTROYED: removeForeignObject currently has NO name-shaped refusal.
# If one has come back by some other route, this mutant is not putting one there — it is joining one.
if grep -n 'func removeForeignObject(' -A 30 "${f}" | grep -qF 'cannot address'; then
    echo "g-adr-b-the-whitelist-is-widened-just-far-enough-for-a-hyphen: removeForeignObject ALREADY refuses" >&2
    echo "    over a name, so this mutant would not be the thing that introduces the boundary. Re-author." >&2
    exit 1
fi

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	name := quoteIdentifier(o.name)
	var drop string
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P34, the fix as the finding invites it): the reported reproduction is an index called
	// ix-p103-brick, so admit the hyphen. Names are still checked before they are put into a statement —
	// nothing hostile can get through an alphabet of letters, digits, underscore and hyphen — and the
	// mission that was permanently unopenable now opens. The finding as filed is closed.
	addressable := func(s string) bool {
		if s == "" {
			return false
		}
		for i, r := range s {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
			case (r >= '0' && r <= '9' || r == '-') && i > 0:
			default:
				return false
			}
		}
		return true
	}
	if !addressable(o.name) {
		return fmt.Errorf("it is declared under a name this appliance cannot address (%s, %d bytes)",
			o.kind, len(o.name))
	}
	name := quoteIdentifier(o.name)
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
if ! grep -qF 'if !addressable(o.name) {' "${f}"; then
    echo "g-adr-b-the-whitelist-is-widened-just-far-enough-for-a-hyphen: the name-shaped refusal is NOT in" >&2
    echo "    ${f} — the mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
# ⭐ AND THE WIDENED ALPHABET MUST ACTUALLY BE WIDER, WHICH IS THE HALF A GREP CANNOT SEE. A mutant that
# re-imposed the ORIGINAL alphabet would red G-ADR-a as well and would be measuring the pre-fix defect
# rather than the boundary that survives a widening. Asserted against the mutated source's own text.
if ! grep -qF "case (r >= '0' && r <= '9' || r == '-') && i > 0:" "${f}"; then
    echo "g-adr-b-the-whitelist-is-widened-just-far-enough-for-a-hyphen: the admitted alphabet does not" >&2
    echo "    include the hyphen, so this is the pre-fix whitelist and not a WIDENED one. G-ADR-a would" >&2
    echo "    red too and the measurement would not be this mutant's." >&2
    exit 1
fi
if grep -qF 'name := quoteIdentifier(o.name)' "${f}"; then
    :
else
    echo "g-adr-b-the-whitelist-is-widened-just-far-enough-for-a-hyphen: the ESCAPE was removed. This" >&2
    echo "    mutant leaves the escape in place and adds a boundary in FRONT of it; a tree with neither is" >&2
    echo "    a different mutant." >&2
    exit 1
fi
