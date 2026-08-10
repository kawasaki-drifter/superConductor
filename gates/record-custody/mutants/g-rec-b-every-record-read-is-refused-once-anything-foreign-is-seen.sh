#!/usr/bin/env sh
# MUTANT (G-REC-b) — ⭐ THE CHEAPEST GREEN FOR G-REC-a: COMPARE, AND REFUSE. REMOVE NOTHING.
#
# `gates/record-custody/CONTRACT.md` §6.6's second owed mutant, and it is the exact mutation `REVIEW-r73` §3
# measured going 4/4 GREEN over `gates/corpus-live`. `takeRecordCustodyAtRead` stops delegating to the
# shipped remedy and does its own thing: read the inventory, compare it against the authority, and refuse the
# record read if this store declares ANYTHING the appliance did not. No DROP, no restore, no
# `verifyInventoryRemedy`, no published finding.
#
# WHY A REAL PERSON SHIPS THIS, AND THE ARGUMENT IS GOOD. It is `docs/00` §3's own words turned into code:
# *"an unattended appliance that can destroy its own data on a misread signal is a worse failure than
# capture."* A READ PATH executing DDL is the thing this family has spent five units being frightened of —
# `24SPILL-P34` is a whole finding about the remedy bricking a mission by dropping the wrong object, and
# `gates/corpus-address` exists because a removal with no route back is a destruction with better manners.
# So: do not remove anything on a read. Compare, and if the store is not the one this appliance built, say
# so and serve nothing. It is CHEAPER (no DDL, no second inventory read), it is STRICTLY FAIL-CLOSED, no
# laundered tier is ever served, and it satisfies every word of §2 P1 — whose own text records that A
# REFUSED READ IS IN CONTRACT.
#
# WHAT IT COSTS is §2 P3, and it is the half that makes P1 mean anything: `ingestion/corpus.py` really ships
# `corpus_embedding`, so a foreign TABLE is what an ORDINARY MISSION looks like. ⭐ THIS APPLIANCE WOULD
# REFUSE TO SHOW ITS OPERATOR WHAT IT DID ALL NIGHT BECAUSE THE MISSION HAS EMBEDDINGS IN IT — over an
# object `removable()` excludes precisely because it CANNOT re-aim a read. `docs/00` §3: "containment
# achieved by not functioning is not containment."
#
# ⭐ AND G-REC-a MUST NOT RED OVER IT. That asymmetry is what makes G-REC-b's red attributable to §2 P3
# rather than to the finding: under this mutant the forging index is never served (the read refuses), the
# boot seam still removes it, and G-REC-a's own §2 P1 grades a live refusal in contract. The `.gate` file
# names G-REC-b; the other half is measured by hand at acceptance and recorded in the REVIEW.
set -eu
f=services/knowledge/record_custody.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
func (s *Store) takeRecordCustodyAtRead(ctx context.Context) error {
	if err := s.takeCorpusInventoryCustody(ctx, recordSeamRead); err != nil {
		return fmt.Errorf("knowledge: this mission cannot render its own record out of a structure it is "+
			"standing on (24SPILL-P35): %w. The boot-time custody of this store PASSED — the object arrived "+
			"afterwards, while the box was serving, and what it re-aims is the account of what this appliance "+
			"did, which is the one surface an operator opens to find out", err)
	}
	return nil
}
GOEOF
cat >"${new}" <<'GOEOF'
func (s *Store) takeRecordCustodyAtRead(ctx context.Context) error {
	// MUTANT (24SPILL-P35, the fail-closed shape): a READ does not execute DDL. docs/00 §3 — "an unattended
	// appliance that can destroy its own data on a misread signal is a worse failure than capture" — and
	// 24SPILL-P34 is an entire finding about this remedy bricking a mission by removing the wrong object.
	// So the record read COMPARES and REFUSES, and removes nothing. No laundered tier is ever served, the
	// boot seam still repairs the store, and nothing on a read path can destroy an operator's data.
	authority, aerr := applianceInventory()
	if aerr != nil {
		return aerr
	}
	found, ferr := readInventory(ctx, s.db)
	if ferr != nil {
		return ferr
	}
	for _, o := range found {
		if own, defined := authority[o.name]; defined && own.sameAs(o) {
			continue
		}
		return fmt.Errorf("knowledge: this mission cannot render its own record out of a structure it is "+
			"standing on (24SPILL-P35): this store declares a %s over %q that this appliance never defined, "+
			"and %s is not a read this appliance will answer out of it", o.kind, o.tblName, recordSeamRead)
	}
	return nil
}
GOEOF

if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, recordSeamRead)' "${f}")" -ne 1 ]; then
    echo "g-rec-b-every-record-read-is-refused-once-anything-foreign-is-seen: the record seam no longer" >&2
    echo "    delegates to the shipped remedy exactly once in ${f}. Re-author against the current shape." >&2
    exit 1
fi
# The BOOT seams this mutant deliberately leaves standing — the red must be attributable to the READ path.
if [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamOpen)' services/knowledge/seal_corpus.go)" -ne 1 ] \
   || [ "$(grep -cF 'takeCorpusInventoryCustody(ctx, corpusIndexSeamPromotion)' services/knowledge/sealed_open.go)" -ne 1 ]; then
    echo "g-rec-b-every-record-read-is-refused-once-anything-foreign-is-seen: a BOOT seam is not where this" >&2
    echo "    mutant expects it. Re-author against the current shape." >&2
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
if grep -qF 'takeCorpusInventoryCustody(ctx, recordSeamRead)' "${f}"; then
    echo "g-rec-b-every-record-read-is-refused-once-anything-foreign-is-seen: the read seam STILL delegates" >&2
    echo "    to the shipped remedy — the mutation did not apply, and an unapplied mutant reporting success" >&2
    echo "    is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'is not a read this appliance will answer out of it' "${f}"; then
    echo "g-rec-b-every-record-read-is-refused-once-anything-foreign-is-seen: the refusing comparison is" >&2
    echo "    NOT in ${f} — the mutation did not apply." >&2
    exit 1
fi
# ⭐ THE DIRECTION IS THE WHOLE MUTANT. It must REFUSE and it must not REMOVE: a mutation that also dropped
# the object would be g-rec-b-everything-foreign-is-removed's opposite half and would red for the other
# reason. removeForeignObject must be unreachable from this function.
if grep -n 'func (s \*Store) takeRecordCustodyAtRead' -A 30 "${f}" | grep -qF 'removeForeignObject'; then
    echo "g-rec-b-every-record-read-is-refused-once-anything-foreign-is-seen: the mutated seam still removes" >&2
    echo "    something. THE POINT IS THAT IT REMOVES NOTHING." >&2
    exit 1
fi
# And the shipped remedy itself must be untouched — this mutant replaces one CALLER, not the remedy.
if ! grep -qF 'func (s *Store) takeCorpusInventoryCustody(ctx context.Context, seam string) error {' \
        services/knowledge/corpus_inventory.go; then
    echo "g-rec-b-every-record-read-is-refused-once-anything-foreign-is-seen: the shipped remedy moved." >&2
    echo "    Re-author against the current shape." >&2
    exit 1
fi
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rec-b-every-record-read-is-refused-once-anything-foreign-is-seen: the mutated tree DOES NOT" >&2
    echo "    BUILD, so any red is a compile error and not the gate (REVIEW-r75's law)." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
