# AUDIT-CONFORM-2026-10-12B-CODE — second conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance). **Range audited:** `9f3b8fad6..a58a20bfb`
(HEAD), 24 commits — everything landed since `AUDIT-CONFORM-2026-10-12-CODE.md`'s own range ended,
including that audit's own filing commit (`05abbdf0d`), the rest of `24CODE-P3` items (1)-(2), the
prover's `24CODE-P4` and `24CODE-P5` passes, their reviewer-lane gating, and the first `D-C1`-`D-C4`
operator rulings.

## Method note

Read, in order, before opening any `REVIEW-CODE-*.md`/`REPORT-CODE-*.md` from this range: `docs/00-
PRODUCT.md` §§2-6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`'s standing rulings, the
conductor ADDENDUM (as appended to this prompt), and `docs/design/L3.9-L5.8-code-surface.md` (re-read
in full; it is this tree's `docs/02`). The five checks below were written down from those documents and
the first audit's own method, before reading the round's `REVIEW`/`REPORT` prose for content.

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit touches `gates/`.
2. **Mutant rule / definition of done** (`docs/03` §3-4) — nothing is presented as accepted/green/done
   without a recorded red mutant; a gate that has gone green but has no mutant yet is named as such, not
   rounded up.
3. **C9 — recorded before served** (spec C9; `docs/03` §5 "deferrals name their revival condition") —
   for the newly-mounted `/v1/code/apply` and `/v1/code/revert` routes specifically, since C9's own text
   names apply/revert by name ("each apply and revert with before and after digests").
4. **Decision-protocol discipline** (ADDENDUM §1-2) — reserved-set calls stay the operator's; a lane
   that hits a genuine fork files it through `DECISIONS-PENDING.md`, not as prose in a report nobody but
   an auditor reads.
5. **Ledger honesty** (`OPEN-FINDINGS.md`'s own preamble: "the only audit artefact the reviewer reads")
   — a `Status` cell is current with the substance; an act a row itself asked for, once performed, is
   reflected back onto that row, not just onto the row it was asked for.

## Verdicts

### 1. Separation of powers — HOLDS

`git show --stat --format='' <sha>` across every BUILDER commit in range
(`d3f09411e, a8138961, ea90a753, 518696b13, c2c60e985, 4bd78cebc, a79ee8218, a58a20bfb`) touches none of
`gates/`. `gates/` is touched only in REVIEWER commits (`d583a4a9, c3bf215f, 86efc0ac, 6114235, bc5b5d78,
1530efb4, 1530efb4, 100a173f3`) and the two OPERATOR filings, neither of which creates a gate file
(`7fe6d3ca0` is ledger-only; `b643c4486` touches `docs/reviews/`, `AWAITING-OPERATOR.md`,
`CODE-TREE.md`). `PROVER PASS 1` (`11033066b`) touches only `OPEN-FINDINGS.md` and its own
`AUDIT-FINDINGS-*.md`, consistent with the prover's own charter (find, never fix, never gate).

### 2. Mutant rule / definition of done — HOLDS; the one new green gate is correctly named not-yet-certified

Independently re-run, not taken on report text:

```
CGO_ENABLED=1 go build ./...                                           clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.9/...          74/74 PASS (incl. C6f, C6g, C13d)
sh scripts/mutants.sh --apply-all gates/L3.9                            18/18 deterministic RED, 2 livegate DEFERRED
sh scripts/citations.sh --check                                        violations=0 (cited=403 resolving=398)
sh scripts/lineage.sh --check                                           violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
```

`G-L39-C6f` (the `ChangeSet.ID` derivation) and `G-L39-C13d` (the Mirror closed/generation state) are
both green AND mutant-certified (`m-c6f-pointer-address`, `m-c13d-write-after-close-lands`, both RED,
re-confirmed above) — `r10` and `r8`'s acceptance rounds hold. `R8` also caught and repaired its own rot
(`m-c2-no-close`, silently detached by `b6`'s unrelated edit) by running the full-unit sweep rather than
only the new mutant — the exact discipline `docs/04` §3's `#10, again` entry and this project's own
`r138` memory both name as the thing that generalizes.

