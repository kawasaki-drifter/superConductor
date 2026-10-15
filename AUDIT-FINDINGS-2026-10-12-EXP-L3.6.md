# AUDIT-FINDINGS-2026-10-12-EXP-L3.6 — prover pass 2, `surface/export` tree

**Scope of this pass.** Delta since prover pass 1 (`720a771ec`): `12ed7a0b6`…`36723955b` — `gates/L3.6`
authored and accepted E1–E9 against real `services/export` code, including `REVIEW-EXP-r6`'s concrete
`RenderFunc` (`render.go`, `pdfwriter.go`, `sfnt.go`) and `REPORT-EXP-b5`'s canonical 7/7-RED mutant pass.
Addendum §0: this tree's prover falsifies L2.7/L3.6 only.

**Method.** Read `gates/L3.6/CONTRACT.md` end to end, then the real `services/export/{export,render,
pdfwriter,sfnt}.go`. Per §1.3's seam/probe-class instructions: probed the JOIN between `Shell.Export`'s
three sequenced steps (`render` → `writeArtifact` → `record`) rather than any one step in isolation, since
each step is separately observed by a gate but the SEQUENCE's failure-interleaving is not. Disposable
white-box probe files, `//go:build proverprobe` tag (excluded from every normal build/test/gate run),
written directly in `services/export/` (this box has no `/tmp` write access in this sandboxed session —
same discipline as a `/tmp` copy: measured, then deleted; `git status --short` clean before and after).

---

## Finding: a failed `record()` call leaves the complete classified artifact on local media with ZERO append-only record entry

**Where:** `services/export/export.go:154-170` (`Shell.Export`), specifically the ordering `writeArtifact`
(line 162) BEFORE `s.record(...)` (line 166), and `writeArtifact` itself (lines 175-191).

**Property claimed:** `gates/L3.6/CONTRACT.md` §2/§4, E7 — *"the export is a recorded event in the
append-only record... one record entry per artifact... the record is what the audit reads."* Docs/design's
own framing of the whole unit: an artifact's existence and its record entry are meant to be the same fact.

**Effect measured.** Two variants, both executed (`CGO_ENABLED=1 go test -tags proverprobe -run
TestProverP2 -v ./services/export/`), not reasoned to:

- **Variant A (disk write failure):** a destination where the PDF write (first) succeeds and the sidecar
  write (second) fails (`open .../env-prover-p2a.sidecar.json: is a directory`, a deterministic stand-in
  for the realistic case — a near-full removable volume where a smaller second file won't fit after a
  larger first one did). Result: `Export` returns an error, `record()` is called **0** times, and a
  20-byte PDF file is confirmed present on disk at the destination afterward.
