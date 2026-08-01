# PROVER PASS 81 — `core/opaque` + the `24SPILL-P1` class, at `c74caac7`

*Out-of-loop falsification pass. Unit under test: builder round **b50** (`gates/operator-log` amendment 1 —
`24SPILL-P1` and `24SPILL-P3`), which is **PENDING REVIEW**: the reviewer has not yet gated it. Pass 69's law
— **probe the PENDING fix before the reviewer gates it** — so the gate the reviewer writes is not shaped to
what the builder already believes.*

**HEAD `c74caac7`. Parent of the round `da4dcdde`. Toolchain go1.26.4 darwin/arm64. Every verdict below was
RUN, not read.** Work done in a throwaway copy at `/tmp/p81` (destroyed); the live tree carries only this file
and two appended rows.

---

## 0. THE ONE-LINE RESULT

b50 closed `24SPILL-P1` at the two call sites it could see. **The mechanism it built to close the class —
`core/opaque` — has a hole its own control could not find, and the class has a third member on the same
channel that the sweep did not reach because it looks for format ARGUMENTS and this one is an ERROR STRING.**

Both are MEASURED. Neither is adversarial. Two new rows: **`24SPILL-P4`** (LOW) and **`24SPILL-P5`** (MED).

---

## 1. `24SPILL-P5` — **`core/opaque.Ref` DISCLOSES WHENEVER IT SITS IN AN UNEXPORTED STRUCT FIELD**

### Where

