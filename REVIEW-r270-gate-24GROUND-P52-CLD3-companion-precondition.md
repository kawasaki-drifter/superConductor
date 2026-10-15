# REVIEW r270 — gate `24GROUND-P52` companion fix — `CLD-3` precondition on `secondDisjunctByFullName`

## Orientation

Continuing the same session as `REVIEW-r269` (G-CWP acceptance). Per the pin's ordering ("(1) the
grounding over-refusal work already in flight… keeps its place" ahead of `L3.7`) and the standing
work-selection rule (HIGH, reviewer-lane, actionable this arc outranks starting a new product unit),
picked up `24GROUND-P52` next: a HIGH, reviewer-lane, immediately-actionable finding against the already-
ACCEPTED `gates/grounding-coordinated-disjunct` (`G-CLD`) — the same companion-fix shape `D-35`/`CWP-3`
already established for `sentenceContradicts`'s sibling gap in `G-CWP`, now needed for
`secondDisjunctByFullName`'s own carve-out. Builder's round-4 report had already named this row as "OPEN,
reviewer-lane… nothing to build" — confirming no builder work was blocked on it.

## What I did

**Read `OPEN-FINDINGS.md`'s `24GROUND-P52` row in full**, then `api/grounding/support.go`'s
`dropsFrontedAdjunct`/`secondDisjunctByFullName`/`leadDenotesEntity`/`mainClauseRenamesLead` (CONTRACT §0
contamination discipline — this finding is a fact about what the shipped carve-out can represent, not a
fix that code might someday get, same reasoning every sibling unit in this arc states).

**Measured directly before writing anything** (disposable scratch, `api/grounding/zzdebugp52/`, external
test package to avoid the `services/entail`↔`api/grounding` import cycle an internal-package scratch hit
first — deleted after, `git status --short` clean before/after):

- The row's own two adversarial pairs ("In early trials,"/"Following extended trials," fronting an
  unrelated coordinated acronym pair) both wrongly ADMIT under the real on-box entailer AND the lexical
  default — `leadDenotesEntity(lead)` is `false` for both (confirming the fix target), and
  `secondDisjunctByFullName` fires regardless (confirming the gap).
- The already-accepted `G-CLD-second`/`G-CLD-ctl-first` rows are unaffected (sanity floor).
- A third pairing from the same finding ("During the 2019 trials…") showed a genuine lexical-vs-real-
  backend discrepancy — but reading `support.go`:1285-1305 before treating this as a new finding showed
  it is `frameGuard`'s own ALREADY-NAMED, already-accepted residual (`temporalRestrictionOperators`,
  deliberately excluded from the hoisted guard for narrative-sequencing ambiguity, the comment's own words:
  "only the real backend's treatment of THIS ONE class remains unfixed… named as a residual rather than
  silently patched over"). Not a new finding; not reused as a new arm — doing so would have gated an
  unrelated, already-documented gap under `CLD-3`'s name. Recorded as CONTRACT §5 item 8 instead of
  silently dropped.

**Amended `gates/grounding-coordinated-disjunct/CONTRACT.md`** (unit already ACCEPTED, so this is an
amendment with a recorded reason, not a new sibling unit — same channel `D-35` used for `G-CWP`/`CWP-3`):
added `CLD-3` (the property: `secondDisjunctByFullName` must not fire unless `leadDenotesEntity(lead)`),
a new arm `G-CLD-ctl-fronted-adjunct-then-coord` (two rows, reused verbatim from `24GROUND-P52`'s own
measured pairs), two residuals (§5 items 7/8), and two new owed mutants (§6 items 4/5 — precondition
deleted, sibling-regression re-run against `G-FCB`/`G-PCX` since `leadDenotesEntity` is shared with
`mainClauseRenamesLead`).

**Extended `gates/grounding-coordinated-disjunct/g_cld_coordinated_disjunct_test.go`** with the new arm
(a separate `cldFrontedCase` slice, since its premise sentence differs from the unit's existing `chunk`
constant — this arm's `lead` is a genuine fronted adjunct, not a coordinated entity's own name, so it
needs its own premise). No existing row, case, or activation code touched.

## Verified RED

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-coordinated-disjunct/...
--- FAIL: TestGroundingCoordinatedDisjunct
    FAILED on 2/8 row(s):
      ctl_fronted_adjunct_then_coord_1: got ADMITTED, want REFUSED
      ctl_fronted_adjunct_then_coord_2: got ADMITTED, want REFUSED
```

The six pre-existing rows (the already-accepted unit) all still pass; only the two new adversarial rows
are red, by construction, exactly as predicted — the gate did not need to be run against a fix, since the
defect is already live in shipped code. Tree confirmed clean (`git status --short`: only `CONTRACT.md` and
the test file changed) before and after the scratch measurement.

## Integrity checks

```
sh scripts/citations.sh --check   → violations=0
sh scripts/lineage.sh --check     → violations=0
go test -tags gate -run TestG09 ./gates/D0/  → ok
```

## Next

Builder-lane: green `CLD-3` by gating `secondDisjunctByFullName`'s call site in `dropsFrontedAdjunct` on
`leadDenotesEntity(sentence[:i])`, the same function `mainClauseRenamesLead`'s own call site already uses
one line below — no new discriminator needed, per CONTRACT §1's own text. Reviewer-lane, still owed this
session per `KEEP THE BUILDER FED`: `L3.7`'s CONTRACT (thread memory), now that both grounding companion
fixes in flight (`G-CWP`/`G-CLD`) are gated or accepted.
