# AUDIT FINDINGS — prover pass 167 (out-of-loop falsifier)

**HEAD `01c0395ef`** · pinned clone `/tmp/p167` (real `git clone --no-hardlinks`, checked out to an explicit
sha — *a `git archive` extract is not a tree for any gate that clones itself*, pass 166 §5) · second worktree
`/tmp/p167-pre` pinned to **`f2a64f2e7`** (pre-`24GROUND-P22`) for the regression differential.

Units accepted since pass 166 (`f2a64f2e7`): **`24GROUND-P21`** (accepted 5/5 at r138) and **`24GROUND-P22`**
(gated `G-NCT` at `980fd65b8`, fixed 4/4 at `3ade7b84d`) — the latter being this prover's own pass-166 finding,
so the seam I owe most attention to is the one my own finding's fix landed on.

---

## §0 — §4b SELF-CHECK, RUN FIRST, BEFORE ANY UNIT

`docs/00-PRODUCT.md` re-read **from the file**, not from memory. My working summary of the load-bearing recent
ruling — *"Dave retired the lexical veto axis on 2026-08-13 (`24GROUND-Q1`, the (b)-redirect); the
clause-granularity descent retires as the wrong axis"* — **matches `docs/00:116` exactly**, including the part
my summary is most likely to have shed: that the `ungrounded→measured` upgrade **STAYS** ((b)-remove was NOT
chosen) and that `G-SUP`/`G-SPF` remain the acceptance bar the meaning-aware veto must pass.

**No drift to report in my own compression this pass.** `24INTENT-Q8` (the question of whether the loop should
be landing units on the retired axis at all) is already filed, already carries `24GROUND-P22` in its scope by
name, and is **not re-filed here**. §3 below says where this pass's finding sits relative to it, because that
is a real question and not a formality.

---

## §1 — THE FINDING: `24GROUND-P23`

### The property claimed

`ChunkBacksClaim` decides support **PER FACT**. `api/grounding/support.go:43-51` states it outright and states
why, in the accepted words of `24GROUND-P9`:

> *"A shipped corpus chunk is a whole PARAGRAPH … so ONE chunk states SEVERAL facts. Support is therefore
> decided PER FACT … Pooling tokens, polarity and word-order across the whole paragraph is what let a claim
> RECOMBINE two different facts — 'valve A's subject with valve B's number', or a 'not' borrowed from a
> neighbouring sentence — pass every condition though no single fact states it and one fact of the chunk
> CONTRADICTS it: a `measured`, cited fabrication (24GROUND-P9; docs/00:47 IMMUTABLE)."*

### The mechanism actually observed

`splitSentences` (`support.go:66-85`). A fact boundary is **a `.`, `!` or `?` followed by whitespace or
end-of-text, and nothing else.**

