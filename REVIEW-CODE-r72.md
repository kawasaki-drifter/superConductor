# REVIEW-CODE-r72 (surface/code) — accept `G-CEVAL-g`; fix `24CODE-P53`'s stale `OPEN-FINDINGS.md` row

**Tree:** `surface/code`. **Phase:** reviewer, round 72. **Starting point:** `b62925e36` (AUDITOR,
seventh conformance pass, `AUDIT-CONFORM-2026-10-15-CODE.md`) — `8965f9c6a` (BUILDER b70) had just
built `G-CEVAL-g` green; per `docs/03-METHOD.md`'s definition of done, a built-green gate is not
accepted without an individually-verified red mutant. The audit's own `24CODE-P53` (LOW) also named a
stale `OPEN-FINDINGS.md` row routed to this lane.

## 1. What I did

### `G-CEVAL-g` acceptance mutant — measured, corrected, verified RED

Confirmed green first: `CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCevalG -v
./gates/code-eval/...` — PASS (12.1s).

**First attempt (`g-ceval-g-close-only-if-session-id.sh`, committed `b85b3bd25`): reverted only
`run_one_task`'s close condition** (`if workspace_opened:` back to the pre-fix `if session_id:`).
Ran it via `sh scripts/mutants.sh --apply ...` — **came back VACUOUS** ("gate STAYED GREEN under this
mutant"). Rather than widen the gate or call it done anyway, measured why with two disposable probes
(hand-edited `eval/code_bakeoff.py`, run directly against `go test`, restored from a backup in
`.tmp-review-backup/` before any commit; `git diff --stat` confirmed clean before and after each):

- Disabling only the `supersedes` retry (the §1/§5 HOLE the CONTRACT and `REPORT-CODE-b70.md` both
  call "unreachable through this driver's own normal flow"), close fix left intact → **GREEN**, as
  expected. The primary fix alone is sufficient; the retry is a genuine backstop.
- Disabling only the close condition, retry left intact → **GREEN** (this is what the committed
  mutant had already shown) — the retry fires on exactly the 422-no-refusal-code shape the defeated
  close produces, and silently repairs the follow-up task's workspace POST. **The HOLE note's claim
  of "unreachable" is true only under this driver's *normal* operation — a mutant that defeats the
  close *does* reach it, which is precisely why the single-mechanism mutant was vacuous.**
- Disabling both together → **RED**, for the right reason (`followUp.Terminal == "refused"`,
  reproducing run-2's actual historical state).

Corrected the committed mutant (`1b91ed9cc`) to revert both halves together, re-ran it through
`sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-g-close-only-if-session-id.sh`:
**RED** (caught), **GREEN before**. Tree confirmed clean after restore (`git status --porcelain`).
Amended `gates/code-eval/CONTRACT.md`'s `G-CEVAL-g` entry, its §5 HOLE note, and §6 changelog with the
full measurement — not just the passing result, but the vacuous one and what it means for the HOLE's
own wording. `G-CEVAL-g` is DONE.

### `24CODE-P53` — the stale `OPEN-FINDINGS.md` row, routed to this lane

The audit's seventh pass found `24CODE-P50`'s row still framing all three `D-C11` items as ahead of
the reviewer, when items (1) and (2) were both gated and built in-range, and item (3)'s own stated
mechanism (a `provision-loadout.sh` digest bug) had been measured and found not to reproduce. Applied
the audit's own suggested correction to `24CODE-P50`'s row (updated further: item (2)'s mutant pass
also landed this round, so it is now DONE, not merely built), and closed `24CODE-P53`'s own row with a
`DONE, round r72` note, same precedent `24CODE-P13`/`P16`/`P26`/`P43` set. Backed up the file to
`.tmp-review-backup/OPEN-FINDINGS.md.r72-bak` first; line count unchanged (448 both before and after);
`sh scripts/citations.sh --check` → `violations=0`.

## 2. `--apply-all` / `--verify-applies` result

Not run over `gates/code` — no builder commit touching `cmd/`, `services/`, `api/`, `core/` landed
this round (this round's builder commit, `8965f9c6a`, predates my starting point and was already
covered by its own report). Per `ops/conductor/ADDENDUM.md` §0 the reviewer no longer runs the full
`gates/code` sweep; this round touched only `gates/code-eval/mutants/` and two docs. The single new/
corrected mutant was verified individually in the foreground, per the ADDENDUM's standing instruction
for this tree.

## 3. The builder's prior holes

`REPORT-CODE-b70.md` named the belt-and-suspenders retry as unreachable and ungated by design — this
round's measurement shows "unreachable through this driver's own normal flow" is accurate but
incomplete: it IS reachable by a mutant that defeats the close it backs up, which is exactly why a
single-mechanism mutant for `G-CEVAL-g` doesn't work. The builder's judgment that no gate should
independently exercise the retry still holds (doing so would mean scripting a fault the driver itself
never produces) — recorded as a sharpened HOLE note, not a correction of the builder's work.

## 4. Verification

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0
sh scripts/lineage.sh --check                                         # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCevalG -v ./gates/code-eval/...   # PASS, unmutated
sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-g-close-only-if-session-id.sh
    # RED (caught), GREEN before; tree restored clean
```

`just tripwire`'s own pre-commit hook invocation hit the same already-named, already-understood
transient shared-machine scratch-device contention twice this round (`TestG12j_ReadContainedByEnforcement`,
`hdiutil detach -force` failing to tear down an orphan RAM-scratch fixture) — same shape as
`REVIEW-CODE-r55.md` §6, `REVIEW-CODE-r36.md`, `REVIEW-CODE-r6.md`, `REVIEW-CODE-r21.md`,
`REPORT-CODE-b70.md`'s own round. Not a regression in this unit; per `ops/conductor/ADDENDUM.md` §0 I
did not touch, inspect, or stop any other process. Retried with no other change both times: the commit
went through.

## 5. My own errors, named

The first mutant I wrote and committed (`b85b3bd25`) was vacuous — I had not measured against the real
code before writing it, only read the diff and assumed reverting the one line the diff's own prose
foregrounds ("the unconditional close") would be enough. This is exactly the discipline `docs/03`
exists to enforce and I skipped it on the first pass. Caught it because `--apply` reported VACUOUS
rather than trusting my own read of the code, measured why with disposable probes, and corrected the
committed mutant in a second commit (`1b91ed9cc`) with the reasoning recorded rather than silently
fixed.

## 6. Next actionable work

- `24CODE-P51`/`D-C10`: `G-CODEax`'s `data: null` subtest + mutant — still reviewer-first, unattempted
  this round (`ops/conductor/STOP` appeared mid-round; finishing this unit of work cleanly rather than
  opening a new one, per the STOP note's own "no new arc starts after you" reading).
- `G-CODEay`'s own mutant pass (D-C11 item 1) is still owed — noted in the `24CODE-P50` row correction
  above, not attempted this round.
- The hand's re-sweep + run-3, after `24CODE-P51` lands, per the ADDENDUM's own order.
