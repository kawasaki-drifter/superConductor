#!/usr/bin/env sh
# MUTANT (G-SRES-d, the NAMED-refusal clause) — the not-bundle-shaped refusal returns a generic error
# instead of wrapping the ErrNotBundled sentinel, and says nothing about what it examined. The daemon
# still fails closed and still exits non-zero; what is lost is the operator's only evidence.
#
# That loss is the whole difference between a refusal and the pre-Q3 Fatalf: on an air-gapped box under
# launchd KeepAlive, an unnamed error is indistinguishable from a crash — the agent is restarted
# immediately and forever, which is the v1 crash-loop-forever failure (docs/02 §4.1) with better manners.
#
# G-SRES-d must go RED: superd exits non-zero, but its output carries neither bundlepath.ErrNotBundled's
# message nor the executable path it resolved from.
set -eu

perl -0pi -e 's#\Qreturn lay, fmt.Errorf("%w: %s does not sit at <bundle>/Contents/MacOS/", ErrNotBundled, execPath)\E#return lay, errors.New("resolution failed")#' \
    core/bundlepath/bundlepath.go

# Verify against CODE: the shape-branch return must no longer wrap the sentinel.
if grep -qF 'does not sit at <bundle>/Contents/MacOS/' core/bundlepath/bundlepath.go; then
    echo "gsres-d-generic-error-not-sentinel: mutation did not apply — the wrapped shape refusal is still present" >&2
    exit 1
fi
if ! grep -qF 'return lay, errors.New("resolution failed")' core/bundlepath/bundlepath.go; then
    echo "gsres-d-generic-error-not-sentinel: mutation did not apply — no generic error found" >&2
    exit 1
fi
# Sanity: ErrNotBundled must still EXIST as a sentinel (the second refusal still wraps it). We removed
# the NAMING on this path, not the sentinel — if it vanished, the mutant is testing the wrong thing.
if ! grep -qF 'var ErrNotBundled = errors.New(' core/bundlepath/bundlepath.go; then
    echo "gsres-d-generic-error-not-sentinel: unexpected — the ErrNotBundled sentinel itself is gone" >&2
    exit 1
fi
exit 0
