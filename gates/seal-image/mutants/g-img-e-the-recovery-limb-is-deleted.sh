#!/usr/bin/env sh
# MUTANT (G-IMG-e) — ⭐ THE CHECKPOINT IS ASKED FOR AND ITS STATUS IS READ, AND WHEN IT COULD NOT FINISH THE
# APPLIANCE DOES NOTHING ABOUT IT.
#
# THE BUILDER ASKED FOR THIS ARM AND THIS IS THE MUTANT THAT PROVES IT EARNS ITS PLACE.
# `REPORT-24SPILL-P35-P36-P37-builder.md` §5(2): *"the recovery limb of the `P37` fix is entirely un-gated,
# and a future builder could delete it and pass 4/4. This is the most valuable arm the unit is missing."*
# `G-IMG-e` was authored at acceptance for exactly that, and this mutant is the measurement rather than the
# claim: it deletes the limb and nothing else.
#
# WHAT IT DOES. `foldWalIntoImage` still asks for `PRAGMA wal_checkpoint(TRUNCATE)`, still reads all three
# status values, still keys on `ckpt == log` — every word of `CONTRACT.md` §3.2 is satisfied — and when the
# answer is "sqlite could not move every frame" it simply returns that fact. `walFoldIn.report` then tells
# the operator, at the time, in this product's own words. Nothing is silent and nothing is hidden.
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS THE MOST DEFENSIBLE MUTANT IN THIS DIRECTORY. §3.5 says ⭐ A WAIT
# IS NOT A REMEDY, and the natural reading of that is *"then do not try to remedy it — report it"*. The
# whole finding is that the failure was UNREPORTED; a fix that reports it looks complete. `VACUUM INTO`, by
# contrast, writes a second full copy of the mission's plaintext to the scratch (the builder's own §5(5)
# hole), so deleting it *removes* a `TRACKB-SEAL` surface and *simplifies* the shutdown path. Every review
# argument points the same way.
#
# ⭐ WHAT IT COSTS IS THE MISSION, AND THE ARMS THAT EXIST TODAY CANNOT SEE IT. Under `nobody`, `plainFD`,
# `sqliteIdle`, `sqliteWrote` and `forgedSchema` the checkpoint completes outright (`busy=0 log=0 ckpt=0`,
# measured), so `whole()` is true and this code is never reached: **`G-IMG-a`, `-b`, `-c` and `-d` all stay
# green under it.** Only a reader that pinned its snapshot BEFORE the session's writes bounds how far sqlite
# may copy, and there the image left on the path is not a SHORT database but one sqlite refuses to parse —
# so the honest mission is sealed as an unopenable artefact, with a sentence, which `§2 P1` and `§2 P5`
# forbid together: ⭐ A REFUSAL WITH NO ROUTE BACK IS A DESTRUCTION WITH BETTER MANNERS.
#
# ⚠️ AND ITS RED IS ALSO THIS ARM'S NON-VACUITY PROOF. `G-IMG-e` asserts on rows and never on a sidecar
# (`CONTRACT.md` §5), so nothing in the arm can state that `ckpt < log` was reached. This mutant going RED
# is that statement, taken from the product's behaviour rather than from its internals.
set -eu
f=services/knowledge/seal_image.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if f.whole() {
		return f
	}
	// THE FALLBACK, AND IT IS NOT A WAIT (§3.5). VACUUM INTO reads through this connection — which sees the
	// write-ahead log — and writes a complete standalone database that needs no checkpoint lock and carries
	// no sidecars. Measured recovering 4 of 4 rows in 3.3 ms from the state where the checkpoint moved 28 of
	// 40 pages and left an image sqlite called malformed.
	if s.path == "" {
		f.recoverErr = errors.New("this store does not know its own path")
		return f
	}
	recovered := s.path + sealRecoverSuffix
	// A stale one is shredded rather than removed: it is a previous attempt's mission plaintext.
	if err := shredFile(recovered); err != nil {
		f.recoverErr = err
		return f
	}
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO '`+strings.ReplaceAll(recovered, "'", "''")+`'`); err != nil {
		f.recoverErr = err
		return f
	}
	f.recoveredPath = recovered
	return f
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P37, the report-only shape): the checkpoint was ASKED FOR and its status was READ,
	// which is the whole of what 24SPILL-P37 says was missing — sqlite's fold-in was implicit, conditional
	// and UNREPORTED, and now it is explicit, measured and reported. §3.5 says a wait is not a remedy, so
	// this does not wait; it returns what happened and lets walFoldIn.report tell the operator at the time,
	// in this product's own words. It also removes a second full copy of the mission's plaintext from the
	// scratch, which is a TRACKB-SEAL surface the recovery was opening.
	return f
GOEOF

# The mutation must find the shipped shape, and the DISCRIMINATOR must be the shipped one: a tree keying on
# `busy` would reach this limb in states the fix does not, and the red would be attributable to neither.
if ! grep -qF 'func (w walFoldIn) whole() bool { return w.asked && w.err == nil && w.ckpt == w.log }' "${f}"; then
    echo "g-img-e-the-recovery-limb-is-deleted: whole() is not the shipped ckpt==log predicate. Re-author" >&2
    echo "    against the current shape." >&2
    exit 1
fi
if ! grep -qF 's.db.ExecContext(ctx, `VACUUM INTO ' "${f}"; then
    echo "g-img-e-the-recovery-limb-is-deleted: the recovery limb this mutant deletes is not in ${f}." >&2
    echo "    Re-author against the current shape." >&2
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
if grep -qF 's.db.ExecContext(ctx, `VACUUM INTO ' "${f}"; then
    echo "g-img-e-the-recovery-limb-is-deleted: the recovery is STILL there — the mutation did not apply," >&2
    echo "    and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'f.recoveredPath = recovered' "${f}"; then
    echo "g-img-e-the-recovery-limb-is-deleted: the recovered path is still assigned, so Seal could still" >&2
    echo "    read a recovered image and the limb is not gone." >&2
    exit 1
fi
# ⭐ AND THE DETECTION MUST SURVIVE ENTIRELY. This mutant removes the REMEDY and keeps the whole of the
# diagnosis, which is what makes its red attributable to §2 P1 rather than to the finding: the checkpoint is
# still asked for, its status is still read and keyed on ckpt==log, and the operator is still told.
if ! grep -qF 's.db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)' "${f}"; then
    echo "g-img-e-the-recovery-limb-is-deleted: the explicit checkpoint is gone. This mutant deletes the" >&2
    echo "    RECOVERY, not the detection — a red with the checkpoint gone would be 24SPILL-P37 itself." >&2
    exit 1
fi
if ! grep -qF 'func (w walFoldIn) report(sealedPath string) error {' "${f}"; then
    echo "g-img-e-the-recovery-limb-is-deleted: the operator's sentence is gone, so this mutant would be" >&2
    echo "    silent as well as unremedied and its red would be attributable to both." >&2
    exit 1
fi
if ! grep -qF 'func (w walFoldIn) image(workPath string) string {' "${f}"; then
    echo "g-img-e-the-recovery-limb-is-deleted: Seal's choice of which bytes to read is gone." >&2
    exit 1
fi
if ! grep -qF 's.setImageFoldIn(s.foldWalIntoImage(context.Background()))' services/knowledge/store.go; then
    echo "g-img-e-the-recovery-limb-is-deleted: Store.Close no longer folds at all." >&2
    exit 1
fi
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-img-e-the-recovery-limb-is-deleted: the mutated tree DOES NOT BUILD, so any red is a compile" >&2
    echo "    error and not the gate (REVIEW-r75's law)." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
