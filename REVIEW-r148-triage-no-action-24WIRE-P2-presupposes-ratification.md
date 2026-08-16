# REVIEW r148 — triage only: `24ENTAIL-P1`/`P2`/`24GROUND-P23` already DONE (stale `OPEN-FINDINGS.md`
# `Status` text, not live work); `24WIRE-P2` NOT gated this pass — it presupposes an unratified process
# question and an unresolved architecture fork, both already escalated once and still unanswered

Starting state: `ce30ba15e` (prover: out-of-loop pass, round 175) — immediately prior commit `f0044a6b4`
(`24INTENT-Q7` closed). Per §2 of the reviewer prompt: `git log -8`, `docs/README.md`, the newest
`REPORT-*.md` (`REPORT-24ENTAIL-P2.md`, `19:43`), `OPEN-FINDINGS.md`.

## Phase triage

No `REPORT-*.md` newer than `REPORT-24ENTAIL-P2.md` exists, and HEAD (`20:17`, prover round 175) postdates
it — the builder is not mid-unit. `gates/entail-respawn-reverify` and `gates/grounding-veto-denial-wrapper`
are both green with populated `mutants/` (confirmed by listing, not assumed). Per the standing rule, a
`REVIEWER`-lane `OPEN` row in `OPEN-FINDINGS.md` is frontier work; I read the file end to end (not grepped
piecemeal) to find the live ones.

## `24ENTAIL-P1`, `24ENTAIL-P2`, `24GROUND-P23` — already DONE; `OPEN-FINDINGS.md` text is stale, not live

All three still read `OPEN · REVIEWER lane` in `OPEN-FINDINGS.md`, but the gate state is authoritative over
the row's prose (`Status` is Dave's field to write, and updating it lags the actual work by design — the
same pattern already visible on `24SEAL-P1`'s row, which reads "Dave adjudicates Status" and also carries a
"CLOSED" verdict written directly into the row body once the work landed):

- **`24ENTAIL-P1` (`gates/entail-respawn-reverify`, `G-ERR`)**: gated `r144` (`fcc619cc5`), **ACCEPTED `r145`**
  (`37f54f550`) — three arms, five certifying mutants, all RED. Done.
- **`24ENTAIL-P2` (`gates/grounding-veto-denial-wrapper`, `G-DNW`)**: gated `r146` (`5af20af01`), **ACCEPTED
  `r147`** (`99fece950`) — two mutants, both RED. Done, this session's own prior round.
- **`24GROUND-P23` (`gates/grounding-segmentation`, `G-SEG`)**: gated `r140`, **ACCEPTED `r141`** — five
  mutants, all matched or corrected-and-recorded. Done. (`24GROUND-P24`–`P26`'s rows already carry the
  correct `SUPERSEDED 2026-08-16` text for the retired lexical axis per `24INTENT-Q8`; `P23` is the
  segmentation fix, a different axis, and is genuinely finished, not superseded.)

**Correcting `REVIEW-r147`'s own "Next" section**, since accuracy of that pointer is the exact channel this
role runs on: it says `24ENTAIL-P1` *"is still `OPEN · REVIEWER lane`... and not yet gated; that's the next
unit to pick up."* That's wrong — `37f54f550` (`r145`'s accept commit) predates `r147` in the log. `r147`'s
author had the accept already in the tree and mischaracterized it. Named here so a future round doesn't
inherit the same stale pointer a second time.

## `24WIRE-P2` (HIGH, prover pass 175) — triaged, NOT gated this pass

**The row itself** (`OPEN-FINDINGS.md`, audit-appended today): the entitlement self-check `G-SEENT`/
`ChooseSECustody` `G-SEDEF` — landed *this same day* as `se-custody-as-default` — cannot fire in the shipped-
bundle-mis-provisioned case they were built to diagnose, because macOS AMFI kills the process at `exec`,
before any Go code (including the self-check) runs. MEASURED, real hardware, real codesign identity,
reproduced twice. Property to gate: an operator-visible diagnostic in place of a silent kill, reached through
the real OS enforcement path, "at whatever layer (supervisor, not in-process) can actually observe it."

**Why I did not author `CONTRACT.md`/a gate against it this round — two independent, both load-bearing,
reasons:**

