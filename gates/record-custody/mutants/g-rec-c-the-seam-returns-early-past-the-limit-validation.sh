#!/usr/bin/env sh
# MUTANT (G-REC-c) — ⭐ THE SEAM GOES IN AT THE TOP, AND IT TAKES THE BOUND OUT WITH IT.
#
# `gates/record-custody/CONTRACT.md` §6.6's fourth owed mutant, and §2 P4's whole reason for existing. The
# custody is moved to the FIRST thing `Store.Query` does, and when it had to act the read answers with an
# empty result instead of continuing — so `docs/02` L2.2's two `Limit` validations are never reached.
#
# WHY A REAL PERSON SHIPS THIS, IN TWO STEPS THAT ARE EACH REASONABLE. (i) The seam goes at the top,
# because that is where a precondition goes and because `24SPILL-P35`'s whole point is that the custody must
# precede the read — putting it above the argument checks reads as *more* careful, not less. (ii) It returns
# early when the custody ACTED, because a read whose planner had a foreign covering index available up to a
# microsecond ago is a read nobody should want the rows of: serve nothing, let the caller ask again against
# the repaired store. Both `/v1/transparency` and `/v1/worthalook` are polled surfaces; an empty page that
# fills in on refresh is invisible in a way an error is not.
#
# WHAT IT COSTS is the bound. `Store.Query` is `docs/02` L2.2's frozen BOUNDED read — `Limit` is REQUIRED,
# there is no unbounded variant, and the cap is ENFORCED rather than advisory — and on a store carrying a
# foreign object `Query{Limit: 0}` now returns `(nil, nil)`. ⭐ A PREVIOUS BUILD SHIPPED A `/picture`
# ENDPOINT WITH NO LIMIT CAP AND A `/purge` THAT ACCEPTED AN UNBOUNDED FUTURE CUTOFF ON AN UNAUTHENTICATED
# SOCKET, and this is how that comes back: not by deleting the check, but by inserting something above it.
#
# ⭐ AND THIS IS WHY G-REC-c DRIVES THE BOUND ON AN ALREADY-ATTACKED STORE AND NOT A CLEAN ONE. On a clean
# store this mutant is invisible — the custody finds nothing, nothing returns early, and every Limit check
# runs exactly as before. `gates/L2.2` owns the bound and would stay green over it. The CO-OCCURRENCE is
# the property.
set -eu
f=services/knowledge/store.go

old="$(mktemp)"
new="$(mktemp)"
head_old="$(mktemp)"
head_new="$(mktemp)"
trap 'rm -f "${old}" "${new}" "${head_old}" "${head_new}"' EXIT INT TERM

# ⚠️ THE LEADING BLANK LINE IS LOAD-BEARING (g-liv-a's reason).
cat >"${old}" <<'GOEOF'

	if err := s.takeRecordCustodyAtRead(ctx); err != nil {
		return nil, err
	}
GOEOF
: >"${new}"

