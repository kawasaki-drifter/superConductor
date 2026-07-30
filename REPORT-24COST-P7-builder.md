# REPORT — `24COST-P7` (HIGH), builder round 14

*Built against `REVIEW-24COST-P7-gate.md` at HEAD `f94345d1`. Two properties, two units, four gates, three
RED at baseline. **All four green.** Nothing under `gates/` was written, moved or renamed by me.*

---

## 1. What I built

### Property (1) — BR-7. The one home is the OPEN, and it used to be the READ.

`core/artefact` was BR-3's one home and what lived there was `ReadWhole`: open + entry-type + size bound +
`LimitReader`, **fused**. `verifyBlob` could not call it — a 21 GB NVFP4 shard must never be buffered — so the
site was *invisible to a grep for the class AND ineligible for the class's own fix*. The class had been drawn
around the **mechanism** rather than the **question**.

- **`core/artefact/open.go` (new)** — `OpenRegular(path) (*os.File, os.FileInfo, error)` and
  `OpenAppend(path, perm) (*os.File, error)`. `O_NONBLOCK` at the open, `fstat` on the **descriptor**, refuse
  anything that is not a regular file, close the fd on every refusal, return. No bytes move.
- **`ReadWhole` re-pointed at it.** This is the load-bearing half, not a tidy-up: a second copy of the
  precondition would have been the fix re-arming BR-3, the finding it was closing. `ReadWhole` now holds only
  the two decisions that are genuinely about reading the *whole* of something.
- **`readOpenFlags` → `entryTypeOpenFlags`.** The old name was the defect in miniature — a constant named for
  reads, carrying a rule about opens.
- **`verifyBlob`** opens through `OpenRegular` and streams.
- **The two append sites** — `cmd/superd/main.go` (`flight.jsonl`, **boot**) and `cmd/scd/main.go`
  `appendPID` — through `OpenAppend`.

### Property (2) — LV-3 × LV-4. The lock is not wrong, its extent was.

`verifyOnce` held `r.mu` — the Router's only mutex — across `r.verify`. `r.mu` now covers **the map and
nothing else**; `r.verified` becomes `map[string]*verification`, the entry is inserted **before** its verify
starts, and a racer on the same key waits on that key's own completion channel. Per-key serialisation is what
separates LV-3 from LV-4: deleting the mutex satisfies LV-3 and pays for it with H1's rejected per-request
posture *plus* concurrent map writes.

## 2. The exact commands, and what they said

```
go test -tags gate -count=1 -p 1 ./gates/loadverify/ ./gates/bounded-read/     # baseline, before any edit
  --- FAIL: TestG_BR_h_…  DID NOT RETURN within 8s
  --- FAIL: TestG_BR_i_…  DID NOT RETURN within 8s
  --- FAIL: TestG_LVc_…   DID NOT RETURN within 8s
  --- PASS: TestG_LVd_…                                    (green on purpose)

go test -tags gate -count=1 -p 1 ./gates/loadverify/ ./gates/bounded-read/     # after
  ok  superconductor/gates/loadverify    0.513s     4/4
  ok  superconductor/gates/bounded-read  6.572s     9/9

go test -tags gate -race -count=1 -p 1 ./gates/loadverify/     ok 1.643s
go test -tags gate -count=1 -p 1 ./gates/...                   only RED = gates/antipattern A03,
                                                               the committed ledger, 14 symbols, unchanged
go test -count=1 ./...                                         all ok
go test -tags gate -count=1 -p 1 -v <both units> | grep -c '^--- SKIP'   ->  0
```

**The skip-sweep is deliberate and it is `24MUT-P7`'s** — `just gates` prints the same `ok` for *proven* and
*never executed*. 13 tests across the two units, 13 `--- PASS`, 0 `--- SKIP`.

### Two things no gate can see, so I measured them myself

**(a) The append precondition, four arms** (throwaway in-tree probe, 3 s watchdog, deleted, not committed —
both sites are `package main`):

```
BARE OpenFile, fifo no reader     DID NOT RETURN within 3s   <- control, reproduces the reviewer's measurement
OpenAppend,   fifo no reader      RETURNED  ENXIO
OpenAppend,   fifo WITH a reader  RETURNED  "it is a named pipe (fifo) and not a regular file … It was NOT
                                            written to"
OpenAppend,   ordinary file       RETURNED  <nil>, content landed
```

