#!/usr/bin/env sh
# MUTANT (G1.2g) — provenance laundering. Make the sandbox package reach toward a grounded class.
#
# If G1.2g stays green with a `measured` reference living in services/sandbox, then the purity scan
# is cosmetic and nothing stops ad-hoc code output from being born measured — the one laundering
# docs/02 S.3 forbids. This mutant proves the scan observes the real source.
#
# Target: the first .go file in services/sandbox — append a line naming `measured`.
# Finalized (not speculative): works against ANY services/sandbox package once it exists.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L1.2/mutants/g12g-launder-measured.sh
set -eu

target=$(find services/sandbox -maxdepth 1 -name '*.go' ! -name '*_test.go' | sort | head -n 1)
if [ -z "${target}" ]; then
    echo "g12g: services/sandbox has no .go file to mutate — the unit is unbuilt (G1.2g is red for that reason)." >&2
    exit 1
fi

printf '\nvar _launderMutant = "measured"\n' >> "${target}"

# Verify against CODE (docs/04 #5: never trust a comment).
if ! grep -q '_launderMutant = "measured"' "${target}"; then
    echo "g12g: the laundering line did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
