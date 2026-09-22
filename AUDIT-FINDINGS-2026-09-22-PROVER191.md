# AUDIT-FINDINGS-2026-09-22-PROVER191 — out-of-loop falsifier, pass 191

Previous pass: 190, HEAD `1a52a0cf4`. This pass: HEAD `94fc043b9` (`git log 1a52a0cf4..HEAD`, 8 commits,
`merge-base --is-ancestor` confirmed). Method: `PROMPT-PROVER.md` §1-§4. `/tmp` copy unavailable in this
session's sandbox (writes outside the repo root are blocked); followed the precedent set by passes 189/190
instead — a disposable in-package probe file, run, then deleted, `git status --short` confirmed clean before
this pass ends.

## Units accepted since 190

`git log 1a52a0cf4..HEAD -- gates/ OPEN-FINDINGS.md`: `24DISP-P2` closed (reviewer r196 widened
`gates/ask-dispatch`'s census from 15 to 21 rows and added two mutants, builder narrowed
`calculationSignal`/`hasArithmeticVerb`, reviewer r198 ran the full acceptance mutant pass, 9/9 RED, tree
clean); `H-L57-2`'s `OPEN-FINDINGS.md` `Status` cell corrected (`24CONF-P20`'s own remediation, reviewer
lane, delegated). No other `gates/` unit changed in this range.

## 1 NEW FINDING — `24DISP-P3` (MED)

**Where:** `cmd/scd/verbs.go` — `calculationSignal` (unconditional `square root` alternative and the
word/symbol-operator alternative `\d+\s+(times|plus|minus|divided by|multiplied by|[+*/])\s+\d+`) and
`documentSignal` (`\b(write|draft|prepare|produce|generate|compile)\s+(a|an|the)\s+(\w+\s+){0,2}(report|document)\b`),
both unchanged by `24DISP-P1`/`P2`'s fixes × `gates/ask-dispatch/CONTRACT.md` §2 (mechanism-blind, named
permanent hole) × `gates/ask-dispatch/g_dispatch_seam_test.go`'s 21-row `realisticPlainQuestions` census
(`G-DISP-f`).

**Property claimed:** an unambiguous plain question through `/v1/ask` returns `kind=="answer"`
(`CONTRACT.md` §1a/G-DISP-f), now measured against a 21-row regression census spanning two prior narrowing
rounds (24DISP-P1's bare-hyphen/digit-proximity fixes, 24DISP-P2's spaced-hyphen-range-context and
compute-node-possessive fixes).

**Effect measured.** Disposable in-package probe (`cmd/scd`, same package as `classifyAskKind` — unexported
— `TestZZProver191AskDispatchFreshAxes`), run via `CGO_ENABLED=1 go test ./cmd/scd/ -run
TestZZProver191AskDispatchFreshAxes -v`, deleted before this pass ended, `git status --short cmd/scd/`
confirmed clean. 9 fresh rows, disjoint from the gate's 21 (none share a fixture string or reuse either
prior fix's exact shape), across THREE axes:

- **Axis A — `square root` is unguarded, period.** The alternative has no digit requirement, no context
  check, nothing: any mention of the phrase routes to Computation regardless of grammatical role.
  - `"Does the manual explain what a square root is used for in the calibration formula?"` → `computation` (want `answer`)
  - `"Is there a square root symbol printed anywhere on the control panel?"` → `computation`
  - `"What does the glossary say a square root represents in this context?"` → `computation`
- **Axis B — the word-operator clause has no range/context guard at all**, unlike the sibling hyphen
  clause that got one in `24DISP-P2` (`hasArithmeticHyphen`/`rangeContextWords`). A digit immediately
  followed by `divided by`/`multiplied by`/`times`/`plus`/`minus` and a second digit reads as arithmetic
  even when it describes a group split, not a calculation to perform:
  - `"Was the crew of 24 divided by 3 shifts, according to the roster?"` → `computation` (want `answer`)
  - `"Is the alarm count of 12 multiplied by 3 sites the total cited in the summary?"` → `computation`
  - Control row `"Were the 60 samples divided by 4 batches for the retest, per the log?"` → correctly
    stayed `answer` — the regex requires the digit and operator word to be adjacent (`\d+\s+divided
    by`), so a noun between them ("samples") defeats the match. This is a real boundary, not luck: the
    same phrasing WITHOUT the intervening noun (rows above) still misroutes.
