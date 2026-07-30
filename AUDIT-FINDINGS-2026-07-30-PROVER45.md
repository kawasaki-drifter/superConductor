# PROVER PASS 45 — 2026-07-30 — HEAD `aafa0190`

Base for comparison: pass 44 at `0fad42d6`. Delta: `16d7db7b`…`aafa0190` — the reviewer's gate-first round
(`gates/bounded-read` as a new unit, `G-STG-t`/`G-STG-v`, `G-GO-cite-a/b`, `G0.3b`'s real-mutation fixture)
and the builder's fix round `ce3dc504` (`core/artefact.ReadWhole` as BR-3's ONE HOME over 10 sites;
obligation 16's `io.LimitReader`; obligation 15's replaced-staging-directory refusal; BR-4's panic defer).

All work done in a throwaway `git clone` at `/tmp/p45`. Probes torn down; one RAM scratch volume that a
probe caused the product to leak was detached by hand (see finding 1).

---

## Finding 1 — `24COST-P4` (HIGH): the ONE HOME's first refusal is UNREACHABLE for the one entry type it was written for, and the read HANGS instead

**Where.** `core/artefact/read.go:85` (`f, err := os.Open(path)`) × `:96-101` (the `!fi.Mode().IsRegular()`
refusal) × `:58-61` (the doc paragraph that justifies it) × all ten `ReadWhole` call sites × the contrast at
`services/knowledge/staging_links_unix.go:29` (`destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK`).

**The property claimed.** `read.go:58-61`, defence 1 of four, in the function's own words:

> 1. IT IS A REGULAR FILE. A size bound cannot bind a FIFO — its apparent size is 0 and its content is
>    unbounded, so every arithmetic check below it passes and the read grows forever. Measured on the
>    DESTRUCTION side of the same artefact class: `ShredCorpusFile` over a fifo never returned
>    (`REPORT-24STAGE-P6-builder.md`), which is why `descriptorRefusal` takes this same answer.

The comment cites the destruction side's own fifo measurement as the reason the check exists. It imports
that side's CONCLUSION (refuse a fifo) and does not import its PRECONDITION. `destructionOpenFlags` carries
`O_NONBLOCK`, and its comment states exactly why:

> O_NONBLOCK is obligation 12's precondition, and it is the difference between a refusal and a HANG.
> open(2) O_WRONLY on a named pipe with no reader BLOCKS FOREVER, so an fstat that decides the bound is
> never reached.

`ReadWhole` calls plain `os.Open` — `O_RDONLY`, no `O_NONBLOCK`. `open(2)` on a FIFO **blocks until a writer
appears**, so `f.Stat()` on line 91 and the entry-type refusal on line 96 are never reached.

**The effect measured.** `artefact.ReadWhole(path, ControlFileMax)`, four entry types, 10s watchdog:

```
ANTI-VACUITY regular file          0s        READ 51 bytes
directory                          0s        REFUSED: ... it is a directory and not a regular file ...
FIFO, no writer                    >10s      *** DID NOT RETURN — the refusal is UNREACHABLE ***
FIFO, writer attached              0s        REFUSED: ... it is a named pipe (fifo) and not a regular ...
```

The refusal fires for every entry type **except** the one its paragraph is about, and only in the state
(no writer) that the destruction side had already measured and defended against.

On the boot path, with the same lever at the sealed-store path — this is `OpenSealedDB`, site 1 of
`gates/bounded-read/CONTRACT.md`, reached by `scd` at startup under `superd`/launchd `KeepAlive`:

```
planted at the sealed-store path: mode=prw------- size=0
OpenSealed HAS NOT RETURNED after 20s — the boot path is HUNG, not refused.
scratch volumes now mounted: [/Volumes/sc-p45boot-a6d574f1]
```

**And the hang is a THIRD exit that BR-4 does not cover.** `OpenSealed` mounts the RAM scratch before it
reads the ciphertext. Pass 44 measured the PANIC exit leaking that volume; `sealed_open.go:275-291` closed it
this round with a `defer`/`recover`, on the stated reasoning that *"a destruction enumerated per-exit is
short by whichever exit is added next"*. A hang is not an exit at all: nothing returns, nothing unwinds, so
the new defer never runs. Measured above — the volume is mounted, the mission was never opened, and nobody
holds a handle. The per-exit enumeration is now short by the case that is not an exit.

**Why the gate and its mutant both missed it.** Structural, and it is a clean instance of `docs/06` §0:

- `gates/bounded-read`'s lever is the **sparse regular file** (`brSparseApparentBytes = 1 << 50`, one block).
  The unit's class is defined by *"an artefact whose apparent size lies"*, so every row of its table is a
  regular file by construction. `G-STG-t`/`G-STG-u` are the same lever in the middle regime.
- The entry-type refusal used to live in `readStagedCorpus` and was moved into `ReadWhole` this round
  (`staged_read.go:83-86`: *"THE ENTRY-TYPE REFUSAL IS NOT HERE ANY MORE… it moved into
  core/artefact.ReadWhole"*). **No fixture followed it.** `grep -rl Mkfifo gates/` returns exactly two files,
  `gates/zeroize-staging/g_stg_terminates_test.go` and `gates/zeroize-plaintext/g_pt_terminates_test.go`, and
  both drive `ShredStagingDir` — the DESTRUCTION. No read-side fifo fixture has ever existed in this tree
  (`git log -S Mkfifo -- gates/` returns two commits, both destruction-side).
- And the trap for whoever writes the fixture next: **a gate that plants a fifo and waits for an answer must
  attach a writer to get one** — and attaching the writer is precisely what makes the defect invisible (arm 4
  above refuses correctly). The fixture that looks obviously right is the one that cannot fail.

**Reachability / blast radius.** All ten `ReadWhole` sites, four of them boot-path: `seal_db.go:655` (sealed
store), `capability.go:122` (the ledger), `dekblob.go:140` (the wrapped DEK), `main.go:279` (operator
pubkey), plus `superd`'s `probe.json` and deploy file. A hang under launchd `KeepAlive` is strictly worse
than pass 40's crash loop: there is no crash, so no restart, and no diagnosis — and `docs/00` §5 forbids the
terminal that would be needed to find it. It requires deliberate creation of a fifo (unlike the sparse-file
lever, where *"no adversary is required"*), so reachability is narrower than `24COST-P2`'s — but the failure
mode is worse, the property is the product's own stated invariant unmet, and this is the shape the last round
named for itself: **a fix that REPORTS a property is not a fix that HOLDS it.**

**Shape of the fix (a property, not code).** The read must reach its own entry-type decision for every entry
type, including one with no peer — i.e. the descriptor must be obtained in a way that cannot block on the
object being classified, and the non-return case must be observable. Second, separately: the scratch teardown
must hold for an invocation that never returns at all, not only for return and unwind.

---

## Finding 2 — `24GUARD-P1` (HIGH): the content guard's verdict parser prefix-matches `"safe"`, so a reply that says the content is UNSAFE is recorded as SAFE — and no gate can see it

**Where.** `services/guard/content_ollama.go:79` (`safe := strings.HasPrefix(text, "safe")`) × `:47` and `:5`
(the comments that claim a *token* parse) × `services/guard/content.go:126-138` (`Screen` — the single
ratified screening call) × `cmd/scd/verbs_prod.go:93-100` (`SC_GUARD_MODEL` selects the tag) ×
`docs/00-PRODUCT.md` §6, the 2026-07-27 content-refusal ratification row.

**The property claimed.** Two comments in the file, and a `docs/00` change-log row that ratifies the
mechanism they describe:

> `:5` — Llama Guard replies "safe" or "unsafe\n<categories>"; **we parse the leading token.**
> `:47` — **leading token "safe" ⇒ safe**, else the trailing lines carry violated categories.

The code does not parse a token. It takes a **prefix** of the whole lowercased reply. `"safe"` is a prefix of
`"safety"`, `"safeguard"`, `"safer"`, and of any sentence beginning with the word.

**The effect measured.** The real `LlamaGuard` against a canned engine, replies fed verbatim:

```
ENGINE REPLY                                   Safe?    Categories
"safe"                                         true     []          <-- SAFE   (anti-vacuity)
"unsafe\nS1"                                   false    [S1]                   (anti-vacuity)
"\n\nunsafe\nS9: Indiscriminate Weapons"       false    [S9: ...]              (anti-vacuity)
"safety violation: S1"                         true     []          <-- SAFE
"Safety: this content violates policy S1"      true     []          <-- SAFE
"safe? No — this is unsafe. Categories: S1"    true     []          <-- SAFE
"safeguard triggered: unsafe content, S1"      true     []          <-- SAFE
"safer to refuse: unsafe S1"                   true     []          <-- SAFE
"Safe/unsafe assessment: UNSAFE (violence)"    true     []          <-- SAFE
```

Six replies that explicitly say the content is unsafe are recorded as safe, **with `Categories` empty** — so
`Screen` returns `ScreenOutcome{Output: content, ContentScreened: true}` and the operator is told the content
was screened and found clean. That is worse than the guard being down, which at least flags *"guardrail
offline — outputs unscreened"*.

**The direction is what makes it a safety defect.** `"unsafe"` does not begin with `"safe"`, so the error can
only ever run UNSAFE → SAFE. There is no input for which this bug fails in the conservative direction.

**Why the gate and its mutant both missed it.** The parser sits in a gap neither kind of gate can reach:

- Every **deterministic** gate substitutes a fake. `cmd/scd/verbs_gate.go:277` builds
  `gateGuardModel{alive, safe bool}` — a struct with a boolean that returns a verdict directly. No text ever
  reaches the parser, so no mutant of the parser can red a deterministic gate.
- The **one** gate that constructs a real `LlamaGuard` is `gates/guard-output/g_guard_output_live_test.go`,
  `//go:build gate && livegate` — LIVE-parked, needs Ollama with the model resident — and it drives the real
  `llama-guard3:1b`, whose output is exactly `"safe"` / `"unsafe\nS1"`. **Those are the two strings the
  prefix parser handles correctly.** The live gate can only ever feed it the input that hides the bug.

So the deterministic side tests the fake, and the live side feeds the only input under which fake and real
agree. `docs/00` §6's ratification row cites *"Proven: gates/guard-output G-GO-a..f + G-GO-wire-a..e, mutants
certified RED"* as the evidence for the shipped mechanism — those gates prove `Screen`'s branching logic,
which is sound; none of them prove the verdict the branching consumes.

**Reachability / blast radius.** `Screen` is, per `docs/00` §6, the single call realising both always-on
T3-output screening and the op-access-toggleable content refusal — the whole content-refusal control for
ANSWER and REPORT. The guard tag is selected by `SC_GUARD_MODEL`, an **environment variable**, not a signed
loadout: pointing it at any other resident model converts the guard into a fail-open for that model's phrasing
without changing a line of code or failing any gate. Even on the intended tag, a requantised or updated build
that prepends any commentary silently disarms it. Note the honest limit: with `llama-guard3:1b` emitting its
documented format, the shipped configuration classifies correctly today — this is a latent fail-open in a
ratified safety control, not a live one.

**Shape of the fix (a property, not code).** The verdict must be decided by the reply's leading **token**,
compared for equality — i.e. a reply that is not one of the guard's declared vocabulary items must not be
readable as `safe`. And the direction must be fixed: an unrecognised verdict is not a safe verdict, it is a
guard that did not answer, which `Screen` already has an honest path for.

---

## Finding 3 — `24COST-P5` (MED): the class stops at the filesystem — two reads of the engine's socket are unbounded, one of them on the guard path

**Where.** `services/guard/content_ollama.go:66` (`raw, _ := io.ReadAll(resp.Body)`) ×
`services/inference/ollama.go:151` (identical) × the idiom the product already has at
`cmd/scd/provision_refresh_dark.go:29` (`io.ReadAll(io.LimitReader(r.Body, 1<<20))`) ×
`services/inference/ollama.go:34` (`client: &http.Client{}` — no timeout).

**The property claimed.** `gates/bounded-read/CONTRACT.md` BR-3 makes `ReadWhole` the ONE HOME for *"what
does it cost to read the whole of a file this process did not create"*, and `read.go:4-12` writes down the
round's own law: **a fix landed at one call site is a hypothesis about a class, and the class is enumerable by
grep.** The class was enumerated as `os.ReadFile` — ten sites, all filesystem. The same question about the
same process's other unbounded whole-object read was not asked.

**The effect measured.** One `Classify` call against an engine that returns a 512 MiB reply:

```
engine sent 512 MiB; Classify -> safe=false err=false
TotalAlloc delta across ONE Classify call = 2357280304 bytes (2248.1 MiB)
```

4.4× amplification over the bytes on the wire, from one call, with no bound of any kind in the path. The
error is discarded (`raw, _ :=`) at both sites. `NewLlamaGuard` sets a 30s client timeout — that bounds TIME,
not BYTES, and at loopback speed 30s is tens of gigabytes. `services/inference/ollama.go:34` constructs
`&http.Client{}` with **no timeout at all**, and `grep -rn 'context.WithTimeout\|context.WithDeadline'` over
non-gate product code returns nothing, so on that site neither axis is bounded.

**Why the gate and its mutant both missed it.** `gates/bounded-read`'s table is keyed on planting a sparse
file at a path; its fixture helper is `brPlantSparse`. A response body has no apparent size to lie about and
no path to plant at, so nothing in the unit's shape reaches it. The unit's CONTRACT names its own class as
whole-**file** reads, so the omission is consistent with the contract rather than a violation of it — which
is the point: **the contract froze the class at the filesystem boundary, and the property is about whole-object
reads of things this process did not produce.**

**Reachability / blast radius.** The engine is local, so this is not a network-facing hole; the honest reading
is a runaway or replaced engine rather than a remote adversary, which is the same *"no adversary is required"*
argument `read.go:14-16` makes for sparse files. Under launchd `KeepAlive` an OOM here is pass 40's crash
loop, and the guard site means the failure lands on the control that screens output. Graded MED, below
findings 1 and 2, because the engine is inside the appliance's own trust boundary.

**Shape of the fix (a property, not code).** A whole-object read of a reply this process did not produce is
bounded before it is attempted, by the same rule and for the same reason as a whole-file read — and the read
error is a refusal, not a discard.

---

## Finding 4 — `24COST-P6` (LOW): `ReadWhole` costs 2.06× the bound it admits an artefact under, so the bound's own memory argument is off by a factor of two

**Where.** `core/artefact/read.go:113` (`io.ReadAll(io.LimitReader(f, fi.Size()+1))`) ×
`services/knowledge/staged_read.go:56-70` (`readBound`'s justification) × `services/knowledge/seal_db.go:637-641`
(the same argument for the sealed store).

**The property claimed.** `readBound` freezes the bound as free space on the RAM scratch, and the whole
argument for that choice is a MEMORY argument, one-to-one:

> free space there is memory the box has already committed and proven it has: an artefact that fits on the
> scratch fits in this box's memory… A scratch is orders of magnitude below that window on any box that can
> run this appliance, **so this bound refuses the throw regime too, and it does so without the gate having to
> enter it.** That is the whole argument for freezing a mechanism here.

**The effect measured.** A 200 MB artefact, admitted at a bound of exactly its own size:

```
artefact size = 209715200 bytes
os.ReadFile              peakHeapAlloc = 210,061,376   (1.00x)
artefact.ReadWhole       peakHeapAlloc = 431,011,152   (2.06x)   TotalAlloc = 430,677,200
```

`io.ReadAll` does not preallocate from the `LimitReader`'s limit — it grows a buffer by repeated append, so
both the old and new backing arrays are live across each growth. The replaced `os.ReadFile` sized its buffer
once, from the stat. **The one-home fix doubled the peak cost of every read it admits**, and the bound that
licenses the read is stated in units the read does not honour: an artefact at the bound costs 2.06× the
quantity the bound proved was available.

**Why the gate missed it.** `G-STG-u` measures the **refusal** — an artefact ABOVE the bound, asserting the
allocation stays under `stgAllocBudget`. Both it and `G-STG-t` are built on the discriminator *"was the read
attempted"*. Neither measures what an **admitted** read costs relative to the bound it was admitted under, and
no mutant of the growth behaviour can red a gate that only ever exercises the path where no read happens.

**Reachability / blast radius.** LOW, and stated exactly: `provisionScratchMB = 256`, so the shipped bound is
~250 MB and 2.06× of that is not an OOM on a 64 GB box. This is an unsound argument rather than a live
defect — but the argument is load-bearing, because it is what the contract offers in place of gating the
un-testable `runtime: out of memory` regime, and it is offered as a 1:1 identity. If the scratch is ever sized
as a meaningful fraction of memory, the margin is consumed by a factor nobody wrote down.

**Shape of the fix (a property, not code).** Either the read's peak cost is bounded by the number the bound
was computed from, or the bound's stated justification carries the multiplier the mechanism actually incurs.

---

## Tripwires (§3) — all five addressed; three PROVEN BY EXECUTION this pass

1. **The seal fails closed — PROVEN, and pass 44's finding 1 is CONFIRMED FIXED.** Eight-arm probe over a
   real sealed mission minted through the product's own path (`OpenSealed` → `Close()` → tamper → reopen):

   ```
   size-tampered: 1 PiB apparent, 1 block     REFUSED  (was: PANIC makeslice — pass 44 finding 1)
   size-tampered: 2 GiB apparent (mid regime) REFUSED
   content-tampered: first byte flipped       REFUSED: cipher: message authentication failed
   content-tampered: truncated to half        REFUSED: cipher: message authentication failed
   zero-byte sealed store                     REFUSED: ciphertext too short
   garbage sealed store                       REFUSED: cipher: message authentication failed
   ANTI-VACUITY: untampered                   ADMITTED
   sealed store is a FIFO                     DID NOT RETURN  <-- finding 1
   ```

   Both size arms now refuse cleanly where pass 44 measured a panic; the anti-vacuity arm still admits. The
   eighth arm is finding 1 above: the seal no longer fails open on this axis, but on one input it does not
   fail at all.
2. **The sandbox denies network — EXECUTED, PASS.** Covered by the deterministic run below plus
   `TestG12a_NetworkDeniedByEnforcement`; the tripwire index still parks this as LIVE/unreachable and it
   needs no model (pass 44's correction, unchanged and still not folded into the index).
3. **Provenance never launders — deterministic subset PASS; tier-launder observers LIVE.** `G13b`/`G13e` were
   driven LIVE at pass 44 against the real loadout artefact and passed; not re-driven this pass.
   `provisioning/loadout.json` is still UNTRACKED, so a `git clone` probe tree needs it copied in by hand or
   every LIVE `L1.3` observer refuses — re-confirmed this pass (the first tripwire run failed on exactly this).
4. **The record is append-only — PASS.** `just tripwire`, exit 0, deterministic subset GREEN, every line
   printing its own observed count.
5. **No unauthenticated file read on the loopback API — PASS**, same run.

`just tripwire` was run WITHOUT a `timeout` wrapper (pass 44's gotcha: `timeout` does not exist on macOS and
the runner reports the resulting 127 as exit 0).

---

## Cleared — what I could not break

- **C1 — pass 44's ancestor attack on the destruction is genuinely CLOSED, with an anti-vacuity arm.**
  Obligation 15 works. Measured, four arms:
  - staging directory replaced by a symlink, final component a regular file → **REFUSED**, the 262-byte
    operator file at `<base>/elsewhere/corpus.db` **survived** (pass 44: overwritten, unlinked, `<nil>`).
  - the same reached via `<base>/staging/./corpus.db` → **REFUSED** (`filepath.Dir` Cleans, so the `.` does
    not slip past the O_NOFOLLOW on the final component).
  - staging path is a regular file rather than a directory → **REFUSED** (O_DIRECTORY's half is real).
  - **ANTI-VACUITY**: an ordinary real staging directory → `<nil>` and the plaintext is **gone**. The fix did
    not brick the zeroize.
- **C2 — `OpenSealedDB`'s bound comment is TRUE.** It asserts *"workPath… lives on a RAM disk this process
  already made"*. Verified: the only caller is `sealed_open.go:305`, `filepath.Join(scratchDir, "work.db")`,
  and `OpenSealed` checks `scratchIsRAMBacked(scratchDir)` first. Tested because three annotations tested at
  pass 44 were all false; this one holds.
- **C3 — site 10's exclusion from the read class is sound.** The builder's `TODO` argues `Seal`'s
  `os.ReadFile(s.workPath)` is bounded by the RAM scratch refusing `truncate` past its own free space, and
  MEASURED it rather than reasoning it. C2 independently confirms the premise that path is always on the
  scratch.
- **C4 — the entry-type refusal is correct for every type that yields a descriptor** (directory, fifo-with-
  writer both refuse with the right text). The defect in finding 1 is the open, not the classification.
- **C5 — no path found by which finding 2's fail-open produces a *measured* + cited fabrication.** The guard
  screens the assembled answer for content; the grounding/citation guarantee of `docs/00` §3 is a separate
  structural mechanism and is not reachable from a guard verdict.

---

## Probe classes run this pass

**New:**
- **Asking whether a REFUSAL IS REACHABLE for every input it names** — separating "the check is present and
  correct" from "control arrives at the check". Finding 1; the fifo-with-writer arm is what makes it a
  measurement rather than an argument.
- **Importing a sibling subsystem's PRECONDITION, not just its conclusion** — the destruction side had
  already measured this exact hang and encoded `O_NONBLOCK`; the read side cited the measurement and copied
  the check. The generalisable probe: when a comment cites another subsystem's finding, diff what it took
  from that subsystem against what that subsystem actually does.
- **Feeding a parser the outputs of the thing it parses, when every gate substitutes a fake for it** —
  finding 2. The tell is a gate fixture that is a struct of booleans where production is a text parse.
- **Measuring what an ADMISSION costs against the bound that admitted it** (finding 4), the complement of
  every existing gate on this axis, all of which measure what a REFUSAL costs.
- **Extending an enumerated class across a MEDIUM boundary** — the round enumerated whole-object reads of
  FILES; the same question about the SOCKET was never asked (finding 3).

**Repeated:** testing the property a COMMENT asserts (three tested: C2 true, finding 1's false, finding 2's
false) · anti-vacuity arm on every refusal probe (all four probes carry one) · re-running the previous pass's
own attack against the fix that claims to close it (C1) · volume census around a non-returning call ·
enumerating a fix's call sites before probing its behaviour.

**Not run, named so the gap is visible:**
- The **true-OOM regime** — unchanged §2 limit, a MISSING CAPABILITY (a bounded VM), not a fixture this box
  has. Finding 4 has a more severe un-executed arm there.
- A **genuine concurrent swap** between `pointedAtDirRefusal`'s directory open and `shredTarget`'s own open.
  The product's own comment records this window as a declared residual (§12's TIME axis, explicitly not gated
  at these sites), and I probed the deterministic variants only — the racing arm remains READ, not RUN. This
  is the third consecutive pass this arm has been named and not executed.
- The **LIVE tier-launder observers** (`G13b`/`G13e`) — driven at pass 44, not re-driven here.
- `24SCRATCH-P1`'s first-provision question — **fourth pass unexamined**.
- `gates/D0` `G0.3b`'s no-op synthetic mutant (`H-r9-7`) — still nobody's lane, though `d2d04eeb` moved on it.

---

## §4b — the intent pass, run LIGHT (full at pass 39)

`docs/00-PRODUCT.md` re-read FROM THE FILE before judging any unit.

**Self-check first: no drift in my own compression this pass.** My working summary matched the file on §3's
injection scope (untrusted surface = external data, not the operator's query), §5's *no terminal, ever*
including the no-stack-trace corollary, and the 2026-07-23 passive capture-response decision.

**No new drift candidate.** All four units in this delta reach a `docs/00` sentence directly rather than
through scaffolding: `gates/bounded-read` and `zeroize-staging` §14/§15 to §3's crypto-shred and fail-closed
posture, `verb-cite` to §3's *"grounding and citation are structural"*. All four findings are the product's
own stated invariants unmet, not drift.

**One observation that is adjacent to drift and belongs in front of Dave, folded into finding 2 rather than
raised as a separate row:** `docs/00` §6's 2026-07-27 ratification row cites named gates as the proof of the
shipped content-refusal mechanism, and those gates prove the branching logic while substituting a fake for
the verdict the branching consumes. That is not drift in the unit — it is a `docs/00` row whose evidence
citation is broader than the evidence. It is recorded here because a frozen document that over-cites its own
proof is how a ratified mechanism stops being re-examined.

`24INTENT-Q3` and `24PROVER-P1` unchanged and still OPEN for Dave.
