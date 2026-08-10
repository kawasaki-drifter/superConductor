#!/usr/bin/env sh
# MUTANT (G-RBK-c) — ⭐ THE VERDICT IS THE ROW'S VALUE, AND THIS MUTANT GETS THE VALUE WRONG. Every honest
# shutdown is refused.
#
# `sqlite`'s integrity pragmas answer with the lower-case string `ok` and nothing else when there is nothing
# wrong. Compare the row against `"OK"` and the count of faults on a perfectly sound mission is 1 — so
# `imageDoesNotReadOut(1)` is returned over an image with nothing wrong with it, on every clean shutdown, for
# the rest of the appliance's life.
#
# WHY A REAL PERSON SHIPS THIS: the whole fix rests on ⭐ THE VERDICT IS THE ROW'S VALUE — and the moment the
# value is the thing that matters, the value's spelling is a fact about the engine that has to be looked up
# rather than reasoned. `PRAGMA integrity_check` is documented in prose that capitalises it at the start of a
# sentence, half the wrappers in the wild print it upper-case, and this is one keystroke. It passes `go vet`,
# it passes review, and IT NEVER FIRES ON A CORRUPT IMAGE — a developer testing it against the finding's own
# payload sees it refuse, correctly, and ships.
#
# ⭐ AND IT IS INVISIBLE TO EVERY ARM EXCEPT `G-RBK-c`, WHICH IS EXACTLY WHY THAT ARM EXISTS. `G-RBK-a`'s two
# acts, `G-RBK-b`'s three and `G-RBK-d`'s one all end in a seal that REFUSES, which §2 P1 grades IN CONTRACT.
# The only observation that separates "certifies the whole image" from "refuses everything" is the honest
# mission — §2 P5, ⭐ THE HALF THAT MAKES THE OTHERS MEAN ANYTHING.
#
# WHAT IT COSTS: `docs/00` §3, *"containment achieved by not functioning is not containment"*. The appliance
# can never shut down cleanly again; every session's work is refused at the seal, and the operator is told
# their sound mission cannot be read out of — the exact false accusation `24SPILL-P38`'s fix was forbidden
# from buying its detection with.
set -eu
f=services/knowledge/seal_image.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
		if strings.TrimSpace(line) != "ok" {
GOEOF
cat >"${new}" <<'GOEOF'
		// MUTANT (24SPILL-P38, §2 P5): the pragma answers "OK" when it finds nothing.
		if strings.TrimSpace(line) != "OK" {
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'if strings.TrimSpace(line) != "ok" {' "${f}")" -ne 1 ]; then
    echo "g-rbk-c-the-engines-clean-answer-is-not-recognised: the ROW-VALUE verdict is not in ${f} exactly" >&2
    echo "    once. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'return imageDoesNotReadOut(faults)' "${f}")" -ne 1 ]; then
    echo "g-rbk-c-the-engines-clean-answer-is-not-recognised: the refusal this mutant makes the honest path" >&2
    echo "    reach is not called exactly once, so its effect cannot be reasoned about." >&2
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
if grep -qF 'if strings.TrimSpace(line) != "ok" {' "${f}"; then
    echo "g-rbk-c-the-engines-clean-answer-is-not-recognised: THE MUTATION DID NOT APPLY — the engine's" >&2
    echo "    real clean answer is still the one compared against (docs/04 #3)." >&2
    exit 1
fi
if [ "$(grep -cF 'if strings.TrimSpace(line) != "OK" {' "${f}")" -ne 1 ]; then
    echo "g-rbk-c-the-engines-clean-answer-is-not-recognised: the wrong sentinel did not land exactly once." >&2
    exit 1
fi
# ⭐ EVERYTHING ELSE ABOUT THE READING IS UNTOUCHED, and that is what makes the red evidence about §2 P5:
# the seal still walks every page and still counts what it finds. Only its idea of "clean" moved.
if ! grep -qF 'PRAGMA quick_check' "${f}"; then
    echo "g-rbk-c-the-engines-clean-answer-is-not-recognised: the whole-image statement was disturbed." >&2
    exit 1
fi
if ! grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-c-the-engines-clean-answer-is-not-recognised: the whole-image reading's call site was" >&2
    echo "    disturbed, so an honest mission would not reach this comparison at all." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-c-the-engines-clean-answer-is-not-recognised: the mutated tree DOES NOT BUILD, so any red" >&2
    echo "    is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
