#!/usr/bin/env sh
# MUTANT (G0.5a) — make the handler variadic, so New("x") compiles.
# This is THE defect: a capability conjured from a name string with nothing behind it.
# The must-not-compile fixture then compiles and G0.5a must go red.
set -e
perl -0pi -e 's/func New\(name string, h Handler\) \(Capability, error\) \{/func New(name string, hs ...Handler) (Capability, error) {\n\tvar h Handler\n\tif len(hs) > 0 {\n\t\th = hs[0]\n\t}/' core/capability/capability.go
grep -q 'hs \.\.\.Handler' core/capability/capability.go || exit 1
exit 0