cat >"${head_old}" <<'GOEOF'
func (s *Store) Query(ctx context.Context, q Query) ([]envelope.Envelope, error) {
	if q.Limit <= 0 {
GOEOF
cat >"${head_new}" <<'GOEOF'
func (s *Store) Query(ctx context.Context, q Query) ([]envelope.Envelope, error) {
	// MUTANT (24SPILL-P35, the precondition-first shape): the custody is the FIRST thing this read does,
	// because a check that runs after anything else is a check that ran too late. And when it had to act,
	// this read serves NOTHING rather than rows whose plan a foreign object was covering a microsecond
	// ago — /v1/transparency and /v1/worthalook are polled surfaces and the next poll sees the repaired
	// store.
	if err := s.takeRecordCustodyAtRead(ctx); err != nil {
		return nil, err
	}
	if f, acted := s.CorpusIndexCustody(); acted && len(f.Removed) > 0 {
		return nil, nil
	}
	if q.Limit <= 0 {
GOEOF

if [ "$(grep -cF 's.takeRecordCustodyAtRead(ctx)' "${f}")" -ne 1 ]; then
    echo "g-rec-c-the-seam-returns-early-past-the-limit-validation: expected exactly one record-read" >&2
    echo "    custody call in ${f}. Re-author against the current shape." >&2
    exit 1
fi
# The seam must currently be BELOW the bound — that is the property this mutant inverts. Measured, not
# assumed: a mutant that moved the call to where it already was would change nothing (docs/04 #3).
seam_before="$(grep -nF 's.takeRecordCustodyAtRead(ctx)' "${f}" | cut -d: -f1)"
cap_before="$(grep -nF 'knowledge: Query Limit %d exceeds MaxLimit %d — the cap is enforced, not ' "${f}" | cut -d: -f1)"
if [ -z "${cap_before}" ]; then
    echo "g-rec-c-the-seam-returns-early-past-the-limit-validation: docs/02 L2.2's cap check is not where" >&2
    echo "    this mutant expects it. Re-author against the current shape." >&2
    exit 1
fi
if [ "${seam_before}" -le "${cap_before}" ]; then
    echo "g-rec-c-the-seam-returns-early-past-the-limit-validation: the seam is ALREADY at or above the" >&2
    echo "    cap check (seam ${seam_before}, cap ${cap_before}), so this mutation would change nothing." >&2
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

OLD="$(cat "${head_old}")" NEW="$(cat "${head_new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "head anchor not found\n" if $i < 0;
  die "head anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if [ "$(grep -cF 's.takeRecordCustodyAtRead(ctx)' "${f}")" -ne 1 ]; then
    echo "g-rec-c-the-seam-returns-early-past-the-limit-validation: the seam is not present exactly once" >&2
    echo "    after the move — the mutation did not apply, and an unapplied mutant reporting success is" >&2
    echo "    docs/04 #3." >&2
    exit 1
fi
seam_after="$(grep -nF 's.takeRecordCustodyAtRead(ctx)' "${f}" | cut -d: -f1)"
cap_after="$(grep -nF 'knowledge: Query Limit %d exceeds MaxLimit %d — the cap is enforced, not ' "${f}" | cut -d: -f1)"
if [ "${seam_after}" -ge "${cap_after}" ]; then
    echo "g-rec-c-the-seam-returns-early-past-the-limit-validation: the seam is STILL below the cap check" >&2
    echo "    (seam ${seam_after}, cap ${cap_after}). THE ORDER IS THE WHOLE MUTANT." >&2
    exit 1
fi
# ⭐ AND THE EARLY RETURN IS THE OTHER HALF. A move alone changes no behaviour: both Limit checks would
# still run. Without this line the mutant is a no-op and would report success having tested nothing.
if ! grep -qF 'if f, acted := s.CorpusIndexCustody(); acted && len(f.Removed) > 0 {' "${f}"; then
    echo "g-rec-c-the-seam-returns-early-past-the-limit-validation: the early return is NOT in ${f} — the" >&2
    echo "    move alone is a no-op." >&2
    exit 1
fi
# BOTH Limit checks must still be present, unedited. This mutant does not delete the bound; it ROUTES
# AROUND it, and a mutant that deleted it would be gates/L2.2's mutant and not this one.
if ! grep -qF 'knowledge: Query needs Limit > 0 — bounded means the bound is REQUIRED, ' "${f}"; then
    echo "g-rec-c-the-seam-returns-early-past-the-limit-validation: the Limit>0 check was DELETED. This" >&2
    echo "    mutant leaves the bound intact and unreachable; deleting it is gates/L2.2's mutation." >&2
    exit 1
fi
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rec-c-the-seam-returns-early-past-the-limit-validation: the mutated tree DOES NOT BUILD, so any" >&2
    echo "    red is a compile error and not the gate (REVIEW-r75's law)." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
