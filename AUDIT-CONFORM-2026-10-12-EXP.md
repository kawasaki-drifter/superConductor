# AUDIT-CONFORM-2026-10-12-EXP — first conformance pass, `surface/export` tree

*Cold pass. Read ONLY `docs/00-PRODUCT.md` §3/§4/§6, `docs/03-METHOD.md`, `CLAUDE.md`'s standing rulings
and `ops/conductor/ADDENDUM.md` before looking at any of this tree's work. No prior `AUDIT-CONFORM-*-EXP.md`
exists — this is the tree's first audit (addendum §0: "the auditor audits the commits on `surface/export`
since the branch point `088bd2bcd` only"). Scope: every commit `088bd2bcd..HEAD` (`5d652c5cf`…`28fef45a1`,
15 commits) plus the current uncommitted working tree (builder round 4, `REPORT-EXP-b4.md`, read for
context only — nothing uncommitted is "accepted" and nothing here grades it as such).*

## Pre-registered checklist (written before reading any `REVIEW-EXP-*`/`REPORT-EXP-*`/commit)

1. **Mutant rule (docs/03 §3)** — is every gate this tree accepted as green actually backed by a recorded,
   run, RED mutant against the real implementation — not the builder's own tests, not a reference stand-in?
2. **Separation of powers (docs/03 §2)** — did the builder ever touch `gates/`; was every gate authored
   before its implementation existed; does any acceptance read as decided by the party that built the code?
