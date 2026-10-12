# REVIEW-EXP-r7 — `surface/export` tree, round 7: `24EXP-P3` gated — `gates/L3.6` E7 strengthened; unit reopens NOT DONE

*Tree: `surface/export`. Orientation per `docs/03-METHOD.md` §1/§2: `BUILD-QUEUE.md` TREE SCOPE is empty
(`REPORT-EXP-b5.md` §4 — both `Q-L2.7` and `Q-L3.6` green, no third gated unit in this tree's queue). Per
this role's own §2, "the newest unit is done ⇒ gate the next unit" does not apply (no next unit exists in
this tree's queue) — but `OPEN-FINDINGS.md`'s `24EXP-P3` (prover pass 2, HIGH, filed `aa6c3e44a`) is an
OPEN row explicitly routed "Reviewer lane to decide the staging/rollback shape and author the
filesystem-state gate" — per this role's own prompt, "An OPEN row whose lane is REVIEWER is your work —
treat it exactly like a frontier unit." That is this round's work.*

## Orientation

`24EXP-P3` (`AUDIT-FINDINGS-2026-10-12-EXP-L3.6.md`): the prover measured, against real committed
`services/export` code, that `Shell.Export`'s sequencing (`render` → `writeArtifact` → `record`,
`export.go:154-170`) lets a `record()` failure — or a mid-`writeArtifact` failure — leave a complete,
signed, classified PDF and sidecar sitting on `dest` with zero append-only record entry. The already-
accepted `g36e7_record_test.go`'s `TestG36E7_ARecordFailureIsNotReportedAsSuccess` drives exactly this
scenario and is green, because it asserts only `Export`'s return value, never the filesystem state the
same call leaves behind — the "outcome without the path that produced it" proxy shape `docs/06-AUDIT.md`
§0 names.

Re-verified before acting:
```
git status --short                                           # only pre-existing DIGEST/AUDIT-CONFORM dirt, not mine
CGO_ENABLED=1 go build ./...                                  # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...  # PASS, all 16 existing subtests, unit as r6 left it
```

## 1. Why this is a legitimate amendment to a FROZEN, already-accepted gate

