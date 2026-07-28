#!/usr/bin/env sh
# MUTANT (G-SRES-g) — the committed LaunchAgent goes back to an ABSOLUTE `Program` path. This is the
# cheapest-green alternative to Q3 and the reason the gate exists: baking the install location into the
# artifact "solves" the injection problem (launchd needs no env, superd needs no derivation) while
# producing a governed, committed file that is correct on exactly one machine and silently wrong
# everywhere else.
#
# It is not hypothetical — it is what the plist looked like before BundleProgram, and what anyone
# debugging an SMAppService registration reaches for first.
#
# G-SRES-g must go RED twice over: machineSpecific() flags the absolute path in the real artifact, and
# the BundleProgram key it requires is gone.
set -eu

perl -0pi -e 's#\Q<key>BundleProgram</key>\E#<key>Program</key>#' \
    packaging/launchagents/com.superconductor.superd.plist
perl -0pi -e 's#\Q<string>Contents/MacOS/superd</string>\E#<string>/Users/dave/Applications/superConductor.app/Contents/MacOS/superd</string>#' \
    packaging/launchagents/com.superconductor.superd.plist

# Verify against the ARTIFACT's body. Note the plist's leading XML comment already mentions BundleProgram
# and both env-var names; the gate strips comments before scanning, so this check must key on the real
# keys, not on any occurrence of the string (docs/04 #5 — a check a comment can satisfy proves nothing).
if grep -qF '<key>BundleProgram</key>' packaging/launchagents/com.superconductor.superd.plist; then
    echo "gsres-g-plist-absolute-program: mutation did not apply — BundleProgram key still present" >&2
    exit 1
fi
if ! grep -qF '<string>/Users/dave/Applications/superConductor.app/Contents/MacOS/superd</string>' \
        packaging/launchagents/com.superconductor.superd.plist; then
    echo "gsres-g-plist-absolute-program: mutation did not apply — no baked absolute path found" >&2
    exit 1
fi
exit 0
