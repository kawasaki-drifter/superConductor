# TODO — `24SEC-2` (builder round 24)

*Unit: `gates/STORE`, reopened gate-first at `79f0a5d9`. Gates `G-STOREk` (containment) + `G-STOREl` (shape),
both RED at HEAD. Directed by `REVIEW-24SEC-2-gate.md` §8 and the `gates/STORE/CONTRACT.md` change-log row
dated 2026-07-31.*

---

## 0. Baseline, reproduced before touching anything

`go test -tags gate ./gates/STORE/` at `fe032745` — RED, verbatim the reviewer's published lines:

```
--- FAIL: TestGStoreK_TraversingBlobDigestNeverReachesOutsideTheRoot
    Available("olmo3-traversing")==true — ... OUTSIDE the store root
    VerifyArtefact(...) failed closed but DISCLOSED the canary's sha256 in its refusal
    Resolve(...) succeeded and carries the traversing digest as a resolved BlobRef
--- FAIL: TestGStoreL_AManifestDigestThatIsNotADigestIsRefused   [5/5 arms]
```

All ten frozen gates `G-STOREa..j` PASS. This is the correct gate-first state.

## 1. The two owes (from the CONTRACT row, not restated from memory)

| | |
|---|---|
| **(1) SHAPE at the source** | refuse a non-digest in `loadManifest`, where the manifest is already judged for zero-blob-ness |
| **(2) CONTAINMENT at the derivation** | `blobPath` returns `(string, error)` and applies the same `Clean`+`HasPrefix(root+sep)` check `manifestPath` already performs |

Anti-vacuity arm that must stay green in **both** gates: an ordinary content-addressed artefact still
resolves, is available and verifies, **in the same store**.

## 2. The shape rule I will implement, and its ceiling

A content address is `<algorithm>:<hex>` where the algorithm is a non-empty run of ASCII alphanumerics and
the hex part is a non-empty run of hex digits. Nothing else.

**Why exactly this and not more.** The reviewer deliberately declined to freeze a LENGTH, a LOWERCASE
requirement or a fixed algorithm NAME (`REVIEW-24SEC-2-gate.md` §2, "scope I deliberately did not take"), so
the gate asserts none of them and neither will the code. **That restraint is not taste here — it is load
bearing**, and I measured why: `gates/bounded-read/g_br_class_test.go:108` plants a real Ollama manifest
naming `sha256:aa` / `sha256:bb`. A 64-character length rule would red a frozen gate in another unit. The
rule above accepts them (non-empty hex) and refuses all five of `G-STOREl`'s arms.

Refusal check against `G-STOREl`'s five arms, by construction:

| arm | why refused |
|---|---|
| `sha256:../../../../etc/hosts` | hex part holds `.` and `/` |
| `../../../../etc/hosts` | no `:` at all — no algorithm |
| `sha256:not-a-digest` | `n`,`o`,`t`,`-`,`g`,`s` are not hex digits |
| `sha256:` | empty hex |
| `sha256:/etc/hosts` | `/` is not a hex digit |

and `sha256:<64 lowercase hex>` is accepted (both-half arm).

## 3. Blast-radius sweep — done BEFORE writing code, because a shape check is a whole-corpus change

Every digest literal that can reach `inference.loadManifest`, swept across the tree:

| site | value | verdict |
|---|---|---|
| `gates/bounded-read/g_br_class_test.go:108` | `sha256:aa`, `sha256:bb` | **accepted** (hex, non-empty) — and the length rule I did not write is why |
| `gates/bounded-read/g_br_streaming_test.go:78` | derived by `digestOf` | accepted |
| `gates/loadverify/glv_loadpath_test.go:96` | derived from content | accepted |
| `gates/STORE/*` (all ten frozen) | derived from content | accepted |
| `gates/guard-output`, `gates/provision*`, `gates/L1.1`, `gates/L2.6` | loadout `Entry.Digest`, never an Ollama manifest layer | not on this path |
| **`services/inference/ollama_store_test.go:131`** | **`sha256:absent`** | **REFUSED — my own non-gate test; fixture repair owed (§5)** |

No gate breaks. One builder-owned test fixture does.

## 4. Predicted mutant casualties — stated BEFORE the change, to be measured after