`docs/03-METHOD.md` §4: "Once a unit's code exists, its gates are FROZEN. Changing one requires a recorded
reason... Adding a gate at acceptance is legitimate only when the acceptance itself exposed a hole in the
protocol." `gates/L3.6` was declared DONE in `REVIEW-EXP-r6.md`/`REPORT-EXP-b5.md`. The prover's
acceptance-adjacent pass is exactly the "acceptance itself exposed a hole" case: the CONTRACT's own E7
text ("the export is a recorded event... the record is what the audit reads") promises more than any
existing gate checks, and no accepted mutant targets the write-before-record sequencing because no
CONTRACT clause named the sequencing itself as a property. This is not weakening a gate (nothing is
removed or loosened) and not a new signature (`CONTRACT.md` §2 is unchanged — the fix lives in
`Shell.Export`/`writeArtifact`'s sequencing, not in a new seam).

## 2. What was added

`gates/L3.6/g36e7b_record_atomicity_test.go` — two new tests, both asserting FILESYSTEM STATE (not
`Export`'s return value, which `g36e7_record_test.go` already covers):

- `TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk` — the common case the prover flagged as "the one that
  matters": a healthy destination, a renderer that succeeds, only `record()` fails. Asserts neither the
  PDF nor the sidecar remain on disk after `Export` returns.
- `TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk` — the PDF write succeeds, the sidecar write
  fails (forced via a directory collision at the sidecar's own path — deterministic, not a flaky
  disk-space simulation, same device-shape the prover's own probe used). Asserts `record()` never ran
  (correct) AND the PDF half is not left behind either.

Both are **RED at HEAD by construction** — not a mutation of working code, a direct measurement that the
committed code does not yet hold the property:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestG36E7b' ./gates/L3.6/...
--- FAIL: TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk (0.00s)
    ...record failed, and the rendered PDF is still sitting on disk at ".../env-e7b-a.pdf" with NO
    append-only record entry for it...
--- FAIL: TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk (0.00s)
    ...the sidecar write failed, and the PDF half is still sitting on disk at ".../env-e7b-b.pdf" with
    no record entry...
```

Every other existing `gates/L3.6` test still passes unchanged (`go test -tags gate -count=1 -v
./gates/L3.6/...`: 16 PASS, 2 new FAIL, nothing else moved) — confirms the amendment touches only the
new property, not any accepted one.

`gates/L3.6/CONTRACT.md` amended: §4's E7 row gains the strengthened text (quoted above, with "added
REVIEW-EXP-r7" so the provenance is visible in the frozen document itself, not just this report); §8 gets
a new change-log row recording the reason, the mechanism (no new signature), and the unit's new status.

## 3. Unit status — `gates/L3.6` REOPENS from DONE to NOT DONE

This is a downgrade, not a new finding against the builder: `REPORT-EXP-b5.md`'s "DONE" was correct
against the CONTRACT as it stood at the time. The CONTRACT itself just got stricter, exactly as `docs/03`
§4 allows. Per this role's own charter ("never say a thing is done because it looks done" — including
things I myself said were done), I'm recording the downgrade plainly:

| id | status |
|---|---|
| E1, E2, E5, E8 | unchanged, ACCEPTED |
| E3, E4, E6, E9 | unchanged, ACCEPTED (r6) |
| E7 | **PARTIAL** — the original three properties (runs once, correct hashes; does not run on refusal; a record failure is reported as failure) stay ACCEPTED and mutant-certified (`g-l36-e7-record-failure-swallowed`, RED, unchanged). **The strengthened atomicity property is NOT yet accepted** — `g36e7b_*` is RED at HEAD, owed to the builder. |

`24EXP-P3` stays **OPEN** in `OPEN-FINDINGS.md` — this tree's reviewer does not close a prover-filed
finding by authoring its gate; closing it requires the gate to go GREEN against a real fix, and then a
mutant pass against that fix, neither of which has happened yet.

## 4. The shape of the fix — named as a property, not prescribed as code

`AUDIT-FINDINGS-2026-10-12-EXP-L3.6.md`'s own "shape of the fix" section names two valid approaches:
roll back whatever `writeArtifact` already wrote on any later failure in the same `Export` call, or
record-or-durably-stage before/atomically with the destination write. The gate asserts only the
OBSERVABLE end state (no artifact bytes reachable on `dest` when `Export` returns an error) and is
agnostic between them — deliberately: prescribing "call `os.Remove`" would be writing product code, which
this role never does. A staging approach that needs a new signature beyond `CONTRACT.md` §2 is not
foreclosed, but would itself be a `CONTRACT.md` amendment the builder should raise in its own report, not
assume.

## 5. What the prover was right about

The "Variant B" framing — "no destination malfunction at all... the one that matters" — is the correct
emphasis and shaped both new tests' ordering (B-style scenario first, named `g36e7b`'s primary test). The
prover's own cleared probe (hostile `envelopeID` path-traversal into `writeArtifact`'s path join) is sound
as read — `cmd/scd/verbs.go:1309`'s `genID()` is the only production source and is 32 hex chars — and is
correctly not re-litigated here; nothing in this round's gate touches path-traversal, only sequencing.

## Verification run this round (verbatim where it matters)

```
CGO_ENABLED=1 go build ./...                                                    # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestG36E7b' ./gates/L3.6/... # 2 FAIL, both RED for the named reason
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...                   # 16 PASS (unchanged), 2 FAIL (new)
sh scripts/citations.sh --check                                                 # CENSUS: cited=422 resolving=417 declared=0 violations=0
sh scripts/lineage.sh --check                                                    # files=421 json-bindings=11 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/              # ok
just tripwire                                                                    # TRIPWIRE: deterministic subset GREEN
git status --short                                                               # only this round's two files, plus pre-existing other-lane dirt untouched
```

No `--apply-all` mutant run this round: there is nothing to mutate yet (no fix exists); a product mutant
against the eventual rollback/staging fix is owed at the NEXT acceptance round, same discipline
`REVIEW-EXP-r5.md`/`r6.md` already used for E3/E4 while no concrete `RenderFunc` existed.

## Holes

- **Carried forward, unresolved by design (not this tree's to fix):** `24EXP-P1` (ingestion schema gap,
  main-tree `24CORPUS-P1`); `gates/L3.8` (main tree); `24EXP-P2` (process, LOW, routed to
  reviewer/adjudicator for the `guard-bash.sh` hook extension — not mine to rule on, no gate work implied).
- **New, owed to the builder:** `gates/L3.6/g36e7b_record_atomicity_test.go` — make both tests green
  without weakening any accepted E1–E9 property, then this lane writes and runs the atomicity mutant(s)
  (e.g. restoring the write-before-record ordering, or removing the rollback) against the real fix.
- **Still open, unchanged:** `H-L36-home`, `H-L36-live-mount`, `H-L36-operator-id-derivation`,
  `H-L36-pdfa-conformance`; no prepared diff yet for `POST /v1/export`'s `docs/07` row;
  `services/export.NewDefaultRenderFunc`/`ExportFontTTF` still callerless pending that wiring.