`G-L39-C6g` (`a79ee8218`, the `24CODE-P5` fix: `Revert` now refuses a tamper-after-apply) is green,
independently re-verified above, and has **no mutant yet** — correctly named as such in
`REPORT-CODE-b11.md` and `TODO-L3.9.md` ("Not mine to do this round: … a mutant for `G-L39-C6g`.
Reviewer instrument for GREEN gates"). Likewise the five wire routes' gates (`G-CODEh`–`G-CODEl`,
`1530efb4e`) were authored and verified RED before the routes existed, the routes were then built green
(`4bd78cebc`), and no report claims their acceptance mutant pass has run — `TODO-L3.9.md` names it as
the reviewer's next-round LIVE step. Neither is rounded up to "done" anywhere I found. This is the
correct, undramatic form of the first audit's own standard ("absence is the only honest representation
of absence") applied to a gate's own lifecycle stage, not just to a property.

### 3. C9 — recorded before served, for apply/revert — NAMED AS UNMET, NOT LAUNDERED

Read `cmd/scd/code.go`'s `apply`/`revert` (added `4bd78cebc`) directly: neither function calls anything
that appends to the record (no `recordEnvelope`, no record handle touched at all) before returning its
`wireApplyResult` to the caller. `cmd/scd/main.go`'s own mounting comment says so in the code itself:
*"Not `recordBacked`: none of them yet append to the record (`H-code-g`: the record's apply/revert row
shape is not named anywhere in `docs/` yet …)"*. `gates/code/CONTRACT.md`'s `H-code-g` entry (Amendment,
`1530efb4e`) names the same gap with a discharge condition (a round names the record row's shape, then
this unit extends `G-CODEk`/`G-CODEl` to assert it) and `OPEN-FINDINGS.md`'s `24CODE-P3` still lists item
1's "recorded BEFORE answered (C9)" among what is NOT yet satisfied. **Verdict: C9 is currently unmet by
the shipped apply/revert routes, and every artifact that would let a reader believe otherwise — the
CONTRACT, the code comment, the ledger — says so plainly, in the same round the gap was introduced.**
This is exactly `docs/03` §5's "deferrals name their revival condition," correctly applied; nothing here
is presented as more complete than it is.

### 4. Decision-protocol discipline — HOLDS for the four D-C rulings; one fork never reached the channel that exists for it

`b643c4486` rules `D-C1`–`D-C4`, all reserved-set items (a model admission/pull, a `docs/00` §3
definitional reading, an MBOM-adjacent provenance paper, and the merge-to-main act), under an explicit,
timestamped operator word ("2026-10-12 07:40: … make the best call and action the result") and labels
every ruling `delegated`, reopenable at his word — matching the ADDENDUM's own mechanism and this
project's established precedent for broad delegation (`docs/00` §6's 2026-10-11 shell-cleanup and L3.8
rows use the identical "his hand, his to overrule" shape). `D-C2`'s ruling *tightens* the full-lineage
reading (a generative reward model/judge now counts as a teacher) rather than relaxing it — the
conservative direction, not the drift-lenient one this role exists to catch. No model's rostered status
changed as a result (re-confirmed: `lineage.sh --check` violations=0, unchanged file/binding counts).
`CODE-TREE.md`'s attached note also correctly discloses, rather than hides, that two of the operator's
own edits landed inside a REVIEWER-labeled commit (`100a173f3`) because the operator's direct commit was
refused by the permission system — flagged in finding `24CODE-P8` below, not a ruling defect itself.

