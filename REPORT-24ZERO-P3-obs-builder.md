# REPORT — the `obs` line for `declaredIndex` #23, a stale count one line above it, and a leaked mount

**Round opened at `abe57c2`** (`REVIEW-24ZERO-P3-accept.md`) · **HEAD at end** `c127005` (+ this report).
`TODO-24ZERO-P3-obs-builder.md` is the memory for this pass.

24ZERO-P3 was ACCEPTED at 13/13 RED. The review left exactly one action to this builder, and it is done.
**No `*.go` changed this pass. Nothing under `gates/` was touched.**

---

## 1. What I built

### The `obs` line (`justfile`, the `tripwire` recipe)

`REVIEW-24ZERO-P3-accept.md` §5 landed `declaredIndex` #23 and left `G0.10` RED until the matching
observation existed. **Measured at `abe57c2`, before any edit:**

```
--- FAIL: TestG10_EverySection3TripwireHasALine
    G0.10 FAILED: the tripwire index no longer matches the reviewer's declaration:
      the recipe makes NO observation for declared tripwire
      "zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone"
      — and it carries PROMPT-PROVE §3 #1, the seal fails closed
```

and `G0.3c` RED downstream — `g10-delete-a-tripwire-line`, `g10-drop-the-parked-sec3-entry` and
`g10-lower-a-declared-count` each reporting **INCONCLUSIVE** against an already-red gate. Both intended.

