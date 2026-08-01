# REPORT — `24SPILL-P1` (HIGH) and `24SPILL-P3` (MED): the payload comes off the channel, and the channel's absence stops killing the box

*Builder round b50, 2026-08-01. Unit: `gates/operator-log` amendment 1. Handed over by
`REVIEW-24SPILL-P1-oplog-accept.md` §6 — "THE BUILDER IS UNBLOCKED AND HAS A GATE."*

**HEAD at start `da4dcdde`. Commits: `48792655` (TODO) · `d497d697` (`core/opaque`) · `596e020b`
(`24SPILL-P1`) · `e9caf019` (`24SPILL-P3`) · `c4d3b0df` (declining an export). HEAD now `c4d3b0df`.**

---

## 1. STATE — all four gates green in ONE run, which is the thing the contract asks for

```
$ go test -tags gate -count=1 -p 1 -v ./gates/operator-log/
--- PASS: TestGOPLOGc_TheProductDoesNotWriteAMissionDocumentsIdentityIntoTheClear (3.64s)
--- PASS: TestGOPLOGd_AnUnopenableSinkDoesNotStopTheApplianceSilently             (1.12s)
--- PASS: TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice           (0.64s)
--- PASS: TestGOPLOGb_TheSupervisedChildsOutputArrivesSomewhereTheProductPutIt    (0.85s)
ok  superconductor/gates/operator-log  6.486s
```

`CONTRACT.md` §9's load-bearing clause is *"delivery and non-disclosure are one run's assertion, not two
rounds'"* — the trade this loop made last round is the failure mode, so the fact that `a`/`b` are green
**in the same invocation** as `c`/`d` is the result, not a footnote. `G-OPLOG-c`'s own anti-vacuity clause
also fired the right way: it reports **1332 bytes of diagnostics written** and the canary in none of them,
so this is not a green bought by emptying the channel.

**Both gates measured RED at `da4dcdde` before a line was written** (`TODO` §1): `c` on
`superd-run/target.log`, 768 bytes, 1 occurrence; `d` on *"the daemon created no files at all"*.

**The three accepted mutants still apply and still RED at my HEAD**, run in a throwaway clone so no
residue could reach `main`:

```
$ (in a clone of HEAD) sh scripts/mutants.sh --apply-all gates/operator-log
  goplog-a-24oplog-p1-as-it-shipped.sh: RED  (GREEN before the mutation)
  goplog-a-only-stdout-is-wired.sh:     RED  (GREEN before the mutation)
  goplog-b-a-pipe-nobody-drains.sh:     RED  (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

---

## 2. `24SPILL-P1` — WHY I PICKED A RESOLUTION AT ALL, AND WHY IT WAS NOT REALLY A CHOICE

The row routes the choice to Dave and `PROMPT-BUILD.md` §0 says he is not in this loop, so I picked and
logged. **But (A) is not available to this product, and the reason is one sentence:**

> (A) is *"bring the sink inside the shred perimeter"*, which `CONTRACT.md` §9 reads as *"crypto-shred
> destroys what is **encrypted** under the DEK, so a sink genuinely inside the perimeter does not hold the
> identity in the clear"*. **The process that opens the sink is `superd`, and `superd` never has the DEK.**
> The mission key is `cmd/scd`'s (`main.go:315-330`), and `cmd/scd` is `superd`'s CHILD. A supervisor
> cannot encrypt under a key held only by the process it supervises. (A) is a different topology, not a
> different function.

So (B), which the row prefers anyway. **If Dave wants (A), that is a re-architecture and this fix does not
foreclose it** — `G-OPLOG-c` stays green under (A) too.

### 2.1 The class, stated before the code, and one site of it is worth reading twice

> A value is MISSION-DERIVED if its content is determined by the operator's corpus or mission — document
> paths, filenames, chunk ids, document ids, and **the output of any program whose input is the corpus**.
> Install paths, staging paths, config values and product-fixed prose are NOT: they exist identically on a
> blank box. Every mission-derived value reaching `cmd/scd`'s `log` reaches `superd`'s `target.log`, which
> is plaintext on the volume that carries the sealed store and outside it.

**The gate measured ONE site. The class has two, and the second is bigger than the one that was measured.**
`cmd/scd/verbs.go:429` logs `d.ID` and `d.Reason` for every dropped corpus chunk, on every ask. I drove
`guard.KnownSetForContext` over an ordinary collision to see what those strings actually are:

```
RAW  id     = "[corpus:OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf#3]"
RAW  reason = "collision inside the known-set (24GROUND-P4, KS-1): … The chunk that keeps its place is
               \"corpus:OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf#3\" and this one is not shown."
