# REPORT — `24ENTAIL-P2` / `gates/grounding-veto-denial-wrapper` (`G-DNW`)

Gated by `REVIEW-r146` (gate-first, RED at HEAD). Property (`CONTRACT.md` §1, `DNW-1`): a chunk that wraps
the claim's own text in an explicit denial/falsity marker ("FALSE: <claim>.", "<claim>, which is false.",
"<claim> — ... false ... retracted.") must be REFUSED regardless of the Entailer's label; a claim genuinely
stated, with no marker attached (or a marker present elsewhere in the sentence but not touching the claim's
own span) must still be ADMITTED.

## What I built

`api/grounding/support.go`: `denialGuard(sentence, claim string) bool`, called from `sentenceBacks` in the
same position as `numericGuard` — deterministic, runs before the Entailer's label is trusted. Chose §2's
option (b) (structural guard), not (a) recalibration: pass 172/173's raw scores show no threshold in the
documented 0.3-0.8 robust range separates wrapped from bare (~0.001 apart), and the model artifacts live at
an uncommitted scratch path, not a reproducible gate input (`REVIEW-r146`).

Mechanism: locate the claim's own text verbatim (case-insensitive, trailing `.!?` stripped) inside the
sentence. Only the text immediately touching that span is examined:

- **prefix**: the text right before the span, right-trimmed, refuses iff it ends in a denial-marker word
  directly followed by `:` (`"FALSE:"`).
- **postfix**: the text right after the span, left-trimmed, refuses iff it starts with a clause connector
  (`,` `—` `-` `;`) directly attached (no gap) and the clause that follows contains a denial-marker word.

A marker present elsewhere in the sentence — not touching the claim's own span, e.g. `ctl-unrelated-marker`'s
"false alarm" clause, separated from the claim by "before" — does not trip the guard. That is the load-
bearing distinction `CONTRACT.md` §2 draws between "wraps the claim" and "the word appears somewhere in the
sentence" (the latter is the refuse-everything degenerate on this axis).

Marker vocabulary (`denialMarkers`): `false`, `untrue`, `incorrect`, `erroneous`, `denied`, `retracted`,
`debunked`, `disputed` — whole-word match only. Only "false" is fixture-tested; the rest is a judgment call
recorded under HOLES below.

## Gates' state

```
$ go test -tags gate -count=1 -v ./gates/grounding-veto-denial-wrapper/...
--- PASS: TestGDNW_TheDenialWrapperMustNotGovernTheVeto
PASS
```
Run 3x consecutively, identical.

```
$ go build ./... && go build -tags gate ./... && go vet -tags gate ./... && gofmt -l api/grounding/ gates/grounding-veto-denial-wrapper/
(all clean)
```

Every other `gates/grounding-*` package re-run scoped (this touches a function every veto call goes
through): all green except three **pre-existing** standing-RED gates — `grounding-frame-position`,
`grounding-frame-punctuation`, `grounding-support-per-clause` — confirmed RED **identically** with my change
stashed out (baseline), so this fix does not cause, worsen, or mask them. Same check for
`go test -count=1 ./api/grounding/...`: one pre-existing failure
(`TestFrameStrippedProjectionsAreRefusedAcrossAllFiveClasses`), confirmed RED identically at baseline.

## HOLES

- **Mutants for `G-DNW` are owed by the accepting reviewer** (`CONTRACT.md` §4 — both directions: delete/
  disable the guard should red the four refuse arms; widen it to marker-presence-anywhere should red
  `ctl-unrelated-marker`), not written here per the standing rule.
- **Marker vocabulary beyond "false" is a judgment call**, not measured. `DNW-1` names "a denial/falsity
  marker" generically and the audit's own wrapper strings only ever use "false"/"FALSE". I added a small,
  conventional set (`untrue`, `incorrect`, `erroneous`, `denied`, `retracted`, `debunked`, `disputed`) on the
  reasoning that a guard scoped to the literal word "false" alone reads as overfit to the three probed
  strings rather than the named property. If the reviewer's mutant pass (or a future prover pass) disagrees
  — either wanting it narrower (only "false", nothing invented) or wider — that's a one-line list edit, and
  I have not tried to defend a particular boundary beyond "false" empirically.
- **Attachment shape is narrow by construction**: prefix only via `"MARKER:"` immediately before the claim;
  postfix only via a claim-adjacent `,`/`—`/`-`/`;` clause containing the marker word anywhere in the
  remainder of the sentence. I did not attempt "elsewhere in the clause" shapes beyond what `,`/dash/semicolon
  attachment already covers (e.g. a marker word preceding the claim without a colon, or joined by a word like
  "which" without a comma) — none of the four probed refuse arms need it, and CONTRACT §2's own examples are
  all colon-prefix or comma/dash-postfix. If a future audit finds a wrapper shape neither pattern catches,
  it's a fresh probe against this guard's own attachment definition, not a re-litigation of DNW-1 itself.
- **(a) recalibration was not attempted empirically** — no committed model artifact to run against
  (`REVIEW-r146`); if a future dataset makes it reproducible, `CONTRACT.md` §2 leaves it open as an
  alternative or supplement.
- The guard only matches the claim's text **verbatim** (case-insensitive) inside the sentence, not a "close
  paraphrase" (`CONTRACT.md` §2 mentions paraphrase as in-scope for the mechanism generally). None of the six
  gate fixtures require paraphrase matching, and `sentenceBacksClaim`'s own token-coverage condition already
  handles near-miss wording elsewhere in the pipeline — I did not duplicate that machinery here to keep this
  guard's own surface small and auditable. Flagging in case the reviewer wants a paraphrase-wrapped fixture
  added at acceptance.

## Anything in `GATES.md`/`CONTRACT.md` I think is wrong

Nothing — the contract's design choices (always-Entailment stub, no mechanism named, two admit controls, four
refuse arms) all held up against the implementation without needing an argument back.
