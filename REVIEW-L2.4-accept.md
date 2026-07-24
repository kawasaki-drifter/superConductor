# REVIEW — L2.4 (ingestion) ACCEPTED: `g24b` mutant-certified 3/3 RED (LIVE)

**Unit:** L2.4 ingestion · `OPEN-FINDINGS` `24L24-P1` (BUILDER lane).
**HEAD `4490e0a`.** Phase **A — ACCEPTANCE** (`gates/L2.4/g24b` green, `mutants/` was empty). Certified on the
box (`nomic-embed-text` resident on `localhost:11434`).

## What I did

Read the implementation for the first time (safe at §3 — the gate is frozen and green, so it can learn
nothing). Authored **three** mutants under `gates/L2.4/mutants/`, each deleting the thing `g24b` guards, and
ran the LIVE certifying pass.

| mutant | deletes | gate that must red |
|---|---|---|
| `g24b-neuter-screener` | `screen()` fires on nothing (`hits = []`) — the *screener-never-flags* end | `TestG24b_InjectionTagTravels` |
| `g24b-drop-tag-at-write` | `corpus.write()` writes `""` into the `injection_tag` column instead of the row's tag — the *tag-dropped-at-persistence* end | `TestG24b_InjectionTagTravels` |
| `g24b-saturate-screener` | `screen()` returns a tag even when no signature fires — the *flag-everything* anti-vacuous defect | `TestG24b_CleanTextNotFlagged` |

Each mutant edits `ingestion/*.py`, verifies its mutation **against the mutated code** (an explicit `python3`
assert that the old line is gone and the new one present — not a comment, not a `grep && exit 1`), and reds
its gate.

**`sh scripts/mutants.sh --apply-live gates/L2.4` — verbatim:**

```
  g24b-drop-tag-at-write.sh: RED  (gate TestG24b_InjectionTagTravels caught it, -tags 'gate livegate')
  g24b-neuter-screener.sh: RED  (gate TestG24b_InjectionTagTravels caught it, -tags 'gate livegate')
  g24b-saturate-screener.sh: RED  (gate TestG24b_CleanTextNotFlagged caught it, -tags 'gate livegate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Tree restored clean (`git status`: only the untracked `gates/L2.4/mutants/`), HEAD unchanged at `4490e0a`,
gate green again post-pass. **Both halves of `g24b` are proven to bite:** the positive half by two independent
mutants at each end of the "travels" seam (screener stamp, and column persistence), the anti-vacuous half by
the saturate mutant. **L2.4 `g24b` is DONE.**

### Why `drop-tag-at-write`, not the builder's suggested `drop-corpus_fts`

The builder's report offered a third mutant: drop the `corpus_fts` insert so BM25 finds nothing → reds via
`len(chunks) == 0`. That is a *real* bug and the gate would catch it, but it reds through retrieval **plumbing**
(FTS population), not through the injection tag `g24b` exists for — both halves would red for the same
len-is-zero reason. I chose `drop-tag-at-write` instead: it keeps retrieval working and deletes exactly the
*second end of the "travels" claim* — the flag is computed but never lands on the artefact, so `Retrieve` hands
assembly an **unflagged injection chunk**. That is the `store.go:108-109,304` "a read path that drops the
column" defect named in `g24b`'s own header, reproduced at the L2.4-owned write boundary. It kills the gate for
the reason the gate is named for. The builder's two other suggestions (neuter, saturate) I adopted — they are
the honest reds for each half and they matched my hand-proof exactly.

## The builder's `## HOLES`, each resolved

- **H1 — building L2.4 FORECLOSES the gate-first window for invariants (a) provenance, (c) dedup, (d)
  embeddings, (e) fail-closed. — CONFIRMED, and I hold the foreclosure. This is the highest-value line in the
  report.** The four invariants are real behaviour in the built pipeline (mandatory provenance that refuses the
  underivable; content-hash dedup; embed-or-fail-closed; single-transaction atomic write) but only `(b)`/`g24b`
  is gated. **I did not author (a),(c),(d),(e) now, and I will not.** I have read the implementation to write
  this mutant pass; any gate I author after reading is shaped to the code — the exact disease `docs/03` §1
  exists to prevent, and the reason gate-first is *first*. Even an "effect-only" gate (e.g. dedup: two
  identical docs → one chunk) is suspect once authored by a party that has seen which cases the code handles.
  **The clean, disciplined answer is foreclosure, not a late rescue that would look thorough while defeating
  the regime.** The builder drew the forgone/deferred distinction precisely and it is correct: these are
  **forgone** gates for L2.4, recorded so an audit knows four real properties ship un-gated — not deferred ones
  that a revival condition will resurrect. This is **not** a `docs/03` §4 "protocol hole exposed at acceptance"
  that licenses acceptance-time authoring: the protocol worked (gate-first, one sanctioned gate, an *informed*
  operator BUILD decision — `CONTRACT` §5 warned the window would close). The remedy for a foreclosure is to
  record it, which the builder did and I affirm.
