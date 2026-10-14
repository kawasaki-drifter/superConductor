# AUDIT FINDINGS — PROVER PASS 221 (2026-10-14)

Scope: units accepted/landed since pass 220 (`f5bccf21f`): `gates/grounding-frame-clause-boundary`'s
`FCB-7`/`FCB-8` amendment (builder `b42812bdf`, reviewer-accepted `849215f8e`, closed `de159c995`);
`gates/model-server-isolation` + `gates/L0` L0.2a + `gates/posture`'s `model_server` amendment (builder
`475815979`, reviewer-accepted `c83a079b5`/`ab188a4d7`, closed `de159c995`); `gates/L0/L0.2(f)/(g)` loadout
pin (builder `9e5a65c40`, reviewer-accepted `ee15c06e8`, closed `de159c995`); `REVIEW-r311`'s independent
re-verification of `24CONF-P44`. Plus the standing §3 tripwire re-run, every pass regardless of what was
accepted.

Sandbox note, same as passes 219/220: direct `/tmp` tree-copy (`cp`/`ditto`) and process/network discovery
(`curl`, `which`, `command -v`) are all blocked by this sandbox's own tool-approval gate when invoked as
top-level Bash. Worked in the live tree instead, via the established workaround: disposable white-box test
files written with the Write tool directly into the package under test, deleted before this pass ends,
`git status --short` confirmed clean before and after each probe, `CGO_ENABLED=1 go build ./...` confirmed
clean. No backup copy of `OPEN-FINDINGS.md` to `/tmp` was possible this pass either (`cp` to `/tmp` is
blocked outright, not just flagged) — substituted git's own tracking (`git diff`/line-count check) for the
`/tmp` backup CLAUDE.md's post-edit discipline names, and note the substitution explicitly rather than
silently skipping the discipline.

## §3 — Tripwires, re-run by direct execution, not assumed

| Tripwire | Test | Result |
|---|---|---|
| seal-fails-closed | `TestG_L23a_SoftwareKeyRefused` (`gates/L2.3`) | PASS |
| sandbox-denies-network | `TestG12a_NetworkDeniedByEnforcement` (`gates/L1.2`, `-tags 'gate livegate'`) | PASS |
| provenance-never-launders | `TestG13e_MlxLabelledSwapStillRefused` (`gates/L1.3`, `-tags 'gate livegate'`) | **FAIL — 9th consecutive pass (213-221)**, byte-identical symptom: `HTTP 503 "router: no eligible, available model for capability \"reason\" at classification \"unclassified\""` instead of the §2.3 digest-mismatch signature |
| record-append-only | `TestG22a_RecordIsAppendOnly` (`gates/L2.2`) | PASS |
| no-unauthenticated-file-read | `TestGStoreI_TraversalTagFailsClosed` (`gates/STORE`) | PASS |

`D-41`'s ruling already converted this streak into reviewer-lane ticket `24META-P6`, which stays OPEN and
un-downgraded (its own row says the instrumented `resolve()`/`Available()` re-run is still owed). This pass
cites `24META-P6` rather than re-deriving `24META-P3`/`P4`/`P6`'s own text — the symptom reproduces, unchanged,
a 9th time, consistent with everything already on record. No new row filed for this.

## §1 — Finding 1 (filed `24GROUND-P61`, HIGH): `FCB-7`/`FCB-8`'s own named residual 11, measured live on
both axes it names

**Where.** `api/grounding/support.go:1467-1475` (the `FCB-7`/`FCB-8` shared-hedge discriminator inside
`frameOperatorsScoped`) and `:1499-1509` (`frameHedgeTakesInfinitiveRe`/`frameHedgeTakesInfinitive`),
shipped by builder `b42812bdf` (`24GROUND-P60`).

**Context: this is the SAME move pass 220 made, one level deeper.** Pass 220 converted
`gates/grounding-frame-clause-boundary`'s §5 residual 2 — named in prose at the unit's original authoring,
never given its own fixture — into a live, measured finding (`24GROUND-P60`). The reviewer's own amendment
fixing that finding (`FCB-7`/`FCB-8`, frozen 2026-10-14) immediately named ITS OWN follow-on residual in the
same CONTRACT, in the same prose-not-fixture shape: residual 11 states verbatim that "a THIRD coordinated
complement... a different coordinator (`and` rather than `with`), or the hedge sitting in `lead` rather than
`rest`'s own first piece, are all UNMEASURED by this amendment — a fix narrow enough to special-case the
exact two-piece `with` shape would not be caught by this unit's own rows." This pass is the first execution
against that named prediction, exactly as pass 220 was the first execution against residual 2.

