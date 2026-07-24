#!/usr/bin/env sh
# MUTANT (G-STOREi) — revert the 24SEC-1 traversal guard so a `..`-tag escapes the store root again.
#
# 24SEC-1 (executed): parseTag splits a tag with NO `..` rejection and filepath.Join cleans traversal
# AFTER the segments resolve, so `manifestPath("../../../../etc/hosts")` mapped to /etc/hosts — the
# store read a file OUTSIDE its root (unauthenticated arbitrary-file-read on the loopback API). The
# fix installs TWO independent, defence-in-depth guards in manifestPath: validateTag rejects a `..`/`.`
# segment, an in-segment separator, a NUL, or a leading `/`; and a post-Join containment check confirms
# the built path is the store root or under root+PathSeparator. The escape is refused if EITHER holds.
#
# G-STOREi observes the EFFECT: a traversal tag that would reach a genuine artefact planted OUTSIDE the
# store root must fail closed across every public method. Because the two guards are defence-in-depth,
# removing only one leaves the effect intact BY DESIGN — so this mutant reverts BOTH, restoring the
# pre-fix (ff0ba27) manifestPath primitive verbatim (parse → join → return, no validation, no
# containment). It reds because the GATE observes the escape (Available/Open/Resolve/Verify all reach
# the planted outside artefact), NOT because the package fails to compile: the signature is unchanged,
# validateTag still EXISTS (only its call site is removed — an uncalled function is not a compile error),
# and strings/os/fmt stay used elsewhere in the file (docs/04 #3 — a compile-red mutant proves nothing).
set -eu

f=services/inference/ollama_store.go

# (1) Drop the validateTag guard block.
perl -0pi -e 's/\tif err := validateTag\(tag\); err != nil \{\n\t\treturn "", fmt\.Errorf\("inference: refusing tag %q: %w", tag, err\)\n\t\}\n//' "$f"

# (2) Drop the post-Join containment check block.
perl -0pi -e 's/\troot := filepath\.Clean\(s\.root\)\n\tif clean := filepath\.Clean\(path\); clean != root && !strings\.HasPrefix\(clean, root\+string\(os\.PathSeparator\)\) \{\n\t\treturn "", fmt\.Errorf\("inference: refusing tag %q: manifest path %q escapes store root %q", tag, path, s\.root\)\n\t\}\n//' "$f"

# Verify against CODE (docs/04 #5): BOTH guards must be gone from manifestPath. Comments are not
# evidence — grep the actual predicates the guards are.
if grep -q 'if err := validateTag(tag)' "$f"; then
    echo "gstorei: the validateTag guard call is still present — mutation (1) did not apply" >&2
    exit 1
fi
if grep -q 'escapes store root' "$f"; then
    echo "gstorei: the containment check is still present — mutation (2) did not apply" >&2
    exit 1
fi
exit 0
