#!/usr/bin/env sh
# MUTANT (G-SRES-h) — the derived argv is flattened into a shell string and re-split on whitespace, which
# is what happens the moment anyone treats the derived command the way SUPERD_TARGET_CMD is treated (that
# path is `strings.Fields(rawCmd)`, one branch above). Reusing the parser is the tidy-looking move: one
# code path for "the command", both branches producing []string.
#
# It word-splits every install location containing a space. `~/Downloads/superConductor 2.app` is what
# macOS produces from a second download and `/Volumes/My Disk/` is an ordinary install location — the
# supervisor then tries to exec a path that cannot exist, on a box with no terminal to discover it from.
#
# G-SRES-h must go RED: the bundle at "superConductor 2.app" splits, the initial spawn fails, and the
# nested scd never starts.
set -eu

perl -0pi -e 's#\Qc.targetCmd = bundlepath.Compose(lay.Target[0], c.runDir)\E#c.targetCmd = strings.Fields(strings.Join(bundlepath.Compose(lay.Target[0], c.runDir), " "))#' \
    cmd/superd/main.go

# Verify against CODE: the derived command must now go through the shell-string round trip.
if ! grep -qF 'strings.Fields(strings.Join(bundlepath.Compose(lay.Target[0], c.runDir), " "))' cmd/superd/main.go; then
    echo "gsres-h-shell-string-join: mutation did not apply — no shell-string round trip found" >&2
    exit 1
fi
exit 0
