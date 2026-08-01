# REPORT — `24OPLOG-P1` fix property 1: the supervised child's descriptors are the daemon's, not the null device

*Builder round b49. Parent `28d16c7a`. Unit: `gates/operator-log`, gated by the reviewer at `e3fb8710`
after five rounds gate-blocked (`H-b44-5` / `H-b46-2`).*

| commit | |
|---|---|
| `a1c5fad4` | `TODO` — the plan, the baseline RED, the sink argument |
| `572052be` | **the fix** — `cmd/superd`, three lines of behaviour |
| `a7dd09db` | comment correction: I measured my own comment and it was false |
| `66229893` | comment precision: stop the `StderrPipe` claim where the measurement stopped |
| `a4e2c8f8` | `TODO` — B1–B8 done, corrections left standing rather than rewritten |
| `2bd9ae48` | `TODO` — withdraw the "concurrent reviewer pass" claim; it was my own `just gates` |

**Two of these six commits are me correcting myself, and a third withdraws a finding I nearly handed
back.** That is the honest shape of this round and I have not tidied it away.

---

## 1. What I built

One line of behaviour, in `cmd/superd`:

| | |
|---|---|
| `main()` | opens `SUPERD_RUN_DIR/target.log` via `artefact.OpenAppend`, `Fatalf` on refusal, and hands it to the `supervised` struct **at construction** |
| `supervised.diag *os.File` | one descriptor for the daemon's lifetime, shared by every incarnation |
| `spawn()` | `c.Stdout, c.Stderr = s.diag, s.diag` before `c.Start()` |

That is the whole change. `cmd/scd` is untouched; its 26 `log.Printf` sites still write to fd 2, and what
fd 2 **is** is the supervisor's doing — which is what moved.

## 2. The gates

```
go test -tags gate -count=1 -p 1 ./gates/operator-log/

  BEFORE (28d16c7a):  FAIL  24.244s   both arms red
  AFTER:              ok     2.078s   both arms green
```

Before, the child's self-measurement — taken **inside the supervised process**, on the descriptor the
product provided:

```
fd1   3364206962 336 Character Device
fd2   3364206962 336 Character Device
null  3364206962 336 Character Device   <- live control, same process, same instant
```

Byte-identical in dev+ino to `/dev/null` on both. **`dev` is `3364206962` on this box, not the prover's
`200`** — `CONTRACT.md` §3's refusal to freeze a constant was load-bearing, and would have made this gate
INCONCLUSIVE-by-accident here if it had.

After, `G-OPLOG-b` reports the delivery site:

```
the child's fd 2 output arrived — the product carried it to …/003/target.log
the child's fd 1 output arrived — the product carried it to …/003/target.log
```

`…/003` is `SUPERD_RUN_DIR`, not the gate's directory. Arm 1 (the control) passed in both runs, so the
before-red was this property and not a silent target.

**The frozen supervision units are unmoved:**

```
go test -tags gate -count=1 -p 1 ./gates/superd/ ./gates/superd-deploy/
  ok  superconductor/gates/superd         15.017s
  ok  superconductor/gates/superd-deploy   5.354s
```

## 3. I proved the green is mine, and it cost me a comment

Three perturbations. **All three were re-measured in an isolated `/tmp` clone pinned to `66229893`**, each
with a guard that re-greps the perturbation *after* the run — because the first pass was taken in the live
tree while my own `just gates` was reverting dirty tracked files underneath it (`H-b49-1`), and a revert
would have restored the working fix and produced a false GREEN. **The numbers below are the isolated,
guard-verified ones**; the live-tree pass agreed with them in all three cases, but I could not have known
that without re-running.

| # | perturbation | measured (isolated, guard-verified) |
|---|---|---|
| — | control, unperturbed clone | `ok 2.194s` |
| **P1** | delete the one wiring line | **both arms RED** (`FAIL 24.437s`) — the green is attributable to that line and nothing else |
| **P2a** | keep the wiring, hide the `*os.File` type behind `struct{ *os.File }{…}` | **both arms GREEN** (`ok 1.763s`) — **my comment was wrong** |
| **P2b** | fd 1 wired, fd 2 an undrained `c.StderrPipe()` | **`G-OPLOG-a` GREEN, `G-OPLOG-b` RED on fd 2 alone**, fd 1 still arriving |

