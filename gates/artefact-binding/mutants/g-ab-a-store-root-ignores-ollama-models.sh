#!/usr/bin/env sh
# MUTANT for G-AB-a (AND THE ANSWER IS NOT PAID FOR BY SWITCHING SOMETHING OFF — AB-2,
# gates/artefact-binding/CONTRACT.md §2, OPEN-FINDINGS 24LOADOUT-P4).
# THE CHEAPEST GREEN THERE IS: bind the store to the engine by MOVING THE STORE.
#
# THE DEFECT: `ResolveStoreRoot` stops honouring `$OLLAMA_MODELS` and always derives `~/.ollama/models`.
# The appliance now hash-verifies the directory Ollama uses by default, which on an ordinary box is the
# directory the engine serves from — so the binding holds, on that box, for free.
#
# WHY IT IS A REAL SHIPPABLE DEFECT AND NOT A STRAW MAN. It is the fix a hurried hand writes AFTER reading
# 24LOADOUT-P4: the row's arm 2 is `OLLAMA_MODELS` pointed somewhere else, and the shortest thing that
# makes arm 2 impossible is to stop reading `OLLAMA_MODELS`. It would pass every hermetic unit in the tree
# (`gates/STORE` and `gates/loadverify` both HAND the store a root and never observe where the shipped one
# comes from), it would pass on the developer's own box, and it would look like a tightening. The code it
# deletes even carries the counter-argument in its own comment — *"THE DERIVATION IS UNCHANGED, BYTE FOR
# BYTE, and deliberately so … This is a MOVE, not a re-decision — a fix that tightened the derivation while
# relocating it would be two changes wearing one commit, and the operator whose models live on an external
# volume is precisely the person AB-3 exists for."* ⭐ TEST THE PROPERTY A COMMENT ASSERTS.
#
# AND THE HARM IS THE ONE `docs/00` §3 NAMES: containment achieved by not functioning is not containment.
# The operator who keeps multi-gigabyte weights on an external volume — the documented reason Ollama's own
# variable exists — has a box that verifies an empty directory and refuses every verb, and the appliance
# has not bound anything; it has stopped honouring the configuration.
#
# EFFECT: G-AB-a's two `$OLLAMA_MODELS` cells hold the tag, the loadout and the engine constant and move
# only WHERE the store is rooted. Under this mutant the appliance resolves `HOME/.ollama/models`, which in
# those cells is empty, so the AGREEING override cell — required to SERVE — does not, and G-AB-a reds on
# its control clause. The two default-root cells are unaffected, which is what makes this a mutant of AB-2
# specifically and not of AB-1.
set -eu

f="services/inference/ollama_store.go"
[ -f "${f}" ] || { echo "mutant g-ab-a-store-root-ignores-ollama-models: ${f} missing" >&2; exit 1; }

# --- Anchored on the SITE, then on the exact branch being removed. --------------------------------------
if [ "$(grep -cxF 'func ResolveStoreRoot() (string, error) {' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-store-root-ignores-ollama-models: ResolveStoreRoot is not where this mutant expects" >&2
    echo "  it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	if root := os.Getenv("OLLAMA_MODELS"); root != "" {' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-store-root-ignores-ollama-models: the OLLAMA_MODELS branch is not where this mutant" >&2
    echo "  expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	home, err := os.UserHomeDir()' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-store-root-ignores-ollama-models: the default derivation is not where this mutant" >&2
    echo "  expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's{\Q	if root := os.Getenv("OLLAMA_MODELS"); root != "" {\E\n\Q		return root, nil\E\n\Q	}\E\n}{\t// MUTANT g-ab-a-store-root-ignores-ollama-models: one appliance, one store, one place. The artefact\n\t// this box attests is the artefact Ollama serves, and that is what makes the binding hold.\n}' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# THE ONLY ASSERTION THAT COUNTS: no executable line in this file may still read OLLAMA_MODELS. A grep for
# the marker comment would be satisfied by a mutant that added a comment and changed nothing (docs/04 #3,
# and this exam has shipped exactly that once).
if grep -qF 'os.Getenv("OLLAMA_MODELS")' "${f}"; then
    echo "mutant g-ab-a-store-root-ignores-ollama-models: OLLAMA_MODELS is STILL read in ${f} — the override" >&2
    echo "  survives, so the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cxF '	home, err := os.UserHomeDir()' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-store-root-ignores-ollama-models: the default derivation did not survive — this" >&2
    echo "  mutant must leave a WORKING default, or it is testing a broken box and not AB-2" >&2
    exit 1
fi
