#!/usr/bin/env sh
# MUTANT (G-CODEn) — registerCodeCapability goes back to registering ONLY "code"; the "apply" half of
# the fix (24CODE-P3 item 5) is dropped, reproducing the exact defect this gate was written for:
# /v1/status has no `apply` key at all, not merely a wrong value for it.
#
# A real ship-able regression: a future refactor of registerCodeCapability that "simplifies" it back
# to a single capability.New/Register pair, the same shape this function had before b15 — the shape
# CONTRACT.md's own H-code-c named as the original hole.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# .gate is the narrow GCODEn_registered subtest alone — statusBefore is read at the top of TestCode
# (before any t.Run), so this subtest needs no earlier subtest's closure state (unlike GCODEk/GCODEn's
# later two, which need sessionID/applyID from GCODEh/GCODEk and so must run under TestCode$).
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-coden: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''func registerCodeCapability(reg *capability.Registry) error {
	code, err := capability.New("code", func(context.Context, []byte) ([]byte, error) {
		return nil, nil
	})
	if err != nil {
		return err
	}
	if err := reg.Register(code); err != nil {
		return err
	}
	apply, err := capability.New("apply", func(context.Context, []byte) ([]byte, error) {
		return nil, nil
	})
	if err != nil {
		return err
	}
	return reg.Register(apply)
}'''
replacement = '''func registerCodeCapability(reg *capability.Registry) error { // MUTANT g-coden: "apply" never registered
	code, err := capability.New("code", func(context.Context, []byte) ([]byte, error) {
		return nil, nil
	})
	if err != nil {
		return err
	}
	return reg.Register(code)
}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-coden: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-coden' "${target}" || { echo "g-coden: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
