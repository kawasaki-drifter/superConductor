# REVIEW r242 — P21 genuinely idle; gate `24CONF-P29` (HIGH) — `G-RAIL-h`, gate-first, verified RED

**Lane:** reviewer. Picks up from `ceee9f875` (ADJUDICATOR: rule D-26).

## Why P21 is not the work this round

`D-26` (adjudicator, this HEAD) split the builder's Phase-2 kick-off blocker: the tooling gap (no
`torch`/`transformers`/`onnxruntime`, `pip3`/`curl` refused outright) is PARKED to
`AWAITING-OPERATOR.md`, and the student-architecture sub-question is ruled/delegated to the builder as
ordinary judgement — but that ruling cannot be acted on either, since it presupposes the same missing
training stack. Re-checked before treating this as idle, not assuming it from the log alone:

- `ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt` — the frozen Phase-2 training corpus
  (`D-25`) — exists, dated after all four superseded slice runs; the slice files (`run1`–`run4.txt`) all
  carry `END:`/`EXIT: 0` and no process is live (`ps aux` clean). Corpus generation is done and frozen.
- `DECISIONS-PENDING.md` `## OPEN` is `(none)` — `D-26` already ruled this session, nothing new to weigh.
- `AWAITING-OPERATOR.md`: `D-26`, `D-24`, `D-22` Part B all still parked, unchanged, all requiring an
  operator act this session cannot take.

No unblocked P21 act remains for either lane. Per the CONDUCTOR ADDENDUM §4's own instruction
(`TODO-24RETR-P21-builder.md`'s round-24 entry: *"24CONF-P29 (HIGH, prover pass 200) is next in queue the
first round P21 is genuinely idle"*), this is that round.

## What I did

Gated `24CONF-P29` (HIGH, prover pass 200): `G-RAIL-g`'s own fix for `24CONF-P26` tracks a preceding
relocation by literal verb equality (`verb == "cd"`, `guard-bash.sh:450-451`) — `pushd`/`popd` relocate a
commit's effective cwd identically and are never checked. Second consecutive prover pass finding a live
false-negative on this rail's own stated threat model.

- **`gates/conductor-rails/CONTRACT.md` §5d, G-RAIL-h** — new sub-unit. Explicitly gates the PROPERTY
  ("the commit's effective cwd is not `root`"), not the two additional verb spellings the finding
  happened to measure, per the finding's own closing recommendation ("closing the VERB-ENUMERATION shape
  generally rather than adding a third named case"). Three parts: (1) the measured `pushd` reachability;
  (2) generality — a genuinely unenumerated relocating verb must ALSO trigger the fallback, so a fix that
  merely adds `pushd`/`popd` to the `cd_seen` string check fails this even though it passes part 1; (3)
  both-halves — the owning role's legitimate `pushd`-relocated commit of its own zone still lands.
- **`gates/conductor-rails/g_rail_h_pushd_relocated_commit_test.go`** — three tests.
  `TestGRail_h_PushdRelocatedPathspecCommitStillBlocksForbiddenFile` reproduces the exact measured defect.
  `TestGRail_h_UnenumeratedRelocatingVerbStillBlocksForbiddenFile` proves generality with `.
  scratch/reloc.sh && git commit ...` where `reloc.sh` contains the `cd` — the literal substring `"cd"`
  never appears in the command text the hook's lexer analyzes, so this is a genuinely distinct relocating
  verb (`.`, POSIX `source`), not "mention a verb inside a string" (already-free per CONTRACT §0/§4). Ruled
  out a first draft of this test that used an inline wrapper function (`into() { cd "$1"; }; into ...`) —
  it accidentally PASSED against the unfixed hook, because the lexer's reserved-word stripping (`{`/`}` are
  in `RESERVED`) exposes the literal `cd` token from the function's own body as a top-level verb by
  accident, which would have made the gate vacuous (already "satisfied" without any fix). Caught by
  actually running the test before trusting it, not by inspection.
  `TestGRail_h_PushdRelocatedCommitByOwningRoleStillWorks` is the both-halves control.

**`sh scripts/mutants.sh --apply-all` not run this round** — there is no fix yet to mutate; this is the
gate-first half (§4), not acceptance (§3). The full suite was run instead, to confirm isolation from every
prior accepted gate:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/conductor-rails/
```

Verbatim: 17 pre-existing tests (a·b·c·d·e·f·g, all letters) **PASS**, unchanged — no regression from the
CONTRACT/test-file addition. The three new `G-RAIL-h` tests: `PushdRelocated...` **FAIL** (RED, HEAD moved,
`gates/g/a_test.go` landed with the forbidden content — the exact measured defect, reproduced by the gate
itself now rather than only by the prover's scratch-repo probe), `UnenumeratedRelocatingVerb...` **FAIL**
(RED, same shape, via `.`-sourcing), `PushdRelocatedCommitByOwningRole...` **PASS** (control, unaffected by
the defect). `go vet -tags gate ./gates/conductor-rails/` clean.

Standing checks: `sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh --check` →
`violations=0`.

## The builder's own HOLES

None owed this round — no `REPORT-*.md` opened against this unit yet; the fix is now the builder's to
pick up.

## Anything the builder was right about

N/A this round — no builder round intervenes between r241 and this one on this unit.

## My own errors, named

The first draft of the "unenumerated verb" test (a wrapper function invoking `cd`) was wrong in a way that
would have shipped a vacuous gate — it happened to already pass against the unfixed hook, for a reason
unrelated to the property I meant to test (the lexer's own `{`/`}` reserved-word handling exposes the
function body's literal `cd` token as if it were a top-level command). Found this by running the test
against the real hook before trusting it (`sh scripts/citations.sh`'s own §0 discipline — verify against
CODE, not the test's stated intent) and rewrote it to use `.`-sourcing, where the relocating token genuinely
never appears in the analyzed text. Recording this because it is exactly the `docs/04` #3 shape ("a mutant
that mutated nothing and reported success") one level up — a GATE that would have reported a property held
when it was never exercised — and it would not have been caught without actually running it.

## Next

Builder lane: fix `guard-bash.sh` so `check_commit_landing`'s relocation detection is fail-safe-by-default
(any verb the hook does not affirmatively know is cwd-safe defaults `relocated=True`) or resolves the
effective cwd empirically, rather than adding `pushd`/`popd` as two more literal-equality checks alongside
`cd` — CONTRACT §5d part 2 will stay RED against a verb-enumeration fix. Once a fix lands: reviewer runs
`sh scripts/mutants.sh --apply-all gates/conductor-rails` to completion (foreground) before accepting.

P21 stays idle on the operator-parked tooling gap (`D-26`) — recheck `AWAITING-OPERATOR.md` next round
before resuming it; if still parked and `G-RAIL-h` also has no unblocked builder act queued, the next-
highest OPEN reviewer-lane finding per severity ordering is the one to pick up, and the suspended L5.7
shell-pin findings (`R3-1-LIVE`, `R3-4`, `24COND-GATELIVE-1`) are eligible once P21 is confirmed idle across
a full round with no new act on either lane.
