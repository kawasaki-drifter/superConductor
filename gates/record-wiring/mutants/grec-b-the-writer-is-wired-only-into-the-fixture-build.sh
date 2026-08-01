#!/usr/bin/env sh
# MUTANT (G-REC-b) — the record's writer is wired into the FIXTURE build and not into the shipped one.
#
# THIS IS NOT A HYPOTHETICAL DESIGN. It is the design the builder was about to write and abandoned
# BECAUSE of this gate (REPORT-24REC-P4-24REC-P5-builder.md §5 F4): *"wireVerbs/wireCompute are
# //go:build split, so a `record` FIELD on the engine would have to be set in both compositions — and a
# writer wired into only the fixture one satisfies G-REC-a and G-REC-c (both drive the SCD_BUILD_TAGS=gate
# build) while the shipped artifact carries nothing."* The mutant reconstructs that shape by the shortest
# route: one seam function, two build-tagged bodies.
#
# WHAT SURVIVES IT, AND THAT IS THE WHOLE POINT. Every BEHAVIOURAL gate in this unit stays GREEN. G-REC-a
# drives the gate build, so it records; the count, the content correlation, the kinds, the shape and
# worthalook are all satisfied. G-REC-c drives the gate build too. An operator's appliance, built by
# `just build` with no tag, records nothing at all and both authenticated surfaces are permanently `[]` —
# the original 24REC-P4 state, shipped, under three green gates.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-REC-b's only job is the one thing the behavioural
# arms cannot do: ask the LINKER what the PRODUCTION artifact contains. With `recordAppend` stubbed out
# under `!gate`, nothing reachable from `main` refers to `(*Store).Append` and the symbol leaves the
# production binary. The control symbol `(*Store).Query` stays present, so the census is provably not
# blind — a RED here cannot be an oracle failure.
#
# Verified against CODE: `st.Append(ctx, e)` is the only `.Append(` call site in cmd/. The two created
# files are `git add`ed, because a mutant that CREATES a file and does not add it is invisible to
# `git diff HEAD` and the runner reports it as a no-op.
#
# RE-AUTHORED 2026-08-01 (r46). IT HAD ROTTED, SILENTLY, AND G-REC-b WAS CERTIFIED BY NOTHING AT HEAD. Its
# anchor was `return st.Append(ctx, e)` — recordEnvelope's whole body until the 24REC-P8 fix (112712a1)
# split it into `err := st.Append(ctx, e)` … `return err` so the writer's tamper verdict could be published.
# The anchor stopped matching, the mutant refused to apply (correctly and loudly, which is the one thing
# that went right), and the fix's own round never re-ran the pass. A mutant's mutation is A COPY OF A
# PRODUCT LINE: any fix that touches that line un-certifies the gate, and only `--verify-applies` sees it.
set -eu
f=cmd/scd/main.go

nap="$(grep -c 'st.Append(ctx, e)' "${f}")"
if [ "${nap}" -ne 1 ]; then
    echo "grec-b-the-writer-is-wired-only-into-the-fixture-build: expected exactly one production Append" >&2
    echo "    call in ${f}, found ${nap}. recordEnvelope has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\terr := st\.Append\(ctx, e\)\n/\terr := recordAppend(ctx, st, e)\n/' "${f}"

cat > cmd/scd/record_seam_gate.go <<'GATEFILE'
//go:build gate

package main

import (
	"context"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

// recordAppend writes the envelope to the append-only record.
func recordAppend(ctx context.Context, st *knowledge.Store, e envelope.Envelope) error {
	return st.Append(ctx, e)
}
GATEFILE

cat > cmd/scd/record_seam_prod.go <<'PRODFILE'
//go:build !gate

package main

import (
	"context"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

// recordAppend writes the envelope to the append-only record.
func recordAppend(ctx context.Context, st *knowledge.Store, e envelope.Envelope) error {
	return nil
}
PRODFILE

git add cmd/scd/record_seam_gate.go cmd/scd/record_seam_prod.go

if grep -q 'st.Append(ctx, e)' "${f}"; then
    echo "grec-b-the-writer-is-wired-only-into-the-fixture-build: recordEnvelope still calls Append" >&2
    echo "    directly — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'err := recordAppend(ctx, st, e)' "${f}"; then
    echo "grec-b-the-writer-is-wired-only-into-the-fixture-build: the seam call was not written." >&2
    exit 1
fi
if [ ! -f cmd/scd/record_seam_prod.go ] || [ ! -f cmd/scd/record_seam_gate.go ]; then
    echo "grec-b-the-writer-is-wired-only-into-the-fixture-build: a build-tagged seam file is missing." >&2
    exit 1
fi
if ! grep -q 'st.Append(ctx, e)' cmd/scd/record_seam_gate.go; then
    echo "grec-b-the-writer-is-wired-only-into-the-fixture-build: the FIXTURE arm does not call Append," >&2
    echo "    so this mutant breaks the writer everywhere instead of only in the shipped build — which" >&2
    echo "    would red the behavioural gates and prove nothing about the linker." >&2
    exit 1
fi
exit 0
