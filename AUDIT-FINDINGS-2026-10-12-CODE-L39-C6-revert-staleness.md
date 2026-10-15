# AUDIT-FINDINGS-2026-10-12-CODE-L39-C6-revert-staleness — prover pass 2, `surface/code` tree

**Role:** prover (out-of-loop falsifier). **Scope:** `Q-L3.9`/`gates/code`, the only units this tree's
queue admits (`ops/conductor/ADDENDUM.md` §0). **Pass:** second prover pass on this tree. Prior pass:
`11033066b` (24CODE-P4, mirror-close race). HEAD at the time of this pass: `1530efb4e` (reviewer r11);
working tree also carries the builder's staged-not-committed round 10 (`REPORT-CODE-b10.md`, five new
routes) — read for context, not itself the falsification target below.

## What was falsified this pass

Units accepted since Pass 1: **`G-L39-C13d`** (24CODE-P4's fix, accepted `REVIEW-CODE-r8.md`, `86efc0ac5`)
and **`G-L39-C6f`** (24CODE-P3 item 2's `ChangeSet.ID`, accepted `REVIEW-CODE-r10.md`, `bc5b5d78e`).

**`G-L39-C13d` re-verified, holds.** Reproduced Pass 1's exact shape (`mirror.WriteFile` raced against
`sessions.Close`-equivalent `Mirror.Close`, 2000 trials, disposable Go test, `build/` — deleted before
this file was written) against the CURRENT `services/codeagent/mirror.go`: **0/2000 resurrected**, including
under `-race` (clean). The accepted fix is real, not merely reported.

**`G-L39-C6f` read, not independently broken this pass** — `Files(m)` sorts by `rel` (`sort.Strings`)
before `ID` hashes, so the two-instance convergence the gate/mutant already certify is not order-dependent
on map iteration; no additional blind spot found distinct from the reviewer's own `m-c6f-pointer-address`
mutant.

**Reading `G-L39-C6f`'s own CONTRACT amendment led next door, to its sibling `Revert` — ALREADY accepted,
untouched by this round's amendment, and broken relative to its own documented, gated claim.** This is
the finding below: not a regression introduced this round, but a pre-existing gap in already-certified
`gates/L3.9` §C6 work that neither Pass 1 nor any reviewer round since `353ac8344` (the original jail-half
acceptance) caught — found by reading the ONE other function `G-L39-C6`'s amendment work put back in
scope, then measuring it rather than trusting the CONTRACT's prose.

## Where

- `gates/L3.9/CONTRACT.md:463-466` — the claimed property, verbatim: *"Revert refuses (returns an error,
  touches NOTHING) if ws's current bytes at any applied path no longer match what Apply itself wrote: the
  same staleness rule, one hop later — a SECOND act (another apply, an operator's own edit, anything)
  touched the file since, and reverting now would clobber THAT change, not undo this one."*
- `services/codeagent/changeset.go:276-305` (`Revert`) — the actual implementation. Its first loop
  (`:279-287`) calls `os.Stat` on each applied path and only checks the error (tolerating `IsNotExist`);
  it never reads the file's current bytes and never compares them against anything. `ApplyRecord.before`
  (`:197`) holds the PRE-apply bytes only — there is no captured "bytes Apply actually wrote" to compare
  against, so even a content-comparing version of this function would need a field Apply does not record.
- `gates/L3.9/g_l39_c6_changeset_test.go:174-205` (`G-L39-C6d`, the ONLY gate exercising `Revert`,
  accepted `353ac8344`) — calls `Apply` then immediately `Revert` with no intervening tamper of any kind.
  It certifies the happy path and nothing else; the staleness-refusal property CONTRACT.md names in the
  same breath is not tested by this gate or any other in the package.

## The effect measured

MEASURED, not argued (disposable Go test, `build/prover_revert_probe_test.go` — deleted before filing,
never touched `gates/`): built a workspace/mirror/change-set over one file, had the "agent" edit it via
`Mirror.WriteFile` + `ChangeSet.Note`, called `codeagent.Apply` (lands the edit in the workspace, confirmed
by reading the file back), then — standing in for the operator's own subsequent edit, or a second
independent apply — overwrote the workspace file directly with different bytes (same path, still exists,
content only). Called `codeagent.Revert(ws, rec)`:

```
after Apply:                   "print('edited by agent')\n"
[workspace file overwritten with "print('operator tampered after apply')\n"]
Revert returned error:         <nil>
workspace bytes after Revert:  "print('original')\n"
tampered bytes were:           "print('operator tampered after apply')\n"
```

`Revert` returned **no error** and **silently discarded the operator's post-apply edit**, overwriting it
with the pre-apply original — the exact outcome CONTRACT.md's own sentence names as the failure mode to
prevent ("reverting now would clobber THAT change, not undo this one"). Reproduced deterministically,
no concurrency or timing needed — a plain sequential `Apply` → external write → `Revert` triggers it every
time.

## Why the gate and its mutant both missed it

`G-L39-C6d` is a single straight-line happy-path test: `Apply` then `Revert`, nothing else touches `ws`
in between. A gate written to show "revert undoes apply" cannot also show "revert refuses when something
else undoes revert's assumption" unless a second actor is deliberately inserted between the two calls —
which this gate never does, for either `Apply`→tamper→`Apply` (already covered: `G-L39-C6a`, workspace
edited before Apply) or `Apply`→tamper→`Revert` (not covered anywhere). Because `G-L39-C6d` was GREEN
against the unmodified function from the start, no mutant pass was ever asked to grade the staleness
property specifically — `r2`'s 7/7 mutant pass (`353ac8344`) certified what `G-L39-C6d` asserts, not what
CONTRACT.md's prose additionally claims. This is the same structural shape this unit has already named
twice for OTHER gaps (`H-code-d`/`H-code-e`/`H-code-f`, `gates/code/CONTRACT.md`): **a property stated in
prose with no executable subtest behind it reads as certified once its neighbor gate goes green**, and
here the neighbor (`G-L39-C6d`) is not even adjacent in the same CONTRACT paragraph — it is the identical
property, in the same sentence, with half of it gated and half asserted on faith.

The `24CODE-P3` item-2/`G-L39-C6f` amendment this round (`r9`/`r10`) touched `ID`, read `Files`, and
reasoned carefully about `ChangeSet`'s determinism — all directly adjacent to `Revert` in the same file,
same CONTRACT section, same accepted commit history — without exercising `Revert` itself. A reviewer
re-reading an accepted section for ONE property has no structural reason to re-derive a DIFFERENT
property in the same section was never built; that is exactly the blind spot this role exists to probe
instead.

## Reachability / blast radius

No hostile setup needed. The realistic path is entirely ordinary: an agent applies an edit; the operator
(in their own editor, a build step, a second apply, anything) touches the same file again; the operator
or agent then reverts — a one-click action in the still-unbuilt `L5.8` surface's own "undo my apply"
affordance (`docs/02` L5.8, change-set panel). The result is **silent data loss with no error surfaced**:
`Revert` returns `nil`, the wire's `Refused: []` is empty, and the operator's second edit is gone with
nothing in the response, the SSE stream, or the record to say so.

**Currently reachable only at the package level** — `cmd/scd/main.go` (committed HEAD, `1530efb4e`) mounts
no `/v1/code/revert` route yet (`24CODE-P3` item 1), so there is no committed HTTP surface calling
`codeagent.Revert` today. **This is about to change**: the builder's staged-not-committed round 10 work
(`REPORT-CODE-b10.md`) wires `POST /v1/code/revert`, and — independently, reading `cmd/scd/code.go:636-657`
in the current working tree, confirmed the builder found and named this exact gap before I did (its own
comment: *"The staleness check `codeagent.Revert`'s own doc comment names but its frozen implementation
does not perform"*) — compensates for it at the WIRING layer: `revert()` captures the bytes `Apply` itself
wrote (`codeApplyRecord.after`) and does its own `bytes.Equal` comparison against current workspace
content, all-or-nothing, BEFORE ever calling `codeagent.Revert`.

**That wiring-layer compensation, once committed, closes the HTTP path — it does not close this finding.**
Two things remain true regardless of `b10`'s commit status:
1. `gates/L3.9` §C6 — reviewer-owned exam territory, independently of any particular caller — continues to
   assert, via an ACCEPTED, mutant-certified gate (`G-L39-C6d`), a property (`Revert` refuses on tamper)
   that the function it names does not have. A reader of `gates/L3.9/CONTRACT.md` has no way to learn this
   without reading the implementation directly, which is exactly what a CONTRACT+gate pair exists to make
   unnecessary.
2. `codeagent.Revert` is an exported package function. Any OTHER caller — a future verb, a test fixture, a
   refactor that calls it directly instead of through `cmd/scd/code.go`'s `revert()` — inherits the gap with
   zero protection, because the protection lives one layer up, in a different package, as a parallel
   re-implementation of the same check rather than a fix to the thing the gate actually certifies. Two
   independent implementations of one staleness rule is the shape that drifts: `confine`'s existence
   (`services/codeagent/workspace.go`) is precisely this project's own standing counter-example for why a
   confinement/staleness rule belongs at ONE chokepoint, not re-derived at each call site.

Graded HIGH, same bar as `24CODE-P4`: reachable by ordinary accident, zero attacker effort, and the
consequence (an operator's own edit silently destroyed with no error) is a correctness/data-integrity
breach on the one verb whose entire value proposition is "the operator stays in control of what touches
their folder" (`docs/02` L3.9). Not CRITICAL: no jail escape, no containment breach, and — once `b10`
lands — no live HTTP exposure; the gap is in the exam's own certification, not (after that commit) in the
shipped behavior at the one surface that currently exists.

## Cleared this pass

- `G-L39-C13d` (24CODE-P4's fix): re-verified 0/2000 resurrections, race-detector clean. Holds.
- `ChangeSet.ID`/`Files`'s sort-order determinism (`G-L39-C6f`'s own territory): no blind spot found beyond
  what the reviewer's `m-c6f-pointer-address` mutant already certifies.
- `Apply`'s own staleness check (`services/codeagent/changeset.go:226-243`): does compare digests
  (`curDigest != f.BaseDigest`) before writing — this is the HALF of the "staleness, one hop later" pair
  that IS implemented correctly; only `Revert`'s mirror-image check is missing. Not probed further for a
  second, independent gap this pass.
- `cmd/scd/code.go`'s staged `revert()` wiring (uncommitted): read and manually traced (not independently
  stress-tested this pass — no HTTP route exists yet to drive it against); the logic as read correctly
  refuses all-or-nothing on any applied-path mismatch before calling the frozen `Revert`.

## Shape of the fix (property, not code)

`Revert` must capture, at `Apply` time, the EXACT bytes it is about to write per path (not merely the
pre-apply "before" bytes it already keeps), and refuse — touching nothing — if any applied path's current
workspace content no longer matches what was captured, before restoring anything. This is a package-level
fix to `ApplyRecord`/`Apply`/`Revert` themselves (an `after map[string][]byte` sibling to the existing
`before`, filled by `Apply`, checked by `Revert`), not a wiring-layer workaround — the same reasoning
`CONTRACT.md`'s own Forbidden list already applies to `ID` ("memoized... never recomputed" is forbidden
there for the identical reason: the one correct implementation belongs where the gate can see it). Once
fixed at that layer, `G-L39-C6d` (or a new `G-L39-C6g`) should assert the tamper-after-apply refusal
directly against `codeagent.Revert`, and the wiring layer's duplicate check in `cmd/scd/code.go` becomes
provably redundant rather than load-bearing — worth removing then, not before.

## Tripwires (§3)

- `sh scripts/citations.sh --check` → `violations=0` (`cited=402 resolving=397 declared=0`).
- `sh scripts/lineage.sh --check` → `violations=0` (`files=418 json-bindings=9`).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `just tripwire` → deterministic subset GREEN except **`seal-fails-closed EPHEMERAL twins`**:
  `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared) — "the screen is LOCKED — the SEP will not issue
  a key; unlock and re-run."` An environmental condition of this box at run time (screen lock blocking SEP
  key issuance), not a regression in any file this pass touched — the identical class of speed bump
  `REVIEW-CODE-r6.md` §7 and `REVIEW-CODE-r7.md` §5 already named for this tripwire line on this host.
  Not forced, not worked around. Marked **unreachable-by-prover this round**, not clear. Every other
  tripwire line, deterministic and LIVE/unbuilt alike, matches the standing set every prior round in this
  tree has recorded.

## Probe classes run this pass

1. Orientation — compared Pass 1's HEAD (`11033066b`) against the current branch tip to enumerate exactly
   which gates/L3.9 units were accepted in between (`G-L39-C13d`, `G-L39-C6f`) before probing anything.
2. Direct re-execution of Pass 1's own reproduction against the CURRENT (fixed) code, to verify an
   ACCEPTED claim holds rather than trusting the review's report of it — `-race`-enabled, 2000 trials.
3. Reading the implementation behind a freshly-amended CONTRACT section in full (not just the new method),
   on the premise that a reviewer's attention to ONE new property in a file is not evidence about
   SIBLING properties documented in the same section.
4. Direct measured execution of a documented-but-ungated property (`Revert`'s staleness refusal) against
   the real, unmodified, already-accepted package function — a plain sequential reproduction, no
   concurrency needed, confirming the property fails every time, not intermittently.
5. Read-only trace of the currently-uncommitted wiring-layer code that touches the same function, to scope
   the finding's blast radius honestly (closed at the one HTTP surface about to exist; open at the package
   boundary and for any other caller) rather than either overstating it as live-and-exposed or dropping it
   as "already fixed."

**NOT RUN, gap visible, standing:** did not stress-test the staged `revert()` wiring under concurrency
(no HTTP route exists yet to drive it; `24CODE-P4`'s own session-race shape would be the natural next
probe once `/v1/code/apply`/`/v1/code/revert` are committed and mounted). Did not re-probe `H-code-f`
(the record/serve-after-supersession hole named `r7`/`r8`, still OPEN, still correctly ungated) — its own
mitigation (`cmd/scd/code.go:787-794`) is now present in the tree but exercising it needs the same
concurrent-HTTP-call harness Pass 1 found inconclusive at small sample sizes (0/25, 0/25); left for a pass
with budget to build a proper in-process harness against `codeEngine` directly (same package, `cmd/scd`,
can construct one without HTTP) rather than repeat Pass 1's inconclusive network-level attempt. Did not
run §4b (intent pass) — no whole-tier landing since the last read and this pass's budget went to the
measured package-level finding above.
