# TODO-L3.9 — builder plan (jail half: C1, C2, C3, C7)

Gap: `services/codeagent` does not exist. `gates/L3.9/CONTRACT.md` is frozen (reviewer, `REVIEW-CODE-r1.md`).

## Plan, in order

1. **Workspace (C1)** — `NewWorkspace`, `Root`, `Resolve`. Confinement by file IDENTITY
   (`os.SameFile`-walk), never by string prefix — the case-folding/symlink-alias defect CONTRACT.md
   names. A shared `confine(rootReal, ref)` helper does the identity-walk; reused by Mirror (C2) and
   RunCheck (C7) so there is exactly one confinement algorithm in the package.
2. **Mirror (C2)** — `NewMirror`, `Root`, `WriteFile`, `Remove`, `DigestTree`, `Close`. Cap check
   BEFORE any copy (never a partial mirror). `Close` empties the base's contents but does not remove
   `base` itself (G-L39-C2d expects `os.ReadDir(base)` to succeed with 0 entries after Close) —
   idempotent.
3. **C7 (CheckRunner)** — `CheckID` consts + an explicit `checkAllowList` map checked BEFORE building
   any wrapper (the second line, independent of the switch that builds wrapper source) +
   `NewCheckRunner` (thin call to `sandbox.NewRunner`) + `RunCheck` (corpusDir==scratchDir==
   mirror.Root(), per-CheckID FIXED wrapper source with the resolved script path passed as a quoted
   string-literal argument, never concatenated into executable text).
4. **C3** — no new code: satisfied by construction (every exported signature uses only
   stdlib/this-package/`sandbox` types, no bare `interface{}`) + C7's livegate canary witness.

## Verification

- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...` — C1, C2, C3a/b deterministic.
- `CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/L3.9/...` — adds C7 + C3's
  jail-enforcement witness (needs real sandbox-exec + python3 on this box).

## HOLES

Carried from `gates/L3.9/CONTRACT.md` §Holes — not mine to resolve this round:
- C3's tool-dependent bait (needs C4, a later round).
- C2's boot-sweep/zeroize reach (cmd/scd wiring, a later round).
- C4–C6, C8–C13 signatures (not frozen yet).
