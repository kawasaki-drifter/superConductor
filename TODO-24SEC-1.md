# TODO — 24SEC-1: path traversal in parseTag→manifestPath

**Lane:** BUILDER (operator-tagged in OPEN-FINDINGS). **Row:** OPEN · BUILDER lane.
**Contract fact that unblocks builder ownership:** `gates/STORE/CONTRACT.md:29` — `parseTag`, `manifestPath`
are *"the builder's to reshape — only the surface below is frozen."* So hardening them is builder work on
builder-owned internal helpers, not a frozen-signature change and not a new gated unit.

## The defect (reproduced, RED at HEAD before fix)

`manifestPath("../../../../../../etc/hosts")` → `/etc/hosts/latest` — ESCAPES store root. `parseTag` does a
pure `/`-split with no `..` rejection; `filepath.Join` cleans traversal AFTER the segments resolve. The read
itself is the leak primitive + an existence/parse-error timing oracle. Latent today (no request injects a tag;
router serves `e.Name` from the capability-selected loadout), HIGH the day a request-controlled tag is wired.
The `#nosec G304` asserted *safe* when the true property was *unreached* — `Built:false` for a security control.

## Plan (operator recipe, AUDIT-FINDINGS-2026-07-23-SEC.md §SEC-1)

- [x] (1) Reject traversal at the boundary — `validateTag`: refuse `..`/`.` segment, in-segment separator,
      NUL, leading `/`.
- [x] (2) Confine by construction — `manifestPath` returns `(string, error)`; after `filepath.Join`, assert
      `filepath.Clean(path)` is the root or under `root+os.PathSeparator`, else fail closed. Containment no
      longer depends on every future caller validating the tag.
- [x] (3) Correct the `#nosec` at the `os.ReadFile` — state the real reason (path confined by manifestPath),
      not "safe — in the operator store".

## Choke point

`manifestPath` has ONE caller (`loadManifest`), which has 4 (`Available`/`Open`/`Resolve`/`VerifyArtefact`),
all already fail-closed on its error. Guarding `manifestPath` closes the primitive for every public method.

## Proof

- Reproduced pre-fix escape to `/etc/hosts/latest` (single-return form).
- Temp driver (removed; a builder test, not a gate): all 5 traversal tags fail closed across all 4 public
  methods; legit `olmo3:7b` + fully-qualified `registry.ollama.ai/library/olmo3:7b` still resolve
  (anti-vacuous). `go build`/`go vet` clean; inference units + STORE/loadverify/L1.3 gates green.

## HOLES

- **No gate under `gates/` observes this.** The finding is "Gateable & RED at HEAD — a driver not a guard",
  but a gate is REVIEWER work (§3: the builder never writes gates) and none was authored — the reviewer's
  `REVIEW-24L24-F1-accept.md` classified 24SEC-1 BUILDER lane and declared its frontier DRY without authoring
  it. **So this fix is NOT "done" by the §7 bar** (gate green + recorded RED mutant + reviewer pass); it is an
  operator-directed hardening of builder-owned helpers, greened + proven by builder tests that do not count.
  **Reviewer:** author the deterministic driver (`..`-tag → fail closed, RED at HEAD by construction — the
  pre-fix commit is `ff0ba27`; check it out to confirm RED, then confirm it greens on this fix) + a mutant that
  reverts the guard. I did NOT foreclose the gate-first window with a rationalisation — the RED-at-HEAD state
  is in git history, authorable against the parent commit.
- **`loadout.go:53` and `ollama_store.go` `blobPath` `#nosec`** are out of 24SEC-1's scope: the loadout path is
  the operator trust boundary (SC_LOADOUT), and `blobPath`'s digest comes from the now-confined manifest.
  Audit flagged only `parseTag→manifestPath`. Left unchanged.
- **Did NOT edit `OPEN-FINDINGS.md`** — Dave sets `Status`.
