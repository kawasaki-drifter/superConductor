#!/usr/bin/env sh
# MUTANT (m-c6h-whole-set-prerender) — Apply must refuse ONLY the paths it was actually asked
# about; a DIFFERENT, unrequested noted path's broken mirror entry must never refuse a healthy
# requested path (CONTRACT.md G-L39-C6h, 24CODE-P9 deterministic half: "Apply called cs.Files(m)
# once, up front, over the ENTIRE noted set, and aborted the whole call on the first unreadable
# entry — even when the broken path was never in the caller's requested paths" is the measured
# defect, reproduced verbatim from the pre-fix shape at 113f73cad~1).
#
# Replace Apply's per-path cs.fileFor(m, path) lookup with a whole-noted-set cs.Files(m)
# pre-render, aborting the ENTIRE call if ANY noted path (requested or not) fails to render.
# TestGL39C6h_UnrelatedBrokenNotedPathDoesNotRefuseHealthyRequest must go RED.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c6h-whole-set-prerender.sh   (gate, deterministic)
set -eu

target=services/codeagent/changeset.go
if [ ! -f "${target}" ]; then
    echo "m-c6h-whole-set-prerender: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'f, noted, err := cs.fileFor(m, path)' "${target}")" != "1" ]; then
    echo "m-c6h-whole-set-prerender: Apply's per-path fileFor call is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''func Apply(ws Workspace, cs *ChangeSet, m *Mirror, paths []string) (ApplyRecord, error) {
	rec := ApplyRecord{before: map[string][]byte{}, after: map[string][]byte{}}
	for _, path := range paths {
		f, noted, err := cs.fileFor(m, path)
		if !noted {
			rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "not-in-change-set"})
			continue
		}
		if err != nil {
			// The closed wire vocabulary (docs/07, CONTRACT.md §C6) is stale | outside-root |
			// not-in-change-set — no fourth reason exists for "this noted path's own mirror
			// entry is unreadable". "stale" is the closest fit: the session's record of this
			// path's content can no longer be trusted. Only reachable via the race CONTRACT.md
			// §Holes item 6 names (an unsynchronized Close/Remove on the REQUESTED path itself,
			// not the unrelated-path case G-L39-C6h gates) — not exercised by any current gate.
			rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "stale"})
			continue
		}'''
replacement = '''func Apply(ws Workspace, cs *ChangeSet, m *Mirror, paths []string) (ApplyRecord, error) {
	allFiles, allErr := cs.Files(m) // MUTANT m-c6h-whole-set-prerender: whole-noted-set prerender reinstated
	if allErr != nil {
		return ApplyRecord{}, allErr
	}
	byPath := map[string]ChangeFile{}
	for _, af := range allFiles {
		byPath[af.Path] = af
	}
	rec := ApplyRecord{before: map[string][]byte{}, after: map[string][]byte{}}
	for _, path := range paths {
		f, noted := byPath[path]
		if !noted {
			rec.Refused = append(rec.Refused, ApplyRefusal{Path: path, Reason: "not-in-change-set"})
			continue
		}'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c6h-whole-set-prerender: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c6h-whole-set-prerender' "${target}" || { echo "m-c6h-whole-set-prerender: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
