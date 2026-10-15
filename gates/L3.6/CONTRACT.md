# `gates/L3.6` — Export: the frozen contract (see §8 for acceptance status)

*Written by the reviewer against `docs/design/L2.7-L3.6-classification-export.md` and `docs/02-DELIVERABLES.md`
L3.6, **without reading any implementation** — `services/export` does not exist. Tree scope:
`ops/conductor/ADDENDUM.md` §0 (`surface/export`, queue `Q-L2.7` → `Q-L3.6`). Authored the same round as
`gates/L2.7` (the addendum's "KEEP THE BUILDER FED": gate the next unit once the first is gated, rather than
idling), over the already-frozen `gates/L2.7/CONTRACT.md` §2 signatures this unit's `E4` depends on.*

**Prereq L2.7.** `E4` ("banner = envelope classification (L2.7 C3)") is unbuildable before
`services/classification.Scheme.Max`/`UnknownMark` exist; this contract freezes `E4`'s *shape* now so the
builder is not blocked waiting on a second reviewer pass once `L2.7` greens.

---

## §1 What is built vs. what this unit builds

Nothing of `services/export` exists. Two already-accepted seams it SEQUENCES, never re-invents:

- **`core/auth` + `services/operator`** — the confirm-boundary composition (S.4): gate-match AND verify,
  the effect observed via an injected hook, never a proxy for "Verify was called" (`docs/04` #14). `E1` is
  this exact composition for a THIRD gate, `auth.Export`, reusing `services/operator.Shell`'s own
  `authorize` pattern rather than hand-rolling a fourth.
- **`services/classification`** (`gates/L2.7`, this tree, same round) — `E4`'s banner/portion-mark source.

## §2 The one invented signature — declared up front (home: `services/export`, `H-L36-home`)

```go
package export

import (
	"superconductor/api/envelope"
	"superconductor/core/auth"
	"superconductor/services/classification"
)

// Destination is a validated export target (E2: local media only). NewLocalDestination refuses any
// path shaped like a network resource — a URL (has a scheme, "scheme://…"), a UNC path ("\\host\share"
// or "//host/share"), or a path under a conventional network-mount prefix — and accepts a plain
// absolute local filesystem path (a directory or a mounted removable volume alike; the appliance does
// not distinguish them by anything other than "resolves to a local mount", so neither this type nor its
// gate invents a removable-vs-fixed test docs/ does not ask for).
//
// WHAT THIS DOES NOT COVER (key-independent carve-out, same class as core/auth not building the SE key):
// an OS-level statfs/mount-table check that a path claiming to be local truly is NOT a disguised network
// mount (e.g. an already-mounted SMB share at a local-looking path) is LIVE, host-dependent, and belongs
// to whoever wires NewLocalDestination to a real filesystem call — this type gates the STRING-SHAPE
// refusal only (H-L36-live-mount).
type Destination struct{ /* unexported: a validated local path */ }

var ErrNetworkDestination = errors.New("export: destination is not local media")

func NewLocalDestination(path string) (Destination, error)

// Confirm is E1's authorisation: a completed hold-to-confirm gesture AND a verified operator grant for
// the auth.Export gate, bound to the exported envelope's id (Grant.Payload == []byte(envelopeID)) —
// mirrors services/operator.Shell's Zeroize/EngageOpAccess pattern (gate-match AND verify, neither
// redundant) for a third, domain-separated gate.
type Confirm struct {
	Held  bool
	Grant auth.Grant
	Sig   []byte
}

// Artifact is one export's three forms (docs/design L3.6: PDF/A primary, signed JSON sidecar, optional
// Markdown). SidecarHash is bound into the rendered PDF's own provenance block (E6) — computed from
// Sidecar, not supplied by the caller, so the two cannot be assembled out of agreement by construction.
type Artifact struct {
	PDF         []byte
	Sidecar     []byte
	Markdown    []byte // optional; "" / nil when not requested
	SidecarHash [32]byte
}

// RenderFunc produces an Artifact for one finished envelope at the given classification banner —
// pure w.r.t. the filesystem (E9: no destination, no subprocess). The builder's concrete renderer is
// NOT specified here (same home-hole class as H-op-home): only that, given the same (envelope, banner),
// two calls produce byte-identical PDF bytes (E9) and that EVERY line's class (measured/ungrounded/
// UNKNOWN) and portion mark (classification.UnknownMark for an UNKNOWN line, the cited source's own mark
// otherwise) appears in BOTH the PDF and the Sidecar (E3 — the bait).
type RenderFunc func(e envelope.Envelope, banner classification.Mark) (Artifact, error)

// RecordFunc appends ONE append-only record event per artifact (E7): operator identity, envelope id,
// artifact hashes, destination, timestamp. Signature deliberately mirrors services/knowledge.Store's
// existing Append shape (an envelope.Envelope) rather than inventing a parallel record format — E7 is
// "a recorded event in the append-only record", not a second record.
type RecordFunc func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, dest Destination) error

// Shell sequences render, write-to-destination and record behind Confirm — exactly as
// services/operator.Shell sequences shred behind Confirm, so the SAME discipline applies: an
// unauthorised Export must leave render/write/record UNRUN, observed via the injected funcs, never
// inferred from "Confirm() returned nil".
type Shell struct{ /* operatorPub []byte; render RenderFunc; record RecordFunc */ }

func NewShell(operatorPub []byte, render RenderFunc, record RecordFunc) *Shell

// Export runs ONLY IF c.Held AND c.Grant.Gate == auth.Export AND auth.Verify(operatorPub, c.Grant,
// c.Sig) == nil AND c.Grant.Payload == []byte(e.ID) (E1, bound to THIS envelope) AND dest was built by
// NewLocalDestination (E2, refused by construction otherwise — Export does not re-validate the string).
// On success: render() ran exactly once, the three forms were written under dest, record() ran exactly
// once with the written hashes. On ANY refusal: render/write/record did NOT run.
func (s *Shell) Export(e envelope.Envelope, banner classification.Mark, dest Destination, c Confirm) (Artifact, error)
```

**Shared-file touch this unit needs, frozen alongside the above (addendum §0 permits "the signing-domain
list, one new domain, `export`"):** `core/auth.Gate` gains `Export Gate = "export"` — one constant, no
other change to `core/auth`.

## §3 What this unit does NOT own

- **The PDF/A byte format itself.** `RenderFunc`'s *output shape* (fonts, layout, PDF/A conformance) is
  entirely the builder's — E9 gates the EFFECT (determinism, no subprocess), never the bytes' layout.
- **The SE-backed signature (E5).** Same carve-out `gates/operator/CONTRACT.md` §"What done means" already
  took for S.4: the gate uses a software ed25519 keypair (`auth.Verify`'s existing mechanism, new `export`
  domain); the SE-held private key is LIVE and owned by the operator's acceptance, not a Go gate.
- **Wiring `POST /v1/export` itself.** `docs/07`'s wire row is a prepared diff (addendum §0: "write each as
  a prepared diff under `ops/conductor/prepared-diffs/`"), not this contract's to restate.
- **`services/classification`'s own correctness** — frozen and gated by `gates/L2.7`, consumed here only
  through `Scheme.Max`/`UnknownMark`/`Mark`.

## §4 The properties, signature-mapped (`docs/02` L3.6, `docs/design` E1–E9)

| id | property | signature it exercises |
|---|---|---|
| E1 | confirm boundary, bound to the envelope id | `Shell.Export` / `Confirm` |
| E2 | local media only | `NewLocalDestination` |
| E3 | anti-laundering bait: every `UNKNOWN` + every line's class survives into PDF AND sidecar | `RenderFunc`'s contract clause |
| E4 | banner = L2.7 `Max`; portion marks; `UNMARKED` source → `UNMARKED` banner, never lower | `RenderFunc(e, banner)`'s `banner` param, sourced from `gates/L2.7` |
| E5 | SE-backed signature, domain `export`; one-byte flip fails | `auth.Export` + `core/auth.Verify` (software signer, carve-out §3) |
| E6 | sidecar hash bound into PDF's provenance block | `Artifact.SidecarHash` |
| E7 | one record event per artifact; **and (added REVIEW-EXP-r7, §8): no artifact bytes may remain reachable on `dest` when `Export` returns an error — a record failure or a mid-write failure must leave the SAME filesystem state as a refusal, not a silent unaccounted artifact** | `RecordFunc`; `writeArtifact`'s own sequencing |
| E8 | no editable (DOCX/RTF) writer exists in the code | code census, no signature (a census needs no seam) |
| E9 | deterministic, in-bundle, no subprocess | `RenderFunc` called twice, same input |

## §5 Mutants

Recorded at authoring time (r2), visible from the signatures alone; all three now written for real
against committed product code and run via `sh scripts/mutants.sh --apply-all gates/L3.6` (§8 — r5 landed
`g-l36-e1-confirm-bypassed` plus four more against `export.go` not named here at authoring time; r6 landed
the two below against `render.go`, see `gates/L3.6/mutants/`):

- **`g-l36-e1-confirm-bypassed`** — `Export` ignores `c.Held` (runs on a valid grant alone, no completed
  hold). Every E1 case must redden.
- **`g-l36-e4-max-to-min`** — `RenderFunc`'s banner derivation (once built) swapped to the lowest cited
  mark instead of `Max`'s result — the same class of defect `gates/L2.7` names for `Scheme.Max` itself,
  reproduced one layer up where a builder could re-introduce it independently of `classification.Max`
  being correct (e.g. by not calling it at all and hand-rolling a comparison).
- **`g-l36-e3-unknown-dropped`** — the renderer omits an `UNKNOWN` line from the PDF while keeping it in
  the sidecar (or vice versa) — the exact laundering docs/02 names this unit's bait against.
- **`g-l36-e7b-no-rollback-on-record-failure`** (r8, against the builder's E7b fix, `REPORT-EXP-b6.md`) —
  `Export`'s record-failure branch drops the `removeArtifact(artifactPaths(dest, e.ID, a))` rollback,
  restoring the exact pre-fix shape `24EXP-P3` measured. `TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk`
  must redden; `TestG36E7_ARecordFailureIsNotReportedAsSuccess` must stay green (this mutant does not
  touch the error return).
- **`g-l36-e7b-no-rollback-on-partial-write`** (r8) — `writeArtifact`'s three `removeArtifact(written)`
  call sites are all deleted, restoring the other half of the pre-fix shape: a later form's write failure
  no longer rolls back an earlier form the same call already wrote.
  `TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk` must redden.

## §6 Holes (recorded)

- **`H-L36-home`** — `services/export` home and the `Shell`/`Confirm`/`RenderFunc`/`RecordFunc` naming are
  the reviewer's proposal (§2), adjustable together with this contract; the nine effects are not.
- **`H-L36-live-mount`** — a real statfs/mount-table check that a path is genuinely local (not a disguised
  network mount already attached locally) is LIVE and not gated here (§2).
- **`H-L36-pdfa-conformance`** — actual PDF/A ISO conformance (vs. "a PDF/A-shaped PDF this gate cannot
  fully validate") is not mechanically checked by E9; E9 gates determinism and no-subprocess only. A
  stronger conformance check, if one becomes available in-tree, is a later addition, not a blocker.

## §7 Status of THIS gate directory — E1–E9 authored (REVIEW-EXP-r2), none implemented

**Six `g36*_test.go` files exist now, all RED by non-compilation** (`superconductor/services/export` does
not exist — the correct starting state, `gates/README.md`), authored without reading any implementation:

- `g36_fixtures_test.go` — shared keypair/grant/envelope fixtures.
- `g36e2_destination_test.go` — E2.
- `g36e1e5_confirm_test.go` — E1 (confirm boundary, including the envelope-id binding) + E5 (cross-gate
  domain separation, reusing `core/auth`'s existing property at this third composition).
- `g36e7_record_test.go` — E7 (record runs exactly once, with hashes DERIVED from the bytes the renderer
  actually returned; does not run on refusal; a record failure is not reported as success).
- `g36e8_no_editable_writer_test.go` — E8, a tree-wide code census. The one gate in this unit that
  compiles and runs TODAY, independent of `services/export` existing — it must find nothing every round.
- `g36e3469_renderfunc_contract_test.go` — E3/E4/E6/E9, the four properties this unit's own CONTRACT (§4)
  locates in "RenderFunc's contract clause" rather than Shell's sequencing. No concrete renderer exists to
  check (H-L36-home), so this file is a reusable violation-checker (`l36RenderFuncContractViolations`)
  exercised THIS round against a reference `RenderFunc` it defines, plus the three named mutants from §5
  as alternate implementations — each asserted to be CAUGHT by the checker. **This is not yet the real
  mutant pass**: §5's mutants are owed against the builder's actual renderer once one exists; what this
  round adds is proof the checker itself is sound (it reds on the right property for the right reason),
  and the amendment this file already names (its own header) is to re-point the SAME checker at the real
  renderer at acceptance, recorded then, not a weakening now.

  **AMENDED REVIEW-EXP-r6 (§8):** also runs `l36RenderFuncContractViolations` against
  `export.NewDefaultRenderFunc(superconductor.ExportFontTTF())` — `TestG36E3E4E6E9_RealRendererSatisfiesTheContract`
  — once the builder's real renderer existed. This is the file's own predicted amendment, cashed in.

**`H-L36-operator-id-derivation` (new hole):** `RecordFunc`'s `operatorID` parameter has no frozen
derivation from `NewShell`'s `operatorPub []byte` — CONTRACT.md §2 gives `Shell` the public key, not a
separate identity string. `g36e7_record_test.go` gates only that `operatorID` is non-empty and stable
per-shell, not any particular derivation (e.g. hex-encoding the key) — left to the builder, reported at
acceptance.

## §8 Change log

| Date | Change | Reason |
|---|---|---|
| 2026-10-12 | **E7b mutant pass authored and run (REVIEW-EXP-r8).** `REPORT-EXP-b6.md` greened `g36e7b_record_atomicity_test.go` (rollback in `Shell.Export`'s record-failure branch; rollback in `writeArtifact` on any later write failure in the same call) and hand-verified RED/restore without a canonical `scripts/mutants.sh` mutant. This round writes the two owed mutants for real — `g-l36-e7b-no-rollback-on-record-failure`, `g-l36-e7b-no-rollback-on-partial-write` (§5) — and runs `sh scripts/mutants.sh --apply-all gates/L3.6` (now 9 mutants total) for the canonical, tool-verified result; see `REVIEW-EXP-r8.md` for the verbatim output. **Found and fixed in the same pass: the already-accepted `g-l36-e7-record-failure-swallowed` mutant (r5) had ROTTED** — its exact-text match no longer found its target block because the E7b fix (b6) inserted a `removeArtifact(...)` rollback line inside it. Widened the mutant's matched pattern by one line to re-cover the same property (a swallowed record error must not be reported as success); no assertion loosened, no gate touched, reason recorded in the mutant's own header. The full `--apply-all` run is clean (`sh scripts/mutants.sh --apply-all gates/L3.6`: "MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation)" — all 9 of 9, including the fixed rotted one and the two new ones). **E7, including the r7 strengthening, is ACCEPTED. `24EXP-P3` CLOSES (delegated) — see its `OPEN-FINDINGS.md` row.** `gates/L3.6` is DONE: every E1–E9 property gated and mutant-certified against committed product code (E8 remains a census, no mutant by its own §4 note). |
| 2026-10-12 | **E7 strengthened; `g36e7b_record_atomicity_test.go` added (REVIEW-EXP-r7).** Legitimate acceptance-time addition per `docs/03-METHOD.md` §4: the acceptance itself (prover pass 2, `24EXP-P3`, `AUDIT-FINDINGS-2026-10-12-EXP-L3.6.md`) exposed a hole in the protocol — `g36e7_record_test.go`'s own `TestG36E7_ARecordFailureIsNotReportedAsSuccess` asserts only `Export`'s return value, never the filesystem state the SAME scenario leaves behind, so a record failure (or a mid-`writeArtifact` failure) can leave a complete, signed, classified artifact reachable on local/removable media with zero record entry — "the record is what the audit reads" is false of exactly this ordinary case. No `CONTRACT.md` §2 signature changes — the fix is a sequencing/rollback change inside `Shell.Export`/`writeArtifact`, not a new seam. Two new tests, both RED at HEAD by construction (not a mutation of working code — the gap exists in committed code today, `services/export` has no production caller yet so nothing live is affected): `TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk` (healthy destination, only `record()` fails) and `TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk` (sidecar write fails after the PDF write already succeeded). **Unit status: `gates/L3.6` reopens from DONE to NOT DONE** until the builder makes these two green; §5's mutant pass for this property is owed once a fix exists. `24EXP-P3` stays OPEN (this tree's reviewer does not close a prover-filed finding; closing requires the gate to go green against a real fix, builder's next round). |
| 2026-10-12 | Authored executable E1–E9 gates (REVIEW-EXP-r2) | §7's own "opening task of the NEXT reviewer round"; see §7 above for what each file covers and what remains owed (the real mutant pass against a concrete renderer, H-L36-home). Also fixed `gates/antipattern`'s a03 ledger (`services/classification.NewScheme`/`UnknownMark`, landed round 1, builder hand-back `REPORT-EXP-b1.md`) — recorded in `REVIEW-EXP-r2.md`, not here (a different gate's ledger). |
| 2026-10-12 | **PARTIAL acceptance (REVIEW-EXP-r5).** Real mutants written and RED against committed `services/export/export.go` for E1 (held + envelope-binding), E2, E5, E7 — `sh scripts/mutants.sh --apply-all gates/L3.6` passes for those five mutants. **E3/E4/E6/E9 are NOT accepted**: `services/export` has zero concrete `RenderFunc` anywhere (`Shell` only takes one injected); §7's own named mutants (`g-l36-e4-max-to-min`, `g-l36-e3-unknown-dropped`) remain demonstrated only against this file's reference renderer, not product code, because there is no product renderer to point them at. This is an acceptance-reading call, not a relaxed gate: `docs/02` L3.6 explicitly requires appliance-rendered PDF/A output, so a Shell with no renderer has not delivered the unit. Recorded also in `ops/conductor/EXPORT-TREE.md` ("Known gaps for the merge") for the eventual merge. Unit is NOT DONE; next builder step is a concrete in-bundle `RenderFunc` (addendum's font/no-subprocess constraints), then the reviewer amends `g36e3469_renderfunc_contract_test.go` to exercise it and writes the two named mutants for real. |
| 2026-10-12 | **The amendment this file's own §7 predicted (REVIEW-EXP-r6).** The builder delivered a concrete, in-bundle, deterministic `RenderFunc` (`services/export/render.go`'s `NewDefaultRenderFunc`, `REPORT-EXP-b4.md`). `g36e3469_renderfunc_contract_test.go` is amended: a new `TestG36E3E4E6E9_RealRendererSatisfiesTheContract` runs the SAME `l36RenderFuncContractViolations` checker (unchanged) against `export.NewDefaultRenderFunc(superconductor.ExportFontTTF())` instead of only the reference renderer — the recorded amendment, not a new gate. §5's two outstanding named mutants, `g-l36-e4-max-to-min` and `g-l36-e3-unknown-dropped`, are now written for real against `services/export/render.go` (`gates/L3.6/mutants/`) and targeted at this new test. `sh scripts/mutants.sh --apply-all gates/L3.6` run in full (7 mutants: the five already-accepted E1/E2/E5/E7 plus these two) — see `REVIEW-EXP-r6.md` for the verbatim result. Also cleared the a03-ledger block this delivery had re-triggered: `services/classification/UnknownMark` discharged (its predicted production caller, `render.go`'s `buildSidecar`, now exists); `services/export/NewDefaultRenderFunc` and the root package's `ExportFontTTF` added as two NEW zero-production-caller rows, same `24HOME-P1` "ahead of its consumer" shape as `NewLocalDestination`/`NewShell` — `POST /v1/export`'s prepared diff is still the only thing that would call either. If the mutant pass is clean, **this unit is DONE**: every E1–E9 property is gated and mutant-certified against committed product code (E8 is a census, needing no mutant by its own §4 note). |
