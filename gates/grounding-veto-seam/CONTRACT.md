# G-SEAM — the Entailer seam is load-bearing (U1)

Property: the grounding veto's per-fact decision flows THROUGH the injected `grounding.Entailer`, and the
lexical default (`NewLexicalVeto`) reproduces the pre-seam behaviour. Full design: `docs/design/meaning-aware-veto.md`.

§1 Observed: `Veto.ChunkBacksClaim` routed through `Veto.sentenceBacks` → `Entailer.Entails`. A Neutral
Entailer must make the veto REFUSE; the lexical Entailer must reproduce `sentenceBacksClaim` exactly.

§2 Coverage: `g-seam-bypass-the-entailer` routes `sentenceBacks` around the Entailer (calls the lexical
logic directly) → G-SEAM reds. Owed at U1 acceptance, certified.

§3 Deferred to later units: call-site injection (the free `ChunkBacksClaim` shim keeps `attribute.go` /
`backing.go` unchanged in U1; `backing.backs` has no `ctx` to thread yet), the numeric guard (U2), the
real per-sentence entailment + threshold + contradiction guard (U3), the specialist (U4), and retiring
the lexical path (U5).
