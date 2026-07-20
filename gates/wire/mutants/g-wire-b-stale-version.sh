#!/usr/bin/env sh
# MUTANT (G-WIRE-b) — the X-Wire-Version header becomes a HARDCODED constant, no longer derived
# from the manifest. This is the v1 client-drift defect made server-side (CONTRACT.md floor #2,
# docs/07 §1): the header the client trusts as "the contract version" says one thing while the
# served manifest (GET /v1/wire, body = wire.Current().Version) says another — the server holds two
# disagreeing views of its own contract. G-WIRE-b must go RED on "header != served manifest version".
#
# Both header-stamping sites (product + withWireVersion) become the stale constant; the manifest
# BODY still carries the real content-derived version (wire.Current()), so header and body disagree.
# wire.Version() is still called in main's log line, so the import stays used and the binary builds.
set -eu

perl -pi -e 's{Set\("X-Wire-Version", wire\.Version\(\)\)}{Set("X-Wire-Version", "wire-v1-sha256:0000000000000000000000000000000000000000000000000000000000000000")}' cmd/scd/main.go

# Verify against CODE: the stale constant header must be present, and no header is derived any more.
if ! grep -qF 'Set("X-Wire-Version", "wire-v1-sha256:0000' cmd/scd/main.go; then
    echo "g-wire-b-stale-version: mutation did not apply" >&2
    exit 1
fi
if grep -qF 'Set("X-Wire-Version", wire.Version())' cmd/scd/main.go; then
    echo "g-wire-b-stale-version: a derived-header site survived" >&2
    exit 1
fi
exit 0
