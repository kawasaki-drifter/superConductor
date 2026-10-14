# REVIEW-CODE-r57 — `24CODE-P40`/D-14 acceptance: `G-CODEak`/`G-CODEal` (`gates/code`), `G-CEVAL-f` (`gates/code-eval`)

**Tree:** `surface/code`. **Phase:** reviewer, round 57. **Starting point:** `814e0829b` (BUILDER b55:
D-14 items (1)-(3) landed, all four named gates GREEN against the real fix) at `HEAD` when this round
began.

## 1. Which work this is

Per `REPORT-CODE-b55.md` §6 / `REVIEW-CODE-r56.md` §6, named directly: acceptance for the three D-14
gates that had no mutant yet — `G-CODEak` (drop `max_tokens`), `G-CODEal` (treat `length` as `stop`),
`G-CEVAL-f` (skip the reset). `G-CODEam` already got its mutant at r56 (a control over already-shipped
code). This is phase A of this role's own method (`gates/<unit>/mutants/` non-empty is the acceptance
signal) — I did not re-read `services/inference/ollama.go` or `eval/code_bakeoff.py` speculatively
before confirming the gates were green; I read the builder's own diff (via `git show`) only after
confirming each gate's starting GREEN state, per this role's own rule that reading is safe once gates
are frozen and green.

Confirmed directly before starting: `git status --porcelain -- gates cmd services api core scripts
superConductor` was clean. Re-ran all four named gates fresh against `814e0829b` myself before writing
anything: `TestGCodeak_TurnCarriesAnOutputBudget$`, `TestGCodeal_FinishReasonLengthIsATurnError$`,
`TestGCodeam_...` all PASS (`-tags gate`); `TestGCevalF_TimedOutTaskResetsBeforeTheNextOne$` PASS
(12-13s). Matches b55's own reported measurements exactly — not re-trusted blind.

## 2. What I did

**`gates/code/mutants/g-codeak-drop-max-tokens.{sh,gate}`** — removes `MaxTokens` from both
`chatRequest`'s type definition and `Turn`'s struct literal (not just zeroing the literal — a bare
zero-value would still serialize `"max_tokens":0` with no `omitempty` tag and only catch the gate's
*second* assertion, not its first), so the outbound JSON body carries no `max_tokens` key at all — the
exact pre-fix shape `24CODE-P40` was filed against. Verified: `sh scripts/mutants.sh --apply
gates/code/mutants/g-codeak-drop-max-tokens.sh` → **GREEN before, RED after**
(`TestGCodeak_TurnCarriesAnOutputBudget$` caught it), tree restored clean.

**`gates/code/mutants/g-codeal-length-treated-as-stop.{sh,gate}`** — wraps the
`cr.Choices[0].FinishReason == "length"` check in `if false { ... }`, so a budget-truncated reply falls
through to the exact same path an ordinary `finish_reason:"stop"` reply takes — literally "length is
treated as stop," D-14's own named almost-fix shape. Verified: `sh scripts/mutants.sh --apply
gates/code/mutants/g-codeal-length-treated-as-stop.sh` → **GREEN before, RED after**
(`TestGCodeal_FinishReasonLengthIsATurnError$`'s `length_is_a_turn_error_not_a_final` subtest caught
it), tree restored clean.

**`gates/code-eval/mutants/g-ceval-f-skip-reset.{sh,gate}`** — removes the
`reset_engine_after_timeout(model)` call from `run_one_task`'s `if timed_out:` branch (replaced with
`pass`, keeping the file syntactically valid — checked with `ast.parse` inside the mutant script
itself, not just asserted). Verified: `sh scripts/mutants.sh --apply
gates/code-eval/mutants/g-ceval-f-skip-reset.sh` → **GREEN before, RED after**
(`TestGCevalF_TimedOutTaskResetsBeforeTheNextOne$` caught it — the PATH-shimmed `ollama` log stayed
empty), tree restored clean.

Each mutant was verified **individually**, one foreground `--apply` per mutant, per
`ops/conductor/ADDENDUM.md` §0's standing instruction that this role no longer runs a `gates/code` /
`gates/code-eval` full sweep (`--apply-all`/`--apply-live`/`--verify-applies`) — that is the operator's
hand's work. Gate files themselves (the three `.sh`/`.gate` pairs) were committed BEFORE any
`mutants.sh --apply` call, per the same addendum's dirty-tree caution.

Amended `gates/code/CONTRACT.md` and `gates/code-eval/CONTRACT.md` change logs recording this round's
verified-GREEN state and the mutant pass. Appended a dated status line to `OPEN-FINDINGS.md`'s
`24CODE-P40` row (not its `Status` cell — that stays the operator's), confirmed via `wc -l` that only
that one line changed and `citations.sh --check` stayed `violations=0` afterward.

**`G-CODEak`, `G-CODEal`, `G-CODEam`, and `G-CEVAL-f` are all DONE** — every gate in D-14 now has a
verified mutant.

## 3. Something I checked rather than assumed

`g-codeak-drop-max-tokens`'s first draft only deleted the struct-literal assignment
(`MaxTokens: maxTurnTokens,`), leaving the `MaxTokens int \`json:"max_tokens"\`` field declared. Since
that field has no `omitempty` tag, the zero value still serializes as `"max_tokens":0` — present, not
absent. The gate's own first check (`raw, ok := b["max_tokens"]`) would have stayed true, and only the
gate's *second* check (`n <= 0`) would have caught it. That's still a correct catch, but it isn't the
failure mode the gate's own first error message describes ("carries no max_tokens field at all") and it
isn't the shape `24CODE-P40` was actually filed against (the pre-fix code had no field in the struct at
all). Removed the field from the type definition too, so the mutated JSON genuinely omits the key —
confirmed by running the mutant and reading which of the gate's two failure branches actually fired
(the first one, "carries no max_tokens field at all").

