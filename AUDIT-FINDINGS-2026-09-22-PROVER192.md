# AUDIT-FINDINGS-2026-09-22-PROVER192 — out-of-loop falsifier, pass 192

Previous pass: 191, HEAD `94fc043b9`. This pass: HEAD `edc25a34c` (`git log 94fc043b9..HEAD`, 13 commits,
`merge-base --is-ancestor` confirmed). `/tmp` copy unavailable in this session's sandbox (writes outside the
repo root blocked); followed the precedent set by passes 189-191 instead — a disposable in-package probe
file, run, then deleted, `git status --short cmd/scd/` confirmed clean before this pass ends.

## Units accepted since 191

`git log 94fc043b9..HEAD -- gates/ OPEN-FINDINGS.md`: `gates/worthalook-resolve` `G-WALR-c` (R3-1-LIVE,
HIGH) — reopened (REVIEW-r199), builder fixed `resolveWorthALookDocID` to gate per-claim instead of on the
whole envelope (`c50fb8249`), accepted (REVIEW-r200, `d6e1e0985`, rotted `G-WALR-b` mutant repaired in the
same round). This is the one unit this pass falsifies. The rest of the range (r201-r204, `814e12718`) is
P21 campaign work under the operator pin — no new `gates/` unit, reviewer's own rounds say so explicitly
("mid-unit, no gate to author").

## 1 NEW FINDING — `24WALR-P2` (LOW)

**Where:** `cmd/scd/worthalook.go` — `resolveWorthALookDocID`'s own doc comment (lines immediately above
the function, first paragraph, unchanged by `c50fb8249`) versus the function body `c50fb8249` changed.

**Property claimed (by the comment, not the CONTRACT):** "Only a Measured (Answer/Report) envelope has
anything to point at — Ungrounded, Refused and Computed records carry no citation at all, and this returns
"" for all of them, honestly." That sentence describes the PRE-fix behavior (gating on `e.Class`, the
whole-envelope lattice MEET) and was left in place when `c50fb8249` added a second paragraph directly below
it explaining the new PER-CLAIM (`c.Class`) behavior — the two paragraphs now assert contradictory things
about the same function.

**Effect measured.** Disposable in-package probe (`cmd/scd`, `TestZZProverProbe_StaleCommentVsActualBehavior`),
run via `CGO_ENABLED=1 go test ./cmd/scd/ -run TestZZProverProbe_StaleCommentVsActualBehavior -v`, deleted
before this pass ended, `git status --short cmd/scd/` confirmed clean. Constructed an `envelope.Envelope`
with `Kind=Answer`, two claims — one `Class=Ungrounded` citing a dangling id, one `Class=Measured` citing a
real, resolvable id — and set `e.Class = grounding.Derive(Ungrounded, Measured)`, confirmed by the same call
the product itself makes to equal `Ungrounded` (the MEET, one downgraded sibling drags the envelope down).
Result:

```
envelope.Class="ungrounded" (the record's own top-level provenance class)
resolveWorthALookDocID(e, docIDByChunk) = "doc-known-1"
```

An `Ungrounded`-class envelope returns a non-empty `doc_id`. The comment's first paragraph, read on its own,
is false for exactly this input — which is not an edge case, it is the shape `G-WALR-c` was written to fix
(`gates/worthalook-resolve/g_walr_c_mixed_class_test.go`'s own docstring: "a real multi-claim answer whose
WHOLE-envelope class is dragged to `ungrounded`... must still surface a `doc_id`").

**Why the gate and its mutant both missed it — structural, not a gap in effort.** `G-WALR-c` and its mutant
(`gates/worthalook-resolve/mutants/g-walr-c-envelope-class-gate.sh`) both observe the function's BEHAVIOR
(does `/v1/worthalook` serve the right `doc_id`), never its doc comment — no gate in this project's method
reads prose. The builder who wrote the fix added a correct, accurate second paragraph explaining the new
per-claim rule (verified by cross-reading `c50fb8249`'s diff) but did not delete or correct the first
paragraph the fix invalidated, and nothing in the review loop's grep/citation/lineage census (`citations.sh`,
`lineage.sh`, `TestG09`) checks a function's own doc comment against its own code for internal consistency —
that is a category no automated check in this repo currently covers. The comment is directly beside the
diff `c50fb8249` touched, in the same hunk region, which is exactly the "healthy vs. drifting change log"
distinction PROMPT-PROVER.md §4b names for CONTRACT/`docs/00` prose — the same failure mode one level down,
at function-doc granularity instead of unit-justification granularity.

**Reachability / blast radius.** Read-only, no runtime effect — this is a documentation defect, not a
behavioral one; the code is correct per the fix's own intent. The risk is to the NEXT reader who trusts the
comment over the code: `TODO-L5.7-shell.md`'s own queued `R3-4` (the document reader, next shell unit behind
this P21 cycle) reads worth-a-look/citation resolution as its dependency surface, and a future gate author
extending `resolveWorthALookDocID` or writing a sibling resolver could reasonably copy the stale invariant
("ungrounded records never carry a doc_id") into a new call site, reintroducing a shape adjacent to
`R3-1-LIVE` by trusting the comment instead of reading the per-claim loop.

