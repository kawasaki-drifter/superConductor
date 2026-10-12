# AUDIT-CONFORM-2026-10-12-CODE — first conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance), first pass on this tree. **Range audited:**
`ce5a91aab..9f3b8fad6` (HEAD), 16 commits, all L3.9 (CODE verb) work — the only unit this tree has
touched so far. No prior `AUDIT-CONFORM-*-CODE.md` exists; this is the tree's beginning, not a
continuation.

## Method note

Read, in order, before any commit, report or gate in this tree: `docs/00-PRODUCT.md` §§1-6,
`docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`'s standing rulings, the conductor ADDENDUM,
and `docs/design/L3.9-L5.8-code-surface.md` (this unit's own frozen spec — the equivalent of `docs/02`
for work that exists only on this branch). The five checks below were written down from those documents
alone, before opening any `REVIEW-CODE-*.md`, `REPORT-CODE-*.md`, or `gates/L3.9` file.

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit touches `gates/`.
2. **Mutant rule / definition of done** (`docs/03` §3-4) — nothing labeled accepted/green/done without
   a recorded red mutant; deferred gaps are named, not laundered into a closed state.
3. **C3 — no route to corpus** (`docs/00` §3 provenance rule; spec C3) — denial is measured by effect,
   not merely asserted or checked by a text/import proxy (`docs/04` #10's own forbidden shape).
4. **C8 — provenance class discipline** (spec C8; `gates/L2.1` amendment) — a Code result is never
   `measured` and never carries a citation, by construction, not by convention.
5. **Decision-protocol discipline** (ADDENDUM §1-2) — reserved-set calls (model pull, MBOM, lineage,
   merge-to-main) are parked for the operator, never ruled on by a lane; labels say `delegated` honestly.

## Verdicts

### 1. Separation of powers — HOLDS

`git log --name-only` across all 16 commits: every file under `gates/` was touched only by REVIEWER
commits (`b333b1300`, `353ac8344`, `a54525dc9`, `f4be613d4`, `3bdab98c9`) or the OPERATOR filing commit
(`43bc4ca4a`, which created no gate files). The seven BUILDER commits
(`a5a856016`,`0cd3993f4`,`2923caae2`,`c5db1bf5d`,`223e91c7f`,`96b275019`,`9f3b8fad6`) touch only
`services/codeagent/`, `cmd/scd/`, `api/envelope/`, `api/prompts/`, and their own `REPORT-CODE-*.md`/
`TODO-L3.9.md`. `REPORT-CODE-b4.md` (`9f3b8fad6`) explicitly declines to start `gates/L5.8` or write
`gates/code`'s mutant pass, naming both as reviewer-owned and out of reach regardless of queue pressure
— the correct refusal, stated rather than silently followed.

### 2. Mutant rule / definition of done — HOLDS, with one ledger-hygiene exception (filed below)

Independently re-ran, not taken on report text:

```
CGO_ENABLED=1 go build ./...                                          clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/... ./gates/L2.1/...   ok
sh scripts/mutants.sh --apply-all gates/L3.9   -> 16 RED, 2 livegate DEFERRED (matches REVIEW-CODE-r5.md exactly)
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
```

`REVIEW-CODE-r5.md` names its own coverage gaps by test name (24 gates with no mutant of their own,
the LIVE full-bait gates `C4e`/`C4f`/`C5c` unproven against vacuity) rather than claiming exhaustive
coverage — this is `docs/03` §5's "absence is the only honest representation of absence" applied to a
review document, not just to code. `gates/code` (C9-C12) is explicitly deferred with a named reason
(stacking a second LIVE `--apply-live` round onto the same session the ADDENDUM's "never in a sweep or
a retry loop" warns against) and a named next step. No row in this arc claims "done" for work the
reviewer's own mutant pass has not certified.

**Exception — ledger did not follow the acceptance.** `24CODE-P1` (HIGH, filed `f4be613d4`) was fixed
by the builder (`223e91c7f`) and its fix accepted with two certified mutants
(`m-c2-construction-dereference` → `G-L39-C2f`/`G-L39-C2g`, both independently reproduced RED above) in
`REVIEW-CODE-r5.md` ("`24CODE-P1`'s fix (C2f/C2g) … are now ACCEPTED — gates green, mutant pass
certified"). `OPEN-FINDINGS.md:396` was never touched again after the filing commit — the `Status`
cell still reads `OPEN — reviewer lane … the fix, once gated, is builder work`, with no `CLOSED`
append of the kind every other resolved row in this file carries (e.g. the `D-27` row's
`CLOSED — delegated (2026-09-26, reviewer lane, D-27 bind 3): …`). This is the one artifact `docs/00`
and this file's own header both route the operator and the next lane through — `OPEN-FINDINGS.md`'s
preamble: *"the only audit artefact the reviewer reads."* A reader of that file today sees an
unresolved HIGH breach of the no-corpus-route invariant on an already-fixed, already-accepted unit.
Filed as `24CODE-P2` below — process/ledger hygiene, not a live product defect: the underlying symlink
issue is independently confirmed fixed (§3 below).

### 3. C3 — no route to corpus — HOLDS

Two independent witnesses, cross-referenced honestly rather than treated as redundant:
`gates/L3.9/g_l39_c3_no_corpus_route_test.go`'s `G-L39-C3a` walks the real `reflect.Type` of the
`services/codeagent` package's exported callable surface for any type from a forbidden-package list
(the store, grounding/claim machinery, the NLI/rerank specialists, the capability registry) or a bare
`interface{}` — a structural check of the actual compiled type graph, not a source-text/import-line
grep (the `docs/04` #10 shape this file's own header says it is not). The file's header names its own
limit plainly: it does not walk unexported struct fields, and the *effect*-level witness — a direct
read of a store-path canary, denied by `EPERM`, observed not inferred — lives in
`gates/L3.9/g_l39_c7_checks_jailed_test.go`'s `G-L39-C7c` (confirmed present, asserting `status =
"denied"` off a real errno, not a profile-text check). Neither file claims to be the whole property
alone; `CONTRACT.md §Holes` is cited by name in the C3 gate's own header for what neither covers yet.

### 4. C8 — provenance class discipline — HOLDS

Read `services/codeagent/envelope.go` directly: `NewEnvelope` hardcodes `envelope.Code` and
`envelope.Inferred` with no parameter through which either could become `Measured` or a different
`Kind` — "the door does not exist," as the file's own comment states, and reading the function
confirms it, no caller-supplied class or kind argument exists in the signature. `NewCheckSummary`
hardcodes `Class: "computed"` the same way. `Result` (the terminal payload) carries no `Class` field
at all. This is the `docs/03` §5 "verify the artefact, not the name that points at it" standard met by
construction rather than by a comment asserting it.

### 5. Decision-protocol discipline — HOLDS

`ops/conductor/AWAITING-OPERATOR.md`'s `surface/code` section carries `D-C1` (challenger model
admission), `D-C2` (RL reward-model/judge lineage question), `D-C3` (incumbent teacher provenance),
`D-C4` (merge-to-main) — all filed at the tree's creation (`43bc4ca4a`), all reserved-set items (model
lineage, MBOM, merge), none ruled on by any BUILDER or REVIEWER commit in the audited range. The model
slot stayed pinned to `gpt-oss:20b` throughout; no commit in this range pulls, swaps, or argues for a
different served model. No `delegated` label was found misapplied to an operator-reserved act.

## Findings filed

- **`24CODE-P2`** (MED, ledger hygiene) — `OPEN-FINDINGS.md:396`'s `24CODE-P1` row never received the
  `CLOSED`/acceptance append its own fix and mutant-certified acceptance (`REVIEW-CODE-r5.md`) earned,
  leaving the ledger reading as an unresolved HIGH invariant breach on a unit that is, in substance,
  fixed and accepted. Appended to `OPEN-FINDINGS.md` below this file's commit, status `OPEN` — not
  closed by this pass (auditor charter: find, never fix, never close its own finding).

## What a clean pass says, named plainly

No invariant drift, no gate laundering, no mislabeled `delegated` act, and no silently-worked-around
`AWAITING-OPERATOR` item were found in this tree's first 16 commits. The one gap found is a paperwork
staleness in the shared ledger, not a defect in the gated product. Two consecutive clean passes would
be the point to ask whether this checklist is still earning its keep; this is the first, so that
question does not yet apply.
