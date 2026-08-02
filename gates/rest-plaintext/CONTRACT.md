# gates/rest-plaintext — CONTRACT

**The property, one sentence (docs/00 §1/§3):** every mission-derived byte on the durable volume is either
INSIDE the seal or is never durably written — and a completed zeroize reaches everything that is.

Authored during SESSION-TRACKB-SEAL Session 1, Step 3, as the session's explicitly authorised gate. It is
the **anti-snapshot half** of that session: the census in `CENSUS-TRACKB-SEAL-S1.md` fixes the writers that
exist *today*, and this unit is what makes writer N+1 visible the day it appears.

---

## §1 Why this unit exists when `gates/L2.3` G-L23e already claims it

G-L23e's own comment says: *"write a canary, zeroize, scan the WHOLE volume (DB, journal, WAL, temp,
scratch) — ZERO hits. Don't reason about where plaintext might be; search for it."* That sentence is the
right property and **it is not what that gate does.** It walks a `t.TempDir()` containing a
`seal.NewSealedStore` — a constructor with **no production caller at all** (it is one of the entries in
`gates/antipattern`'s A03 zero-caller ledger). So it observes a store the appliance does not use, in a
directory the appliance does not write to.

The consequence is not theoretical. Every member of the `24SPILL`/`24STAGE` family was durable mission
plaintext on the real volume, and **G-L23e was structurally incapable of seeing any of them**: the promoted
staging corpus (`24STAGE-P1`), the ingest pipeline's output on the operator log (`24SPILL-P1`), the guard's
second logger (`24SPILL-P6`), and the compute working root (`CENSUS-TRACKB-SEAL-S1 §4`). The gap is already
ledgered as `24CANARY-P1`. **This unit does not fix G-L23e** — `gates/` is the reviewer's and that row is
theirs. It stands beside it and observes the appliance instead of a fixture.

⭐ **A GATE THAT OBSERVES A FIXTURE OBSERVES THE FIXTURE'S PROPERTIES.** The claim in a gate's prose is not
what it measures; the object it is pointed at is.

## §2 The mechanism: EFFECT, not source

This unit does not enumerate writers. It plants a marker, runs the appliance's own destruction, and then
**searches the appliance's durable footprint for the marker's bytes.** That is the one thing a source census
structurally cannot do: it catches a writer regardless of which package, which build tag, or which
*language* wrote it — the reason the family kept escaping sweeps that were each complete for what they
looked at.

The marker is OPORD-shaped and high-entropy. It is searched for in every at-rest encoding the product may
apply (raw, three base64 variants, hex), for `24L23-F1`'s reason: **a scan that misses an encoded form
reports a false pass**, and a scan that reports a false pass is worse than no scan.

## §3 The two arms, and why neither alone is sufficient

**G-REST-a (deterministic, `-tags gate`) — runs every exam round.** It drives the REAL product mechanisms
(`knowledge.OpenSealed`, the real record append, the real staging tree, the real `services/sandbox` runner)
over a REAL run directory, composes the zeroize halves, and sweeps.

Its declared limitation, stated here rather than discovered later: **the half list is assembled BY THIS
GATE.** A half that `cmd/scd/main.go` forgets to compose is therefore invisible to this arm — which is
precisely the `24STAGE-P1` defect shape (*a destruction enumerated per-exit is short by whichever exit is
added next*), and precisely `r56`'s law that **a hermetic fixture cannot express the defect its own absence
creates.** §4's census arm and §5's live arm exist to close exactly that hole. This limitation is why this
unit is not one test.

**G-REST-b (the half census, `-tags gate`).** Reads `cmd/scd/main.go` as SOURCE and asserts that the set of
zeroize halves the product composes is the same set this gate composes. It is a source check inside an
effect unit, deliberately: it is the only thing standing between G-REST-a's green and a `main()` whose
composition has drifted from it. If they disagree, one of the two is wrong and the gate says which.

**G-REST-c (live, `-tags 'gate livegate'`) — the arm with no fixture in it.** Boots the REAL `scd` binary
with a sealed mission and an operator key, plants mission plaintext where the appliance's own writers put
it, fires a REAL signed zeroize through `POST /v1/operator/zeroize`, and sweeps the run directory. It
observes `main()`'s ACTUAL half composition by effect, so it does not inherit G-REST-a's limitation at all.

It needs macOS `hdiutil` (the RAM scratch) and nothing else — deliberately **no Ollama**: it never provisions
a corpus through the model, it plants the artefacts the ingest path promotes. A gate that needs a resident
model runs on hardware days; this property must be observable more often than that.

## §4 The sweep's perimeter, stated by its SAFE side

The sweep covers the **appliance's durable footprint**: the run directory and everything beneath it
(including `target.log`, the compute root and the provisioning staging tree) and the sealed store's
directory.

It is NOT the whole 926 GB volume, and this contract does not claim it is — that is the sentence G-L23e got
wrong. What is claimed is: *every directory this appliance is known to write to is swept in full.* A writer
that puts mission plaintext OUTSIDE this perimeter is not caught by this unit, and the honest consequence is
that **the perimeter is itself a maintained artefact**: when the census in `CENSUS-TRACKB-SEAL-S1.md` gains
a durable root, `footprintRoots` gains it too, or this gate silently narrows.

⭐ **A PERIMETER STATED AS A CLAIM ABOUT EVERYTHING IS A CLAIM NOBODY CAN CHECK.** Stated as a list, it can
be compared against the census.

## §5 Anti-vacuity — the obligation this unit owes itself

A sweep that finds nothing because nothing was ever there is a green that means nothing. Every arm therefore
asserts the marker **IS FOUND** in the footprint BEFORE the destruction runs, and fails as INCONCLUSIVE
rather than PASS if it is not. This is `G-L23f`'s discipline and it is not optional: the scan's own
precondition is the first thing a refactor breaks.

`target.log` is swept but deliberately **NOT planted**. Nothing in the product may write mission-derived
text to the durable diagnostic channel (`24SPILL-P1`, `24SPILL-P6`), so the correct state of that file is
clean — planting a marker there would be planting the defect and asserting the appliance tolerates it. If a
future logger leaks to it, this sweep reds, which is the whole point.

## §6 What must go RED (the recorded mutants)

| Mutant | Defect | Arms that must red |
|---|---|---|
| `g-rest-a-main-drops-the-compute-half` | `cmd/scd/main.go` stops composing `knowledge.ComputeHalf` | G-REST-b (census) and G-REST-c (live effect) |
| `g-rest-b-the-compute-half-destroys-nothing` | `knowledge.ComputeHalf`'s `Destroy` returns nil without destroying | G-REST-a and G-REST-c |

Both are EFFECT mutants on the product, not edits to this unit. `docs/03` §3: a gate is not accepted until a
recorded mutant makes it fail, and — the harder half — **a mutant reds by EFFECT, so it is EXECUTED, never
trusted from a prior round.**
