#!/usr/bin/env sh
# MUTANT (G-AMW-a) — AMW-2 VERBATIM: THE CHEAPEST GREEN THIS UNIT EXISTS TO FORECLOSE.
#
# CONTRACT.md §2 AMW-2 names the cheapest wrong fix by hand: "relaxing the comparison to accept the
# wrapped shape by accepting ANY engine-reported digest once a wrapped layer exists on disk" — which
# would defeat AB-1 for every artefact pulled under Ollama >= 0.40, not repair it for them.
#
# THE DEFECT: EstablishAtEngine's `expected` is set to `held` (the engine's own report) rather than
# `wrapped` (the on-disk wrapped layer's digest) whenever a wrapped layer is present. `held != expected`
# is then trivially false for EVERY engine answer once a wrapped layer exists on disk, so the appliance
# binds to whatever the engine claims — exactly the laundered-artefact shape AMW-2 forbids.
#
# ⭐ WHY A REAL PERSON SHIPS IT: it is the one-line patch that makes 24CODE-P67's repro pass without
# reading what the comparison is FOR. "Compare against what the engine says" reads like tautology
# instead of the vacuous check it is — nothing on the wrapped path is being compared to the DISK anymore,
# only to itself.
#
# EXPECTED: G-AMW-a RED at "THE MIRROR" (wrapped shape, engine reports a laundered digest — must refuse,
# binds instead). The two old-shape controls and "THE PROPERTY" cell are unaffected: this mutation only
# changes what `wrappedOK` does, and reaching it with a non-matching report is exactly the mirror cell.
set -eu

f="services/inference/artefact_binding.go"
[ -f "${f}" ] || { echo "mutant g-amw-a-accept-any-digest-once-wrapped: ${f} missing" >&2; exit 1; }

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	expected := pinnedDigest
	if wrappedOK {
		expected = wrapped
	}
GOEOF
cat >"${new}" <<'GOEOF'
	expected := pinnedDigest
	if wrappedOK {
		// MUTANT g-amw-a-accept-any-digest-once-wrapped: compare the engine's report against itself once a
		// wrapped layer exists on disk, so the comparison below can never disagree with what the engine says.
		expected = held
	}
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
if ! grep -qF 'expected = held' "${f}"; then
    echo "mutant g-amw-a-accept-any-digest-once-wrapped: 'expected = held' is NOT in ${f} — the mutation" >&2
    echo "  did not land, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if grep -qF 'expected = wrapped' "${f}"; then
    echo "mutant g-amw-a-accept-any-digest-once-wrapped: 'expected = wrapped' is STILL in ${f} — the" >&2
    echo "  original comparison survives alongside the mutant, which proves nothing." >&2
    exit 1
fi
if ! go build ./services/inference/... >/dev/null 2>&1; then
    echo "mutant g-amw-a-accept-any-digest-once-wrapped: the mutated tree DOES NOT BUILD. A red from a" >&2
    echo "  build failure is not a red from the gate." >&2
    exit 1
fi
