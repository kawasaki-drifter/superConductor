#!/usr/bin/env sh
# MUTANT (G-PT-i) — THE CONJUNCT THE CONTRACT SPELLS OUT, AND NOTHING OBSERVED.
#
# `Gone` answers `true` as soon as the working FILES are absent, dropping the second half of the frozen
# definition: "nothing remains at the working path or its sidecars, AND the mission's scratch volume is no
# longer mounted" (gates/zeroize-plaintext/CONTRACT.md §3).
#
# BUILDER-MEASURED GREEN, 7/7, AGAINST THE ACCEPTED GATE SET (REPORT-24ZERO-P3 §3, H-pt-7 row 4). Nothing
# distinguished the two definitions, because on a healthy mission the scrub and the detach both succeed
# and the two conjuncts agree. G-PT-g's step (4) asserts the volume is really gone — which checks the
# DETACH, not the OBSERVATION. That is the Destroy-vs-Gone distinction this entire unit is about, one turn
# in, and it is why G-PT-i drives the state where they disagree: files gone, volume still mounted.
#
# WHY THE CONJUNCT IS NOT CEREMONY. An unlinked file on a mounted HFS+ RAM disk is unlinked, not destroyed
# — the blocks are still in the device and the volume is still there to be read. The project has already
# measured every step of that: a sandboxed compute job read /Volumes/sc-*/work.db-wal out of a live
# mission and returned it as an answer (24SBOX-P1); a killed run left /Volumes/sc-* mounted with a
# plaintext WAL until reboot (24L23-F2); and the sweep that is supposed to clean those up unmounts without
# detaching, leaving the device attached with the mission still on it (24SWEEP-P1, prover pass 36, a
# canary readable three days on). "The volume is still mounted" is "the plaintext is still there", which
# is fix property (3) in the contract's own words.
#
# The mutation is a plausible tidy-up: the file check reads like the answer, and the volume check reads
# like belt-and-braces after it.
#
# G-PT-i must go RED.
set -eu

perl -0pi -e 's#\Qgone, err := WorkingPlaintextGone(s.sealed.WorkPath())\E\n(\s*)\Qif err != nil || !gone {\E\n\s*\Qreturn false, err\E\n\s*\Q}\E#gone, err := WorkingPlaintextGone(s.sealed.WorkPath())\n$1if err != nil || !gone {\n$1\treturn false, err\n$1}\n$1return true, nil // MUTANT g-pt-i: the working files are the whole answer; the volume is not consulted#' \
    services/knowledge/sealed_open.go

# Verify against CODE.
if ! grep -qF 'MUTANT g-pt-i: the working files are the whole answer' services/knowledge/sealed_open.go; then
    echo "g-pt-i-gone-drops-the-scratch-volume: mutation did not apply — the volume is still consulted" >&2
    exit 1
fi

# Over-application: the volume check must SURVIVE as code (unreached, not deleted). Deleting it would drop
# the `fs`/`os` uses with it and turn a behavioural mutation into a compile-shaped one — and a mutant that
# reds its gate at the build step certifies nothing (H-runner-1).
if ! grep -qF 'if _, serr := os.Stat(s.scratchDir); serr != nil {' services/knowledge/sealed_open.go; then
    echo "g-pt-i-gone-drops-the-scratch-volume: over-applied — the scratch check was deleted, not bypassed" >&2
    exit 1
fi
# ...and the FILE half must still run, or this is the G-PT-g constant-observation mutant instead.
if [ "$(grep -cF 'gone, err := WorkingPlaintextGone(s.sealed.WorkPath())' services/knowledge/sealed_open.go)" != "1" ]; then
    echo "g-pt-i-gone-drops-the-scratch-volume: over-applied — the working-set observation was disturbed" >&2
    exit 1
fi
if grep -qF 'MUTANT g-pt-g' services/knowledge/sealed_open.go; then
    echo "g-pt-i-gone-drops-the-scratch-volume: over-applied — a G-PT-g mutation is present too" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-i-gone-drops-the-scratch-volume: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
