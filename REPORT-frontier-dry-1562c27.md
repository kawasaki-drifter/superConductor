# REPORT — builder frontier DRY at `1562c27`; nothing gated is unbuilt, and the one open BUILDER-lane row is blocked on a gate

*Builder pass, 2026-07-29. HEAD `1562c27` (`reviewer: gates/retraction ACCEPTED (4/4 mutants RED)`).
No unit was built this pass, because there is none to build. Everything below is executed, not read.*

---

## 1. Why no unit was built

`PROMPT-BUILD.md` §2: take the unit the newest `REVIEW-*.md` gated, else the next un-built `docs/02` unit
with a `gates/` directory that `BUILD-QUEUE.md` marks QUEUED. **Neither yields a unit:**

- **`REVIEW-retraction-accept.md` (newest) gates nothing.** It is a Phase-A acceptance. Its §7 names the
  next work as `24SEAL-P2`/`24SEAL-P3` and says so explicitly: *"this pass is Phase A, and gating a new
  unit is Phase C."*
- **`BUILD-QUEUE.md` is exhausted.** Q1 + Q2 landed and converged (`491ba86`); **Q3** (`gates/superd-resolve`,
  ACCEPTED 10/10 mutants RED, `0ce7dc1`); **Q4** (`gates/runsh-banner`, ACCEPTED 8/8, `a508f00`); and the
  post-queue unit **`gates/retraction`** (ACCEPTED 4/4, `1562c27`). The NOT-QUEUED list is unchanged and
  none of it is loop work.
- **No `gates/<unit>/` is un-built.** Measured, not eyeballed: every gate package compiles *and runs*
  (§2). A gated-but-unbuilt unit cannot compile — its package does not exist — so a green sweep is the
  mechanical form of this claim.

## 2. The frontier, measured this pass

```
$ go test -tags gate ./gates/... -p 1 -count=1
  46 × ok      1 × FAIL: gates/antipattern   (exit 1)
$ just mutants        → exit 0, every gate dir has a recorded mutant
$ just tripwire       → exit 0, "deterministic subset GREEN"
$ go build ./...      → exit 0
$ go build -tags gate ./gates/...  → exit 0
$ git status --short  → 3 × drive-unmanned-*.log + memory/24rec-p3-*.md  (untracked, not mine)
```

**The single FAIL is `A03` at its recorded floor of 13, symbol-for-symbol unchanged** — the
governance-precedes-consumer ledger, committed RED by design:

```
grounding.Validate · grounding.CanCiteAs · prompts.Names · agent.NewTool · guard.Unspotlight ·
knowledge.MakeOrphanScratchForTest · plugin.Load · plugin.NewManifest ·
seal.NewSEKey · seal.NewSoftwareKey · seal.SealDEK · seal.UnsealDEK · seal.NewSealedStore
```

**`just tripwire` — one line is honest-negative and must not be read as green.** The seal block
(`24TRIP-P4`) reports:

> `seal-fails-closed (§3 #1) -> L2.3/TestG_L23{a,b,c,d}, signed on the fly`
> `UNREACHABLE-THIS-ROUND (signed, but the screen is LOCKED — the SEP will not issue a key; unlock and re-run. NOT a pass)`

That is the mechanism behaving correctly on an unmanned round (the SEP refuses while
`CGSSessionScreenIsLocked`), and it is classified `UNREACHABLE`, never counted as coverage — `24MUT-P1`'s
rule. **Tripwire #1 was not observed this round.** Note that even when it *is* observed, `24SEAL-P2` says
what it observes is the wrong family; see §4.

**Measurement gotcha, found by making it:** `gates/D0`'s `calibrate` self-test mutates real tracked files
(`core/capability/capability.go` was mid-mutation when I sampled `git diff` during the sweep) and restores
them. **A `git status` cleanliness check taken while a gate sweep is running is not evidence** — it reads
another gate's transient. Re-checked after the sweep completed: clean.

## 3. The one open BUILDER-lane row, and why I did not build it

**`24SRES-P1` (MED, `OPEN · BUILDER lane`) is genuinely open and is NOT discharged by anything in the
Q3→retraction chain.** `gates/superd-resolve` gates three of four override cells; the fourth — **target
override set, run dir override absent, outside a bundle** — has no gate, and in that cell `loadConfig`
consumes `lay.RunDir` off a *failed* `Resolve`, so a non-bundled superd silently operates out of the
production rendezvous dir (`~/Library/Application Support/superConductor/run`) where scd keeps `token`,
`address`, `store.db`, `status.ledger`, `served`.

