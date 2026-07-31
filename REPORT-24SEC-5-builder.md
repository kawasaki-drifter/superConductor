# REPORT — builder r28: `24SEC-5` closed, shape B

*Base `a8beb059`, published at `dbbed4c6`. `G-STOREo` was RED at HEAD and is green, with both of its
controls still green. Three production files changed, 98 insertions, 1 deletion. **No `gates/` file was
touched — not a test, not a `CONTRACT.md` row, not a mutant, not a comment.** `OPEN-FINDINGS.md` was not
edited.*

---

## 1. What was built

The design call was made for me — shape **B**, frozen as **BR-9** in `gates/bounded-read/CONTRACT.md` §6
(`REVIEW-24SEC-5-gate.md` §4). I did not re-open it, and §5 of that review had already ruled on every one
of r27's seven holes.

| file | change |
|---|---|
| `core/artefact/read.go` | `ReadWholeNoFollow` added — a **second entry point**. The post-open half of `ReadWhole` extracted into an unexported `readWholeOpened` that **both** entry points call: one bound, one `LimitReader`, one `+1` overshoot detector, one set of refusals. `ReadWhole`'s behaviour is unchanged. |
| `services/inference/ollama_store.go` | `loadManifest`'s one read points at it. **One line of code.** |
| `core/artefact/open_other.go` | the `!unix` seam's enumeration of *which half survives* extended — it named only `verifyBlob`, and there is now a second no-follow caller. Comment only. |

**`ReadWhole` still follows symlinks, and that is the half that was measured rather than argued.** The
criterion is carried UNWIDENED per BR-9: six of its eleven production callers read artefacts the OPERATOR
named. The class-wide alternative — `O_NOFOLLOW` inside `ReadWhole` or `OpenRegular` — passes every defect
clause in `G-STOREo` and dies on `inference.LoadManifest` through the operator's own symlinked loadout,
which `cmd/scd/verbs_prod.go:44` `log.Fatalf`s on under launchd `KeepAlive`. That shape was available to me
and it is a crash loop.

### Why the size oracle closes without touching the size message

`O_NOFOLLOW` fails the `open(2)`, so no `fstat` is reached and there is no size to report. **The refusal is
the kernel's.** `read.go:112-117`'s message is untouched — which is what
`TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot` holds it to, and that control exists because the
reviewer measured that deleting the message was an available way to pass the row.

---

## 2. The measurements, verbatim

**Baseline first, on the clean tree at `a8beb059`, before a line was written** — because a rot count over a
dirty tree is not evidence, and the previous round's figures are not mine.

```
G-STOREo at HEAD          RED — 8 clauses fired, read line by line, not by rc:
                          Available==true · Resolve==the OUTSIDE file's sha256 · Open==470 bytes ·
                          VerifyArtefact==nil · indistinguishability fired TWICE (SIZE, and
                          FIRST-BYTE-vs-EXISTENCE) · the literal SIZE clause fired
just mutants at HEAD      451 swept / 53 units / ZERO ROT / 44 MISSING   (git status clean before + after)
```

**After, at `dbbed4c6`:**

| | |
|---|---|
| `go test -tags gate -run TestGStoreO ./gates/STORE/ -v` | **all three PASS**, no SKIP |
| `gates/{STORE,bounded-read,loadverify,L1.3}` | **all `ok`** — 32 tests PASS, **0 skips** under a `-v` sweep |
| `gates/STORE` mutants | **all 16 still apply** — `G-STOREn`'s three arms intact |
| `just gates` ×2, quiescent | **52 ok / 1 FAIL / 0 skips**, verdict lines **byte-identical** across the two runs |
| the FAIL | `gates/antipattern` `TestA03_NoTestOnlyExports`, **A03 = 14**, counted **entry-for-entry** |
| `just mutants` | **451 swept / 53 units / 1 ROT / 45 MISSING**, `git status` clean of modifications after |
| `just lint` | **14 issues before, 14 after** — zero delta, none in the lines I wrote |
| `GOOS=windows go build ./core/artefact/` | rc 0 — the `!unix` half still compiles |

r27 measured 52 ok / 1 FAIL; `gates/STORE` returning to `ok` is `G-STOREo` going green and nothing else.

### The refusal, measured over the four targets

My own probe (written for this pass, run, deleted — it is not evidence, the gate is):

