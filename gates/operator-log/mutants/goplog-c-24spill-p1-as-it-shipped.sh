#!/usr/bin/env sh
# MUTANT (G-OPLOG-c) — 24SPILL-P1 EXACTLY AS IT SHIPPED, reinstated by the smallest edit that could
# plausibly be made by someone who was not thinking about this row at all.
#
# `cmd/scd/provision_ingest.go` wraps the ingest pipeline's own output in core/opaque before it reaches
# `log.Printf`, because that output is the product of a program whose only input is the operator's corpus
# — today it is ingestion/ingest.py:193's text-only refusal carrying the document's full path. The line
# still formats it with `%v`; ONLY THE ARGUMENT CHANGES, from the opaque Ref to the raw string.
#
# WHY THIS IS A REAL, SHIPPABLE DEFECT AND NOT THEATRE. It is the same edit in the opposite direction to
# the one the builder made, and the direction that produces it is the ordinary one: a diagnostic line that
# says "270 bytes, 1 line(s), handle=1a9f7b6b" is unsatisfying to read, and the fix that suggests itself
# to anyone debugging an ingest failure at 2am is to print the thing itself. Nothing in the compiler
# objects — `%v` of a string is as legal as `%v` of a Ref — and nothing in the test suite outside this
# gate objects either. The class the type exists to close is closed by ONE token at this call site.
#
# The prover measured the consequence at pass 80: a classified document's full path in
# `runDir/target.log`, mode 0644, plaintext on the volume that carries the sealed store and outside it,
# after the DEFAULT provisioning path took its ORDINARY refusal. Crypto-shred destroys what is encrypted
# under the DEK; this is not, so a completed, honest zeroize leaves it byte-intact.
#
# `pipeline` stays live below (Handle() and Reveal() feed the HTTP response), so cmd/scd STILL BUILDS —
# a mutant that only breaks the compile tests the compiler, not the gate.
#
# G-OPLOG-c must go RED, and it must go red on the PROPERTY and not on its anti-vacuity clause: the
# channel still carries bytes, the ingest still refuses with a 4xx, the daemon still delivers. The only
# thing that changes is what travels.
set -eu

perl -pi -e 's#^(\t{3}"HTTP response: %v", err, )pipeline\)$#${1}string(out))#' cmd/scd/provision_ingest.go

# Verify against CODE, not against the comment above it.
if grep -qF '"HTTP response: %v", err, pipeline)' cmd/scd/provision_ingest.go; then
    echo "goplog-c-24spill-p1-as-it-shipped: mutation did not apply — the opaque Ref is still the argument" >&2
    exit 1
fi
if ! grep -qF '"HTTP response: %v", err, string(out))' cmd/scd/provision_ingest.go; then
    echo "goplog-c-24spill-p1-as-it-shipped: mutation did not apply — the raw argument is absent" >&2
    exit 1
fi
exit 0
