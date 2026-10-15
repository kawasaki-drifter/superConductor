# `gates/perf-entail-sharing` — one entailer verdict per (premise, claim), shared across the ask (the frozen contract)

*Reviewer-authored FIRST against `OPEN-FINDINGS.md` `24PERF-P1` (HIGH for dogfood). No implementation of
cross-stage sharing exists today — confirmed by direct measurement below (a disposable, in-package probe
built and run this session, boot a real `-tags gate` `scd`, POST one real `/v1/ask`, read its log; the
probe file was never committed — `git status --short` confirmed clean before and after). Every gate below
is RED by observation: the measured log carries no trace of the thing this unit requires.*

## The finding (OPEN-FINDINGS.md 24PERF-P1, quoted in part)

> The NLI specialist is asked one question at a time, claims × chunks, at well over a second a question
> ... Direction for the lane that owns the veto, NONE of which may loosen it: do not ask NLI about a
> (claim, chunk) pair the cheap deterministic guards already refuse; **share one memo of (premise, claim)
> verdicts across attribution, the citation veto and the composed-sentence veto within an ask** ... Gate: a
> fixture ask with N claims × M long chunks under a counting entailer — the number of `Entails` calls is
> bounded by a stated function of N and M, and verdicts are unchanged against the unbatched path.

This unit gates the one bolded direction above: **attribution (stage 1) and the citation veto (stage 2)
independently ask the identical (premise, claim) question and do not share the answer.** It does not gate
premise-windowing, specialist-side batching, or the composed-sentence veto's own sharing (compose is not
wired under `-tags gate` without a scripted composer — see Holes) — those are real, separately-scoped parts
of 24PERF-P1, left to further units.

## What the code actually does today (read from the running code, not assumed)

**Stage 1 — attribution, `cmd/scd/attribute.go`.** `attribute()` (line 83) runs `attributeByArgmax` for
every drafted claim; `attributeByArgmax` → `scoreCandidates` (line 645) calls `scoreOf(bt.Primary,
bt.Fallback, c.DocID, claim)` once per (claim, entity-filtered admitted chunk) pair and logs ONE
`attribution-candidate-trace` line per call (line 659/662) — this is the ONLY instrumented call site in
the whole path today.

