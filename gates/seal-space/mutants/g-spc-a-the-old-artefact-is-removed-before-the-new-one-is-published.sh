#!/usr/bin/env sh
# MUTANT (G-SPC-a) — ⭐ THE CHEAPEST WRONG TWO-PHASE PUBLISH: THE OLD NAME IS CLEARED BEFORE THE NEW
# CONTENT EXISTS.
#
# `gates/seal-space/CONTRACT.md` §6.7's second owed mutant, verbatim, and §2 P1 in full.
#
# `publishSealedCiphertext` keeps its whole shape — temp, chmod, write, sync, rename, the dir fsync, the
# deferred cleanup — and gains ONE line at the top: `os.Remove(sealedPath)` before the temp is created.
#
# WHY A REAL PERSON SHIPS THIS. `os.Rename` over an existing file is the one step of this publish that can
# fail for a reason that is not about space — an immutable flag, a read-only directory, a different device,
# a name held by something else — and clearing the destination first is the ordinary defensive reflex for
# all of them. It reads as *more* careful, not less: the function that used to truncate now removes
# explicitly, and every remaining byte is still written to a temp and renamed into place. `core/dekblob`
# one artefact over chose `os.Link` PRECISELY because it must refuse an existing name, which makes
# "clear the name first" look like the natural adaptation for the artefact that must replace.
#
# ⭐ AND IT UNDOES THE ENTIRE FINDING WITH THE ATOMICITY LEFT IN PLACE. The property `24SPILL-P39` is about
# is not "the write is atomic" — it is THE OLD BYTES ARE NOT RELEASED UNTIL THE NEW ONES EXIST
# (CONTRACT §3.1: *"a fix that reserves the space, or writes a sidecar generation and switches, or refuses
# before truncating, satisfies P1 equally. What it forbids is the old bytes being released before the new
# ones exist"*). One `os.Remove` releases them, on a volume with nothing left, and the temp write then fails
# with the mission's only durable copy already gone — the same total destruction the shipped
# `os.WriteFile` produced, reached by a shape that looks like the fix.
set -eu
f=services/knowledge/seal_db.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	dir := filepath.Dir(sealedPath)
	tmp, err := os.CreateTemp(dir, filepath.Base(sealedPath)+".tmp-*")
GOEOF
cat >"${new}" <<'GOEOF'
	dir := filepath.Dir(sealedPath)
	// MUTANT: clear the destination before staging the replacement, so the rename below can never fail on
	// a name that is already taken, held, or flagged. The publish is still whole-or-nothing: the new
	// ciphertext is written to a temp and renamed into place exactly as before.
	if rerr := os.Remove(sealedPath); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
		return fmt.Errorf("clearing %s before publishing: %w", sealedPath, rerr)
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(sealedPath)+".tmp-*")
GOEOF

# --- Verify the anchor is the CODE this mutant is about, before touching anything --------------------
if [ "$(grep -cF 'tmp, err := os.CreateTemp(dir, filepath.Base(sealedPath)+".tmp-*")' "${f}")" -ne 1 ]; then
    echo "g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published: publishSealedCiphertext's" >&2
    echo "    temp creation is not in ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'if err := os.Rename(tmpName, sealedPath); err != nil {' "${f}"; then
    echo "g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published: the publish does not end in" >&2
    echo "    a rename, so this mutant's claim (atomicity intact, ordering broken) does not hold. Re-author." >&2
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

# --- Verify against CODE. A mutant that mutated nothing and reported success is docs/04 #3, committed by
# --- the exam, and it happened here (REVIEW-r?? / gates/README.md).
if ! grep -qF 'if rerr := os.Remove(sealedPath); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${f}"; then
    echo "g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published: THE MUTATION DID NOT APPLY —" >&2
    echo "    the removal is not in ${f}." >&2
    exit 1
fi
# ⭐ THE ORDERING IS THE MUTANT. A remove AFTER the rename removes nothing that matters (the rename has
# already consumed the name); a remove BEFORE the temp is even created is the whole defect. Assert the
# line numbers, not the presence.
rm_line="$(grep -nF 'if rerr := os.Remove(sealedPath); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {' "${f}" | cut -d: -f1 | head -1)"
tmp_line="$(grep -nF 'tmp, err := os.CreateTemp(dir, filepath.Base(sealedPath)+".tmp-*")' "${f}" | cut -d: -f1 | head -1)"
ren_line="$(grep -nF 'if err := os.Rename(tmpName, sealedPath); err != nil {' "${f}" | cut -d: -f1 | head -1)"
if [ -z "${rm_line}" ] || [ -z "${tmp_line}" ] || [ -z "${ren_line}" ]; then
    echo "g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published: could not locate all three" >&2
    echo "    lines of the publish (remove=${rm_line} temp=${tmp_line} rename=${ren_line})." >&2
    exit 1
fi
if [ "${rm_line}" -ge "${tmp_line}" ] || [ "${tmp_line}" -ge "${ren_line}" ]; then
    echo "g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published: the removal is not BEFORE" >&2
    echo "    the temp (${rm_line} vs ${tmp_line}), or the temp is not before the rename (${tmp_line} vs" >&2
    echo "    ${ren_line}). The ordering IS the mutation and it did not land." >&2
    exit 1
fi
# The publish's atomicity must be UNDISTURBED, so the red is attributable to the ORDERING and not to a
# broken two-phase write.
if ! grep -qF 'if err := tmp.Sync(); err != nil {' "${f}"; then
    echo "g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published: the sync was disturbed. This" >&2
    echo "    mutant changes only WHEN the old bytes are released, and a red with the publish broken would" >&2
    echo "    be attributable to neither." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-spc-a-the-old-artefact-is-removed-before-the-new-one-is-published: the mutated tree DOES NOT" >&2
    echo "    BUILD, so any red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
