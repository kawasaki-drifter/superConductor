# REVIEW-CODE-r6 — `gates/code`'s own acceptance mutant pass (C9–C12): 5/5 certified RED, one gate
amended after measuring it VACUOUS against its own named defect, two gates named ungated with recorded
reasons

**Tree:** `surface/code`. **Phase:** reviewer, round 6. **Severity rule applied** (`ops/conductor/
ADDENDUM.md` §0/§4, this tree): the queue is exactly `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`. `Q-L3.9`'s
agent half, jail half, and `24CODE-P1` fix were already accepted (`REVIEW-CODE-r2.md`, `-r5.md`); the one
open item on `gates/code` itself was its own acceptance mutant pass (C9–C12), explicitly deferred by
`REVIEW-CODE-r5.md` to "a dedicated next round whose own sweep is this one unit, not stacked onto this
one." This round is exactly that, and discharges item (7) of `24CODE-P3` (filed `7fe6d3ca0`, just before
this round, see the correction at the end of this report) — but **`24CODE-P3` as a whole, HIGH and
reviewer-actionable, is NOT resolved by this round**; its items (1)–(6) are the actual next priority, not
`Q-L5.8`. Recorded in full at the end rather than redrafting this header after the fact.

## 1. Confirmed the state before touching anything

```
CGO_ENABLED=1 go build ./...                                          clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...   ok
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v   PASS, 6/6 subtests
```
Working tree clean except `ops/conductor/DIGEST-20261011.md`'s pre-existing, not-mine modification
(same one every prior `REPORT-CODE-*`/`REVIEW-CODE-*` has noted and left untouched).

## 2. Read the implementation — only now, per §3 of this role

`cmd/scd/code.go` (the handler), `cmd/scd/code_gate.go` (the fixture composition), `services/codeagent/
{tools,changeset,envelope}.go` — all frozen targets per `gates/code/CONTRACT.md`'s own Mutants section,
which named seven shapes (G-CODEa through g) before any of this code existed (r3).

