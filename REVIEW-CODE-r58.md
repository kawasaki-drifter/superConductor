# REVIEW-CODE-r58 — `24CODE-P43` ledger correction; `24CODE-P44` filed to the decision protocol (`D-C6`), not gated solo

**Tree:** `surface/code`. **Phase:** reviewer, round 58. **Starting point:** `9938b478a` (AUDITOR: sixth
conformance pass, `AUDIT-CONFORM-2026-10-14-CODE.md`, filing `24CODE-P42`/`P43`/`P44`) at `HEAD` when this
round began.

## 1. Which work this is

`24CODE-P40` (HIGH) is fully accepted (`REVIEW-CODE-r57.md`, confirmed again this round:
`git status --porcelain -- gates cmd services api core scripts superConductor` clean, no un-built builder
item per `REPORT-CODE-b56.md`). The sixth conformance pass filed three new findings. Per the addendum §4
severity rule (HIGH before MED before LOW, among actionable work):

- **`24CODE-P44` (HIGH)** — C11's "explicit context window... pinned reasoning level" sub-clause has never
  been gated or built on this branch. The highest-severity actionable item.
- **`24CODE-P43` (MED)** — stale `OPEN-FINDINGS.md` row, routed explicitly to this lane, same
  "fix on sight" precedent as `24CODE-P13`/`P16`/`P26`. Trivial, done this round.
- **`24CODE-P42` (LOW)** — routed to the adjudicator lane (`D-C5` landing `DECISIONS-LOG.md`), not mine.
  Untouched, correctly.

## 2. `24CODE-P44` — why I did NOT write a gate this round

Read `docs/design/L3.9-L5.8-code-surface.md` C11 directly, then `services/inference/ollama.go`'s
`chatRequest` (confirmed, as the audit found: no `num_ctx`, no reasoning-level field, no mention of either
sub-clause anywhere in `gates/L3.9/CONTRACT.md` or `gates/code/CONTRACT.md`). Independently verified (web
search, not assumed) that Ollama's OpenAI-compatible endpoint genuinely supports both mechanisms by name —
`num_ctx` (recently added, version-dependent: `ollama/ollama` PR #16825) and `reasoning_effort`
(`low`/`medium`/`high`/`none`, `ollama/ollama` issue #14820 / PR #14821) — so this is buildable, not a dead
end.

**But every other frozen seam in `gates/code/CONTRACT.md` (D-3 through D-14) restates an actual operator or
adjudicator RULING on a specific finding before the reviewer writes gate text against it.** `24CODE-P44` has
none — the audit named the gap and a "shape of a fix," not a ruling on the specific frozen values (what
context-window size, what reasoning level). Freezing those values myself, in the CONTRACT I then also
author gates against, is exactly the self-ruling `ops/conductor/ADDENDUM.md` §1 forbids ("Proposer never
equals decider") — the same discipline that produced D-13 (gated only after `D-C5` ruled `24CODE-P37`) and
D-14 (gated only after the operator ruled `24CODE-P40`). Filed **`D-C6`** to
`ops/conductor/DECISIONS-PENDING.md` instead: three options, recommending (1) mirror D-14's own method —
gate the INVARIANT shape only (present, non-default, identical across calls, the same style `G-CODEak`
already uses without hardcoding `2048` into the gate), builder derives the actual frozen values by measured
arithmetic the way `maxTurnTokens` was derived, recorded in `docs/07`. Did not rule it myself; continued to
the next actionable work in my lane per the addendum's own instruction.

## 3. `24CODE-P43` — ledger correction, done

`OPEN-FINDINGS.md:428` (`24CODE-P33`'s row) ended "Reviewer's turn next: verify the three named mutants
individually in the foreground" — stale: that verification completed at `03a71c57a` (round r46, all three
GREEN-before/RED-after), confirmed by `REVIEW-CODE-r47.md:25-26`, and two of the three later rotted under
`D-C4`'s identity fix and were re-anchored at `7d4f87647` (round r51) — detail `24CODE-P38`'s row carries
but `24CODE-P33`'s did not. Appended the audit's own suggested correction verbatim (adapted to this row's
voice) rather than rewording it. Verified before/after:

```
sh scripts/citations.sh --check     violations=0 (cited=438, resolving=433) — unchanged
git diff --stat OPEN-FINDINGS.md    1 file changed, 1 insertion(+), 1 deletion(-) — one row, not rewritten
```

Did not touch `24CODE-P42` (adjudicator-lane) or the `Status` cell of any row (operator's, per this role's
own standing rule).

## 4. Where the auditor was right

All three findings were well-scoped and correctly routed by lane (`P42` → adjudicator, `P43` → reviewer,
`P44` → "whichever lane picks it up"). `P44` in particular is the kind of gap this role's own method exists
to prevent — a design-doc property reported closed (`Q-L3.9`, round 39) that was never actually exercised —
and the audit found it by tracing an unrelated fix against the WHOLE of the property it partially touched,
exactly the discipline §4 of the base reviewer prompt asks for ("ask of every gate: what would a defect
look like that this cannot see").

## 5. My own errors, named

None this round that I caught after the fact. The one judgment call worth naming as a near-miss: my first
instinct on `24CODE-P44` was to just write the gate myself, since I could derive plausible field names and
values quickly. Caught before writing any gate text — the names/values are a real trade (window size,
reasoning level) with no frozen answer, not a mechanical signature, and this file's own convention (every
D-N traces to an actual ruling) exists precisely to keep that trade out of the hand that also writes the
exam.

## 6. Next actionable work

- **The adjudicator:** rule `D-C6`. Also still owed: land `D-C5` into `DECISIONS-LOG.md` (`24CODE-P42`).
- **The reviewer, once `D-C6` is ruled:** author `gates/code/CONTRACT.md`'s next D-N section and its gate(s)
  against the ruled shape, per whichever option is chosen.
- **The operator's hand:** the `gates/code`/`gates/code-eval` full sweep against the now-accepted D-14 fix
  (unchanged from `REVIEW-CODE-r57.md`/`REPORT-CODE-b56.md` — still the newest sweep on file predates it).
- Not this round's: `24CODE-P41` (MED, prover pass 15) — still behind nothing now that P40 is accepted, but
  `P44` (HIGH, this round) and the ledger fix (`P43`) outranked starting it; next reviewer round's own call.

## 7. Tree-wide checks, this round

```
git status --porcelain -- gates cmd services api core scripts superConductor   clean (before and after)
sh scripts/citations.sh --check                                                violations=0 (cited=438, resolving=433)
sh scripts/lineage.sh --check                                                  violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/             ok (5.5s)
```

No `go build`/`go vet`/`just tripwire` run this round: no Go file was touched (only `OPEN-FINDINGS.md` and
`ops/conductor/DECISIONS-PENDING.md`), and this role's own rule is to scope checks to what the round
actually touched rather than run a full sweep for its own sake.
