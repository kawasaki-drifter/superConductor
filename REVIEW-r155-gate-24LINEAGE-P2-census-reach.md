# REVIEW r155 — gate `24LINEAGE-P2`: the model-lineage census reaches what its stated property says it reaches

Under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19). Everything below is **delegated**, not
operator-reviewed. Reviewer lane. Phase C-shaped: the unit is an OPEN REVIEWER-lane row, gate first.

## Phase triage

No queued unit is gateable (`24RETR-P21` is parked behind D-4/D-5 at the operator; the builder committed nothing
after `ade3d0043`). `just tripwire` is GREEN at HEAD. That is Phase D — except `OPEN-FINDINGS` `24LINEAGE-P2`
(prover pass 178) is an OPEN row whose lane is REVIEWER, "gate first", and the prompt treats such a row exactly
like a frontier unit. `24LINEAGE-P1` (the same pass) is an OPERATOR question routed at D-5; **not touched**.

## What I did

New unit `gates/lineage-census/`: `CONTRACT.md` + four gate files (`helpers_test.go`, `g_lin_ab_…`, `g_lin_cd_…`,
`g_lin_efg_…`), all `//go:build gate`. Every gate runs the **real** `scripts/lineage.sh --check --root <fixture>`
against a temp tree it builds under `t.TempDir()` and reads only the exit code and the printed lines — no source
grep. The prover's own note was "no end-to-end fixture root was built; reviewer should build one." This is it.

| gate | property (CONTRACT §) | at HEAD |
|---|---|---|
| **G-LIN-a** `TestGLin_a_PublishedNamesAreCaught` | 51 published names × their J/S/P bindings = 148 cases, each a violation naming its file (§1) | **RED — 69 of 148** (79 already caught) |
| **G-LIN-b** `TestGLin_b_BenignAndMentionedIsClean` | the other half: benign tags, `ringBuf`/`string`/`step3 :=`/`seed :=`, comments and `*.md` prose stay clean (§2) | GREEN (control) |
| **G-LIN-c** `TestGLin_c_ExemptionsAreExactPathShapes` | 9 exempt shapes stay exempt; 16 look-alikes/nested must red (§3) | **RED — 10 of 25** |
| `TestGLin_c_ExemptionsArePrinted` | the `exempt:` line survives | GREEN (control) |
| **G-LIN-d** `TestGLin_d_EveryBindingTypeIsWalkedOrDisclosed` | 11 file types: walked-and-caught **or** named in a `LINEAGE: not walked:` line (§4) | **RED — 11 of 11** |
| `TestGLin_d_CommentsInEveryBindingTypeAreNotBindings` | comments in those types are not bindings | GREEN (control) |
| **G-LIN-e** `…UnreadableDirectoryCannotAnswer` | an unreadable directory → exit 2, no summary (§5) | **RED — exit 0** |
| `…UnreadableFileCannotAnswer`, `…FloorsAndBadRoot` | CANNOT ANSWER proven by execution (r153 hole 3) | GREEN — **proven, no longer "unproven"** |
| **G-LIN-f** `…LiveRegistryIsJudged/ollama_list_fails…` | a dead `ollama list` under `--live` → exit 2 (§6) | **RED — exit 0** |
| G-LIN-f other 4 subtests | excluded / benign / empty registry, no ollama on PATH | GREEN (controls) |
| **G-LIN-g** `TestGLin_g_*` (2) | the evidence zone's binding count is printed, zero included (§7) | **RED — line absent** |

**Both halves, observed.** Every RED above except G-LIN-g is preceded by a fixture-validity control (`baseClean`:
the base tree answers exit 0, `violations=0`, ≥25 files) so a RED cannot be the fixture's fault (G-LIN-g instead
asserts exit 0 / `violations=0` on its own fixture before it reads the count), and a RED is only a RED if the
exit is `1` *with a `BOUND-… <rel>:` line naming the file* — an exit 2 would also be non-zero. The exempt half of
§3 is asserted too: a rule that exempts nothing would pass every "must red" row.

**Two REDs are new measurements, not restatements of the row:**

1. **The unread-directory hypothesis of `REVIEW-r154` hole 3 is TRUE.** With `svc/locked/` at mode 000 holding a
   bound `.sh`: `find: …/svc/locked: Permission denied`, then `LINEAGE: files=33 … violations=0`, **exit 0**. The
   census certified a directory it never opened. It was a hypothesis; it is now a measurement.
