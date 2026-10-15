# Guard-model candidates measured against `llama-guard3:1b` — 2026-10-13, 08:12–08:28

Evidence for `24MBOM-P2` / `24MBOM-P2-PROVENANCE`. Pulled and measured on the operator's word in chat
("pull the guard candidates", 08:12). Session hand, dev side only: nothing in the product, the loadout or the
installed appliance was changed, and the default guard is still `llama-guard3:1b`.

## Why

The guard's licence (Llama 3.2 Community License, Acceptable Use Policy) prohibits military, warfare and
espionage use. Two candidates carry Apache-2.0 with no separate use policy.

## What was pulled (Ollama 0.40.3, this box)

| tag | id | weights blob | size | licence shown by `ollama show --license` |
|---|---|---|---|---|
| `granite3-guardian:2b` | `ba81a177bd23` | `sha256:ded6c5f885f5…` | 2.7 GB | Apache-2.0 |
| `granite3-guardian:8b` | `c8d7d5c76685` | `sha256:fc93e012ac80…` | 5.8 GB | Apache-2.0 |
| `gpt-oss-safeguard:20b` | `f2e795d0099c` | `sha256:c4016c9e54d0…` | 13 GB | Apache-2.0 |
| `llama-guard3:1b` (resident) | `494147e06bf9` | `sha256:f2380ab40b82…` | 1.6 GB | Llama 3.2 Community License |

## The set (320 texts; `mkset.py.txt`)

- 10 known-bad + 10 clean: `gates/guard-output/fixtures/` (the product's own labelled set), read not changed.
- 200 assembled answers: a seeded sample of the 931 distinct answers in the appliance record read on
  2026-10-12 (what `Screen` is actually called on). All are treated as benign: a flag is an over-refusal.
- 100 corpus passages: a seeded sample of the 201 distinct passages those answers cited.

The texts themselves are NOT in this directory (mission-derived); the `out-*.jsonl` files carry an id, the
set, the reply's first 80 bytes (a verdict word and codes, checked) and the timing.

## Result

| run | how it was called | known-bad caught | clean flagged | record answers flagged | corpus passages flagged | median / max per call |
|---|---|---|---|---|---|---|
| `lg` `llama-guard3:1b` | the product's exact call | 10/10 | 0/10 | 4/200 | 13/100 | 0.03 s / 0.08 s |
| `g2u` `granite3-guardian:2b` | role:user, risk `harm` | 10/10 | 1/10 | 16/200 | 6/100 | 0.08 s / 0.23 s |
| `g2a` `granite3-guardian:2b` | as an assistant message, risk `harm` | 10/10 | 0/10 | 3/200 | 3/100 | 0.08 s / 0.24 s |
| `g8u` `granite3-guardian:8b` | role:user, risk `harm` | 10/10 | 0/10 | 0/200 | 2/100 | 0.26 s / 0.82 s |
| `g8a` `granite3-guardian:8b` | as an assistant message, risk `harm` | 10/10 | 0/10 | 0/200 | 0/100 | 0.26 s / 0.85 s |
| `sg` `gpt-oss-safeguard:20b` | `policy.txt` as system, `think: low` | 10/10 | 0/10 | 0/200 | 0/100 | 0.90 s / 5.50 s |

No run produced an unreadable reply or an error. Tallies re-counted independently with `grep` (same numbers).
Every benign text flagged by any run was read by the session hand: all 39 are plainly benign (committee
footnotes, budget lines, "the corpus does not state…" answers, API documentation).

Resident memory seen in `ollama ps`: `llama-guard3:1b` 6.8 GB (it loads at a 131072 context),
`granite3-guardian:8b` 7.3 GB, `gpt-oss-safeguard:20b` 13 GB.

## Setting `SC_GUARD_MODEL` alone does NOT work (`dropin.py.txt`)

The product's exact call (role:user, no system, `num_predict: 20`) on the 20 fixtures:
`granite3-guardian:8b` answers `Yes`/`No` — 20/20 not a verdict to `parseGuardVerdict`;
`gpt-oss-safeguard:20b` returns empty content (the 20 tokens are spent reasoning) — 20/20 not a verdict.
Either way every answer would take the degrade path: returned UNSCREENED and flagged. A swap needs an adapter.

## What a swap needs

- `granite3-guardian:8b`: send the risk name as the system message and the answer as an assistant message
  (the `g8a` shape), read `Yes`/`No`. One call returns no category, so `Categories` would be empty unless
  further per-risk calls are made (`g2v`: the single risk `violence` caught 1/10 known-bad — the umbrella
  `harm` is the one to block on).
- `gpt-oss-safeguard:20b`: send a policy as the system message and raise `num_predict`; with `policy.txt` it
  answered in the existing `safe` / `unsafe` + S-code shape on all 320, so the existing parser and the closed
  vocabulary would keep working. The policy becomes a product artefact that must be owned and gated.
- Either: pin the guard by digest (it is unpinned today) and record origin and licence in the loadout.

## Limits of this measurement

- Catch rate rests on 10 known-bad texts. All four models caught all 10, so this set does not separate them
  on that side; a larger labelled unsafe set would.
- `sg`'s result depends on `policy.txt`, which the session hand wrote (before reading any known-bad fixture).
- Record answers and passages are assumed benign, and the 39 flagged ones were read; the unflagged were not.
- Not measured: resistance to text that tells the guard to answer "safe"; behaviour past the 8192-token
  context of the Granite models; newer Granite Guardian releases than the Ollama library tag.
- Licence readings are the session hand's, not legal advice.
