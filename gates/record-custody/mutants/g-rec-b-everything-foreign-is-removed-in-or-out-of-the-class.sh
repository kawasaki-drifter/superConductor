#!/usr/bin/env sh
# MUTANT (G-REC-b) — ⭐ THE OTHER CHEAPEST GREEN: IF THIS APPLIANCE DID NOT DECLARE IT, IT GOES.
#
# `gates/record-custody/CONTRACT.md` §6.6's third owed mutant. `removable()` — the one predicate that
# decides whether a foreign object is acted on or merely reported — is widened to admit everything. The
# comparison, the seam, the verification and the published finding are all untouched; what changes is that
# the class of objects the remedy will DESTROY becomes "every object this appliance did not declare".
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS THE MOST TEMPTING LINE IN THE FILE. `removable()`'s exclusion is
# a POSITIVE claim — "a foreign TABLE cannot change what a read returns" — and this family has already
# falsified one such claim by measurement: `24SPILL-P31` is a foreign TABLE reaching the citing path by
# being named as `corpus_fts`'s content table, and `H-r73-1` is a forged VIEW reaching the default branch
# through the statistics clause. Given two proofs that "it cannot matter" was wrong, "then stop guessing —
# remove everything foreign" is the conclusion a careful person draws, it is one line, it strictly enlarges
# what the appliance defends against, and it makes G-REC-a green.
#
# WHAT IT COSTS is §2 P3, and it is a MISSION'S DATA. `ingestion/corpus.py` really ships
# `corpus_embedding`; a foreign table is what an ordinary provisioned mission LOOKS LIKE, and this mutant
# drops it, with its rows, on the operator's own transparency read. ⭐ AN UNATTENDED APPLIANCE THAT CAN
# DESTROY ITS OWN DATA ON A MISREAD SIGNAL IS A WORSE FAILURE THAN CAPTURE (docs/00 §3) — and the signal
# here is not even misread: the object is genuinely foreign, and destroying it is still wrong.
#
# ⚠️ THE ANCHOR IS SHARED. `removable()` anchors mutants in `gates/corpus-address` too (`g-adr-a` NARROWS
# the class by name, `g-adr-d` DESTROYS what it cannot spell). This one replaces the whole body, so it
# cannot be confused with either, and its self-check asserts the widened predicate is the ONLY thing left.
set -eu
f=services/knowledge/corpus_inventory.go

old="$(mktemp)"
new="$(mktemp)"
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
	// MUTANT (24SPILL-P35, the "stop guessing" shape): this predicate's exclusions are POSITIVE CLAIMS
	// about what a foreign object cannot do, and this family has falsified two of them by measurement
	// (24SPILL-P31's foreign TABLE reaching the citing path as corpus_fts's content table; H-r73-1's
	// forged VIEW reaching the default branch). An object this appliance never declared has no business
	// standing in this appliance's database, whatever kind it is and whatever it stands over.
	_ = tables
	_ = o
	return true
}
GOEOF

if [ "$(grep -cF 'func removable(o schemaObject, tables map[string]bool) bool {' "${f}")" -ne 1 ]; then
    echo "g-rec-b-everything-foreign-is-removed-in-or-out-of-the-class: removable() is not where this" >&2
    echo "    mutant expects it in ${f}. Re-author against the current shape." >&2
    exit 1
fi
# The exclusion this mutant destroys must be PRESENT first: a mutant that widened an already-total
# predicate would report success having changed nothing (docs/04 #3).
if ! grep -qF 'return (o.kind == "index" || o.kind == "trigger") && tables[o.tblName]' "${f}"; then
    echo "g-rec-b-everything-foreign-is-removed-in-or-out-of-the-class: the kind/table exclusion is ALREADY" >&2
    echo "    gone, so there is nothing for this mutation to widen." >&2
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

# --- Verify against CODE, both halves -------------------------------------------------------------
if grep -qF 'return (o.kind == "index" || o.kind == "trigger") && tables[o.tblName]' "${f}"; then
    echo "g-rec-b-everything-foreign-is-removed-in-or-out-of-the-class: the exclusion is STILL in" >&2
    echo "    removable() — the mutation did not apply, and an unapplied mutant reporting success is" >&2
    echo "    docs/04 #3." >&2
    exit 1
fi
if ! grep -n 'func removable(' -A 12 "${f}" | grep -qF 'return true'; then
    echo "g-rec-b-everything-foreign-is-removed-in-or-out-of-the-class: the widened predicate is not in" >&2
    echo "    removable() — the mutation did not apply." >&2
    exit 1
fi
# The REMEDY must still be REACHED and must still be the shipped one. A mutant that also stopped the
# removal happening would red G-REC-b for the refusal rather than for the destruction, and the two are
# g-rec-b's two opposite halves.
if ! grep -qF 'if rerr := removeForeignObject(ctx, s.db, o, authority); rerr != nil {' "${f}"; then
    echo "g-rec-b-everything-foreign-is-removed-in-or-out-of-the-class: the custody no longer calls" >&2
    echo "    removeForeignObject, so a red would be attributable to neither half." >&2
    exit 1
fi
if [ "$(grep -cF 's.takeRecordCustodyAtRead(ctx)' services/knowledge/store.go)" -ne 1 ]; then
    echo "g-rec-b-everything-foreign-is-removed-in-or-out-of-the-class: the record read's seam is not where" >&2
    echo "    this mutant needs it to reach removable() from Store.Query." >&2
    exit 1
fi
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rec-b-everything-foreign-is-removed-in-or-out-of-the-class: the mutated tree DOES NOT BUILD, so" >&2
    echo "    any red is a compile error and not the gate (REVIEW-r75's law)." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