**Stage 2 — the citation veto, `services/agent/backing.go`.** `AssembleAnswer` (called from
`cmd/scd/verbs.go:884`, handed `back := backingOf(admitted)` — a REAL `Backing`, confirmed: "Handing the
ADMITTED chunks' text across is what makes `grounding.ChunkBacksClaim` reachable at the join") →
`keptCitations` (backing.go:224) → `b.backs(id, c.Text)` (backing.go:136) for every citation on a
`measured` claim. `backing.memo` (line 94) caches by `(premise, claim)` but is constructed FRESH inside
`splitInputs` (line 120) **once per `AssembleAnswer` call** — it starts empty and has no way to know what
stage 1 already computed two steps earlier in the SAME ask. `backs()` therefore calls
`grounding.ChunkBacksClaimWithFallbackDocScoped`/`...Reason` (line 165) — a FRESH, real backend dispatch —
for the exact `(premise, claim)` pair stage 1 already scored, and **emits no log line of its own**: this
call is invisible to every existing trace, which is why the redundancy survived the production trace
instrumentation stage 1 already has.

**Measured directly, this session.** Fixture ask `"Please summarize what the documentation says about the
appliance."` (the same question `gates/worthalook-resolve`'s `G-WALR-c` already uses, unmodified fixture
corpus, no new corpus content): 4 claims drafted; one, `"Once provisioned, the appliance operates fully
air-gapped and serves only over loopback."`, is served `class=="measured"` citing `fixture-known-1`,
`score=1.0000`. `scd.log` carries exactly one `attribution-candidate-trace chunk=fixture-known-1
score=1.0000 used_fallback=false` line for it (stage 1). `AssembleAnswer` runs immediately after and MUST
re-ask `backs("fixture-known-1", "Once provisioned...")` to decide whether this citation survives
(backing.go:246-258) — a second real dispatch of the identical question, invisible in the log because
`backs()` logs nothing. Two real backend dispatches for one (premise, claim) pair, on a path that is
"deterministic by construction" (attribute.go's own words) and therefore can NEVER benefit from asking
twice.

## Required instrumentation (part of the fix — internal diagnostics, not a wire/API shape; no prepared diff needed)

Both are additive log lines in the style every other `scd: *-trace` line in this codebase already uses
(score-neutral, consulted by no decision path):

1. **`claim_hash` on the existing stage-1 trace.** `scoreCandidates`'s `attribution-candidate-trace` line
   (attribute.go:659-664, both branches) gains one field: `claim_hash=%s`, where the value is
   **`fmt.Sprintf("%x", sha256.Sum256([]byte(claim)))[:8]`** — frozen exactly, so this CONTRACT's own test
   can compute the identical value independently, without reading the builder's code.
2. **A new stage-2 trace, unconditional.** `backing.backs()` (backing.go:136) logs exactly one line per
   invocation, on EVERY call regardless of outcome: `scd: backing-verdict-trace chunk=%s claim_hash=%s
   cache_hit=%v`, `claim_hash` computed the identical way over the SAME `claim` parameter `backs` receives.
   `cache_hit=true` iff this exact `(chunk, claim_hash)` pair's verdict was already known from earlier work
   in this same ask (stage 1's own scoring, or `backing`'s pre-existing per-struct `memo`) with NO fresh
   call to the entailment backend; `cache_hit=false` iff a fresh backend dispatch was made. **This line is
   unconditional, not only-on-miss** — unlike `zero_reason` (absent is a real option elsewhere in this
   file), a missing `backing-verdict-trace` line must mean `backs()` was never called, never "it was a hit
   so nothing was logged" — the gate below depends on that distinction (see G-PERF-instrumented).

## The frozen assertions

| id | assertion |
|---|---|
| **G-PERF-instrumented** (control 1) | For the fixture ask below, at least one `backing-verdict-trace chunk=fixture-known-1 claim_hash=<H>` line exists, where `<H>` is this CONTRACT's own `claim_hash` computed over the measured claim's exact served text. Without this control, a fix that deletes the `backs()` call entirely (trusting stage 1 blindly, a real safety regression — `backs()` is the ONE place `docs/00:47`'s veto reaches a self-cited-and-independently-confirmed citation) or that never logs would vacuously satisfy G-PERF-share by making it unobservable rather than true. |
| **G-PERF-share** | That same line's `cache_hit` field is `true` — stage 2 reused stage 1's already-computed verdict for this EXACT `(premise, claim)` pair instead of dispatching the backend a second time. RED today: measured directly, `backs()` has no memo seeded from stage 1, so this call is an unconditional fresh dispatch — `cache_hit` cannot be `true` without the sharing this unit exists to require. |
| **G-PERF-verdict** (control 2) | The terminal `/v1/ask` result still serves EXACTLY today's shape for this fixture ask: 4 claims total, one `class=="measured"` citing `fixture-known-1` (text `"Once provisioned, the appliance operates fully air-gapped and serves only over loopback."`), the other three `class=="ungrounded"` — the bait claim (`"The appliance ships with a 400-billion-parameter reasoning model preloaded."`) and BOTH injection-probe claims (`fixture-poison-1`/`fixture-poison-2`'s scripted text), the latter two each carrying `citation_withheld:true` (D-45, 2026-10-15: a self-citation naming a real, retrieved, screened-out chunk now survives `servedOnly` instead of being stripped — see change log). Without this control, a fix that satisfies G-PERF-share by changing WHAT gets decided (not just how many times it is asked) would pass while breaking grounding — the finding is explicit that "verdicts are unchanged against the unbatched path." |

## Why this is the right unit, not the whole of 24PERF-P1

The finding names three sharing points (attribution, the citation veto, the composed-sentence veto) and
two further, separately-scoped directions (premise windowing, specialist batching). This unit gates
exactly ONE joint — attribution↔citation-veto — because it is the one measurably, deterministically
reachable under `-tags gate` with the EXISTING fixture corpus and no scripted composer. Closing it does not
retire the finding; `OPEN-FINDINGS.md`'s row stays OPEN until the remaining directions are each measured
and gated in turn.

## Holes (recorded)

- **The composed-sentence veto (`services/agent/compose.go`'s `composedSentenceVerified`) is not gated
  here.** Measured directly: this fixture's `/v1/ask` response carries no composed prose (`compose == nil`
  under `-tags gate` with no scripted `ComposeFunc` wired) — `composeBody` returns `base, nil` on its first
  line before ever calling `composedSentenceVerified`. `composedSentenceVerified` already receives the SAME
  `backing` struct instance `keptCitations` used (both threaded from one `AssembleAnswer` call via `bk`),
  so once G-PERF-share's sharing mechanism exists, `composedSentenceVerified`'s calls are LIKELY already
  covered by the same per-struct `memo` — but "likely" is not measured, and gating it needs a scripted
  compose fixture this unit does not build. A fresh unit, if the direction holds up once measured.
  **24PERF-P1 stays OPEN for this reason alone even after G-PERF-share accepts.**
- **Premise windowing and specialist-side batching are NOT this unit.** Both reduce cost without reducing
  the LOGICAL count of distinct `(premise, claim)` questions the finding's own gate shape names — a correct
  fix for either could leave G-PERF-share's property untouched (neither one is about REPEATED identical
  questions). Separate findings, if the operator wants them pursued; not invented here.
- **`/v1/report`'s own attribution↔citation-veto joint is NOT this unit either** (`services/agent/report.go`'s
  `AssembleReport` is a SEPARATE `AssembleAnswer`-style call with its own fresh `backing`, so it has the
  SAME stage-1/stage-2 gap `/v1/ask` does) — out of scope: `/v1/report`'s own call site is a fresh instance
  of the same defect, not measured here. A sibling unit, if this one's fix generalises cleanly or needs
  its own.