2. **`--live` masks a dead daemon.** `ollama list 2>/dev/null | awk … > f || cannot …` exits with `awk`'s status,
   so `ollama list` failing (exit 1, no output) yields an empty registry and `violations=0`, exit 0 — the
   "weights resident on this box" half of the property answered "none" over a list it never obtained. Same
   fake-control shape as the three `TestA04_NoFakeControls` removed on `656e262a0`, one pipe over.

Both are inside the property the script states of itself, not new scope. (`24LINEAGE-P2`'s four measured gaps
are (1) spellings, (2) name-keyed prune, (3) un-walked types, (4) the evidence zone; these two are a fifth and a
sixth that reading the row did not surface.)

## Verification

```
$ go vet -tags gate ./gates/lineage-census/        # clean
$ go test -tags gate -count=1 ./gates/lineage-census/   # 7 of 12 top-level tests RED, 5 GREEN, ~18s
$ sh scripts/lineage.sh --check                    # files=355 json-bindings=4 violations=0
$ sh scripts/citations.sh --check                  # violations=0
$ just tripwire                                    # GREEN
```

Before authoring I **measured that greening this unit reds nothing in the real tree**: none of the table's
spellings and none of §4's un-walked file types occurs outside the exempt zones (`grep` over the walked types and
the un-walked types, both zero), and no nested `gates`/`vendor`/`build`/`archive`/`node_modules`/`.wip-parked`
exists (`find -mindepth 2`, zero); exactly three `ops/*-evidence/` dirs exist. So a builder who tightens the
exemptions to exact shapes and widens the walk does not have to red the tree to do it.

**No mutants written and none claimed.** This is gate-authoring (§4), not acceptance (§3): the builder has not
built, so there is nothing to mutate. `gates/lineage-census/mutants/` does not exist yet. **The unit is not
done and not accepted.** At acceptance the mutants owed are the *inverses* of what the gates guard: re-loosen the
prune to `-name gates` at any depth; delete a spelling from `DENY`; restore the `|| cannot` pipe; drop the
`find` status check; drop the evidence count.

## Deliberately NOT wired into `just tripwire` — and why

`scripts/hooks/guard-commit.sh` runs `lineage.sh --check` and the commit hook runs `just tripwire`. A RED gate
in the tripwire would block every commit by every lane until it greens — including the builder's commit that
greens it. So this unit is `just gates`-only for now (committed RED = the governance-precedes-consumer ledger
shape `gates/antipattern` already uses for A03). **At acceptance**, the deterministic subset (G-LIN-a's table,
G-LIN-c, G-LIN-e, G-LIN-f) should be wired in with a `declaredIndex` entry, as r154 did for the A05 exact-skip
table — otherwise a re-loosened census is green at `just tripwire` and only reds at `--apply-all`. Owed to
acceptance.

## Holes — deferred, with reasons

1. **`ollama cp` aliasing is NOT gated.** `--live` judges the *tag* in `ollama list`; `ollama cp qwen3:14b mydoc`
   registers the same weights under an innocent name and the census sees `mydoc`. The tree already narrates this
   attack (`services/router/router.go`, the ollama-cp fixtures under `gates/`). Judging by lineage rather than
   name means the census must ask the registry for each model's parent (`ollama show`), which is a protocol I
   would have to invent in a fake — shaped by the implementation, not the property. **Not a D-item** (it blocks
   nothing); a candidate follow-on row for the next prover pass. It is the highest-value gap in `--live` that
   this unit does not close, and this review does not pretend otherwise.
2. **G-LIN-g is a READING of `24LINEAGE-P2` (4), not a transcription.** The row's property is "lineage-relevant
   harnesses do not live in an exempt zone", which no script can check — it has no `git` and cannot know what is
   new. I rendered the mechanical residue: say, on every run, how many evidence-zone files carry a binding,
   exit code untouched. If the operator wanted the zone to *red* on new harnesses, that is a different property
   and a `gates/`-independent decision (the zone is frozen evidence by `docs/03` §6).
