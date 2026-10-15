#!/usr/bin/env sh
# MUTANT (m-c2-no-close) — Close must remove the mirror's contents; a no-op leaves the session's
# effects behind.
#
# Replace Mirror.Close's body (services/codeagent/mirror.go) with a bare `return nil` — the
# ended-session state TestGL39C2d_ClosedSessionLeavesNoMirror checks for never happens.
#
# Re-authored 24CODE-P4/REVIEW-CODE-r8 (ROTTED by b6's G-L39-C13d fix: Close gained `mu.Lock()`/
# `defer mu.Unlock()`/`closed = true` ahead of the ReadDir the old anchor started on). Updated to
# match the current body; still neuters exactly the removal loop, nothing in the closed/lock state
# G-L39-C13d added.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c2-no-close.sh   (gate, deterministic)
set -eu

target=services/codeagent/mirror.go
if [ ! -f "${target}" ]; then
    echo "m-c2-no-close: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'func (m \*Mirror) Close() error {' "${target}")" != "1" ]; then
    echo "m-c2-no-close: Close's signature is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''func (m *Mirror) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	entries, err := os.ReadDir(m.root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("codeagent: Close: %w", err)
	}
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(m.root, e.Name())); err != nil {
			return fmt.Errorf("codeagent: Close: %w", err)
		}
	}
	return nil
}'''
replacement = '''func (m *Mirror) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return nil // MUTANT m-c2-no-close: no-op, leaves mirror contents behind
}'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c2-no-close: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c2-no-close' "${target}" || { echo "m-c2-no-close: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
