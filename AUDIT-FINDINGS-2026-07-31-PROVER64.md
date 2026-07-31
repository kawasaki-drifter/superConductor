# AUDIT FINDINGS — prover pass 64, out-of-loop

**HEAD audited: `ec83b054`** (builder `24SEC-8` report). Last prover pass: 63 at `578a326f`/`9e28f178`.
**Accepted since:** reviewer round 3 (`a0230d75`, `G-STOREq` + `gates/STORE/CONTRACT.md`) and builder
`24SEC-8` (`bed6488d`, the only product code in the window: `core/artefact/read.go`'s
`refuseASecondName`, `core/artefact/linkcount_{unix,other}.go`).

All work in a disposable `git clone` at `/tmp/pv64` plus a scratch fixture at `/tmp/pv64probe`, both
removed. The live tree carries this file, one appended `OPEN-FINDINGS.md` row, and the `AUDIT-LOG.md`
entry. No `gates/` file, no product file, no existing row and no `Status` touched.

---

## 1. The new finding — `24SEC-13`: the guards landed on the half that READS, never on the half that SIGNS

### The property claimed

`core/artefact/read.go:197` states the criterion `24SEC-8` closed:

> *the bytes the appliance is about to treat as its own artefact are not the ones its own derivation put
> there*

and `services/inference/ollama_store.go:449` states the containment claim the whole `24SEC` family rests on:

> *This is the SINGLE tag→filesystem-path derivation; every public method reaches it through
> `loadManifest`, so guarding here closes the primitive for all of them.*

`24SEC-10` (prover 62) already ruled that second sentence *true of the Go binary and false of the
appliance*, because `scripts/provision-loadout.sh` re-implements the tag→path **derivation** in shell.
**This row is about the line after the derivation: the READ.** Three separate rounds have hardened the
runtime half's manifest read — `24SEC-5` (`dbbed4c6`, no-follow), `24SEC-8` (`bed6488d`, sole-name),
`24COST-P2` (the bound) — and **not one of them crossed to `provision-loadout.sh:56-61`, which reads the
same artefact and is the copy whose output is SIGNED.**

### The effect measured

Fixture: a store root with one legitimate blob and one benign tag `probe:v1`. **No symlink at any
component, no hostile tag, every directory component ordinary** — so the plant is outside both arms
`24SEC-10` measured. One plant is varied at the derived manifest name; everything else is held constant.

```
PLANT AT THE DERIVED MANIFEST NAME | PROVISIONING HALF (signed pin) | RUNTIME HALF (Go, HEAD ec83b054)
-----------------------------------------------------------------------------------------------------
1 ordinary copy (control)  | 0d5419d9e5b8489f       | VerifyArtefact = <nil>  ** READ AND ACCEPTED **
2 HARD LINK (24SEC-8)      | 0d5419d9e5b8489f       | refused: reachable by ANOTHER NAME
3 SYMLINK (24SEC-5)        | 0d5419d9e5b8489f       | refused: too many levels
4 SPARSE 2GiB (24COST-P2)  | f28994e96b0a1349       | refused: bounded at 1048576
```

**Row 1 is a green-at-HEAD control and it is what makes rows 2–4 mean something:** the same bytes as an
ordinary copy verify end to end, `VerifyArtefact == <nil>`, so the fixture is a legitimate artefact and
the *only* discriminator between accepted and refused is the plant.

**Rows 2 and 3 emit a digest byte-identical to the control's.** The provisioning half cannot distinguish
the appliance's own artefact from a hard link or a symlink to an out-of-root file — it does not ask, at
all. The full emitted entry for row 2:

```json
{ "name": "probe-model", "ollama_tag": "probe:v1", "tier": "T1", "origin": "AI2",
  "digest": "0d5419d9e5b8489f3617e8663dcf0f588c0d5d894c0446bf79a7d2a95cfc49d3", ... }
```

and `shasum -a 256` of the out-of-root file is `0d5419d9e5b8489f…`. **A signed T1 loadout entry whose
digest attests bytes the appliance's own derivation did not put in the store.**

**Row 4 is a second, independent divergence at the same line — the BOUND.** `/usr/bin/time -l` over the
provisioning step on a manifest of 2 GiB apparent size occupying **4096 bytes on disk**:

```
maximum resident set size = 2 167 717 888   (2.02 GiB)
```

against the runtime half's refusal on the same file, which *"costs one fstat and reports it"*:

```
it claims 2147483649 bytes and this read is bounded at 1048576 … it was NOT read
```

`python3`'s `f.read()` at `:59` has no bound, so the cost scales with whatever the file claims. This is
`24COST-P1`/`-P2`'s exact lever — the one that produced `core/artefact` as a package — alive in the
provisioning step, on a fixed-memory appliance. Measured at 2 GiB deliberately rather than at PiB, so the
probe could not cost the box; the mechanism does not change with the number.

### Attribution — this round's fix is what turned a laundering into a divergence

Rebuilt the runtime half at `4350edcd`, the parent of the `24SEC-8` fix, with the identical fixture:

