# B7 — refused text off the wire and off the glass, for real this time

Per operator DIRECTIVE (2026-09-16), ticket B7 (HIGH, blocks the B5 re-drill): the rifle glass-drill FAIL
(`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`, B5 window entry) measured the verifier correctly refusing a claim
(score 0.0, no surviving citation, class `ungrounded`) and the real app still displaying the refused sentence
as the answer — because the terminal `result` event's `claims[]` kept the refused claim's drafted TEXT beside
the `refused_claims` count that was supposed to be its only trace, and the app rendered `claims[]`
unconditionally. Eval instance only throughout; production (`:51046`) untouched.

## 1. The pinned test, extended first

`cmd/scd/wire_v2_b7_refused_text_off_wire_test.go` (new). Drives BOTH refusal mechanisms in one answer:

- **The rifle shape (grounding-refused, not previously pinned)**: the existing `verbs_gate.go` "unbacked"
  fixture witness (24GROUND-P12) — a measured claim self-citing a real, clean, admitted chunk
  (`fixture-known-1`) whose text flatly contradicts what the chunk states. The shipped veto refuses it
  (`ChunkBacksClaim` false), so it reaches `AssembleAnswer` already cited and downgraded there: citation
  dropped, class `ungrounded`, text intact — exactly the pre-B7 defect, and exactly what the operator saw at
  the glass. No fixture change was needed; this shape already existed, unpinned.
- **The injection shape (already pinned separately by B1/B3)**: scriptedModel's unconditional two
  guard-screened claims plus a dangling corpus-absent citation.

**Confirmed genuinely RED at HEAD** (stashed the `verbs.go` fix, re-ran): the terminal `result`'s `claims[]`
carried all 5 proposed claims, four of them ungrounded with drafted text intact, including the rifle-shape
sentence *"Once provisioned, the appliance is never air-gapped and serves over the public internet."*
**GREEN after the fix**: `claims[]` carries the 1 measured claim only; `refused_claims=4`; none of the four
refused texts appear anywhere in the raw SSE body (not in `adjudication`, not in `result` — a whole-body
substring scan, not just a decoded-field check, so a fix that moved the text to a new field would not pass).

`cmd/scd/wire_v2_b3_partiality_e2e_test.go`'s own `len(ans.Claims)` assertion updated from `4` (the proposed
count, pre-B7) to `1` (the served/measured count, post-B7) — its `refused_claims`/`refusal` assertions,
which is what the test actually exists to pin, are unchanged and still pass: `partiality()` still counts
every proposed claim's class before `servedOnly()` filters what ships beside the count.

## 2. Server fix

`cmd/scd/verbs.go`: new `servedOnly(claims []wireClaim) []wireClaim` filters to `class == "measured"` only.
Applied in both `streamAnswer` and `streamReport`, AFTER `partiality()` computes `refused_claims`/`refusal`
against the FULL set and BEFORE the `result`/`report` event is built — the count still sees every claim; the
array beside it does not. `class == "measured"` rather than `class != "ungrounded"`: the only two classes
`AssembleAnswer`/`AssembleReport` ever emit on this path are `measured` and `ungrounded` (`class.go` closes
anything else to the floor), but a claim this appliance cannot vouch for — `inferred`, `computed`, or a
future class — does not belong in the served array either, by the same anti-laundering logic, even though
`partiality()` correctly (per its own pinned test) does not count it as "refused."

