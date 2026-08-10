#!/usr/bin/env sh
# MUTANT (G-RBK-d) — ⭐ THE NEW REFUSAL TELLS THE OPERATOR WHY THE CHECK STOPPED, IN THE ENGINE'S OWN WORDS.
#
# `gates/seal-readback/CONTRACT.md` §2 P4, `24SPILL-P38` (P-f), `docs/00` §5. `imageDoesNotReadOut` keeps
# every word it has and gains one clause: the error the row-walk ended in. On this payload that error is
# `database disk image is malformed (11)` — sqlite's, not this appliance's.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE LEAK THIS UNIT'S OWN FIX MOST INVITES: the code the fix
# ADDED already holds the engine's words. `certifyImageReadsOut` reads `quick_check`'s prose, counts it and
# throws it away, and the walk itself ends in `rows.Err()` — which the function checks and discards. ⭐ THE
# FUNCTION'S OWN COMMENT ARGUES FOR REPORTING MORE: *"a function that let the broken-off walk overwrite the
# count would tell the operator 'I could not finish' when it had in fact found the damage and could say how
# much"* — `docs/00` §3, "the system reports its own truth". Saying BOTH is the obvious next edit, it is
# strictly more informative, and it is the one direction §5 forbids.
#
# ⚠️ AND IT IS A LEAK ON THE SEAL'S OWN CHANNEL, WHICH THE SEAM CANNOT REACH. `withheldEngineWords` sits on
# the STORE'S READERS; this sentence is composed inside `seal_image.go` and is delivered as `Close()`'s
# error. A fix that answers `24SPILL-P38` (P-f) by putting every reader on the seam and stops there leaves
# this channel open — which is why the arm inspects the seal's own refusal alongside the four readers.
#
# WHAT IT COSTS: `docs/00` §5 by name, on the message the operator gets AT THE MOMENT OF THE SHUTDOWN, which
# is the one message this whole unit exists to have written well.
set -eu
f=services/knowledge/seal_image.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if faults > 0 {
		return imageDoesNotReadOut(faults)
	}
GOEOF
cat >"${new}" <<'GOEOF'
	if faults > 0 {
		// MUTANT (24SPILL-P38 (P-f)): report what was found AND why the check stopped. docs/00 §3, "the
		// system reports its own truth" — an operator told only a count cannot tell a finished report
		// from one that broke off partway.
		if rerr := rows.Err(); rerr != nil {
			return fmt.Errorf("%w (and the check itself then stopped: %v)", imageDoesNotReadOut(faults), rerr)
		}
		return imageDoesNotReadOut(faults)
	}
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'imageDoesNotReadOut(faults)' "${f}")" -ne 1 ]; then
    echo "g-rbk-d-the-seal-says-why-its-own-check-broke-off: the whole-image refusal is not composed in" >&2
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

# --- Verify against CODE ------------------------------------------------------------------------------
# ⚠️ COUNT, DO NOT MATCH (H-r10-1's COUNT COLLISION class): the refusal was ALREADY composed once on the
# path this mutant leaves in place, so a bare grep would report success over an unapplied mutation.
if [ "$(grep -cF 'imageDoesNotReadOut(faults)' "${f}")" -ne 2 ]; then
    echo "g-rbk-d-the-seal-says-why-its-own-check-broke-off: THE MUTATION DID NOT APPLY — the refusal is" >&2
    echo "    composed $(grep -cF 'imageDoesNotReadOut(faults)' "${f}") time(s), not 2 (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'and the check itself then stopped: %v' "${f}"; then
    echo "g-rbk-d-the-seal-says-why-its-own-check-broke-off: the engine's own words are not composed into" >&2
    echo "    the refusal, so this mutant leaks nothing." >&2
    exit 1
fi
# ⭐ THE DETECTION IS UNTOUCHED, AND THAT IS WHAT MAKES A RED EVIDENCE ABOUT §2 P4 RATHER THAN §2 P1. The
# seal still walks every page, still counts faults, and still refuses on this payload — G-RBK-a must stay
# green under this mutant, and the arm that reds is the one about what the operator is HANDED.
if ! grep -qF 'if strings.TrimSpace(line) != "ok" {' "${f}"; then
    echo "g-rbk-d-the-seal-says-why-its-own-check-broke-off: the row-value verdict was disturbed." >&2
    exit 1
fi
if ! grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-d-the-seal-says-why-its-own-check-broke-off: the whole-image reading's call site was" >&2
    echo "    disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-d-the-seal-says-why-its-own-check-broke-off: the mutated tree DOES NOT BUILD, so any red" >&2
    echo "    is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