- **Axis C — `documentSignal` fires on a MODAL/POLICY question**, not only a command. The regex only
  checks that a governing verb+article+noun sequence appears somewhere in the string; it does not
  distinguish an imperative ("draft a report") from the same words embedded under "should"/"does policy
  say"/"is X required to":
  - `"Should the system generate a report automatically after every shutdown, per the design doc?"` → `report` (want `answer`)
  - `"Does policy say we must draft a report whenever an alarm triggers?"` → `report`
  - `"Is the technician required to prepare a document before every servicing visit?"` → `report`

8/9 misrouted (7 to `computation`, 1 to... correction: re-tabulating — Axis A: 3/3, Axis B: 2/3 (1 correctly
held by the adjacency requirement), Axis C: 3/3 — 8/9 total, 5 to `computation`, 3 to `report`). The 21-row
`G-DISP-f` census reproduces GREEN, unaffected: `CGO_ENABLED=1 go test -tags gate -run TestAskDispatch -v
./gates/ask-dispatch/` — all six subtests PASS at this pass's HEAD.

**Why the gate and its mutants missed it — structural, not a gap in effort.** `24DISP-P2`'s fix applied a
context guard to exactly ONE of `calculationSignal`'s alternation branches (the hyphen clause, via a
sibling function `hasArithmeticHyphen`) and left the regex's OTHER branches — `square root`, and the
word/symbol-operator clause itself — with no equivalent guard, and no mutant was written against either
sibling branch because the CONTRACT's mutant set (§3/§4) is keyed to the two causes the prior prover pass
actually found, not to "every alternative in the same regex gets the same treatment." Axis C is the same
shape one level up: `documentSignal`'s prior narrowing (24DISP-P1) added a governance requirement (verb
must directly govern the article) to exclude noun-phrase mentions, but never added a check for the
governing CLAUSE's own mood (imperative vs. modal/interrogative) — a question can genuinely contain
"draft a report" as its object without being a command to draft one. `CONTRACT.md` §2 names this precise
class of gap as permanent and mechanism-blind by design; this pass turns that disclaimer into three
concrete, disjoint, currently-live instances rather than an abstract one.

