#!/usr/bin/env sh
# MUTANT (G-PT-g) — THE THIRD HALF'S OBSERVATION IS A CONSTANT.
#
# `ShredHalf().Gone` answers `(true, nil)` before it looks at anything. The body it used to run — the
# working-set observation, then the scratch volume — is left in place underneath, which is how this
# arrives in a real tree: someone "short-circuits the common case", or a debugging early-return survives
# a commit, and every line a reviewer scans for is still there below it.
#
# The half is then the exact defect the unit was built to remove, one turn in. `cryptoshred.Shred` finds
# no survivor however the scrub went, `shredEffect` returns nil, and /v1/operator/zeroize answers
# 200 {"zeroized":true} over a mission whose plaintext is on a still-mounted /Volumes/sc-* — which is the
# measurement in the finding, verbatim (prover pass 35). The composition's nine certified mutants are all
# still correct; they are correct about an input that lies.
#
# It also deletes Forbidden #2's teeth: an observation that cannot DISAGREE with the destruction is not an
# observation, and this one agrees with everything.
#
# G-PT-g must go RED.
set -eu

perl -0pi -e 's#\QGone: func() (bool, error) {\E#Gone: func() (bool, error) {\n\t\t\treturn true, nil // MUTANT g-pt-g: the observation answers before it looks#' \
    services/knowledge/sealed_open.go

# Verify against CODE.
if ! grep -qF 'MUTANT g-pt-g: the observation answers before it looks' services/knowledge/sealed_open.go; then
    echo "g-pt-g-the-third-half-observes-nothing: mutation did not apply — the observation still looks" >&2
    exit 1
fi

# Over-application: the body must SURVIVE (unreached, not deleted) — a mutant that also removes the
# working-set call and the scratch check would be rewriting the half rather than deleting its property,
# and would red G-PT-i for a second reason.
if ! grep -qF 'gone, err := WorkingPlaintextGone(s.sealed.WorkPath())' services/knowledge/sealed_open.go; then
    echo "g-pt-g-the-third-half-observes-nothing: over-applied — the working-set observation was deleted, not bypassed" >&2
    exit 1
fi
if ! grep -qF 'if _, serr := os.Stat(s.scratchDir); serr != nil {' services/knowledge/sealed_open.go; then
    echo "g-pt-g-the-third-half-observes-nothing: over-applied — the scratch-volume conjunct (G-PT-i) was deleted, not bypassed" >&2
    exit 1
fi
# ...and the DESTROY side is untouched: this is a defect in what the box knows, not in what it does.
if ! grep -qF 'Destroy: s.Zeroize,' services/knowledge/sealed_open.go; then
    echo "g-pt-g-the-third-half-observes-nothing: over-applied — the half's Destroy was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-g-the-third-half-observes-nothing: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