```
--- ROW 2 (hard link) BEFORE the fix (4350edcd) ---
Available      = true
Resolve        = "sha256:0d5419d9e5b8489f…"  err=<nil>
Open           = 230 bytes: {"schemaVersion":2,…}
VerifyArtefact = <nil>
```

So **before `bed6488d` both halves accepted the hard link** — pin and runtime agreed on an out-of-root
artefact, which is the laundering `24SEC-8` correctly closed. **After `bed6488d` they disagree.** The fix
is right and the row is not a regression in it; the row is that the guard was installed on one of the two
readers and the other was never a subject. What the divergence produces now is a **signed artefact that
can never load** — fail-closed at serving, which is the safe direction, but the operator has signed a
T1 attestation over bytes that were never the appliance's.

### Why the gate and its mutant both missed it — structural, not an oversight

1. **`G-STOREq`'s subject is the Go entry point.** It observes `ReadWholeNoFollow`'s effect through
   `loadManifest`'s four arms. `provision-loadout.sh` is not in its population, and no mutation of
   `core/artefact/read.go` can perturb a `python3` heredoc.
2. **`provision-loadout.sh` is used by `gates/` as a FIXTURE PRODUCER and is never a SUBJECT** — prover 62
   established this and it is unchanged: every gate that touches it needs it to *succeed*.
3. **`24SEC-10`'s own fix property does not close this, and I measured that rather than asserting it.**
   Its stated gateable form is *"a PARITY arm: for a set of hostile tags, the script refuses exactly when
   `manifestPath` refuses."* Run over this plant:

```
tag under test = probe:v1  (benign: no '..', no symlink, every component an ordinary directory)
  shell derivation   -> ACCEPTS (rc=0)
  manifestPath (Go)  -> ACCEPTS the tag (the refusal that fires is the READ, not the derivation)
  => parity on the TAG: both accept. The arm is GREEN. The divergence is at the READ.
```

   Its other stated option — *the script calls the Go binary for the derivation* — yields the correct
   path and then still opens it with `python3`. **Both of `24SEC-10`'s options leave all four rows
   exactly as measured.** That is why this is a row and not a widening: same cause, different fix
   property. `24SEC-10` says *one derivation*; this says *one READ*.

### Reachability / blast radius

- **Precondition:** a local writer in the store root — the same precondition `24INTENT-P1` observes the
  whole `24SEC` family shares and `docs/00` §3 does not posit — plus the operator running the documented
  provisioning step. **No hostile tag and no symlink are required** (rows 2 and 4), which is what places
  it outside every arm measured so far.
- **`docs/00` §3 reached DIRECTLY, not through scaffolding:** *"The tier is bound to the weights, not the
  name. A hash-verified loadout, fail-closed on mismatch."* The loadout digest **is** that binding, and
  `provision-loadout.sh:4` calls itself *"the ONE place the digest is produced"*. Also *"Provenance
  classes never launder"* (tripwire 3).
- **The content-oracle step is UNREACHABLE-BY-PROVER on this box** and I am not claiming it: `link(2)`
  needs no read permission on the source, so a hard link plus an operator-run provisioning step is a
  sha256 oracle over a file the linker cannot read — but demonstrating it needs a second uid, the same
  missing capability `24SCRATCH-P1` has recorded for 22 passes. **Measured here is the same-uid case;
  the cross-uid escalation is argued, and flagged as argued.**
- **Bounded, stated because it cuts against the row:** rows 2 and 3 now fail closed at serving, so the
  damage is a false attestation and a DoS, not a load of foreign weights. Row 4 costs memory at
  provisioning time only. Arm A of `24SEC-10` remains the more serious one.

### Shape of the fix — a PROPERTY for the reviewer, not code

*The appliance has ONE manifest READ, and the provisioning step and the runtime are both subject to it —
the same no-follow, the same sole-name, the same bound.* `24SEC-2`'s ratified principle (*one home, every
caller inherits it*) applied to the read rather than the path; `24SEC-10` is the same principle applied
to the derivation, so the two rows share a fix if the reviewer takes the "script calls the Go binary"
option **for the read as well as the path**.

**Gateable with no new machinery, and the control already exists:** row 1 is green on both halves, so the
arm is *for each of the four plants, the provisioning half emits a digest iff the runtime half reads the
artefact*. Note for whoever authors it — **rows 2 and 3 produce a digest byte-identical to row 1's, so an
arm that asserts the digest CHANGED would be vacuous.** The observable is emitted-vs-refused, not the
value.

---

## 2. Cleared — what I could not break, recorded so the next prover does not re-run it blind

- **C1. The load-bearing claim in `refuseASecondName`'s header is TRUE.** It says the count is asked of
  *"the FileInfo the open already paid for — an `fstat` on the object, not an `lstat` on a name that
  could be re-resolved"*. Read `core/artefact/open.go:120`: it is `f.Stat()` on the descriptor. There is
  no second resolution and therefore no window. **`24SEC-11`'s defect was not shipped inside `24SEC-8`'s
  fix**, exactly as the builder claimed.
