# REVIEW r240 — `24RETR-P21` Phase-2 training corpus frozen; verified independently

**Lane:** reviewer, under the standing P21 pin (`ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4). Picks up from
`830697699` (`REVIEW-r239`, slice 4 mid-run) through the operator's own direct intervention that landed
while the loop was stopped (`ops/conductor/STOP` present, then cleared — `36f006fb7`).

## Phase check — what actually changed since r239

Independently re-verified rather than trusting the commit messages:

- Slice 4 (the loop's own `phase2-corpus-pairs-run4.txt`) finished clean after r239's read: `EXIT: 0`,
  `END: 2026-09-24T15:37:21Z`, `SUMMARY: considered=250 too_short=98 gen_rejected=1 ensemble_dropped=14
  accepted_positive=137 perturb_negatives=143`. Arithmetic reconciles (`98+1+14+137=250`); `grep -c
  '^ROW:'` → `280 == 137+143`.
- Separately, the **operator ran the full Phase-2 corpus generation directly** (Desktop Commander,
  unsandboxed, per `D-25`'s own binding), a single unbroken run 2026-09-24 17:02 → 2026-09-25 00:13 UTC
  (~7.2h) over the full `eval/goldset/phase2_corpus_scope.json` scope, producing
  `ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt` — now the **frozen Phase-2 training
  input** (commit `7dcadae20`). The loop's own incremental slices 1-4 (chunks 0-1000, all clean EXIT:0)
  are superseded and preserved for provenance only, not part of the training input (commit `db3d7b08d`,
  correctly reasoned in its own message).
- The real `HOLE-1` 120-control wrong-value instrument also landed the same way
  (`wrongvalue-control-clean-pair-run1.txt`) — this is a **re-preservation of a run already verified at
  r231** (`8b5527575`/`e241b0db1`), not new evidence; re-confirmed present and byte-identical to r231's
  own read (AND-ensemble control false-accept 0/120, all three classes 0/49, 0/34, 0/37).

This round's actual verification work is the **sample4000 freeze**, which no reviewer round has looked at
yet.

## Independent verification of `phase2-corpus-pairs-sample4000.txt`

Did not trust the commit message's arithmetic — recomputed all of it:

- **Header:** `INPUT-SET: eval/goldset/phase2_corpus_scope.json blob=7126bd8c01...` — `git rev-parse
  HEAD:eval/goldset/phase2_corpus_scope.json` returns the identical blob hash. `MODEL` digests present for
  both `gpt-oss:20b`/`gemma4:26b`, `LINEAGE: violations=0` in-header.
- **Summary arithmetic:** `considered=4000 too_short=1295 gen_rejected=8 ensemble_dropped=141
  accepted_positive=2556` → `1295+8+141+2556 = 4000`, exact.
- **Row count:** `grep -c '^ROW:'` → `5385`; `label: true` count `2556` (matches `accepted_positive`
  exactly), `label: false` count `2829` (matches `perturb_negatives` exactly).
- **JSON validity:** parsed all 5385 `ROW:` lines with `json.loads` — 0 malformed, matching the commit
  message's claim (verified independently, not taken on citation).
- **`retrieval_text` invariant (`D-25` binding 3):** `grep -c 'retrieval_text'` over the whole file → `0`.
  Also read the generator itself, `eval/phase2_corpus_pairs.py` — the invariant is enforced BY THE SCRIPT
  (an import-time `assert "retrieval_text" not in PREMISE_QUERY`), not left to caller discipline, exactly
  as `D-25` bound.
- **Shared-generator discipline (`D-25` binding 2):** `eval/phase2_corpus_pairs.py:38` imports
  `perturb_classes` from `eval.wrongvalue_perturb.perturb` (the same already-gated module `24RETR-P22`
  built) — no forked negative generator.
- **Manual label-sanity spot-check, 10 rows** (`random.seed(7)` over the full 5385, plus a targeted read
  of two multi-perturbation clusters — the UNICEF/Iran row and the Evil Corp/FSB row, each read against
  their FULL premise, not the 180-char preview): every `label: true` row's claim is a straightforward
  restatement of something actually present in its premise; every `label: false` row is a genuine
  wrong-value perturbation (year shifted, section number shifted, an entity swapped for `XYZ`) of an
  already-accepted true pair, verified against the same full premise text. No hallucinated claim, no
  mislabelled pair, no case where a `perturb_classes()` output happened to still be true of the premise.
  Consistent with every prior spot-check this campaign has run (r206, r215, r231, r237).

**Verdict: the frozen Phase-2 training corpus is sound** — arithmetic, JSON validity, the safety
invariant, the shared-generator discipline, and label sanity on a real sample all independently confirm
what the freeze commit claims. `2,556` distinct source chunks (not ~4,000 — the commit message's own
honest caveat, independently reconciled above) is the real diversity figure Phase-2 acceptance should
weigh, not an assumed 4,000.

## Standing checks

- `sh scripts/citations.sh --check` → `cited=385 resolving=380 violations=0`
- `sh scripts/lineage.sh --check` → `files=395 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `git status --short` → clean except one pre-existing untracked `ops/conductor/DIGEST-20260925.md`
  (conductor tooling output, not this round's concern).

## `D-25` binding 5 — no gate owed for this pipeline

Restated, not reopened: the corpus-generation pipeline itself gets no `gates/` unit (matches the
campaign's other one-off `eval/` harnesses). The already-standing requirement — the eventual distilled
model swap into `services/entail`/`cmd/scd-entail` needs its own gated unit before it counts as done — is
untouched and still owed whenever Phase 2 produces a candidate model.

## What I did not do

No gate, no mutant (none owed, `D-25` binding 5). Did not launch or run anything (builder-lane act). Did
not train anything — Phase 2 kick-off (train the distilled student verifier from this frozen corpus) is
builder-lane work and has not started as of this commit. Did not work `24CONF-P29` (HIGH, prover pass 200)
or `24CONF-P27` (MED, routes to adjudicator) — pin holds, and this round found real, unworked P21
verification work, so P21 is not idle.

## Open items, unchanged by this round

- `24CONF-P29` (HIGH, `gates/conductor-rails` `G-RAIL-g` pushd/popd gap) — next in queue the first round
  P21 is genuinely idle.
- `24CONF-P27` (MED) — routes to the adjudicator lane (a ruling question about whether the pin admits a
  severity carve-out), not reviewer's to resolve.
- `D-22` Part B is now fully discharged (operator ran it); `D-24` (the cross-lane staging split) remains
  open, unrelated to this round's clean tree.

## Next, per the pin

Builder lane: Phase 2 kick-off — train the distilled student verifier against the frozen 5,385-pair
corpus. The Phase-2 acceptance ledger (frozen 134-case `eval/goldset/verifier/cases.json`, adversarial
wrong-value coverage via the already-gated `eval/wrongvalue_perturb/perturb.py`, one phase per fresh
builder context) governs when that lands back here for review — this round only verified the training
INPUT, not a trained artifact. Once a candidate model exists, the reviewer owes the gated unit for the
`services/entail`/`cmd/scd-entail` swap (`D-25`'s restated requirement) before anything ships.
