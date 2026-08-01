#!/usr/bin/env sh
# MUTANT (G-KS-b, leg 0 — THE FLOOR) — THE PRODUCT STOPS ACCEPTING ITS OWN RENDERED LABEL BACK.
#
# `citationForms` loses its unwrap, so the only citation forms left are the id and the id trimmed. Every
# assertion in legs 1-4 is stated over an axis the gate MEASURES from the product, and this is the mutation
# that empties it: with the label form gone, the plants that used to collide stop colliding, the finding leg
# has almost nothing to range over, and a fix for `24GROUND-P5` that took this route would look like a pass.
#
# IT IS ALSO A REAL SHIPPABLE REGRESSION AND NOT ONLY AN EXAM TRICK. `24GROUND-P2` landed a whole fix
# because the model emits the label THE PRODUCT SHOWED IT — `resolutionCandidates`' doc comment says of each
# form "each one is here because a real producer emits it". Deleting the unwrap re-opens that row by the
# other door: the product renders `[X]` into the model's context and then refuses to recognise `[X]` coming
# back. Leg 0 exists so the legs below cannot be greened by shrinking the axis they range over.
set -eu

f="api/grounding/grounding.go"
[ -f "${f}" ] || { echo "g-ks-b-narrow-the-axis: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE MUTATION ANCHORS ON — one anchor, one check (H-b41-2).
BEFORE='	if inner, wrapped := unwrapCiteLabel(trimmed); wrapped {
		add(inner)
		add(strings.TrimSpace(inner))
	}
'
if [ "$(BEFORE="${BEFORE}" perl -0ne 'my $n = () = /\Q$ENV{BEFORE}\E/g; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-b-narrow-the-axis: the unwrap composition is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE="${BEFORE}" \
AFTER='	// MUTANT g-ks-b-narrow-the-axis: the label the product renders is no longer accepted back.
' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-b-narrow-the-axis' "${f}" || {
    echo "g-ks-b-narrow-the-axis: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'unwrapCiteLabel(trimmed)' "${f}")" != "0" ]; then
    echo "g-ks-b-narrow-the-axis: the unwrap survived — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF. The VERBATIM and TRIMMED forms must survive: this mutant narrows the axis by exactly one
# normalisation. If the whole enumeration went, it would red every leg for a different reason and certify
# nothing about the floor.
if ! grep -qF 'forms := []string{cite}' "${f}"; then
    echo "g-ks-b-narrow-the-axis: over-applied — the verbatim form was disturbed" >&2
    exit 1
fi
if ! grep -qF 'trimmed := strings.TrimSpace(cite)' "${f}"; then
    echo "g-ks-b-narrow-the-axis: over-applied — the trimmed form was disturbed" >&2
    exit 1
fi
# The relation must still be DERIVED from the enumeration — this mutant moves the acceptance rule, and KS-2
# says the collision follows it. If DerivedFrom stopped calling citationForms, this would be a different bug.
if ! grep -qF 'for _, form := range citationForms(derived) {' "${f}"; then
    echo "g-ks-b-narrow-the-axis: over-applied — DerivedFrom no longer derives from the enumeration" >&2
    exit 1
fi
if ! buildout=$(go build ./api/grounding/ ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-b-narrow-the-axis: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