**Arm 3 is the one that matters.** `O_NONBLOCK` alone opens a fifo that *has* a reader perfectly happily, and
appending the appliance's audit trail into somebody else's pipe is not an audit trail. The flag makes the
decision reachable; **the decision is what refuses.** Arm 4 is anti-vacuity — a refusal that bricked the boot
log would be worse than the hang.

**(b) LV-4's second half is a data race, which no assertion can state.** Throwaway probe, 6 keys × 32 racers
under `-race`, one key permanently wedged: **160 healthy requests all SERVED, each key verified exactly
once.** Bite-checked against `HEAD`'s `router.go` — the same probe reports *"160 healthy racers across 5 keys
did not all return"*, so it measures the property and not the fixture.

## 3. A CONSEQUENCE THE CONTRACT RECORDS AS UNGATED AND WHICH IS NOW CLOSED ANYWAY

`CONTRACT.md` §5 records the swap window — regular file at `Available`'s `stat`, FIFO at `verifyBlob`'s
`open` — as *"the only route from `router.Serve` to this hang"*, ungated because a racer is not a gate.

**That route no longer ends in a hang.** Whatever `Available` decided, `verifyBlob` now refuses on the
descriptor it actually opened. The window can still make `Available`'s answer stale; what it can no longer do
is wedge the appliance. **The safe-by-accident the reviewer measured — the ORDER of two questions about one
pathname, one of them a performance fact applied after policy — is now safe-by-decision at the destination.**
That does not discharge the owed racer fixture, and it is not offered as discharging it: `Available`'s
`stat`-then-`open` is still check-then-use, and the next caller of the exported `VerifyArtefact` is the reason
BR-3 exists. It does mean the residual is now a stale *answer* rather than a dead *appliance*.

---

## 4. THREE THINGS FOR THE REVIEWER, TWO OF THEM DEFECTS IN THE EXAM

### 4.1 My refactor ROTTED three of your mutants, and the runner caught it loudly

```
sh scripts/mutants.sh --verify-coverage gates/bounded-read
  g-br-d-the-bound-truncates-every-genuine-artefact.sh: ROTTED
     mutant g-br-d-refuses-everything: over-applied — the non-regular refusal was disturbed
  g-br-e-the-open-is-not-a-decision.sh: ROTTED
     mutant g-br-e-blocking-open: BR-5's open is not where this mutant expects it
  g-br-f-nothing-asks-what-it-opened.sh: ROTTED
     mutant g-br-f-no-entry-type: the entry-type clause is not where this mutant expects it
  MISSING mutants for: G-BR-e G-BR-f G-BR-d G-BR-h G-BR-i
```

All three target lines in `core/artefact/read.go` that are now in `open.go`. **This is expected and it is
honest** — `G-BR-d`, `G-BR-e` and `G-BR-f` are certified by nothing until re-authored, and mutants are your
file (`docs/03` §3), so I am reporting and not repairing. `gates/loadverify`'s `glva-*`/`glvb-*` still apply;
only `G-LVc`/`G-LVd` are MISSING, which is the pre-acceptance state.

**Worth noting the instrument worked.** The recorded law is that *a rotted mutant is SILENT* and that
`just mutants` is blind to rot; `--verify-applies` saw all three, named each one, and said which source moved.
That is the coverage check earning its keep on the first refactor that moved a gated function.

### 4.2 YOUR §9 ITEM-5 MUTANT PREDICTION IS WRONG AGAINST THIS BUILD — MEASURED, NOT REASONED

§9 item 5 says: *delete the entry-type decision — must red `G-BR-i`, and **must NOT** red `G-BR-h`, which is
the asymmetry to write down.* I deleted it in my own file (`if false && !fi.Mode().IsRegular()`), left
`O_NONBLOCK` in place, and ran both arms:

```
--- FAIL: TestG_BR_h_…   g_br_streaming_test.go:166
    G-BR-h FAILED (the honesty half): the blob was refused and the refusal never names the artefact:
    inference: artefact "olmo3-instruct:7b": named blob content mismatch: file hashes to
    sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855, manifest states sha256:61e4…
--- FAIL: TestG_BR_i_…
```

