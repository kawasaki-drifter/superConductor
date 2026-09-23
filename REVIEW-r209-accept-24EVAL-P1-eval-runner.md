# REVIEW r209 — 24EVAL-P1, the sanctioned eval runner: fixture repair + mutant pass + ACCEPTANCE

**Lane:** reviewer, under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4, "THIS CYCLE'S ORDER"),
picking up at `REPORT-24EVAL-P1.md` / `REVIEW-r208-gate-24EVAL-P1-eval-runner.md`.

## What I did

### 1. Resolved the builder's two fixture holes (both in `gates/eval-runner/`, reviewer-owned)

The builder reported 25/28 gates green and argued, with mechanical evidence, that the remaining 3
failures were fixture bugs rather than runner defects, and stopped rather than routing around them
(`gates/README.md`'s rule, followed correctly). I verified both arguments independently before
touching anything:

- **`TestGEV2_UntrackedNewInputSetRefused`**: `registerAndCommit`'s `commitAll` runs `git add -A`
  repo-wide. The test wrote `fresh.json` *before* calling `registerAndCommit`, so the commit swept
  `fresh.json` up with it — the "never committed" case the test means to exercise never occurred.
  **Fix:** reorder so `fresh.json` is written *after* the registry commit
  (`gates/eval-runner/g_ev2_committed_test.go`).
- **`TestGEV4_NonOllamaLoopbackHostRefused` / `TestGEV4_OllamaHostReachesControl`**: `newFixture` seeds
  `eval/scripts/random.py` (EV8's fixture) into the same directory as `netcheck.py` (EV4's) for every
  test. CPython puts a script's own directory at `sys.path[0]`, so `random.py` shadows the stdlib
  `random` module that `urllib.request → tempfile` needs on Python ≥3.13 (measured: 3.14.6 on this
  box) — reproduces for any script in that directory, independent of which host is targeted. **Fix:**
  rename the fixture script to `randomval.py` (`helpers_test.go`, `g_ev8_determinism_test.go`).

Committed separately (`1f1ef95cf`) before the mutant pass — see §2 below for why that separation
mattered mechanically, not just procedurally. **28/28 gates green after both fixes.**

### 2. Mutant pass — one per EV0–EV8, `gates/eval-runner/mutants/`

Nine mutants, each disabling the exact mechanism its property depends on, every one verified by hand
(direct `Edit` + `go test`) before being committed as a mutant script:

| mutant | disables | gate |
|---|---|---|
| `g-ev0-a-corrupt-registry-not-checked` | the `json_valid` check | `TestGEV0_UnparseableRegistryCannotAnswer` |
| `g-ev1-a-missing-script-not-checked` | EV1's script-existence half | `TestGEV1_ScriptMissingRefused` |
| `g-ev2-a-uncommitted-input-not-checked` | the entire EV2 HEAD-vs-working-tree check (the `24CONF-P21` fix itself) | `TestGEV2_UntrackedNewInputSetRefused` |
| `g-ev3-a-lineage-not-checked` | the excluded-lineage refusal arm | `TestGEV3_ExcludedLineageRefused` |
| `g-ev4-a-proxy-trap-removed` | the `http_proxy`/`https_proxy`/`ALL_PROXY`/`no_proxy` env vars | `TestGEV4_NonOllamaLoopbackHostRefused` |
| `g-ev5-a-existing-file-not-checked` | the out-exists guard | `TestGEV5_ExistingFileRefused` |
| `g-ev6-a-lineage-header-line-dropped` | the `LINEAGE:` header line | `TestGEV6_HeaderPresentInOrder` |
| `g-ev7-a-eval-not-detached` | the trailing `&` that backgrounds the eval — the exact HOLE-1 regression | `TestGEV7_ReturnsPromptlyDespiteSlowEval` |
| `g-ev8-a-note-line-suppressed` | the `NOTE:` line for `nondeterministic_note` | `TestGEV8_NondeterministicNoteExcusesDifference` |

`sh scripts/mutants.sh --apply-all gates/eval-runner`, run in the foreground to completion:

```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Tree confirmed clean afterward (`git status` empty modulo the mutants files themselves).

**Unit ACCEPTED per `docs/03-METHOD.md` §3.**

### 3. Integrity, re-verified at HEAD after both commits

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/eval-runner/...   # ok, 28/28
go vet -tags gate ./gates/eval-runner/...                           # clean
sh scripts/citations.sh --check                                     # violations=0
sh scripts/lineage.sh --check                                       # violations=0, files=390
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
sh scripts/mutants.sh --exam-residue                                # exit 0, clean
```

## My own errors, named

- **My first EV1 mutant was vacuous.** I initially targeted the id-match line
  (`[ -n "${matched_obj}" ] || refused unregistered ...`), reasoning it was the more "obvious" half of
  EV1's property. Hand-verified before writing the mutant file (per the same discipline the builder
  used on the CONTRACT) and it was wrong: `TestGEV1_UnregisteredIDRefused`'s fixture registry is
  genuinely empty, so with that line disabled, `script_rel` resolves empty, `script_abs` resolves to
  just `--root`, and the SECOND check (script-existence) still refuses it `unregistered` by pure
  coincidence — the gate would have stayed green. Retargeted to `TestGEV1_ScriptMissingRefused`, whose
  fixture actually isolates that half. Caught before it entered `gates/`, but it is exactly the kind of
  mistake this protocol's hand-verification step exists to catch, and it would not have been caught by
  reading the mutant alone.
