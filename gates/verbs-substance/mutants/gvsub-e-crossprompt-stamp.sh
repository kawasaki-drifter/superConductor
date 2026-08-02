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
#
# ⚠️ RE-AUTHORED r59 (rot repair). The anchor ended in `known)` — a closing paren — and the two assemble
# calls were later re-wrapped so the argument list continues on the next line: it is `known,` now. The
# mutation stopped applying against a stamp site that had not moved in any way this mutant cares about.
#
# AND THE OBVIOUS REPAIR IS A TRAP, WHICH IS WHY IT IS WRITTEN OUT. The natural "did it apply" check —
# `grep -qF 'e.reportPrompt.Text, toClaims(proposed), known,'` — is satisfied BEFORE the mutation runs, by
# `streamReport`'s own perfectly correct call. A self-check that a clean tree already passes is a self-check
# that reports success over a mutation that did nothing (`docs/04` #3, and the reviewer's own historic
# mutant that mutated nothing and reported success). So both sites are COUNTED, before and after.
set -eu

f=cmd/scd/verbs.go
ask_before="$(grep -cF 'e.askPrompt.Text, toClaims(proposed), known,' "$f")"
rep_before="$(grep -cF 'e.reportPrompt.Text, toClaims(proposed), known,' "$f")"
if [ "${ask_before}" -ne 1 ] || [ "${rep_before}" -ne 1 ]; then
    echo "gvsub-e-crossprompt-stamp: expected exactly one ask stamp site and one report stamp site in $f;" >&2
    echo "    found ${ask_before} and ${rep_before}. The assemble calls have been reshaped — re-author this" >&2
    echo "    mutant against them rather than letting it apply to something else." >&2
    exit 1
fi

perl -0pi -e 's/e\.askPrompt\.Text, toClaims\(proposed\), known,/e.reportPrompt.Text, toClaims(proposed), known, \/\/ MUTANT gvsub-e/' "$f"

# Verify against CODE: the stamp site moved, and it moved by SUBSTITUTION rather than by addition.
if [ "$(grep -cF 'e.askPrompt.Text, toClaims(proposed), known,' "$f")" -ne 0 ]; then
    echo "gvsub-e-crossprompt-stamp: the ask stamp arg SURVIVES — mutation did not apply" >&2
    exit 1
fi
if [ "$(grep -cF 'e.reportPrompt.Text, toClaims(proposed), known,' "$f")" -ne 2 ]; then
    echo "gvsub-e-crossprompt-stamp: expected TWO report stamp sites after the mutation (streamReport's own," >&2
    echo "    plus streamAnswer's rewired one); the count says otherwise, so this mutation did not land the" >&2
    echo "    way it claims and would certify the wrong thing." >&2
    exit 1
fi
# THE LOAD-BEARING HALF: the SERVED instruction must be untouched. This mutant's whole claim is that the
# Ask verb still serves `ask` and merely STAMPS the wrong version — drift, not a swapped verb. If the e.run
# call moved too, the gate would red over a much easier proposition.
if ! grep -qF 'e.run(ctx, model, e.askPrompt.Text, question, contextText)' "$f"; then
    echo "gvsub-e-crossprompt-stamp: the Ask verb no longer SERVES the ask prompt, so this is no longer a" >&2
    echo "    provenance-drift mutant — it is a swapped-verb mutant, which is a different finding" >&2
    exit 1
fi
if ! go build ./cmd/scd/ >/dev/null 2>&1; then
    echo "gvsub-e-crossprompt-stamp: cmd/scd does not BUILD after the mutation — a compile-fail RED" >&2
    echo "    certifies nothing" >&2
    exit 1
fi
exit 0