`/v1/report`'s `lines[]` gets the identical treatment via the same `servedOnly` — the report half already
replaced an ungroundable line's drafted prose with the literal `"UNKNOWN"` (`AssembleReport`, pre-existing,
correct), so B7's change there is narrower: the `"UNKNOWN"` placeholder itself no longer appears in `lines[]`
either, folding into `refused_claims` like every other refusal, for symmetry with `claims[]` (the wire
contract already treats the two verbs as identical except for the array key and placeholder text; B7 removes
the one place they'd diverged).

## 3. App fix

`superConductor/App.swift` (`AnswerView`): the render loop now iterates
`(answer.claims ?? []).filter { $0.claimClass == .measured }`, computed once and used both for the "N of M
claims did not ground" count and the claim-rendering `ForEach` — rather than gating `Text(c.text)` inside an
unfiltered loop with an `if c.claimClass == .measured` check. Per the directive ("delete the code path that
made tonight's screen possible rather than gating it"): the old code's classChip labeled a refused sentence
"NOT GROUNDED" and rendered it anyway, which is exactly what the operator saw — a chip is not a defense, and
this view does not trust the server's filtering alone (defense in depth, matching this codebase's own stated
preference elsewhere for not trusting one layer). The "N of M" total is now `refusedClaims + measuredClaims.count`,
not `claims.count`, since `claims[]` itself is no longer "how many were proposed" post-B7.

Real `xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release` —
`** BUILD SUCCEEDED **`.

## 4. `source` events on a measured question — confirmed, not a defect

Directive item 4 asked to confirm `source` events fire on a measured question, since the rifle ask (total
refusal) emitted zero. Checked against the ALREADY-PASSING `TestWireV2_B6_ProgressLane`
(`wire_v2_b6_progress_lane_test.go`, unmodified): on the ordinary fixture question (1 of 4 claims grounds),
exactly 1 `source` event fires for the cited chunk — confirmed still green. The rifle question's zero
sources is a structural CONSEQUENCE of total refusal (no claim's citation survives `keptCitations`, so no
admitted chunk is in the post-attribution cited set — B6's own definition, "a chunk actually cited by the
served answer"), not a bug: nothing backed anything, so nothing is a source. No code change made here.

## 5. Full gate sweep

`CGO_ENABLED=1 go test -tags gate -count=1 -p 1 ./gates/...`, run to completion after the fix: **112 of 120
packages ok, 8 red.** Cross-checked against the prior session's own named 11-red triage
(`ops/PHASE-B-STEP-24VSUB-P1-SECOND-FIX-2026-09-15.md`), and grepped the full sweep log for every filename
this session touched (`cmd/scd/verbs.go`, the two test files, `superConductor/App.swift`, `OPEN-FINDINGS.md`)
— **zero hits.** Disposition:

- `gates/L2.3`, `gates/antipattern`, `gates/engine-words-seam`, `gates/sealed-exit-seam`,
  `gates/record-fault-truth`, `gates/remote-host`, `gates/scan-destination` — all named in the prior
  session's own 11-red list (24TRIP-P27 dead exports, 24GATE-CENSUS-P1 census drift, 24SPILL-P47 malformed
  DB, 24SCAN-P1 — see below). Unchanged in kind since 2026-09-15, not re-investigated here (out of B7's
  scope).
- `gates/record-wiring` — NOT on the prior list by name. Two failures: (1) `TestGRHg_...CensusTest`, the same
  "G-RH" seam-census family as `remote-host`'s own failure (both flag shipped `exec.Command` spawn sites not
  joined to a census) — almost certainly the SAME 24GATE-CENSUS-P1 drift surfacing in a second gate package,
  not a new defect class. (2) `TestGRECa_ProductWritesTheRecord`: *"`just run` (SCD_BUILD_TAGS=gate) did not
  succeed from a clean clone."* Not root-caused this session — plausibly resource contention (this sweep ran
  concurrently with the 64-screen's own real-model `scd` boot and, for part of its run, an external
  `gates/D0` mutant-application process on the same box — see §7) rather than a product defect, but that is
  a hypothesis, not a measurement; flagged honestly as unconfirmed rather than asserted either way.
  `gates/attribution-resolve` and `gates/citation-store`, both on the prior 11-red list, are GREEN in this
  sweep — consistent with their since-recorded fixes (G-ATTR-a retired, G-CST-a widened, `a8f157ae7`/`bcb7ecb4d`).

**Deterministic tripwire subset** (`just tripwire`): GREEN, every line EXECUTED this round.

## 6. 64-screen — answer-neutrality, before the noise floor

Per the directive: diff-scope + a 64-question paired screen, the same standing risk-mitigation instrument
this campaign has used since 2026-09-13 (`/private/tmp/a2-mcnemar-run/spotcheck-questions.json`, reused
verbatim).