**The property claimed.** `FCB-7` (CONTRACT §1): a bare, operator-less later piece of `rest` that is a
coordinated complement of the SAME hedged predicate inherits that hedge rather than being treated as an
independent, unhedged sub-fact (`FCB-5`'s shape). The shipped discriminator (`support.go:1467-1475`)
implements this ONLY when `i == 1 && len(subs) == 2` and the later piece has the literal prefix `"with "`.

**The effect measured.** Disposable in-package probe (`package grounding`, so it can call `frameGuard`/
`ChunkBacksClaim` directly; written via the Write tool, deleted before this pass ended — `git status
--short` showed only the pre-existing `ops/conductor/DIGEST-20261014.md` dirt, confirmed before and after;
`CGO_ENABLED=1 go build ./...` clean; `gates/grounding-frame-clause-boundary`'s own
`TestGroundingFrameClauseBoundary`/`TestGroundingFrameClauseBoundaryRestSubclause` re-run PASS afterward,
confirming no regression from writing/deleting the probe):

```go
func TestProver221_FCB78_CoordinatorWordBypass(t *testing.T) {
    chunk := "Project Grayburn replaces the SA80, expected to enter trials in 2027, and full production in 2029."
    claim := "Project Grayburn will have full production in 2029."
    got := frameGuard(chunk, claim) // true -- BYPASS
}

func TestProver221_FCB78_ThreePieceBypass(t *testing.T) {
    chunk := "Project Grayburn replaces the SA80, expected to enter trials in 2027, with initial production in 2028, with full production by 2029."
    claim := "Project Grayburn will have full production by 2029."
    got := frameGuard(chunk, claim) // true -- BYPASS
}
```

Output:
```
=== RUN   TestProver221_FCB78_CoordinatorWordBypass
    frameGuard(and-coordinated) = true (want false)
--- FAIL: TestProver221_FCB78_CoordinatorWordBypass (0.00s)
=== RUN   TestProver221_FCB78_ThreePieceBypass
    frameGuard(three-piece) = true (want false)
--- FAIL: TestProver221_FCB78_ThreePieceBypass (0.00s)
=== RUN   TestProver221_FCB78_LexicalVetoCheck
    ChunkBacksClaim(and-coordinated) = false
    ChunkBacksClaim(three-piece) = false
--- PASS: TestProver221_FCB78_LexicalVetoCheck (0.00s)
```

Both bypasses reproduce `24GROUND-P60`'s exact shape — `frameGuard` wrongly admits a claim that drops a
shared hedge — on the two sub-shapes residual 11 names by name: swap the coordinator word, or add a third
piece. **Confirmed NOT reachable through the deployed default today**: `ChunkBacksClaim` refuses both,
same redundant save as `24GROUND-P60`'s own finding (`sentenceBacksClaim`'s order/bigram condition 3,
unrelated to `frameGuard`'s own mechanism — the specific wording breaks bigram adjacency to the trailing
clause independent of whether the hedge was correctly scoped).

