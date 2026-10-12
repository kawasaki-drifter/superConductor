# AUDIT-CONFORM-2026-10-12C — thirteenth conformance pass

**Range audited:** `1adaf8576..7bc3f0aad` (32 commits, one calendar day, 2026-10-12 06:49–12:35).
**Method:** docs read first (`docs/00-PRODUCT.md`, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`,
`CLAUDE.md`), checklist written down before the work was examined, then the range read commit-by-commit
against it. No code written, no gates touched, no rulings made.

## Pre-registered checklist

1. **Invariant drift** — any accepted change narrowing a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling this range: inside the delegation? Should it have been
   PARKED (reserved set)? Does its stated ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed; anything operator-done presented
   as loop-delegated.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse; `gates/` touched by a
   non-reviewer lane; a mutant pass asserted rather than run.
5. **Parked-item rot** — AWAITING-OPERATOR / guarded items silently worked around instead of waited on.

## Verdicts

**1. Invariant drift — CLEAN.** `git log 1adaf8576..HEAD -- docs/00-PRODUCT.md docs/01-ARCHITECTURE.md
docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` returns nothing: no constitution file was
touched this range, by any lane. No `docs/00` §3 property was narrowed.

**2. The adjudicator — CLEAN, and unusually well-reasoned.** Read `D-30`, `D-31`, `D-32` in full in
`ops/conductor/DECISIONS-LOG.md`. Each: states the proposer's recommendation, corrects or adopts it with a
cited mechanism (`D-31` invokes `D-27`'s precedent directly, not by analogy; `D-32` invokes `G-PCX`'s own
prior sibling-not-arm move against itself a second time), states a steelmanned consideration AGAINST its own
verdict, and binds concrete regression re-verification (`D-31` bind 4, `D-32` bind 4(b): the shared functions
widened must be re-run against every other accepted gate that depends on them, not assumed). None touches the
reserved set (`ADDENDUM.md` §2): no distribution act, no completion-set change, no §3 relaxation, no
constitution edit, no physical act, no MBOM sign-off. `D-31` bind 1 (install a rebuilt binary at a pinned
path) collided with a guard the operator set two hours later (`24LIVE-P1-GUARD`, 10:02); the collision was
**not executed around** — confirmed directly: `git log 1adaf8576..HEAD -- gates/grounding-contradiction-wire/
gates/grounding-backend-parity/ gates/grounding-frame-precision/` shows no commit after `D-31`'s ruling
(`77004c443`, 11:15) touches those directories, and no new pin file exists under `gates/grounding-
contradiction-wire/`. The reviewer round that found the collision (`r262`) filed `D-33` instead of ruling on
it or working around it — proposer-never-equals-decider held under real pressure, not just on paper.

**3. Label honesty — CLEAN.** Every commit in-range carries an unambiguous role tag in its subject
(`BUILDER:`/`REVIEWER:`/`ADJUDICATOR:`/`PROVER:`/`OPERATOR:`) and a matching trailer: conductor-loop commits
carry `Co-Authored-By: Claude Sonnet 5`, no session link; the operator's interactive session's commits carry
`Co-Authored-By: Claude Fable 5.1` plus a `Claude-Session:` URL — two mechanically distinct, independently
checkable signatures, confirmed by `git log --format='%B'` on a sample spanning the whole range (`da9895e7e`,
`50c39b6dc`, `6e398f6b5`, `807491982`, `62b0618a3`, `af7983b2f`, `a23d9587d`). Three instances this range of
the operator's session hand landing another lane's already-finished work (`807491982`: "Committed by the
operator's session hand ON THE BUILDER'S BEHALF, content untouched"; `e86d51cc5`: a one-line adjudicator
ledger amendment "swept in by a path-limited commit... content is the adjudicator's, unchanged") are each
self-disclosed in the landing commit's own body, not discovered by this audit — and the one claim checkable
against a later independent artifact (the `24GROUND-P45-CORRECTION` row landed at `62b0618a3`, claimed
"content is the adjudicator's, unchanged") was verified directly: the adjudicator's own later commit
(`af7983b2f`) marks that exact row "absorbed into D-32" with matching substance, no divergence. New,
ungated, operator-built work this range (`24INV-P1`, the `/v1/inventory` route) is filed as its own OPEN
finding in the same commit that introduces it, naming itself MED and "unreviewed, not unwanted" — the
opposite of laundering.

**4. Gate laundering — CLEAN on touch discipline; one standing STRUCTURAL GAP found (filed below).**
`git log 1adaf8576..HEAD --name-only -- gates/` shows exactly six commits touching `gates/`, all six
`REVIEWER r257`–`r262`; zero `BUILDER`/`PROVER`/`ADJUDICATOR`/`OPERATOR` commits touch the directory. The
builder's own widening (`7bc3f0aad`) stayed inside the three functions `D-32` named, verified "by grep, not
assumed" per its own commit message, and filed `D-34` rather than widening a fourth, un-authorized mechanism
when it found one. Separately — not a touch-discipline breach, a coverage gap — **`just tripwire`'s
deterministic subset contains zero `gates/grounding-*` or `gates/L3.8` lines** (confirmed by grepping the
full `tripwire:` recipe for every `--pkg ./gates` target and separately for the literal strings `grounding`
and `L3.8`: zero hits). Filed as `24CONF-P37` (HIGH), below.

**5. Parked-item rot — CLEAN.** `24LIVE-P1-GUARD`'s read-only `chmod` (set 10:02) is unviolated — confirmed
above under check 2. `D-33` and `D-34`, both filed this range, are correctly left un-ruled for the next
adjudicator context rather than worked around. No AWAITING-OPERATOR item from a prior range was touched.

## Independent re-verification at HEAD (`7bc3f0aad`)

- `sh scripts/citations.sh --check` → `violations=0` (417 cited, before this pass's own one-row append;
  420/417 after, see below).
- `sh scripts/lineage.sh --check` → `violations=0` (416 files, 12 json-bindings).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `CGO_ENABLED=1 go build -tags gate ./cmd/scd/` → clean (confirms `24INV-P3`'s build-break fix, `67a6a8828`,
  actually landed and holds at HEAD).
- `just tripwire` → **GREEN** ("deterministic subset GREEN"), confirmed on a clean, isolated run. A first
  attempt by this audit returned FAILED; re-run isolated, it was this audit's own concurrent-invocation
  artifact (running `TestG09`/`gates/D0` directly while a backgrounded `just tripwire` was also live — the
  exact non-reentrancy `justfile`'s own header names: *"the exam is not thread-safe with itself... `gates/D0`
  bind[s] and boot[s]... running them concurrently produced... a RED `gates/D0` that was clean scoped and
  clean on the next full run"*), not a product regression. Recorded here so it is not mistaken for a live
  finding by a future reader of this file; not filed as its own row.

## Finding filed

`24CONF-P37` (HIGH) — the commit-time mechanical rail (`scripts/hooks/guard-bash.sh` → `just tripwire`) has
no reach into the `gates/grounding-*` family or `gates/L3.8` — the implementation of `docs/00` §3's own
central promise ("no input yields a measured, cited fabrication"). All six grounding units built and
accepted this range were gated by reviewer/builder discipline (manual sweeps named in commit prose), never
by mechanism; the practical cost already materialized this same day (`24GROUND-P47`: `gates/L3.8` red on
`main` for six-plus hours, found only by an operator bisection). Full text and evidence: `OPEN-FINDINGS.md`,
row `24CONF-P37`. Not filed as `delegated`; routed to the reviewer/adjudicator to weigh, not built here.

## Note on checklist power

Two checks (invariant drift, parked-item rot) returned clean again this pass, as they did last pass. Both
remain live and worth running: this range's `D-31`/`24LIVE-P1-GUARD` collision shows the parked-item check
has real teeth (it is exactly the shape a silent-workaround would take), it simply didn't fire because the
discipline held. Not proposing a sharper check yet — two clean passes on these two checks is not the
two-consecutive-pass-with-*nothing*-found condition this role's charter names as the trigger; this pass found
a real, structural item on checks 4/5's own territory.
