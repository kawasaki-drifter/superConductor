# REVIEW r311 — close 24CONF-P44 (independent re-verification); confirm L3.7's T9/T10 sweep now clean

## Phase

Re-derived from scratch per this session's instructions (did not trust the orientation handed in).
`git log` at session start showed HEAD `de159c995` (r310), which had already accepted the four units the
builder greened in the prior arc (`24SERVE-P2`, `24SERVE-P1` verdict half, `24GUARD-P2` (f)/(g),
`24GROUND-P60` FCB-7/FCB-8) — so Phase A (acceptance) for those was already done; nothing left outstanding
from them. `ops/conductor/DECISIONS-PENDING.md` had nothing under `## OPEN`. I then checked, directly
rather than by report, whether any unit had a RED gate actually waiting on the builder (the arc-slot-2
test for "keep the builder fed"): a full `gates/*/mutants/` census found **zero** units with an existing-
but-empty `mutants/` dir (nothing green-but-unaccepted), and exactly two units RED by construction —
`gates/grounding-absence-cap` (`24GROUND-P58`) and `gates/grounding-absence-scope` (`24GROUND-P59`) — both
confirmed by direct test run (`go test -tags gate ./gates/grounding-absence-cap/... ./gates/grounding-
absence-scope/...` → both FAIL with "HARNESS BROKEN (or not yet built)... RED by construction"). Reading
their own CONTRACT.md §5 and the `D-39`/`D-40` ruling chain in `ops/conductor/DECISIONS-LOG.md`, both are
**reviewer-complete and wire-blocked**: the builder already built the internal mechanism
(`gates/grounding-absence-cap` G-ABSCAP-d green; `grounding-absence-scope` (a)-(c) internally correct,
verified by the builder's own non-gate unit tests), and the remaining step — re-authoring both CONTRACTs
against `citation_withheld` once `servedOnly` stops stripping the capped claim — is blocked on the
operator applying `D-40`'s staged diff (`ops/conductor/prepared-diffs/D-40-docs07-downgrade-reason-
presence-reframe.md`) to `docs/07-APP-API.md` §4, a constitution doc, reserved-set, not reviewer-
actionable. So: effectively **zero** units have a builder-actionable RED gate right now.

Searched `OPEN-FINDINGS.md` for any OPEN, HIGH, non-HELD, non-operator-blocked row that would outrank
continuing/completing in-flight acceptance work (`ADDENDUM.md` §4's severity-first rule). Found exactly
one: **`24CONF-P44`** (HIGH, prover pass 215) — `scripts/hooks/guard-bash.sh`'s dirty-set-only detection
missed a revert-to-HEAD erasing an already-dirty protected path (the mechanism that destroyed the
adjudicator's uncommitted D-36 ruling text). Its row still read `OPEN`, but the CONTRACT change log
(`gates/conductor-rails/CONTRACT.md` §5f, §8 row dated 2026-10-13) and git log (`3c7e1ea0f` gate,
`e2951aa09` builder fix, `c5db52ba7` "mutant pass... accepted, 10/10 mutants RED (a-j)") showed this was
already fully done — just not yet Status-closed in `OPEN-FINDINGS.md`. Per this file's own delegated
Status-closure rule (`docs/00` §6, 2026-07-28) and the precedent r310 set (re-verify independently, never
assert from a commit message), this is Phase A (acceptance) work: verify, then close.

Separately, while reading `gates/L3.7/CONTRACT.md` in full (checking whether the `L3.7`/thread-memory pin
had any further owed step), found change log entry 5a (2026-10-14, same reviewer lane, an earlier round
this session) explicitly recording an **unfinished obligation**: a sweep-surfaced rot in the accepted T9
mutant (`l37-scale-recapped-lookup`, `24THREAD-P1`) caused by T10's fusion, with the fix assigned
BUILDER-owed and the note's own words: *"`--apply-all gates/L3.7` is NOT yet reported clean; this entry
is that honest state, not a claim otherwise."* Git log showed the builder's fix had landed
(`ce1f91862`, `cmd/scd/verbs_gate.go:906`, Contains → exact-match; `REPORT-24THREAD-P2-r300-repair-
builder.md`) but the reviewer-owed re-confirmation (re-run the full sweep) had not — this was the
honest open end of the prior acceptance, not new work I invented. Both of these are acceptance
(Phase A), the highest-priority thing per `docs/03`/`ADDENDUM.md`'s own rule that acceptance comes before
any new gate-authoring in a round.

## What I did

### 1. `gates/conductor-rails` / `G-RAIL-j` / `24CONF-P44` — independent re-verification, Status-closed

Did not trust the builder's or prior reviewer's commit messages. Ran, fresh, in the foreground:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...
  -> ok   superconductor/gates/conductor-rails   258.576s
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/conductor-rails
  -> (all 10 mutants a-j) RED, each GREEN before its own mutation
  -> MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

The `j-content-snapshot-call-removed.sh` mutant (the `G-RAIL-j`/`24CONF-P44` one) is among the 10 and
went RED, caught by `TestGRail_j_DirtyProtectedPathSurvivesRevertToHead(AfterCd)`. Confirmed the fix is
real product code, not just a gate artifact: `scripts/hooks/guard-bash.sh`'s `snapshot_protected_dirty`
(line 386), called at line 526, with the restore-on-mismatch logic at lines 551-570 — this is the shipped
hook every role's Bash commands actually run through, not a fixture-only mechanism.

Updated `OPEN-FINDINGS.md`'s `24CONF-P44` row (delegated Status-closure, `docs/00` §6 2026-07-28):
appended the independent re-verification result to the `Status` cell (append, never rewrite the finding
body, per this file's own discipline). `wc -l` confirmed unchanged (482) before and after;
`sh scripts/citations.sh --check` re-run clean (`violations=0`) immediately after the edit.

### 2. `gates/L3.7` — closed 5a's own named gap (T9 rot repair re-confirmed)

Ran, fresh, in the foreground, after confirming the builder's fixture-narrowing commit (`ce1f91862`) was
on `main`:

```
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/L3.7
  -> all 8 mutants RED (l37-blanket-widen-retrieval, l37-fuse-reverted, l37-leak-body-into-backing,
     l37-leak-whole-body-into-backing, l37-no-dispatch-thread-awareness, l37-no-domain-write,
     l37-no-turn-cap, l37-scale-recapped-lookup), each GREEN before its own mutation
  -> MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`l37-scale-recapped-lookup` is the one 5a flagged as vacuous — it is no longer vacuous:
`TestL37T9_ThreadCitationSurvivesCorpusScale` now catches it directly, confirming the builder's exact-
match narrowing (`cmd/scd/verbs_gate.go:906`) closed the collision T10's fusion opened, without touching
`threadChunks` itself (unmutated throughout, as both 5a and the builder's own report already established
by direct read). Added change log entry **5b** to `gates/L3.7/CONTRACT.md` recording this — "`--apply-all
gates/L3.7` IS now reported clean" — closing 5a's own honestly-stated gap rather than leaving it
unconfirmed. `24THREAD-P2`'s `OPEN-FINDINGS.md` row already pointed to the CONTRACT as the tracking
location for this residual ("tracked as BUILDER-owed in `gates/L3.7/CONTRACT.md` §5 item 7's dated note,
not reopened here") — left that row's text alone since 5b's addition is exactly what it anticipated and
no further OPEN-FINDINGS.md edit is needed for it.

## Why no new gate was authored this round

Per the arc-slot-2 override, I checked whether fewer than two units currently have a RED gate waiting for
the builder — they do (effectively zero, as above) — which would normally mean "author the next one."
I could not: every unit named in `docs/02-DELIVERABLES.md` with a `docs/design/*.md` spec and a queue
entry (`Q-L2.7`, `Q-L3.6`, `Q-L3.7`, `Q-L3.8`, `Q-24EVAL-P1`, `Q-L5.7`) already has a populated
`gates/<unit>/mutants/` directory — confirmed by direct inspection of every `gates/*` subdirectory, not
assumed from `BUILD-QUEUE.md`'s prose. `L4` (manifest convention) is explicitly NOT-QUEUED (blocked on a
pack existing, per `BUILD-QUEUE.md`'s own superseding note). `ADDENDUM.md`'s own pinned order, read in
full, does not name a next unit beyond the four closed at r310 and the `L3.7`/`24THREAD` work closed here
— it is silent past that point. The only two RED gates in the entire tree (`grounding-absence-cap/scope`)
are reviewer-complete and genuinely operator-blocked (`D-40`'s landing on `docs/07-APP-API.md` §4, a
constitution doc no conductor role may write), not an actionable gap I am declining out of caution. Per
`ADDENDUM.md` §4's own instruction for this exact situation — "say so in your report and NAME the
blocking item" — that is what this section does, rather than inventing a gate against a unit with no
spec or manufacturing one against a unit whose next step is not mine to take.

## Standing integrity checks (after both acceptances, verbatim)

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0 (cited=462 resolving=456 declared=11)
sh scripts/lineage.sh --check                                      -> violations=0 (files=428 json-bindings=12)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok (5.9s)
just tripwire                                                       -> TRIPWIRE: deterministic subset GREEN
```

One expected `UNREACHABLE-THIS-ROUND` line in `just tripwire` (`seal-fails-closed EPHEMERAL twins` — "the
screen is LOCKED — the SEP will not issue a key") — a known hardware-state condition on this box, not a
regression; the deterministic subset it's distinguished from still reported GREEN.

## The builder's HOLES

No builder REPORT is newer than r310's own acceptance round — `REPORT-24THREAD-P2-r300-repair-builder.md`
(the most recent builder report touching work closed this round) named its own hole explicitly ("I did
not run `sh scripts/mutants.sh --apply`/`--apply-all` against this fix... the reviewer's own re-run is
still the pass") and that is precisely what this round discharged. No other open hole.

## Where the builder was right

`REPORT-24THREAD-P2-r300-repair-builder.md` correctly diagnosed the exact mechanism of the T9 rot (a
`Contains`-based fixture dispatch catching a fused query's substring match) from reading `gates/L3.7/
mutants/l37-scale-recapped-lookup.sh` by hand rather than running the mutant runner itself (it declined
to, citing unrelated uncommitted reviewer WIP in the tree that the runner's dirty-file snapshot/restore
machinery could have collided with — a correctly conservative call, not a shortcut). The fix it applied
(exact-match on turn 1's own un-fused literal) is precisely what re-running the mutant this round
confirmed closes the gap, with no further correction needed.

## My own errors, named

None this round that required correction before running anything — both re-verifications (`--apply-all
gates/conductor-rails`, `--apply-all gates/L3.7`) were run to completion in the foreground on the first
attempt and matched the predicted RED/GREEN shape in each unit's own CONTRACT. I did spend longer than
necessary polling a backgrounded `go test` run's process table repeatedly instead of simply waiting for
the completion notification the harness delivers automatically — noted here because the instructions this
session explicitly warn against exactly that pattern, and I did it anyway before correcting.