**Reachability.** Report branch: unconditional whenever `s.verbs != nil` (ordinary provisioned state,
per `24DISP-P1`'s own established reasoning, unchanged this pass). Computation branch: masked while
`s.compute == nil` (today's default bundle, per `24DISP-P1`), live the moment compute provisioning lands.
Same reach profile as `24DISP-P1`/`P2`; nothing new measured on reach this pass.

**Grade: MED, not HIGH** — same grading logic the reviewer applied to `24DISP-P2`: `CONTRACT.md`
§2/§1a explicitly prices in "a future disjoint census could still find a fresh misrouting shape" as an
expected outcome of the mechanism-blind design, not a surprise. Flagged MED rather than LOW because axis
B/C identify a *correctable asymmetry* (a guard shape already proven out on one branch, never extended to
its siblings), not just "more vocabulary needed" — that is the shape-level fix below, and it is more
actionable than another flat census widening.

**Shape of the fix (reviewer's call, not proposed as code):** the general property missing from both
regexes is "a guard applied to one alternation branch protects only that branch" — before authoring a
fourth narrowing round, consider whether `calculationSignal`'s `square root` and word/symbol-operator
branches want the same range/context-noun treatment `hasArithmeticHyphen` already has (a digit whose
preceding or following token is a plural countable noun — "crew", "samples", "sites" — is describing a
group, not performing arithmetic), and whether `documentSignal` wants a mood check (a preceding modal —
"should", "does policy say", "is X required to" — before the verb) alongside its existing governance
check. Either way, the next mutant set should target the guard SHAPE (does a new alternation branch get
the same protection as its siblings) rather than only the specific strings this pass measured, or a
fourth narrowing round will fix these nine rows and leave the next alternation branch unguarded again.

## Ledger note (not a fresh defect — `24CONF-P20` recurring on its own remediation)

Measured directly, RUN not READ: `git show 36806b884 -- OPEN-FINDINGS.md` shows exactly one line changed
(the `H-L57-2` row's `Status` cell, 1 insertion/1 deletion, matching the commit message). `24CONF-P20`'s
OWN row (line 337) — whose entire `Status` cell text is an instruction to make that exact edit — was not
itself updated to `CLOSED` by the commit that carried out its instruction. This is the identical
ledger-drift shape `24CONF-P20` itself names (`24CONF-P12`/`P13`/`P15`/`P16`/`P18` family), now recurring
on the very commit that fixed the row it was about. Not filed as a new numbered finding — it is
`24CONF-P20`'s own closure, not a new defect — but named here so it is not lost: `24CONF-P20`'s `Status`
cell should read `CLOSED (delegated)` once a reviewer round independently re-verifies `36806b884` against
the row's own evidence, same as any other closure under the `docs/00` §6 delegation.

## Section 3 TRIPWIRES — four of five re-proven by execution this pass

- `sandbox-denies-network` (LIVE, `TestG12a_NetworkDeniedByEnforcement`, `-tags gate,livegate`) — PASS
- `provenance-never-launders` (LIVE, `TestG13e_MlxLabelledSwapStillRefused`, `-tags gate,livegate`) — PASS (2.27s)
- `record-append-only` (`TestG22a_RecordIsAppendOnly`) — PASS
- `no-unauthenticated-file-read` (`TestGStoreI_TraversalTagFailsClosed`) — PASS
- `seal-fails-closed` — UNREACHABLE-THIS-PASS (non-interactive sandboxed session, standing since prior
  passes; no SE/keychain hardware access here)

`citations.sh --check`: `violations=0` (cited=367 resolving=362, +3 rows vs pass 190's 364/359 — expected,
this pass appends one new finding row plus routine drift). `lineage.sh --check`: `violations=0`, files=388.
`TestG09`: PASS.

## Section 4b — intent re-check

Re-read `docs/00-PRODUCT.md` §1-§3 fresh (not from memory). `24DISP-P3` reaches §2's ANSWER invariant
directly and by the same chain `24DISP-P1`/`P2` already established: a misroute of an ordinary plain
question off the answer path either substitutes a `computed` result (this project's own code comments:
"can never be cited as measured evidence") or an unrequested `report` assembly for what the operator
actually asked — the fabrication-adjacent risk §2 exists to prevent. This is a direct continuation of an
operator-elevated LIVE finding (`H-L57-2`) and its own follow-on units, not loop-invented scope. No drift
candidate this pass.

## PROBE CLASSES run this pass

(1) Direct execution against a fresh, disjoint adversarial census for the one newly-accepted unit
(`24DISP-P2`/`gates/ask-dispatch`), deliberately choosing axes structurally different from both prior
fixes rather than more instances of the same shape. (2) A boundary probe within axis B (the "60 samples
divided by 4" control row) to confirm the adjacency requirement is real, not an artefact of my own
fixture choice. (3) Direct re-execution of a prior conformance finding's own remediation commit
(`git show 36806b884`) to confirm, RUN not READ, exactly what it did and did not touch. (4) Full §3
tripwire re-execution, all four executable tripwires. (5) §4b re-check against the frozen file.

**NOT RUN, gap visible:** `24WALR-P1`'s named gap (no live corpus >1000 chunks) remains unreproduced —
carried forward from pass 190, not reattempted this pass (would need a live corpus this session cannot
build in the time budget). `gates/L5.7` (SwiftUI/frontend) untouched by this Go-side pass — standing gap,
named in passes 187-191 now.