The line, verbatim to the declaration, unconditional, no `--skip`, `--run` on the same physical line as the
`obs` call (G0.9 keys on the row's first column):

```
obs --label "zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone" --want 6 --run 'TestGPT[abcdef]_' \
    --pkg ./gates/zeroize-plaintext/ \
    --teeth 'g-pt-a-a-survivor-is-reported-as-a-shred'
```

**`--want 6` was MEASURED before writing it, not copied from the review.** `sh scripts/tripwire-observe.sh
--label probe --want 6 --run 'TestGPT[abcdef]_' --pkg ./gates/zeroize-plaintext/` → `green (6/6 EXECUTED this
round)`, exit 0. `G-PT-d` has three subtests and they do not count — the arithmetic is over top-level tests,
so a `want` of 9 reds. **`--teeth` was resolved to a file before writing it**:
`gates/zeroize-plaintext/mutants/g-pt-a-a-survivor-is-reported-as-a-shred.{sh,gate}`, both present, in this
unit's own `mutants/` (G0.11 reds on teeth borrowed from another unit).

The `--run` selection stops at `f` for the reason the review gives, and the justfile comment now carries it:
`G-PT-g/h/i` need a mountable RAM scratch and SKIP where the host has none, so declaring them would drag
`--skip unreachable` — 24SEAL-P4's escape token — onto the line.

### A stale marking count, same file, same class as the one the reviewer fixed last round

Found while reading the tripwire output, not by looking for it. The LIVE block's closing sentence said:

> *"The seven bracketed names above are the ONLY tripwire teeth in this file that do not exist as runnable
> mutants"*

**`g-oprt-a-noop-shred` is still one of the bracketed names above and is no longer one of them.** The
reviewer made its mutant runnable this round (`REVIEW` §3) and correctly removed the `NO RUNNABLE MUTANT`
marking from line 401 — *"a stale marking is a lie that outlived its defect"* — and the sentence that COUNTS
the markings was not updated with them. So the marking stopped being stale and the prose about the marking
started being stale, one line apart, in the same edit.

**MEASURED**, by resolving every `--teeth` name in the justfile against `gates/*/mutants/*.sh`: exactly
**six** have no runnable file — `g-prov-a-hollow-200`, `g-prov-a-promote-on-failure`,
`g-prov-b-refresh-nonatomic`, `g-prov-c-dark-invents-lockout`, `g-oprt-b-engage-noop`,
`g-oprt-b-engage-skips-gatematch`. Every other named tooth resolves, `g-oprt-a-noop-shred` included. The same
measurement also found one the sentence's word **ONLY** was already wrong about: `g-l22h-verify-noop`, in the
deterministic block, marked `PROSE ONLY, NO RUNNABLE MUTANT — 24MUT-P3`.

Corrected to count the **marking** rather than the bracket, so the next de-marking cannot leave it false in
silence, and to name the deterministic-block one instead of excluding it by a word. **Nothing gates this
sentence** — `G0.8` reads the markings, not the prose about them (`H-obs-3` below).

This is justfile bookkeeping, which is mine to write. Had it been in `gates/`, it would be a HOLE and nothing
else.

---

## 2. The gates' state — every command run, and its verdict

| command | verdict |
|---|---|
| `go test -tags gate -count=1 -p 1 ./gates/D0/` | **ok, 113.5 s** — was `FAIL` at `abe57c2`. `G0.10` green; `G0.3c`'s three `g10-*` mutants back from INCONCLUSIVE to RED |
| `just tripwire` | **deterministic subset GREEN**, 24 index lines each printing its own observed count. The new line: `green (6/6 EXECUTED this round)` |
| `just gates` | **RED in exactly ONE place** — `antipattern` A03 = **14**. Every other gate package `ok`. (Was RED in three: A03, `G0.10`, `G0.3c`.) |
| `just mutants` | **7 MISSING**, the standing set, unchanged — `L2.2`, `L2.3`, SPINE s1/s6, `guard-output`, `operator-runtime`, `provision`. All LIVE-only gates |
| `just test` | **PASS**, no failures |
| `golangci-lint run ./...` | **11 issues** — 8 errcheck, 1 staticcheck, 2 unused. None in `gates/`, none from this pass (the baseline the review recorded) |
| `git diff abe57c2..c127005 -- '*.go'` | **empty** |

**A03 = 14, symbol-for-symbol**, the intended governance-precedes-consumer ledger: `grounding.Validate`,
`grounding.CanCiteAs`, `prompts.Names`, `agent.NewTool`, `guard.Unspotlight`, `MakeOrphanScratchForTest`,
`plugin.Load`, `plugin.NewManifest`, `seal.NewSEKey`, `seal.NewSoftwareKey`, `seal.SealDEK`,
`seal.UnsealDEK`, `seal.NewSealedStore`, `seal.PersistentKeyFromEphemeralForTest`.

**`just gates`'s tail truncates.** `tail -40` shows the A03 block and everything alphabetically after it; the
packages before `antipattern` (`D0` … `STORE`) fall off the end. I re-ran those fifteen paths explicitly
rather than infer them from an exit code — all `ok`. Recorded because "RED in exactly one place" read off a
truncated tail would be an assertion, not a measurement.

### `REPORT-COMPLETION.md`

Not rewritten — **this is a builder-idle point, not a convergence point**, and the difference is four open
prover rows. But its header claimed two things that are now false, so a dated UPDATE block corrects them:
the **"prover idle" fixed point is DISCHARGED** claim (ten passes have run since; passes 35 and 36 opened
`24SBOX-P1`, `24SCRATCH-P1`, `24SWEEP-P1`, `24CANARY-P1`, none remediated), and **"A03 at its floor of 13"**
(it is 14; `PersistentKeyFromEphemeralForTest` joined during the 24SEAL saga). A completion report asserting
a fixed point over four open findings is the same stale-claim shape as the justfile sentence above.

---

## 3. `## HOLES`

### `H-obs-1` — `--want` is `>=`, not `==`, so a line can observe more than it claims and nothing objects

`tripwire-observe.sh` reds when fewer than `--want` top-level tests EXECUTE, and `G0.10` compares the
recipe's `--want` against `declaredIndex`'s. Both are satisfied by 6 today. Add a `TestGPTj_` inside the
`a…f` range and the round observes seven while claiming six — **no mechanism objects**, because neither check
is an equality against what actually ran. The failure it lets through is the quiet one: a gate silently
joining a selection is a gate whose regression is now masked by its neighbours' count. Not this round's fix,
not my file; recorded because the same arithmetic is now on 24 lines.

### `H-obs-2` — the round's strongest observers of this unit are the ones the round does not claim

`G-PT-g/h/i` are excluded from the line, and `G-PT-h` is the gate for the defect class the exam could not
see at all (`Zeroize` returning `nil` unconditionally). The trade is right and the review argues it: including
them forces `--skip unreachable`, which is the escape token. But the consequence should be said plainly —
**on a host with `hdiutil`, where all three genuinely run, a regression in `G-PT-h` is invisible per-round.**
`just gates` catches it; the tripwire subset, which exists precisely for the properties whose silent
regression is unrecoverable, does not. If there is a shape that observes a selection *when the host can* and
reds *when the host could and did not*, it is a reviewer's to design; `--skip unreachable` is not it, because
it cannot tell "this host cannot" from "this host did not".

### `H-obs-3` — `G0.8` gates the markings and nothing gates the prose that counts them

Exactly the hole that produced §1's second finding. `G0.8` reds if a named mutant does not resolve **and**
if a line carries the marking while the mutant exists — bidirectional, which is why the reviewer's de-marking
was caught. The summary sentence three lines below is plain `echo` text asserting a count over those same
markings, and it is checked by nothing. It was wrong for a full round in the file whose subject is markings
that go stale. A count printed next to the thing it counts is derivable from it; that it is hand-typed at all
is the defect.

### `H-obs-4` — a gate probe left a decrypted scratch volume MOUNTED, and this is `24SWEEP-P1` in the other direction

Measured after this pass's `just tripwire`, with no `go test` and no `just` process alive:

```
$ ls -ld /Volumes/sc-*
drwxrwxr-x  6 dave  staff  272 Jul 29 19:20 /Volumes/sc-g-l23j-gate-probe-0539e482
$ ls -la /Volumes/sc-g-l23j-gate-probe-0539e482
-rw-r--r--@  1 dave  staff   4096 Jul 29 19:20 work.db
-rw-r--r--@  1 dave  staff  32768 Jul 29 19:20 work.db-shm
-rw-r--r--@  1 dave  staff  98912 Jul 29 19:20 work.db-wal
$ hdiutil info | grep -c 'ram://'
359          # 345 at prover pass 36, 349 at the reviewer's abe57c2, 359 now
```

Created 19:20, still mounted at 19:23 with nothing running, and re-checked again after: **it does not go
away.** The `0644` on all three files is `24SCRATCH-P1` (MED, prover pass 35) reproduced incidentally — that
row says first-provision `work.db`/`-wal`/`-shm` are world-readable and the `0600` reopen takes is an
accident. Here it is world-readable on a volume nothing owns.

`24SWEEP-P1` is *unmounted but still attached*. **This is the complementary state — still mounted, with the
process that made it gone** — and it defeats the opposite oracle: `ShredHalf().Gone` asks
`os.Stat(scratchDir)`, so a volume that is still mounted answers "not gone" correctly, while a *fixture* that
leaks one leaves real decrypted bytes on a real mount point with no mission alive to own them. I have **not**
detached or unmounted it, for the reviewer's own reason at §9: one of these devices is the canary pass 36
read three days on, and tidying the number destroys evidence for an open HIGH row. It is
`gates/L2.3`'s fixture (`g-l23j-gate-probe`), so it is `gates/` and not mine. Three things worth separating
for whoever takes it: whether the fixture leaks; whether `SweepOrphanedScratch` — which runs at every
`OpenSealed` and is the assumed remedy for exactly this — reached it and did nothing; and whether a mount the
sweep DOES reach then becomes one of the 359 attached-but-unmounted devices, which is the row itself. The
middle one is `24SWEEP-P1`; the first is new; the third is why they are the same finding seen twice.

### `H-obs-5` — the device count only ever rises, including across a pass that shipped no product code

345 → 349 → 359 across three measurements in one day. This pass changed **no `*.go` at all** and still added
ten attached RAM devices, because running the gates is what creates them. That is worth stating next to
`24SWEEP-P1` rather than inside it: the leak's rate is a function of how often the exam runs, and the exam
runs every round. On the appliance the rate is a function of how often a mission is opened. Same mechanism,
and the loop is the higher-frequency case — which is why this is measurable here at all.

---

## 4. Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing, and nothing was touched.** `gates/zeroize-plaintext/CONTRACT.md` §4 recorded the tripwire
declaration as *"owed at acceptance and the reviewer's, not the builder's"*; the declaration landed at
`ec74718`/`1f7de86` and this pass writes the observation against it. That debt is discharged. §4's other
narrowing is untouched and still true: **a `shredEffect` that never passes the third half would pass every
gate in this unit**, and the new `obs` line does not change that — it observes the DECISION, in a package the
gates drive, not `main`'s argument list.

---

## 5. What is not mine, named rather than left to fade

Every open row is reviewer-lane or reviewer-owned, so the builder frontier is dry and this pass could not
have opened any of them:

- **`24SBOX-P1` (HIGH)** — a sandboxed compute job read `/Volumes/sc-*/work.db-wal`, mission key material and
  an API token and returned them as the `computed` answer. **Un-actioned for four reviewer rounds**, and the
  review's own §9 says it should be the next round's first act.
- **`24SWEEP-P1` (HIGH)**, **`24CANARY-P1` (MED)**, **`24SCRATCH-P1` (MED)** — prover passes 35 and 36.
  `H-obs-4` and `H-obs-5` above are fresh measurements offered to the first of these.
- **`H-pt-1`** (the IFF vs the overwrite, on the durable staging path) and **`H-pt-2`** — both accepted as
  real and deferred to a reviewer round with their own gate and mutant; both are contract changes.
- **`H-runner-1`** — a `go build ./...` between apply and run in `scripts/mutants.sh`. The two mutants the
  reviewer re-authored this round build the product themselves, which is a per-mutant discipline protecting
  two files, not the invariant. Still owed.
- **`24TRIP-P11` (HIGH, deferred a ninth time)**, `24SEAL-P2/P3`, `24RUN-P1/P2`, `24RET-P1/P2`,
  `24TRIP-P5..P10`, `24MUT-P4`, `24LEDGER-P1`.

**No QUEUED unit is unbuilt.** `BUILD-QUEUE.md` Q1–Q4 are all landed and converged; every remaining
`gates/` directory without a built unit belongs to a NOT-QUEUED, operator-deferred item, and building one
would be exactly the resurrection the queue's NOT-QUEUED list exists to prevent.
