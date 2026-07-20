# TODO-L3.5 — Proactivity Tier 2: the quiet ranked list

Gated & ready per REVIEW-L3.5.md. Home FROZEN to `services/agent` (package `agent`),
alongside L3.1–L3.4. Build to `gates/L3/CONTRACT.md §L3.5`.

## Signatures to implement (frozen — do not drift)

- `type Surfaced struct { Entry envelope.Envelope; Why string }`
- `func Rank(now time.Time, candidates []envelope.Envelope) []Surfaced`
  - NO model / callback / channel param (signature carries "model decides nothing" + pull-only).
  - Returns ONE Surfaced per candidate (ranks all; the top-K cut is L5.2's, not here).
  - Order TOTAL + STABLE + a function of CONTENT, not input position.
  - `Why` non-empty for every entry.
  - Uses `now` only (never time.Now() inside) for any recency component.

## Gates (gates/L3/l35/) — each an effect

- G-L3.5a reproducible: identical order across 16 calls on same input.
- G-L3.5b total order: permuting input leaves output order unchanged (tie-break by content key, not position).
- G-L3.5c every entry: `Why` non-empty (TrimSpace).
- G-L3.5d bijection: one Surfaced per candidate, every Entry.ID a real candidate, none dropped/dup.

## Plan (priority)

1. [ ] Write `services/agent/salience.go`: `Surfaced` + `Rank`.
   - Copy candidates (never mutate input).
   - Deterministic total order: primary recency (newer first, by `Entry.Time`),
     tie-break by `Entry.ID` ascending (content-derived → permutation-invariant + total).
   - `Why`: computed from the record's own fields (class, kind, recency vs `now`) — a real
     reason, never a constant badge (a stub is a lie with a timestamp).
2. [ ] `go build ./...` clean.
3. [ ] `go test -tags gate ./gates/L3/l35/` GREEN.
4. [ ] Prove each check bites (my own scratch mutants, thrown away) before trusting green.
5. [ ] `go test -tags gate ./gates/L3/l3{1,2,3,4}/` still GREEN (unaffected).
6. [ ] Commit at green. Write REPORT-L3.5.md.

## HOLES

- Salience FORMULA is deliberately NOT frozen (CONTRACT §Deliberately NOT frozen). I chose
  recency-primary + ID tie-break: deterministic total order, defensible, docs pins none.
  Recorded as a builder choice, not a gate.
- Surface THRESHOLD (top-K "whether to show") is L5.2's, NOT the ranker's. I rank ALL
  candidates per the freeze. No filtering — I do not intend to argue the reviewer's channel
  here; ordering-only is correct and keeps the vacuity guards meaningful.
- `now` kept in signature (used for the recency component of Why + not needed for order since
  order uses Time directly). Not arguing it away — recency is a legitimate salience signal.
