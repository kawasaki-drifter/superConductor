# REPORT — 24SEC-1: path traversal in `parseTag`→`manifestPath`, fail-closed

**HEAD** `1d491f6` (fix over `ff0ba27`). Builder pass. The reviewer's `REVIEW-24L24-F1-accept.md` declared its
own frontier DRY and listed the remaining OPEN rows as BUILDER lane: `23STORE-F3`, `23STORE-F5`, `24L24-P1`,
`24SEC-1`. Engaged all four by execution; the one with unbuilt, actionable remediation was `24SEC-1`.

## Frontier verified by execution (not by reading a REPORT)

| Row | Lane | State (measured this pass) |
|---|---|---|
| `23STORE-F3` | BUILDER | Built + green: `go test -tags gate ./gates/loadverify/` **ok**. Awaiting Dave's `Status`. |
| `24L24-P1` / `24L24-F1` | BUILDER / (reviewer-discharged) | Built + green: `./gates/L2.4/` **ok** (cached, deterministic). Awaiting Dave's `Status`. |
| `23STORE-F5` | BUILDER | Un-actionable, unchanged: `Resolve` returns `"sha256:"+hex` (`:132`), `VerifyArtefact` compares bare hex (`:151`). F3 wiring passes the bare-hex loadout pin, not `Resolve().ManifestDigest`, so the trap is not triggered; both remediations still collide with frozen sigs. Diagnosed + handed back previously; nothing new to build. |
| `24SEC-1` | BUILDER | **Was live, now fixed this pass** (below). |

## What I built

`24SEC-1` — path traversal. `gates/STORE/CONTRACT.md:29` states `parseTag`/`manifestPath` are *"the builder's
to reshape — only the surface below is frozen"*, so this is a hardening of builder-owned internal helpers, not
a frozen-signature change and not a new gated unit.

- **Reproduced RED at HEAD:** `manifestPath("../../../../../../etc/hosts")` → `/etc/hosts/latest`, escapes the
  store root. `parseTag` splits on `/` with no `..` rejection; `filepath.Join` cleans traversal *after* the
  segments resolve.
- **Fix** (operator recipe, `AUDIT-FINDINGS-2026-07-23-SEC.md` §SEC-1, all three parts):
  1. `validateTag` rejects a `..`/`.` segment, an in-segment separator, NUL, or a leading `/` at the boundary.
  2. `manifestPath` now returns `(string, error)` and confirms the built path is the store root or under
     `root+os.PathSeparator` by construction — containment independent of future callers.
  3. `#nosec G304` corrected to state the real reason (confined by `manifestPath`), not "safe — in the store".
- **Single choke point:** `manifestPath` has one caller (`loadManifest`); its four callers
  (`Available`/`Open`/`Resolve`/`VerifyArtefact`) all already fail closed on its error. Guarding here closes
  the read primitive for every public method.

## Commands run

```
# reproduction (pre-fix): manifestPath(../../etc/hosts) = /etc/hosts/latest  -> ESCAPES root
go build ./services/inference/                 # exit 0
go vet   ./services/inference/                 # clean
# temp builder driver (removed — a builder test, not a gate): 5 traversal tags fail closed across
# Available/Open/Resolve/VerifyArtefact; olmo3:7b and the fully-qualified tag still resolve -> PASS
go test ./services/inference/                  # ok
go test -tags gate ./gates/STORE/              # ok
go test -tags gate ./gates/loadverify/         # ok
go test -tags gate ./gates/L1.3/               # ok
go test -tags gate ./gates/L2.4/               # ok
```

## HOLES — highest-value output

- **No gate under `gates/` observes 24SEC-1, and I did not write one (§3).** The finding says "Gateable & RED
  at HEAD — a driver not a guard", which is REVIEWER work authored gate-first. The reviewer's DRY declaration
  overlooked it: it classified 24SEC-1 BUILDER lane and moved on without authoring the driver. **Consequence:
  this fix is NOT `done` by the §7 bar** (gate green + recorded RED mutant + reviewer pass). It is an
  operator-directed hardening of builder-owned helpers, greened and proven only by builder tests that *do not
  count*. **Reviewer owes:** a deterministic driver (`..`-tag → fail closed, RED at HEAD **by construction** —
  the parent commit `ff0ba27` is the RED-at-HEAD anchor; check it out to confirm RED, then confirm green on
  `1d491f6`) **plus** a mutant that reverts the guard. I did **not** rationalise the fix as preserving the
  gate-first window — the RED-at-HEAD state lives in git history and is authorable against the parent.
- **Whether 24SEC-1 should have been REVIEWER lane.** The operator tagged it BUILDER (vs `24L24-F1`, tagged
  REVIEWER precisely so the reviewer would author its gate). A finding whose *fix* is builder work but whose
  *gate* is reviewer work is a split-lane case the ledger's single-lane column can't express; here I did the
  fix and flagged the gate. If the operator intends "no gate ceremony for a latent defence-in-depth patch",
  this is complete as-is; if it intends the same gate-first rigour `24L24-F1` got, the reviewer half is
  outstanding. Not my call — recorded for Dave.
- **Out of scope, left unchanged:** `loadout.go:53` `#nosec` (operator `SC_LOADOUT` trust boundary) and
  `blobPath`'s `#nosec` (digest comes from the now-confined manifest). The audit flagged only
  `parseTag→manifestPath`.

## Anything in GATES.md/CONTRACT.md I think is wrong

No. `gates/STORE/CONTRACT.md:29` explicitly granting `parseTag`/`manifestPath` to the builder is what makes
this fix in-bounds without a signature reauthoring; it is correct.

## Builder frontier after this pass

Dry. Every BUILDER-lane OPEN row is now built+green-awaiting-`Status` (`23STORE-F3`, `24L24-P1`), un-actionable
and handed back (`23STORE-F5`), or fixed with its gate handed to the reviewer (`24SEC-1`). No ungated
docs/02 unit remains to build. Did not edit `OPEN-FINDINGS.md`.