**P2a is the finding of my own round.** I had written that any non-`*os.File` writer "makes exec build a
PIPE that something must then drain — which passes a descriptor check while still losing every byte."
That is false: `os/exec` builds the pipe **and drains it with its own copying goroutine**, and both arms
stay green. I had reasoned the mutation instead of measuring it, in a comment, in the same round whose
gate exists because a channel nobody measured was assumed to work. *(`docs/03`: measure the mutation,
never reason it. Comments are not evidence.)*

The comment is now the claim that survives measurement: a copy goroutine holds the child's bytes **in
superd's address space** between write and flush, so a superd that is killed takes them with it. A raw
descriptor makes the child's output independent of its supervisor's liveness — which is the entire point
of keeping a dying appliance's diagnostics (`a7dd09db`). A second pass (`66229893`) then bounded the
`StderrPipe` paragraph too: it had carried one clause past the evidence — *"the child wedges once the
buffer fills"* — which I did **not** measure, because the probe writes one short line far below the pipe
buffer. It now says where the measurement stopped.

**P2b is `CONTRACT.md` §6's predicted mutant, confirmed live before the reviewer writes it.** It is the
one that shows why the descriptor and the delivery had to be two gates: the descriptor arm cannot see it.
Handing this over rather than leaving it to be re-derived.

## 4. The one decision I made, and why it is not the cheap one

`CONTRACT.md` §5 accepts three sinks — a run-dir file, the daemon's own stream, a UI channel — and
declines to choose, because the choice is `docs/00` line 110's reading and that is Dave's.

**I chose the run-dir file, and the other obvious option is a trap the contract names.** Forwarding the
child's output into superd's OWN stream is fewer lines and turns both arms green. I read the committed
plist rather than trusting the contract's claim:

```
packaging/launchagents/com.superconductor.superd.plist  — no StandardErrorPath, no StandardOutPath
```

So under launchd superd's own fd 2 is the null device too, and forwarding there **moves the discard one
process up rather than ending it**: green gate, same lost bytes. A file the daemon owns is the only one of
the three accepted sinks that survives the shipped launcher.

**And the dev path cannot mask it, because the dev path does not use the supervisor.** `scripts/run.sh`
contains **zero** references to `superd`; line 151 launches `scd` **directly**, with a shell redirect
(`> "${root}/.run/scd.log" 2>&1`). So the supervised topology — superd spawning scd — is reachable only
under launchd, where the plist supplies nothing. That is a sharper statement of the row's *"why it
survived"*: it is not merely that the dev path redirects, it is that **the dev path never spawns the child
whose descriptor is the defect.** Every hand-run in this project's history bypassed the code being fixed.

**This does not close property 2.** A green here means the supervisor no longer discards. It does **not**
mean the operator now receives — see `H-b49-3`.

## 5. Commands I ran

```sh
go test -tags gate -count=1 -p 1 ./gates/operator-log/          # before: FAIL 24.244s / after: ok 2.078s
go test -tags gate -count=1 -p 1 -v ./gates/operator-log/       # the delivery sites, named
go test -tags gate -count=1 -p 1 ./gates/superd/ ./gates/superd-deploy/
go test -tags gate -count=1 -run TestG06 ./gates/D0/           # H-b49-1: RED at HEAD, not mine
gofmt -e -l cmd/superd/main.go   # (empty — `gofmt -l` alone exits 0 either way)
go vet ./cmd/superd/ && go build ./...

# the perturbations, ISOLATED — a clone pinned to 66229893, immune to the exam's tracked-file restore
git clone -q . /tmp/b49-verify && cd /tmp/b49-verify && git checkout -q 66229893
#   control / P1 / P2a / P2b, each re-grepping the perturbation AFTER the run
just gates                                                      # in the clone — §6
```

## 6. Tree-wide

**Taken in the isolated clone at `66229893`, not in the live tree** — the live run had to be killed and
discarded (`H-b49-1`). Counted **by unique package**, because `grep -c '^ok '` undercounts: `--apply-all`
nests whole gate runs inside `D0`'s own output, so raw line counts include inner results.

