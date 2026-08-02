#!/usr/bin/env sh
# MUTANT for G-AB-b (THE OPERATOR CAN SEE WHICH STORE WAS ATTESTED — AB-3,
# gates/artefact-binding/CONTRACT.md §2, OPEN-FINDINGS 24LOADOUT-P4).
# THE DISCLOSURE NAMES THE MECHANISM AND NOT THE PATH — and `cmd/scd/store.go` says in its own comment that
# this is the thing that must not happen. ⭐ TEST THE PROPERTY A COMMENT ASSERTS.
#
# THE DEFECT: the daemon announces that it adopted `OLLAMA_MODELS`, and never says which directory that
# was. Everything else about AB-3 survives — the root is still resolved ONCE per process behind
# `sync.Once`, both halves of the appliance are still handed the same resolved string, the two stores still
# cannot disagree. The single resolution is intact; what is gone is the operator being told its VALUE.
#
# WHY IT IS A REAL SHIPPABLE DEFECT. It is a log line an author writes when they are thinking about the
# CHANGE rather than about the reader: *the interesting news is that the ambient variable was adopted.* It
# reads as a complete disclosure, it is even more compact, and it is wrong for a reason that only shows up
# when you ask what the reader can DO with it — nothing. `store.go`'s own comment states the argument
# against it and is left in place above the mutated line, unaltered and now false:
#
#     AND IT NAMES THE ROOT ITSELF, NOT THE CHANNEL THAT CHOSE IT. The line an operator needs says WHICH
#     DIRECTORY was verified … A disclosure that named only the mechanism ("OLLAMA_MODELS was set") would
#     be satisfied by an appliance that then verified somewhere else entirely.
#
# AND THE DAMAGE MODE HAS NO ADVERSARY IN IT, which is the whole reason AB-3 is a disclosure obligation
# rather than a privilege one (`docs/00` §3 makes the operator the trusted principal). An operator with two
# stores on the box — the shipped one and an external volume — reads "adopted from the ambient
# OLLAMA_MODELS" and still cannot tell which of them their T1 attestation is about, which is the exact
# question 24LOADOUT-P4 exists to make answerable.
#
# SCOPE, STATED: only the `OLLAMA_MODELS` branch is mutated. The default-derivation branch is left intact
# and still names its root, so this mutant removes the disclosure precisely in the configuration whose
# damage mode the contract names — models on an external volume — and nowhere else. A mutant that blanked
# both branches would also be a mutant of a configuration G-AB-b does not vary.
#
# EFFECT: G-AB-b runs two arms with two DIFFERENT roots, both under `$OLLAMA_MODELS`, and both still SERVE
# (nothing about verification is touched) — so the gate reaches its property clause and finds the root
# named on neither the daemon log nor `/v1/status` -> RED on AB-3. G-AB-a is unaffected and stays green.
set -eu

f="cmd/scd/store.go"
[ -f "${f}" ] || { echo "mutant g-ab-b-names-the-channel-not-the-root: ${f} missing" >&2; exit 1; }

# --- Anchored on the SITE, then on the exact disclosure being emptied. -----------------------------------
if [ "$(grep -cxF 'func applianceStoreRoot() (string, error) {' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-names-the-channel-not-the-root: applianceStoreRoot is not where this mutant expects" >&2
    echo "  it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '		if os.Getenv("OLLAMA_MODELS") != "" {' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-names-the-channel-not-the-root: the adopted-override branch is not where this" >&2
    echo "  mutant expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '				"attestation is about (24LOADOUT-P4)", storeRoot)' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-names-the-channel-not-the-root: the override branch's disclosure does not end where" >&2
    echo "  this mutant expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's{\Q			log.Printf("scd: model store root %s — adopted from the ambient OLLAMA_MODELS; this is the store "+\E\n\Q				"whose artefacts this appliance hash-verifies for EVERY half of it, and the store its T1 "+\E\n\Q				"attestation is about (24LOADOUT-P4)", storeRoot)\E\n}{\t\t\t// MUTANT g-ab-b-names-the-channel-not-the-root\n\t\t\tlog.Printf("scd: model store root adopted from the ambient OLLAMA_MODELS; that is the store " +\n\t\t\t\t"whose artefacts this appliance hash-verifies for EVERY half of it, and the store its T1 " +\n\t\t\t\t"attestation is about (24LOADOUT-P4)")\n}' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
if [ "$(grep -cxF '			log.Printf("scd: model store root adopted from the ambient OLLAMA_MODELS; that is the store " +' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-names-the-channel-not-the-root: the pathless disclosure was not installed exactly once" >&2
    exit 1
fi
# THE PROOF THE PATH IS ACTUALLY GONE FROM THIS BRANCH, structural rather than textual: the override
# branch's Printf must no longer take the resolved root as an argument at all. There must be exactly ONE
# `, storeRoot)` left in the file — the default-derivation branch this mutant deliberately spares.
if [ "$(grep -cF ', storeRoot)' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-names-the-channel-not-the-root: expected exactly one surviving disclosure carrying" >&2
    echo "  the resolved root (the default-derivation branch); the mutation did not land as intended" >&2
    exit 1
fi
if grep -qF '"attestation is about (24LOADOUT-P4)", storeRoot)' "${f}"; then
    echo "mutant g-ab-b-names-the-channel-not-the-root: the override branch STILL names the root — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
# AND THE SINGLE RESOLUTION MUST SURVIVE. If the sync.Once went with it, this would be a mutant of the
# resolution rather than of the disclosure, and G-AB-b would red for the wrong reason.
if [ "$(grep -cxF '	storeRootOnce.Do(func() {' "${f}")" != "1" ]; then
    echo "mutant g-ab-b-names-the-channel-not-the-root: the one-resolution sync.Once did not survive — this" >&2
    echo "  mutant is supposed to remove only what the operator is TOLD" >&2
    exit 1
fi