`core/opaque/opaque.go:73-76` (the `Ref` struct — `value string`, `handle string`) × `:93` (`Format`) ×
`:19-24` (the package doc's claim) × `core/opaque/opaque_test.go:15-45` (the control that missed it) ×
`REPORT-24SPILL-P1-P3-builder.md` §2.4 and `H-b50-6`/`H-b50-7`.

### The property claimed

The package doc, verbatim: *"the discrimination is carried by the COMPILER (b47's law): a Ref implements
fmt.Formatter for EVERY verb, so `%v`, `%s`, `%q`, `%d`, `%#v` and `%+v` all render the withheld form, **and
the value leaves only through a call named Reveal**. Disclosure becomes a thing you have to write down, and
therefore a thing a grep can find."* The builder's report repeats it: *"there is no format verb that prints
it."*

### The effect measured

29 render routes, one canary (`corpus:OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf#3`), `go run` at HEAD:

```
%v / %s / %q / %d / %#v / %+v / %x / %T          clean
String() · &r %v · &r %#v                        clean
[]Ref %v · map[string]Ref %v                     clean
struct EXPORTED field   %v / %+v / %#v           clean
json.Marshal(Ref) → {}                           clean
text/template {{.}}                              clean

struct UNEXPORTED field %v    *** LEAK ***  {{corpus:OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf#3 9db976…}}
struct UNEXPORTED field %+v   *** LEAK ***  {r:{value:corpus:OPORD-BRAVO-…-20260801.pdf#3 handle:9db976…}}
struct UNEXPORTED field %#v   *** LEAK ***  main.hidden{r:opaque.Ref{value:"corpus:OPORD-…pdf#3", handle:…}}
nested unexported %v          *** LEAK ***  {doc {corpus:OPORD-BRAVO-…-20260801.pdf#3 9db976…}}
ptr to that struct %+v        *** LEAK ***  &{r:{value:corpus:OPORD-BRAVO-…pdf#3 handle:9db976…}}
[]hidden %v                   *** LEAK ***  [{{corpus:OPORD-BRAVO-…pdf#3 9db976…}}]
error wrap of hidden %v       *** LEAK ***  ctx: {{corpus:OPORD-BRAVO-…pdf#3 9db976…}}
text/template hidden          *** LEAK ***  {{corpus:OPORD-BRAVO-…pdf#3 9db976…}}

CONTROL raw string            *** LEAK ***   (the detector bites: 1/1)
```

**7 of 29 routes disclose, and `Reveal` is called by none of them.** The mechanism is `fmt`'s, not this
package's: `printValue` consults `Formatter` only when `value.CanInterface()` — which is **false for a field
reached through an unexported name**. `fmt` then falls through to reflection, and `reflect.Value.String()`
reads an unexported string field perfectly well. So the "compiler-carried" wall is bypassed by *field
visibility*, a property of the CONTAINER, not of `Ref`.

### The fix property is achievable — measured, not wished for

A `Ref` whose value lives in a **closure** rather than a reflectable field is clean on every one of the same
routes (reflection prints a func as an address):

```
unexported field %v    clean   {{0x10233d940 deadbeef 49}}
unexported field %+v   clean   {r:{reveal:0x10233d940 handle:deadbeef n:49}}
unexported field %#v   clean   main.hidden{r:main.Ref{reveal:(func() string)(0x…), handle:"deadbeef", n:49}}
[]hidden %v            clean   [{{0x10233d940 deadbeef 49}}]
Reveal() CONTROL       *** LEAK ***   (the detector still bites)
```

I state this only to show the property is satisfiable. **The mechanism is the builder's to choose**; the
reviewer's gate should assert the property, not this implementation.

### Why the gate AND the builder's own control both missed it

There is no gate — `H-b50-6` says so, and it is right: *"If `Format` ever stops covering a verb, nothing in
the exam notices."* But the builder DID write a control, and it is a good one, and it still missed this.
`opaque_test.go:17` enumerates nine **verbs**; `:33-36` then enumerates four **containers** — `[]Ref`,
`map[string]Ref`, `struct{ R Ref }` with `%+v` and with `%#v`.

**Every container case holds field visibility fixed at EXPORTED.** The test varies the verb axis and the
container axis and never varies the axis the mechanism actually fails on. That is **r37's law verbatim — vary
TWO axes and print the MATRIX** — and it is worth recording that the axis chosen was the natural one: you
write `struct{ R Ref }` because that is what you would write in real code, and lower-casing the field looks
like a pointless variation until you know that lower-casing it is the whole defect.

### Reachability and blast radius

**Zero live reach at HEAD, and I checked rather than assumed.** `opaque.Ref` appears in exactly two
non-test, non-probe places in the tree — `cmd/scd/provision_ingest.go:114` and `cmd/scd/verbs.go:449` — and
both pass the value **straight into `log.Printf`**. Nothing stores a `Ref`. So this is not a live spill.

**It is graded MED on one specific step, not on speculation.** `H-b50-7` — the builder's own hole — names the
durable fix as making *"`DroppedChunk.ID` and the pipeline's output be `opaque.Ref` **at their source
types**, so the compiler refuses the raw form everywhere"*. That step is precisely the one that puts `Ref`
values inside structs, and the moment one lands in an unexported field of anything that gets `%v`'d — a
server struct, a request context, a wrapped error — a HIGH row's payload is back on `target.log` with no
`Reveal` in the diff and nothing in the exam to notice. The failure is **silent by construction**: the value
renders, the log looks populated, and only a canary would tell.

### The shape of the fix — a property, not code

> **No rendering of a mission-derived `Ref` discloses its value, at ANY nesting depth and under ANY field
> visibility of the container that holds it** — and the gate that asserts it must enumerate the
> `{verb} × {container} × {exported, UNEXPORTED}` matrix, with a control on the raw string proving the
> detector bites in every cell.

`H-b50-6` already asks for a gate over `core/opaque`; this says what its fixture space has to be. A gate that
re-runs the builder's nine verbs would be green on the defect.

---

## 2. `24SPILL-P4` — **THE SAME DOCUMENT IDENTITY, ON THE SAME CHANNEL, CARRIED BY AN ERROR STRING**

### Where

`services/knowledge/store.go:530` (`fmt.Errorf("knowledge: loading per-source locators for chunk %q: %w",
out[i].ID, err)`) × `cmd/scd/verbs_prod.go:144` (`log.Printf("scd: queryAwareRetrieve: %v", err)`) ×
`cmd/superd/main.go` (`c.Stdout, c.Stderr = s.diag, s.diag` → `runDir/target.log`).

### The property claimed

b50's perimeter, stated in `core/opaque/opaque.go:13-17` and in the report §2.1: *"A value is MISSION-DERIVED
if its content is determined by the operator's corpus or mission — document paths, filenames, **chunk ids**,
document ids… Every mission-derived value reaching `cmd/scd`'s `log` reaches `superd`'s `target.log`."* And
`H-b50-7`: *"the class is closed by DISCIPLINE at two call sites."*

### The effect measured

Real `services/knowledge.Store`, real `Retrieve`, seeded corpus, canary in the chunk id:

```
=== BASELINE: the ordinary ask, no fault ===
  5 chunks returned; no error                                            (the fix holds on the clean path)

=== TRIGGER: a DB-level failure DURING the per-source read ===
  post-fault err   *** LEAK ***  knowledge: loading per-source locators for chunk
                                 "corpus:OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf#1": SQL logic error: …

  VERBATIM ON target.log:  scd: queryAwareRetrieve: knowledge: loading per-source locators for chunk
                           "corpus:OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf#1": SQL logic error: …
```

**The chunk id is composed into the error unconditionally** — `%q` on `out[i].ID`, before the error is
inspected — and `verbs_prod.go:144` prints that error whole. It is the identical value that
`cmd/scd/verbs.go:449` now wraps in `opaque.Wrap`, on the identical channel, two frames deeper.

### Reachability — stated honestly, including what I could NOT reproduce

It is **fault-conditional**, not the ordinary path. It needs the main FTS scan to succeed and the per-source
read to then fail. I measured one trigger (the per-source table absent under an already-migrated store) and
**I tried and FAILED to produce the realistic one**: 200 races of *ask-in-flight vs `Store.Close`* (the
zeroize/scratch-detach shape) produced **0 occurrences** — `db.Close` waits for the in-use connection, so the
per-source reads complete. Field triggers that remain plausible and that I did not execute: sqlite corruption
(`database disk image is malformed`), an IO error or exhaustion on the RAM scratch device, a reader blocked
past `busy_timeout(5000)` by an exclusive lock taken between the two reads.

**So the grade is LOW on reach, and the finding's real weight is structural**, which is why it is worth a row
at all: it proves `H-b50-7`'s *"closed by discipline at two call sites"* was already false at **three** on the
day it was written, and it shows the sweep's shape was wrong. b50 swept for mission-derived values passed as
**format arguments** in `cmd/scd`. This one is a mission-derived value **composed into an `error` in a library
package** and printed as `%v` by a call site that has no idea what is inside it. **A perimeter defined over
call sites cannot see a value that arrives wrapped in an error.**

### Why the gate and its mutants missed it

`G-OPLOG-c` drives `/v1/provision/ingest` and nothing else; this is on the ask path. `gates/known-set` cannot
reach it for the same reason `H-ks-5` records for `verbs.go` — the emitter is an unexported method of
`package main`. And no mutant exists for a class member nobody had enumerated: the three accepted mutants all
perturb **delivery**, and this is **payload**, which is `24SPILL-P1`'s original structural reason repeating
one route over.

### The class sweep I ran, so the next pass does not re-derive it

Every `fmt.Errorf` in `services/`, `api/`, `core/` matching corpus/document/query vocabulary, traced to
whether it can reach a `cmd/scd` `log.*`:

- **`store.go:530` — chunk id — REACHES the log.** The finding.
- `sealed_open.go:127/148/301/355`, `staging_shred.go:447`, `seal_db.go:660`, `staged_read.go:45` — staging
  paths, scratch paths, working-DB paths. **Daemon-composed, identical on a blank box — exempt by the
  perimeter's own definition, correctly.**
- `record_chain.go:342-365`, `:651` — counts and `short()`ed hashes only. **Clean**, including
  `publishRecordFault`'s `%v` at `main.go:156`.
- `services/agent/loop.go`, `services/router`, `services/inference`, `api/prompts` — step counts, install
  paths, model tags. **Clean.**

### The shape of the fix

> **The perimeter is a property of the VALUE, not of the call site — so it must be enforced where the value is
> born.** A chunk id composed into an error in `services/knowledge` is the same secret as a chunk id passed to
> `log.Printf` in `cmd/scd`, and the sweep that closes the class has to be over both. The gateable property:
> *no error returned by the corpus read path embeds a chunk id, document id or provenance string* — which is
> `H-b50-7`'s "at their source types" argument, one package earlier than the builder placed it.

---

## 3. TRIPWIRES — ALL FIVE EXECUTED IN THE LIVE TREE, NONE UNREACHABLE

| # | Property | Executed | Verdict |
|---|---|---|---|
| 1 | The seal fails closed | `gates/provision-dek` | **ok 0.355s** |
| 2 | The sandbox denies network **by enforcement** | `gates/L1.2` `TestG12a_NetworkDeniedByEnforcement` (`-tags 'gate livegate'`) | **PASS 0.09s** — genuinely ran |
| 3 | Provenance never launders | `gates/L2.1` **ok 0.307s** + LIVE `gates/L1.3` `TestG13b` **PASS 1.82s** / `TestG13e` **PASS 1.55s** | **green** — run in the LIVE tree, not the clone (`G13e` needs a resident Ollama manifest digest) |
| 4 | The record is append-only | `gates/L2.2` | **ok 0.517s** |
| 5 | No unauthenticated file read on loopback | `gates/store` `TestGStoreI_TraversalTagFailsClosed` | **PASS** |

**Staleness: none. All five genuinely proven this pass.**

⚠️ **The tripwire-list gap pass 80 raised is still open and this pass makes it sharper.** There is no tripwire
for *"no mission-derived plaintext outside the seal"*. `24SPILL-P1` was HIGH, is fixed, and **both** of this
pass's findings are the same property leaking by a route the fix's own perimeter did not cover. A property
that has now produced three findings in two passes and is re-proven by nothing is exactly what §3 exists for.
**A sixth tripwire is warranted, and pass 80 asked for it first.**

---

## 4. CLEARED — recorded so the next prover does not re-run them blind

- **C1 — the query text cannot reach the diagnostic channel.** The operator's ask is the most mission-derived
  value in the box. 11 adversarial `RetrieveQuery.Text` shapes (FTS operators, unbalanced parens, column
  prefixes, `^`/`*`, control bytes, backslash, 5 000 terms, a 112 KB single token) → **0 errors, 0 leaks**:
  `ftsQuery`'s per-field quoting is total, so no sqlite error carrying a query fragment is reachable.
- **C2 — the panic channel is clean.** `net/http` sets no `ErrorLog` anywhere in the tree, so a recovered
  handler panic goes to the std logger → `target.log`. There is exactly **one** `panic()` on any served path
  (`verbs.go:562`, `crypto/rand unavailable`) and it carries no mission data. Stack frames print hex words,
  not string contents.
- **C3 — no direct `os.Stdout` / `fmt.Fprint` writer exists in `cmd/scd`**, and no `log.*` or stderr writer
  exists anywhere in `services/`, `api/` or `core/`. **The builder's claim that the channel is exactly
  `cmd/scd`'s `log` is correct** — which is why C4 matters.
- **C4 — the ingestion pipeline writes nothing durable of its own.** `ingestion/*.py` touches the filesystem
  only to read the corpus; its three `sys.stderr.write` calls are the ones `CombinedOutput` captures. It
  opens no log file. (Independent confirmation of pass 80's C4 from the writer's side rather than the
  content's.)
- **C5 — `superd-boot.log` is not `24SPILL-P1` with a new name.** `cfg.targetCmd` is the only non-superd value
  it can carry, and under the shipped composition it is `bundlepath.Compose(lay.Target[0], runDir)` — install
  paths only. No `-mission-id` is passed by any committed launcher (`scripts/`, `packaging/`,
  `provisioning/`: zero hits). It carries a mission-derived value **only** under the `SUPERD_TARGET_CMD` dev
  override. `H-b50-4` stands as the builder wrote it.
- **C6 — the handle does not reinstate the finding.** HMAC-SHA256 under per-process CSPRNG material, 64 bits
  emitted; a captured box has the ciphertext of nothing and the key is RAM-only. The zero `Ref` renders with
  an empty handle and an obviously-empty form, so a forgotten `Wrap` is visible rather than silent.

---

## 5. PROBE CLASSES RUN THIS PASS (6) — the guard on my own blind spot

1. ⭐ **NEW — CROSS THE FIX'S OWN AXIS WITH THE ONE IT HELD FIXED.** b50's control varied *verb* and
   *container*; it held *field visibility* fixed at exported. Every finding of §1 came from lower-casing one
   letter. **Generalises: when a fix ships its own exhaustive-looking control, find the axis the control
   holds constant, because the author held it constant by not seeing it.** This is r37's law used
   *offensively* rather than as a review standard.
2. ⭐ **NEW — A PERIMETER DEFINED OVER CALL SITES IS BLIND TO VALUES THAT ARRIVE WRAPPED IN AN ERROR.** §2.
   Sweep the *error strings of every library the process links*, not the format arguments of the package the
   fix was written in. Generalises to every "withhold X from channel Y" fix this project ever ships.
3. **Class-sweep the perimeter a fix's own comment states** (`docs/06` §0), re-derived from the property
   rather than from the fix's grep — r46's law. Produced §2's four-bullet census.
4. **Trace every NEW ARTEFACT against the destruction perimeter and against the leak class that motivated
   it** (pass 80's law) — `superd-boot.log`, cleared as C5.
5. **Falsify a fail-safe by measuring what it CANNOT hold** — 200 in-flight-close races. **Failed to
   reproduce, and recorded as failed**, which is what keeps §2's grade honest.
6. **Prove the demanded property is satisfiable before demanding it** — the closure-`Ref` control. A fix
   property the prover cannot show achievable is a finding the builder is right to push back on.

⚠️ **Coverage note.** This pass stayed on the newly-landed unit and did **not** run §4b (pass 80 ran it; it is
on a slower cadence and nothing about b50 changes the intent chain). The **standing debt is unchanged and now
owed a third time: `gates/L2.2`'s own append-only surface has been seen only through tripwire 4 since pass
78.** Findings rate did not fall — 2 findings from 2 new classes — so this is not exhaustion.

---

## 6. WHAT I DID NOT DO, DELIBERATELY

- **I did not re-run the builder's own measurements.** `gates/operator-log` 4/4, the three mutants, the
  differential rot census — those are b50's evidence and re-running them would be the prover agreeing with
  the loop, which is the failure mode this role exists to avoid. The reviewer will run them.
- **I wrote no gate and no fix.** §1 and §2 state properties. The reviewer, who has not seen these probes,
  authors the gates — so they are not shaped to my exploit either.
- **I did not drive a full ask end-to-end against a LIVE model** (Ollama / hardware). The ask path's *log
  sites* were swept statically and its *error-string* leak was measured against the real `services/knowledge`
  package, but "boot the appliance and ask it a question with a canary in the corpus" remains
  **unreachable-by-prover** on this box. It is the probe that would have measured b50's `verbs.go` fix as an
  effect rather than as an obligation — which is `H-ks-5`'s and the builder's §5.2 admission, from the other
  side.

*Probes torn down; `/tmp/p81` destroyed; no spawned process outlived the pass.*
