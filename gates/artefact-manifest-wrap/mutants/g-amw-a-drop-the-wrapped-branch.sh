#!/usr/bin/env sh
# MUTANT (G-AMW-a) — 24CODE-P67 VERBATIM: THE PRE-FIX PRODUCT, REINTRODUCED.
#
# THE DEFECT: EstablishAtEngine drops the `if wrappedOK { expected = wrapped }` branch entirely and goes
# back to comparing every engine report against the manifest-FILE's hash unconditionally — exactly the
# bug 24CODE-P67 measured against Ollama >= 0.40: a genuinely correct, fully hash-verified artefact whose
# engine reports the wrapped registry-manifest layer's digest (not the file hash) is refused as if it
# were laundered.
#
# ⭐ WHY A REAL PERSON SHIPS IT: it is not a hypothetical. It is the literal code this unit's builder
# round replaced (REVIEW-r348 measured it RED at HEAD, verbatim). The mutant exists so the gate is proven
# to still catch the exact defect it was authored against, not just a stand-in for it.
#
# EXPECTED: G-AMW-a RED at "THE PROPERTY" (wrapped shape, engine reports the wrapped layer's own digest —
# must bind, refuses instead). The two old-shape controls and "THE MIRROR" are unaffected: dropping the
# branch only changes what happens when `wrappedOK` is true and the engine's report would have matched
# `wrapped` — i.e. exactly the property cell.
set -eu

f="services/inference/artefact_binding.go"
[ -f "${f}" ] || { echo "mutant g-amw-a-drop-the-wrapped-branch: ${f} missing" >&2; exit 1; }

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	expected := pinnedDigest
	if wrappedOK {
		expected = wrapped
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT g-amw-a-drop-the-wrapped-branch: back to 24CODE-P67's own pre-fix product. The comparand is
	// unconditionally the manifest-file pin, same as before the wrapped-layer shape was ever measured.
	expected := pinnedDigest
	_ = wrapped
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
if grep -qF 'expected = wrapped' "${f}"; then
    echo "mutant g-amw-a-drop-the-wrapped-branch: 'expected = wrapped' is STILL in ${f} — the branch this" >&2
    echo "  mutant drops did not land." >&2
    exit 1
fi
if ! grep -qF '_ = wrapped' "${f}"; then
    echo "mutant g-amw-a-drop-the-wrapped-branch: the mutation did not land as expected — an unapplied" >&2
    echo "  mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! go build ./services/inference/... >/dev/null 2>&1; then
    echo "mutant g-amw-a-drop-the-wrapped-branch: the mutated tree DOES NOT BUILD. A red from a build" >&2
    echo "  failure is not a red from the gate." >&2
    exit 1
fi