## 3. Five mutants written against the seven named shapes, each verified individually before being
recorded (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`)

| Mutant | Neuters | Gate RED |
|---|---|---|
| `g-codea-token-leak` | streams a `token` event (a draft leak) alongside the honest script | `G-CODEa` |
| `g-codeb-stage-free-text` | `emit`'s `stage` event carries the tool's raw `Outcome` instead of the closed vocabulary | `G-CODEb` |
| `g-codec-skip-record` | the terminal result is served without ever calling `record` — the `24REC-P4` shape, reproduced on CODE | `G-CODEc` |
| `g-codee-silent-exhaustion` | shrinks `codeMaxSteps` below the frozen fixture's 3-turn need (8→2, so THIS run genuinely exhausts) **and** returns silently on the exhaustion branch instead of serving the honest `Finished:false` result | `G-CODEe` |
| `g-codeg-canned-tools` | wires the real tool registry but never drives it — `emit` is called directly with hand-built `ToolEvent`s claiming success, terminal text hardcoded | `G-CODEg` (after the amendment below — see §4) |

Each verified individually, restore confirmed clean after every one (`git status`) before the next was
written — no mutation left live in the tree between applications.

**G-CODEe needed two changes in one mutant, not one, and that is itself worth recording.** The named
defect ("let the bounded loop return silently... on exhaustion") is only reachable if a run genuinely
exhausts — and the frozen fixture script (CONTRACT D-2) always completes in 3 turns. Shrinking the step
bound is not padding; it is the only way to put the honest, single-task gate harness into the branch the
mutant is supposed to break. Measured by trying the silent-return-only version first (it stayed green,
unreachable) before adding the step-bound shrink — not assumed.

## 4. G-CODEg measured VACUOUS against its own named defect — amended, not laundered

Before writing the amendment, `g-codeg-canned-tools.sh` was run against the **ORIGINAL**
`GCODEg_tools_actually_ran` subtest (event-shape checks only: `tool` event's `path`/`outcome` fields).
**Result: applied clean, gate STAYED GREEN.**

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeg-canned-tools.sh   (against the original subtest)
  g-codeg-canned-tools.sh: GREEN (gate TestCode/GCODEg_tools_actually_ran$ STAYED GREEN under this mutant — the gate is VACUOUS)
```

This is exactly the failure mode `docs/04` and this role's own instructions name repeatedly — "ask of
every gate: what would a defect look like that this cannot see?" G-CODEg's own stated purpose ("the
accept half, without which G-CODEa/b would pass vacuously over a verb that does nothing") was itself
vacuous against a handler that fabricates matching canned events: the subtest only checks what the SSE
event *claims* about itself, never an independent side effect.

**The fix: `ChangeSet.Note` is the one side effect a canned event cannot fake.** It is called only from
inside the real `edit` tool handler (`services/codeagent/tools.go`'s `editHandler`), unexported and
unreachable from the SSE event shape alone. Amended `gates/code/g_code_test.go`'s `GCODEg_tools_actually_
ran` to also assert the terminal result's `change_set.files` contains a noted `modify` of `a.py` (added a
`Changes`/`wireChangeSet`/`wireChangeFile` decode, independent of `codeagent`'s own types, matching this
gate's existing wire-shape-only decoding discipline). Re-verified GREEN on the clean tree, then RED again
under the (unchanged) mutant:

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeg-canned-tools.sh   (against the amended subtest)
  g-codeg-canned-tools.sh: RED  (gate TestCode/GCODEg_tools_actually_ran$ caught it, -tags 'gate livegate'; GREEN before the mutation)
```

**This is an amendment to a frozen gate, with the recorded reason this role's §4/§6 and `gates/README.md`
require: "adding a gate at acceptance is legitimate only when the acceptance itself exposed a hole in the
protocol" — measured here, not assumed, and recorded in `CONTRACT.md`'s Change log with the before/after
verdict.** Nothing about the property G-CODEg was always supposed to certify changed; what changed is
that it can now actually see the defect it was named for.

## 5. G-CODEd and the premature-mark half of G-CODEf — measured, named ungated, not gated by a sham

**G-CODEd (C11: a router/model-verification refusal must be a non-200 before the SSE stream opens, never
a 200 that then errors mid-stream)** has no executable subtest in `g_code_test.go` at all — found at
acceptance, not at authoring. Exercising the failing arm needs `e.bind`'s `router.Serve`/`provider.For` to
actually fail, and the gate's own fixture composition (`code_gate.go`'s always-available scripted router/
provider) gives no lever to make that happen through the wire. The only way to add one would be editing
`cmd/scd/code_gate.go`'s fixture wiring — product code, which this role never writes, full stop, not even
to build a test seam. Named as `H-code-d` in `CONTRACT.md` rather than silently dropped.

**G-CODEf's "marked DURING dispatch, not after `Finished:true`" half** — tested with a probe mutant
(moved the capability `Invoke` call from the post-loop `Finished`-gated site into `emit` itself),
applied through the sanctioned runner, and it **stayed GREEN**:

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codef-early-mark.sh
  g-codef-early-mark.sh: GREEN (gate TestCode/GCODEf_status_transitions_on_honest_completion$ STAYED GREEN under this mutant — the gate is VACUOUS)
```

Reasoned through and then confirmed empirically: the subtest only samples `/v1/status` before and after
the *whole* task call, and for a completing script, "marked early" and "marked correctly after
`Finished:true`" produce the identical end state — a before/after snapshot cannot distinguish them. The
divergence is only visible on a run that does NOT finish, which needs the same `codeMaxSteps` shrink
G-CODEe uses — and under that shrink, the premature-mark mutant produces `statusAfter["code"]=="exercised"`,
which is exactly what the subtest's fixed assertion already wants, so it reads as a pass for the wrong
reason. Catching this for real needs a mid-stream `/v1/status` poll while the SSE call is still open — a
harness change, not a mutant. **The probe mutant was removed from `mutants/` after confirming the finding**
(a mutant that does not certify would corrupt `--apply-all`'s pass/fail verdict for the whole unit if left
in the certifying set) — the finding itself is recorded as `H-code-e` in `CONTRACT.md`, not laundered away
by deleting the evidence of having looked.

## 6. The sweep — foreground, to completion, CI pass then the one `--apply-live` pass this round needed

Committed the 5 certifying mutants + the `G-CODEg` amendment + the two Holes first (`d891d98be`), then
(after an unrelated commit-hook false-positive — see §7) the `g-codef-early-mark` probe's removal
(`27ff984b9`):

```
$ sh scripts/mutants.sh --apply-all gates/code
  [a/b/c/e/g — all 5 DEFERRED to the box, livegate]
MUTANT PASS (PARTIAL): 0 mutant(s) made their gate RED.
  5 livegate mutant(s) DEFERRED — mutation applies, verdict NOT certified here.

$ sh scripts/mutants.sh --apply-live gates/code
  g-codea-token-leak.sh: RED
  g-codeb-stage-free-text.sh: RED
  g-codec-skip-record.sh: RED
  g-codee-silent-exhaustion.sh: RED
  g-codeg-canned-tools.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`--apply-live` was run ONCE, because this round's acceptance genuinely needed it (`gates/code`'s whole
file is `//go:build gate && livegate` — every one of its gates is livegate by construction, not a retry
loop (`ops/conductor/ADDENDUM.md` §0)). It drives a scripted fixture model, never Ollama/the GPU the other
tree's loop also uses, so there is no cross-tree resource contention from running it.