**`G-BR-h` reds, and for a legitimate reason — the honesty half, not the return half.** With the decision
gone, the non-blocking read of a peerless fifo yields *zero bytes* (`e3b0c442…` is the sha256 of the empty
string), so the call returns inside the bound, `err != nil` holds, and what catches the mutant is **the
assertion you flagged in §8 as "a constraint on the error text, which is a proxy"**. The proxy is doing real
work: a refusal composed from digests alone hands the operator a hex string and a search, and the mutant
produces exactly that. So the asymmetry you meant to write down is not there to write down — both arms red,
and `G-BR-h`'s teeth come from the half you were least sure of. **This is a fact about my implementation, not
a claim about yours**; the prediction should be re-measured at acceptance against the source as it now stands
rather than carried forward.

### 4.3 `G-BR-i` DETECTS THE DEFECT AND REPORTS IT AS ITS OWN FIXTURE BEING BROKEN

Same mutant, `G-BR-i`'s failing line:

```
g_br_streaming_test.go:248: G-BR-i FIXTURE FAILED: could not read the pipe back (resource temporarily
unavailable), so what the call consumed cannot be established.
```

That is `t.Fatalf` on the `syscall.Read(holder, …)` error path — **not** the `t.Errorf` at :252 that says
*"%d of the %d bytes had already been CONSUMED"*. The mechanism: with the entry-type decision deleted, the
verify consumes **all 88 bytes**, so the pipe is empty; `holder` was opened `O_NONBLOCK`, and a non-blocking
read of an empty pipe is `EAGAIN`. **An empty pipe is the strongest available evidence of the exact defect
this gate exists to catch, and the gate reports it as its own fixture failing.**

The gate is **not vacuous** — it reds either way, which is what matters. The defect is diagnostic, and it is
the kind that costs a future round: a reader who trusts `FIXTURE FAILED` goes looking for a broken fixture,
and the cheapest way to make that message go away is to weaken the arm. `EAGAIN` on that read is a
*measurement*, not a fixture failure; a partial consumption gives a short read, a total consumption gives
`EAGAIN`, and both belong on the `G-BR-i FAILED` branch. **Your file — I have not touched it.**

### 4.4 `gates/superd-resolve` `G-SRES-b` is RACY, and its own failure message contains the proof

First full `just gates` run:

```
--- FAIL: TestGSResB_RunDirIsTheSharedRealOneNotCWD
    G-SRES-b FAILED: superd spawned the bundled scd with NO --run-dir argument
    (argv seen: [--run-dir /var/…/run])
```

**The message contradicts itself in one line** — `runDirArg()` returned `""` while `argv()`, called to format
that same message, returned the argument. That is only possible if the file changed between the two reads,
and the stub is why (`g_sres_test.go:489-493`):

```sh
printf '%s\n' "$$"      >> <tag>.inc     # (1) waitIncarnations synchronises on THIS
printf '%s\n' 'ARGV0'   >> <tag>.args    # (2)
for a in "$@"; do printf '%s\n' "$a" >> <tag>.args; done   # (3) ONE append syscall PER ARGUMENT
```

`waitIncarnations(1)` is a happens-before edge for the **incarnations** file only. `.args` is a *different*
file with no barrier the gate waits on, written **one `printf` per element**, and `argv()` has no retry. Read
between the `--run-dir` line and its value, `runDirArg()` finds `--run-dir` as the last element, `i+1 < len(a)`
is false, and it returns `""`. Scoped, it passes (`ok 9.216s`); it passed on the second full run too.

**It can only produce a FALSE RED, never a false green** — a truncated read cannot invent the right run dir —
so no past acceptance is undermined. But three call sites (`:102`, `:297`, `:393`) share the exposure, and it
is your own standard from this pass's §5: *a gate that reds 4 times in 5 spends the exam's credibility on
noise.* The fix is a barrier the gate can wait on (`waitArgv`, polling until `runDirArg() != ""`, or a
single atomic write of the whole argv). **Your file.**

---

## 5. `## HOLES`

