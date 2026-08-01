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

## 6. Mutants — written and proved at acceptance (2026-08-01)

*Was: "deferred to acceptance, correctly empty now". The acceptance happened; this section now records
what was written and what it measured, and the three named below are exactly the three it demanded.*

| mutant | gate | result |
|---|---|---|
| `goplog-a-24oplog-p1-as-it-shipped` — the assignment becomes `_ = s.diag`, both descriptors left nil | `G-OPLOG-a` | **RED** (green before) |
| `goplog-b-a-pipe-nobody-drains` — `c.StdoutPipe()`/`c.StderrPipe()`, both read ends discarded | `G-OPLOG-b` | **RED** (green before), and **`G-OPLOG-a` verified GREEN under it by hand** — the pair |
| `goplog-a-only-stdout-is-wired` — `c.Stdout, c.Stderr = s.diag, nil` | `G-OPLOG-a` | **RED on fd 2 alone**, fd 1 quiet; `G-OPLOG-b` reds on `markerErr` alone |

`sh scripts/mutants.sh --apply-all gates/operator-log` — 3/3 RED, verbatim in
`REVIEW-24SPILL-P1-oplog-accept.md` §1. **Fix property 1 of `24OPLOG-P1` is DONE.** Properties 2 and 3
are not this unit's (§5) and remain open.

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

## 9. Amendment 1 (2026-08-01) — `G-OPLOG-c` and `G-OPLOG-d`: what TRAVELS on the channel, and what happens when it cannot be opened

**This unit was frozen and its gates were green. Reopening it needs a recorded reason and this is it:
the acceptance itself exposed a hole in the protocol, and it is the one §4 permits an addition for.**

`24SPILL-P1` (HIGH) and `24SPILL-P3` (MED), prover pass 80. Both are regressions on the fix
`G-OPLOG-a`/`-b` certified, and the first is the reason this section is not optional:

> **A GATE THAT ASSERTS BYTES ARRIVE CANNOT OBJECT TO THE PAYLOAD, BECAUSE THE DEFECT MAXIMISES ITS
> ASSERTION.** All three §6 mutants perturb delivery DOWNWARD. There is no mutant for *"delivers too
> much"* because there was no clause the payload could violate: §4's `G-OPLOG-b` searches *"any file
> `superd` created under `SUPERD_RUN_DIR`"* for the marker, and a classified document's full path written
> verbatim into that file satisfies it **harder**. §5's *"IT DOES NOT PICK THE SINK"* answered a ROUTING
> question and silently also decided a CONFIDENTIALITY one.

| | |
|---|---|
| **`G-OPLOG-c`** | **THE PAYLOAD.** After the ordinary provisioning path has handled an operator-supplied document, that document's IDENTITY is not readable **in the clear** from any file the product wrote outside the seal. |
| **`G-OPLOG-d`** | **THE REFUSAL.** A diagnostic sink the daemon cannot open does not stop the appliance **silently**: it either SERVES, or it SAYS WHY somewhere that survives. |

**NEITHER GATE PICKS A RESOLUTION, AND BOTH ROWS SAY THE CHOICE IS THE OPERATOR'S.** `24SPILL-P1` offers
two — bring the sink inside the shred perimeter, or stop the producers emitting mission-derived
substrings — and `G-OPLOG-c` is green under either, because crypto-shred destroys what is *encrypted*
under the DEK, so a sink genuinely inside the perimeter does not hold the identity in the clear, and a
producer that never emits it does not either. `24SPILL-P3`'s choice is fail-closed vs degraded-but-serving,
and `G-OPLOG-d` asserts the disjunction both answers satisfy. **What shipped satisfies neither**, which is
the only state either gate is red in.

**THE ANTI-VACUITY CLAUSE, AND IT IS LOAD-BEARING IN BOTH DIRECTIONS.** `G-OPLOG-a` and `G-OPLOG-b` stay
in this package, stay green, and are asserted **in the same run** as `G-OPLOG-c`. A fix that reverts the
sink to `/dev/null` makes `c` green and reinstates `24OPLOG-P1`; a fix that keeps carrying identity leaves
`c` red. Delivery and non-disclosure are one run's assertion, not two rounds'. `G-OPLOG-c` additionally
refuses to be green over an empty channel: it counts the diagnostic bytes the product wrote and is
**INCONCLUSIVE, never green**, if there are none.

