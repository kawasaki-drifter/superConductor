#!/usr/bin/env sh
# MUTANT (G-WAL-b) — an empty record marshals to `null` instead of `[]`. The declared-empty
# slice `rows := []walRow{}` (non-nil) is replaced with `var rows []walRow` (nil), so on an empty
# record json.Encode writes `null`. This is docs/01 §2.4 / the CONTRACT G-WAL-b property broken:
# a client can no longer tell "no entries" from "field absent", and `null` invites a fabricated
# fallback. G-WAL-b asserts the body is not `null` on an empty record; nil → RED, so
# TestGWALb_EmptyRecordIsEmptyList must go RED.
#
# The append below still targets a nil slice fine, so the binary STILL BUILDS and SERVES — only
# the empty-record path changes. Runs from repo root; verifies against CODE (explicit if/then).
set -eu

f="cmd/scd/worthalook.go"
target='rows := []walRow{}'

if ! grep -qF "$target" "$f"; then
    echo "wal-nil-not-empty: target declaration not present in $f — refusing to mutate nothing" >&2
    exit 1
fi

perl -pi -e 's{\Qrows := []walRow{}\E}{var rows []walRow}' "$f"

# Verify the mutation took: the nil declaration is present and the non-nil literal is gone.
if ! grep -qF 'var rows []walRow' "$f"; then
    echo "wal-nil-not-empty: mutation did not apply — no nil declaration" >&2
    exit 1
fi
if grep -qF 'rows := []walRow{}' "$f"; then
    echo "wal-nil-not-empty: original non-nil literal still present" >&2
    exit 1
fi
exit 0
