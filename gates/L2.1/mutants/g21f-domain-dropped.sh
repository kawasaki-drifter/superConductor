#!/usr/bin/env sh
# MUTANT (G2.1f) — the core stops carrying Domain across a round trip.
#
# Domain is carried verbatim so a future pack can put a sensor observation on the same timeline
# as an answer given today. Every ingest loss is also a round-trip loss. This changes the Domain
# JSON tag to `-`, so it never serialises — the shippable defect the moment someone "hides an
# internal field from the wire." After it, back.Domain["tak"] is gone and G2.1f must go RED.
#
# Verified against CODE: the drop tag is present and the carry tag is gone. Explicit if/then.
set -eu

perl -0pi -e 's/`json:"domain,omitempty"`/`json:"-"`/' api/envelope/envelope.go

if grep -qF 'json:"domain,omitempty"' api/envelope/envelope.go; then
    echo "g21f: the Domain field still carries its serialising tag — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'json:"-"' api/envelope/envelope.go; then
    echo "g21f: the drop tag was not written — mutation did not apply" >&2
    exit 1
fi
exit 0
