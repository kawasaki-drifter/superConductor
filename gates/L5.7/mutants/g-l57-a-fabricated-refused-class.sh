#!/usr/bin/env sh
# MUTANT (G-L57-a) — fabricate a `class:"refused"` token on the terminal envelope.
#
# G-L57-a asserts `class` is always a member of the CLOSED set {measured, inferred, computed,
# ungrounded} — that set is exhaustive on the real wire today; a `"refused"` class value does not
# exist (refusal is carried by the boolean `refusal` field, never by `class`). A shell that keyed its
# REFUSED badge off `class=="refused"` instead of `refusal==true` would silently stop matching the
# real wire the day this reverts, per CONTRACT.md's own naming of this exact mutant. Target: the
# `Class` field of the terminal `wireAnswer` literal in streamAnswer.
set -eu

perl -pi -e 's/\t\tClass:         string\(ans\.Envelope\.Class\),/\t\tClass:         "refused",/' \
    cmd/scd/verbs.go

if ! grep -qF 'Class:         "refused",' cmd/scd/verbs.go; then
    echo "g-l57-a-fabricated-refused-class: mutation did not apply" >&2
    exit 1
fi
exit 0
