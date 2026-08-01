# `gates/operator-log` — THE SUPERVISED CHILD'S DIAGNOSTIC OUTPUT MUST NOT BE DISCARDED: the frozen contract

*Written by the reviewer against `OPEN-FINDINGS.md` `24OPLOG-P1` (MED, prover pass 73, re-confirmed at HEAD
by pass 79), `docs/00-PRODUCT.md` line 110, `docs/01-ARCHITECTURE.md` §5 and the already-frozen
`gates/superd/CONTRACT.md` supervision wire — **without reading `cmd/superd`'s spawn**, which is the half of
the product this gate exists to make observable. The finding's own text is the specification; nothing here
restates `docs/`.*

*This is `H-b44-5` / `H-b46-2`: `24OPLOG-P1` is a BUILDER-lane row that has been gate-blocked for five
rounds, and the builder was right to refuse to start it. This contract is the gate half.*

---

## 1. The property, in the finding's own words

> **(1)** *a supervisor must not silently discard its child's diagnostic output — one reporting only
> liveness is not reporting;*
> **(3)** *THE GATE PROPERTY THAT WOULD HAVE CAUGHT IT: the operator-facing channel must be observed on the
> descriptor the PRODUCT provides, never on one the harness supplies — a gate asserting the supervised
> child's fd 2 is not the null device would have been red from the day `spawn()` was written.*

Two clauses, and **they are not the same clause**, so they are two gates (`docs/03` — N perturbable clauses
need N gates or N mutants, and here they fail independently):

| | |
|---|---|
| **`G-OPLOG-a`** | **THE DESCRIPTOR.** The supervised child's fd 1 and fd 2 are not the null device. |
| **`G-OPLOG-b`** | **THE DELIVERY.** Bytes the supervised child writes to those descriptors ARRIVE somewhere the product itself put them. |

`a` without `b` is a supervisor that hands its child a pipe and never drains it — the commonest way this is
got wrong, green on the descriptor and losing every byte. `b` without `a` cannot happen through a spawn, and
that asymmetry is deliberate: `a` is the cheap invariant that holds at every instant, `b` is the effect.

## 2. Why this needs a unit of its own, and why neither existing unit could hold it

`24OPLOG-P1`'s own diagnosis, which this contract adopts rather than re-derives: **the descriptor between
the two units is nobody's obligation.**

- **`gates/known-set` stops at the struct and says so** (`H-ks-5`: *the forgeable channel is `cmd/scd`'s
  `log.Printf` in an unexported method of package `main`, which no gate can call*). It owns the CONTENT of
  the operator's sentence — three rounds made that sentence attributable, then unforgeable, then true.
- **`gates/superd` owns the PROCESS, and it is worse than silent: it SUPPLIES WHAT PRODUCTION OMITS.**
  `g_superd_test.go:221` sets `cmd.Stdout, cmd.Stderr = logf, logf` on the daemon it launches (identically
  `gates/superd-deploy/g_deploy_test.go:278`). That is r39's *a gate must not hand-build what the product
  must build* and pass 70's *the gate and the attack agree*, in the supervision unit.

So the property is authored where it can be observed on the product's own descriptor, and the two frozen
units are not reopened (no `docs/06` §3 change-log row is owed on either).

## 3. The seam — reused, not invented

`gates/superd/CONTRACT.md` already froze the supervision wire (`SUPERD_RUN_DIR`, `SUPERD_TARGET_CMD`,
`SUPERD_TICK`, `SUPERD_HYST_N`, `SUPERD_HYST_WINDOW`), it is built, and it is green. This gate adds no wire
and proposes no new one. It points `SUPERD_TARGET_CMD` at a **gate-owned supervised target** exactly as
`gates/superd` does, for the same reason: the property is about what a supervisor does to **a** child's
descriptors, and it is true of every child. A fix that wires only `cmd/scd`'s spawn and leaves the general
one nil leaves this gate RED, which is the correct direction — `docs/04` #15's shape is a property closed at
one call site and left open as a rule.

**THE ONE RULE THAT MAKES THIS GATE MEAN ANYTHING, and it is the rule the finding says was broken:**

> **The gate supplies NO descriptor to the supervised child.** It cannot: `superd` spawns it. What the
> child's fd 1 and fd 2 are is entirely the product's doing, and the child MEASURES THEM ITSELF — it stats
> its own duplicated descriptors against a live `/dev/null` control read in the same process, in the same
> instant, and writes the three readings to a gate-owned evidence file that is **not** one of the channels
> the delivery arm searches.

Nothing is hardcoded: the null device's `(dev, ino)` is read at run time, never compared against the
`dev=200 ino=336` the prover measured, because a constant is a fact about one box.

