#!/usr/bin/env sh
# MUTANT (G-SRES-i) — the target-EXISTS check is inverted into a target-IS-A-DIRECTORY check, so a
# bundle-shaped path whose nested scd.app is absent resolves SUCCESSFULLY. The shape becomes the evidence;
# the file no longer has to be there.
#
# A partial or interrupted install — a bundle copied while the nested helper was still being written, a
# quarantined or stripped helper — then produces a Layout that names a target which does not exist. superd
# accepts it, mkdirs the run dir, reports "supervising", and dies at the first spawn. That is precisely the
# guess this package was written to refuse: "never guess" is not about the shape, it is about the file.
#
# G-SRES-i must go RED on its final assertion: Resolve on a bundle-shaped path with no nested scd returns
# nil instead of ErrNotBundled. (Every other gate plants a real nested target, so this reds (i) alone —
# which is the point: it is the seam-level defect no effect gate is positioned to see.)
set -eu

perl -0pi -e 's#\Qif st, err := os.Stat(target); err != nil || st.IsDir() {\E#if st, err := os.Stat(target); err == nil \&\& st.IsDir() {#' \
    core/bundlepath/bundlepath.go

# Verify against CODE. The two comment lines above this check still assert "The shape is not the evidence;
# the target existing is" — deliberately left, so the self-check cannot be satisfied by the claim.
if grep -qF 'err != nil || st.IsDir()' core/bundlepath/bundlepath.go; then
    echo "gsres-i-shape-is-evidence: mutation did not apply — the existence check is still present" >&2
    exit 1
fi
if ! grep -qF 'err == nil && st.IsDir()' core/bundlepath/bundlepath.go; then
    echo "gsres-i-shape-is-evidence: mutation did not apply — no inverted check found" >&2
    exit 1
fi
exit 0