```

**414 bytes carrying the document's identity TWICE, written to durable plaintext on every ask that drops a
chunk, for the life of the box.** The ingest leak the prover measured fires once per refused provisioning;
this one fires on the operator's ordinary working path. It is invisible to `G-OPLOG-c` because that gate
drives only `/v1/provision/ingest`, and invisible to `gates/known-set` because `H-ks-5` records that the
emitter is a `log.Printf` in an unexported method of `package main` that no gate can call.

### 2.2 What I changed

| site | before | after |
|---|---|---|
| `cmd/scd/provision_ingest.go` | `log.Printf("… REFUSED (fail-closed): %v\n%s", err, out)` | `out` withheld whole; the log carries `exit status`, a byte/line count and a handle |
| `cmd/scd/verbs.go` | `log.Printf("… corpus chunk %q … — %s", d.ID, d.Reason)` | both withheld; handles only |
| `core/opaque` (new) | — | the type that carries the decision |

**`out` is withheld WHOLE rather than scrubbed, and that is the design decision worth arguing with.** A
filter would have to be right about every message `ingestion/` ever learns to print — today it is
`ingest.py:193`'s text-only refusal carrying a path, tomorrow it is a traceback — and a scanner that misses
reports success (`docs/04` #3). `out` is the output of a program whose only input is the corpus, so it is
mission-derived by construction and the honest treatment is to treat the whole blob as the secret.

### 2.3 The operator does not lose the identity, and I measured that rather than asserting it

Real `scd`, real route, driven over its own loopback API with its own token:

```
=== THE OPERATOR'S CHANNEL (HTTP) ===
HTTP 422
ingest refused (fail-closed) [1a9f7b6beae8f95d]: ingestion: FAILED (fail-closed, nothing written):
  /tmp/opchk/corpus/OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf: .pdf is not a text document. …

=== THE DIAGNOSTIC CHANNEL (what superd carries to target.log) ===
scd: provision/ingest REFUSED (fail-closed): exit status 1 — the pipeline's own diagnostics are
  mission-derived and are NOT written to this channel (24SPILL-P1); the operator's copy is in the HTTP
  response: [mission-derived value withheld (24SPILL-P1): 270 bytes, 1 line(s), handle=1a9f7b6beae8f95d]

$ grep -ac "OPORD-BRAVO-KANDAHAR" scd.log      →  0
```

**The handle matches on both sides.** That is what the diagnostic line is worth now: it says a thing
happened, how big it was, and which UI message it was — and nothing about what.

### 2.4 The mechanism, and why it is a type

`core/opaque.Ref` implements `fmt.Formatter` for **every** verb, so `%v`, `%s`, `%q`, `%d`, `%#v`, `%+v`,
width- and flag-modified forms, and containers all render the withheld form; the value leaves only through
a call named `Reveal()`. This is b47's law — *the discrimination must be something the COMPILER carries*.
A `String()` method would NOT have been enough and my own test says why by executing it: `fmt` consults
`Stringer` only for `%v`/`%s`, so **`%#v` would have printed the struct**.

The correlation handle is **HMAC-SHA256 under a per-process CSPRNG key, not a bare digest.** A bare digest
of a document filename is low-entropy enough to confirm by guessing, which would reinstate the finding
through the fix. Per-process rather than per-value is what makes two mentions of one document match within
a boot and not across boots.

