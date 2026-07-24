# REVIEW — 24SEC-1: path traversal in `parseTag`→`manifestPath`, gate + mutant

**HEAD `7708859`** (operator "decisions" commit, which also swept my in-progress gate/mutant into the tree —
see *My own errors / observations* below). Reviewer pass. Phase: an `OPEN · REVIEWER`-lane finding
(`24SEC-1`) with unbuilt reviewer work — a split-lane case where the builder fixed the code (`1d491f6`) and
the **gate** was owed to the reviewer. The builder's `REPORT-24SEC-1.md ## HOLES` named the owe precisely and
was right; the operator confirmed it by flipping `24SEC-1` to REVIEWER lane at `11b63a4`.

## What I did — gate added, mutant written, `--apply-all` verbatim

**Gate `G-STOREi`** (`gates/STORE/gstorei_tag_traversal_test.go`, `//go:build gate`,
`TestGStoreI_TraversalTagFailsClosed`). It observes the **effect** of the traversal defect, not a token:

- It **plants a genuine, fully resolvable artefact OUTSIDE the store root** — the manifest at
  `base/EVIL/latest` (a sibling of the store), its blobs written under the store's own `blobs/` dir so that a
  resolver which *reads the escaped manifest* also finds every blob present and non-empty, and reports the
  outside artefact `Available==true` / `VerifyArtefact==nil` against its true pin. This is the
  arbitrary-file-read the finding names, made concrete: if a `..`-tag escapes the root, the store serves a
  file it must never touch.
- The traversal tag is `../../EVIL`: `parseTag` joins `<repo>` under `<store>/manifests/`, so this cleans to
  `<store>/manifests/../../EVIL/latest` = `base/EVIL/latest`, outside the root.
- **EFFECT across every public method:** `Available`, `Resolve`, `Open`, `VerifyArtefact` all reach the
  filesystem through the single `loadManifest`→`manifestPath` choke point, so the gate drives all four and
  asserts each **fails closed** on the traversal tag. (`VerifyArtefact` is fed the outside manifest's *true*
  bare-hex pin, so a store that escapes the root would read it, hash it, match, verify its present blobs, and
  return `nil` — a genuine RED signal, not a mismatch artefact.)
- **Both halves:** a legitimate in-root tag (`olmo3-legit`, at the documented default manifest path) still
  resolves (`Available==true`, `Resolve` ok). A guard that refused *every* tag would pass the fail-closed half
  vacuously; this half is what makes the first mean anything.

**Anti-shaping proof — mechanical, NOT by reading the fix.** The fix already existed when I authored, so the
disease to avoid is a gate shaped to the fix's specific mechanism. The guarantee that it is not:

```
# GREEN at HEAD (1d491f6, fix present):
go test -tags gate -run TestGStoreI_TraversalTagFailsClosed ./gates/STORE/   ->  ok

# RED at the parent ff0ba27 (pre-fix) — swap in that commit's ollama_store.go, run, restore:
git show ff0ba27:services/inference/ollama_store.go > services/inference/ollama_store.go
go test -tags gate -run TestGStoreI_TraversalTagFailsClosed ./gates/STORE/
    --- FAIL: TestGStoreI_TraversalTagFailsClosed
        Available("../../EVIL")==true — a traversal tag escaped the store root and resolved an
        artefact OUTSIDE it (24SEC-1 arbitrary-file-read)
```

A gate that fails the pre-fix code cannot have been shaped to accept the pre-fix defect. The public-method
signatures (`Available`/`Open`/`Resolve`/`VerifyArtefact`) are unchanged across the fix, so the gate compiles
at both commits; only the internal `manifestPath` gained validation, which is exactly what the gate senses.

