# REVIEW r280 — ledger hygiene (five stale closures), gate `24GROUND-P55` (`G-ALS`), amend `gates/grounding-frame-precision` for `24GROUND-P46`/`P53`, file `24GROUND-P56`

## 0. Orientation

Fresh session, read per the reviewer prompt: `git log -8`, `docs/README.md`, the newest `REVIEW-r279-*.md`
(T9 mutant-pass acceptance for `24THREAD-P1`), `ops/conductor/ADDENDUM.md` in full, `OPEN-FINDINGS.md`.

**The ledger was badly out of date.** Five OPEN rows (`24GROUND-P49`, `P50`, `P51`, `P52`, `P54`) describe
defects that are **already fixed and accepted** — I found this by git-log archaeology (`git log --oneline
--all | grep -i P50` etc.) before trusting any row's `OPEN` label, per this file's own rule ("an `OPEN`
row's body is authoritative... not its age" cuts both ways: age without re-verification is not authority
either). Each closure below is independently re-verified against the actual commit/test evidence, not
asserted from a report. Status closure is delegated to the reviewer lane (`OPEN-FINDINGS.md`'s own rules
section, `D-16`); each closure is labelled `delegated` in the ledger itself.

Per the work-selection rule (HIGH before MED, v1-integrity defects outrank v1-dogfood rows), and the
`ops/conductor/ADDENDUM.md` §4 GUARD MODEL pin ("`24GUARD-P2`... does not displace `24GROUND-P53`"), the
live HIGH-severity, over-admission (unsafe-direction, `docs/00` §3) grounding findings took priority this
round over `24GUARD-P2`/`24ROSTER-P1`/`24CITE-P3`.

## 1. Ledger closures (delegated)

| row | what it actually was | evidence |
|---|---|---|
| `24GROUND-P49` | Fixed as new sibling unit `gates/grounding-headop-scope` (G-HOS). | gated `94ecd60ab`, built `2025d3857`, accepted `ec11bed2f` |
| `24GROUND-P50` | Fixed as `FRA-3` amendment to `gates/grounding-fronted-redundancy`. | gated/built `658cfa58f`, accepted `REVIEW-r267` (`f3ba49b46`) |
| `24GROUND-P51` | Companion fix (`CWP-3`) landed and accepted; `D-35`'s hold discharged. | accepted `REVIEW-r269` |
| `24GROUND-P52` | Fixed as `CLD-3` amendment to `gates/grounding-coordinated-disjunct`. | gated `3abdfc59e`, built `ddb6c40b7`, accepted `REVIEW-r271` |
| `24GROUND-P54` | Fixed as `CWP-4` pronoun-precondition amendment to `gates/grounding-contradiction-wire`. | gated `REVIEW-r273`, accepted `REVIEW-r275` |

None of these closures required reading `gates/` content I had not already read for this round's own new
work — each was verified by `git log --all` for the fix commit plus reading the cited `REVIEW-r26x.md`
acceptance file directly (not trusted from its title).

I did **not** close `24GROUND-P46` or `24GROUND-P53` — both are genuinely still open after this round's
work (see §3). I appended reviewer notes to both naming exactly what this round covered and what remains.

## 2. Gated `24GROUND-P55` — new unit `gates/grounding-acronym-lead-scope` (`G-ALS`)

`leadNamesOwnAcronym`, the oldest of `dropsFrontedAdjunct`'s three fronted-segment carve-outs, never
received the `leadDenotesEntity` precondition its two younger siblings (`FRA-3`, `CLD-3`) already carry.
Per CONTRACT §0 discipline: measured by direct isolation BEFORE freezing the fixture — temporarily adding
`leadDenotesEntity(sentence[:i]) &&` to the call site (`api/grounding/support.go:2749`), confirmed it flips
both finding rows to correctly refused while leaving the control row unaffected, then reverted
(`git diff` confirmed byte-clean before writing a line of the CONTRACT).

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGroundingAcronymLeadScope ./gates/grounding-acronym-lead-scope/
  G-ALS-lex FAILED on 2/3 row(s): find_1, find_2 (both wrongly ADMITTED)
```

`G-ALS-ctl` passes. No real-backend arm is owed (same reasoning as `G-HOS`/`G-FRA`/`G-CLD`: the mechanism is
backend-independent by hoist structure, not independently re-confirmed against the real entailer this round
— named as a residual, §5 item 3).

Regression check — `gates/grounding-fronted-redundancy`, `-coordinated-disjunct`, `-premise-construction`,
`-headop-scope` all re-run unmodified:

```
ok  	superconductor/gates/grounding-fronted-redundancy
ok  	superconductor/gates/grounding-coordinated-disjunct
ok  	superconductor/gates/grounding-premise-construction
ok  	superconductor/gates/grounding-headop-scope
```

No mutant owed at authoring (the finding is already RED against shipped product); three owed at
acceptance (§6), including the shared-function regression discipline this whole arc uses.

## 3. Amended `gates/grounding-frame-precision` (`G-FPR`) — `FPR-3`/`FPR-4`, against `24GROUND-P46` and `24GROUND-P53`

`24GROUND-P46` (prover pass 207) found the original three-word fix (`states`/`target`/`reports`) does not
generalize. `24GROUND-P53` separately named nine `frameGuard` operator words whose ordinary sense still
causes over-refusal. I picked the two words with a clean **syntactic** (not semantic) discriminator in the
same idiom `frameOperatorSenseActive`'s existing cases already use — `future` (ordinary noun, `"the future
of X"`) and `provided` (passive verb, `"provided for/by X"`) — and declined `could`/`can`/`may`/`likely`/
`shall`/`approximately`/`nearly`/`draft`/`plans`/`claims` this round, named as an explicit residual rather
than guessed at.

