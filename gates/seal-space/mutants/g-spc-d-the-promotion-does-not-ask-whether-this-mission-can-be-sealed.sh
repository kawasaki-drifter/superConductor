#!/usr/bin/env sh
# MUTANT (G-SPC-d) — ⭐ THE PROMOTION ACCEPTS WHATEVER FITS, AND THE SEAL FINDS OUT LATER.
#
# `gates/seal-space/CONTRACT.md` §2 P4 (`OPEN-FINDINGS 24SPILL-P40`), and it deletes the thing the arm
# guards: `ReopenCorpus`'s call to `refuseCorpusThisMissionCannotSeal`. This is the state of the tree
# before this unit's fix — the shape prover pass 107 measured, where 12 000 chunks were accepted onto a
# 32 MB scratch and then answered *"no space left on device"* at every shutdown for the rest of the
# mission's life.
#
# WHY A REAL PERSON SHIPS THIS — AND ONE DID, FOR THE WHOLE HISTORY OF THIS FUNCTION. The promotion's own
# job is to get the corpus onto the scratch, and the corpus DOES fit: `os.WriteFile` succeeds, sqlite opens
# it, every chunk is retrievable, the mission serves. Refusing a corpus that demonstrably fits, on the
# grounds that a LATER operation will want a second copy of it, is exactly the kind of speculative refusal
# `docs/00` §3 is otherwise suspicious of — and it costs the appliance half its advertised capacity, which
# `REPORT-seal-space` §6.6 states as a real price (≤ ~128 MB of corpus on the shipped 256 MB scratch). The
# ratio it enforces is written in no product document. Deleting the check restores a box that accepts more.
#
# ⭐ WHAT IT COSTS IS AN HONEST MISSION ACCUSED AT EVERY SHUTDOWN FOR THE REST OF ITS LIFE. The
# certification (`24SPILL-P36`) materialises the exact bytes being encrypted as a second full copy on the
# same fixed-size volume the mission is being served from, so the seal's peak is 2× the mission and there
# is nowhere for the operator to go: the refusal names an internal `-sealcheck` path they cannot act on
# (`docs/00` §5), the corpus is already promoted, and every later boot repeats it. ⚠️ AND THE ARM IS A
# RATIO, NOT A SIZE: it never reads `provisionScratchMB` — it asks the product what it will ACCEPT and then
# holds it to that, so this mutant is caught by the accepting, not by the number.
set -eu
f=services/knowledge/sealed_open.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if herr := refuseCorpusThisMissionCannotSeal(filepath.Dir(oldWork), oldWork, int64(len(corpus))); herr != nil {
		return nil, herr
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT: this corpus demonstrably fits on this scratch — it is about to be written there and served
	// from there. Refusing it here on the grounds that some later operation may want a second copy costs
	// the appliance half its capacity for a cost nothing has measured on this box.
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'if herr := refuseCorpusThisMissionCannotSeal(filepath.Dir(oldWork), oldWork, int64(len(corpus))); herr != nil {' "${f}")" -ne 1 ]; then
    echo "g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed: the promotion check is" >&2
    echo "    not in ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'func refuseCorpusThisMissionCannotSeal(' services/knowledge/seal_image.go; then
    echo "g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed: the check itself is not" >&2
    echo "    in seal_image.go, so this mutant is not removing what it thinks it is. Re-author." >&2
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

# --- Verify against CODE, and against PROSE in both directions ----------------------------------------
# ⭐ A GREP CANNOT TELL CODE FROM PROSE, IN BOTH DIRECTIONS (REPORT-seal-space §3). The function's NAME
# survives this mutation inside the comment above the call site and inside seal_image.go, so the check must
# be that it is no longer CALLED — not that the string is gone.
if grep -qF 'if herr := refuseCorpusThisMissionCannotSeal(' "${f}"; then
    echo "g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed: THE MUTATION DID NOT" >&2
    echo "    APPLY — the promotion still asks, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'return nil, herr' "${f}"; then
    echo "g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed: the refusal's return is" >&2
    echo "    still in ${f}; the mutation landed only partly." >&2
    exit 1
fi
# The CERTIFICATION must be untouched: this mutant removes the promotion-time refusal, NOT the seal-time
# copy that makes it necessary. A red with the certification gone would be attributable to neither, and
# skipping the certification is CONTRACT §6.7's sixth owed mutant — a different defect entirely.
if ! grep -qF 'ierr := certifySealedImage(pt, s.workPath)' services/knowledge/seal_db.go; then
    echo "g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed: 24SPILL-P36's" >&2
    echo "    certification was disturbed. This mutant leaves the seal's 2x peak exactly where it is." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-spc-d-the-promotion-does-not-ask-whether-this-mission-can-be-sealed: the mutated tree DOES NOT" >&2
    echo "    BUILD, so any red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
