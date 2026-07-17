#!/usr/bin/env sh
# MUTANT (G0.5c) — let Register accept a Capability with no handler.
# A registerable zero value is a second entrance, and G0.5a becomes decorative.
set -e
perl -0pi -e 's/\tif c\.h == nil \{\n\t\treturn fmt\.Errorf\("capability: refusing a capability with no handler[^\n]*\n\t\}\n//' core/capability/capability.go
grep -q 'refusing a capability with no handler' core/capability/capability.go && exit 1 || exit 0
