# TODO-L3.3 — ANSWER (AssembleAnswer)

Gated by REVIEW-L3.3.md (2026-07-20). Contract: gates/L3/CONTRACT.md §L3.3. Gate: gates/L3/l33/.

## Gap analysis
`services/agent/` holds loop.go + registry.go only — no answer.go. Gate is red-by-signature
(`undefined: agent.AssembleAnswer`). The four properties are deterministic over the assembler
(no live model). Everything it assembles against has landed and is frozen-green:
- api/envelope: Envelope, New, Producer{Model,Tier,PromptVersion}, Answer/Ungrounded/Measured Kind/Class.
- api/grounding: Claim{Text,Citations,Class}, KnownSet, Validate, Derive (lattice meet).
- api/prompts: VersionOf(text) — content-derived, never empty.

## Plan (build order)
1. [x] Read contract, gate, landed types.
2. [ ] Write services/agent/answer.go: Answer struct + AssembleAnswer.
   - Per claim, in input order (1:1):
     - drop dangling citations (id not present-and-true in known) → property 1.
     - if class==Measured && no valid citations remain → downgrade class to Ungrounded,
       keep text, no invented citation → property 2. (Never drop the claim.)
     - else keep class, keep valid citations.
   - Envelope class = grounding.Derive(emitted classes...) — lattice meet, never launders up;
     all-ungrounded ⇒ Ungrounded (property 3). Mixed class deliberately not frozen (contract).
   - Envelope built via envelope.New (the only door): Kind=Answer, Producer.PromptVersion=
     prompts.VersionOf(promptText) → property 4. Error only on un-constructable envelope
     (empty id / zero time), NEVER on an ungrounded answer.
   - Body = JSON of emitted claims (real content, not a stub).
3. [ ] go build ./... (green — product excludes gate files).
4. [ ] go test -tags gate ./gates/L3/l33/  (green).
5. [ ] go test -tags gate ./gates/L3/l31/ ./gates/L3/l32/ (unchanged green).
6. [ ] Commit. Write REPORT-L3.3.md.

## HOLES
- Envelope.Class of a MIXED answer (some measured-cited, some ungrounded) is deliberately not
  frozen by the contract. I chose grounding.Derive (lattice meet ⇒ least-authoritative). This is
  the honest, non-laundering choice and reuses the landed S.3 algebra. Recording it here so the
  reviewer can rule on the rule; the gate only pins the all-ungrounded case, which Derive satisfies.
- The answer wire format (Body content) is not frozen (contract: "the PARSE ... stays the
  builder's to shape"). I marshal emitted claims to JSON. No consumer reads Body yet.
