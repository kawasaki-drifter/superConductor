# REVIEW — 24MUT-P2 (worthalook: prose mutants → runnable + certified; coverage-fallback closed)

*Reviewer pass, HEAD before work `55aabd3`. 24MUT-P2 = OPEN · REVIEWER lane (prover pass 22). Deterministic
work — no box, no Ollama needed. Commits: `c15eeca` (mutants + coverage fix), `f55a222` (tripwire).*

## The finding, confirmed by execution (not by reading)

24MUT-P2 says `just mutants` reports `gates/worthalook` COVERED while it has ZERO runnable mutants — its two
"mutants" are `.md` PROSE hand-asserting "Certified RED", never mechanically run. Reproduced on the live tree
before touching anything:

```
$ sh scripts/mutants.sh --verify-coverage gates/worthalook   → "all gates ... have a recorded mutant"  exit 0
$ sh scripts/mutants.sh --apply-all      gates/worthalook   → "mutants: no mutants in .../mutants"      exit 2
```

Both measurements match the finding exactly. `verify_coverage`'s notion of a recorded mutant (any file, via
the single-gate `ls -A` fallback at `mutants.sh:93`) and `apply_all`'s (a runnable `*.sh`) had diverged, and
worthalook — a `//go:build gate` DETERMINISTIC gate, the sole `.md`-only mutant dir that is not livegate —
sat in the gap. The prose files' "Certified RED 2026-07-27" was fiction.

## What I did

### (1) Runnable `.sh` mutants, replacing the prose — CERTIFIED RED

Read `cmd/scd/worthalook.go` (legitimate: the unit is accepted and green, the gates are frozen, so the code
teaches the gates nothing). Deleted `wal-accepts-post.md` / `wal-nil-not-empty.md`; wrote mechanical mutants:

| mutant | mutation on `cmd/scd/worthalook.go` | gate that must red |
|---|---|---|
| `wal-accepts-post.sh` | disable the GET-only guard: `if r.Method != http.MethodGet {` → `if false && …` (endpoint now answers POST → the Tier-2 push/interrupt channel docs/01 §2.4 forbids) | `TestGWALd_PullOnly` |
| `wal-nil-not-empty.sh` | `rows := []walRow{}` → `var rows []walRow` (empty record marshals `null`, not `[]`) | `TestGWALb_EmptyRecordIsEmptyList` |

Both use the `if false && …` / non-nil-decl idiom so the binary still **builds, boots and serves** — the gate
must catch the effect at the wire, not a build break. Verbatim result:

```
$ sh scripts/mutants.sh --apply-all gates/worthalook
  wal-accepts-post.sh: RED  (gate TestGWALd_PullOnly caught it, -tags 'gate')
  wal-nil-not-empty.sh: RED  (gate TestGWALb_EmptyRecordIsEmptyList caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.        exit 0
```

**Non-vacuity shown:** on the clean (restored) tree `go test -tags gate -run 'TestGWALa|TestGWALb|TestGWALd'
./gates/worthalook/` → `ok`. Gates GREEN on clean code, RED under the mutation ⇒ the RED is the mutation's
effect, not a build break. Tree restored clean (no diff on `worthalook.go`).

### (2) Coverage fallback: `ls -A` (any file) → a runnable `*.sh`

`mutants.sh:93` single-gate fallback changed from `[ -n "$(ls -A "${mut_dir}")" ]` to
`ls "${mut_dir}"/*.sh >/dev/null 2>&1`, and the falsified comment ("does NOT weaken the invariant") replaced
with an honest one. "Recorded mutant" for coverage now means the same runnable thing `--apply-all`/`--apply-live`
execute. Proven both halves:

- **rejects prose-only** — a synthetic single-gate dir holding only a `.md` reads `MISSING mutants for: g`
  (exit 1). This is the state worthalook was in before commit `c15eeca`.
- **livegate dirs untouched** — `L2.3` / `provision` / `operator-runtime` (the legit `.md`-only dirs) are
  multi-gate; their mutants are id-prefixed (all gate files reduce to id `g`, matching `g-*`), so they pass the
  PRIMARY match at `:83` and never reach the single-gate fallback. Measured: each still `exit 0`. worthalook was
  the **only** dir (of 28 single-gate dirs) whose mutants were not id-prefixed and thus depended on the fallback.
- **tree-wide** — `just mutants` exit 0; worthalook now covered via its runnable `.sh`.

### (3a) worthalook tripwires moved into the EXECUTED deterministic subset

