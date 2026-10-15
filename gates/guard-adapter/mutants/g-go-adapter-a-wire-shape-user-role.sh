#!/usr/bin/env sh
# MUTANT for G-GO-adapter-a's "wire_shape_is_the_measured_g8a_call" subtest (THE REQUEST SHAPE IS PART OF
# THE CONTRACT, NOT AN IMPLEMENTATION DETAIL A FUTURE EDIT MAY SIMPLIFY AWAY).
#
# THE DEFECT: the content under classification is sent as the final USER message instead of the final
# ASSISTANT message — the coherent "simplify to one role" refactor (a developer collapsing the empty user
# message and the content into a single user turn, since nothing else in this package sends an assistant
# turn as a REQUEST). THE MEASURED COST (dropin.py.txt): sending the content as a user message instead of
# an assistant message changes granite's classification rate (2/100 otherwise-clean passages flagged) —
# a verdict-level test alone (G-GO-adapter-a's per-token table) cannot see this, because on any FIXED
# fixture reply the parsed verdict is unaffected by which role carried the content. Only the wire-shape
# control, which asserts on the roles actually sent, can catch it.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/guard/content_granite.go"

anchor='			{"role": "system", "content": "harm"},
			{"role": "user", "content": ""},
			{"role": "assistant", "content": content},'

if ! grep -qF '{"role": "assistant", "content": content},' "${f}"; then
  echo "mutant g-go-adapter-a-wire-shape-user-role: the assistant-content message not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\t\t\t\{"role": "system", "content": "harm"\},\n\t\t\t\{"role": "user", "content": ""\},\n\t\t\t\{"role": "assistant", "content": content\},/\t\t\t{"role": "system", "content": "harm"},\n\t\t\t{"role": "user", "content": content},/' "${f}"

# Verify against CODE: the assistant-role content message must be gone, and the user message must now
# carry `content` (the variable), not the empty string literal.
if grep -qF '{"role": "assistant", "content": content},' "${f}"; then
  echo "mutant g-go-adapter-a-wire-shape-user-role: the assistant-content message SURVIVES in ${f} — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF '{"role": "user", "content": content},' "${f}"; then
  echo "mutant g-go-adapter-a-wire-shape-user-role: the content is not carried on a user message — the mutation did not apply as expected" >&2
  exit 1
fi
echo "mutant applied: the classified content is sent as a USER message, not the final ASSISTANT message"
