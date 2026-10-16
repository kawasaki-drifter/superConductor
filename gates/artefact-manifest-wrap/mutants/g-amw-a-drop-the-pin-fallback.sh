#!/usr/bin/env sh
# MUTANT (G-AMW-a) — AMW-3: THE WIDENING BREAKS THE SHAPE IT WAS NOT MEANT TO TOUCH.
#
# THE DEFECT: EstablishAtEngine's `expected` is seeded from `wrapped` (the on-disk wrapped layer's
# digest, "" when the manifest has none) rather than from `pinnedDigest` (the manifest-file hash), with
# the `wrappedOK` branch reassigning the SAME value back to itself. On an unwrapped manifest — the shape
# every rostered model (gpt-oss:20b, gemma4:26b) is pulled under today, per 24CODE-P67's own measurement
# — `expected` is now permanently "", so `held != expected` is true for every engine report including the
# correct one, and the appliance refuses to serve artefacts it used to serve correctly.
#
# ⭐ WHY A REAL PERSON SHIPS IT: it is the shape a hurried edit takes when "add the wrapped case" is done
# by renaming the seed variable instead of adding a conditional fallback — the wrapped-shape cells still
# read correctly by eye, because for THEM `wrapped` is already the right value. Nothing about the new
# cells catches that the old ones broke.
#
# EXPECTED: G-AMW-a RED at the first old-shape CONTROL (no wrapped layer; engine reports the manifest
# file hash — must bind, refuses instead). THE PROPERTY and THE MIRROR are unaffected: for a wrapped
# manifest `wrapped` is already the correct seed, so this mutation is invisible on those two cells.
set -eu

f="services/inference/artefact_binding.go"
[ -f "${f}" ] || { echo "mutant g-amw-a-drop-the-pin-fallback: ${f} missing" >&2; exit 1; }

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	expected := pinnedDigest
	if wrappedOK {
		expected = wrapped
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT g-amw-a-drop-the-pin-fallback: seed from the wrapped-layer digest unconditionally. Correct
	// when a wrapped layer exists; "" (never matches anything) when it does not.
	expected := wrapped
	if wrappedOK {
		expected = wrapped
	}
	_ = pinnedDigest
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

# --- Verify against CODE, both halves --------------------------------------------------------------------
if ! grep -qF 'expected := wrapped' "${f}"; then
    echo "mutant g-amw-a-drop-the-pin-fallback: 'expected := wrapped' is NOT in ${f} — the mutation did" >&2
    echo "  not land, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'expected := pinnedDigest' "${f}"; then
    echo "mutant g-amw-a-drop-the-pin-fallback: 'expected := pinnedDigest' is STILL in ${f} — the seed" >&2
    echo "  this mutant replaces survives alongside it, which proves nothing." >&2
    exit 1
fi
if ! go build ./services/inference/... >/dev/null 2>&1; then
    echo "mutant g-amw-a-drop-the-pin-fallback: the mutated tree DOES NOT BUILD. A red from a build" >&2
    echo "  failure is not a red from the gate." >&2
    exit 1
fi