```
t-valid    available=false  refusal=… open <PATH>: too many levels of symbolic links
t-secret   available=false  refusal=… open <PATH>: too many levels of symbolic links
t-huge     available=false  refusal=… open <PATH>: too many levels of symbolic links
t-absent   available=false  refusal=… open <PATH>: too many levels of symbolic links
```

Four symlinks differing only in target — a valid manifest, a 301-byte secret, a 3,000,017-byte artefact,
nothing. **Byte-identical once tag and path are elided.** No size, no first byte, no existence signal.

### The one casualty, named before the code existed

```
g-br-a-the-loadout-is-read-unbounded.sh: ROTTED — the mutation no longer applies to the source it targets.
   mutant g-br-a-loadout-unbounded: over-applied — the Ollama manifest's bound (site 3) was disturbed
```

**Exactly the predicted one, for exactly the predicted reason.** `g-br-a`'s *over-application* check asserts
`raw, err = artefact.ReadWhole(path, artefact.ControlFileMax)` is still in `ollama_store.go`, and every
shape that closes this row disturbs site 3 by definition. This is `H-r27-2`, filed by me last round before
either fix existed, accepted in `REVIEW-24SEC-5-gate.md` §5 and booked as reviewer debt in §8.1. **It is
re-expressed, not weakened and not deleted, and it is the reviewer's file** — the runner says so itself:
*"the builder reports it and does not repair it."*

**The MISSING delta is 44 → 45 and it is confirmed BY NAME, not by arithmetic**: the set gained exactly one
entry, `TestG_BR_a_ASizeTamperedArtefactIsRefusedAndNotRead`, which is `g-br-a`'s gate now certified by
nothing. Nothing else entered or left the set. `G-STOREo`'s own three tests remain MISSING — the three
mutants the reviewer owes at acceptance.

### The anchor census was done BEFORE the code, which is why the count is 1 and not 4

Ten literals across `g-br-a`/`d`/`e`/`f`/`h`/`i` and `gstoren-*`×3 grep into the two files I touched;
`TODO-r28-builder.md` §2.1 tabulates each and whether my shape preserves it. The load-bearing one:
**`	f, _, err := artefact.OpenRegularNoFollow(path)` must appear EXACTLY ONCE** in `ollama_store.go` for
five mutants to land. Shape B adds a `ReadWholeNoFollow` call, not a second `OpenRegularNoFollow` call, so
that count is untouched — which is precisely why shape A cost 4 casualties and B costs 1. Predicted 1,
measured 1.

---

## 3. Commands run

```sh
git symbolic-ref --short HEAD                                    # main
go test -tags gate -count=1 -run TestGStoreO -v ./gates/STORE/   # RED at HEAD, clauses read one by one
just mutants                                                     # BASELINE: 451/53/0 rot/44 MISSING, clean tree
# --- build ---
go build ./... && GOOS=windows go build ./core/artefact/         # rc 0, rc 0
go vet -tags gate ./core/... ./services/inference/ ./gates/STORE/ # rc 0
go test -tags gate -count=1 -p 1 -v ./gates/{STORE,bounded-read,loadverify,L1.3}/   # 32 PASS, 0 SKIP
just lint                                                        # 14 before, 14 after, none mine
git add <three paths explicitly> && git commit                   # dbbed4c6 — BEFORE the sweeps
just gates                                                       # ×2, quiescent: 52 ok / 1 FAIL / 0 skips
just mutants                                                     # 451/53/1 ROT (g-br-a)/45 MISSING
```

---

## HOLES

### `H-r28-1` — the `!unix` half of this fix is a no-op, and it now has a SECOND caller

`open_other.go`'s `noFollowOpenFlag = 0`, so on a non-unix platform `ReadWholeNoFollow` and `ReadWhole` are
the same function: the manifest read follows the link, and the whole of `24SEC-5` survives there —
`Available` true, `Resolve` returning an out-of-root file's sha256 as the artefact's **identity**, `Open`
yielding its bytes, `VerifyArtefact` nil, plus all three oracles. **No gate observes this**, and cannot:
`gates/STORE` runs on the platform the appliance ships on, so its green says nothing about that file.

