# TODO — L2.1 The Envelope

Building `api/envelope` to `gates/L2.1/CONTRACT.md`. Gate: `go test -tags gate ./gates/L2.1/`.
D0 is DONE. This is the first un-built gated unit in `docs/02` order (Track A foundation).

## Gap analysis (against CONTRACT.md + g21_envelope_test.go)

`api/envelope` BUILT — `api/envelope/envelope.go`. Gate green (7/7).

- [x] `Kind` type + 4 consts (question·answer·report·computation) — closed set
- [x] `Class` type + 4 consts (measured·inferred·computed·ungrounded) — closed set, laundering boundary
- [x] `Producer` struct {Model, Tier, PromptVersion}
- [x] `Envelope` struct {ID, Time, Kind, Class, Producer, Body, Links, Domain}
- [x] `New(id, t, k, c, p, body) (Envelope, error)` — refuses empty ID, zero Time, unknown Kind, unknown Class, zero Class
- [x] `(e Envelope) Validate() error` — same rules as New; zero-value fails
- [x] NO setters (SetClass/SetKind) — G2.1g
- [x] NO domain vocabulary fields — G2.1b
- [x] NO confidence/score float — G2.1c
- [x] Domain = `map[string]json.RawMessage`, opaque, round-trips verbatim — G2.1f

Proven-bites: neutering `Validate` to `return nil` turned G2.1d + G2.1e RED; restore → green.

## Gate map
- G2.1a CoreNeverReadsDomain — don't read `.Domain[...]` anywhere in core/services/api (envelope pkg excluded)
- G2.1b NoDomainVocabulary — field names
- G2.1c NoConfidenceScore — field names
- G2.1d ClassMandatory — New("",...class="") errors; zero Envelope.Validate() errors
- G2.1e UnknownKind/Class refused
- G2.1f Domain round-trips verbatim
- G2.1g Class/Kind immutable (no setter)

## Reviewer round 1 (REVIEW-L2.1) — NOT ACCEPTED, builder defect D0.3. RESOLVED.
Reviewer's 8 mutants all proven to bite, but sanctioned `--apply-all gates/L2.1` misreported them
VACUOUS: `apply_one` ran the gate against a hardcoded `./gates/D0/` (mutants.sh:140). L2.1's -run
pattern matched 0 tests there; `go test` exits 0 on "no tests to run" → read GREEN. Builder-owned fix.
- [x] Derive gate pkg from the mutant's own `mutants/` parent (`gates/<unit>/`) — commit `230b75b`.
- [x] Stale-lock diagnostic (HOLE 1): report empty size-0 lock as interrupted-op artifact + `rm`
      remediation; refusal stays unconditional, NO auto-removal (race → corrupts live index op). `73a2e45`.
- [x] Verified: `--apply-all gates/L2.1` → MUTANT PASS (8/8 RED); `--apply-all gates/D0` → MUTANT PASS
      (regression clean); `--apply` single path derives correctly; gate 7/7 green; coverage complete.
      HEAD unchanged, tree clean after runs.

## HOLES
- (env, RESOLVED as diagnostic) Stale empty `.git/index.lock` re-reds an accepted unit. Fixed the
  *message* only — auto-removal deliberately rejected (git writes no pid to index.lock; stale-vs-live
  is unknowable without a race; removing a live lock is the exact corruption the guard prevents).
- (runner behaviour, NOT a defect but a footgun) `apply_one`'s restore does `git checkout orig_head --
  ${changed}` where `changed` = ALL modified non-gates tracked files, not just the mutation. So running
  `--apply-all` with ANY uncommitted edit to a tracked non-gates file (e.g. an in-progress mutants.sh
  fix) SILENTLY REVERTS that edit to HEAD. Bit me twice this round. Discipline: COMMIT before running
  apply-all. Possible hardening: snapshot/refuse on a dirty non-gates tree, or scope restore to the
  files the mutant itself touched. Handed to reviewer as a footgun, not fixed (would touch load-bearing
  restore logic without a gate).