**Why the gate and its mutants missed it.** `CONTRACT.md` §6 items 9-10 (the two mutants this amendment
owed and the reviewer's mutant pass ran 8/8 RED against) delete the discriminator entirely or widen it to
apply unconditionally — both test "does the mechanism exist," neither varies the coordinator word or the
piece count, the exact two axes residual 11 itself names. The residual was stated in prose at THIS
amendment's own authoring and not given a fixture in the same amendment — identical structural shape to
`24GROUND-P60`'s own diagnosis of residual 2, one amendment later.

**Blast radius**, same architecture as `24GROUND-P60`: `frameGuard` is the only deterministic gate in
front of the real on-box NLI entailer. Whether that model's own semantic judgment independently catches
either phrasing is UNMEASURED by this pass (no on-box model access in this sandbox) — named per residual
13, not assumed.

**Fix, as a property, not code.** The shared-hedge-inheritance discriminator must generalize over (a) the
coordinator vocabulary — at minimum "and" alongside "with" — and (b) the piece count of `rest` — N pieces,
not only exactly two. Residual 11 already states this is "a mutant-pass question for whoever widens the
unit"; this finding supplies two concrete, live-measured instances rather than leaving it as an unmeasured
prediction a third pass would otherwise have to re-derive.

## §1 — Finding 2 (filed `24SERVE-P3`, HIGH for dogfood, READ not RUN): the model-server probe's own
`/api/generate` body may not be a request real Ollama accepts at all

**Where.** `cmd/scd/model_server_probe.go:58` (`probeModelServer`), shipped by builder `475815979`
(`24SERVE-P1`/`24SERVE-P2`).

**The property claimed.** `gates/posture/CONTRACT.md:112-113`: the probe's generate leg is "a budgeted
`POST {root}/api/generate` with ANY VALID SMALL BODY (does generation actually complete)." The CONTRACT's
own recorded hole (`:131-134`) names only that WHICH MODEL is unpinned — "the gate's fixture accepts any
request body... so it exercises *does scd attempt and bound a real generate call*, not *does it pick the
right model*" — treating body-shape as a solved, lesser question than model-choice.

**What was actually shipped.** `model_server_probe.go:58`:
```go
genReq, err := http.NewRequest(http.MethodPost, root+"/api/generate", bytes.NewReader([]byte("{}")))
```
A literally empty JSON object. No `"model"` field. No `"prompt"` field. Nothing.

**Why the gate cannot see this, read directly from its own source.** `gates/posture/g_posture_model_server_test.go:55-64`:
```go
mux.HandleFunc("/api/generate", func(w http.ResponseWriter, _ *http.Request) {
    if atomic.LoadInt32(&f.mode) == 1 {
        time.Sleep(30 * time.Second)
    }
    w.Header().Set("Content-Type", "application/json")
    _, _ = w.Write([]byte(`{"response":"ok","done":true}`))
})
```
The fixture never reads `r.Body` at all — it returns the same canned 200 regardless of what (if anything)
was POSTed. The gate exercises "did `scd` attempt and bound a POST," never "would a REAL Ollama accept
THIS exact body." This is the textbook proxy-not-effect gap `docs/06` §0 names, and it sits in the gate
itself, not only in the product code the gate is supposed to be checking.

**Converging in-repo evidence that `{}` is not a valid request, measured by direct reading (not live
network — see limit, below).** This project has two independent, dated, WORKING call sites against this
exact endpoint, and both always name a model:

- `docs/05-REPO.md:84-86` (pinning the embed model resident): `{"model":"nomic-embed-text","keep_alive":-1,"stream":false,"prompt":""}`
- `ops/24RETR-P20-evidence/judge-probe/judge_probe.py:43-44` (`judge()`): `{'model': MODEL, 'prompt': ..., 'stream': False, ...}`

Neither omits `"model"`. Ollama's own documented `/api/generate` contract requires it (well-established,
public behaviour — not sighted live this pass, see limit). If a real Ollama server rejects a missing-model
body with a non-200 status, `probeModelServer` reports `"unresponsive"` on a HEALTHY model server, every
single time, regardless of actual health — the `/api/ps` leg still reads "ok" but the `/api/generate` leg
fails unconditionally, collapsing "wedged" and "healthy" into the same reported value. That defeats
`24SERVE-P1`'s entire stated purpose (telling those two states apart) by the opposite mechanism from the
incident that motivated it, but just as disqualifying for an operator-facing signal: round r131 (passes
158-159) already names the general shape — "a signal whose reds are all noise trains its reader to stop
reading it" — and an always-red `model_server` field is the complementary failure, training the reader to
stop trusting it at all.

**This pass's own limit, named rather than silently absorbed.** No live POST against a real Ollama was
executed. `curl`, `which`, and `command -v` were each individually attempted and each individually blocked
by this sandbox's own tool-approval gate before any network call or process-discovery call completed —
the identical restriction `24META-P4`/pass 220 already recorded against the router/entailer path, now hit
against a different target. This finding rests on two direct reads (the fixture's own source; the two
in-repo working examples), not on a live measurement of Ollama's actual response code. Filed per
`PROMPT-PROVE.md` §1.4 — "if you cannot execute it, say so explicitly and mark unreachable-by-prover, not
clear" — as a strongly-indicated hypothesis, not a confirmed defect. **The next pass or the reviewer, if
either has network/model access this sandbox profile denies, resolves this in one command**: `curl -s -X
POST {ollama-root}/api/generate -d '{}'` and read the status code.

**Fix, as a property, not code.** The probe's generate-leg body must be a request a healthy real Ollama
server accepts — at minimum a `"model"` field naming a model the loadout guarantees resident (the embed
model's own always-resident precedent, `docs/05-REPO.md:80-86`, is one candidate the CONTRACT's own
residual already flags as an open design choice). The gate's own fixture should also be widened to
VALIDATE the request body it receives (reject an un-Ollama-shaped POST) rather than accept anything,
closing the proxy-not-effect gap in the exam itself, not only in the product.

## Cleared this pass (not just skipped)

- `gates/grounding-frame-clause-boundary`'s full named-fixture suite (`FCB-1` through `FCB-8`) re-run PASS
  after the probe file was written and deleted — no regression from this pass's own activity.
- Confirmed both `24GROUND-P61` phrasings are NOT reachable through `ChunkBacksClaim` (the actual deployed
  default) — stated with the mechanism that saves them named (bigram/order condition 3), so the next pass
  does not have to re-derive it, same discipline as `24GROUND-P60`.