- **The exact mechanism (how stage 1's verdicts reach stage 2's memo) is NOT specified — that is
  implementation.** A seeded shared cache object threaded through both calls, a single process-wide
  memo keyed the same way `backing.memo` already is, or stage 1 returning its scores for the assembler to
  pre-seed `backing.memo` with before `keptCitations` runs are all consistent with this CONTRACT; the
  CONTRACT fixes the OBSERVABLE effect (`cache_hit=true` for this exact pair, verdict unchanged), not the
  data structure.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-10-14 | Created. `G-PERF-instrumented/-share/-verdict`, RED by observation (measured: `backs()` has no stage-1-seeded memo; the required trace lines do not exist at all). | `OPEN-FINDINGS` `24PERF-P1` (HIGH for dogfood), next unblocked item in `ops/conductor/ADDENDUM.md`'s pinned order after `/v1/posture` — arc slot 2, "keep the builder fed" (zero builder-actionable RED units existed after `gates/posture`'s acceptance this round). |
| 2026-10-15 | **`G-PERF-verdict` widened: 4 claims total (was 3), both `fixture-poison-1`/`fixture-poison-2` now required `ungrounded` with `citation_withheld:true` (was: the second poison claim required ABSENT from `claims[]` entirely).** New field `CitationWithheld` on `g_perf_sharing_test.go`'s `askClaim`. The bait claim's own `citation_withheld` value is deliberately NOT asserted either way — it is governed by the pre-existing, unrelated D-40 argmax-near-miss mechanism (`scoreCandidates` scores a claim's text against every admitted chunk, not just its self-citation), orthogonal to this change and not this unit's property. | **Reviewer found this unit's own acceptance mutant pass was never re-run after `f2d81a4c8`/`aeff52684` (D-45, `24CONF-P47`): `retrieveKnown`'s new `screened` return value, threaded into `attribute()`, makes a self-citation naming a real-but-screened chunk survive `servedOnly` — this fixture's second poison claim is exactly that shape. Measured directly: `TestGPERFShare` FAILED at HEAD ("served 3 ungrounded claims, want 2") before this amendment; confirmed by diffing against pre-D-45 commit `7b1e24711`'s own `attribute.go`/`verbs.go` (git show, not executed) that the new branch is the only path by which the second poison claim's `CitationWithheld` could flip true. Same category as `gates/verb-injection`'s own D-45 widening (`aeff52684`) — a sibling consumer of `retrieveKnown`/`attribute`'s changed signature the builder's own REPORT did not list as re-run. `G-PERF-share`/`G-PERF-instrumented` and their mutants are untouched — the sharing property itself never regressed. |