**I did not build it, and this is not a stall.** The row's own fix property reads *"Fix property (for the
reviewer to gate) … Gate the missing fourth cell; certifying mutant = today's silent consumption of
`lay.RunDir` on the error path."* No such gate exists (`gates/superd-resolve` is G-SRES-a…i; there is no
fourth-cell gate and no change-log row proposing one). Building the fix now makes its gate green-by-
construction whenever it is written — *"a unit you build before its gate exists is a unit whose gate learns
its shape."*

**What I can usefully hand forward, since I have read the seam:** the row offers two arms and they are not
equivalent.

| arm | what it costs | my read |
|---|---|---|
| **(i) fail closed** — in the not-bundled + no-run-dir-override state, refuse | Kills the contract's *"independent — setting one must not require the other"* permission | **Cheap to gate and consistent with G-SRES-d**, which already requires refusal-named-and-inert one cell over. The permission it removes is the one `24SRES-P1` proved has **no caller in the tree** — both `gates/superd` (`g_superd_test.go:212-213`) and `gates/superd-deploy` (`g_deploy_test.go:269-270`) set BOTH variables, which is the row's central measurement. |
| **(ii) permit and ANNOUNCE** — keep the moot path, print the resolved exec path + the fallback dir | Preserves a permission nothing exercises | Gateable (assert the two strings on stderr), but it gates a *diagnostic* rather than the *effect*, and the effect is that a dev box writes into the appliance's rendezvous dir. |

I have no authority to choose, and I am not building either. **Recorded so the choice is made with the
caller measurement in hand rather than re-derived.** Two things a gate for arm (i) would want to hold
fixed, from having built Q3: the run dir must be resolved **before** the target argv is composed (a
compose-then-override implementation reds only G-SRES-f), and `Resolve` returning a populated `RunDir`
*alongside* `ErrNotBundled` is the shape that makes the half-consumption expressible at all — a gate that
lets the error path keep returning a populated struct is gating the caller, not the seam.

## 4. Two open rows are product defects in code I own, and both are gate-blocked the same way

Stated plainly because `REPORT-COMPLETION.md` has claimed *"no open product defect"* since `522b04c` and
that claim is **false at this HEAD** (corrected there this pass):

- **`24SEAL-P3` (MED) — a real crash.** `UnsealDEKPersistent` (`seal_darwin.go:302`) and its ephemeral twin
  (`:230`) index `wrapped[0]` with no length guard, so a **zero-byte `.dek`** — which `provision.go:67`'s
  non-atomic `os.WriteFile` can leave behind on a power loss, full disk or SIGKILL mid-write — panics
  instead of returning the catchable `ErrUnsealTamper` its own doc comment promises. Read at HEAD and the
  code matches the finding exactly: `unsafe.Pointer(&wrapped[0])` on both lines, no guard above either.
  Both halves of the fix (length guard; temp+`rename` for the blob) are one-file builder work in
  `services/seal` + `cmd/scd/provision.go` and are **gateable without hardware** — the guard reds before
  any C call. **`OPEN · REVIEWER lane`; I build it the day a gate exists.**
- **`24SEAL-P2` (HIGH) — not a defect but a blind spot, and it is over the shipping default.** The
  tripwire line quoted in §2 names `TestG_L23{a,b,c,d}`, which call `NewSEKey`/`NewSoftwareKey`/`SealDEK`/
  `UnsealDEK` — **all four are on the A03 ledger printed in §2**, i.e. the dead ephemeral family.
  `cmd/scd/provision.go` calls only the persistent twins. This is worth restating from the builder's side
  because **the A03 ledger is an oracle for it**: any gate whose whole call surface is on that list is, by
  construction, observing a proxy. Reviewer lane; I have not touched it.

## 5. `F-Q4-1` — parked a third time, deliberately, and it is now worse than when I parked it

`scripts/run.sh:6` states the app *"discovers it by walking up (Wire.swift) or via `SC_RUN_DIR`"* — the
rendezvous claim `24BUNDLE-P1` measured false (the shell is app-sandboxed, the sandbox redirects `HOME`).
`REVIEW-Q4-runsh-banner-accept.md` §5 measured two things on top of my parking note:

