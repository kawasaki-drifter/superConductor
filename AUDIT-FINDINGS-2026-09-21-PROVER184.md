# PROVER PASS 184 — 2026-09-21, HEAD `da733ba93` (previous pass: 183 at `bbac0aadd`)

Scope since 183: `dfad07239`..`da733ba93` — `24CONF-P1` (guard-bash wiring), `24LINEAGE-P5` item 2
(L1.3 anchor swap `olmo3-instruct:7b`→`gpt-oss:20b` + product-code half), D-11 (adjudicator ruling on
the 9/9 grounding failure the anchor swap exposed), `24CONF-P9` (conduct.sh SIGKILL/dirty-tree fix),
the `gates/L1.3` accidental-revert incident + its restore, and a fifth conformance audit pass. D-11
named diagnosing the 9/9 failure (`24GROUND-P36`) **the single highest-priority item in the tree,
ahead of every other OPEN reviewer/prover finding, for the next prover pass** — this pass is that
pass, and it is the near-totality of what follows. The other landed units got a lighter read this
round; see PROBE CLASSES for what that means honestly.

## 1 NEW FINDING — `24GROUND-P37` (HIGH, REVIEWER lane): diagnosis of `24GROUND-P36`

**`24GROUND-P36` is NOT a `gpt-oss:20b` defect and NOT a generator-identity regression.** It is a
pre-existing, previously-uncatalogued false-refusal shape in the LEXICAL veto's condition (3)
(order/relation, `api/grounding/support.go:2258-2268`, inside `sentenceBacksClaim`), now firing
100% of the time because (a) the reason model runs at `temperature:0`/fixed `seed:42`
(`services/inference/ollama.go:204-218`), which makes `gpt-oss:20b`'s phrasing of this fact
deterministic rather than sampled, and (b) that one deterministic phrasing happens to trip the
defect on every draw. The uniformity `24GROUND-P36` measured (9/9, per-cycle not per-ask) is fully
explained by this — no ingest/index race, no boot-order cause, and (per D-11's own foreclosure)
nothing that implicates the model swap itself.

### Where

`api/grounding/support.go:2258-2268`, `sentenceBacksClaim`'s condition (3):

```go
chunkBigrams := adjacentPairs(chunkToks)
for bg := range adjacentPairs(claimToks) {
    if !chunkBigrams[bg] {
        return false
    }
}
```

Reached because the lexical veto is the one actually governing this live run — see §2 below for why,
which is a second, structural half of this same diagnosis.

### The property claimed

Condition (3)'s own doc comment (`support.go:2258-2262`): "a reordering that inverts a relation
changes which tokens are adjacent... the pair (exceeds, coolant) the claim needs but the chunk never
writes... refuses it." The claimed property is narrow and correct on its own terms: catch a claim
that swaps the two arguments of an ASYMMETRIC relation ("A exceeds B" vs "B exceeds A").

### The effect measured

MEASURED live, twice independently this pass (both under `-tags 'gate livegate'`, real Ollama, real
`gpt-oss:20b`, real ingested `gates/L1.3/fixtures/grounding-corpus`, real `activateEntail()` boot
path — no fixture, no mock):

1. `go test -tags 'gate livegate' -run TestG13a -count=1 ./gates/L1.3/` — reproduced `24GROUND-P36`
   fresh: `class="ungrounded"` against the provisioned corpus, matching the reviewer's own r170
   measurement exactly.
2. A disposable scratch probe (`probe-prover184/probe_test.go`, outside `gates/` — written, run, and
   deleted this pass; nothing under `gates/` was touched) that dumps the raw SSE body and the
   `scd.log` verifier trace instead of only the parsed class the gate itself asserts on. Two runs, one
   after fixing a `cmd.Dir` bug in my own probe's ingest step, both produced the byte-identical claim:

   ```
   scd: attribution-candidate-trace chunk=782b40d493fc... score=0.0000 used_fallback=false zero_reason=non-entailment zero_prob=0.0000
   scd: verifier-trace claim="The nominal pressure of the primary coolant loop is 47.3 bar." cited_chunk= score=0.0000 class=ungrounded
   ```

   The corpus sentence (`gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt`): *"The primary
   coolant loop operates at a nominal pressure of 47.3 bar under standard load."*

**Hand-traced against the real tokeniser (`contentTokens`/`structuralStopwords`,
`support.go:2824-2896,2997-3004`) and confirmed to predict exactly the measured `zero_reason=non-
entailment, prob=0.0000`:**

- `claimToks` = `[nominal, pressure, primary, coolant, loop, 47.3, bar]`
- `chunkToks` = `[primary, coolant, loop, operates, a, nominal, pressure, 47.3, bar, standard, load]`
  (`"a"` survives as a lone-letter content token per `contentTokenOf`, `support.go:2886-2896`)
- Condition (1) coverage: every claim token ⊆ chunk tokens — **passes**.
- Condition (2) polarity: `negationCount` = 0 both sides — **passes**.
- Condition (3) order: claim bigram `(pressure, primary)` — from "*pressure* **of** the *primary*
  coolant loop" — is NOT in `chunkBigrams`, which has `(pressure, 47.3)` (from "*pressure* **of**
  *47.3* bar") instead. **Fails here, exactly matching the measured trace.**

The claim restates the fact by genitive/PP alternation — "the pressure of the loop is X" instead of
the source's "the loop operates at a pressure of X" — a meaning-preserving paraphrase, not a relation
inversion. Condition (3) cannot tell the two apart: both change local bigram adjacency around the
attribute noun, and only one of them changes truth value.

### Why the gate and its mutants both missed it

`gates/L1.3` (livegate) exercises exactly this pair and reds correctly (`TestG13a`/`TestG13m` are
RED at HEAD, as intended for a gated, unfixed finding) — the LIVEGATE caught the SYMPTOM. What
missed the MECHANISM is `gates/grounding-support`'s own mutant suite: `sentenceBacksClaim` condition
(3) is presumably mutation-tested against the shape it was WRITTEN for (true relation inversions
between two named entities, "A exceeds B"/"B exceeds A" per its own doc comment's own example), not
against a genitive/PP-alternation paraphrase of a single attribute-value fact — a different axis
entirely, in the same family as 24GROUND-P14 (frame operators)/24GROUND-P15 (frame-setting
adjuncts)/24GROUND-P19 (tokeniser symmetry)/24GROUND-P21 (lone-letter case) that this same condition-
set has already had four prior false-refusal shapes found in it, each on an axis the previous authors
had not varied. This is the fifth. Grep confirms no existing comment, mutant name, or OPEN-FINDINGS
row anywhere in `support.go` names "genitive," "possessive-alternation," or this bigram shape (the one
`possessive` hit at `support.go:1294-1296` is `24RETR-P3`'s entity-matching guard, a different
function, a different property).

### Why this was invisible until now (the uniformity/magnitude the D-11 ruling flagged)

`24GROUND-P2`'s ~40-50%-then-~5% residual (`olmo3-instruct:7b`, sampled, no fixed seed at the time)
was explained by `guard.Spotlight`'s fresh-per-call fence token varying the prompt bytes every ask —
a genuinely PER-ASK cause (`gates/L1.3/g13m_...test.go`'s own doc comment, lines 151-158, already
records this dose-response). That mechanism is still live and still per-ask. What changed is NOT the
veto and NOT the fence token — it's that `deterministicSeed=42`/`temperature=0`
(`services/inference/ollama.go:204-218`, landed for eval reproducibility, 2026-08-31 directive,
unrelated to `24LINEAGE-P5`) now pins `gpt-oss:20b` to ONE phrasing of this fact, and that one
phrasing happens to be the genitive-alternation shape condition (3) mishandles. A sampled model
drawing different phrasings across calls would hit this shape only SOME of the time (whatever fraction
of its phrasing distribution uses "the pressure of X is Y" over "X has/operates at a pressure of Y");
a temperature-0 model hits it EVERY time if its one canonical phrasing happens to be that shape. This
is a testable, falsifiable prediction for whoever runs the next live pass: **the failure rate should
track which paraphrase structure the pinned decode settings happen to fix on, not which model is
serving** — a differently-templated system prompt, or a different fixed seed, that steered `gpt-oss`
toward "the coolant loop has a nominal pressure of 47.3 bar" (chunk word order preserved) would very
plausibly measure GROUNDED 9/9 on the identical corpus and question, which would falsify a
generator-identity explanation and confirm a phrasing-structure one. Not run this pass (D-11's own
foreclosure of "swap and hope" reasoning cuts equally against "reprompt and hope" as a way to CLOSE
this — it would only be a confirmatory probe, not a fix).

### Reachability / blast radius

Condition (3) is the ORDER check inside `sentenceBacksClaim`, which is the Entailer implementation
`defaultVeto` uses whenever the meaning-aware specialist is not activated — see §2: on this exact box,
under a self-provisioned loadout, that is not a rare configuration, it is the DEFAULT one for anyone
running `scripts/run.sh` without a hand-provisioned entail block. Any fact whose natural restatement
uses a genitive/PP-fronted attribute ("the X of Y is Z" for a source that states "Y has/carries/
operates at an X of Z") is at risk, for ANY generator, the moment its decode settings converge on that
phrasing — which pinning `temperature:0` for eval reproducibility (a change already shipped, for a
good and unrelated reason) makes MORE likely to happen consistently, not less. This is a genuine,
measured HIGH: `docs/00` §2's core ANSWER-grounding invariant, refusing a plainly correct, plainly
supported claim, on the box's own currently-served model, under the box's own currently-shipped
decode configuration.

### Shape of the fix (property, not code)

Condition (3) needs to distinguish two things that currently look identical to a bigram-adjacency
check: (a) a claim that inverts the RELATION between two distinct named arguments (the shape it was
built for: "A exceeds B" ⊬ "B exceeds A" — genuinely a different fact), and (b) a claim that
genitive/PP-alternates a SINGLE attribute-noun's relationship to its one entity or value ("the
pressure of the loop is 47.3" ≡ "the loop operates at a pressure of 47.3" — the same fact,
differently packaged). One discriminator a reviewer might measure: whether the reordering happens
around an attribute noun ("pressure," "rate," "code") that has exactly one entity and one value on
either side of it in BOTH the claim and the chunk (an attribute-value pair, alternation-invariant), as
opposed to a relation verb/predicate with two distinct nominal arguments whose roles are what
inverted. This is a hypothesis for the reviewer to test against condition (3)'s own frozen mutants —
not a prescription; per this role's charter, the fix is theirs to author and gate.

## 2 SECOND FINDING (folded into the same diagnosis, not filed separately) — the veto that answered was lexical, not the "meaning-aware" one

Also measured this pass, from the same two live runs: **no `scd: NLI entailment specialist active`
or `scd: CHALLENGER entailment specialist active` line appears anywhere in `scd.log` for a plain
`SC_LOADOUT=<self-provisioned loadout.json> just run`.** Reading `activateEntail()`
(`cmd/scd/main.go:1329-1395`): the `SC_LOADOUT` branch (`:1355-1373`) only logs on `err != nil` or on
`art != nil`; when the loadout is well-formed but simply carries no entail block (`art == nil, err ==
nil` — exactly `scripts/provision-loadout.sh`'s self-provisioned output, confirmed by inspection: it
attests only the reason-model entry), the `switch` falls through with NO log line at all, execution
reaches the `SC_ENTAIL_BIN` check (`:1375`, also unset here), and returns silently at `:1377`. This
means: this run — and, by the same reasoning, EVERY prior `gates/L1.3` livegate run of `TestG13a`/
`TestG13m` including the ones behind `24GROUND-P2`'s original ~40-50% `olmo3-instruct:7b` measurement
— has been exercising the LEXICAL veto (`NewLexicalVeto()`, `support.go:786`) the whole time, not the
NLI specialist `docs/00`/CLAUDE.md's "Current state" section already names as owed-but-not-wired. **I
am NOT filing this as a fresh finding**: CLAUDE.md's own "Current state" paragraph already states this
exact fact plainly ("Wiring `entail.Activate()` swaps the lexical stub for the NLI specialist"), so it
is documented, expected, known state — not a silent discovery. It is folded in here because it is
LOAD-BEARING for `24GROUND-P37` above: the bigram-order defect lives in the lexical path specifically;
a correctly-activated NLI specialist would very plausibly score this exact pair as high-confidence
entailment (it is a trivial paraphrase to a real cross-encoder) and might make `24GROUND-P36` vanish
without condition (3) ever being touched. That is a real alternative fix path for the reviewer to
weigh — wiring activation vs. hardening condition (3) — and D-11's ruling should be read as
diagnosis-pending on BOTH axes, not just the veto-logic one.

## §3 TRIPWIRES

`citations.sh --check`: violations=0. `lineage.sh --check`: violations=0, un-attested=0, files=375.
`TestG09`: ok. LIVE block beyond L1.3 (seal/sandbox/provenance/append-only/unauthenticated-loopback-
read) UNREACHABLE THIS PASS — this pass's tool budget went entirely to the D-11-assigned diagnosis;
no hardware-day session for the other four.

## §4b — intent check

Re-read `docs/00` §2/§3/§6 fresh before writing this up. `24GROUND-P37`/D-11 reach §2's ANSWER
invariant directly (grounded-or-explicitly-refused) with no chain through loop-introduced scaffolding
— this is the platform's own central property failing on its own shipped configuration, about as
un-drifted a finding as this ledger produces. No drift on my own summary either: I re-read the
lineage/full-lineage rule (§3, D-5) before treating "swap the model" as foreclosed, and re-read D-11
itself in full before scoping this pass, rather than working from the OPEN-FINDINGS row's summary
alone.

## PROBE CLASSES RUN THIS PASS

1. **Live re-execution, not trust of the reviewer's own report** — reran `TestG13a` fresh against the
   real box.
2. **Instrumented reproduction outside the gate's own assertions** — a disposable, non-`gates/`
   scratch test that surfaces the raw claim text and the `zero_reason`/`prob` trace the gate itself
   discards, rather than reasoning from the gate's pass/fail alone.
3. **Hand-derivation against the real tokeniser**, checked token-by-token and bigram-by-bigram against
   the ACTUAL corpus fixture and the ACTUAL measured claim text, not a hypothetical example — the
   derivation predicts the exact `zero_reason=non-entailment, prob=0.0000` independently measured.
4. **Boot-log absence check** — read `activateEntail`'s own branches for the SPECIFIC configuration
   this box's `just run` invocation takes, rather than assuming "meaning-aware veto" from the
   project's aspirational framing.
5. **A falsifiable prediction stated, not run** — named a probe (vary decode/prompt to change gpt-
   oss's canonical phrasing, hold the model fixed) that would discriminate generator-identity-cause
   from phrasing-structure-cause, explicitly flagged as not executed this pass and why (D-11's
   "swap and hope" foreclosure reasoning extends to "reprompt and hope" as a way to call this CLOSED,
   though not as a way to further ISOLATE it — a future pass may still want to run it).
6. Full §3 tripwire re-confirmation; full §4b re-read.

**CLEARED:** the "ingest/index race" and "boot-order" candidate causes `24GROUND-P36`'s own filing
named as open questions — the uniformity is now explained by determinism + a reproducible per-token
defect, not a race; nothing in this pass's two live runs showed cycle-to-cycle or ask-to-ask variance
consistent with a race (both runs, run minutes apart, produced byte-identical claim text and
byte-identical trace fields).

**NOT RUN (gap visible):** the confirmatory decode/prompt-variation probe named above; a sweep of
`gates/grounding-support`'s fixture corpus for OTHER genitive/PP-alternation pairs that might already
be silently mis-scored (this pass found the shape via one measured instance, not via a census of the
whole condition-3 fixture set — a real follow-up, not done here for time); the other four LIVE
tripwires (sandbox/seal/provenance/append-only/loopback); a falsification pass on `24CONF-P1`'s
guard-bash wiring or `24CONF-P9`'s SIGKILL-avoidance fix, both landed this range and both untouched by
this pass beyond reading their commit messages — named here so a dropped finding rate on THOSE units
next pass reads as "not yet looked at," not "measured sound."

## Scratch/teardown

`probe-prover184/` (a `//go:build livegate` test file outside `gates/`, `.run/` state it produced, and
the ingested `.run/store.db`) were created for this pass's live reproduction and are being removed
before this pass ends, per §1's "tear down your probes." No `gates/` file was read for editing intent
and none was written to. No product file was modified.