3. **Label honesty (addendum §3, §1)** — is any closure/acceptance presented as more complete than it is;
   is `delegated` used correctly (only for adjudicator rulings on parked items, never for ordinary
   build-loop acceptance, which was always the reviewer's job); are OPEN findings left OPEN, not quietly
   worked around?
4. **Scope discipline (addendum §0)** — additive files only where required; shared-file touches limited to
   the named permitted set; nothing under the forbidden paths (`api/grounding/`, `api/envelope/`,
   `verbs*.go`, `attribute.go`, Swift, `gates/L2.1`, other trees' queue items); amendments to main-tree
   gates recorded in `EXPORT-TREE.md` **in the same commit** as required.
5. **Invariant drift (docs/00 §3/§4)** — does `services/export`'s actual code (not its doc comments) hold
   "no network egress... local media only," the confirm-boundary discipline (`docs/04` #14, effect
   observed not inferred), and provenance-class non-laundering, as built right now.

## Verdicts

**1. Mutant rule — HOLDS, and the tree's own acceptance-reading is more conservative than the rule
requires, not less.** Re-ran independently rather than trusting the reports:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.7/... ./gates/L3.6/...   # ok, both, against current HEAD
sh scripts/citations.sh --check     # violations=0
sh scripts/lineage.sh --check       # violations=0
CGO_ENABLED=1 go build ./...        # clean (confirms the uncommitted builder work also compiles)
```

`gates/L2.7`'s three CONTRACT-named mutants (`g-l27-c3-max-to-min`, `g-l27-c2-failclosed-swallowed`,
`g-l27-c4-fallthrough`) and `gates/L3.6`'s five E1/E2/E5/E7 mutants are each recorded in `REVIEW-EXP-r3.md`/
`r5.md` with a before/after RED table, run against committed product code (`git diff --stat` confirmed
empty after each `--apply-all` pass), not the builder's own tests. r5 went further than the rule strictly
requires: rather than writing a mutant against E3/E4/E6/E9 and calling the gate green because *a* mutant
reds (which would have been defensible — `CONTRACT.md` §4's checker is proven sound against its reference
renderer), the reviewer read `docs/02` L3.6's own text, concluded no concrete `RenderFunc` exists anywhere
in product code, and declared the UNIT **NOT DONE** rather than paper over the gap with a mutant pass
against a stand-in. This is exactly docs/03 §5's "verify the artefact, never the name that points at it,"
applied against the reviewer's own prior work, not just the builder's. One self-caught reviewer error is
also on the record and correctly handled: `g-l36-e2-network-scheme-disabled`'s first draft was VACUOUS (a
later check backstopped the removed one, so the mutant didn't redden) — caught by reading the runner's own
verdict, fixed in a separate, named commit (`54dc031c3`) rather than silently amended into the original.
**No instance found of a gate's green being read as "done" ahead of its mutant, and one instance found of
the reviewer holding itself to a STRICTER standard than the rule requires.**

**2. Separation of powers — HOLDS.** `git log --diff-filter=A -- 'gates/**'` for this range shows every
`gates/L2.7/*`, `gates/L3.6/*` file added only in `REVIEWER:`-prefixed commits (`a0cda0228`, `cc420753f`,
`1881d24e5`, `54dc031c3`, `28fef45a1`); every `BUILDER:`-prefixed commit (`b0e20df20`, `ebb6bf169`,
`c6ed21546`) touches only `services/`, `core/auth/auth.go`, `cmd/scd/main.go`, and its own `REPORT-EXP-*`.
`gates/L2.7` and `gates/L3.6` were both authored CONTRACT-first against signatures only, before the
corresponding package existed (`REVIEW-EXP-r1.md`: "`go vet` fails with exactly that import error, nothing
else — correct RED"; `gates/L3.6/CONTRACT.md` itself: "written... without reading any implementation —
`services/export` does not exist"). The one place a reviewer round reads real implementation
(`REVIEW-EXP-r5.md` §1, reading `export.go` in full to decide the acceptance question) happens at the
correct moment per docs/03 §3 ("reading the implementation at step 3 is safe — the gate is frozen").

**3. Label honesty — HOLDS.** Commit messages and reports say `NOT DONE` / `PARTIAL` / `triaged, not
resolved` exactly where that is true (`28fef45a1`'s own subject line: "mutant pass accepted for E1/E2/E5/
E7; unit NOT DONE, no concrete RenderFunc exists" — the finding is in the commit subject, not buried).
`delegated` is correctly never used in any `REVIEW-EXP-*`/`REPORT-EXP-*` file: cross-checked against
`ops/conductor/DECISIONS-LOG.md`'s usage (the word appears only on adjudicator rulings of parked `D-<n>`
items, e.g. D-29 through D-34) — this tree has filed **zero** `D-X<n>` items so far, correctly, because
every fork this tree hit so far (the L3.6 acceptance-reading call, the `24EXP-P1` triage disposition) is,
by the addendum's own §1 test, ordinary acceptance-reading inside the reviewer's lane, not a reserved-set
or operator question, and each round says so explicitly before deciding it ("squarely acceptance-reading,
not a reserved-set or operator question" — `REVIEW-EXP-r5.md` §1; "not a reserved-set or operator
question" — `REVIEW-EXP-r4.md` §1). `24EXP-P1` sits OPEN in `OPEN-FINDINGS.md` with Status untouched by
this tree's reviewer, exactly as the addendum requires ("Dave's field, not mine" — `REVIEW-EXP-r4.md`).

**4. Scope discipline — HOLDS, with one self-caught, already-remediated process miss.** Full diffstat
`088bd2bcd..HEAD` (49 files) touches shared files ONLY where the addendum names the exception:
`cmd/scd/main.go` (+12/-?, library field + one route concern), `core/auth/auth.go` (+4, one `Gate`
constant), `services/knowledge/{store.go,library_scoped_reads.go}` (schema column + read path). Nothing
under `api/grounding/`, `api/envelope/`, `verbs*.go`, `attribute.go`, `services/agent/`, `services/entail/`,
`cmd/scd-entail/`, `services/inference/`, `services/codeagent/`, or any `.swift` file. `BUILD-QUEUE.md`'s
and `OPEN-FINDINGS.md`'s edits are both pure appends (`git diff` confirms: a `>` TREE SCOPE block and one
new `24EXP-P1` row; no other tree's row touched). `gates/antipattern/g_a03_ledger_test.go` — outside this
tree's own `gates/L2.7`/`gates/L3.6` — was amended twice (r2: `NewScheme`/`UnknownMark`; r3:
`NewLocalDestination`/`NewShell`), correctly following the addendum's "amending an accepted main-tree gate"
protocol (smallest declaration, reviewer lane, independently re-verified caller-count before each addition).
**The one miss:** the addendum requires listing such an amendment in `EXPORT-TREE.md` "in the same commit."
r2's amendment did this (`cc420753f` touches both files). **r3's did not** — `798e0c388` added the two
ledger rows alone; the matching `EXPORT-TREE.md` entry was missing until `REVIEW-EXP-r4.md` noticed the gap
a full round later and backfilled it, dated and attributed honestly rather than silently inserted as if it
had always been there. No gate assertion was loosened and the merge-time re-apply list is now complete, so
this did not reach the point of causing harm — but it is the one place this tree's own stated discipline
slipped, and it was caught by a human-equivalent re-read, not by any mechanical check. **Recommend:** the
same `guard-bash.sh` hook that already blocks a commit on `just tripwire` red could trivially also block a
commit touching `gates/antipattern/g_a03_ledger_test.go` unless the same commit also touches
`ops/conductor/EXPORT-TREE.md` (or the main tree's equivalent) — turning this from "caught by discipline"
into "caught by rail," which is the whole thesis of docs/03 §1.

**5. Invariant drift — HOLDS, with one already-named, correctly-scoped carve-out worth flagging for the
next round that touches it.** Read `services/export/export.go` in full, independent of the reviewer's own
reading in `REVIEW-EXP-r5.md` §1:

- `NewLocalDestination` (services/export/export.go:50-69) fail-closes on empty path, UNC prefix,
  URL-scheme, non-absolute path, and `/net/` — in that order, checked directly against the function body,
  not inferred from the gate. `docs/00` §4's "Export is different... a network destination is refused"
  holds for every string-shaped case the gate exercises.
- `Shell.authorize` (export.go:131-144) checks `Held`, then `Grant.Gate == auth.Export` (gate-match before
  verify, same order `services/operator.Shell` uses — a replayed Zeroize/OpAccess signature is rejected
  without reaching `auth.Verify`), then `auth.Verify`, then the envelope-id binding — matching `docs/04`
  #14 ("effect observed, never inferred") and `CONTRACT.md` §2's frozen order exactly.
- `Export` (export.go:148-164) returns before calling `render`/`writeArtifact`/`record` on any `authorize`
  error, and propagates (does not swallow) a `record` failure (`g-l36-e7-record-failure-swallowed`'s own
  mutant target) — read directly, matches.
- **Carve-out, already named and not hidden:** `NewLocalDestination` has no live statfs/mount-table check,
  so a path that is itself an already-mounted network share (SMB mounted locally, presenting as an
  ordinary absolute path) passes the string-shape check today (`H-L36-live-mount`, `CONTRACT.md` §2/§6).
  This is docs/03 §5's "deferrals name their revival condition" done correctly — the hole is named, scoped,
  and carries the same shape as the SE-key carve-out this project already accepted for S.4 — but it is the
  one place in this unit where `docs/00` §4's "no network egress, ever" is not yet mechanically enforced,
  only string-shape-enforced. **Not a finding against this tree** (recorded, out of `gates/L3.6`'s own
  scope by design, blocks nothing today since `POST /v1/export` isn't wired yet) — flagged so whoever wires
  the verb handler treats `H-L36-live-mount` as a precondition of calling this "export is local-media-only"
  in production, not an afterthought.

## What this audit did NOT re-derive

- `services/classification`'s C1–C5 pure-function correctness — already independently re-probed by the
  prover (`AUDIT-FINDINGS-2026-10-12-EXP-L2.7.md`), re-running that probe buys nothing.
- `24EXP-P1`/`24CORPUS-P1` itself — pre-existing, main-tree-owned, already correctly triaged (checklist
  item 3 above covers whether the triage itself was honest, not the underlying defect, which is not this
  tree's to fix).
- `gates/L3.8` (main tree, out of this tree's addendum scope) — confirmed by every `REPORT-EXP-*`/
  `REVIEW-EXP-*` that touched it as "pre-existing, unrelated, not fixed here," consistent across five
  separate rounds; not independently re-run by this pass since nothing in this tree's diff is near it.

## Findings filed

None at HIGH or MED. One LOW, routed per this role's own rule (never closed here):

- **`24EXP-P2` (LOW, process) — the "amend a main-tree gate ⇒ log it in `EXPORT-TREE.md` in the SAME
  commit" rule was followed once and missed once, caught a round late by re-reading rather than by any
  mechanical check.** Evidence: `798e0c388` (r3's a03-ledger amendment) vs. the `EXPORT-TREE.md` entry for
  it, which post-dates it by one full round (`REVIEW-EXP-r4.md` §2, self-reported). No gate assertion was
  loosened; the merge-time re-apply list is complete now. Recommend (not decided here, reviewer/adjudicator
  lane): extend `guard-bash.sh`'s pre-commit check so a commit touching `gates/antipattern/
  g_a03_ledger_test.go` without also touching `ops/conductor/EXPORT-TREE.md` (or main tree's equivalent
  log) fails the same way an exam-residue commit already does — converts a documentation-discipline rule
  into a rail, per docs/03 §1's own diagnosis of why "be more careful" doesn't hold up across many rounds.

## Power-of-the-checklist note (docs/03 §1's own warning against this role)

Two of this pass's five checks (mutant rule, separation of powers) found nothing across this tree's entire
life so far — five reviewer rounds, three builder rounds, one prover pass, zero violations. That is a short
enough history that "the checklist has learned the tree's shape" is not yet a live risk (contrast the main
tree's audit history, which flags exactly this after dozens of passes) — but it is one pass, not two, so
docs/03's own "report which checks are losing power" trigger (two consecutive clean passes) is not yet met.
The next `-EXP` audit should specifically re-test checklist item 4 (scope discipline) against whatever this
tree does once `services/export` actually gets a concrete `RenderFunc` and a `POST /v1/export` prepared
diff — those are the two places this tree's remaining work will first touch files and decisions this pass
had no occasion to see tested.
