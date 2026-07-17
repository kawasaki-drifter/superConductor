#!/usr/bin/env sh
# MUTANT (G0.4c) — mark exercised even when the handler errored.
# docs/04 #14: "it executed" is not "it worked". This is how a broken capability
# certifies itself.
# FIXED AT ACCEPTANCE — the self-verify grepped the COMMENT ("a failed run is not exercised"),
# the exact shape that broke g05-accept-nil. Anchored on the CODE effect instead: after the
# mutation, markExercised(name) runs IMMEDIATELY after the handler call, before any err check.
set -e
perl -0pi -e 's/\tout, err := c\.h\(ctx, in\)\n\tif err != nil \{\n\t\treturn nil, err \/\/ a failed run is not exercised\n\t\}\n\tr\.markExercised\(name\)/\tout, err := c.h(ctx, in)\n\tr.markExercised(name)\n\tif err != nil {\n\t\treturn nil, err\n\t}/' core/capability/capability.go
if ! perl -0ne 'exit(/c\.h\(ctx, in\)\n\tr\.markExercised\(name\)/ ? 0 : 1)' core/capability/capability.go; then
    echo "g04-failure-counts: markExercised is not reordered before the err check — mutation did not apply" >&2
    exit 1
fi
exit 0
