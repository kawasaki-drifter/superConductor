STAGED RULING — this session's `CONDUCTOR_ROLE` environment variable is not set to `adjudicator` (this
session was not spawned by `conduct.sh`; `ops/CONDUCTOR-RUNBOOK.md`'s "Interactive use without the driver"
section names exactly this gap and its remedy — delegate the role-scoped write to a real
`conduct.sh`-spawned process or the operator, never an in-session Agent-tool subagent however it is typed).
`guard-paths.sh` correctly refused this session's direct `Edit` of `ops/conductor/decisions-log.md` under
its own D-19 rule. Per the `D-20` landing-note precedent (see `DECISIONS-LOG.md`'s own "Landing note" at
its top), the ruling text below is staged here verbatim for a correctly-labelled adjudicator session to
land by appending it to `ops/conductor/DECISIONS-LOG.md` directly below the file's header, then deleting
this staging file. This is not itself a ruling and binds nothing until landed.

---

### D-C5 — which fix shape closes `24CODE-P36` (zeroize vs. a concurrent `openWorkspace` registering into `codeRoot()` mid-shred)? — RULED 2026-10-14 (delegated)

**Verdict: RULE — option 1, the proposer's own recommendation, independently re-weighed rather than
defaulted to.** `handleOperatorZeroize`'s shred step (`cmd/scd/main.go`'s `shredEffect`) holds
`codeEngine.actMu` for its FULL span — through `endSessionForZeroize`, `cryptoshred.Shred`'s
`ShredOwnedRoot`/`Destroy` walk, AND `Gone`'s confirmation walk — not only through
`endSessionForZeroize()`'s own return. No `/v1/code/workspace` call can register a new session into
`codeRoot()` until the shred has actually finished, closing the confusing-survivor-response shape at the
lock rather than downstream of it.

**Reserved-set check, done first.** Not distribution/notarization, not the frozen v1.0 completion set,
not a `docs/00` §3 invariant relaxation (the invariant itself — pre-existing content destroyed — is
independently confirmed intact, `oldContentSurvived=0/1800`; this fix is about response trust, not the
invariant), not a constitution-doc amendment, not a physical/live operator act, not MBOM, not an
instructions change. This is an ordinary build-phase judgement squarely inside the delegation.

**Why option 1 over option 2.** This tree's own prior rulings on this exact lock/identity family — D-C2
(`24CODE-P27`/`P28`: ending a session waits for a jailed subprocess rather than refusing or documenting
the gap), D-C3 (`24CODE-P35`: close/workspace join the D-3 identity discipline rather than leaving the
ambiguous cell unobserved), D-C4 (corrected D-C3's own site count rather than narrowing the rule) — have
each resolved an ambiguous concurrent-actor window by tightening lock/identity discipline, never by
documenting the window as accepted and building a classifier to tell its arms apart after the fact.
Option 2 would be the first exception to that pattern with no new grounds that the pattern itself is
wrong for this case, and it is strictly harder to get right: a survivor-vs-false-alarm classifier is new
code with its own failure modes, defended against a cost (one serialized disk walk on a rare, deliberate,
destructive operator act) that `services/knowledge/staging_shred.go`'s own comments already treat as
acceptable latency elsewhere in this exact call path.

**Consideration against this ruling, stated and weighed, per `PROMPT-DECIDE.md` §2.** `24CODE-P27`/D-C2
were careful to scope `actMu`'s span narrowly elsewhere in this same file, and holding it across a full
filesystem walk (`ShredOwnedRoot`'s `Destroy` plus `Gone`) is exactly the kind of broadened lock span that
discipline warned against — if that walk's cost turns out to be unbounded or large-corpus-dependent under
real load (unmeasured this pass, and unmeasured by me), serializing every concurrent `/v1/code/workspace`
caller behind it could itself become a fresh finding. Weighed: zeroize is a destructive, deliberate,
rare operator act, not a hot path a normal session loop calls — the existing code's own comments
(`main.go`'s zeroize-wiring block) already accept that its callers wait on sequential teardown steps
(`endSessionForZeroize` itself already blocks on a bounded jail-wait before this fix lands), so one more
bounded wait on the same rare path is consistent with, not a departure from, what the surrounding code
already does. The reviewer lane should still measure `Destroy`/`Gone`'s wall time against a realistic
corpus size as part of landing this fix, and should file a fresh finding rather than silently widening
scope further if that measurement comes back large.

**Binds:** reviewer lane gates the widened `actMu` span (a concurrent `openWorkspace` call issued after
`endSessionForZeroize()` returns but before `Shred` completes must block until the shred's `Destroy`+
`Gone` sequence has fully resolved, then proceed or fail on its own merits against the post-shred state —
never register into a `codeRoot()` mid-walk); builder lands it in `cmd/scd/main.go`'s `shredEffect`/
`cmd/scd/code.go`'s `openWorkspace` lock acquisition, in that order. `24CODE-P37` (filed in
`OPEN-FINDINGS.md`, this ruling) records the binding; `24CODE-P36` stays OPEN until the gate and the fix
both land and are independently re-verified.

**Delegated; reopens at operator word.**