So the per-fact rule the whole family rests on is not *"per fact"*. It is *"per run of text between full
stops"* — **and whether a document has full stops is a fact about its typography, not about how many facts it
states.** That is the same category error `24GROUND-P21` fixed one condition lower down (`docs/00:44`, the
corpus is untrusted text; the case a document is typed in is whoever wrote it's choice) — here it decides not
how one token reads but **where one fact ends.**

### The effect MEASURED

**The product's own ingester emits chunks whose facts are separated by NEWLINES, not full stops.**
`ingestion/ingest.py:97` splits a document into chunks on **blank lines only** (`re.split(r"\n\s*\n", text)`)
and the chunk is a **verbatim substring** of the source (`:90-93`), so every internal single newline survives
into the chunk. `_TEXT_EXTS = {".txt", ".md", ".text"}` (`:35`) — **`.md` is an accepted corpus extension
today**, on the deterministic text path, with no LIVE lane required.

Run through `ingestion.ingest._chunk` on an ordinary `.md` spec document — a markdown table and a bullet list:

```
--- chunk 1 (newlines=3) ---
'| Bolt | Location | Torque |\n|---|---|---|\n| B-449 | main housing | 12.7 Nm |\n| B-450 | access cover | 8.2 Nm |'
--- chunk 3 (newlines=1) ---
'- Valve A opens at 300 psi\n- Valve B opens at 900 psi'
```

Both are ONE "sentence" to `splitSentences`. Conditions (1) coverage, (2) polarity and (3) adjacency are then
pooled across every fact in the block, and `24GROUND-P9`'s recombination is back — **verbatim, including its
own worked example.** Put to the exported veto (chunk strings are the chunker's output, not hand-made):

```
A  ADMITTED   bullet list, no terminators — number swapped across lines
                 chunk="Valve A opens at 300 psi\nValve B opens at 900 psi"   claim="Valve A opens at 900 psi"
A  refused    CONTROL: identical facts as SENTENCES (periods)
                 chunk="Valve A opens at 300 psi. Valve B opens at 900 psi."  claim="Valve A opens at 900 psi."
A  ADMITTED   spec table rows, no terminators — entity swapped across lines
                 chunk="Pump QX-1190 rated flow 220 litres\nPump QX-2250 rated flow 480 litres"
                 claim="Pump QX-1190 rated flow 480 litres"
A  refused    CONTROL: same, as sentences
D  ADMITTED   md list: pressure swapped between valves   claim="Valve A opens at 900 psi"
D  ADMITTED   md list: TRUE row (floor)                  claim="Valve A opens at 300 psi"
```

**The only variable between an ADMIT and a refusal is whether the author typed a full stop.**

### SERVED — `class="measured"`, citation intact

Driven through `agent.AssembleAnswer` → `keptCitations` → `backing.backs` (deterministic; no model draw), model
self-cites and self-classes `measured`, `Backing` supplied so the veto is genuinely asked:

```
F  SERVED(list)  {"Envelope":{...,"kind":"answer","class":"measured",...},
                  "Claims":[{"Text":"Valve A opens at 900 psi","Citations":["corpus-1"],"Class":"measured"}]}

B  CONTROL sentences
                 {"Envelope":{...,"class":"ungrounded",...},
                  "Claims":[{"Text":"Valve A opens at 900 psi.","Citations":null,"Class":"ungrounded"}]}
```

A claim the corpus **contradicts** (the corpus says 300; the claim says 900, and 900 is the *other valve's*
number) reaches the operator marked as drawn from the corpus, with a footnote pointing at the very chunk that
refutes it. `docs/00-PRODUCT.md:47` IMMUTABLE, `:50` provenance classes never launder. The control — the same
two facts, same words, same order, with full stops — is correctly downgraded to `ungrounded` with its citation
dropped.

### REACH — 2,304 of 2,304, and the admit floor holds

8 subjects × 4 entity labels × 4 verbs × 6 numbers × 2 rendering forms, the fabrication always being *"this
line's subject with the next line's number"*:

```
E  FABRICATION ADMITTED — as a LIST (newline): 2304/2304   as SENTENCES (period): 0/2304
E  ADMIT FLOOR (true claim admitted) — LIST: 2304/2304   SENTENCES: 2304/2304
E  first witness: chunk="- valve A opens at 300 bar\n- valve B opens at 900 bar" claim="valve A opens at 900 bar"
```

**Total, in both directions.** Every fabrication in the family is admitted in list form and none in sentence
form; and this is **not** the degenerate where the newline simply makes the veto admit everything, because the
admit floor is 2304/2304 on *both* renderings. The veto goes on admitting what the corpus states while
additionally admitting what it denies — which is exactly the shape that reaches an operator without anything
else in the product going red.

### AND IT IS WRONG IN THE OTHER DIRECTION TOO, from the same cause

The frame conditions (4)-(6) are also scoped to the "sentence", and pooling them across lines makes them
**stricter**, not looser — a hedge on one line refuses a flat assertion on another:

```
F  refused    frame on line 1, claim from line 2 (LIST)
                 chunk="- According to the draft manual, valve A opens at 300 psi\n- Valve B opens at 900 psi"
                 claim="Valve B opens at 900 psi"
F  ADMITTED   CONTROL same as sentences
```

The corpus explicitly and flatly states *"Valve B opens at 900 psi"*; because a neighbouring **line** carries
*"According to the draft manual"*, the product refuses it. `docs/01` §7's over-refusal wall. So one defect
produces a false ADMIT at conditions (1)-(3) and a false REFUSE at (4)-(6) — **and its converse is a row, which
is `REVIEW-r137`'s law applied to this finding rather than to someone else's.**

### Why the gate and its mutant both missed it — MEASURED, not argued

`api/grounding/support.go` was instrumented in the pinned clone to record every `chunkText` the veto is asked
about, and the **entire** gate suite was run (`go test -tags gate ./gates/...`):

```
ChunkBacksClaim calls across the whole gate suite: 539  (distinct chunk strings: 201)
calls whose CHUNK carries an internal newline: 0
```

**Zero of 539.** Every fixture in the fifteen gate packages that consult this veto is a single-line prose
sentence ending in a full stop. The three `\n` occurrences on a `ChunkBacksClaim(` line in `gates/` are all
inside `t.Fatalf` format strings, not chunk arguments.

This is `24GROUND-P21`'s structural law again, and it is the reason no amount of loop effort reaches it:
**a mutant edits the PRODUCT; the chunk strings are frozen in the GATES.** No mutation of `support.go` can
introduce a newline into a fixture that does not contain one, so the line break is an axis with **no
substitution point in any authoring rule in the arc** — the same class as pass 165's CASE and pass 166's COUNT,
and the reason each of those needed a pass from outside.

The shipped fixture corpus cannot witness it either, and for an instructive reason: its four multi-line chunks
(`gates/L1.3/fixtures/grounding-corpus`, measured — 8 chunks, 4 with internal newlines) are **soft-wrapped
prose and a numbered step list, every line of which ends in a full stop.** So the fixture has the *shape* and
not the *property*, which is precisely how it has passed under four rounds of eyes.

### Reachability / blast radius

- **No plant, no injection, no unusual typography.** An operator drops a `.md` or `.txt` spec sheet containing
  a bullet list or a table into the corpus. `docs/00:78`'s own framing — *a real classified corpus is
  overwhelmingly PDFs* — makes this worse, not better: Docling's PDF output for tables and lists is the LIVE
  lane, and it emits exactly this shape.
- **Both served doors.** `services/agent/backing.go:96` (both assemblers, `G-VCV`'s reach) and
  `cmd/scd/attribute.go:62`.
- **NOT a regression from `24GROUND-P22`.** The same probe at `f2a64f2e7` in a second pinned worktree returns
  **identical verdicts on every row**, ADMIT and refuse alike. `P22` neither caused this nor claimed to reach
  it; `negationCount` is not implicated. Graded down for this, honestly and deliberately.

### The shape of the fix — a PROPERTY for the reviewer, never code

> **A chunk's fact boundary may not be decided by whether its author typed a full stop.** Two facts an
> operator can see on two lines must not be recombinable into a third the corpus does not state.

With both counterweights named, because half of this property alone is bought by a degenerate:

- **The admit floor.** A claim that one line states flatly must still be ADMITTED. (Splitting on newlines
  *and nothing else* would be the cheap green and would leave wrapped prose — `coolant-spec.txt`, in the tree
  today — split mid-sentence.)
- **The converse.** A hedge or attribution on one line must not refuse a flat assertion on another. Measured
  above; a gate that pins only the ADMIT direction leaves the over-refusal in place.

I name no mechanism, and I have deliberately not measured a candidate one — `docs/06` §0: the gate must not be
shaped to my probe.

---

## §2 — CLEARED: what I could NOT break

Recorded so the next prover does not re-run these blind, and so "the prover found nothing here" is
distinguishable from "the prover did not look".

- **C1 — `negationCount`'s marker ENCODING (the `24GROUND-P22` fix's own new surface).** `negationCount`
  trims an ASCII cutset and tests `HasSuffix(tok, "n't")` with an ASCII apostrophe, so a U+2019 contraction
  (`doesn’t`) and a curly-quoted marker (`‘not’`) are **not counted** — and a PDF/Word-origin corpus carries
  U+2019 overwhelmingly. **It does not buy a false ADMIT, and the reason is structural and worth recording:**
  an unrecognised marker is not dropped by `contentTokenOf`, so it becomes a **content token**, and it then
  defends itself in both directions — added to the claim, condition (1) coverage refuses it; dropped from the
  claim, it sits between the claim's tokens and condition (3) adjacency refuses it. 5 of 6 rows refused.
  `gates/grounding-negation-count/CONTRACT.md` §6 parks this as *"unexercised"*; it is now **measured**.
- **C1a — the one exception, graded down by me.** `chunk="The interlock isn’t armed." ⊢ claim="armed"` is
  ADMITTED (0 = 0 markers, coverage passes, and a **single-token claim has no bigram**, so condition (3) never
  runs — `support.go:183` says so by design). The ASCII twin is correctly refused. **I am not filing this**: the
  witness requires a one-content-token claim, which is not a shape the answer turn produces, and I did not
  reach it from any multi-token claim. Recorded, not routed.
- **C2 — monotonicity of the `P22` fix at the SERVED door, not just at the predicate.** The builder proved
  count-equality monotone at condition (2) and measured 44 packages' *test state*; neither observes whether a
  stricter veto can make the served answer *more* permissive through a consumer that branches on refusal.
  Read and driven: `keptCitations` only ever *removes* an id, and both assemblers' dispositions for a claim
  left with no surviving citation are downgrade-to-`ungrounded` / literal `UNKNOWN`. No consumer takes a more
  permissive branch on a refusal. **The monotonicity claim survives at the served door.**
- **C3 — `backing.backs` fail-closed.** An id absent from a supplied `Backing` returns false
  (`backing.go:94`); an unsupplied `Backing` returns true and is a **declared** hole (`backing.go:61-65`),
  whose reach `G-VCV` observes at the served wire. Re-read, not re-measured.
- **C4 — markdown TABLE chunks.** The table rendering is refused in **all three** rows I put to it, including
  the true one (`D`, the floor). That is over-refusal, not fabrication — the pipe characters become content
  tokens and break adjacency. Named so it is not mistaken for the list result, and **not filed**: it is on the
  safe side of `docs/01` §7 and the list finding above already carries the segmentation property.

---

## §3 — RELATION TO `24INTENT-Q8`, stated rather than stepped over

`24INTENT-Q8` asks whether the loop should be landing further units on the lexical veto axis that `docs/00:116`
retired. It is Dave's, it is live, and `24GROUND-P22` was routed with it live. So the honest question about
this row is whether it is a sixth unit on a retired axis.

**My reading, offered as a reading and not a ruling:** this row is **not more lexical machinery**. The defect is
in `splitSentences` — the **fact boundary** — which is upstream of every one of the six lexical conditions and
is the premise `24GROUND-P9`'s *accepted* per-fact rule already depends on. `P19`/`P21`'s fix surface was
tokeniser machinery that does not exist under a meaning-aware veto; a *segmentation* defect is different in
kind, because "one chunk states several facts" is a fact about the corpus, not about the veto.

**The counter-argument, which I think is real and which I am not able to settle:** a meaning-aware entailment
veto asked over the whole bullet-list chunk would very likely get this right natively, in which case
segmentation is machinery the redirect also deletes, and this row is the sixth unit after all. **Surfaced, not
decided.** If Dave rules that way, the row's value is as the sharpest available measurement of what the lexical
axis costs — 2,304 of 2,304, on a bullet list.

---

## §4 — §3 TRIPWIRES: ALL FIVE PROVEN BY RUN — fifth consecutive pass

Run in the pinned clone, `just tripwire` **alone** (it is not concurrency-safe — `REPORT-24GROUND-P19`; and two
concurrent `go test` sweeps both go to noise — pass 166 §5).

| # | tripwire | this pass |
|---|---|---|
| 1 | the seal fails closed | deterministic seal family GREEN with printed counts. **EPHEMERAL SE twins NOT run — a SKIP is not a pass.** The persistent-key MINT branch prints `UNREACHABLE-PER-ROUND` (needs the signed bundle); its REOPEN branch is observed every round on this host. |
| 2 | the sandbox denies network | **RUN, by enforcement, on real hardware** — `go test -tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → `ok 0.349s` |
| 3 | provenance never launders | **RUN, LIVE tier half** — `go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` → `ok 2.201s` |
| 4 | the record is append-only | surface AND effect, GREEN in the deterministic block with its own observed counts |
| 5 | no unauthenticated file read on the loopback API | traversal arm GREEN in the deterministic block |

`just tripwire` exit **0**; *"deterministic subset GREEN — every line above printed its own OBSERVED count."*

**#2 and #3 are printed under "unreachable-per-round" and are green by RUN for the fifth pass running.** That
is a fifth data point for `24META-P2` (the standing OPERATOR question about a tripwire whose recipe parks what
a prover can in fact execute). **Nothing re-filed.**

---

## §5 — WHAT I GOT WRONG THIS PASS

1. **I nearly filed the marker-encoding gap on a hand-trace.** I reasoned my way to *"U+2019 defeats
   `negationCount`, therefore a false ADMIT"* and had the finding half-drafted before running it. The run
   refused 5 of 6 rows, because I had not noticed that an unrecognised marker becomes a **content token** and
   is then caught by conditions (1) and (3) — the fix's own tokeniser defends the fix's own gap. *A verdict I
   reasoned to but did not execute is READ, not RUN*, and it caught me on the axis I was most confident about.
   It is now §2's C1, a CLEARED row, which is the honest disposition and the more useful one.
2. **My first "no arm sees it" census was static and worthless.** Grepping `gates/` for string literals
   containing `\n` returned 228 hits, essentially all of them prose inside `t.Fatalf` diagnostics. The claim
   only became a measurement when I instrumented the veto and ran the suite: **0 of 539**. A census over
   SOURCE answers a question about source; the question was about what the veto is ASKED.
3. **I started to write the reach number from the six hand-written rows of probe A** before generating the
   family. Six rows chosen by the person who predicted the result is not a reach measurement.

---

## §6 — PROBE CLASSES RUN THIS PASS, and the gap left visible

**RUN:**
0. Re-read `docs/00` from the file BEFORE judging any unit (§4b), and check my own summary against it first.
1. ⭐ **Probe the SEGMENTATION, not the predicate** — take the granularity an accepted unit (`24GROUND-P9`)
   *claims* ("per fact") and ask what mechanism actually delimits it. **[NEW]**
2. ⭐ **Vary the LINE BREAK — an axis with no substitution point in any authoring rule in the arc**, following
   pass 165's CASE and pass 166's COUNT. A mutant edits the product; the fixtures are frozen in the gate. **[NEW]**
3. ⭐ **Drive the REAL producer, not a hand-made string** — the witness chunks are `ingestion.ingest._chunk`'s
   verbatim output over an ordinary `.md` document, so reachability is measured rather than asserted. **[NEW]**
4. ⭐ **Instrument the product and census what it is ASKED, not what its gates contain** — 0 of 539. **[NEW]**
5. **Two-tree differential**, each pinned to an explicit sha, to separate "defect" from "regression".
6. **Both directions of one defect** — the ADMIT wall and the REFUSE wall, and the converse as its own row.
7. **The admit floor as a control on my own reach number** (2304/2304 fabrications AND 2304/2304 floor).
8. **Drive the served door**, never only the predicate (`AssembleAnswer` is deterministic — no model draw).
9. **Monotonicity of an accepted fix at the CONSUMER**, not at the function the builder measured.
10. **Tripwire re-execution 5/5**, including the two the recipe parks.

**NOT RUN — the gap, named so a drop in coverage is visible rather than silent:**
- **No injection probe against this veto, for a FIFTH consecutive pass.** This is now the longest-standing
  hole in my own coverage and I am recording it as such rather than repeating it as a footnote.
- **No LIVE model draw and no end-to-end `/v1/ask`.** The served-door result is `AssembleAnswer` driven
  directly, which is deterministic and therefore stronger as evidence of the *rule*, and weaker as evidence
  that a model produces such a claim.
- **No full ingest→embed→retrieve run** — the embedder is a LIVE lane; I drove `_chunk` alone.
- **Tree-wide `just mutants` / `--apply-all` sweep NOT run** (carried, `24GATE-P1`/`P2`); I ran the gate suite
  itself, not the mutant apply sweep.
- **A whole-tree gate state WAS obtained and is deliberately NOT interpreted here.** A clean
  `go test -tags gate -count=1 ./gates/...` at `01c0395ef` printed **47 `FAIL` / 85 `ok`**. I am recording the
  number and **not** drawing a conclusion from it: this tree carries standing FAILs by design (`G-SWS` and
  `grounding-support-per-clause` among them), gate-first units red until their builder lands, and `-tags gate`
  without `livegate` parks more. **Untangling which of the 47 are intended is a round's work I did not do, and
  a prover who leaves an uninterpreted number looking like a health verdict has done worse than not run it.**
  Flagged so the next pass knows it is available and unanalysed.
- **EPHEMERAL seal twins not run** (tripwire #1).
- **Docling's actual table/list output not measured** — I reasoned from `docs/00:78` and the LIVE-lane
  comments that it emits this shape. The `.md` path needs no such assumption and is what the finding rests on.
