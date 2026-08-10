#!/usr/bin/env sh
# MUTANT (G-EWS-b) — ⭐ THE SEAM BECOMES A BLANKET. The `speaksForTheEngine` guard goes, and every refusal
# from every seamed entry point comes back as the same paragraph.
#
# `gates/engine-words-seam/CONTRACT.md` §2 P5 — "AND IT IS NOT A BLANKET. THIS IS THE HALF THAT MAKES P1
# MEAN ANYTHING" — and `engine_words.go`'s own rule, which this mutant deletes the enforcement of:
# `withheldEngineWords` "is a no-op on every error that does not speak for the engine — a bad cursor, a Limit
# over the cap, a custody refusal, a chain-hash verdict. Those are this appliance's own sentences already and
# rewriting them would lose the operator the one thing they can act on."
#
# WHY A REAL PERSON SHIPS THIS: it is the belt-and-braces reading of `docs/00` §5, and it makes the property
# unfalsifiable in the direction anyone would test. ⭐ EVERY ARM OF `G-EWS-a`, `G-EWS-c` AND `G-EWS-d` STAYS
# GREEN UNDER IT — no rendering carries the engine's sentence, because no rendering carries anything except
# one paragraph. `errors.Is` still holds, so `24REC-P8`'s publication survives and P4 passes too. A gate
# written only for "the engine's words must not appear" CANNOT SEE THIS, and that is precisely why the
# reviewer wrote the second half.
#
# WHAT IT COSTS: the appliance answers "containment achieved by not functioning is not containment"
# (`docs/00` §3) by becoming unable to say anything at all. An operator whose envelope was malformed, whose
# `Limit` was over the cap, and whose RECORD HAS BEEN TAMPERED WITH is told the same thing three times — and
# the tamper verdict, `24REC-P8`'s only in-flight publication, is the one that matters. The box still
# "reports its own truth" (`docs/00` §3) in the sense that the sentence is not false; it reports it about
# everything, which is the same as reporting nothing.
set -eu
f=services/knowledge/engine_words.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if !speaksForTheEngine(err) {
		return err
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P43 / CONTRACT §2 P5): docs/00 §5 says "not in an error message" without qualifying
	// WHICH error message, and a list of four sentences is a list somebody has to keep in step. Withholding
	// unconditionally cannot leak a sentence that is not on the list yet.
	if err == nil {
		return nil
	}
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'if !speaksForTheEngine(err) {' "${f}")" -ne 1 ]; then
    echo "g-ews-b-the-seam-becomes-a-blanket: the no-op guard is not in ${f} exactly once. Re-author" >&2
    echo "    against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func withheldEngineWords(role string, err error) error {' "${f}")" -ne 1 ]; then
    echo "g-ews-b-the-seam-becomes-a-blanket: withheldEngineWords is not where this mutant expects it." >&2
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
if grep -qF 'if !speaksForTheEngine(err) {' "${f}"; then
    echo "g-ews-b-the-seam-becomes-a-blanket: THE MUTATION DID NOT APPLY — the no-op guard is still in" >&2
    echo "    place (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'if err == nil {' "${f}"; then
    echo "g-ews-b-the-seam-becomes-a-blanket: the unconditional guard did not land." >&2
    exit 1
fi
# ⭐ AND EVERY CALL SITE STAYS. This mutant is about WHEN the seam fires, not about where it is installed —
# if a call site came off too, a red would not say which half of P5/P1 the arm can see.
if [ "$(grep -cF 'withheldEngineWords(' services/knowledge/store.go)" -ne 4 ]; then
    echo "g-ews-b-the-seam-becomes-a-blanket: store.go's four seam call sites were disturbed." >&2
    exit 1
fi
if [ "$(grep -cF 'withheldEngineWords(' services/knowledge/record_chain.go)" -ne 2 ]; then
    echo "g-ews-b-the-seam-becomes-a-blanket: record_chain.go's two seam call sites were disturbed." >&2
    exit 1
fi
# ⭐ AND THE CAUSE IS STILL REACHABLE, so this mutant does NOT also disarm 24REC-P8: errors.Is must still
# hold through Unwrap. A blanket that ALSO dropped the cause would red G-EWS-b for the wrong reason, and the
# red would not be evidence about P5.
if [ "$(grep -cF 'func (e *engineWordsWithheld) Unwrap() error { return e.cause }' "${f}")" -ne 1 ]; then
    echo "g-ews-b-the-seam-becomes-a-blanket: Unwrap was disturbed; this mutant must leave errors.Is" >&2
    echo "    holding, so the red is about distinctness and nothing else." >&2
    exit 1
fi
if ! grep -qF 'cause: err,' "${f}"; then
    echo "g-ews-b-the-seam-becomes-a-blanket: the retained cause was disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-ews-b-the-seam-becomes-a-blanket: the mutated tree DOES NOT BUILD, so any red is a compile" >&2
    echo "    error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
