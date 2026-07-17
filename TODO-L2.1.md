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

## HOLES
- (env) A stale empty `.git/index.lock` (no live git proc) made `gates/D0` G0.3c red — `mutants.sh`
  refuses to run under a lock. Removed it; D0 green again. Not a code defect; an environment artifact.
  Flagging in case the runner should distinguish a *stale* lock (empty, no owning pid) from a live one.