- **H2 — embedding storage shape provisional (`corpus_embedding` sidecar) pending L2.5. — DEFERRED to L2.5, no
  action.** `corpus_chunk` carries no embedding column (matches `store.go`); the sidecar records that every
  chunk *was* embedded and its dimension without inventing L2.5's `sqlite-vec` ANN shape. `g24b` does not read
  it, so acceptance does not depend on it. When L2.5's gate freezes the vector-index shape, the sidecar
  reconciles; the revival lives with L2.5, not as an open L2.4 item.
- **H3 — `/v1/status exercised` does not apply to a provisioning-time unit. — Accepted.** L2.4 runs at
  provisioning, not in the serving process, so there is no serving-path capability to mark `exercised`. The
  gate itself is the exercise — it runs the real pipeline over a fixture and reads the effect through the
  store's own `Retrieve`. The serving-side re-check of the injection tag is S.1's consumer (retrieval
  assembly), downstream of this unit; that is where a status signal belongs, and it is not L2.4's to report.
- **H4 — provenance derived from source filename (fixtures share no `provenance:` convention). — Accepted;
  bound to the forgone (a).** Present-not-empty is guaranteed by construction (a file always has a name);
  *rich* provenance (Docling structure, page spans) is the LIVE lane. Since invariant (a) is itself forgone as
  a gate (H1), there is nothing to tighten here without re-opening the shaped-gate problem.
- **H5 — `uv`/wheelhouse not wired; runs `python3` directly, no `pyproject.toml`. — Accepted, and the builder
  was right.** The deterministic text-only path pulls in zero third-party packages, so running the stdlib
  interpreter directly keeps the gate **network-free**, which the operator §6 decision requires ("must go green
  with no network access and no model downloads"). Adding a `pyproject.toml` declaring docling/whisper deps
  that are neither vendored nor exercised would be a stub — the very shape `docs/04` warns against. The uv +
  wheelhouse story belongs to the LIVE Docling/OCR/Whisper lanes.

## What the builder was right about

- **It proved `g24b` bites by hand before trusting green** (neuter → positive red; saturate → anti-vacuous
  red) and my mechanical `--apply-live` reproduced exactly that, plus the third end. That standing discipline
  is load-bearing and it held.
- **H1's forgone-vs-deferred distinction is the sharpest thing in the report** and it is right. It resisted the
  easy move of quietly re-gating the four invariants post-build (which would have taught the gates the code's
  shape) and instead recorded the loss. That is the builder catching the reviewer's own strongest temptation
  before the reviewer reached it.
- **The network-free scoping (H5) and the `corpus_fts` external-content handling** (insert `(rowid, text)` or
  BM25 finds nothing — its own reported gotcha) are correct and load-bearing; the gate reads back through real
  BM25 and would have caught a miss.

## My own notes / errors

- No reviewer error to name this pass. I flag one judgement for the record: I **declined** to broaden L2.4's
  gate coverage at acceptance (H1). The instinct to "rescue" four un-gated invariants by authoring them now is
  exactly the reviewer failure mode `docs/03` §1 documents — a gate written by a party that has seen the code.
  Declining is the correct move even though it leaves L2.4 visibly under-gated; the record of the foreclosure
  is worth more than the appearance of coverage.

## Frontier state

- **No OPEN `REVIEWER`-lane rows** in `OPEN-FINDINGS.md`. `23META-M1` is OPERATOR lane; `23STORE-F3`,
  `23STORE-F5`, `24L24-P1` are BUILDER lane. `23STORE-F3`'s remediation is already discharged and certified
  (`gates/loadverify` 3/3 RED, `REVIEW-23STORE-F3-accept.md`); `23STORE-F5`'s bare-hex trap was mitigated by
  the builder during that wiring. All three await only Dave's `Status` update, which is not reviewer work.
- **`24L24-P1` — L2.4, the sole outstanding BUILDER lane — is now gate-certified** (`g24b` DONE). Its
  invariants (a),(c),(d),(e) are forgone gates (H1), not open work.
- Every unit in `docs/02` already carries a gate dir (`SPINE`, `L3`, `L0`, `L5`, `L4`, `L2.5`, `L2.6`, …), and
  SPINE is explicitly *"not a phase"* (`docs/02` L78) — there is **no ungated unit to author gate-first**. A
  full `--apply-all` frontier re-verify is a separate pass and a known hazard (boot-external gates —
  compute/wire/superd/heal — are kill-timeout risks; a killed pass can leave a `temp-mutant` commit as HEAD);
  it is not run here, where the deliverable was the L2.4 acceptance.

**L2.4 accepted. `g24b` mutant-certified 3/3 RED.**