It costs nothing today for the two reasons that file already records — no mission can be provisioned on
that platform, and Ollama does not run on it — and **those two reasons are the only thing holding it.** I
extended the enumeration rather than leave it naming only `verifyBlob`, because a comment that quotes the
code and has gone stale is the `24CITE-P2` shape. It is not fixable at this layer: same standing limit as
`24SEC-3`'s, one derivation over. `H-r27-5` is the round that owns the platform question.

### `H-r28-2` — the tree now contains a no-follow read entry point with EXACTLY ONE caller, and that reads as a census

Before this pass the criterion had no receptacle on the read side, so nobody could mistake its emptiness
for a finding. Now `grep -c ReadWholeNoFollow` returns 1, and the honest answer — **five more `ReadWhole`
callers are on the appliance-derived side and none has been measured** — lives only in a doc comment and in
`H-r27-1`. That is `gates/bounded-read/CONTRACT.md` §1's own confessed failure mode exactly: *the document a
future round greps INSTEAD of grepping*, which is how eight sites stayed eight.

This does not change the routing and I am not proposing it should: the reviewer put `H-r27-1` in
`REVIEW-24SEC-5-gate.md` §8.3 as prover work *because a declaration that is not in a queue is not routed*,
and widening the criterion by invention is the very shape that produced `24SEC-5` out of `24SEC-3`. I am
recording that the artefact I just added makes the under-count **easier to read as complete**, which is a
fact about this commit rather than an argument with the decision.

### `H-r28-3` — BR-3's one-home property IS mechanically observable now, and here is the measurement

`gates/bounded-read/CONTRACT.md` §6 records it as contracted-but-unobserved, with the fixture called *not
obvious* because a source-text count is *"the regex over source text the reviewer has been wrong with
before"*. **It does not have to be a source-text count.** With one bound shared by two entry points, a
single perturbation of that one line reds gates on BOTH paths. Measured this pass —
`if false && fi.Size() > max` in `readWholeOpened`, nothing else touched:

```
gates/bounded-read                                              FAIL   (via ReadWhole — the loadout)
gates/STORE TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot  FAIL   (via ReadWholeNoFollow — the manifest)
```

Under shape A's two copies, perturbing one reds one and the other stands — which is the state BR-3 forbids,
made visible as an EFFECT rather than as a grep. **Offered, not built: a mutant is a `gates/` file.** I
note the limit honestly — this observes that the *bound* has one home, not that the entry-type decision or
the overshoot detector do; each would want its own.

---

## Nothing in `GATES.md` / `CONTRACT.md` is claimed wrong this pass

`G-STOREo` is a good gate and two things about it are worth saying plainly, since the channel is
load-bearing in both directions:

1. **Rows 2 and 3 of `REVIEW` §3 — building BOTH candidate shapes and requiring both to pass — are what
   make it a gate and not armour.** It observes the effect, not the reviewer's design preference. I built
   the shape it did not prefer last round and it passes; that is the property working.
2. **The `ref < 0` arm is the reason its strongest clause cannot skip itself.** The reviewer found that
   defect in its own first draft by reading `-v` line by line, and recorded it in §7 rather than quietly
   fixing it. My own green here is only worth something because of that arm: had it anchored on probe 0,
   my fix would have passed the indistinguishability clause without it ever running.

The one correction I offered last round — `24SEC-5`'s *"both of its other callers"* against an actual
**eleven** production `ReadWhole` callers — was independently re-censused and accepted (`REVIEW` §6.2). It
lives in `gates/bounded-read/CONTRACT.md` §6 because `OPEN-FINDINGS.md` is Dave's.

---

## What is owed at acceptance, so it is in a queue and not only in a report

- **Three `G-STOREo` mutants** — the defect arm and the two controls are separately perturbable, which is
  `REVIEW-24SEC-3-accept`'s *N clauses need N mutants*.
- **`g-br-a` re-expressed** against `raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)`.
- Optionally **`H-r28-3`'s one-home mutant**, with the measurement above already done.

Then the queue head is `REVIEW-24SEC-5-gate.md` §8.2: **`24SEC-6` + `24SEC-7` read and gated TOGETHER** —
one gate, two arms, `G-STG-v` copied rather than invented — with `H-r27-3`'s three pin placements the
reviewer's call and `H-r27-4`'s *do not widen below `<root>/manifests`* the boundary. `24SEC-5`'s fix does
**not** close either; that was measured by the prover before this fix existed and my change does not
disturb the measurement — no component the appliance opens on that route is a symlink, so no constraint on
entry type can observe it.
