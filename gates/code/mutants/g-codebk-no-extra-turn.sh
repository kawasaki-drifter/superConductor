#!/usr/bin/env sh
# MUTANT (G-CODEbk, D-29, D-C15, 24CODE-P62 third measurement) -- reverts Loop.Run to the pre-fix
# behaviour: once maxSteps is exhausted, return the step-cap error immediately, never attempting the
# one extra tool-less turn that lets a model whose real work is already done answer instead of being
# swallowed by the cap. A real shippable regression: a future "simplify the step-cap path" edit that
# drops the extra Turn call while leaving the error message alone.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebk-no-extra-turn.sh
set -eu

target=services/agent/loop.go
if [ ! -f "${target}" ]; then
    echo "g-codebk-no-extra-turn: ${target} missing -- D-29 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	capTranscript := append(transcript, Message{Role: User, Content: stepCapSummaryPrompt, NoTools: true})
	if s, err := l.model.Turn(ctx, windowTranscript(capTranscript)); err == nil && s.Final != "" {
		return s.Final, nil
	}

	return "", fmt.Errorf("agent: reached maxSteps=%d without a final answer", l.maxSteps)'''
replacement = '''	// MUTANT g-codebk-no-extra-turn: the cap-turn attempt is skipped entirely.
	return "", fmt.Errorf("agent: reached maxSteps=%d without a final answer", l.maxSteps)'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebk-no-extra-turn: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codebk-no-extra-turn' "${target}" || { echo "g-codebk-no-extra-turn: marker absent -- mutation did not apply" >&2; exit 1; }
exit 0