Measured BOTH backends before freezing the fixture (the real on-box NLI specialist artifacts were
available, so this did not wait for acceptance):

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGroundingFramePrecision ./gates/grounding-frame-precision/
  GFPRlex:  FAILED on 2/11: future_admit, provided_admit (both wrongly REFUSED)
  GFPRreal: FAILED on 2/11: future_admit, provided_admit (same two, same reason, under the real entailer)
```

The two new control rows (`ctl_future_irrealis`, `ctl_provided_condition`) and all seven pre-existing rows
pass on both arms — the amendment's own corollary (`FPR-2`-equivalent, `FPR-3`/`FPR-4`'s own text) and the
original fix are both unaffected.

## 4. A fourth defect found and NOT folded in — filed as `24GROUND-P56`

While building the `provided` control row I tried the natural TRAILING phrasing first (*"The device will
restart automatically, provided the fault clears within 30 seconds."* ⊢ *"The device will restart
automatically."*) and measured it **wrongly ADMITTED** — a live over-admission, not the refusal I expected.
Moving the same condition to LEADING position (*"Provided the fault clears..., the device will restart
automatically."*) correctly refuses. This is a different mechanism entirely: `frameOperatorsScoped`'s
trailing-clause overlap exemption (`G-FCB`/mechanism (c)) is correct for ATTRIBUTION/EVIDENTIALITY-class
operators (a trailing hedge on a sub-fact the claim doesn't draw from) but wrong for CONDITION-class
operators, which condition the whole preceding clause regardless of lexical overlap — the same way a
LEADING condition always does unconditionally. I did not fold this into the `G-FPR` amendment (different
function, different fixture axis — asserting both an admit and a refuse on the same word pair in different
clause positions in one unit would conflate two mechanisms) and I did not gate it this round (time; it
needs its own CONTRACT amendment to `gates/grounding-frame-clause-boundary`). Filed as `24GROUND-P56`,
reviewer lane, next in this family's queue.

## 5. The builder was right about, and found correctly

Not this round's own finding, but worth re-stating since I leaned on it directly: `REVIEW-r271`'s builder
report (`"no new discriminator needed"`) — reusing `leadDenotesEntity` verbatim for `CLD-3` rather than
inventing a second mechanism — is exactly why `G-ALS`'s own fix-shape could be isolated with confidence on
the first attempt: one function, one missing call-site guard, nothing to invent.

## 6. My own errors, named

- Nearly filed `provided_ctl` (trailing form) as this unit's own control row for `FPR-4` before measuring
  it — it is wrongly admitted today, which would have frozen a FALSE control into the CONTRACT (a row
  asserted `⊬` that is actually, measurably, `⊢`). Caught only because I measure every row before freezing
  it, per this arc's own standing discipline — not because I suspected the gap going in.
- Spent time on `could`'s ordinary-vs-epistemic distinction before concluding no clean syntactic tell
  exists and dropping it; recorded as a residual rather than silently omitting it.

## Integrity checks (this round, independently re-run)

```
sh scripts/citations.sh --check        -> CENSUS: cited=437 resolving=432 known-unrouted=5 violations=0
sh scripts/lineage.sh --check          -> LINEAGE: files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
CGO_ENABLED=1 go build ./...           -> clean
CGO_ENABLED=1 just tripwire            -> TRIPWIRE: deterministic subset GREEN (foreground via Monitor, to completion)
```

`OPEN-FINDINGS.md` diff line count: 457 → 458 (net +1, exactly one new row added; every other change is
in-place text, confirmed via `git diff --stat` before committing — `docs/00`'s own after-edit check).

## Next

`24GROUND-P55` (`G-ALS`) and the `G-FPR` amendment (`24GROUND-P46`/`P53` partial) are both builder-ready:
gated, RED, CONTRACT-frozen. `24GROUND-P56` is reviewer-owed (gate `gates/grounding-frame-clause-boundary`
for the CONDITION-class trailing-scope gap) and is next in this family's queue, ahead of `24GUARD-P2` per
the standing pin ("ranks after `24THREAD-P1`; does not displace `24GROUND-P53`") — the `P53` family is not
yet at its own measured bar (41/46 + 8/8) and both over-admission findings from this round outrank it by
the asymmetry rule.