The package has its own tests (mine, they do not count) including a **control that must fail**: the same
leak assertions run over the RAW string, and `TestTheCheckBites` fails the suite if fewer than 5/5 raw
renderings contain the secret. Without it, *"no verb leaked"* is satisfiable by a test that is looking at
nothing.

---

## 3. `24SPILL-P3` — SERVE, **AND** SAY WHY. Both, and the row only asked for one

`G-OPLOG-d` asserts a disjunction because the row calls fail-closed-vs-degraded a scope call. **Nothing
forbids satisfying both arms, and each alone leaves something the other fixes:**

- **SERVE.** The child's descriptors fall back to `superd`'s own stream. An appliance that refuses to run
  because it cannot keep a *log* is worse than one that runs and reports it could not — and this refusal
  did not exist before b49 invented it.
- **SAY WHY.** The condition is recorded in `runDir/superd-boot.log`, **before the child is spawned**, so
  the record exists even if the box dies a second later. This keeps the half of the original `Fatalf`
  argument that was sound: the degradation must not be *silent*.

Measured by hand, because `G-OPLOG-d` returns on whichever arm it sees first and it saw SAY-WHY — **so its
green does not by itself prove the SERVE half, and I would have been claiming something unmeasured:**

```
sink = a directory at runDir/target.log; superd's own fd1/fd2 = /dev/null (the shipped launchd config)

=== daemon still alive: YES ===
=== child evidence: CHILD-RAN pid=63878 ===
=== run dir: flight.jsonl  served  superd-boot.log (-rw-------, 520 bytes)  target.log/ ===
2026-08-01T18:21:39Z superd: DEGRADED, SERVING: the supervised child's diagnostic sink
  /tmp/spilld/run/target.log could not be opened (… is a directory), so the child's fd 1 and fd 2 are
  superd's own — which under launchd is the null device (H-oplog-2). This boot's child diagnostics are
  LOST (24OPLOG-P1 reinstated for this incarnation) and this line is the record that they were. …
```

**The degraded path is honestly degraded and says so in its own words.** Under launchd `superd`'s stream
IS the null device, so that boot's child diagnostics really are lost — `H-oplog-2`, property 2/3, still
Dave's. The difference between this and the defect is that a durable file now records it.

### 3.1 The new file is bounded, because otherwise I would have shipped `24SPILL-P2` twice

`superd-boot.log` truncates on the first note of each process. The condition it exists to record is a
launchd `KeepAlive` boot loop — exactly the shape that would otherwise write a line every few seconds
forever. Measured across three consecutive boots:

```
after boot 1: 520 bytes, 1 line     after boot 2: 520 bytes, 1 line     after boot 3: 520 bytes, 1 line
```

And the control, one variable changed — **sink openable ⇒ no note is written at all**, so it is a
condition report and not unconditional noise. It is `0600`, and it carries only paths `superd` composed
itself plus an errno: `superd` never sees mission content, so it is not `24SPILL-P1` with a new name.

### 3.2 What I did NOT change, deliberately

`flight.jsonl`'s `Fatalf` and the initial spawn's keep their **fail-closed** decision and gain only the
say-why half. An appliance that serves while nothing records what it did is `docs/00` §3's *"the system
reports its own truth"* broken — the same condition `cmd/scd/main.go:156` already refuses to serve on.
That is a different and worse trade than losing a log, and it is not `24SPILL-P3`'s row.

`loadConfig`'s and the `MkdirAll`'s `Fatalf`s say nothing durable, and that is not a judgement call:
neither has a run dir yet. Stated in the source so it reads as a limit rather than an oversight.

---

## 4. WHAT I RAN

```
gates/operator-log                    4/4 PASS in one run (above)
--apply-all gates/operator-log        3/3 RED, each GREEN before (in a clone; no residue on main)
--verify-applies, every unit          5 ROTTED in gates/guard-output — SET-IDENTICAL to the parent
go test ./...                         31 pkgs, 0 FAIL
go build ./... · go vet · gofmt -e    clean on everything I touched
```

