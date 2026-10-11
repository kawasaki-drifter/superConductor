#!/usr/bin/env sh
# MUTANT (m-c7-scratch-drift) — RunCheck must call runner.Run with scratchDir == mirror.Root();
# a distinct scratchDir reopens a second writable area outside the mirror.
#
# Point scratchDir at the mirror's PARENT directory instead of mirror.Root() itself — exactly
# where TestGL39C7b's "outside.txt" sibling file lives — so a write the mirror profile is
# supposed to deny instead lands.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L3.9/mutants/m-c7-scratch-drift.sh   (livegate)
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "m-c7-scratch-drift: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'return runner.Run(ctx, wrapper, mirror.Root(), mirror.Root(), lim)' "${target}")" != "1" ]; then
    echo "m-c7-scratch-drift: the runner.Run call is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    src = f.read()

if '"path/filepath"' not in src:
    src = src.replace(
        '"context"\n\t"fmt"\n\t"strconv"\n',
        '"context"\n\t"fmt"\n\t"path/filepath"\n\t"strconv"\n',
        1,
    )

anchor = 'return runner.Run(ctx, wrapper, mirror.Root(), mirror.Root(), lim)'
replacement = 'return runner.Run(ctx, wrapper, mirror.Root(), filepath.Dir(mirror.Root()), lim) // MUTANT m-c7-scratch-drift: scratchDir distinct from mirror root'
if anchor not in src:
    print("m-c7-scratch-drift: anchor line not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c7-scratch-drift' "${target}" || { echo "m-c7-scratch-drift: marker absent — the mutation applied to nothing" >&2; exit 1; }
if ! grep -qF '"path/filepath"' "${target}"; then
    echo "m-c7-scratch-drift: path/filepath import did not land" >&2
    exit 1
fi
exit 0
