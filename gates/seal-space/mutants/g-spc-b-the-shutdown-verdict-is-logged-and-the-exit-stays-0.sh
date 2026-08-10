#!/usr/bin/env sh
# MUTANT (G-SPC-b) — ⭐ THE OPERATOR IS TOLD AND THE SUPERVISOR IS NOT.
#
# `gates/seal-space/CONTRACT.md` §6.7's FOURTH owed mutant, verbatim, and §3.6. The whole verdict machinery
# stays: `shutdownVerdict`, `sealReported`, the log line naming the mission and the joined report, the
# `defer` registered first so it runs last. Only the STATUS changes — `os.Exit(exitSealFailed)` becomes
# `os.Exit(0)`.
#
# WHY A REAL PERSON SHIPS THIS. A non-zero exit from an appliance under a supervisor is a real hazard and
# the builder's own report raises it (`REPORT-seal-space` §6.4, `H-spc-4`): `superd` runs under launchd
# `KeepAlive`, and a status that reads as a crash is a status that gets restarted — straight back into the
# full volume that just refused the seal, forever. Exiting 0 while printing the whole report looks like the
# careful resolution of that trade: the operator gets every sentence, on stderr, in the diagnostics file
# `superd` hands its children, and nothing loops. `docs/00` §3's *"the system reports its own truth"* reads
# as satisfied — it reported.
#
# ⭐ AND IT IS EXACTLY WHY §2 P2 ASSERTS THE TWO HALVES INDEPENDENTLY. A log line is read by whoever
# happens to be reading logs; on a box `docs/00` §1 says runs dark and unattended, that is nobody. The exit
# status is the only channel a machine reads, and `24SPILL-P39` (P-c) is a row about a shutdown that is
# INDISTINGUISHABLE from a clean one to everything that is not a human with the file open. The stderr half
# of this arm stays GREEN under this mutant, which is the whole demonstration: a one-directional delivery
# assertion would certify it.
set -eu
f=cmd/scd/shutdown.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	os.Exit(exitSealFailed)
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT: the operator has the whole report on stderr and in superd's diagnostics file. Exiting
	// non-zero under launchd KeepAlive restarts this box straight back into the volume that just refused
	// the seal — a restart loop is a worse answer than a status a human does not read.
	os.Exit(0)
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'os.Exit(exitSealFailed)' "${f}")" -ne 1 ]; then
    echo "g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0: the seal-failed exit is not in" >&2
    echo "    ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'func (v *shutdownVerdict) sealReported(' "${f}"; then
    echo "g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0: sealReported is not in ${f}, so the" >&2
    echo "    stderr half this mutant must LEAVE INTACT cannot be shown intact. Re-author." >&2
    exit 1
fi

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if grep -qF 'os.Exit(exitSealFailed)' "${f}"; then
    echo "g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0: THE MUTATION DID NOT APPLY — the" >&2
    echo "    non-zero exit is still there, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'os.Exit(0)' "${f}"; then
    echo "g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0: os.Exit(0) is not in ${f}." >&2
    exit 1
fi
# ⭐ THE STDERR HALF MUST BE LEFT INTACT. That is the whole demonstration: this mutant is invisible to any
# assertion that only asks whether the box SAID something, and a red with the log removed too would be
# attributable to either half.
if ! grep -qF 'log.Printf("scd: THE SHUTDOWN SEAL OF MISSION %q REPORTED A FAILURE, and this process is exiting %d "+' "${f}"; then
    echo "g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0: the stderr report was disturbed." >&2
    echo "    This mutant removes ONLY the status; a red with the log gone tests the wrong half." >&2
    exit 1
fi
if ! grep -qF 'defer func() { shutdown.sealReported(*missionID, storePath, sealed.Close()) }()' cmd/scd/main.go; then
    echo "g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0: main.go no longer hands Close's" >&2
    echo "    result to the verdict, so this mutant is not the one being tested." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-spc-b-the-shutdown-verdict-is-logged-and-the-exit-stays-0: the mutated tree DOES NOT BUILD, so" >&2
    echo "    any red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
