#!/usr/bin/env sh
# MUTANT (G-L57-c) — cite a `chunk_id` absent from `/v1/library`'s response.
#
# P6 (docs/design/L5.7-unified-shell.md): "citations resolve" — activating a citation in the shell
# opens that document in Library. G-L57-c asserts every citation's chunk_id on a served claim
# resolves against a same-session `GET /v1/library` row. toWireClaims (cmd/scd/verbs.go) builds each
# citation's ChunkID directly from the admitted chunk's real id; corrupting it in transit — the
# served citation no longer names a real row — is exactly a footnote pointing at nothing the Library
# surface could ever open.
set -eu

perl -pi -e 's/\t\t\twc := wireCitation\{ChunkID: id\}/\t\t\twc := wireCitation{ChunkID: id + "-mutant-ghost"}/' \
    cmd/scd/verbs.go

if ! grep -qF 'wc := wireCitation{ChunkID: id + "-mutant-ghost"}' cmd/scd/verbs.go; then
    echo "g-l57-c-dangling-citation: mutation did not apply" >&2
    exit 1
fi
exit 0