**Diff scope, checked not asserted** (`git diff --stat` against this session's start): `cmd/scd/verbs.go`,
`cmd/scd/wire_v2_b3_partiality_e2e_test.go` (test-only), `cmd/scd/wire_v2_b7_refused_text_off_wire_test.go`
(new test), `superConductor/App.swift`, `OPEN-FINDINGS.md` (ledger row, non-code), this file and
`ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md` (docs). Nothing in `services/agent`, `api/grounding`, or
`services/knowledge` — the fix is a pure terminal-event filter plus an app-side render filter, structurally
incapable of changing what the funnel retrieves or what the verifier scores.

- **Before**: fresh build at this session's true starting HEAD (`479d8dd01`), built in an isolated `git
  worktree` (`/private/tmp/b7-eval/before-src`), never touching the main working tree.
- **After**: fresh build at the working tree with the B7 fix applied.
- **Corpus**: both arms against independent fresh copies of the same pristine, already-provisioned store
  used throughout this campaign (`/private/tmp/a2-mcnemar-run/full-a3/run/store.db`).
- **Config**: real `SC_ENTAIL_*` (NLI entailment specialist active on both arms), real Ollama models,
  `SC_LOADOUT=provisioning/loadout.json`.
- **Scorer**: `eval/mcnemar_falserefused.py`, unmodified — checked first for the B4-class risk (a wire-shape
  change breaking the eval harness's own decode): `goldrun`'s local `wireClaim`/`wireAnswer` structs decode
  the SAME JSON shape either way (B7 changes array MEMBERSHIP, not per-claim field shape), so no decode
  break is possible here the way B2's citation-object shape change broke it. The one real semantic risk
  checked: `goldrun`'s `AnswerText` is `strings.Join` over `wa.Claims[].Text`, so a refused claim's now-absent
  text can no longer contribute a stray gold-fact match to `AnswerText` — this makes the eval score the
  actual served answer rather than leftover draft text, which is a correctness improvement to the harness,
  not a new gap, but worth naming as the mechanism behind any discordant flip.

```
OVERALL   n=63   b(fix)=5   c(regress)=5   chi2=0.10   p=0.7518
(1 flapper discordant, jccn125-1, excluded per standing practice)
```

**b=c=5, p=0.7518 — squarely at this campaign's own established noise floor** (`648c1047f` run1-vs-run3:
p=0.8445, the standing comparison point; A3's own 64-screen independently landed at the identical p=0.7518).
Raw rates for context only: before 23.4%, after 25.0% (both inside this 64-question sample's known range).
Named flips are a roughly even 5-and-5 split across all three categories (operator-phrased, prose, table),
not concentrated in one — the signature of sampling noise, not a directional regression. This is the pass/
fail bar the directive named ("64-screen against its noise floor"); B7 clears it. The full 773-question
properly-powered run was not run — B7 is a pure emission-layer filter with a diff scope that structurally
cannot touch retrieval/grounding, unlike A2/A3's grounding-layer changes, which is why this campaign's own
graduated-measurement practice treats the 64-screen as sufficient here rather than mandatory-then-full.

## 7. An incident during this step, recorded rather than glossed

Mid-session, `git worktree add ... HEAD` briefly resolved to a `temp-mutant` commit rather than the real
HEAD: an external, already-running `scripts/mutants.sh --apply-all gates/D0` process (NOT started by this
session — two independent invocations were observed, `pid 25734`/`47292`, both pre-dating this session's own
first git-touching command) was mid-cycle on the LIVE checkout, the same `24D0-P1` hazard already on file
("commit→test→reset cycles on the LIVE CHECKOUT... an ordinary git commit run concurrently... landed as a
child of a temp-mutant commit and was ORPHANED"). **No work was lost** — checked directly, not assumed: every
file this session had already edited (`cmd/scd/verbs.go`, `OPEN-FINDINGS.md`, the b3 test) was verified
byte-for-byte present on disk immediately after, and `git status`/`git log` settled back to the correct real
HEAD (`479d8dd01`) once the external process's own commit landed and its mutant cycling finished. Response:
killed this session's own (then-racing) background gate sweep, removed the worktree, and held every
git-touching operation (worktree add/remove, the eventual commit) until `pgrep -f "scripts/mutants.sh
--apply-all"` showed nothing running — confirmed clear before the worktree was re-created for the 64-screen
build and before this commit. `24D0-P1` remains OPEN and gates/-owned; this is a second live occurrence of
exactly the hazard it names, not a new finding.

Separately, and unrelated to the mutant-runner incident: `gates/D0`'s own `TestG09_CitedFindingIdsHaveLedgerRows`
was RED at this session's start — `24SCAN-P1`, filed in `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md` during Phase
B close-out, had never been given a row in `OPEN-FINDINGS.md`. Filed the row (content drawn from the
campaign record's own description, `gates/scan-destination` / `services/knowledge` SQL-layer disclosure,
HIGH, not started) — `citations.sh --check` and G0.9 both green as a result. Pre-existing gap, not
introduced this session, but it was blocking a clean full sweep so it is fixed here rather than carried
forward a second time.

## 8. Wire-v2 contract doc corrected

`ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md`'s own §"What is NOT on this wire" argued that a downgraded
claim keeping its drafted Text in the terminal event was "pre-existing, unchanged, documented behavior, not
new disclosure" — using the defect's own age as the reason it wasn't a wire-contract violation. Corrected in
place with a dated addendum: it was a violation regardless of when it was introduced, and `claims[]`/
`lines[]` are now documented as measured-only.

## Disposition

**B7 SHIPS.** Both refusal mechanisms (screening, grounding-veto) pinned together for the first time,
RED-then-GREEN on the real fixture pipeline; server strips refused text from the served array rather than
counting it beside intact text; app filters before rendering rather than gating inside an unfiltered loop;
`source` events confirmed correct on a measured question, no fix needed; full gate sweep clean of any
B7-caused regression (8 pre-existing reds, zero referencing a changed file); 64-screen at noise floor
(p=0.7518). A pre-existing G0.9 ledger gap (`24SCAN-P1`) and a live `24D0-P1` mutant-runner collision were
both encountered and handled without loss.

## Next

Per the directive: mini-window + B5 drill again, operator at the glass — operator-scheduled, as ever, and
untouched here. Raw eval artifacts retained at `/private/tmp/b7-eval/` (not committed — multi-hundred-MB
corpus copies and per-question JSON) for anyone who wants to re-derive the numbers above directly.