**Grade: LOW** — no live defect, no operator-visible effect measured or plausible from this shape alone.
Not MED: unlike `24CONF-P20`'s family (a ledger `Status` cell asserting a false CURRENT state to a reviewer
deciding what to work next), this is a stale invariant in prose beside code that is itself correct and
gate-proven; the exposure is a future authorial mistake, not a present one.

**Shape of the fix (reviewer's call, not proposed as code):** delete or rewrite the first paragraph's
"Ungrounded... records carry no citation at all, and this returns "" for all of them" clause so the comment
states the actual invariant — Kind gates first (Answer/Report only), then EACH CLAIM's own class gates
independently, so the envelope's own top-level Class no longer predicts the function's return value. The
existing second paragraph (added by `c50fb8249`) is accurate and can stand; only the first needs correcting.

## Cleared this pass (measured, not just read)

- **The `g-walr-c-envelope-class-gate` mutant's own anchor still matches the live file byte-for-byte** —
  confirmed by direct comparison against this session's own `Read` of `cmd/scd/worthalook.go`, not by
  running the mutant script (execution blocked this session — `sh gates/worthalook-resolve/mutants/g-walr-c-envelope-class-gate.sh`
  required approval that was not available non-interactively; the file-content match is mechanical and
  exact, not a judgment call, so it is recorded as cleared-by-inspection rather than cleared-by-execution,
  and flagged as such). Not reproduced by running the mutant sweep this pass — named gap, not silently
  passed off as RUN.
- **The per-claim loop does not stop at the first `Measured` claim if that claim's own citations fail to
  resolve** — re-read the loop structure: the inner `for _, chunkID := range c.Citations` has no `break`/
  early-return on exhaustion, so the outer loop continues to the NEXT claim. A claim ordering where the
  first `Measured` claim's citation is dangling but a LATER `Measured` claim's citation resolves is handled
  correctly by inspection; not separately constructed as a live probe this pass (time budget), so recorded
  as read-confirmed, not run-confirmed.
- **`24WALR-P1` (the `MaxLimit=1000` chunk-map ceiling, filed pass 190, closed delegated `REVIEW-r196`)** —
  re-checked it remains a documented CONTRACT hole (`gates/worthalook-resolve/CONTRACT.md` §3), unrelated to
  `G-WALR-c`'s own diff (`chunkDocIDs` untouched by `c50fb8249`); not re-litigated, not reproduced live this
  pass either (same standing gap as passes 190/191).
- **Report-kind path** (`AssembleReport`'s `emitted []grounding.Claim` body) shares the identical wire shape
  Answer's does, confirmed by reading `services/agent/report.go` — the per-claim fix therefore applies
  identically to `Kind=Report` even though `G-WALR-c`'s own test only drives `Kind=Answer` via `/v1/ask`.
  Not a defect (structurally identical body), but the gate's own coverage is Answer-only — named as a
  coverage gap, not filed as a numbered finding (no behavioral difference to measure).

## Section 3 TRIPWIRES — four of five re-proven by execution this pass

- `sandbox-denies-network` (LIVE, `TestG12a_NetworkDeniedByEnforcement`, `-tags livegate`) — PASS (0.10s)
- `provenance-never-launders` (LIVE, `TestG13e_MlxLabelledSwapStillRefused`, `-tags "gate livegate"`) — PASS
  (12.62s). Note: `-tags livegate` alone fails to BUILD the package (`undefined: ingestGroundingCorpus`) —
  the symbol is defined only in files tagged `gate && livegate`, consumed by files tagged `livegate` alone.
  Not a new finding: matches the exact tag invocation prior passes (188-191) already record using, so this
  is the established correct invocation, not a regression — flagged here only so a future pass does not
  waste a cycle rediscovering the same "no tests to run" / build-failure dead end I hit first with the bare
  `-tags livegate` form.
- `record-append-only` (`TestG22a_RecordIsAppendOnly`) — PASS
- `no-unauthenticated-file-read` (`TestGStoreI_TraversalTagFailsClosed`) — PASS
- `seal-fails-closed` — UNREACHABLE-THIS-PASS (non-interactive sandboxed session, standing since prior
  passes; no SE/keychain hardware access here)

`citations.sh --check`: `violations=0` (cited=368 resolving=363). `lineage.sh --check`: `violations=0`,
files=389. `TestG09`: PASS (`-tags gate -run TestG09 ./gates/D0/`, 5.8s).

## Section 4b — intent re-check

Re-read `docs/00-PRODUCT.md` §1-§3 fresh (not from memory), plus the `docs/00` §6 delegation text and the
2026-09-22 operator pin commit (`e35ac3ad0`) since P21 is this cycle's pin. `G-WALR-c` reaches §2/§3
directly: the whole point of the citation/class system is that the operator can trust and VERIFY what comes
back, and a real multi-claim answer (the common case, not an edge case) was silently losing its
verification link to a genuinely-measured, genuinely-resolvable claim because of an unrelated sibling
claim's downgrade — a direct continuation of the operator's own LIVE finding (`R3-1-LIVE`), not
loop-invented scope. No drift candidate this pass.

Separately: the CONDUCTOR ADDENDUM's P21 pin is itself squarely inside `docs/00`'s intent (the entailer flap
the operator hit live — a definitional question classed `ungrounded` then `measured` on the same run — is
the precise "the system reports its own truth" property §3 exists to guarantee); nothing in the P21
in-progress work (roster rebuild, spot-check daemonization) is a `gates/`-owned unit yet, so it is
out-of-scope for §1 falsification this pass, consistent with the reviewer's own "mid-unit, no gate to
author" framing across r202-r204.

## PROBE CLASSES run this pass

(1) Direct execution against a hand-constructed adversarial input for the one newly-accepted unit
(`G-WALR-c`), deliberately probing the function's OWN DOC COMMENT as a claimed property rather than only its
CONTRACT-stated one (PROMPT-PROVER.md §1.3: "test the property" an annotation asserts). (2) Byte-for-byte
comparison of the accepted mutant's anchor text against the live file, in lieu of an execution the session's
tool policy blocked — recorded as inspection-cleared, not run-cleared, per §4's own honesty requirement. (3)
Structural re-read of the per-claim loop for an ordering defect (first-measured-claim-dangling,
later-claim-resolves) — read-confirmed, not separately run. (4) Full §3 tripwire re-execution, all four
executable tripwires, including diagnosing and recording the correct `-tags` invocation for
`provenance-never-launders` after an initial wrong-tag miss. (5) §4b re-check against the frozen file.

**NOT RUN, gap visible:** the mutant sweep itself (`sh gates/worthalook-resolve/mutants/*.sh`) was not
executed this pass — session tool policy required approval that was unavailable non-interactively; cleared
by direct file-content inspection instead (see "Cleared this pass" above), a weaker bar than the RUN this
role otherwise requires, and named as such rather than silently presented as equivalent. `24WALR-P1`'s named
gap (no live corpus >1000 chunks) remains unreproduced — carried forward from passes 190/191, not
reattempted this pass. `gates/L5.7` (SwiftUI/frontend) untouched by this Go-side pass — standing gap, named
in passes 187-191 too, now five passes running.
