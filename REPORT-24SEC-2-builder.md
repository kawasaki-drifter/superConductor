# REPORT — `24SEC-2` built. `G-STOREk` + `G-STOREl` GREEN; ten frozen gates still GREEN.

*Builder round 24, at `980c75c9` (on `fe032745`, the reviewer's `24SEC-2` gate pass). Directed by
`REVIEW-24SEC-2-gate.md` §8 and the `gates/STORE/CONTRACT.md` change-log row dated 2026-07-31. Plan and
measurements in `TODO-24SEC-2-builder.md`.*

---

## 1. What I built

Two defence-in-depth guards on the digest→path derivation, one per stated owe. `services/inference/ollama_store.go`
only; no signature in any gate's surface changed, nothing under `gates/` touched.

| owe | what landed |
|---|---|
| **(1) SHAPE at the source** | `validateDigest` + a call on every digest entering the blob set in `loadManifest`, before the zero-blob check. A content address is `<algorithm>:<hex>` — a non-empty run of ASCII alphanumerics, then a non-empty run of hex digits. |
| **(2) CONTAINMENT at the derivation** | `blobPath` now returns `(string, error)` and refuses a derived path outside `<root>/blobs/`. `verifyBlob` returns that error **before the open**; `Available` returns false. |

One builder-owned fixture repair: `ollama_store_test.go`'s absent-blob case named `sha256:absent`, which the
shape rule now refuses for being non-hex. Replaced with a well-formed-but-never-written digest so the case
still exercises **absence** rather than passing for the wrong reason.

**On the shape rule's ceiling.** It asserts no length, no case and no algorithm name, matching `G-STOREl`'s
recorded restraint. That is not deference — it is load-bearing, and I measured why before writing it:
`gates/bounded-read/g_br_class_test.go:108` plants a real Ollama manifest naming `sha256:aa` / `sha256:bb`.
**A 64-character rule would have redded a frozen gate in another unit** over a property no finding asked for.

**On why containment anchors at `<root>/blobs/` rather than mirroring `manifestPath`'s `clean != root ||`
disjunct.** That disjunct admits the root itself. At this site a digest of `..` derives exactly `<root>`,
`os.Stat` succeeds on a directory with a non-zero size, and `Available` would report true. The blobs
directory is never a blob, so the guard is anchored one level in. Deliberate, not a transcription slip.

## 2. The state, by execution

| command | result |
|---|---|
| `go build ./...` · `go vet ./...` · `gofmt -l` | clean |
| `go test ./services/inference/` | `ok` |
| `go test -tags gate -v -count=1 ./gates/STORE/` | **12/12 PASS, and all twelve `=== RUN`** — `G-STOREk` and `G-STOREl` green, `G-STOREa..j` still green. Checked with `-v` because a SKIP reads `ok` (`24MUT-P7`, standing). |
| `go test -tags gate -count=1 ./gates/loadverify/ ./gates/bounded-read/` | both `ok` — the two neighbouring units that consume this file |
| `just gates` | **JUSTGATES_RESULT** |
| baseline at `fe032745` | RED, verbatim the reviewer's published lines — reproduced before I touched anything |

**Anti-shaping is mechanical:** the gates were written before the code, are RED against the pre-fix
implementation and GREEN now, and I did not edit them.

## 3. The measurement that matters most — and it FALSIFIES a claim in the gate row

I removed each half in turn **in a throwaway clone** and ran the two gates. This is the reviewer's owed
mutant pair, measured a round early.

| shape | containment | `G-STOREk` | `G-STOREl` |
|---|---|---|---|
| ✓ | ✓ | PASS | PASS |
| **✗** | **✓** | **FAIL** — *identity arm only* | FAIL (5/5) |
| ✓ | ✗ | **PASS** | **PASS** |
| ✗ | ✗ | FAIL (3 arms) | FAIL (5/5) — *the HEAD baseline* |

**Row 2 contradicts the row's stated attribution.** `REVIEW-24SEC-2-gate.md` §8 and the CONTRACT row both say:

> `G-STOREl`'s [mutant] reverts the shape check **alone** (reds `G-STOREl`, **leaves `G-STOREk` green by the
> sibling guard**, which is the attribution the split exists for)