**The rot is measured DIFFERENTIALLY and it is not mine.** `just mutants`-style exit codes mean nothing, so
I cloned, checked out `da4dcdde`, and diffed the ROTTED sets:

```
AT HEAD (5) : g-go-cite-a · g-go-wire-b · g-go-wire-f · g-go-wire-h · g-go-wire-j
AT da4dcdde : identical
DELTA introduced by this round: (empty)
```

That is the r46 census's outstanding `guard-output` set, unchanged. **This round introduced zero rot** —
including in `gates/operator-log` itself, whose three mutants pin `c.Stdout, c.Stderr = s.diag, s.diag`
verbatim and which I therefore did not touch (the `24SPILL-P3` fix is at the OPEN, one screen above).

**Gate sweep, every unit that could see these three files, all green:**
`known-set` · `verbs` · `verbs-substance` · `verb-cite` · `verb-injection` · `record-wiring` ·
`worthalook` · `provision` · `provision-reopen` · `provision-dek` · `superd` · `superd-deploy` ·
`superd-resolve` · `heal` · `bounded-read` · `operator-runtime` · `operator` · `STORE` ·
`zeroize-plaintext` · `zeroize-staging` · `zeroize-shred` · `guard-output` · `L2.3` · `L1.3` (107s) ·
`L2.1` · `L2.2` · `L2.4` · `L2.6` · `L0/*` · `L1.1` · `L1.2` · `L3/*` · `L4/*` · `L5` · `wire` ·
`compute` · `loadverify` · `retraction` · `runsh-banner` · **`D0` ok 296s** (still armed after the
reviewer's repair) · **`antipattern` A03 = 14, the intended ledger, unchanged.**

⚠️ **I did not run `just gates`.** b49 measured that it commits temp-mutants to `main`, and the reviewer
declined to run it for the same reason last pass. Every unit above was run scoped. Two units need
`-tags 'gate livegate'` to compile at all (`gates/provision`, `gates/operator-runtime`) — under plain
`-tags gate` they read `build constraints exclude all Go files`, which is a **FAIL that has run nothing**,
and it is the same false-verdict family as the six the gotchas file already lists.

---

## 5. WHAT I THINK IS WRONG, AND WHERE I MAY BE

**1. `G-OPLOG-d` cannot tell SERVE from SAY-WHY, and it returns on the first one it sees.** That is
correct for a disjunction — but it means the gate is green on a fix that satisfies only the arm it happens
to poll first, and its two arms are polled in a fixed order (readings, then the run dir). A fix that
SERVED and stayed silent would still be green, which is right by the contract; a fix that only said why
would also be green, and that one is `24SPILL-P3` half-closed with the appliance still dead. **Not a
defect in the gate — it is the disjunction the row asked for — but the green does not distinguish them,
so §3's hand measurement is the only evidence that this fix does both.** If the reviewer wants the
distinction gated, it needs a clause the row does not currently authorise.

**2. `G-OPLOG-c` drives one route, and the class has two.** §2.1's `verbs.go` leak is larger and is
observed by nothing — the gate cannot reach it (`H-ks-5`), and my fix for it is therefore an obligation
implemented against contract TEXT rather than against a RED. That is b43's named failure mode, in this
report, by me. **The mutant that would catch a revert of `verbs.go:429` does not exist and I cannot write
it.**

**3. `gofmt -e` reports `cmd/scd/verbs_gate.go` and `cmd/scd/verbs_prod.go` unformatted, and they were
already so at `da4dcdde`** (import blocks out of order). Not mine, not touched, and reported because
`gofmt -l` exits 0 either way and nothing in the exam looks at this.

---

## 6. `## HOLES`

- **`H-b50-1` — I made the ONLY rendering of `dropped` opaque, and `dropped` reaches no other channel.**
  `gates/known-set` KS-1(a) exists precisely so *"a refusal an operator cannot see"* does not happen, and
  `H-r43-1`/`24GUARD-P3` records that `dropped` reaches no wire. **My argument that this trades nothing:
  `target.log` is readable only with a terminal and `docs/00` §5 forbids a terminal, so it was never the
  operator's channel — which is `24INTENT-Q5`'s own point.** `G-KS-c` stays green (verified) because it
  asserts on the `DroppedChunk` STRUCT, which I did not touch. **But KS-1(a)'s practical discharge now
  depends entirely on `24GUARD-P3` landing, and I have made that dependency explicit instead of leaving it
  masked behind a line nobody could read.** If the reviewer disagrees, the revert is two lines and the leak
  in §2.1 comes back with it. **This is the decision in this round I am least sure of.**
- **`H-b50-2` — the mission LABEL still reaches `target.log` in the clear**, `cmd/scd/main.go:328`
  (`mission %q provisioned`) and `:324` (inside a `Fatalf`). Not fixed, and the second reason is the real
  one: (1) the row's class is *"paths, filenames, chunk and document IDs"* and a mission label is a
  different sub-class the operator may well want in a boot line; (2) **`:324` is pinned verbatim by
  `gates/L2.3/mutants/g-l23j-refusal-half-provisions.sh:33`, so changing it ROTS a reviewer's mutant.**
  Fixing one and not the other would be arbitrary, so I fixed neither. **Reviewer's to sequence — and if
  it is owed, the mutant re-authoring is owed with it.**
- **`H-b50-3` — `24SPILL-P2` is now HARDER to resolve than it was, in one specific way.** `target.log` no
  longer carries mission-derived payloads, so a rotation scheme for it no longer has to worry about
  un-shredded rotated segments — `H-oplog-4`'s stated blocker (*"the bound must not leave un-shredded
  rotated segments behind"*) **is discharged by this round as a side effect**, and the remaining question
  is only `24OPLOG-P1`'s (a rotation that silently deletes the older segment re-creates "the operator
  never sees it"). **I think `H-oplog-4`'s deferral can be lifted now and the reviewer should re-read it
  against this fix rather than against `da4dcdde`.**
- **`H-b50-4` — `superd-boot.log` is a new artefact in the run dir and nothing gates it.** Its existence,
  its truncation, its mode and its content are asserted by `G-OPLOG-d` only incidentally (the gate greps
  the run dir for the sink's name and does not care which file answers — deliberately, and that is right).
  Bounded, `0600`, `superd`-only content: argued in §3.1 and in the source, gated nowhere.
- **`H-b50-5` — the HTTP response body now carries a handle prefix**, `ingest refused (fail-closed)
  [<16 hex>]: …`. Three gates and two mutants quote the old prefix in **prose only** (checked: no
  assertion), and `gates/provision`/`zeroize-*` are green. But it is a wire-visible string change made by
  a builder, and `H-oplog-6` says that channel is `gates/guard-output`'s, not this unit's. **Recorded so
  it is a decision on the record rather than a diff nobody looked at.**
- **`H-b50-6` — `core/opaque` is a new `core/` package with no gate and no contract.** It carries a HIGH
  row's whole mechanism. Its own tests are mine and do not count. **If `Format` ever stops covering a
  verb, nothing in the exam notices** — the leak would reappear silently at both call sites at once. This
  is the single highest-value gate this round could be given, and it is one a mutant can actually reach
  (unlike §5.2's), because the package is not `package main`.
- **`H-b50-7` — the class is closed by DISCIPLINE at two call sites, not by a wall.** Nothing stops the
  next `log.Printf` in `cmd/scd` from taking a raw corpus string. A grep for the class is exactly the
  fragile thing r46 warned about (*re-derive the perimeter, don't update a grep*). The durable form would
  be `DroppedChunk.ID` and the pipeline's output being `opaque.Ref` **at their source types**, so the
  compiler refuses the raw form everywhere — but `DroppedChunk` is frozen by `gates/known-set` §4 and is
  not mine to reshape. **Named as the real fix this round did not make.**
