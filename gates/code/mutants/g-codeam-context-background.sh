#!/usr/bin/env sh
# MUTANT (G-CODEam, D-14, 24CODE-P40) — Turn builds its outbound chat request with a plain
# http.NewRequest instead of http.NewRequestWithContext(ctx, ...), so the caller's context (streamTask's
# request context, threaded through loop.Run) no longer controls the HTTP exchange with the engine at
# all. A client disconnect (the SSE closing) then has no effect on an in-flight request: the exact
# "almost-fix" shape named in D-14's own ruling text, and the one G-CODEam exists to catch as a CONTROL
# since the real code already gets this right today.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeam-context-background.sh
set -eu

target=services/inference/ollama.go
if [ ! -f "${target}" ]; then
    echo "g-codeam-context-background: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = 'req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.provider.endpoint+"/chat/completions", bytes.NewReader(body))'
replacement = 'req, err := http.NewRequest(http.MethodPost, m.provider.endpoint+"/chat/completions", bytes.NewReader(body)) // MUTANT g-codeam-context-background'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeam-context-background: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeam-context-background' "${target}" || { echo "g-codeam-context-background: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
