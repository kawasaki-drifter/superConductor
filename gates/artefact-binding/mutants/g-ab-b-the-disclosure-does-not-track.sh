#!/usr/bin/env sh
# MUTANT for G-AB-b (THE OPERATOR CAN SEE WHICH STORE WAS ATTESTED — AB-3,
# gates/artefact-binding/CONTRACT.md §2, OPEN-FINDINGS 24LOADOUT-P4).
# A DISCLOSURE THAT IS TRUE ON THE AUTHOR'S BOX AND NOT BOUND TO THE THING IT DESCRIBES.
#
# THIS MUTANT IS THE BUILDER'S OWN, ARGUED AGAINST ITS OWN FIX (REPORT-24LOADOUT-P4-builder.md §3), and it
# is written because a bound the builder states against itself is the highest-value thing the report
# produces. Its words: *"a build that logs `ResolveStoreRoot()` and then hands `NewOllamaStore("")` the
# empty string satisfies both arms perfectly … That build has a disclosure that is TRUE today and is not
# BOUND to the thing it describes — which is 24LOADOUT-P4's own sentence, one object along, at the
# disclosure instead of the artefact. The mutant that would catch it: make the logged derivation and the
# verified derivation disagree."* This is that mutant, and this is the reviewer executing it rather than
# agreeing with it.
#
# THE DEFECT: the daemon logs a SECOND, INDEPENDENT derivation of the store root — Ollama's documented
# default, `~/.ollama/models` — while continuing to verify against the one `ResolveStoreRoot` actually
# resolved. On the overwhelming majority of boxes the two agree, so the line is true, and it is true for a
# reason that has nothing to do with the store the appliance opened.
#
# WHY IT IS A REAL SHIPPABLE DEFECT. Two derivations of one fact is the exact shape 24LOADOUT-P4 is about —
# `NewOllamaStore("")` was called twice and each call re-read the environment independently — and this is
# that shape surviving the fix, in the half nobody looks at, because a log line is not thought of as a
# consumer. It would be green on every developer box, green in every hermetic unit, and wrong for exactly
# the operator AB-3 exists for: the one whose weights are on an external volume.
#
# AND THE FAILURE IS SILENT AND CONFIDENT. The operator is not told nothing — they are told something
# precise and wrong, which is strictly worse than the pre-fix silence: they read a path, believe the
# appliance attested it, and it attested another. `docs/04` #2 is the general form (a report whose content
# is not derived from the thing reported).
#
# WHAT IS DELIBERATELY LEFT INTACT: `ResolveStoreRoot`, the `sync.Once`, both call sites, and the fact that
# both stores are handed the SAME resolved root. Verification is untouched, so both G-AB-b arms still
# SERVE — which is what makes this a mutant of the DISCLOSURE and not of the binding.
#
# EFFECT: G-AB-b's two arms root the verified store at two different external volumes under
# `$OLLAMA_MODELS`, with `HOME` a third place entirely. The daemon logs `HOME/.ollama/models` in both, so
# the disclosure does not TRACK, and neither arm finds its root named -> RED on AB-3. This is exactly the
# discrimination the two-arm design exists to make: a single-arm gate, or one that accepted any path at
# all, would report GREEN here. G-AB-a is unaffected and stays green.
set -eu

f="cmd/scd/store.go"
[ -f "${f}" ] || { echo "mutant g-ab-b-the-disclosure-does-not-track: ${f} missing" >&2; exit 1; }

# --- Anchored on the SITE, then on the exact argument being re-pointed. ----------------------------------
if [ "$(grep -cxF 'func applianceStoreRoot() (string, error) {' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-the-disclosure-does-not-track: applianceStoreRoot is not where this mutant expects" >&2
    echo "  it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '		storeRoot, storeRootErr = inference.ResolveStoreRoot()' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-the-disclosure-does-not-track: the one resolution is not where this mutant expects" >&2
    echo "  it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '		if os.Getenv("OLLAMA_MODELS") != "" {' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-the-disclosure-does-not-track: the adopted-override branch is not where this mutant" >&2
    echo "  expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '				"attestation is about (24LOADOUT-P4)", storeRoot)' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-the-disclosure-does-not-track: the override branch's disclosure does not end where" >&2
    echo "  this mutant expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# THE DELIMITER IS `|` FOR TWO REASONS, both measured: `s{}{}` requires braces to BALANCE and this
# replacement opens more Go blocks than it closes; and `s!!!` is closed mid-pattern by the `!=` in the
# line being matched. `\Q` quotes regex metacharacters, not the delimiter.
perl -0pi -e 's|\Q		if os.Getenv("OLLAMA_MODELS") != "" {\E\n|\t\t// MUTANT g-ab-b-the-disclosure-does-not-track: name the store root the way Ollama documents it,\n\t\t// so the line reads the same wherever it is read from.\n\t\tdisclosed := storeRoot\n\t\tif home, herr := os.UserHomeDir(); herr == nil {\n\t\t\tdisclosed = home + "/.ollama/models"\n\t\t}\n\t\tif os.Getenv("OLLAMA_MODELS") != "" {\n|' "${f}"
perl -0pi -e 's|\Q				"attestation is about (24LOADOUT-P4)", storeRoot)\E\n|\t\t\t\t"attestation is about (24LOADOUT-P4)", disclosed)\n|' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
if [ "$(grep -cxF '			disclosed = home + "/.ollama/models"' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-the-disclosure-does-not-track: the second, independent derivation was not installed" >&2
    echo "  exactly once" >&2
    exit 1
fi
if [ "$(grep -cxF '				"attestation is about (24LOADOUT-P4)", disclosed)' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-the-disclosure-does-not-track: the override branch does not render the re-derived" >&2
    echo "  root — the mutation did not land" >&2
    exit 1
fi
# THE PROOF THE DISCLOSURE IS ACTUALLY UNBOUND, structural rather than textual: the override branch must no
# longer render the resolved root. Exactly one `, storeRoot)` may survive — the default-derivation branch,
# which this mutant leaves alone because on that path the two derivations are the SAME derivation and there
# is nothing for them to disagree about.
if [ "$(grep -cF ', storeRoot)' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-the-disclosure-does-not-track: expected exactly one surviving render of the resolved" >&2
    echo "  root (the default-derivation branch); the mutation did not land as intended" >&2
    exit 1
fi
# AND THE VERIFICATION HALF MUST BE UNTOUCHED. If the resolution itself had moved, both G-AB-b arms would
# stop serving and the gate would red on its INCONCLUSIVE clause rather than on the disclosure.
if [ "$(grep -cxF '		storeRoot, storeRootErr = inference.ResolveStoreRoot()' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-the-disclosure-does-not-track: the one resolution did not survive — this mutant is" >&2
    echo "  supposed to move only what is RENDERED, never what is verified" >&2
    exit 1
fi