```
go list -tags gate ./gates/...          56 packages
  ok    54
  FAIL   2
  skips / no-test / no-tests-to-run   0
  every one of the 56 accounted for (set difference of go list vs result lines is empty)
```

**Both FAILs are attributed, and neither is mine:**

| package | cause |
|---|---|
| `gates/antipattern` | **A03, still exactly 14** — the committed governance-precedes-consumer ledger. Unmoved: my change adds no exported symbol. Symbols unchanged (`Validate`, `CanCiteAs`, `Names`, `NewTool`, `Unspotlight`, … `PersistentKeyFromEphemeralForTest`). |
| `gates/D0` | **`H-b49-1`** — the leftover temp-mutant, via `G0.6` → `G0.3c`. |

**This is exactly the expected delta from the `44e76772` baseline of 54 ok / 1 FAIL (55 packages):**
`operator-log` adds one green (56 packages), and `D0` moves ok→FAIL. Nothing else moved. In particular
`gates/superd`, `gates/superd-deploy`, `gates/wire`, `gates/record-wiring` and `gates/L2.2` are all green.

## HOLES

- 🚨 **`H-b49-1` — A TEMP-MUTANT IS COMMITTED AND STILL APPLIED ON `main`, AND `gates/D0` IS RED BECAUSE OF
  IT. REVIEWER LANE.**

  `28d16c7a` *"temp-mutant g06-park-on-the-index-line.sh"* commits
  `gates/D0/mutants/g06-park-on-the-index-line.sh`'s mutation into the tracked `justfile`: line 461, a
  fabricated parked entry for `guard-wire-withholds-block`, a gate that legitimately **executes** at line
  243. It was HEAD when this round started and **the mutation is still applied at HEAD now**
  (`grep -c "guard-wire-withholds-block ->" justfile` = 1; the line is a `+` in `git show 28d16c7a`).

  **Measured before I ran anything at all:** `go test -tags gate -run TestG06 ./gates/D0/` **FAILs**,
  naming exactly that entry. A pass was interrupted between `exam_temp_commit` and its
  `git reset --soft`, and the mutation became the tree's state. **Not touched** — unwinding a mutant
  pass's history is not the builder's.

  🚨 **AND IT IS NOT ONE RED GATE — IT HAS DISABLED `D0`'s ABILITY TO CERTIFY ANY OF ITS OWN MUTANTS.**
  Measured in the isolated clone, which inherits the mutation:

  ```
  --- FAIL: TestG06_ParkedTripwiresAreGenuinelyUnreachable       (the leftover mutation, directly)
  --- FAIL: TestG03c_RunnerAppliesMutantsAndAssertsRed  (247.21s)
        G0.3c FAILED: --apply-all did not pass for gates/D0.
        MUTANT PASS FAILED: … a gate was ALREADY RED before its mutant
        (INCONCLUSIVE — it certifies nothing) …
  ```

  The cascade: the leftover mutation makes `G0.6` **permanently red** → every `D0` mutant is now measured
  against an already-red gate → `--apply-all gates/D0` returns INCONCLUSIVE → `G0.3c` reds. **This is r38's
  law — a mutant cannot be written against a RED gate — firing tree-wide, on the unit that owns the exam's
  own machinery.** For as long as this sits in `main`, `D0` certifies nothing, and `D0` is the unit that
  certifies the mutant runner itself. **Anyone baselining `just gates` must attribute both of these reds to
  this and not to their own change** — and unwinding it should be the next reviewer action, ahead of the
  ten rotted mutants, because it is what re-arms the machinery that would measure them.

  ⚠️ **AND A CORRECTION I OWE, BECAUSE I GOT THIS WRONG MID-ROUND AND ALMOST HANDED IT BACK.** On seeing
  `sh scripts/mutants.sh --apply-all gates/D0` and fresh temp-mutant commits appear *during* my session, I
  concluded that a reviewer pass was running concurrently with this builder pass and wrote that up as a
  loop-architecture defect. **That was wrong.** `just gates` is `go test ./gates/...`, `gates/D0` owns the
  exam's own machinery, and its tests **invoke `scripts/mutants.sh` directly** (`g03_mutant_runner_test.go`
  and six siblings). `mutants.sh` commits a temp-mutant per mutation (`exam_temp_commit`, line 88) and
  restores tracked paths afterwards. **So those processes and those commits — `8be82886`, `ead2123e` —
  were my own `just gates` run.** There is no competing agent; `drive.sh` is the driver hosting this loop.

  The real lesson is the one already written down, and I walked into it anyway: **`just gates` is not a
  read-only measurement — it commits to `main` and reverts dirty tracked files.** My uncommitted comment
  correction to `cmd/superd/main.go` was swept by *my own* run, and the follow-up `git commit` reported
  *"nothing added to commit"*. `operational-gotchas.md` says *edit tracked files only when quiescent*; I
  had read it, and I edited during my own run regardless. **The one durable addition: it is worth saying
  explicitly that the reason `just gates` mutates the tree is `gates/D0`, because "run the test suite" does
  not sound like "rewrite history".**

  Everything in §3 was re-measured in an isolated `/tmp` clone with post-run guards as a result of this,
  and that response was correct regardless of which diagnosis was right.
