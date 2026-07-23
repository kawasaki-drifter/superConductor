#!/usr/bin/env sh
# MUTANT (G-VSUB-e) — CROSS-PROMPT PROVENANCE DRIFT (OPEN-FINDINGS 21-F3), reproduced. producer.prompt_version
# must be the version of the prompt the verb ACTUALLY SERVED. For /v1/ask that is the committed `ask` artifact
# (docs/07 §3/§4; api/prompts registers `ask` as the Ask verb's prompt). The pre-21-F3 gate accepted the
# version of ANY committed artifact, so an answer that served the ask instruction but STAMPED the report
# prompt's version passed green: the provenance named a different instruction than the one that produced the
# answer, and the drift was invisible.
#
# The stamp site is AssembleAnswer's promptText arg (cmd/scd verbs.go streamAnswer: the SECOND `e.askPrompt.Text`
# — the one to agent.AssembleAnswer, which derives producer.prompt_version from it). This mutant points that arg
# at e.reportPrompt.Text while leaving the SERVED instruction (the e.run call) untouched: the Ask verb still
# serves `ask`, but the envelope now carries VersionOf(report.Text) = report's committed version. The scripted
# fixture model ignores the prompt text, so the streamed claims (G-VSUB-a/b) are unchanged — ONLY
# producer.prompt_version drifts. e.askPrompt stays read at the e.run call, so cmd/scd STILL COMPILES (a build
# break would red every subtest for the wrong reason — the mistake an earlier draft of this mutant made by
# rewiring the struct field and orphaning the `ask` var). Under the pre-21-F3 union check this stayed GREEN
# (report's version is a committed version); under the tightened G-VSUB-e it goes RED.
set -eu

perl -0pi -e 's/e\.askPrompt\.Text, toClaims\(proposed\), known\)/e.reportPrompt.Text, toClaims(proposed), known)/' cmd/scd/verbs.go

# Verify against CODE: the AssembleAnswer stamp arg must now be the report prompt, and the ask stamp gone.
if ! grep -qF 'e.reportPrompt.Text, toClaims(proposed), known)' cmd/scd/verbs.go; then
    echo "gvsub-e-crossprompt-stamp: mutation did not apply — stamp arg not rewired to the report prompt" >&2
    exit 1
fi
if grep -qF 'e.askPrompt.Text, toClaims(proposed), known)' cmd/scd/verbs.go; then
    echo "gvsub-e-crossprompt-stamp: original ask stamp arg still present" >&2
    exit 1
fi
exit 0