*(The standing law: predict a fix's casualties in the PLAN, measure them after. `REVIEW-r22-accept` /
`builder-r19`.)*

Changing `blobPath` to `(string, error)` forces `Available`'s per-blob line to stop reading
`os.Stat(s.blobPath(b.Digest))`. Two frozen mutants are pinned to that exact text:

| mutant | anchor | prediction |
|---|---|---|
| `gstored-hash-inside-available` | `info, err := os.Stat(s.blobPath(b.Digest))` + next line | **ROTS** — perl will not match; its replacement would also leave `path` unused (a compile-red, which `docs/04` #3 forbids) |
| `gstoreh-revert-size-guard` | same two lines | **ROTS** — same anchor |
| `gstoree-available-skips-presence` | `if err != nil \|\| info.Size() == 0 {` **only** | **SURVIVES** — that line stays byte-identical, and `err`/`info` stay used under its `false &&` short-circuit |
| `gstorea` | `\t\tblobs = append(blobs, BlobRef{Digest: l.Digest})` | **SURVIVES** — I insert the validation *before* the append, at the same indent; the anchored line stays byte-identical |
| `gstoref` | `if len(blobs) == 0 {` | **SURVIVES** — kept verbatim, and still reached (a blobless manifest has no digest to validate) |
| `gstoreb`, `gstorec`, `gstoreg`, `gstorei`, `gstorej` | untouched sites | **SURVIVE** |

**Predicted: 2 rot, 8 live. MEASURED: 2 rot, 8 live in `gates/STORE` — prediction met.** This is the same
pair, at the same line, that the `23GATE-F1` `Size()>0` reshape rotted — recorded in this CONTRACT's own
change log. A mutant is not a frozen gate and I must not touch `gates/`; the reviewer re-expresses them at
acceptance. **I do not route around the reviewer's stated shape to save them** — `blobPath` returning
`(string, error)` is ONE HOME for the derivation, and a second checked-variant beside an unchecked one is
the two-resolvers defect this CONTRACT already closed once (F2).

**But the prediction was INCOMPLETE. See §4b.**

## 4b. Where the prediction was WRONG — four more, in another unit

I scoped the casualty prediction to `gates/STORE/mutants/` and that was the error. `verifyBlob`'s open line
is an anchor for **four mutants in `gates/bounded-read`**, and I found them only by sweeping tree-wide
*after* the change — the standing law (*rot crosses UNIT boundaries*, `REVIEWER 24COST-P7`) applied one step
too late to have been a prediction.

| mutant | relationship to the line | measured |
|---|---|---|
| `g-br-h-the-streaming-read-opts-out-of-the-one-home` | **mutates** `\tf, _, err := artefact.OpenRegular(s.blobPath(digest))` (exact-line `grep -cxF` precondition) | ROTTED |
| `g-br-i-o-nonblock-alone-is-not-a-decision` | **mutates** the same line | ROTTED |
| `g-br-f-nothing-asks-what-it-opened` | mutates `core/artefact/open.go`; **asserts that line as the BR-7 one-home witness** | ROTTED — *"over-applied — verifyBlob's use of the one home (BR-7) was disturbed"* |
| `g-br-j-the-append-opts-out-of-the-one-home` | same — mutates elsewhere, **witnesses that line** | ROTTED — same message |

**Total measured casualties: 6** — `gstored`, `gstoreh` (STORE) + the four above (bounded-read).
`gates/L1.3` 9/9 and `gates/loadverify` 5/5 still apply.

**It is STRUCTURAL, and no shape available to me avoids it.** BR-7's "one home" invariant is *expressed as
that exact source line* in four places. Any containment check at the derivation that reaches `verifyBlob`
forces `blobPath` to return an error, which forces the call out of argument position, which breaks the line.
The only shape that preserves all six is containment checked at `loadManifest` beside the shape rule — which
is **not** what the row directed, and which loses the property the row wanted (a guard at the derivation,
inherited by every caller). **I followed the row.** The trade is in `## HOLES` for the reviewer, who owns the
mutants and did not have this cost in view when writing it.

## 5. Two textual traps found by reading the mutants, not by reasoning

**(a) `gstorei` greps `escapes store root` to prove its own mutation applied.** Its verifier is
`if grep -q 'escapes store root' "$f"; then echo "containment check is still present"; exit 1`. If my new
blob-containment refusal reuses that phrase, `gstorei` **rots silently** — the mutation applies and its
self-check then declares it did not. **So the blob refusal must not contain the string `escapes store
root`.** I will word it *"escapes the store's blob directory"*.

**(b) `gstorei`'s perl block-matcher runs on the whole file with no `/g`, so it hits the FIRST match — and
`blobPath` is 140 lines ABOVE `manifestPath`.** If I write the containment block with `manifestPath`'s
variable names and message, `gstorei` would mutate `blobPath` instead of its target: a mutation that applies,
passes its own grep, and points at the wrong function. **So `blobPath`'s block must be textually distinct** —
different variable name (`blobsDir`, not `root`) and a different message.

Neither of these is visible from the finding, the gate, or the CONTRACT. Both come from reading the mutant
scripts as code.

## 6. Order of work

1. [x] Reproduce the RED baseline; sweep the blast radius; read all ten mutants. *(§0, §3, §4, §5)*
2. [ ] `validateDigest` + its call in `loadManifest`, before the zero-blob check. **Shape.**
3. [ ] `blobPath` → `(string, error)` with containment anchored at `<root>/blobs/`. **Containment.**
4. [ ] Thread the error through the two callers: `verifyBlob` (return it — *before* the open) and
   `Available` (`return false`).
5. [ ] Repair `ollama_store_test.go:131`'s `sha256:absent` fixture to a well-formed-but-absent digest, so it
   still tests ABSENCE and not shape.
6. [ ] `go build ./...` · `go vet ./...` · `go test ./services/inference/`
7. [ ] `go test -tags gate ./gates/STORE/ ./gates/loadverify/ ./gates/bounded-read/` — the new two GREEN,
   the ten frozen still GREEN, no collateral in the two neighbouring units.
8. [ ] `just gates` — expect **52 ok / 1 FAIL** (A03 ledger = 14, the committed-RED ledger).
9. [ ] Commit (paths explicit — never `git add -A`), then measure the mutant casualties against the
   prediction with `--verify-applies` over the **committed** tree.
10. [ ] `REPORT-24SEC-2-builder.md` with `## HOLES`.

## HOLES

- **`H-24SEC-2-1` — after the shape fix, `blobPath`'s containment guard is PROVABLY UNREACHABLE from
  production, and I am recording that rather than letting it read as coverage.** Every digest that reaches
  `blobPath` comes from `loadManifest`, and a digest that passes the shape rule is `<alnum>:<hex>` → the
  `:`→`-` replacement yields a name with no `/` and no `.`, so `filepath.Join` cannot leave the blobs
  directory. The guard is therefore a barrier against a FUTURE widening of the shape rule, exactly as
  `G-STOREk`'s header says ("the half that holds even if a future format widens digest syntax"). It is
  deliberate depth, not a false claim of reach — but it is the shape of `prover pass 45`'s *refusal present
  but unreached*, and the difference is only the reviewer's recorded intent. **Named so it is never counted
  as an observed property.**
- **`H-24SEC-2-2` — no single-guard mutant can red `G-STOREk`, and the reviewer already owns this.** Both
  halves refuse `G-STOREk`'s traversing digest, so reverting either alone leaves it green; the CONTRACT row
  says `G-STOREk`'s mutant reverts BOTH. `G-STOREl`'s `non-hex` arm is the one that attributes to shape
  alone. Recorded here only so the measured casualty list is read against the right expectation.
- **`H-24SEC-2-3` — the symlink residual (CONTRACT residual (a)) is untouched by this work and my fix does
  not narrow it by one inch.** A symlink at a perfectly well-formed `blobs/sha256-<64hex>` passes the shape
  rule and passes the string-wise containment check, and `artefact.OpenRegular` fstats the descriptor for
  entry TYPE — a symlink to a regular file outside the root resolves to a regular file. `Available`'s
  `os.Stat` follows it too. The reviewer named this as prover work and not gated; I am confirming from the
  code that it is genuinely open, not incidentally closed by either half of this fix.
