#!/usr/bin/env sh
# MUTANT (G-LVa, refusal half) — UN-WIRE §2.3 step (2) from the load path (23STORE-F3 verbatim).
#
# 23STORE-F3 was: OllamaStore.VerifyArtefact (the manifest->blobs Merkle check) is correct but has NO
# production caller, so a blob altered IN PLACE (manifest untouched, so step (1) still passes) is served
# on its name. The fix wired the step-(2) call into router.Serve, guarded by `if r.verify != nil`. This
# mutant neuters that call — `false &&` short-circuits it so verify NEVER runs (the exact `false &&`
# neuter gates/STORE's gstorec uses), reproducing the built-but-unwired state F3 closed.
#
# EFFECT the gate observes: over a FRESH router (fresh-process cache), a tag whose named blob was
# corrupted in place is SERVED again — G-LVa's refusal assertion fails. Step (1) (the manifest-identity
# hash) is invariant across the corruption, so the refusal G-LVa loses is provably step (2)'s work.
#
# This is the CONTRACT's owed mutant ("neuter the wired verify call -> an in-place-corrupted blob serves
# again -> G-LVa reds by effect"), which the builder confirmed by hand (REPORT-23STORE-F3 "Exact commands").
# It reds by EFFECT, not by compile (docs/04 #3): `if false && r.verify != nil` keeps r.verify, r.verifyOnce,
# and the Router.verified cache all referenced, so the package still builds; only the reachability is cut.
# G-LVb (router.New, verify == nil) is untouched — that block never ran for New — so it stays green.
set -eu

perl -0pi -e 's/\tif r\.verify != nil \{/\tif false \&\& r.verify != nil {/' services/router/router.go

# Verify against CODE (docs/04 #5) — the Serve step-(2) guard must now be dead. Comments are not evidence.
if ! grep -q 'if false && r.verify != nil {' services/router/router.go; then
    echo "glva: the Serve step-(2) guard was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
