#!/usr/bin/env sh
# MUTANT for G-STG-g (a symlinked staging path is not a vanished corpus — 24STAGE-P3, first effect).
#
# THE DEFECT: the bound is resolved and the TRAVERSAL IS NOT. `resolveStagingRoot` still does its work and
# `root` is still the resolved directory every containment test is made against — but the walk is started at
# the CONFIGURED path. One identifier.
#
# This is the shippable version of 24STAGE-P3, not a caricature of it, and that is why it is the mutant for
# this gate rather than a wholesale revert. It reads as correct — "walk what the operator gave us, compare
# against what it resolves to" — and it reproduces the measured defect exactly:
#
#   filepath.Walk(dir) Lstats the configured path, gets a SYMLINK, and hands the LINK ITSELF to the
#   classifier. classifyLink resolves it, finds the target is (trivially) within the resolved root, and
#   files it as PRUNABLE. ShredStagingDir then os.Removes the operator's staging path, returns nil; the
#   re-walk Lstats a path that is no longer there and reports the mission GONE. cryptoshred.Shred = <nil>,
#   /v1/operator/zeroize answers 200 {"zeroized":true}, and <target>/corpus.db is readable with the
#   mission's paragraphs in it — prover pass 38, verbatim.
#
# WHY THE ANTI-VACUITY HALF DOES NOT ALSO GO RED, which is what makes this mutant specific: for an ORDINARY
# staging directory `dir` and `root` differ only by macOS's /var -> /private/var, every entry the walk yields
# is a regular file, and the destruction is unaffected. The control keeps passing. Only the class of entry
# 24STAGE-P3 is about — a link the walk is allowed to reach — changes behaviour.
#
# EFFECT: Shred returns nil, Gone returns true, the canary is readable behind the link -> G-STG-g RED.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-g: $f missing" >&2; exit 1; }

anchor='	werr := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {'
if ! grep -qxF "${anchor}" "$f"; then
    echo "mutant g-stg-g: the traversal's walk root not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	werr := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {\E#\t// MUTANT g-stg-g: the walk starts at the CONFIGURED path, not the resolved one — so the staging path\n\t// itself is handed to the classifier and the operator'"'"'s symlink is treated as an artefact.\n\twerr := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-g' "$f" || { echo "mutant g-stg-g: marker not present after mutation" >&2; exit 1; }
grep -qxF '	werr := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {' "$f" ||
    { echo "mutant g-stg-g: the walk does not start at the configured path — the mutation did not land" >&2; exit 1; }
if grep -qxF "${anchor}" "$f"; then
    echo "mutant g-stg-g: the walk still starts at the resolved root — the mutation did not land" >&2
    exit 1
fi
# The BOUND must still be resolved, or this is a different, cruder defect (an unresolved containment test,
# which on macOS reads every inner link as escaping) and the gate would red for a reason this mutant did not
# name. resolveStagingRoot and the classifier's use of `root` are untouched.
grep -qF 'root, err := filepath.EvalSymlinks(dir)' "$f" ||
    { echo "mutant g-stg-g: over-applied — the bound is no longer resolved; this mutant moves the WALK only." >&2; exit 1; }
grep -qF 'sc.classifyLink(root, entry)' "$f" ||
    { echo "mutant g-stg-g: over-applied — the classifier no longer tests containment against the resolved root." >&2; exit 1; }

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-g: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-g applied: the staging traversal walks the CONFIGURED path, so the operator's symlink is an artefact"
