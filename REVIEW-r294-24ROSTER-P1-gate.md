# REVIEW r294 — gate `24ROSTER-P1`: `gates/roster`, the served roster at cold boot

## 0. Orientation

`git log --oneline -3` at start: newest `b8f14cd72` (this same session's r293: `G-GO-adapter-b` LIVE
gated+passed, `G-GO-adapter-d` confirmed, `24GUARD-P2`'s ship-blocking properties done). Arc slot 2
(`ops/conductor/ADDENDUM.md` "Arc slot 2"): this is the second reviewer session of the arc, so the
rule is "keep the builder fed" — count RED units already authored and waiting; if fewer than two,
author the next.

## 1. Phase

**Acceptance debt: none new.** r293 (this session, same round) already cleared the one owed mutant
pass on the table (`guard-adapter`'s LIVE property). **RED-and-waiting units: one** —
`gates/grounding-absence-scope` (`G-ABSSCO-a/-b/-c`), authored `bc66c4712`, still RED per r293's own
orientation note: blocked on `D-40` (the `docs/07` `downgrade_reason` reframe) landing on the
operator's own word — not something the builder can close by writing code today. One RED unit < two,
so per arc-slot-2 phase C: author the next gate.

## 2. Unit chosen, and why

Re-checked the pin rather than trusting r293's own "Next" section at its word:

- `L3.7`, `24WALR-P3`, `R3-5`(a): confirmed DONE (r293 already verified this chain).
- `24GUARD-P2`: `-a/-b/-c/-d` now gated+confirmed (r293, this session); `-e`/`-f`/`-g` are each
  recorded as genuinely not-this-round (open design disjunction / wrong package / implied-by-others)
  — none is a fresh gate to author.
- `24ROSTER-P1`: confirmed still **MED, OPEN, REVIEWER lane**, `OPEN-FINDINGS.md:392`. No
  `gates/roster` directory existed before this round (checked: `ls gates/roster` → not found).
- Did not re-run a full severity sweep of the 450+-row ledger (impractical this round, same
  constraint r293 recorded); relied on the ADDENDUM's own pinned order plus a direct check that
  nothing in that order remains both unblocked and ungated. No HIGH row surfaced in the course of
  this investigation that preempts it.

**Read the DEFECT from the running code, not from the finding row's word alone**, since the finding
is dated 2026-10-11 and code moves: confirmed `cmd/scd/main.go:847` still unconditionally stores an
empty `router.Manifest` at boot, and the ONLY other writer of `s.loadout` is
`provision_refresh_dark.go`'s `handleProvisionRefresh` (reached only by `POST /v1/provision/refresh`).
Separately confirmed `SC_LOADOUT` IS read to build the actual routing engine (`verbs_prod.go:36`,
`compute_prod.go:32`) — so a box can be actively answering every `/v1/ask` through a provisioned
model while `/v1/roster` honestly-looking but factually wrong serves `[]` for that same box. Also
confirmed Q2 (`BUILD-QUEUE.md` "Online store/loadout reopen") is LANDED and does not cover this: Q2's
own text is about a POST-boot atomic swap, never about populating the roster from `SC_LOADOUT` at the
FIRST boot.

## 3. What I wrote

- **`gates/roster/CONTRACT.md`** — frozen against `docs/07-APP-API.md`'s `GET /v1/roster` row ("array
  of `{name, capability, tier, origin, resident, digest, lineage}` from the manifest entries" — "**the**
  signed loadout", not "once a refresh reopens it"). Three assertions:
  - **G-ROST-a**: a box booted directly (no `run.sh`, no refresh call) with a valid `SC_LOADOUT` serves
    a non-empty, field-matching roster on the FIRST request.
  - **G-ROST-b** (control): a box booted with NO `SC_LOADOUT` still serves `[]` honestly — without
    this, a fix that just hardcodes a non-empty roster would pass `-a` vacuously.
  - **G-ROST-c**: a `/v1/provision/refresh` call AFTER a `SC_LOADOUT` boot still atomically swaps the
    served roster — the boot-time fix must compose with Q2's existing reopen path, not shadow it.
  - Recorded as a **Hole, not a gate**: `digest`/`lineage` fields on the served row — that is a
    separate, already-named finding (`H-L57-1`); gating it here would let a fix for `24ROSTER-P1`
    get credited with closing a different finding it did not touch. Also recorded: what happens when
    `SC_LOADOUT` fails `LoadManifest`'s own validation is a construction constraint on the fix (reuse
    the already-validated read, don't re-derive), not a new externally observable property — same
    shape as r293's own `G-GO-adapter-d` reasoning, cited explicitly.
- **`gates/roster/g_roster_boot_test.go`** (`//go:build gate`, deterministic — no live model needed;
  `/v1/roster` only reads the in-memory manifest). Boots the REAL `scd` binary directly, same idiom as
  `gates/worthalook/g_worthalook_test.go`'s `bootScd` (extended with an `env`/extra-args parameter
  rather than re-derived). A synthetic one-entry loadout file is written per test — chosen to be
  unambiguously distinguishable from a zero value, so a fix that serves SOMETHING non-empty without
  actually reading the file still fails the field-match assertion.

## 4. Verified RED at authoring, AND verified the gate has teeth (not just non-compilation)

Unlike `grounding-absence-scope`'s RED-by-non-compilation, this unit's dependencies (`cmd/scd`,
`router`, `inference`) already exist and compile — so RED-by-construction here means RED BY
OBSERVATION, and I checked that is what it actually is, not a test that is broken in some way that
happens to fail:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGROST ./gates/roster/...
  G-ROST-a: FAIL  (served [] — exactly the defect, by direct HTTP observation, not inference)
  G-ROST-b: PASS  (control — the honest empty-cold-state path already works)
  G-ROST-c: SKIP  (explicitly defers to -a's own failure — not a silent vacuous pass)
```

**Then proved the gate is not mutated-nothing, by applying the real fix shape temporarily and
reverting — never leaving it in the tree.** `cmd/scd/main.go` had zero uncommitted changes
beforehand (confirmed via `git status --short` before touching it), so the revert is byte-exact,
confirmed after by the same command producing no output:

```go
s.loadout.Store(&router.Manifest{})
if loadoutPath := os.Getenv("SC_LOADOUT"); loadoutPath != "" {
    if served, rerr := rosterManifestFromLoadout(loadoutPath); rerr == nil {
        s.loadout.Store(&served)
    }
}
```

With that in place: **all three go GREEN** (`-a` PASS, `-b` PASS, `-c` PASS — the refresh-after-boot
compound property actually exercises, not skips). Reverted immediately via `Edit` (not `git checkout`,
per this repo's own rule against that command — the file was clean beforehand so a plain string
revert is exact); `git status --short cmd/scd/main.go` confirms empty after. This is product code I
wrote and removed in the same round, never committed, solely to verify the gate's own teeth — the
same discipline `PROMPT-REVIEW.md` §3 describes for the mutant pass, applied here at authoring time
since this unit's RED is by observation rather than non-compilation and that distinction is worth
being honest about rather than asserting from the test's text alone.

```
CGO_ENABLED=1 go build ./...                                       -> clean (after revert)
sh scripts/citations.sh --check                                    -> violations=0
sh scripts/lineage.sh --check                                      -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
just tripwire                                                       -> deterministic subset GREEN
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGROST ./gates/roster/...
  -> -a FAIL (defect, as designed), -b PASS, -c SKIP (defers to -a) — RED state restored, confirmed
```

No mutant pass owed this round: the unit is RED, not green — `PROMPT-REVIEW.md` §3's mutant pass
applies once the builder has greened it, not at authoring.

## 5. The builder's `## HOLES`

No new `REPORT-*.md` landed between r293 and this gate (same round); nothing to resolve here.

## 6. What the builder/prior rounds were right about

r293's own orientation (same session) correctly identified `24GROUND-P59`'s RED as D-40-blocked
rather than builder-actionable — re-confirmed rather than assumed, and it held.

## 7. My own errors, named

- First draft of `G-ROST-c` did not pass `--loadout-file` to the booted process, so the refresh call
  would have 501'd every time regardless of the fix — a vacuous-by-construction mutant of my own gate,
  caught before committing by actually reading what I'd written against `main.go`'s flag definitions,
  not assumed from the CONTRACT prose. Fixed by extending `bootScd` to accept extra CLI args.
- I did not keep `cmd/scd/main.go`'s temporary fix behind a `git stash` — I verified cleanliness via
  `git status --short` first and reverted with a literal `Edit`, which is sufficient here (the file was
  completely clean, and I checked the clean state remained after), but a stash would have been the
  safer general pattern for this verification step and is what I would do if the file had carried
  other uncommitted work. Recorded so this is not repeated silently next time.

## 8. Next

For the builder: `cmd/scd/main.go:847` reads `SC_LOADOUT` (or `*loadoutFile`) at boot and calls
`rosterManifestFromLoadout` (already written, `provision_refresh_dark.go:95`) to populate `s.loadout`
before serving starts — reusing the existing function rather than re-deriving the parse, per the
CONTRACT's own recorded Hole. For the next reviewer round: this is now two RED units waiting
(`grounding-absence-scope`, `roster`), at the arc-slot-2 threshold — the next round should check
acceptance debt first, then stop rather than author a third.