1. **It sits directly on `se-custody-default`, which `REVIEW-r143` already found UNACCEPTED.** `r143`
   measured that `se-custody-default`'s three gates (`G-SEENT`/`G-SEDEF`/`G-SEPROF` — the exact mechanism
   `24WIRE-P2` is about) were authored and accepted **without a prior reviewer-first `CONTRACT.md`**, a
   documented process violation, and left it explicitly parked: *"this needs Dave's word... whether
   `se-custody-default` is retroactively ratified as loop scope."* `r144` then independently confirmed there
   is no reviewer action available on the sibling `24SEDEF-P1` row that doesn't presuppose that same
   ratification, and parked it too, rather than re-deriving gates on unratified ground. Authoring a fresh
   `CONTRACT.md` for `24WIRE-P2` against the same unit this pass would make the identical move `r143`/`r144`
   both declined — extending a mechanism whose own gate-authorship is still an open governance question,
   compounding rather than resolving it.

2. **The finding names two genuinely different fix architectures and does not choose between them, and
   neither can be gated without foreclosing the other.** (a) an out-of-process supervisor (`superd`)
   observing the child's exit signal every tick — a continuous runtime mechanism; (b) shipping a second,
   distinguishable bundle variant to probe provisioning validity — a one-time, pre-boot check with no
   runtime-supervisor involvement at all. I read `cmd/superd/main.go`'s `observe`/`spawn`/`c.Wait()` (`:408-
   518`) to check whether option (a) already has a substitution point: it does not — `_ = c.Wait()` discards
   the exit signal entirely today, by design (the comment at `:462-464` is about exactly-once reaping, not
   diagnosis). Gating "superd surfaces a distinct signal-kill diagnostic" would silently pick option (a) and
   rule out (b) as non-conforming, even though the row's own text says "either way." This is the same fork
   the meaning-aware-veto redirect hit (`24INTENT-Q8`'s resolution: *"open-ended design work... will be
   DESIGNED INTERACTIVELY (operator + Claude) and only then queued as scoped build units"*) — a reviewer
   picking one architecture unilaterally here would be the identical mistake `docs/03`'s "name no mechanism"
   discipline exists to prevent, just at a coarser grain than a single function.

3. **`24WIRE-P1`'s own row already calls this residual "too architecturally consequential for the loop to
   land unilaterally"** for the adjacent bundle-packaging step `24WIRE-P2` converges on — the same judgment
   applies here a fortiori, since `24WIRE-P2`'s fix isn't packaging plumbing but a genuine supervisor-
   architecture or provisioning-strategy decision.

**Not a stall — named per §2D's own instruction not to invent work when there is none available.** This
mirrors `r144`'s handling of `24SEDEF-P1` exactly: measured, understood, and left parked with the specific
reviewer-actionable question stated, rather than either working around the ratification gap or pretending a
gate authored on top of it would mean what an ordinary frozen `CONTRACT.md` means.

**Recommend, for whoever next has Dave's ear:** (1) the standing `se-custody-default` ratification question
from `r143`/`r144` is now blocking a second, HIGH-graded row (`24WIRE-P2`) in addition to `24SEDEF-P1` —
worth resolving on its own rather than by accretion; (2) once ratified, `24WIRE-P2` still needs an explicit
choice of fix layer (runtime supervisor vs. provisioning-time bundle probe) before a reviewer can write a
`CONTRACT.md` that doesn't smuggle in a mechanism.

## The builder's `## HOLES` — none to resolve

No `REPORT-*.md` newer than `REPORT-24ENTAIL-P2.md` exists; that report's five HOLES were already resolved in
`REVIEW-r147` (verified by reading it this round — nothing left over).

## What prior rounds got right

`r143`/`r144`'s park-and-name treatment of the `se-custody-default` ratification gap holds up as the correct
call a second time now that a HIGH finding (`24WIRE-P2`) has landed on the same unstable ground — exactly the
kind of accretion `r143` was worried about when it declined to paper over the missing `CONTRACT.md` by
backfilling one after the fact.

## My own errors, named

None this round beyond the correction of `r147`'s stale pointer above, which is a prior round's error, not
mine — recorded under its own heading rather than folded in here to keep the attribution honest.

## Next

Nothing is currently gateable without either (a) Dave ratifying `se-custody-default` as loop scope (unblocks
`24SEDEF-P1` and clears the ground `24WIRE-P2` sits on), or (b) Dave choosing `24WIRE-P2`'s fix layer. Per
`BUILD-QUEUE.md` the active queue head remains Q0 (`24GROUND-Q1` (b)-redirect, U2→U5); nothing this round
bears on it. Next reviewer round should re-check `OPEN-FINDINGS.md` for fresh prover rows before assuming
phase D, same as this one did.