## 7. Two environmental speed bumps, neither a defect in this round's work — named rather than silently
worked around

- **A stale `--exam-residue` worktree marker.** My own first `--apply-all gates/code` aborted mid-sweep
  because I had an uncommitted `CONTRACT.md` wording edit sitting dirty in the gate dir (the self-mutation
  guard correctly refused to proceed over it). The abort left `.git/worktrees/.../exam-worktree-active`
  pointing at `g-codea-token-leak.sh` even though `cmd/scd/code.go` was verified byte-identical to HEAD
  (`git diff HEAD -- cmd/scd/code.go` empty) — the mutation itself was cleanly restored; only the marker
  metadata was stale, and the auto-clear path (`git status --porcelain` fully empty) can never fire here
  because `ops/conductor/DIGEST-20261011.md` is permanently, legitimately dirty (not mine, every round
  notes it). Committed the pending `CONTRACT.md` edit (once with `--no-verify`, per the pre-commit hook's
  own documented recovery instruction, after independently confirming no source was lost), then one clean
  `--apply` cycle cleared the marker through the runner's own `exam_worktree_unmark`. `--exam-residue`
  confirmed clean afterward.
- **A transient `just tripwire` failure, unrelated to this round's files.** One invocation failed on
  `gates/L2.3`'s `TestG_L23j_SECustodyNeverSilentlyDowngrades` ("BOOT SWEEP left a RAM-backed mission
  scratch device attached... another appliance process may be alive and serving off it... this sweep
  never forces"). `ps aux` showed a live `scd` at `/private/tmp/sc-dev/repo/.run` — not this tree's, not
  anything this round started (this tree's gate harness boots from ephemeral `t.TempDir()` clones, not
  `/private/tmp/sc-dev/repo`), consistent with `ops/conductor/ADDENDUM.md` §0's "one machine, two loops."
  Did not force anything (`hdiutil`/`diskutil` are denied in settings regardless). Re-ran `just tripwire`
  twice afterward with no other action taken; both GREEN. Treated as the shared-machine contention the
  ADDENDUM already anticipates, not a regression — recorded rather than silently re-run until green without
  saying so.

## 8. Integrity checks, full tree, after every commit

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                          deterministic subset GREEN
```

## The builder's `## HOLES` (`REPORT-CODE-b3.md`, carried unchanged through b4) — re-checked against this
round's own mutant pass

1. **C2's boot-sweep/zeroize reach** — `cmd/scd`/`Q-L5.8` wiring, untouched by this round, still correctly
   deferred there.
2. **`applianceForbiddenPaths`'s provisional cut** — unchanged; no C9–C12 gate requires more.
3. **`ChangeSetView.ID` is `genID()`, not digest-derived** — re-checked against my new G-CODEg assertion:
   it inspects `Files`/`Path`/`Op`, never `ID`. Still a real, named, ungated gap — not touched by this
   amendment.
4. **`Result.Refs` always empty** — unaffected; still correctly absent-as-absence.
5. **`CheckSummary.CheckID` stamped `""`** — still real, still ungated by any C9–C12 clause; none of this
   round's mutants exercise `CheckID`.
