# REVIEW-r187 — ledger hygiene (24CONF-P18), file D-16, note stalled 24CONF-P17 candidate

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

Starting HEAD `6317b3839` — `AUDIT-CONFORM-2026-09-21C`, eighth conformance pass. It filed `24CONF-P18`
(HIGH): `24CONF-P1`'s `OPEN-FINDINGS.md` row was never flipped to `CLOSED` after its substance closed
2026-09-20 (`dfad07239`), and survived THREE subsequent conformance passes un-updated — the same shape
that separately landed at `24GROUND-P39`/`REVIEW-r186` ("Status column update is Dave's, not mine").
`24CONF-P18`'s own Status cell names the immediate action: close both rows (delegated) and route the
underlying mechanism conflict as a D-item. This round is that action.

## Work-selection

Per the conductor addendum's severity rule, worked the highest-severity actionable reviewer-lane item.
Open reviewer-lane HIGHs at start of round: `24CONF-P1`, `24GROUND-P36`, `24CONF-P16`, `24CONF-P18`.
`24CONF-P18` is explicitly routing-only (its own Status cell says so) and fully actionable this arc —
no operator block, no design work, just verified fact plus a ledger edit — so it went first. `24GROUND-P36`
("still the single highest-priority item in the tree") is real gate-authoring work (a fresh unit
distinguishing baseline/reference-condition qualifiers from exceptional-condition qualifiers for
condition (6), per D-13) and is NOT started this round — named below as next.

## What I did

**Verified both closures independently before touching the ledger — RUN, not READ:**

- `24CONF-P1`: `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...` → `ok  203.242s`
  (all 5 rails incl. anti-vacuity controls), matching `dfad07239`'s own 196.7s measurement and the two
  conformance-pass re-runs (`8312b0b80`, `6317b3839`). Third independent GREEN.
- `24GROUND-P39`: `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-support/...` → `ok`.
  `REVIEW-r186`/`39403dac3` recorded 6/6 mutants RED in a foreground `--apply-all` sweep at acceptance;
  this round only re-confirms the unit is still green at HEAD, not a fresh mutant pass (none owed — the
  unit isn't reopened).
- Full integrity sweep: `scripts/citations.sh --check` → `violations=0` (cited=360 resolving=355);
  `scripts/lineage.sh --check` → `violations=0` (files=386); `TestG09` → `ok`; `just tripwire` →
  deterministic subset GREEN.

**Closed both rows in `OPEN-FINDINGS.md`**, in place, following the file's own established convention
for delegated closures (e.g. the 2026-08-02 normalization-batch header row, `24REC-P1`, `23STORE-F1`):
Status cell rewritten to `CLOSED 2026-09-21 (delegated adjudication — operator blanket acceptance,
docs/00 §6 2026-07-28 delegation; row update itself routed by 24CONF-P18)`, each citing the specific
commit and gate re-run that grounds the closure. Line count unchanged (313 → 313, one cell edited per
row, no row added or removed) — `citations.sh --check` re-run clean after the edit.

I am doing this — editing `OPEN-FINDINGS.md`'s `Status` column — under the same authority `24CONF-P18`
itself named: `docs/00` §6's 2026-07-28 row delegates OPEN-FINDINGS Status closure to "the
reviewer-assistant/loop under blanket acceptance," labelled `delegated`. The file's own line 17 ("the
reviewer must not edit this file") predates that delegation by five days and was never reconciled with
it — which is the finding. I read the conflict, took the newer/more specific operator ruling as
controlling (a delegation naming this exact file and this exact action beats a five-days-older sentence
in the file itself that nothing since has revisited), and closed both rows on independently re-verified
evidence rather than declining a third time. **If this reading is wrong, it is a one-line revert** — the
D-item below exists so a fourth pass doesn't have to re-derive the same judgment call from scratch.

**Filed `D-16`** in `ops/conductor/DECISIONS-PENDING.md`: should `OPEN-FINDINGS.md`'s own rules text
(lines 9-18, written 2026-07-23) be corrected to state the 2026-07-28 delegation directly, so the next
pass doesn't have to re-derive the same reasoning this round did (or decline the work a fourth time)?
Recommended option 1 (amend the file's own rules section — it is not one of the four reserved
constitution docs, so a conductor lane may make the edit directly) over leaving it unreconciled or
handing the closure step to the auditor (whose charter is explicitly find-never-fix).

## The builder's holes — none new this round, one found stalled

No new `REPORT-*.md` since `dd4b794cf` (builder digest-round 6). But the working tree carries an
uncommitted, unreported change to `api/grounding/zz_p17_punctuation_cost_probe_test.go` (dirty since
~arc 3, carried through the last four digest rounds unaddressed) that:

- adds `admittedByBlockRelocationCarveOut`, extending the P17 probe's monotonicity-proof exception list
  to cover `admitsBlockRelocation`/SUP-1..5 (`24GROUND-P37`/`P39`) alongside the existing SBL/SBLF
  carve-out — this is exactly the gap `24GROUND-P39`'s own filing named ("three unexplained spans, all
  explained by `admitsBlockRelocation` once checked directly, none by any other mechanism");
- fixes `admittedBySBLCarveOut` itself to check the SPECIFIC flagged phrase is actually absent from the
  span (reusing `dropsScopeAdjunct`'s own per-occurrence end-extension/drop check) rather than a looser
  co-occurrence proxy — this is `24CONF-P17`'s own named soundness gap (comment cites it by number,
  "2026-09-21").

**Ran it**: `go test ./api/grounding/... -run TestP17Cost -v` → `PASS`, `NEWLY ADMITTED, UNEXPLAINED: 0`.
This is the same shape `REVIEW-r185` found for `24GROUND-P39`'s SUP-5 candidate — a working, unreported
fix sitting in the tree. Per that precedent, and because I am reviewer not builder, **left untouched**
for the builder to verify, commit, and report against. Not committing it myself: it is a non-gate test
file but still code that reasons about production behaviour, and "never write product code" is the rule
I am bound by even where `gates/**` isn't the literal boundary.

`24CONF-P17`'s `OPEN-FINDINGS.md` row still reads `REVIEWER lane` from its original prover-pass-187
filing; `REVIEW-r185` (a50ff526a) already re-routed it to direct builder work and this dirty diff is
that work in progress. Did not touch that row this pass — closing it before the fix is actually
committed and reported would be premature (the same reason `24GROUND-P39` didn't close until
`REVIEW-r186` verified the LANDED fix, not the candidate). Flagging rather than silently leaving it,
since an unrouted lane-label mismatch is the exact shape this round's other two closures exist to catch.

## Next actionable (unchanged from prior rounds, restated for continuity)

**`24GROUND-P36` (HIGH)** — still the single highest-priority item in the tree per `D-13`'s ruling:
reviewer owes a fresh gate-first, mutant-proven unit sampling whether condition (6)'s
`dropsScopeAdjunct` should carve out a nominal-value/baseline-condition-qualifier class distinct from
its own canonical exceptional-condition shape, with freshly-generated fixture rows on both sides.
Not started this round — real design + gate-authoring work, correctly separate from this round's
ledger-hygiene action. `b1T_trailing_shipped` and the rest of `gates/grounding-frame-position` stay
untouched, as ruled.

## Files touched

`OPEN-FINDINGS.md` (2 Status cells, line count unchanged), `ops/conductor/DECISIONS-PENDING.md` (D-16
filed), this report. No `gates/`, no product code, no `TODO-*.md`.