**WHAT `G-OPLOG-c` DRIVES, AND WHY IT IS THE DEFAULT PATH AND NOT AN ADVERSARY.** The real `cmd/superd`
supervising the real `cmd/scd` — built with **no build tags**, because `-tags gate` swaps the compute and
verb surfaces and the binary whose output this reads must be the operator's — driven over its own loopback
API with its own token. The corpus is one `.pdf`, which is `docs/00` line 110's own case and takes the
deterministic path's ordinary text-only refusal. **The canary is planted in the document's NAME, never its
contents:** every canary in this tree until now was mission TEXT (`gates/zeroize-staging` plants
`"sqlite pages\x00"+stgCanary+…` and searches the staging dir), and on a classified corpus a document's
identity is classified independently of its body. A fix that scrubbed document text and left paths alone
stays red here.

**`G-OPLOG-d` DISCOVERS THE SINK, NEVER NAMES IT.** Run 1 is an ordinary supervised run and reports which
file the product chose to carry the child's output; run 2 makes *that* path unopenable and changes nothing
else — same binary, one variable, which is also the control that stops a red being read as "the daemon
would not start". The daemon's own fd 1 and fd 2 are the null device in run 2 **because that is the
shipped configuration** (`H-oplog-2`: neither committed plist sets `StandardErrorPath`), and the run dir
stays writable so that a daemon choosing to record its refusal has somewhere to record it — that is what
keeps the disjunction fair to the fail-closed answer.

## 10. Holes added by amendment 1

- **`H-oplog-4` — `24SPILL-P2` (the sink is unbounded) IS NOT GATED, and the omission is deliberate.**
  Gating a bound means freezing a ceiling, and the row itself says the behaviour **at** the bound must be
  chosen against `24OPLOG-P1`'s property (a rotation that silently deletes the older segment re-creates
  "the operator never sees it") **and** against `24SPILL-P1`'s unresolved resolution ("the bound must not
  leave un-shredded rotated segments behind"). A ceiling frozen before that choice is a gate the `P1` fix
  would immediately have to reopen. It is owed the moment `P1`'s resolution is picked, and it is recorded
  here rather than in a reviewer's head.
- **`H-oplog-5` — `G-OPLOG-c` excludes the sealed store family (`store.db*`) from its search, by NAME.**
  That is the gate's only assumption about a filename. It is not decoration: `24SPILL-P1`'s second
  resolution sends the identity TO the sealed record on purpose, so counting a hit there would make the
  gate red against its own row's preferred fix. **Whether that store is genuinely sealed is
  `gates/L2.3`'s property and not this unit's** — on the cold box this gate boots it is not sealed at
  all. The exclusion errs toward NOT reporting a hit, which is the unsafe direction, and that is exactly
  why the anti-vacuity clause in §9 is not optional.
- **`H-oplog-6` — the identity also travels on the HTTP response body, and that is not asserted either
  way.** The refusal `/v1/provision/ingest` returns names the document too. That channel is the operator's
  UI, which is where `24SPILL-P1`'s second resolution says the operator's news belongs — but it is also
  a channel `gates/guard-output` owns and this unit does not. Recorded so the next round finds it stated
  rather than assumed.

## 11. Change log

*Created 2026-08-01. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a
frozen gate. §8 was the change log before amendment 1; it moved here so the sections stay in order.*

| Date | Change | Reason |
|---|---|---|
| 2026-08-01 | §6 rewritten from "deferred to acceptance" to the three mutants written, and their measured results | The acceptance ran. `--apply-all` 3/3 RED; `24OPLOG-P1` fix property 1 is DONE. |
| 2026-08-01 | **Amendment 1** — §9 adds `G-OPLOG-c` (the payload) and `G-OPLOG-d` (the refusal); §10 adds `H-oplog-4/5/6` | `24SPILL-P1` (HIGH) and `24SPILL-P3` (MED), prover pass 80: both are regressions on the fix this unit certified, and `G-OPLOG-b` **cannot** see the first — the defect maximises its assertion. This is the "acceptance exposed a hole in the protocol" case, the only ground `PROMPT-REVIEW.md` §4 allows a gate to be added on. `G-OPLOG-a`/`-b` are unchanged, still frozen, still green. |