## 4. What is asserted

### `G-OPLOG-a` — the descriptor

`superd` supervises the target. Within budget the child's self-measurement must exist (if it never does,
the child was never spawned, and that is `G-SUPERD-a`'s finding, not this one — **INCONCLUSIVE**, never
green). Then, for **each** of fd 1 and fd 2:

- `(dev, ino)` **equal to the live `/dev/null` control ⇒ RED.** The supervisor handed its child the null
  device; every byte of every `log.Printf` in that process is discarded, including the honest-failure
  self-disclosures of two HIGH rows.
- **not open at all ⇒ RED**, in a separate sentence. A closed descriptor discards the same bytes and is a
  worse failure; the `/dev/null` control line proves the measurement itself worked, so this cannot be a
  broken-`stat` false red.

### `G-OPLOG-b` — the delivery

- **ARM 1 (the CONTROL, and it runs first).** The same target, run DIRECTLY by the gate with the gate's own
  file behind it, emits both markers. Without this, "the marker did not arrive" is satisfiable by a child
  that never wrote anything, and the gate would be red for a reason that is not this property. If the
  control does not emit, the gate is **INCONCLUSIVE**, never red and never green.
- **ARM 2 (the property).** Under supervision, the marker the child wrote to **fd 2** — and the one it wrote
  to **fd 1** — must be findable in bytes THE PRODUCT PUT SOMEWHERE: either what `superd` itself emitted on
  the descriptors its launcher gave it, or any file `superd` created under `SUPERD_RUN_DIR`. The gate's own
  files (the target script, which contains the marker text as source, and the evidence file) are excluded by
  construction — they live outside every searched location. **A marker found only in a file the gate wrote
  is docs/04 #3 wearing a green shirt.**

## 5. What this does NOT decide — and the one limitation that must be read as a limitation

- **IT DOES NOT PICK THE SINK, because that is not the exam's to pick.** `24OPLOG-P1` records that
  `docs/00` line 110 (*"an operator can provision, go dark, ask, report… touching nothing but the UI. Any
  step that needs a terminal fails §5's own rule"*) cuts both ways, gives both readings, and says the choice
  is a scope call **surfaced to Dave**. A file under the run dir, the daemon's own inherited output, and a
  UI channel are all accepted here. Fix properties 2 and 3 of that row are NOT gated by this unit.
- **⚠️ THE LAUNCHER'S OWN DESCRIPTOR IS NOT GATED, AND THAT IS A REAL HOLE, NAMED.** This gate plays the
  launcher and gives `superd` a file, because something must. Neither committed plist sets
  `StandardErrorPath`/`StandardOutPath`, so under launchd `superd`'s own fd 2 is the null device too — and a
  fix that forwards the child's output only into `superd`'s own stderr will make this gate GREEN while the
  operator still receives nothing. **That is the plist half, it is property 2/3, it is Dave's, and it is
  recorded here so that this gate's green is read as what it is: the supervisor no longer discards, not the
  operator now receives.** A gate's non-assertion rests on a justification and nothing re-examines it (r45);
  this is that justification, written down where the next round will find it.
- It does not assert anything about `cmd/scd`'s message TEXT (`gates/known-set`), about `dropped` reaching
  the wire (`H-r43-1`), or about the real four-process topology (`H-superd-topology`).

## 6. Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty: a mutant patches an implementation, and the fix does not exist. At acceptance the
reviewer writes and proves at minimum: **the child's stderr is left nil again** (`G-OPLOG-a` red);
**the child is given a pipe nobody drains** (`G-OPLOG-b` red, `G-OPLOG-a` GREEN — the pair is what makes
either mean anything); **only stdout is wired** (both red, on the fd-1/fd-2 half).

## 7. Holes (recorded)

- **`H-oplog-1` — the supervised target is the gate's, not `cmd/scd`.** Deliberate (§3), and it is also the
  only form available: `cmd/scd` needs a provisioned store to boot, and a gate that had to provision one to
  ask about a file descriptor would be measuring six other things. A fix special-cased to `cmd/scd`'s spawn
  is RED here on purpose.
- **`H-oplog-2` — the launcher half is not gated (§5).** The single most important thing to read before
  calling this green.
- **`H-oplog-3` — `stat -f` is Darwin/BSD syntax.** `docs/05` fixes the appliance to macOS and every other
  gate in this tree is already Darwin-bound (`hdiutil`, Seatbelt, the SE), so this is consistent rather than
  new — but it is a portability assumption and it is written down.

## 8. Change log

*Created 2026-08-01 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the only
legitimate path to reopening a frozen gate.*

| Date | Change | Reason |
|---|---|---|
| — | — | — |