**The gap:** `REVIEW-CODE-r8.md` and `REVIEW-CODE-r13.md` each explicitly identify a live fork —
whether `24CODE-P4`'s `OPEN-FINDINGS.md` row should move to `CLOSED` (with `H-code-f` carried forward as
a named residual) now that its gate/mutant mechanism (`G-L39-C13d`) is accepted, or must stay `OPEN`
until `H-code-f` itself discharges — and each declines to rule on it, correctly, since the question is
whether this specific judgment call falls inside the reviewer's standing `Status`-closure delegation
(`OPEN-FINDINGS.md`'s own rules section) or is reserved to the operator's own column. `r13` names this
plainly: *"If this ledger staleness itself needs flagging the way `24CODE-P2` flagged `24CODE-P1`'s,
that is an auditor-pass observation, not a reviewer self-grant."* That is the correct move — but the
ADDENDUM's own §1 gives this exact situation ("an unratified choice that blocks real progress... a
scope reading") a channel: append it to `ops/conductor/DECISIONS-PENDING.md` under `## OPEN` and
continue. `grep -n "24CODE-P4\|H-code-f" ops/conductor/DECISIONS-PENDING.md` returns nothing — the fork
was named twice, correctly, in two review documents, and never filed where the decision protocol
actually looks. Named as `24CODE-P7` below: a process gap, not a wrong call by either round.

### 5. Ledger honesty — HOLDS for `24CODE-P1`'s own closure; one recursive staleness found in `24CODE-P2`'s own row

`REVIEW-CODE-r12.md` (`100a173f3`) appended `24CODE-P1`'s `CLOSED` status exactly as `24CODE-P2` asked,
independently re-verified above (§2's mutant pass) rather than re-trusted. But `24CODE-P2`'s own row
(`OPEN-FINDINGS.md:397`) — filed asking for exactly that one-line append — still reads `Status: OPEN …
routed to the reviewer lane to append 24CODE-P1's own closure,` unchanged since the auditor filed it,
even though the very commit that performed the append (`100a173f3`) is the same commit `24CODE-P5` and
the ledger itself cite elsewhere in this range. The ask was fulfilled; the row asking for it was never
told. Named as `24CODE-P6` below — the same shape `24CODE-P2` itself diagnosed, reproduced one level up,
caught here rather than left for a third pass to find a third time.

## Findings filed

- **`24CODE-P6`** (LOW, ledger hygiene, recursive) — `24CODE-P2`'s own `Status` cell was never closed
  even though the one-line act it asked for (`24CODE-P1`'s `CLOSED` append) was performed in the very
  commit (`100a173f3`) this file's own `24CODE-P1` row now cites. Appended below, `Status: OPEN` — not
  closed by this pass.
- **`24CODE-P7`** (MED, decision-protocol routing) — a live `Status`-closure fork for `24CODE-P4`
  (CLOSED-with-named-residual vs. stay OPEN) was identified and correctly left unruled by two
  consecutive reviewer rounds (`r8`, `r13`), each naming it as not theirs to decide — but neither round,
  nor anything since, filed it to `ops/conductor/DECISIONS-PENDING.md`, the channel the ADDENDUM itself
  specifies for exactly this shape of fork. It currently exists only as prose in two `REVIEW-CODE-*.md`
  files, which risks exactly the rot `docs/03` §5 and this role's own charter name — a hole that looks
  handled because it was *discussed*, not because it was *routed*. Appended below, `Status: OPEN`.
- **`24CODE-P8`** (LOW, process/mechanism) — `ops/conductor/ADDENDUM.md` is named in its own §2 as
  reserved ("mechanically denied to every conductor role... only the operator applies"), yet two of the
  operator's own edits to it landed inside a REVIEWER-labeled commit (`100a173f3`), because the
  operator's direct commit was refused by the permission system and the edits were picked up as an
  incidental byproduct of the reviewer's next commit sweeping the working tree. The content is
  confirmed as the operator's own (`CODE-TREE.md`'s own note, corroborated by `b643c4486`'s later word),
  and the incident is self-disclosed rather than hidden — but "mechanically denied" did not, in fact,
  hold for this commit; it held by the content being benign and by a human explanation after the fact,
  not by the mechanism refusing the diff. Appended below, `Status: OPEN`.

## What a clean pass says, named plainly

No invariant drift and no gate laundering were found: the one unmet spec property this round introduced
(`C9` for apply/revert) is named everywhere a reader would look, not hidden behind "mounted" or "built."
The four reserved-set rulings this round are genuinely the operator's, correctly labelled, and the one
definitional call among them tightens rather than loosens the full-lineage rule. What is not clean is
process hygiene one level up from the product: a decision fork talked about but not filed, and a ledger
row's own ask fulfilled but not reflected back onto itself. Both are the kind of gap only a cold pass
reliably catches, because both read as "handled" to anyone who was there for the conversation.
