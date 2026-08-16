# REVIEW r145 — `24ENTAIL-P1` / `gates/entail-respawn-reverify` (`G-ERR`) ACCEPTED — mutant pass, plus a
# third gate arm (`G-ERR-c`) added at acceptance to close the gap `CONTRACT.md` §5.4 recorded and deferred

Starting state: `8858e2730` (prover: out-of-loop pass, round 172) — the immediately prior commit is
`f00503bf5` (`REPORT-24ENTAIL-P1.md`, the builder's fix). Per §2 of the reviewer prompt: `git log -8`,
`docs/README.md`, `REPORT-24ENTAIL-P1.md`, `OPEN-FINDINGS.md`.

## Phase triage

`gates/entail-respawn-reverify`'s two gates (`G-ERR-a`/`-b`) were both green (verified by re-running them
myself before touching anything) and `gates/entail-respawn-reverify/mutants/` did not exist — **phase A,
ACCEPTANCE (`docs/03` §3.A)**. Only now did I read `services/entail/client.go`; the gates were frozen and
green, so reading it could not shape them.

## What I did

Read `services/entail/client.go` (the builder's `58bf29f83`). `spawnLocked` re-verifies all four `Pinned`
artifacts (`bin`, `ortLib`, `model`, `tokenizer`) identically, in one loop, against the digest each was
constructed with — no bin-specific branch. That is wider than the two frozen arms exercise: `CONTRACT.md`
§5.4 named this in advance ("a fix that reverifies `bin` but not `ortLib`/`model`/`tokenizer` on respawn
PASSES both arms as written... If the accepting reviewer wants that gap closed, it is a THIRD arm, added at
acceptance under `docs/03` §2's 'the acceptance itself exposed a hole' clause"), and the builder's own HOLES
flagged the same thing from the other side ("inferred from reading the loop, not measured by a third arm").

That is exactly the clause's carve-out — the acceptance reading is what exposed the fix's actual (wider)
shape — so I added **`G-ERR-c`**: identical structure to `G-ERR-a`, except it tampers `ortLib`'s content
between the two outer calls instead of `bin`'s. Confirmed it is green at HEAD (`8858e2730` + the fix) before
writing any mutant against it — a new arm that fails at authoring time would be a bad arm, not a caught
defect.

```
$ go test -tags gate -count=1 -v ./gates/entail-respawn-reverify/...
--- PASS: TestGERRa_ATamperedRespawnMustNotGovernTheVeto
--- PASS: TestGERRb_ALegitimateRespawnMustStillSelfHeal
--- PASS: TestGERRc_ATamperedNonBinaryArtifactRespawnMustNotGovernTheVeto
PASS
```

## Mutants written — all five of `CONTRACT.md` §5's hypotheses, measured, not assumed

| mutant | hypothesis | mechanism | gate it must redden |
|---|---|---|---|
| `g-err-a-strip-respawn-verification.sh` | §5.1, the shipped defect reproduced | digest comparison made inert (`&& false`) | `G-ERR-a` |
| `g-err-b-refuse-every-respawn.sh` | §5.2, the degenerate | every call after the first (`c.cmd != nil`) refuses unconditionally | `G-ERR-b` |
| `g-err-c-compare-against-self.sh` | §5.3, checks the wrong thing | compares `got` against `got` (freshly re-read), not the digest `Activate` originally pinned | `G-ERR-a` |
| `g-err-d-log-not-refuse.sh` | §5.5, logged not refused | mismatch branch logs to stderr, drops the `return` | `G-ERR-a` |
| `g-err-e-bin-only.sh` | §5.4, the gap this pass closed | re-verification loop narrowed to `{c.bin}` | `G-ERR-c` (new) |

§5.1 and §5.3 are behaviourally identical under these arms (both make the check permanently pass) but are
genuinely distinct code shapes — one openly deletes the check, the other keeps a real-looking comparison
that happens to be a tautology. Kept both because a reviewer skimming a diff would catch the first and might
not catch the second; the gate does not care which shape reached it, which is the point.

```
$ sh scripts/mutants.sh --apply-all gates/entail-respawn-reverify
  g-err-a-strip-respawn-verification.sh: RED  (gate TestGERRa_ATamperedRespawnMustNotGovernTheVeto caught it, -tags 'gate'; GREEN before the mutation)
  g-err-b-refuse-every-respawn.sh: RED  (gate TestGERRb_ALegitimateRespawnMustStillSelfHeal caught it, -tags 'gate'; GREEN before the mutation)
  g-err-c-compare-against-self.sh: RED  (gate TestGERRa_ATamperedRespawnMustNotGovernTheVeto caught it, -tags 'gate'; GREEN before the mutation)
  g-err-d-log-not-refuse.sh: RED  (gate TestGERRa_ATamperedRespawnMustNotGovernTheVeto caught it, -tags 'gate'; GREEN before the mutation)
  g-err-e-bin-only.sh: RED  (gate TestGERRc_ATamperedNonBinaryArtifactRespawnMustNotGovernTheVeto caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Run in the foreground, to completion, scoped to `gates/entail-respawn-reverify` (not a bare `./gates/...`).
`git status --short` clean afterward — no residue. Also reran, post-sweep: `go test -tags gate -count=1
./gates/entail-respawn-reverify/... ./gates/entail-activation/...` (both green), `go build -tags gate ./...`,
`gofmt -l services/entail/ gates/entail-respawn-reverify/` (clean), `go vet -tags gate ./...` (clean).

**`gates/entail-respawn-reverify` is DONE** — every recorded mutant reddens its gate, both halves of the
"rejects a bad diff / doesn't reject a good one" property hold (`-b` and `-c`'s own baseline-green runs are
the second half), and the fix's actual (wider-than-originally-gated) reach is now itself gated rather than
inferred.

## The builder's HOLES, resolved

From `REPORT-24ENTAIL-P1.md` (`24ENTAIL-P1` half only — the `24TRIP-P25` half is unrelated to this unit):

- **`gates/antipattern/g_a03_ledger_test.go:59`'s stale comment naming the old `docs/design/
  export-nli-onnx.py` path.** Confirmed the builder is right that this is now stale (the file moved to
  `ingestion/export_nli_onnx.py` under the same pass's `24TRIP-P25` half) and correctly left it for me
  (`gates/` is reviewer-owned). **Deferred, not fixed**: it is prose inside a comment on an unrelated gate
  (`TestA03_NoTestOnlyExports`'s A05-zoning sibling test), not `G-ERR`'s surface, and touching it is not
  "the acceptance itself exposed a hole in the protocol" — it is a stale path string with zero effect on any
  verdict. Recording it here so it does not silently vanish; whoever next touches `gates/antipattern/`
  should correct it in the same pass.
- **`CONTRACT.md` §5.4's named gap ("only the bin artifact is exercised by -a/-b").** Resolved this pass —
  see above. `G-ERR-c` closes it rather than leaving it inferred.
- **The full `just tripwire`/`just gates` sweep not run by the builder.** Not my job to backfill; my own
  scoped runs above cover everything this pass touched (`services/entail/`, `gates/entail-respawn-reverify/`,
  `gates/entail-activation/`, `gates/antipattern/`'s two relevant tests).
- **`24SEDEF-P1` / `se-custody-default`.** Untouched — out of this unit's scope, still blocked on Dave's word
  per `REVIEW-r144`. Nothing this pass changes that.

## Anything the builder was right about

The builder's own §5.4 HOLE ("inferred from reading the loop, not measured by a third arm... `CONTRACT.md`
§5.4 already flags this as the accepting reviewer's call, not mine to add") was exactly correct and exactly
what I did — naming the gap without fixing it, and naming whose job closing it was, is the reason this pass
took one commit instead of a round of back-and-forth. Also correct: `NewClient`'s signature change
(`Pinned`×4) not touching `CONTRACT.md`'s frozen §2 surface (`entail.Activate`/`grounding.ChunkBacksClaim`
only) — checked this myself against the contract text and it holds; `NewClient` is not named there.

## My own errors, named

None caught this pass beyond the ordinary calibration work (writing `G-ERR-c`, confirming it green at HEAD
before trusting it, then confirming each mutant's baseline was green before its own RED — all shown above,
not asserted).

## Next

No `REPORT-*.md` newer than `f00503bf5` exists — the builder is not mid-unit on anything else I can see.
`24TRIP-P25`'s `Status` field and `24SEDEF-P1` remain Dave's / blocked, per `REVIEW-r144`. Per `BUILD-QUEUE.md`
the active queue head is Q0 (`24GROUND-Q1` (b)-redirect, U2→U5) — U1 is landed; nothing in this pass's scope
bears on it. Next reviewer round should check `OPEN-FINDINGS.md` for fresh prover rows before assuming phase
D.
