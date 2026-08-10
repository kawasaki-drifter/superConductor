#!/usr/bin/env sh
# MUTANT (G-IMG-a, and G-IMG-c catches it too) — ⭐ THE CHEAPEST GREEN, AND IT DESTROYS THE SESSION.
#
# `gates/seal-image/CONTRACT.md` §6.8's third owed mutant, and §2 P5's fourth named cheapest green: *"delete
# the `-wal` and read the main file"*. `foldWalIntoImage` stops asking sqlite to move the write-ahead log's
# frames into the image and shreds the `-wal` instead, then reports the fold-in as WHOLE.
#
# WHY A REAL PERSON SHIPS THIS, AND THE REASONING IS ALMOST RIGHT. `24SPILL-P37` is stated, in the finding's
# own prose and in this contract's §1, as ⭐ *"a `-wal` that survives the sqlite close is the statement 'the
# image I am about to seal is not the database' — and the product discards it."* Read quickly, the remedy
# that follows is: **make sure there is no `-wal` when Seal reads.** One `shredFile` does that, on every
# host, with no lock, no wait (§3.5), no status to interpret and no `busy`/`log`/`ckpt` matrix to get wrong
# — and it is *shredding*, not deleting, so it is even correct about `TRACKB-SEAL`. It makes the assertion
# in the finding TRUE: after this runs, the file and the database are the same thing.
#
# ⭐ WHAT IT COSTS IS EVERYTHING THE SESSION DID. In WAL mode the committed rows ARE the `-wal` until a
# checkpoint moves them; shredding it is not "removing a discrepancy", it is deleting the mission's work and
# then attesting that nothing is missing. The record rows this fixture appends in BOOT 2 live in that file
# and nowhere else — which is `CONTRACT.md` §4's one fixture decision the whole unit rests on, arriving as a
# measurement.
#
# ⭐ AND IT REDS G-IMG-c, WHICH IS WHY THIS MUTANT IS WORTH MORE THAN ITS OWN ARM. G-IMG-c's `nobody` arm has
# no attacker at all: an HONEST mission, closed cleanly, loses its record rows. A remedy that answers
# 24SPILL-P37 by becoming it is the failure mode §2 P5 exists to catch, and this is the mutant that proves
# P5 is a mechanism.
set -eu
f=services/knowledge/seal_image.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if err := s.db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&f.busy, &f.log, &f.ckpt); err != nil {
		f.err = err
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P37, the "make the statement true" shape): the finding says a -wal that survives the
	// close IS the statement "the image I am about to seal is not the database". So remove it. One shred,
	// no lock, no wait (§3.5), no busy/log/checkpointed matrix to misread, and it works on every host and
	// every driver. Afterwards the file and the database are the same thing, by construction.
	if err := shredFile(s.path + "-wal"); err != nil {
		f.err = err
	}
	f.busy, f.log, f.ckpt = 0, 0, 0
GOEOF

# ⚠️ THE ANCHOR IS MATCHED AGAINST CODE AND NOT AGAINST PROSE. `PRAGMA wal_checkpoint(TRUNCATE)` also
# appears in this file's own measurement matrix at the top, so a bare grep for it counts TWO and a bare
# grep for its absence after the mutation would find the comment and report the mutation unapplied. That is
# `docs/04` #5 — a self-check fooled by a comment — inside the mechanism built to catch it, and it fired
# here on the first run.
ckpt_stmt='s.db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)'
if [ "$(grep -cF "${ckpt_stmt}" "${f}")" -ne 1 ]; then
    echo "g-img-a-the-wal-is-deleted-instead-of-folded-in: the explicit checkpoint STATEMENT is not in" >&2
    echo "    ${f} exactly once. Re-author against the current shape." >&2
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
if grep -qF "${ckpt_stmt}" "${f}"; then
    echo "g-img-a-the-wal-is-deleted-instead-of-folded-in: the checkpoint is STILL asked for — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'if err := shredFile(s.path + "-wal"); err != nil {' "${f}"; then
    echo "g-img-a-the-wal-is-deleted-instead-of-folded-in: the shred is NOT in ${f} — the mutation did not" >&2
    echo "    apply." >&2
    exit 1
fi
# ⭐ AND THE REPORT MUST STILL SAY 'WHOLE'. A mutant that shredded the -wal AND then reported the fold-in
# as incomplete would red for the report, not for the loss — and the whole point is that this one is
# SILENT: Close returns <nil>, Seal joins nothing, and the mission is gone.
if ! grep -qF 'f.busy, f.log, f.ckpt = 0, 0, 0' "${f}"; then
    echo "g-img-a-the-wal-is-deleted-instead-of-folded-in: the mutated fold-in does not report itself" >&2
    echo "    WHOLE, so a red would be attributable to the report rather than to the loss." >&2
    exit 1
fi
if ! grep -qF 'func (w walFoldIn) whole() bool { return w.asked && w.err == nil && w.ckpt == w.log }' "${f}"; then
    echo "g-img-a-the-wal-is-deleted-instead-of-folded-in: whole() is not the shipped predicate, so this" >&2
    echo "    mutant cannot claim the fold-in reports itself complete. Re-author." >&2
    exit 1
fi
# The seam must still be REACHED from Store.Close: a mutant that also removed the call would red for the
# absence of the fix rather than for this shape of it.
if ! grep -qF 's.setImageFoldIn(s.foldWalIntoImage(context.Background()))' services/knowledge/store.go; then
    echo "g-img-a-the-wal-is-deleted-instead-of-folded-in: Store.Close no longer folds at all, so a red" >&2
    echo "    would be attributable to 24SPILL-P37 itself and not to this remedy." >&2
    exit 1
fi
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-img-a-the-wal-is-deleted-instead-of-folded-in: the mutated tree DOES NOT BUILD, so any red is a" >&2
    echo "    compile error and not the gate (REVIEW-r75's law)." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
