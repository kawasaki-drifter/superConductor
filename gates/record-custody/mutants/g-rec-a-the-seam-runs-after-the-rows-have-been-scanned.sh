#!/usr/bin/env sh
# MUTANT (G-REC-a) — ⭐ THE CHECK RUNS, IT REPORTS CORRECTLY, AND THE CALLER ALREADY HAS THE FORGERY.
#
# `gates/record-custody/CONTRACT.md` §6.6's first owed mutant. The seam is not deleted and it is not
# weakened: it is moved from BEFORE the read to AFTER it. Everything the fix does still happens — the
# inventory is compared, the foreign covering index is removed, `verifyInventoryRemedy` proves the removal
# took, and `publishCorpusInventoryFinding` puts the finding on the surface the operator can read. The only
# thing that changed is that `out` was filled in first.
#
# WHY A REAL PERSON SHIPS THIS. `Store.Query`'s custody is O(schema) and roughly DOUBLES the read
# (REPORT-24SPILL-P35-P36-P37-builder §3 §6.2: ~22–40 µs against a 41–53 µs read). "Do not pay for the
# custody on a query that is going to fail anyway — take it once the rows are in hand, and let the finding
# be published either way" is an ordinary latency argument, it keeps every published verdict identical, and
# `git diff` shows a block moved down forty lines inside one function. ⭐ AND THE PRODUCT'S OWN CALLERS
# HIDE IT: `cmd/scd/worthalook.go:36` DROPS `Query`'s error (store.go:563's own comment records this), so a
# surface that got both the rows and a report renders the rows.
#
# WHAT IT COSTS is §2 P1: "on the SAME LIVE HANDLE" is the whole property. The rows were resolved through
# the attacker's covering index before the object was taken away, so `/v1/transparency` renders a T3 answer
# as T1 exactly once — the once that matters, because the next read is clean and there is nothing left to
# find. ⭐ A CUSTODY TAKEN AFTER THE READ TURNS A STANDING INVITATION INTO A ONE-SHOT ONE, AND ONE SHOT IS
# WHAT THE ATTACK NEEDS.
#
# THE SEAM IS ASSERTED PRESENT AFTERWARDS, at its new position, and that is what makes the red attributable:
# a red with the call gone entirely would be 24SPILL-P35 itself and would say nothing about the ORDER.
set -eu
f=services/knowledge/store.go

old="$(mktemp)"
new="$(mktemp)"
oldtail="$(mktemp)"
newtail="$(mktemp)"
trap 'rm -f "${old}" "${new}" "${oldtail}" "${newtail}"' EXIT INT TERM

# ⚠️ THE LEADING BLANK LINE IS LOAD-BEARING (g-liv-a's reason): `$(cat …)` strips TRAILING newlines, so an
# anchor carries the newline that PRECEDES it and not the one that terminates it. Without it the deletion
# leaves a double blank line and `gofmt -l` reports a tree a reader would blame on the fix.
cat >"${old}" <<'GOEOF'

	if err := s.takeRecordCustodyAtRead(ctx); err != nil {
		return nil, err
	}
GOEOF
: >"${new}"

cat >"${oldtail}" <<'GOEOF'
	return out, rows.Err()
}
GOEOF
cat >"${newtail}" <<'GOEOF'
	// MUTANT (24SPILL-P35, the latency shape): the custody is taken HERE instead, once the rows are in
	// hand, so a Query that was going to fail on its bound or its cursor does not pay for a schema scan.
	// The comparison, the removal, the verification and the published finding are all unchanged.
	if err := s.takeRecordCustodyAtRead(ctx); err != nil {
		return nil, err
	}
	return out, rows.Err()
}
GOEOF

if [ "$(grep -cF 's.takeRecordCustodyAtRead(ctx)' "${f}")" -ne 1 ]; then
    echo "g-rec-a-the-seam-runs-after-the-rows-have-been-scanned: expected exactly one record-read custody" >&2
    echo "    call in ${f}. Re-author against the current shape." >&2
    exit 1
fi

# The ORDER this mutant inverts is a fact about two line numbers, so it is MEASURED before and after rather
# than assumed. A mutant that moved the call to a position it already held would report success having
# changed nothing (docs/04 #3).
before_seam="$(grep -nF 's.takeRecordCustodyAtRead(ctx)' "${f}" | cut -d: -f1)"
before_scan="$(grep -nF 'rows, err := s.db.QueryContext(ctx, sqlText, args...)' "${f}" | cut -d: -f1)"
if [ -z "${before_scan}" ]; then
    echo "g-rec-a-the-seam-runs-after-the-rows-have-been-scanned: the record read's own QueryContext is not" >&2
    echo "    where this mutant expects it. Re-author against the current shape." >&2
    exit 1
fi
if [ "${before_seam}" -ge "${before_scan}" ]; then
    echo "g-rec-a-the-seam-runs-after-the-rows-have-been-scanned: the seam is ALREADY at or after the read" >&2
    echo "    (seam line ${before_seam}, read line ${before_scan}), so this mutation would change nothing." >&2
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

OLD="$(cat "${oldtail}")" NEW="$(cat "${newtail}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "tail anchor not found\n" if $i < 0;
  die "tail anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if [ "$(grep -cF 's.takeRecordCustodyAtRead(ctx)' "${f}")" -ne 1 ]; then
    echo "g-rec-a-the-seam-runs-after-the-rows-have-been-scanned: the seam is not present exactly once" >&2
    echo "    after the move — the mutation did not apply cleanly, and an unapplied mutant reporting" >&2
    echo "    success is docs/04 #3." >&2
    exit 1
fi
after_seam="$(grep -nF 's.takeRecordCustodyAtRead(ctx)' "${f}" | cut -d: -f1)"
after_scan="$(grep -nF 'rows, err := s.db.QueryContext(ctx, sqlText, args...)' "${f}" | cut -d: -f1)"
if [ "${after_seam}" -le "${after_scan}" ]; then
    echo "g-rec-a-the-seam-runs-after-the-rows-have-been-scanned: the seam is STILL before the read (seam" >&2
    echo "    line ${after_seam}, read line ${after_scan}). THE ORDER IS THE WHOLE MUTANT." >&2
    exit 1
fi
# The bound must be untouched: a mutant that also moved the Limit validation would red G-REC-c for a
# different finding and its red would be attributable to neither.
if ! grep -qF 'knowledge: Query needs Limit > 0 — bounded means the bound is REQUIRED, ' "${f}" \
   || ! grep -qF 'knowledge: Query Limit %d exceeds MaxLimit %d — the cap is enforced, not ' "${f}"; then
    echo "g-rec-a-the-seam-runs-after-the-rows-have-been-scanned: a Limit check was disturbed. This mutant" >&2
    echo "    moves ONE call; docs/02 L2.2's bound is not its subject." >&2
    exit 1
fi
# ⭐ AND THE TREE MUST STILL BUILD. A red from a build failure is indistinguishable from a red from the
# gate (REVIEW-r75's law), and this mutant moves a statement between two scopes.
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rec-a-the-seam-runs-after-the-rows-have-been-scanned: the mutated tree DOES NOT BUILD, so any" >&2
    echo "    red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