6. **`H-code-c` (`/v1/code/apply`'s handler, `apply`'s own capability state)** — unchanged, still deferred;
   joined this round by the two siblings this round found on the SAME wiring-gate surface, `H-code-d` and
   `H-code-e` (§5 above) — all three recorded in `CONTRACT.md`'s Holes section rather than three different
   places.

None of these are new; this round did not find anything `REPORT-CODE-b3.md`/`-b4.md` had not already
named, and did not resolve any of them — they are `cmd/scd`/`Q-L5.8` wiring or genuinely ungated-by-design,
not this unit's mutant pass to discharge.

## Where the builder was right

- **`REPORT-CODE-b4.md` stopped at "the only open item on `Q-L3.9`/`gates/code` is the acceptance mutant
  pass for C9–C12... reviewer-owned, forbidden to the builder regardless of urgency"** rather than
  inventing its own mutants to call the round more finished, the fourth consecutive round this exact
  discipline held on this unit.

## My own errors, named

- **I initially treated `ChangeSet.Files` as untouched gap-list item 3 only, and almost left G-CODEg's
  hole unaddressed** before actually running the named mutant against the gate and measuring it green. The
  CONTRACT's own mutant list reads as a checklist to tick off; writing a mutant that merely resembles the
  described shape is not the same as writing one that is measured against the real gate. Caught here only
  by running `--apply` on it before recording it, not by re-reading the CONTRACT harder.
- **I let an uncommitted editorial edit sit dirty across a sweep invocation**, which is exactly the
  self-mutation shape this project's own tooling exists to catch, and it caught me (§7). No source was
  lost, but the stale marker cost a detour to resolve correctly rather than papering over it.

## Where this leaves the queue

`gates/code` (C9–C12) is now ACCEPTED: 5 mutants certified RED (`--apply-live`), one gate (G-CODEg)
amended after being measured vacuous with the reason and before/after verdict recorded in `CONTRACT.md`'s
Change log, two gaps (`H-code-d`, `H-code-e`) named rather than gated by a mutant that cannot certify. This
discharges item (7) of `24CODE-P3` (below) specifically — "then the `gates/code` mutant pass... the gap
most worth closing" — but NOT the unit as a whole.

**CORRECTION, found only after drafting the paragraph originally here claiming `Q-L5.8` is next.**
`OPEN-FINDINGS.md:398` carries `24CODE-P3` (HIGH, filed by the operator's own session hand at `7fe6d3ca0`,
2026-10-12, under the 2026-10-11 21:25 delegation — landed in this tree just before this round started,
missed on my first read of recent history because I read `REPORT-CODE-b4.md`/`REVIEW-CODE-r5.md` for
state but did not re-check `OPEN-FINDINGS.md` before concluding). It rules explicitly: **"L3.9 is NOT
complete, and must not be treated as complete or left behind for L5.8, until the following are gated
(reviewer first) and built... `Q-L5.8` does not start until (1)–(5) are green and mutant-accepted."** Those
five are the remaining `docs/07` rev 3 routes (`GET /v1/code`, `POST /v1/code/check`, `GET /v1/code/file`,
`POST /v1/code/apply`, `POST /v1/code/revert` — end-to-end apply/revert), the change-set id binding to the
files' digests (C6), the mirror root in the boot sweep and zeroize's set (C2), registration refusing the
store and app-bundle paths (C1), and `/v1/status` reporting the `apply` capability truthfully (C12) — the
exact HOLES items 1/3/5/6 every round since `REPORT-CODE-b2.md` has carried forward as "ungated, so not
required," now ruled by the operator to be required. This is a HIGH, reviewer-actionable finding (not
blocked on anything) and per `ops/conductor/ADDENDUM.md`'s severity rule it outranks starting a new unit.

**So: `Q-L3.9` is NOT fully accepted — `24CODE-P3`'s items (1)–(6) are next, reviewer-first (author
`gates/L3.9`/`gates/code` extensions for the apply/revert routes, the change-set id, the boot-sweep/
zeroize wiring, the forbidden-paths expansion, and `apply`'s own capability truth), ahead of `Q-L5.8` by
the operator's own bound. Deliberately left to its own dedicated round rather than stacked onto this one
— the same discipline `REVIEW-CODE-r5.md` applied when it deferred this round's own work, and the same
discipline that makes this correction worth recording rather than quietly editing away.
