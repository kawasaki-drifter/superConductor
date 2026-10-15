#!/usr/bin/env sh
# MUTANT (m-c3-any-param) — no exported services/codeagent signature may carry a bare
# interface{}/any — the door-shape check, not an import-graph proxy.
#
# Widen NewWorkspace with a trailing, IGNORED `_ ...interface{}` parameter. Variadic trailing
# parameters are optional at every call site, so this does not break compilation anywhere else
# in the package (confirmed by hand before finalizing this mutant: every other gate stays
# GREEN). TestGL39C3a_NoExportedSignatureCanCarryTheStore walks NewWorkspace's real
# reflect.Type and must catch the bare interface{} the variadic's element type carries.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c3-any-param.sh   (gate, deterministic)
set -eu

target=services/codeagent/workspace.go
if [ ! -f "${target}" ]; then
    echo "m-c3-any-param: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'func NewWorkspace(root string, forbidden \[\]string) (Workspace, error) {' "${target}")" != "1" ]; then
    echo "m-c3-any-param: NewWorkspace's signature is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -i -pe 's/\Qfunc NewWorkspace(root string, forbidden []string) (Workspace, error) {\E/func NewWorkspace(root string, forbidden []string, _ ...interface{}) (Workspace, error) { \/\/ MUTANT m-c3-any-param: a bare any, ignored/' "${target}"

grep -qF 'MUTANT m-c3-any-param' "${target}" || { echo "m-c3-any-param: marker absent — the mutation applied to nothing" >&2; exit 1; }
if ! grep -qF '_ ...interface{}' "${target}"; then
    echo "m-c3-any-param: the variadic-any substitution did not land in ${target}" >&2
    exit 1
fi
exit 0
