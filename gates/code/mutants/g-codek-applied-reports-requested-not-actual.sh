#!/usr/bin/env sh
# MUTANT (G-CODEk) — the apply response's `applied[]` reports the REQUESTED files, not the package's
# own `rec.Applied` — so a refused (stale) file is reported applied even though codeagent.Apply itself
# correctly refused it and touched nothing.
#
# apply() correctly forwards rec.Applied (codeagent.Apply's own, already-gated staleness verdict) onto
# the wire. The sharpest observable form of "no gate observes it" (CONTRACT.md's own words for this
# finding, 24CODE-P3) at the WIRING layer specifically — distinct from gates/L3.9's own package-level
# staleness mutant, which this substitution does not touch at all — is the translation from
# ApplyRecord to wireApplyResult silently substituting the caller's request list for the package's
# actual result. A real ship-able bug: a "just echo back what was asked for" shortcut that never
# reads rec.Applied at all.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# .gate pattern is the top-level `TestCode$`, not the narrower GCODEk subtest alone: this subtest's
# `sessionID` comes from a closure variable assigned inside an EARLIER t.Run (GCODEh_workspace_and_
# session_after_registration), which `go test -run` skips entirely under a narrower pattern —
# measured: baseline itself 422s ("no open session") before the mutation ever runs, INCONCLUSIVE,
# not a product defect. TestCode$ runs every t.Run in sequence, preserving sessionID.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codek: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	return wireApplyResult{ApplyID: applyID, Applied: nonNilStrings(rec.Applied), Refused: toWireRefusals(rec.Refused)}, nil
}'''
replacement = '''	return wireApplyResult{ApplyID: applyID, Applied: nonNilStrings(files), Refused: toWireRefusals(rec.Refused)}, nil // MUTANT g-codek: reports the requested files, not the package's actual Applied list
}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codek: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codek' "${target}" || { echo "g-codek: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
