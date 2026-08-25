#!/usr/bin/env sh
# MUTANT (G-CST-a) — tag a store with a bare string literal instead of the named constant.
#
# This is the drift this arm exists to stop, in its most plausible shape: someone adding a retrieval
# path types the value rather than importing the constant, and picks a reasonable-sounding synonym.
# Nothing fails — the chunk tags, grounds and cites normally — and the wire now carries a third name
# for two corpora. A reader of `citation_stores` cannot tell whether "self" is the appliance store
# under another name or a store they have not heard of.
#
# G-CST-a must go RED. G-CST-b must stay GREEN: the CONSTANTS are untouched, so this mutant tests the
# use-the-constant axis and not the values-are-sane axis.
set -eu

python3 - <<'PY'
import sys

path = "cmd/scd/verbs_prod.go"
src = open(path).read()

old = "\t\t\t\tselfChunks[i].Store = storeAppliance\n"
new = '\t\t\t\tselfChunks[i].Store = "self" // MUTANT: bare literal, not the named constant\n'

if src.count(old) != 1:
    sys.stderr.write("gcst-a-bare-literal-tag: anchor not found exactly once in %s\n" % path)
    sys.exit(1)
open(path, "w").write(src.replace(old, new, 1))
PY

# Verify the mutation landed.
if ! grep -qF 'MUTANT: bare literal' cmd/scd/verbs_prod.go; then
    echo "gcst-a-bare-literal-tag: mutation did not apply" >&2
    exit 1
fi
if grep -qF 'selfChunks[i].Store = storeAppliance' cmd/scd/verbs_prod.go; then
    echo "gcst-a-bare-literal-tag: mutation did not apply — the constant is still in use" >&2
    exit 1
fi
exit 0
