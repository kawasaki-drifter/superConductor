#!/usr/bin/env sh
# MUTANT (G-SRES-h2) — the injected override list is parsed with `strings.Fields` instead of split on its
# separator, which is what happens the moment anyone reuses the parser one branch below (SUPERD_TARGET_CMD
# is `strings.Fields(rawCmd)`). Sharing one parser for "the target command" is the tidy-looking move: one
# code path, both branches producing []string.
#
# It is also the defect as it was actually MEASURED on the box on 2026-08-23, from the shipped bundle: the
# run dir is `~/Library/Application Support/superConductor/run`, so a whitespace parser hands the child
# `--run-dir /Users/dave/Library/Application`, flag.Parse stops at the next fragment, and both trailing
# flags are silently never parsed. The list shape with an ASCII US (0x1f) separator exists precisely so
# that cannot happen; this mutant deletes the one line that makes it true.
#
# G-SRES-h2 must go RED: the fixture's binary path contains a space, so argv[0] is torn at it, the initial
# spawn execs a path that cannot exist, and the fake scd never records an incarnation.
set -eu

perl -0pi -e 's#\Qargv := strings.Split(rawArgv, targetArgvSep)\E#argv := strings.Fields(rawArgv)#' \
    cmd/superd/main.go

# Verify against CODE: the separator split must be gone and the whitespace split in its place.
if grep -qF 'strings.Split(rawArgv, targetArgvSep)' cmd/superd/main.go; then
    echo "gsres-h-argv-word-split: mutation did not apply — the separator split is still present" >&2
    exit 1
fi
if ! grep -qF 'argv := strings.Fields(rawArgv)' cmd/superd/main.go; then
    echo "gsres-h-argv-word-split: mutation did not apply — no whitespace split found" >&2
    exit 1
fi
exit 0