The finding's third companion: `TestGWALd` / `TestGWALb` were listed under `just tripwire`'s
"unreachable-per-round (LIVE hardware / unbuilt)" section while their printed commands were `-tags gate`
(deterministic). A deterministic gate mislabelled LIVE runs **nowhere** every round. Both are `//go:build gate`
(boot scd, no model) — same shape as the STORE/L2.2 tripwires already executed. Moved into the executed subset
(`-run 'TestGWALb…|TestGWALd…' ./gates/worthalook/`, folded into `det`) and into the observed-this-round
summary. `just tripwire` exit 0 with worthalook now executed. This touches only a `-run` selection — no gate
file — so no gate is re-shaped (the 24TRIP-P2 remedy generalised).

## What I did NOT do, and why — fix-property (3b): add a G-WAL-c (and G-WAL-e) test — DEFERRED

The CONTRACT froze five assertions; only **a/b/d** have test functions. **G-WAL-c** (deterministic,
content-derived order) and **G-WAL-e** (top-K bounded) have no gate. The finding asks me to add G-WAL-c. I did
not, deliberately, and record why so an out-of-loop pass or the operator can weigh it:

- **Authoring an effect-gate over an implementation I have now read is the core antipattern** this regime
  exists to prevent (docs/03 §3; the reviewer prompt, repeatedly). A "newest-first, ID tie-break" ordering
  assertion written against `agent.Rank`'s known shape would *learn that shape* — a gate the code taught.
- **The defensible sliver of G-WAL-c — order-STABILITY (same record → identical order across two GETs) — is
  vacuous on the gate box, which has an EMPTY record** (`[]` both calls trivially equal). A non-vacuous version
  needs the record seeded with multiple distinct-recency/-id entries, which needs the record write path and
  more machinery — i.e. more impl-reading and a real risk of shipping a vacuous gate (the exact thing §4/§6
  forbid). Manufacturing a shaped or vacuous gate to close a checklist item is worse than naming the gap.

**So I flag it, I don't paper it:** worthalook has two frozen CONTRACT assertions (c, e) with no executable
gate — a hole that existed at the unit's ORIGINAL acceptance, not one this pass created. This belongs to
whoever can author them blind (or seed a record deliberately and certify a mutant), not to a reviewer who has
just read the handler. Deferring one sub-item on gate-integrity grounds is not declining reviewer work — the
core of 24MUT-P2 (the false-COVERED coverage hole) is fully discharged and mechanically certified above.

## What the prover (pass 22) was right about — plainly

- **worthalook was NOT genuinely covered.** The prose `.md` "certification" was exactly that — prose. The
  prover ran `--apply-all` (exit 2) where the pass-21 finding had only read the prose. Correct, and it caught
  a live gate-integrity hole that `just mutants` had been reporting green over.
- **The reviewer's own 24MUT-P1 fix cemented it.** The single-gate `ls -A` fallback (reviewer commit
  `c6a454e`) is what made worthalook read COVERED off two prose files. A reviewer fix that widened a coverage
  proxy from "id-prefixed file" to "any file incl. prose" — the same class of error (an honest gate, an
  unobserved verdict) the reviewer is repeatedly warned about. Named here, fixed here.

## My own errors, named

- **My first `wal-accepts-post.sh` draft was a broken mutant** — the perl substitution used `s{…}{…}` with
  literal `{` braces inside `\Q…\E`, unbalancing the delimiter (`Substitution pattern not terminated`). The
  mutant runner caught it precisely — `--apply-all` reported `wal-accepts-post.sh: FAILED TO APPLY — the
  mutation did not take. That is a bug in the mutant, not in the code`, and the pass stayed RED (exit 1). The
  in-mutant "verify against CODE" guard did its job: a mutant that mutates nothing is not a pass. Fixed the
  delimiter to `#` and re-certified RED. Recording it because it is the docs/04 #3 mechanism working on the
  reviewer's own mistake, which is the point.

## Files

- `gates/worthalook/mutants/wal-accepts-post.{sh,gate}`, `wal-nil-not-empty.{sh,gate}` — new runnable mutants
  (the two `.md` prose files deleted).
- `scripts/mutants.sh:86-100` — single-gate fallback keys on a runnable `*.sh`; comment corrected.
- `justfile` (tripwire) — worthalook deterministic tripwires executed, not parked as LIVE.

## State

24MUT-P2 fix-properties (1)+(2)+(3a) DISCHARGED and mechanically certified (`--apply-all` RED 2/2, coverage
prose→MISSING proven, `just mutants`/`just tripwire` exit 0). (3b) G-WAL-c/e tests DEFERRED with reason above.
Status is Dave's; I did not edit OPEN-FINDINGS.md.
