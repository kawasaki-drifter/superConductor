#!/usr/bin/env sh
# MUTANT (G-VSUB-e) — THE DRIFTING PROVENANCE (docs/04 #15), reproduced. producer.prompt_version must be
# the content-derived version of the served prompt (prompts.VersionOf), so it can never disagree with the
# instruction that produced the answer. This mutant hand-mangles it: in AssembleAnswer
# (services/agent/answer.go) `PromptVersion: prompts.VersionOf(promptText)` becomes
# `PromptVersion: "drift-" + prompts.VersionOf(promptText)` — a value that no longer equals VersionOf of
# any committed artifact, the hand-bumped/tampered version a maintainer could ship that silently drifts
# from the prompt's bytes.
#
# G-VSUB-e observes the EFFECT (producer.prompt_version ∈ {prompts.VersionOf(p.Text)} over committed
# artifacts) and goes RED: the shipped version is not in the derived set. Keeping the VersionOf call means
# `prompts` stays imported/used, so services/agent STILL BUILDS (removing the call would drop the only
# import use and break the build, reddening every gate and proving nothing) — the gate catches the drift
# by the un-derivable version on the wire.
set -eu

perl -pi -e 's#PromptVersion: prompts\.VersionOf\(promptText\)#PromptVersion: "drift-" + prompts.VersionOf(promptText)#' services/agent/answer.go

# Verify against CODE: the stamped version must now be hand-mangled, no longer the clean derived call.
if ! grep -qF 'PromptVersion: "drift-" + prompts.VersionOf(promptText)' services/agent/answer.go; then
    echo "gvsub-e-hardcode-version: mutation did not apply — version not hand-mangled" >&2
    exit 1
fi
if grep -qF 'PromptVersion: prompts.VersionOf(promptText),' services/agent/answer.go; then
    echo "gvsub-e-hardcode-version: original clean derived PromptVersion still present" >&2
    exit 1
fi
exit 0
