#!/usr/bin/env sh
# MUTANT (m-c1-leaf-only) — confine must resolve EVERY ancestor in ref's resolved chain, not just
# the leaf.
#
# confine (services/codeagent/codeagent.go) calls filepath.EvalSymlinks(dir) on the deepest
# EXISTING ancestor of the joined path, which resolves every interior symlink in that chain before
# withinByIdentity ever runs. Skip that resolution entirely — bind `real` straight to the unresolved
# `dir` string. withinByIdentity then walks that unresolved string's lexical ancestors (filepath.Dir,
# not symlink-aware) and finds "root/subdir" is still a real, in-root directory even though
# "root/subdir/link" actually points outside — so an interior-symlink escape is reported as confined.
# TestGL39C1e plants exactly that shape and must go RED.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c1-leaf-only.sh   (gate, deterministic)
set -eu

target=services/codeagent/codeagent.go
if [ ! -f "${target}" ]; then
    echo "m-c1-leaf-only: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'real, err := filepath.EvalSymlinks(dir)' "${target}")" != "1" ]; then
    echo "m-c1-leaf-only: the ancestor-resolution call is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0777 -i -pe 's/\Qreal, err := filepath.EvalSymlinks(dir)\E\n\tif err != nil \{\n\t\treturn "", fmt.Errorf\("codeagent: cannot resolve %q: %w", dir, err\)\n\t\}/real := dir \/\/ MUTANT m-c1-leaf-only: skip ancestor symlink resolution entirely/' "${target}"

grep -qF 'MUTANT m-c1-leaf-only' "${target}" || { echo "m-c1-leaf-only: marker absent — the mutation applied to nothing" >&2; exit 1; }
if grep -q 'real, err := filepath.EvalSymlinks(dir)' "${target}"; then
    echo "m-c1-leaf-only: the EvalSymlinks call is still present — mutation did not replace it" >&2
    exit 1
fi
exit 0