- **C2. All four public arms inherit the refusal from one place.** `Available`, `Resolve`, `Open` and
  `VerifyArtefact` all funnel through `loadManifest` → `ReadWholeNoFollow`; measured, all four refuse on
  the hard link (§1 row 2). No arm has a private route to the manifest bytes.
- **C3. The refusal names no number.** Confirmed by reading the emitted message: it says *"reachable by
  ANOTHER NAME"* and never prints `nlink`. The builder's restraint (`H-24SEC-8-1`) is in the shipped
  string, not just in the plan.
- **C4. A FIFO at the derived manifest name is refused by BOTH halves** — `[ ! -f ]` at
  `provision-loadout.sh:47` is false for a fifo, so the script exits 1 before `python3` can block on it.
  The `24COST-P4` hang does not cross the language boundary even though the bound does.

### Stated residual on `24SEC-8`'s closure — NOT filed as a row

`nlink` is a proxy for *"the appliance's own derivation put these bytes here"*, and **link-then-unlink-
the-source defeats the proxy completely.** Measured:

```
after link-then-unlink-source: ino=49559576 nlink=1  (bytes still the out-of-root file's)
Available      = true
VerifyArtefact = <nil>
```

**Not filed**, and the reason is the privilege arithmetic rather than restraint: unlinking the source
needs write+execute on the source's *parent directory*, it destroys the original, and it is one-shot — so
the distinctive harm of the link primitive (no read permission on the source) survives only in the narrow
case where root wrote a `0600` file into a directory the attacker owns. Recorded here so the CONTRACT and
the reviewer's mutants state what the criterion covers, and so the next prover does not file it as new.

---

## 3. Tripwires

| # | Property | This pass |
|---|---|---|
| 1 | The seal fails closed | GREEN on its deterministic arms; the SE arm **unreachable-by-prover** |
| 2 | The sandbox denies network | **UNREACHABLE-BY-PROVER, 23rd consecutive pass — hardware day** |
| 3 | Provenance never launders | **PARTIAL and this pass moves it: the RUNTIME half now refuses both link primitives at the manifest (measured, §1 rows 2–3), and the PROVISIONING half — where the T1 binding is minted — refuses neither.** `24SEC-13` + `24SEC-10` arm A |
| 4 | The record is append-only | GREEN |
| 5 | No unauthenticated file read on the loopback API | **PARTIAL. Improved on one route and unchanged elsewhere:** the manifest read is now closed for *both* link primitives (measured at HEAD, §1) — this is the first pass in several where a `24SEC` route CLOSED. Still open on `24SEC-9`, `-10`, `-11`, candidate `-12`, and now `-13` |

---

## 4. Probe classes run this pass

1. **Test a comment's asserted property against the code that implements it** (C1 — the `fstat`-not-`lstat`
   claim; it held).
2. **Count the derivations across LANGUAGE boundaries** — prover 62's law, re-aimed from the *derivation*
   at the *READ*. This is what produced the row, and it is the class that keeps paying.
3. **Test a proposed fix property against the exploit it does not cover** (the `24SEC-10` parity arm, run
   mechanically rather than argued) — a class this pass adds: *a routed row's stated fix is a
   specification, and it can be falsified before anyone builds it*.
4. **Hold everything constant and vary one plant** — four plants, one fixture, with row 1 as a
   green-at-HEAD control.
5. **Attribute the effect to a commit by rebuilding at its parent** (the `4350edcd` measurement).
6. **Probe the fix's criterion for the gap between proxy and property** (link-then-unlink; cleared with a
   stated residual).

**Honest note on coverage:** pass 63 flagged that if this pass were also mostly verification, that would
be the §2 signal. It was not — classes 2, 3 and 5 are novel or re-aimed, and class 3 is new to the
project. But **the productive class is the same one as pass 62's**: the seam where the appliance is
written in two languages. That seam has now produced two rows in three passes, which says it is
under-explored rather than exhausted — `provision-loadout.sh` is not the only shell in the product, and
no pass has yet censused the others as *subjects*.

---

## 5. §4b note — not a new intent row, a data point on the open one

`24INTENT-P1` asks Dave for the `24SEC` family's stated termination condition, observing that `-3`…`-10`
were all filed in one day off a shared precondition `docs/00` §3 does not posit. **This pass adds an
eleventh row to the family on the day after, so the question is not going stale — it is compounding.**

I am deliberately *not* filing a second intent row. But one thing this pass measured is worth attaching
to the open one: **`24SEC-13` reaches a `docs/00` §3 sentence DIRECTLY** — *"The tier is bound to the
weights, not the name"* — with no chain through loop-introduced scaffolding. So whatever the answer to
`24INTENT-P1` is, it is not that the family has drifted away from the design; the generator is producing
rows against a real product invariant. The open question is its *termination*, not its *legitimacy*, and
this pass is evidence for that narrower reading.
