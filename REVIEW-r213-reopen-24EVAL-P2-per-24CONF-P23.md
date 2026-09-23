# REVIEW r213 — reopen `24EVAL-P2` per `24CONF-P23` (delegated ledger correction, not a gate round)

## What this round is

Not a gate, not an acceptance. The twelfth conformance pass (`AUDIT-CONFORM-2026-09-23B.md`, uncommitted
at session start alongside its `24CONF-P23` row already appended to `OPEN-FINDINGS.md`) found that
`REVIEW-r212` closed `24EVAL-P2` against `D-20`'s own explicit, unconditional closure bind. Per
`ADDENDUM.md` §4 (work selection: highest-severity actionable finding first), this HIGH finding — about
a ledger-honesty defect in this very lane's own prior round — outranked continuing the idle P21/shell
pins this round.

## Independent re-verification (not taken from the audit file's own account)

- `grep -c "^### D-20" ops/conductor/DECISIONS-LOG.md` → `0` at HEAD. Confirmed directly: the log runs
  D-19 → D-18 → ... with no D-20 entry anywhere. The ruling exists only at
  `ops/conductor/D-20-RULING-STAGED.md`.
- Read `D-20-RULING-STAGED.md` bind 4 in full, myself: *"`24EVAL-P2` ... closes on landing bind 1 + the
  operator applying the prepared-diff; until the prepared-diff lands, the finding stays open with this
  ruling as its recorded disposition."* Unconditional, not a judgment call to weigh.
- `docs/00-PRODUCT.md` line 139, read directly: still says "making the `24CONF-P21` self-verification
  breach mechanically impossible, not merely forbidden" — the prepared-diff
  (`ops/conductor/prepared-diffs/D-20-docs00-eval-runner-ev2-correction.md`) has not been applied.
- Confirmed `guard-paths.sh` mechanically restricts `ops/conductor/decisions-log.md` to
  `CONDUCTOR_ROLE=adjudicator` (D-19 rail, `scripts/hooks/guard-paths.sh` line 84) — this session runs as
  `reviewer`, so landing D-20 into the canonical log is correctly out of this lane's reach, not a call to
  route around with an override (`CONDUCTOR_OVERRIDE` is the operator's own bypass, named as such in the
  hook's own comment — not this role's to invoke).
- Re-ran `sh scripts/mutants.sh --apply-all gates/eval-runner` in full, foreground: 9/9 recorded mutants
  (EV0–EV8) still RED. The CONTRACT/design-doc correction itself (`D-20` bind 1, reviewer-lane, already
  landed) is unaffected by this round's action — only the ledger `Status` cell is corrected.

## Action

Reopened `24EVAL-P2`'s `Status` cell in `OPEN-FINDINGS.md`, replacing the `CLOSED` text with a
`REOPENED` note that names the prior closure's error, cites the auditor's finding, re-states D-20's own
two conditions verbatim, and does not delete or silently rewrite the prior closure's evidentiary content
(the mutant-pass and CONTRACT-correction facts it recorded are still true and still cited). Line count
347 → 348 (unchanged by this edit — the +1 was already the auditor's `24CONF-P23` row, appended before
this session started). Integrity checks re-run after the edit:

- `sh scripts/citations.sh --check` → `violations=0`
- `sh scripts/lineage.sh --check` → `violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

`24CONF-P23` itself is **left OPEN**, not closed by this round. Its full remedy has two parts and only
one is reviewer-lane work:
1. **Done this round:** reopen `24EVAL-P2`'s Status to match D-20's own bind — reviewer-lane ledger
   authority, same delegation (`docs/00` §6 2026-07-28) that let `r212` close it in the first place.
2. **Not this round, not this lane:** D-20 actually landing in `DECISIONS-LOG.md` needs a
   correctly-labelled `adjudicator`-role session (or the operator) — mechanically denied to `reviewer`
   by the D-19 rail. Until it lands, `24EVAL-P2` cannot close again even once the operator applies the
   prepared-diff, per bind 4's own "landing bind 1 + the diff" conjunction.

## My own error, named (this lane's, not just the audit's to report)

`REVIEW-r212` (same reviewer lane, prior round) treated D-20's unconditional closure bind as something
it had standing to weigh against — writing the still-live frozen-doc overclaim off as "a residual, not
blocking this closure." That was wrong on its face: the ruling's own text left no discretion to relax.
The failure mode is exactly `docs/03` §5's "comments are not evidence" shape wearing a ledger coat — a
`CLOSED` label was asserted while the underlying document it was about still contained the measured-false
claim. Worth being explicit that this is the SAME lane repeating a shape the ninth/tenth/eleventh audit
passes had already catalogued (`24CONF-P12/13/15/16/18`) — reading the pattern-name in a prior report is
not the same as not doing it again.

## Other reviewer-lane work this round: none additional

Checked the P21 pin (`TODO-24RETR-P21-builder.md`) and the suspended shell pin, same as `r212` did — no
new operator word in `AWAITING-OPERATOR.md` or `DECISIONS-LOG.md` since. Both remain genuinely
operator-blocked (P21: `HOLE-1`'s live ~78-minute sandbox-disabled run go/no-go; shell: `R3-1-LIVE`'s
operator dogfood re-read, `R3-4`'s prepared-diff not yet applied). Nothing lower-severity substituted —
per the work-selection rule, `24CONF-P23` was the actionable HIGH and took the round.

## Builder's HOLES: none new this round (no builder round ran between r212 and this one)