Measured, reverting the shape check alone reds **both** gates. `G-STOREk` fails on its third arm:

```
gstorek_blob_digest_containment_test.go:162: Resolve("olmo3-traversing") succeeded and carries the
  traversing digest "sha256:../../../../OUTSIDE/operator-secret.txt" as a resolved BlobRef
```

**The cause is structural, not a tuning matter.** `G-STOREk`'s arms (1) PRESENCE and (2) CONTENT do pass
under containment alone — they route through `Available`/`verifyBlob`, which derive a path. Arm (3) IDENTITY
observes `Resolve`, **and `Resolve` never derives a path at all** — it parses the manifest and returns the
blob set. There is nothing for a containment check at the derivation to contain. **Arm (3) is a SHAPE
property living inside the gate labelled CONTAINMENT.**

Consequences the reviewer should have before writing the owed mutants:

- **The intended attribution does not exist in either direction.** No single-guard mutation reds `G-STOREl`
  without also redding `G-STOREk`, and (row 3) **no mutation of the containment guard alone reds anything at
  all.** A containment-only mutant would be VACUOUS — green over the mutation, which the exam reports as a
  silent no-op rather than a failure (`builder r21`'s law).
- `G-STOREk`'s owed mutant (**revert both**) is correct as written and reds — row 4.
- I am **not** proposing the gate be changed and I have not touched it. Arm (3) is a true and valuable
  assertion; only its attribution to containment is wrong. The honest options are the reviewer's: record that
  the shape-alone mutant reds both and why, or re-point the mutants. **`docs/03` §3 — this is the reviewer's
  file.**

## 4. Mutant casualties — predicted, then measured, and the prediction was INCOMPLETE

**Predicted in the plan before writing code: 2 rot (`gstored`, `gstoreh`), 8 live.**
**Measured in `gates/STORE`: exactly those 2 rot, 8 live.** Both are pinned to `Available`'s per-blob line
`info, err := os.Stat(s.blobPath(b.Digest))`, which a two-value `blobPath` cannot leave standing. They are
the same pair, at the same line, that the `23GATE-F1` reshape rotted — this CONTRACT's own change log
records that precedent.

**Then the tree-wide sweep found FOUR MORE, in `gates/bounded-read`, that I had not predicted:**

| mutant | how it depends on the line | measured |
|---|---|---|
| `g-br-h-the-streaming-read-opts-out-of-the-one-home` | **mutates** `\tf, _, err := artefact.OpenRegular(s.blobPath(digest))`, with an exact-line `grep -cxF` precondition | ROTTED |
| `g-br-i-o-nonblock-alone-is-not-a-decision` | **mutates** the same line | ROTTED |
| `g-br-f-nothing-asks-what-it-opened` | mutates `core/artefact/open.go`; **asserts that line as the BR-7 one-home witness** | ROTTED — *"over-applied — verifyBlob's use of the one home (BR-7) was disturbed"* |
| `g-br-j-the-append-opts-out-of-the-one-home` | same shape — mutates elsewhere, **witnesses that line** | ROTTED — same message |

**Total: 6 casualties.** `gates/L1.3` 9/9 and `gates/loadverify` 5/5 still apply.

**I scoped the prediction to `gates/STORE/mutants/` and that was the error.** The standing law is *sweep
`--verify-applies` TREE-WIDE after a refactor; rot crosses UNIT boundaries* (`REVIEWER 24COST-P7`). I applied
it — but one step too late for it to have been a prediction, which is the whole point of predicting.

**The four are structural and no shape available to me avoids them.** BR-7's "one home" invariant is
*expressed as that exact source line* in four scripts. Any containment check at the derivation that reaches
`verifyBlob` forces `blobPath` to return an error, which forces the call out of argument position, which
breaks the line. The one shape that preserves all six is containment checked at `loadManifest` beside the
shape rule — **not** what the row directed, and it loses the property the row wanted. **I followed the row
and did not substitute my own design.** Every mutant above is the reviewer's file; I have repaired none.

## 5. Two textual traps I found by reading the mutants as code, and dodged

Neither is visible from the finding, the gates or the CONTRACT.

**(a) `gstorei` proves its own mutation applied by `grep -q 'escapes store root'` returning FALSE.** Had I
reused that phrase in the new blob-containment refusal, `gstorei` would have rotted **silently in the worst
direction**: the mutation applies, and its self-check then declares it did not. The blob refusal is worded
*"escapes the store's blob directory"*.

**(b) `gstorei`'s block-matcher is `perl -0pi` with no `/g`, so it takes the FIRST match in the file — and
`blobPath` sits ~140 lines ABOVE `manifestPath`.** Had I written the containment block with `manifestPath`'s
variable names and message, `gstorei` would have mutated `blobPath` instead of its target: a mutation that
applies, passes its own grep, and certifies nothing. `blobPath`'s block is deliberately distinct — `blobsDir`
rather than `root`, and a different message.

Both dodges are confirmed by measurement: `gstorei` still applies, and `--verify-applies` on `gates/STORE`
reports rot for `gstored`/`gstoreh` only.

## HOLES

- **`H-24SEC-2-1` — `blobPath`'s containment guard is PROVABLY UNREACHABLE from production, and row 3 of §3
  measures it: no gate can red it.** Every digest reaching `blobPath` comes from `loadManifest`; a digest
  that satisfies the shape rule derives a name with no separator and no dot, so `filepath.Join` cannot leave
  the blobs directory. It is a barrier against a FUTURE widening of the shape rule — exactly what
  `G-STOREk`'s header claims for it ("holds even if a future format widens digest syntax") — so it is
  deliberate depth, not a false claim of reach. **But it is the shape of prover 45's *refusal present but
  unreached*, and the only thing separating them is the reviewer's recorded intent.** Named so it is never
  counted as an observed property, and so no future round mistakes it for certified.
- **`H-24SEC-2-2` — the trade the row did not price, stated so the reviewer can take it or refuse it.**
  Containment at `loadManifest` (beside the shape rule) rather than at `blobPath` would cost **zero** of the
  six mutant casualties in §4 and would keep BR-7's one-home witness line intact in four scripts across
  another unit. It would also lose what the row asked for: a guard at the derivation that every caller
  inherits without having validated first — which is precisely the argument `manifestPath`'s own
  defence-in-depth comment makes at the sibling site. **I built what the row directed.** Recording the
  alternative because the row was written without the four `bounded-read` anchors in view, and the reviewer
  may weigh it differently now that the cost is measured rather than assumed.
- **`H-24SEC-2-3` — the symlink residual (CONTRACT residual (a)) is untouched, and I confirmed from the code
  that neither half of my fix narrows it by an inch.** A symlink at a perfectly well-formed
  `blobs/sha256-<64hex>` satisfies the shape rule, satisfies the string-wise containment check (which judges
  the NAME), and `artefact.OpenRegular` fstats the descriptor for entry TYPE — a symlink to a regular file
  outside the root resolves to a regular file. `Available`'s `os.Stat` follows it too. The reviewer named
  this as prover work and not gated; this is the code-side confirmation that it is genuinely open rather
  than incidentally closed.
- **`H-24SEC-2-4` — `validateDigest` refuses a layer whose digest is the empty string, and no gate observes
  that.** `loadManifest` skips an empty **config** digest by an explicit `!= ""` test (a config blob is
  optional), but a **layer** entry with `"digest":""` previously entered the blob set as a `BlobRef` naming
  nothing and now fails closed. I believe that is right — `G-STOREf` refuses a manifest naming zero blobs, so
  a manifest naming a blob that is nothing is the same defect one level down — but it is a behaviour change
  no gate and no finding asked for, and I am flagging rather than hiding it.

## What I think is wrong, with the argument

Only §3: **the gate row's claim that reverting the shape check alone leaves `G-STOREk` green is false**, and
the split does not buy the attribution it was built for, because `G-STOREk`'s identity arm observes `Resolve`
— which has no derivation to contain. The gates themselves are sound and I have changed nothing in them.
`G-STOREl`'s scope restraint is not only right but load-bearing (§1). The two owes were stated precisely
enough to build from without a single ambiguity, which is why §5's traps were the only surprises worth the
name.
