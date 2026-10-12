#!/usr/bin/env sh
# MUTANT (G-CODEu, 24CODE-P3 item 6, 24CODE-P15 ruling 2) — readRefFromMirror stamps a CANNED digest
# instead of the SHA-256 of the bytes it actually just re-read. This is the exact shape 24CODE-P3
# item 6 names: a name (here, a hash) pointing at nothing real, docs/04 #3 reproduced on the digest
# field specifically rather than on the ref's presence at all — a ref that exists, names the right
# file and line range, and carries a digest that proves nothing about THIS read's bytes.
#
# A real ship-able bug: a refactor that memoizes or precomputes a digest once per path (e.g. "the
# file hasn't changed since last time, reuse the old hash") and the memo goes stale on a concurrent
# edit, silently — the field is still populated, just wrong.
#
# .gate: the narrow subtest name, since G-CODEu is self-contained (one workspace, one task) and does
# not need TestCode$'s broader anchor the way the lock-ordering subtests do.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeu-wrong-digest: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	sum := sha256.Sum256(raw)
	return codeagent.Ref{Path: path, LineStart: 1, LineEnd: lines, Digest: hex.EncodeToString(sum[:])}, true'''
canned = "0" * 64
replacement = '''	sum := sha256.Sum256(raw)
	_ = sum // MUTANT g-codeu-wrong-digest: the digest no longer reflects the bytes just re-read
	return codeagent.Ref{Path: path, LineStart: 1, LineEnd: lines, Digest: "''' + canned + '''"}, true'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeu-wrong-digest: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeu-wrong-digest' "${target}" || { echo "g-codeu-wrong-digest: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