- **Three of the nine mutant scripts (drafted as EV0, EV3, EV7) hit a real shell-parsing hazard**: a
  heredoc body containing an unbalanced `)` (EV3's `case`/`esac` arms) or `'` (EV7's anchor is itself
  the closing quote of an inner `sh -c '...'` block) nested inside a `$(...)` command substitution
  produced literal syntax errors (`unexpected token `;;'`, `unexpected token `)'`) when `mutants.sh`
  ran them — not caught by my own hand-verification, because I hand-verified the *mutation logic*
  directly via `Edit`, not the *mutant script's own shell parsing*. Found only when running the
  sanctioned `--apply-all` runner. Rather than patch only the two that broke, standardized all nine to
  read their anchor text from sibling `.before.txt`/`.after.txt` files — plain data, no shell quoting
  hazard possible — since the fragility was in the pattern, not the individual mutant.

## The builder's HOLES — resolved or deferred, with reasons

From `REPORT-24EVAL-P1.md`:

1. **"EV4 is unverified on this box"** — **RESOLVED.** The fixture bug is fixed; EV4's actual property
   (the proxy-trap correctness) now measures green on this box, not just hand-derived.
2. **CONTRACT §4's lineage-delegation anti-vacuity padding (26 harmless files)** — **ACCEPTED AS-IS.**
   `CONTRACT.md` §4 leaves the delegation *mechanism* to the builder; it does not pin how the scratch
   dir clears `lineage.sh`'s own floors. The padding is observably correct (EV3 passes both the
   excluded and clean-roster cases) and is not a case of routing around a frozen check — it satisfies
   one. Not a CONTRACT change; no gate needed one.
3. **`--out` shape check ordered after EV1–EV3** — **ACCEPTED AS-IS.** CONTRACT only pins "bad-out
   before any registry lookup" and "EV2 before EV3 and before the script" (both satisfied); no test in
   this unit exercises EV5-vs-EV1/EV3 cross-ordering, and nothing in `docs/design/eval-runner.md`
   requires one. A builder judgment call within the frozen surface, recorded as such.
4. **`digest=` reuses `ollama list`'s second column rather than a second `ollama show` call** —
   **DEFERRED, not blocking.** CONTRACT §8 explicitly leaves this to the builder as "a fixture
   concern." Worth a from-scratch check against a real, resident model's actual `ollama show` output
   shape before this runs against production evals (P21 step 3), but that is a Phase-1-adjacent
   verification task, not a gate defect — noted here so it isn't lost, not filed as a new finding.

## What the builder was right about

The builder's report is exactly the model this protocol wants: it identified two real fixture bugs
with reproducible mechanical evidence (a `DEBUG` trace showing the fixture's own laundering commit for
EV2; the literal Python traceback for EV4), argued the case in CONTRACT terms rather than asserting
"trust me," and **stopped and surfaced rather than editing `gates/` to route around either one.** Both
arguments held up under independent verification without correction. That channel worked as designed
this round.

## Next

P21 cycle step 2 (re-derive the `D-18` re-grade via the runner, by a separate context per the ledger
amendment) and step 3 (the 120-control instrument on the clean gpt-oss+gemma4 roster) are now
unblocked.