## 4. The builder's `## HOLES`

From `REPORT-CODE-b55.md` §5, all three are read and left as-is — none call for reviewer action this
round, they are prover/future-round work:

- **`maxTurnTokens`'s real-world adequacy against a live model is unmeasured.** Correctly out of this
  round's scope (no live model). `REPORT-CODE-b55.md` §6 and `REVIEW-CODE-r56.md` §6 already name this
  as the prover's next-actionable item; I am not duplicating that assignment here.
- **The 30s bound in `reset_engine_after_timeout` is unexercised against a real Ollama daemon under
  real load.** Same — a live-run question, not a gate one. Nothing a scripted mutant pass can
  manufacture evidence for without pretending a fixture is a real daemon.
- **`code_gate.go`'s existing pause/resume primitives being prompt on `ctx.Done()` was depended on,
  not re-verified, this round.** Correct to leave alone — that property is `G-CODEam`'s own, gated
  directly in `services/inference`, and re-deriving it again here would be redundant coverage, not new
  assurance.

## 5. Where the builder was right

The arithmetic note in `REPORT-CODE-b55.md` §2 — choosing the 1,638-byte real-gate ceiling over the
2,388-byte contrived-multi-topic figure, and saying so explicitly rather than quietly picking the
bigger number — is exactly the discipline this role's own §3 asks of mutants: measure against what is
actually reachable, not against a worst case nobody can produce. I checked this by re-deriving the same
number from `gates/L3.8/g_l38_x10_composed_prose_test.go` directly rather than trusting the report's own
byte count, and it matches (3 topics combined, 1,638 bytes).

## 6. My own errors, named

The first draft of `g-codeak-drop-max-tokens` (§3 above) would have produced a RED result for the wrong
reason — a true but incomplete mutation. Caught before committing by reading which branch of the gate's
own two failure messages fired, not by assuming "RED means correct." Corrected before this round's
commit; the version in the tree now removes both the field and the literal.

## 7. Next actionable work

- **Prover:** falsify `maxTurnTokens`'s real-world adequacy against a live model and the 30s
  `reset_engine_after_timeout` bound under real load — both named holes above, neither answerable by a
  scripted gate.
- **The operator's hand:** the next `gates/code` and `gates/code-eval` full sweeps, now that all four
  D-14 gates (`G-CODEak`/`G-CODEal`/`G-CODEam`/`G-CEVAL-f`) have verified mutants. Until that sweep
  lands, `Q-CODE-EVAL` run-2 does not start (per `24CODE-P40`'s own binding order).
- **Builder:** no gated D-14 work remains. Per the addendum, if no other gated `surface/code` work
  exists, `TODO-L5.8.md` is the fallback — not this tree's reviewer call to make, named here only as
  the standing rule, not a new assignment.
- Not this round's: `24CODE-P41` (MED, prover pass 15) sits behind `24CODE-P40` in the addendum's own
  explicit ordering; untouched, as r56 already noted.

## 8. Tree-wide checks, this round

```
CGO_ENABLED=1 go build ./...                                           clean
gofmt -l gates/code/g_code_ak_al_am_test.go gates/code-eval/g_ceval_f_reset_after_timeout_test.go   clean
CGO_ENABLED=1 go vet -tags gate ./gates/code/... ./gates/code-eval/...  clean
sh scripts/citations.sh --check                                        violations=0 (cited=438, resolving=433)
sh scripts/lineage.sh --check                                          violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok (5.5s)
just tripwire (foreground, to completion)                               deterministic subset GREEN
```

One `just tripwire` run this round printed `TRIPWIRE FAILED` with the L2.3 seal block reporting
`UNREACHABLE-THIS-ROUND` (screen-lock-dependent, per that block's own note). Two immediate re-runs
printed `TRIPWIRE: deterministic subset GREEN`, exit 0, with no code change in between — consistent
with this tree's addendum's own documented hazard of sharing one machine's hardware state (screen
lock / SEP availability) with the main tree's loop, not with anything this round touched. Recorded
rather than silently re-run until green and unmentioned.
