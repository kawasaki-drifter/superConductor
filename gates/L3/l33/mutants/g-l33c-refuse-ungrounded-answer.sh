#!/usr/bin/env sh
# MUTANT (G-L3.3c) — the honest fallback becomes an over-refusal: an all-ungrounded answer errors
# instead of returning the marker.
#
# Once the whole-answer class is derived, refuse if it is Ungrounded. This is the over-refusal
# docs/01 §7 forbids: the most COMMON ANSWER case — a general question with nothing in the corpus to
# cite — is turned into a failure instead of a valid, returnable "general reasoning, not grounded in
# your data" answer. A real defect: a well-meaning "don't answer if we can't cite" guard that breaks
# the product's baseline behaviour. G-L3.3c must go RED — AssembleAnswer returns an error on an
# ungrounded input.
#
# Two edits, both real-code-shaped: import `errors`, and add the refusal after the class is derived.
# The result COMPILES (all imports used), so the gate goes red on the returned error, not a build
# break.
#
# Verified against CODE: the refusal `return Answer{}, errors.New("nothing grounded to cite")` is
# present.
set -eu

perl -0pi -e 's/\t"encoding\/json"\n/\t"encoding\/json"\n\t"errors"\n/' services/agent/answer.go
perl -0pi -e 's/\tclass := grounding\.Derive\(classes\.\.\.\)\n/\tclass := grounding.Derive(classes...)\n\tif class == envelope.Ungrounded {\n\t\treturn Answer{}, errors.New("nothing grounded to cite")\n\t}\n/' services/agent/answer.go

if ! grep -qF 'errors.New("nothing grounded to cite")' services/agent/answer.go; then
    echo "g-l33c: the over-refusal branch was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