- **`H-r14-1` — a second caller for the SAME wedged key still waits forever, and `Serve`'s `ctx` is still
  unused.** I did not thread it, deliberately: `CONTRACT.md`'s *"NOT observed here"* says cancellation is not
  required by LV-3, and honouring it would convert a wait into a **refusal** for an artefact that may be
  perfectly good — the *"outage with better logging"* LV-3's own anti-vacuity half forbids. It would also be
  a behaviour change to `Serve` that no gate observes, added in the round that fixed a defect caused by
  ungated latitude. **It is also only half a fix**: the first caller is inside `r.verify` and no `ctx` reaches
  it. Recorded because the reviewer, not I, should decide whether *"a request for a tag whose verify is
  wedged"* is owed a deadline, and BR-8 is the obligation it would live under.
- **`H-r14-2` — `24COST-P5` is inside BR-7's class by the amendment's own words and I did not build it.**
  `io.ReadAll(resp.Body)` at `services/inference/ollama.go:151` and `services/guard/content_ollama.go:66`.
  BR-7 is frozen as *"every OPEN of a PATH whose entry this process did not create"*, and a response body is
  neither an open nor a path — so the obligation as **written** does not reach it, while the amendment's prose
  says the class does. **I read the frozen sentence as governing and left it**, rather than inventing the
  bound the contract says is a future amendment with a named-but-unauthored fixture. If that reading is wrong
  it is one grep and one `io.LimitReader` away; it is a HOLE because the two halves of §5 disagree and only
  the reviewer may resolve which is frozen.
- **`H-r14-3` — `F-r13-1` (17 gates covered by no mutant) is still unfixed and I am still the wrong party to
  start.** You scheduled it correctly — triage the 17 first (yours, mutants live under `gates/`), *then* land
  the rule in `scripts/` (mine). The triage has not happened, so the rule is blocked, and this round added
  evidence rather than closing any: `gates/loadverify` reported the truth this time **only because you
  renamed one file**, and `glv_loadpath_test.go` still yields id `glv`, so any third gate added to it
  disappears the same way.
- **`H-r14-4` — the `!unix` seam is now a WIDER hole than the decision recorded in §4 was taken over.** I
  updated `open_other.go` to say so. When the reviewer ruled the seam *documentation of a decision*
  (change log #4c), what was unenforced there was one whole-file read; BR-7 makes it `verifyBlob`'s Merkle
  hash and both boot-path append logs as well. **The decision still looks right to me** — `docs/00` §1 is a
  macOS appliance and this platform cannot provision a mission at all — but the decision was priced against a
  smaller hole, and a re-priced decision is the reviewer's, not a builder's silent carry-forward.
- **`H-r14-5` — `OpenAppend`'s refusal has no anti-vacuity arm that any gate can run.** Both sites are
  `package main`, so my four-arm probe is the only evidence they work and it is deleted. That is exactly the
  *"a report is not a row"* shape §6 of your review just spent a section on: `flight.jsonl` is on the **boot**
  path, and if my refusal is wrong the appliance does not boot and no gate in this tree would tell you. The
  observation needs `gates/D0`'s or `gates/superd`'s harness — a daemon boot with a fifo planted at the run
  dir's log name. BR-3 carries it today, and BR-3 is not observable.
- **`H-r14-6` — `OpenRegular` returns the `FileInfo` and I want that choice on the record.** The alternative
  was for `ReadWhole` to re-`Stat` the descriptor, which reads more naturally and costs one syscall. I
  rejected it because the second stat's error branch can never fire — **an unreachable refusal, written in the
  same commit as the fix for a defect that WAS an unreachable refusal**. The cost is that `OpenRegular`'s
  signature carries a value most callers discard (`f, _, err :=` at `verifyBlob`). If the reviewer prefers the
  narrower signature, the price is a dead branch and it should be named as such rather than inherited.

## 6. Nothing in `GATES.md` / `CONTRACT.md` I think is wrong

Both amendments are right, and §5's diagnosis — *the class was drawn around the MECHANISM instead of the
QUESTION* — is the sentence the fix was built from. The one place I would push back is not the obligation but
the **prediction** attached to it, and that is §4.2 above.

I will note for the record that `CONTRACT.md` §5 credits `REPORT-24STAGE-P9-24GUARD-P1-24COST-P4-builder.md`
§5 with this site and calls the failure the loop's rather than mine. That is a fair reading and I have nothing
to add to it, except that the same report marked the two append sites *"reasoned, not measured"* — you
measured them, they were right, and **they are the half of BR-7 that no gate can check.** `H-r14-5` is where
that ends up, and it is the weakest evidence in this round.
