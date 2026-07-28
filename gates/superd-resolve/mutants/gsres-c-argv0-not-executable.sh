#!/usr/bin/env sh
# MUTANT (G-SRES-c) — resolution is anchored to os.Args[0] instead of os.Executable(). This is not a
# strawman: argv[0] is the obvious "my own path" in every shell script anyone has ever written, it is
# identical to os.Executable() under `go test`, under `just run`, and under every ordinary launch — and
# it is a value the LAUNCHING process chooses. launchd controls it; superd may not trust it. A superd
# anchored to argv[0] supervises whatever the launcher claimed it was.
#
# G-SRES-c must go RED: superd is exec'd with a lying argv[0] naming a path in the CWD decoy tree, so the
# resolver sees a non-bundle-shaped path, refuses (ErrNotBundled), exits — and the bundled scd it should
# have supervised never starts.
#
# err stays declared-and-used by the check below it, so cmd/superd still compiles.
set -eu

perl -0pi -e 's#\Qexe, err := os.Executable()\E#exe, err := os.Args[0], error(nil)#' cmd/superd/main.go

# Verify against CODE. resolveLayout's doc comment still says "os.Executable(), with symlinks resolved —
# not os.Args[0]"; leaving it is the point (docs/04 #5 — the check must not be satisfiable by prose).
if grep -qF 'exe, err := os.Executable()' cmd/superd/main.go; then
    echo "gsres-c-argv0-not-executable: mutation did not apply — os.Executable() call still present" >&2
    exit 1
fi
if ! grep -qF 'exe, err := os.Args[0], error(nil)' cmd/superd/main.go; then
    echo "gsres-c-argv0-not-executable: mutation did not apply — no argv[0] anchor found" >&2
    exit 1
fi
exit 0