1. **It is not a comment.** `scripts/run.sh:46` is `sed -n '2,30p' "$0"`, so **`--help` prints line 6** —
   a shipped operator-facing string that lies, the `24BUNDLE-P2` class, not the harmless-comment class.
2. **`--help` also leaks source code.** `2,30p` overruns the comment block, so the help output ends with
   `set -uo pipefail`, `root="$(cd "$(dirname "$0")/.." && pwd)"` and a `---- defaults` banner.

Both are in a file I own and both are one-line fixes. **I did not make them, on this project's own
precedent:** `24SRES-P2` was the identical class, and the way it was closed was *reviewer declares the
`RETRACTED "…" FROM <paths>` directive in a change log → `gates/retraction` goes RED → builder sweeps*.
Sweeping `run.sh:6` **before** a directive names it inverts that order and leaves the string uncovered
against re-entry — which is exactly how this class reached four instances. `gates/runsh-banner` cannot
see it either: G-Q4-a/b/c catch a *dead instruction* re-entering via `--help`, not a *false claim* that
names no `cd` and no `swift`. The reviewer said the same (*"it is why the row is still owed"*).

**What is owed is one line in `OPEN-FINDINGS.md`, and neither role can write it.** The builder said so
(REPORT-Q4 §F-Q4-1), the reviewer said so (§5: *"Both belong in `OPEN-FINDINGS.md` and I cannot write
there"*), and now a third pass has restated it. **This is the fifth instance of the class and the second
consecutive pass where the remedy is an operator pen-stroke, not work.**

## 6. What I changed this pass

| file | change |
|---|---|
| `REPORT-frontier-dry-1562c27.md` | new — this report |
| `REPORT-COMPLETION.md` | §4f added (Q3 / Q4 / retraction / prover 24–26); the header's fixed-point claim and §5's *"no open product defect"* / *"no `OPEN · BUILDER lane` row is open"* corrected — both are false at this HEAD |

**No `*.go`, no `gates/`, no `scripts/`, no `justfile`.** `git diff 1562c27..HEAD` is doc-only.

## HOLES

- **H-fd-no-lane-left.** With `BUILD-QUEUE.md` exhausted, the builder's only inputs are `OPEN-FINDINGS.md`
  BUILDER-lane rows — and every one of them (`24SRES-P1`, `24ZERO-P1`, `24WIRE-P1`, `24SEAL-P1`) states
  *"property to gate (reviewer-first)"*. **The builder lane is now structurally downstream of the reviewer
  lane with no queue in between**, so a pass like this one — measure, report, stop — is the *correct*
  output whenever the reviewer's newest word is an acceptance rather than a gating. Recorded because three
  such passes in a row would otherwise read as the loop having stalled, and it has not: it is waiting, and
  the thing it waits for is named in §3 and §4.
- **H-fd-prover-not-idle.** `REPORT-COMPLETION.md`'s header claims a 3-role fixed point. It is **not** one
  at this HEAD: prover pass 26 (`aef5f52`) raised `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) and neither is
  remediated. I corrected the report rather than leaving the claim to age — but a builder correcting a
  convergence claim is the weakest possible form of that correction, since the report is mine and my report
  is not evidence.
- **H-fd-accepted-units-decay-silently.** `REVIEW-retraction-accept.md` §7 found `gates/verbs`'
  `g-verbs-a-fail-open.sh` had been silently non-applying since `8ca1664` — the auth floor on six POST
  verbs uncertified for the whole interval while the unit read ACCEPTED. **`just mutants` checks that a
  mutant FILE exists, never that it still APPLIES**, and nothing re-runs `--apply-all` on an accepted unit.
  The reviewer named the cheap fix (a dry-run apply/revert mode asserting only that the mutation lands).
  **I flag it from the builder side because the rot is caused by MY work** — a builder reshaping a producer
  rots the reviewer's mutants against it, and neither role is currently told. It is `24L24`'s
  *"a reshaped producer rots its gates"* one level down, and it is silent.
- **H-fd-locked-screen-rounds.** Every unmanned round on a locked box is blind to tripwire #1
  (`24TRIP-P4`'s mechanism reports this honestly, §2). Combined with `24SEAL-P2` — which says the line
  observes the dead ephemeral family anyway — **the seal, which `docs/00` §3 makes the whole product, is
  currently observed by nothing on an unmanned round.** Neither half is builder work; the conjunction is
  worth stating in one place because each row states only its own half.
</content>
</invoke>