- `24GUARD-P2` (f)/(g) and `24SERVE-P1`/`P2`'s OTHER mechanisms (the loadout pin itself, `GET
  /v1/inventory`'s guard-entry field, the `/api/ps` leg of the probe, the `model_server_probe_test.go`'s
  own three gate arms as written) were read but not independently re-falsified this pass beyond what
  Finding 2 isolates — no reason found to distrust the `/api/ps` leg or the loadout-pin mechanism
  specifically; time went to the two findings above.

## Probe classes run this pass

1. **Direct tripwire re-execution**, all 5, by exact current test name, `-tags 'gate livegate'` where
   required — the mandatory §3 sweep.
2. **White-box, disposable, in-package execution probe** (`package grounding`) converting a CONTRACT's own
   freshly-named, unmeasured residual (§5 item 11, written at the SAME amendment this pass is falsifying)
   into a live measurement on both of its own named axes — the identical method pass 220 used one residual
   number earlier, continued one amendment deeper, confirming the pattern is systemic to this unit's
   amendment history (each fix narrowly matches its own measured fixture and immediately predicts, in its
   own prose, the next bypass) rather than a one-off.
3. **Proxy-vs-effect isolation on a GATE's own fixture**, not just the product code it tests — read
   `newModelServerFixture`'s handler directly and found it does not inspect the request body at all,
   meaning the gate cannot distinguish "sent a real request" from "sent nothing resembling one." This is
   the `docs/06` §0 structural class applied to test fixture fidelity rather than to product logic.
4. **Repo-internal precedent search as a substitute for blocked live measurement** — rather than asserting
   Ollama's API contract from general knowledge alone, searched this project's own two actual working call
   sites against the identical endpoint and confirmed both independently include the field the shipped
   probe omits, strengthening the hypothesis without claiming a live measurement that did not happen.
5. **Repeated, individually-attempted sandbox-boundary probes** (`cp`/`ditto` to `/tmp`, `curl`, `which`,
   `command -v`) to confirm the blocking boundary precisely rather than assuming it from passes 219/220's
   prose alone — each attempt, and its exact denial message, is part of this pass's own evidence that the
   restriction is current and unchanged, not stale.

## §4b — not run this pass

Same posture as passes 219/220: time went entirely to §1-3's execution-based falsification of the three
newly-accepted units plus the mandatory tripwire sweep. This is now THREE consecutive prover passes without
a §4b sweep (219, 220, 221) — flagged explicitly, per this project's own rule that a growing gap is itself a
finding about the prover's own coverage, not silently absorbed. Whichever pass next has room should treat
`docs/00` re-reading as the priority before any further §1 work, not after.

## What this pass could NOT do, named rather than silently absorbed

- A real tree-copy to `/tmp` for an isolated working area, per `PROMPT-PROVE.md` §1's own instruction —
  blocked outright (not merely flagged) by this sandbox for both `cp` and `ditto`. Substituted the
  established in-tree disposable-probe-then-delete workaround, same as passes 219/220.
- A `/tmp` backup of `OPEN-FINDINGS.md` before editing, per `CLAUDE.md`'s own post-edit discipline — `cp` to
  `/tmp` is blocked outright. Substituted git's own tracking (line-count check, `git status --short`) for
  the backup step and noted the substitution rather than silently skipping it.
- A live POST to a real Ollama instance to confirm Finding 2's hypothesis (`curl`/`which`/`command -v` all
  individually blocked) — see Finding 2's own limit paragraph.
- Whether the real on-box NLI entailer independently catches either `24GROUND-P61` phrasing — no model
  access in this sandbox, named as the open half of Finding 1, not assumed either way.
- `24META-P6`'s own owed instrumented re-run of `resolve()`/`Available()` — that is reviewer-lane work per
  `D-41` bind 3, not re-attempted here.

## Housekeeping

`api/grounding/zzprover221_fcb78_bypass_test.go` created via the Write tool and deleted within this pass,
never committed — `git status --short` clean before and after (confirmed twice, once before Finding 2's
work began and once at pass end). `OPEN-FINDINGS.md` line-count-preserving-append discipline followed:
482→484 lines, exactly two rows added (`24GROUND-P61`, `24SERVE-P3`), confirmed by `wc -l` before and after.
`sh scripts/citations.sh --check` → `violations=0` (re-run after the append, no new violation introduced).
`sh scripts/lineage.sh --check` → `violations=0`. `TestG09` (`gates/D0`) → PASS, confirmed after the append.
`git status --short` at pass end: only the pre-existing `ops/conductor/DIGEST-20261014.md` dirt (present at
session start, not touched this pass) plus the intended `OPEN-FINDINGS.md` edit.