- **`H-b49-2` — the sink choice is mine only because §5 declined to make it, and nothing forecloses
  property 2.** If Dave's reading of `docs/00` line 110 makes the UI the sink, `target.log` becomes *a*
  copy rather than *the* copy — which is what property 2 asks for anyway (*"stderr must not be the only
  copy"*).
- **`H-b49-3` — the launcher half is still open, and it is the limitation to read before calling this
  green** (`H-oplog-2`). Neither committed plist sets `StandardErrorPath`, so superd's own fd 2 remains the
  null device under launchd. Choosing a run-dir file rather than superd's stream is what stops this fix
  being green-and-useless, but it does not close the plist half. **That is property 2/3 and Dave's.**
- **`H-b49-4` — `dropped` still reaches no wire** (`H-r43-1`, a different row). `cmd/scd`'s 26 `log.Printf`
  sites are unchanged; only the fd beneath them moved.
- **`H-b49-5` — I have added an UNBOUNDED, CHATTY sink to the run dir and there is no rotation anywhere in
  this product.** `grep -rn "rotate\|MaxSize"` over `cmd/`, `core/`, `services/`: no hits. `flight.jsonl`
  has the identical property and is frozen and accepted, so `target.log` is consistent with precedent —
  **but the precedent is not equivalent.** `flight.jsonl` grows only on repair firings, which are rare;
  `target.log` grows with *every operator interaction*, through 26 `log.Printf` sites, on an appliance
  specified to go dark for long periods. **A disk-exhaustion surface that did not exist before my change.**
  I did not invent a rotation policy: nothing gates one, retention is a scope call, and a size cap chosen
  by a builder is exactly the kind of unasked-for mechanism `docs/04` exists to catch. **Naming it because
  it is the honest cost of this fix, and it wants either a gate or an explicit "unbounded is accepted".**
- **`H-b49-6` — `/v1/status` `exercised` is not something this round can move, and I did not try.**
  `REVIEW-superd-accept.md` records A03-green and `exercised` as **two events, not one**, with `exercised`
  owned by Phase 7's runtime reachability. This is a fix inside an already-built unit, not a new
  capability, so there is no registration for it to gain. Flagging it because the loop's definition of
  done names `exercised`, and a reader could otherwise expect this round to have produced it.

## Nothing in `GATES.md` / `CONTRACT.md` looks wrong to me

`gates/operator-log/CONTRACT.md` is the cleanest gate spec I have been handed. Two things earned their
keep by being measured rather than assumed:

1. **§3's refusal to hardcode the null device's `(dev, ino)`.** The prover's `dev=200` is not this box's
   `dev=3364206962`. A frozen constant would have made this gate green-by-accident on any box where
   `/dev/null`'s dev differs — and green is the dangerous direction here.
2. **§1's insistence that `a` and `b` are two gates.** P2b measures the exact case that separates them:
   `G-OPLOG-a` GREEN over an undrained pipe while every byte is lost. One combined gate would have been
   satisfied.

The `⚠️` in `G-OPLOG-b`'s failure text — *"a green here must not be read as 'the operator now receives
it'"* — is the sentence that changed what I built. It is in the failure output, which is where a builder
actually reads it.
