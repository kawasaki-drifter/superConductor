# TODO — `24ENTAIL-P2` / `gates/grounding-veto-denial-wrapper` (`G-DNW`) — builder

Gated by `REVIEW-r146` (gate-first, RED at HEAD, `96cc6dbd3`+). Property (`CONTRACT.md` §1, `DNW-1`): a
denial-wrapped claim (`"FALSE: <claim>."`, `"<claim>, which is false."`, `"<claim> — ... false ..."`) must be
REFUSED regardless of what the Entailer's label says; a claim genuinely stated with no marker (or a marker
elsewhere in the sentence NOT attached to the claim) must still be ADMITTED. No mechanism named (§2) — pick
(a) recalibrate, or (b) a deterministic structural guard, same call position as `numericGuard`.

Chose **(b)**: pass 172/173's raw scores rule out (a) — no threshold in 0.3-0.8 separates wrapped from bare
(~0.001 apart) — and the model artifacts aren't a committed/reproducible gate input anyway (`REVIEW-r146`).

## Plan

1. `api/grounding/support.go`: add `denialGuard(sentence, claim string) bool`, same shape and call position
   as `numericGuard` inside `sentenceBacks` — deterministic, runs before the Entailer is trusted.
2. Mechanism: find the claim's own text (verbatim, case-insensitive, trailing `.!?` stripped) inside the
   sentence. If found, check ONLY the text immediately touching that span:
   - prefix: text before the claim, right-trimmed — refuses iff it ends in a denial-marker word directly
     followed by `:` (`"FALSE:"`).
   - postfix: text after the claim, left-trimmed — refuses iff it starts with a clause connector (`,` `—`
     `-` `;`) directly attached (no gap) AND the clause that follows contains a denial-marker word.
   - If the claim text isn't found verbatim, or a marker exists elsewhere in the sentence NOT touching the
     claim's span (e.g. `ctl-unrelated-marker`'s "false alarm" clause, separated by "before"), the guard does
     not fire — this is the load-bearing distinction between "attached to the claim" and "anywhere in the
     sentence" `CONTRACT.md` §2 rules out.
3. Marker vocabulary: small, explicit list built around what `DNW-1` names ("denial/falsity marker") —
   `false`, `untrue`, `incorrect`, `erroneous`, `denied`, `retracted`, `debunked`, `disputed`. Whole-word
   match only (not substring — "falsely" must not match "false").

## Done

- [x] Implement `denialGuard` + helpers in `api/grounding/support.go`, wired into `sentenceBacks`.
- [x] `go test -tags gate -count=1 -v ./gates/grounding-veto-denial-wrapper/...` green, all 6 cases (3x
      consecutive, identical).
- [x] Re-run every other `gates/grounding-*` package scoped — three pre-existing standing-RED gates
      (`grounding-frame-position`, `grounding-frame-punctuation`, `grounding-support-per-clause`) confirmed
      RED identically at baseline (stashed my change, re-ran) — unaffected by this fix, not a new regression.
      Everything else green.
- [x] `go test -count=1 ./api/grounding/...` — one pre-existing failure
      (`TestFrameStrippedProjectionsAreRefusedAcrossAllFiveClasses`), confirmed RED identically at baseline
      (same stash check) — unrelated to this change.
- [x] `go build ./...`, `go build -tags gate ./...`, `go vet -tags gate ./...`, `gofmt -l` — all clean.
- [x] `REPORT-24ENTAIL-P2.md`.

## HOLES

- Mutants for `G-DNW` are OWED by the accepting reviewer (`CONTRACT.md` §4 — both directions: delete/disable
  the guard, and widen it to marker-anywhere-in-sentence), not written here.
- Marker vocabulary is a judgment call beyond the literal fixture strings (only "false" is fixture-tested);
  recorded so the reviewer can widen/narrow it with an argument rather than re-deriving from scratch.
- The (a) recalibration path was not attempted empirically here (no committed model artifact to run against,
  per `REVIEW-r146`) — if a future dataset makes it reproducible, it remains an option `CONTRACT.md` §2 keeps
  open.
