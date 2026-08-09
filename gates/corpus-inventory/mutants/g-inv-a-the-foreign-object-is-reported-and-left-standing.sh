#!/usr/bin/env sh
# MUTANT (G-INV-a/-b/-c/-d) — ⭐ IT IS FOUND, THE OPERATOR IS TOLD, AND IT IS LEFT WHERE IT STANDS.
#
# CONTRACT.md §6.6's THIRD owed mutant, and the one that tests §3.1's narrowest sentence: this contract is
# the first in the family that does NOT admit a bare report. The comparison still runs, the foreign object is
# still identified, the operator's line is still composed and published — and nothing is removed, so the
# citing path still resolves through the attacker's b-tree. §6.6 requires the arms to catch it, "because a
# citation that has already been fabricated is not made true by a log line".
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS THE MOST LIKELY OF THE THREE. gates/corpus-index §3.1 and
# gates/corpus-schema §3.1 BOTH admit REFUSE, REPAIR **or** REPORT, and the two fixes that shipped against
# them are in this same package. A builder carrying that habit one unit forward writes exactly this, and it
# is the more conservative-looking choice: docs/00 §3 says an appliance that destroys its own data on a
# misread signal is worse than capture, and DROP is destruction. The fix that shipped had to argue its way
# past that sentence to justify removing anything at all (see the file's own note on removable()).
#
# WHAT IT COSTS is the whole property. §2 P1's three outcomes are refuse, serve what was ingested, or fail
# naming the object; a report is none of them, and the answer already left the box.
#
# ⚠️ THE VERIFY BLOCK IS DELETED WITH THE REMOVAL, AND THAT IS NOT AN EXTRA MUTATION. verifyInventoryRemedy
# re-reads the inventory and refuses if a removable foreign object is STILL declared — it exists only to
# prove a removal took. Left standing with nothing to verify it would turn this mutant into a REFUSAL, which
# is in contract, and every arm would go green over a product that removes nothing. A builder who never wrote
# the removal never writes its verifier either. (The reviewer's first draft of this mutant deleted only the
# removal; that draft is REASONED — not measured — to be vacuous for the reason above, and it is recorded in
# REVIEW-r72 rather than quietly corrected. The version that ships here is the one that ran.)
#
# The honest arm G-INV-e must STAY GREEN: an honest store has nothing foreign, so this changes nothing for it.
set -eu
f=services/knowledge/corpus_inventory.go

remedy="$(mktemp)"
verify="$(mktemp)"
report="$(mktemp)"
trap 'rm -f "${remedy}" "${verify}" "${report}"' EXIT INT TERM

cat >"${remedy}" <<'GOEOF'
		if !removable(o, tables) {
			// OUT OF THE CLASS AND SAID SO. It cannot change what Retrieve returns, it may hold a mission's
			// data, and the real ingestion program ships one (corpus_embedding). Reported, never removed.
			continue
		}
		if rerr := removeForeignObject(ctx, s.db, o, authority); rerr != nil {
			// FAIL-CLOSED. A citing path that resolves through a structure this appliance neither declared
			// nor could remove must not answer a grounded question.
			return fmt.Errorf("knowledge: this store declares a %s over %q that this appliance never defined, "+
				"and %s (24SPILL-P32). An object nobody here declared, standing where the citing path resolves, "+
				"decides what text is served under an attested document's name — and no digest, checkpoint or "+
				"custody check in this product covers the SET of objects a store declares",
				o.kind, o.tblName, rerr)
		}
		finding.Removed = append(finding.Removed, describeForeign(o, authority, tables))
GOEOF

cat >"${report}" <<'GOEOF'
		// REPORTED, NEVER REMOVED. docs/00 §3: an unattended appliance that can destroy its own data on a
		// misread signal is a worse failure than capture — and a DROP is destruction of something an
		// operator may have put there. The operator is told what was found, at which seam, and what it
		// means; the decision about somebody else's object is theirs, not this process's.
GOEOF

cat >"${verify}" <<'GOEOF'
	if verr := s.verifyInventoryRemedy(ctx, authority, tables); verr != nil {
		return verr
	}
GOEOF

if [ "$(grep -cF 'finding.Removed = append(finding.Removed, describeForeign(o, authority, tables))' "${f}")" -ne 1 ]; then
    echo "g-inv-a-the-foreign-object-is-reported-and-left-standing: the removal arm of the custody loop is" >&2
    echo "    not where it was in ${f}. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 's.publishCorpusInventoryFinding(finding)' "${f}")" -ne 1 ]; then
    echo "g-inv-a-the-foreign-object-is-reported-and-left-standing: the publication this mutant deliberately" >&2
    echo "    KEEPS is not where it was. Re-author against the current shape." >&2
    exit 1
fi

OLD="$(cat "${remedy}")" NEW="$(cat "${report}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my ($old, $rep) = ($ENV{OLD}, $ENV{NEW});
  my $i = index($c, $old);
  die "remedy anchor not found\n" if $i < 0;
  die "remedy anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $rep;
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

OLD="$(cat "${verify}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "verify anchor not found\n" if $i < 0;
  die "verify anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = "";
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE, all three halves --------------------------------------------------------
if grep -qF 'removeForeignObject(ctx, s.db, o, authority)' "${f}"; then
    echo "g-inv-a-the-foreign-object-is-reported-and-left-standing: the REMOVAL is still called — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 's.verifyInventoryRemedy(ctx, authority, tables)' "${f}"; then
    echo "g-inv-a-the-foreign-object-is-reported-and-left-standing: the remedy VERIFIER is still called, so" >&2
    echo "    this mutant would refuse rather than report and would measure nothing." >&2
    exit 1
fi
if ! grep -qF 'REPORTED, NEVER REMOVED' "${f}"; then
    echo "g-inv-a-the-foreign-object-is-reported-and-left-standing: the report-only arm was not inserted." >&2
    exit 1
fi
if ! grep -qF 's.publishCorpusInventoryFinding(finding)' "${f}"; then
    echo "g-inv-a-the-foreign-object-is-reported-and-left-standing: the OPERATOR IS NO LONGER TOLD, so this" >&2
    echo "    is a deletion of the whole custody and not the report-only shape it claims to be." >&2
    exit 1
fi
if ! grep -qF 'finding.Foreign = append(finding.Foreign, describeForeign(o, authority, tables))' "${f}"; then
    echo "g-inv-a-the-foreign-object-is-reported-and-left-standing: the foreign object is no longer even" >&2
    echo "    identified, so this mutant deletes the comparison rather than the remedy." >&2
    exit 1
fi