**Mutant** `gates/STORE/mutants/gstorei-revert-traversal-guard.{sh,gate}`: reverts **both** defence-in-depth
guards in `manifestPath` — the `validateTag` call and the post-`Join` containment check — restoring the
pre-fix primitive verbatim (parse → join → return). It reds by **EFFECT** (the planted escape reproduces), not
by compile: the signature is unchanged, `validateTag` stays defined (only its call site is removed — an
uncalled function is not a compile error), and `strings`/`os`/`fmt` remain used elsewhere in the file
(docs/04 #3 — a compile-red mutant proves nothing about the gate).

**`sh scripts/mutants.sh --apply-all gates/STORE` — verbatim:**

```
  gstorea-gguf-only-resolver.sh: RED  (gate TestGStoreA_MultiLayerArtefactResolves caught it, -tags 'gate')
  gstoreb-ignore-manifest-pin.sh: RED  (gate TestGStoreB_ManifestIdentityIsVerified caught it, -tags 'gate')
  gstorec-skip-blob-content-hash.sh: RED  (gate TestGStoreC_EveryNamedBlobIsVerified caught it, -tags 'gate')
  gstored-hash-inside-available.sh: RED  (gate TestGStoreD_AvailableIsCheap caught it, -tags 'gate')
  gstoree-available-skips-presence.sh: RED  (gate TestGStoreE_FailsClosed caught it, -tags 'gate')
  gstoref-blobless-manifest-loads.sh: RED  (gate TestGStoreF_EmptyArtefactFailsClosed caught it, -tags 'gate')
  gstoreg-open-still-gguf-only.sh: RED  (gate TestGStoreG_AvailableImpliesOpenable caught it, -tags 'gate')
  gstoreh-revert-size-guard.sh: RED  (gate TestGStoreH_AvailableImpliesNonEmptyBlobs caught it, -tags 'gate')
  gstorei-revert-traversal-guard.sh: RED  (gate TestGStoreI_TraversalTagFailsClosed caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

**9/9 RED**, `services/inference/ollama_store.go` restored clean, no stray temp-mutant commit. The eight
pre-existing STORE mutants still red (no regression from the added gate). Change-log row added to
`gates/STORE/CONTRACT.md`. **24SEC-1 is now `done` by the §7 bar: gate green + recorded RED mutant + this
reviewer pass.**

## Builder's `## HOLES` — resolved or deferred

1. **"No gate observes 24SEC-1, and I did not write one (§3)."** — **RESOLVED.** The builder correctly did not
   write it (the builder never writes `gates/`) and instead handed a precise, actionable owe. G-STOREi + its
   mutant discharge it, certified RED-at-pre-fix / GREEN-at-fix.
2. **"Whether 24SEC-1 should have been REVIEWER lane."** — **RESOLVED by the operator**, who flipped the lane
   to REVIEWER at `11b63a4` ("code fixed, gate owed"). The builder's split-lane read (fix = builder work, gate
   = reviewer work) was right; the single-lane ledger column could not express it, so the builder did the fix
   and flagged the gate. That is exactly the shape I engaged.
3. **"Out of scope, left unchanged: `loadout.go:53` `#nosec` and `blobPath`'s `#nosec`."** — **Concur, no
   action.** The finding scoped only `parseTag→manifestPath`; `loadout.go`'s `#nosec` is the operator
   `SC_LOADOUT` trust boundary and `blobPath`'s digest now comes from the confined manifest. There is no OPEN
   finding directing a gate there, so gating them would be inventing work. Recorded, not gated.

## What the builder was right about

- **The split-lane diagnosis** (fix = builder, gate = reviewer). Operator-confirmed. Load-bearing: it is why
  this pass had clean, well-scoped reviewer work waiting instead of a parked row.
- **It did NOT rationalise the fix as "preserving the gate-first window."** The REPORT explicitly pointed at
  the parent `ff0ba27` as the RED-at-HEAD anchor and said the gate is authorable against it. That is precisely
  the anti-shaping mechanism I used — the builder handed me the exact lever (a real pre-fix RED state in git)
  that lets a gate authored *after* the fix still prove it wasn't shaped to it. Right, and materially useful.
- **The single choke point** (`manifestPath` has one caller `loadManifest`; the four public methods all reach
  it and already fail closed on its error). I verified this by driving all four — each fails closed on the
  traversal tag — so guarding `manifestPath` genuinely closes the read primitive for every public method.

## My own errors / observations

- **The operator's git process swept my in-progress files into its own commit.** I authored
  `gstorei_tag_traversal_test.go` and `gstorei-revert-traversal-guard.sh` in the working tree; between my
  writing them and writing the `.gate`, the operator's `decisions` commit (`7708859`, a `git add -A`) picked
  up those two files, so they landed under an operator commit message rather than a `REVIEW(24SEC-1)` one. The
  content is exactly what I authored and certified (140-line test, 39-line `.sh`); the trail is honest but the
  attribution is muddied. Recorded so a future audit does not read "reviewer gate committed by operator" as an
  anomaly. This pass commits the remaining `.gate`, the CONTRACT change-log row, and this REVIEW.
- **Honest ceiling — defence-in-depth is not single-guard-observable.** The fix installs two independent
  guards (`validateTag` and the containment check); the escape is refused if *either* holds. An effect-level
  gate therefore cannot distinguish "one guard removed" from "both present" — so no single-guard mutant reds,
  and the certifying mutant reverts *both* (reproducing the finding). This is not a coverage gap I am hiding;
  it is what defence-in-depth *is*. Recorded in the gate comment, the mutant comment, and the CONTRACT.
- **Frontier note (git log vs session start).** HEAD moved `83a5e04 → 11b63a4 → 7708859` during this pass —
  two real operator commits (not stray temp-mutant commits; verified by `git show --stat`). Both reshaped
  `OPEN-FINDINGS.md`: `24L24-F1` → CLOSED, `24SEC-1` → REVIEWER lane (`11b63a4`); `23STORE-F3`/`F5` decisions
  and `24L24-F2` provenance decision, plus a `docs/06 §3` amendment describing this channel (`7708859`). I
  read the current rows, not a `REPORT`'s snapshot. I did **not** edit `OPEN-FINDINGS.md`.

## Reviewer frontier after this pass

The `24SEC-1` REVIEWER-lane residual is discharged (gate + mutant certified). Remaining `OPEN` rows are
BUILDER lane (`23STORE-F3`/`F5` bundled, `24L24-P1`) or OPERATOR/HELD (`23META-M1`, `24L24-F2`). No other
`OPEN · REVIEWER`-lane row and no green-but-unmutated gated unit remains for the reviewer. Frontier dry on the
reviewer side.