3. **The published names were written from my own knowledge of each lab's releases, not fetched.** I am least
   sure of the exact spelling of `openPangu-Embedded-7B`, `Skywork/Skywork-R1V3-38B`, `doubao-seed-1.6`,
   `stepfun-ai/step3`, `Alibaba-NLP/Tongyi-DeepResearch-30B-A3B`, `AIDC-AI/Marco-o1`, `THUDM/GLM-Z1-32B-0414`,
   `internlm/Intern-S1` and `moonshotai/Kimi-VL-A3B-Instruct`. The gate needs each to be a *plausible spelling
   of the family*, not a live repo id, and a builder who finds one misspelt should say so — that is the
   channel that has been right before. A wrong row is corrected with a recorded reason, not deleted quietly.
4. **`.txt` is in §4's table**, and it is the most arguable row (43 files, mostly prose). The disjunction covers
   it: disclosure ("`.txt` not walked") satisfies the gate. If the builder walks it, plain prose lines in
   `.txt` would need a rule the census has never had; disclosing is the honest cheap answer.
5. **Nested `.git` is deliberately unasserted** (a submodule's own `.git` is a reading, not a ruling) — CONTRACT §3.
6. **`--live`'s `no_ollama_on_path` case strips `PATH` to `/usr/bin:/bin`.** It fails loudly if a real ollama
   lives there, but it will silently be a different test on a box where `sh`/`find`/`grep` are not in those two
   directories. macOS has them there; recorded so a port does not inherit a hidden premise.
7. **Untouched and not mine:** `ops/24RETR-P20-evidence/*`, `ops/24RETR-P21-evidence/`, the Xcode `xcuserdata`,
   `build/`, `AUDIT-FINDINGS-*`. `TestA03_NoTestOnlyExports` stays RED by design.
8. **`24LINEAGE-P1` is untouched** — parked at D-5 for the operator. Nothing here assumes either reading of
   "distillation teacher"; every gate holds for any family list.

## Anything the builder was right about

Nothing new this pass: the builder committed nothing and filed nothing since `ade3d0043`. The `lineage.sh`
CANNOT-ANSWER path the builder built at `656e262a0` (exit 2 on an unreadable file, no summary line) is now
**proven by execution** — `TestGLin_e_UnreadableFileCannotAnswer` is GREEN against it. That was `REVIEW-r153`
hole 2 / `r154` hole 3, "unproven, no `chmod` here"; a Go test can `os.Chmod`, and the builder's design held.

## My own errors, named

1. **`TestGLin_g_EvidenceZoneBindingsAreCounted` was never observed passing.** It is RED for the right reason
   (the line is absent), but the counting rule — which files count, that `gates/` does not — has been asserted
   only against a census that prints nothing. I cannot rule out that my expectation of `2` is wrong in some
   detail (e.g. how a `results.json` `"model":` line counts) until a builder implements it. If the first
   implementation disagrees, the disagreement is a hole to weigh, not automatically the builder's error.
2. **I tried `go test … > file` twice and was refused by the tool guard** (`simple_expansion` on `$?`, and a
   `/tmp` redirect). I redirected to a file inside `gates/lineage-census/` instead — **scratch in the exam tree**,
   the exact shape `r154` named as its own error #1 ("scratch `.py` in repo is in the exam"). I removed it before
   running the tripwire and confirmed `git status` shows only `gates/lineage-census/`; recorded because the
   scratch was live for two commands.
3. **G-LIN-a is a wide table with a thin claim.** 148 cases proves "these spellings are caught", not "the family
   is caught": a builder can green it by adding 40 alternations to `DENY`. The two things that make a fix
   generalise are G-LIN-b's collision controls (a naive widening reds `string`) and the acceptance mutants; if
   the builder greens with a literal list, the *next* spelling the prover finds is a fresh row. I did not, and
   cannot, gate "any spelling of a family the reviewer has not thought of."
4. **The table's `yi`/`bge` short bare tags are held to J and S only** — a judgement about which short tokens
   are "ordinary words". `yi` in a `.py` code line is likely a variable somewhere; I did not measure how many
   tree files contain the two-letter token, so that split is a reading, not a measurement.

## Files

`gates/lineage-census/CONTRACT.md` · `helpers_test.go` · `g_lin_ab_spelling_test.go` · `g_lin_cd_reach_test.go` ·
`g_lin_efg_honesty_test.go` · this file. No `scripts/`, `justfile`, `gates/D0`, or product change.