- **Variant B (no destination malfunction at all — the common case):** an entirely healthy `t.TempDir()`
  destination; `render()` returns real PDF+sidecar bytes; **only** `record()` fails (`"record: append-only
  log backend busy"` — any ordinary record-side failure: a lock, a full append-only log, a transient I/O
  error on the record store, nothing to do with the export's own destination). Measured: `writeArtifact`
  **succeeds** (confirmed byte-for-byte on disk: PDF 41 bytes, sidecar 32 bytes, both `matches-rendered=
  true`), `Export` returns the wrapped `record` error (so the operator is correctly told the call
  "failed"), and **the complete, verifiable PDF and its signed sidecar remain on local/removable media**,
  reachable and readable by anyone with access to that media, with **no entry anywhere in the append-only
  record** that they exist.

Variant B is the one that matters: it requires no contrived I/O condition on the destination at all. Any
ordinary reason `record()` can fail — and `g36e7_record_test.go`'s own `TestG36E7_ARecordFailureIsNotRepo
rtedAsSuccess` already assumes record failures happen ("same shape as gates/operator's G-OP-e") — produces
this exact state on the SAME code path that gate exercises.

**Why the gate and its mutant both missed it.** `g36e7_record_test.go`'s own
`TestG36E7_ARecordFailureIsNotReportedAsSuccess` drives precisely this scenario (`render` succeeds,
`record` returns `boom`) and is GREEN today — but it asserts only `Export`'s RETURN VALUE (`err != nil`,
`errors.Is(err, boom)`), never the FILESYSTEM STATE the call left behind. This is the exact shape
`docs/06-AUDIT.md` §0 names and this role's own charter restates: *"an outcome without asserting the path
that produced it... is observing a proxy."* The gate proves "the caller is told the truth," which is real
and valuable (no one is told a record failure is a success) — but it is not the same property as "no
artifact escapes unrecorded," and the CONTRACT's own E7 text promises the second one too. No mutant in
`gates/L3.6/mutants/` targets `writeArtifact`'s position in the sequence (all seven accepted mutants,
per `REPORT-EXP-b5.md`, target E1/E2/E5/E7's plumbing or E3/E4/E6/E9's `RenderFunc` content — none
reorders or removes the write-before-record sequencing, because no CONTRACT clause names the sequencing
itself as a property to preserve).

**Reachability / blast radius.** `services/export.Shell.Export` has no production caller today —
`POST /v1/export`'s wiring is explicitly out of this tree's scope (a prepared diff, `CONTRACT.md` §3) —
so this is not live on any running appliance. It is, per this role's own charter, *"a latent hole one
feature away"*: the moment the prepared diff wires a real `RecordFunc` (an append-only log write that can
itself fail for any of the ordinary reasons append-only logs fail — contention, disk pressure on the
record's own store, a sealed/rotating log boundary) behind `POST /v1/export`, every `record()` failure on
a real appliance leaves a complete, signed, classified PDF and its machine-readable sidecar sitting on
whatever local or removable media the operator pointed the export at — exactly the artifact an operator
would physically carry out of the facility — with the appliance's own audit trail (`docs/design`'s "the
record is what the audit reads") showing nothing. For a product whose stated design principle for this
exact unit is "nothing leaves the box... unaccounted," an export that CAN leave fully formed and silently
unaccounted is the specific failure class L3.6 exists to prevent, reproduced one layer below where any
existing gate looks.

**Cleared, same probe sweep:** traced whether `writeArtifact`'s path construction
(`filepath.Join(dest.path, envelopeID+".pdf")`, line 179) is reachable by a hostile or malformed
`envelopeID` (path-separator / `..` injection escaping `dest.path`) — every production envelope ID
(`cmd/scd/verbs.go:1309`'s `genID()`) is 32 hex characters from `crypto/rand`, and every call site that
constructs an `envelope.Envelope` passed to `Export` would use an already-validated, already-stored
envelope's own id, never a fresh string from a request. `envelope.Validate()` (`api/envelope/envelope.go:
120-136`) does not itself forbid path-separator characters in `ID`, so this is a defense-in-depth gap, not
a reachable one today — recorded so a future caller that ever lets `Export` be invoked with an
operator/request-supplied id string (rather than one fetched from the store) does not reopen it silently.

**The shape of the fix (a property, not code):** `Shell.Export`'s sequencing must guarantee that an
artifact can exist on `dest` ONLY IF a corresponding record entry also exists — e.g. record (or durably
stage) the intended record entry BEFORE or ATOMICALLY WITH the destination write, or roll back
(remove) any bytes `writeArtifact` already wrote when a later step in the same `Export` call fails, so
"record failed" and "no artifact was left behind" are the same observable state. Either way, a gate
belongs alongside `g36e7_record_test.go` that asserts the FILESYSTEM STATE after a `record()` failure
(and after a mid-`writeArtifact` failure), not only `Export`'s return value — the same strengthening
`g36e3469`'s own §7 note already applied once (re-pointing a checker at real product code instead of a
reference stand-in) applied here to what the gate OBSERVES, not what it calls.

**Probe classes run this pass:** (1) CONTRACT-vs-code seam reading: `Shell.Export`'s three-step sequence
compared against which gate observes which step, to find the step no single property-row names (the
sequencing itself). (2) Direct execution of both failure interleavings (disk-write failure, record-only
failure) against the real, committed `services/export` package — not the gate's injected stand-ins, no
mocks of `writeArtifact` itself. (3) Filesystem-state assertion added to the exact scenario an existing
accepted gate already drives, to show the gap is in what is OBSERVED, not in what is EXERCISED. (4) A
third probe, run and recorded as a negative result: hostile/path-traversal `envelopeID` reachability,
traced to its one production source (`genID()`) and cleared. (5) Standing tripwire re-execution before and
after this pass's own append (see below).

**Not run, gap named:** no probe of `E5`'s SE-backed signature path (LIVE hardware, carved out of this
unit per `CONTRACT.md` §3 — same as every prior pass in either tree); no probe of `E9`'s determinism claim
beyond reading `renderPDF`'s own inputs (no `time.Now`/randomness reachable from `e`/`banner` — read, not
independently re-executed a third time beyond the gate's own two-call check, since nothing in this pass's
probe class needed a third confirmation of an already-gated, already-read property); no corpus-scale or
fuzz sweep of `sanitizeASCII`/`pdfEscapeString`'s interaction over the full byte range (read both
functions directly: `pdfEscapeString` runs AFTER `sanitizeASCII`, operates only on the output alphabet
`sanitizeASCII` guarantees (33 printable-ASCII values plus `?`), so no byte reaching `pdfEscapeString` can
contain the escape step is meant to catch outside what it already catches by construction — read as sound,
not exhaustively fuzzed this pass).

**Tripwires.** This tree carries no live-hardware or sandbox tripwire of its own (addendum §0: L2.7/L3.6
need no model, no network, no SE); the main tree's §3 tripwires are out of this tree's scope per the
addendum's own queue restriction and were not re-run here. `sh scripts/lineage.sh --check` and
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` run as part of this commit's own
pre-commit hook (`scripts/git-hooks/guard-commit.sh`), not separately invoked by this pass.
