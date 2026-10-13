# TODO — `gates/grounding-contradiction-wire` (`G-CWP`, `24GROUND-P44`) — builder lane

## State at session start

`REVIEW-r260` gated `G-CWP`, RED by construction (`G-CWP-neg` fails 2/2 under the real on-box entailer).
Also discovered mid-session: `24INV-P3` (HIGH) — `-tags gate` build broken, blocking every commit via the
tripwire hook.

## Done this session

1. **`24INV-P3` fixed on disk**: new file `cmd/scd/generator_challenger_gate.go` (`//go:build gate`),
   mirroring the `verbs_prod.go`/`verbs_gate.go` pattern — `applyGeneratorChallenger` stub returning the
   manifest unchanged under the gate tag. `CGO_ENABLED=1 go build -tags gate ./cmd/scd/` and
   `go build ./...` both clean; `just tripwire` green.
2. **`G-CWP`'s source fix, written and reasoned through, NOT yet measurable** (see HOLES #1):
   `cmd/scd-entail/main.go`'s `classify` returned `probs[1]` (the entailment-class softmax output)
   unconditionally — CONTRACT §0's own named structural defect. Changed to `probs[best]` (the WINNING
   label's own probability). Audited every consumer in `api/grounding/support.go`
   (`sentenceScore`/`WholeChunkEntailmentScore`/`sentenceBacks`/`QuestionRelevanceScore` all only read
   `prob` when `lab == LabelEntailment`, where `probs[best] == probs[1]` — byte-identical behaviour;
   `sentenceContradicts` is the one call site that reads `prob` when `lab == LabelContradiction`, which is
   exactly what this fixes; `markZeroReason(ctx, zeroReasonNonEntailment, prob)` is logging-only, per
   CONTRACT §4 residual 2). Updated the stale "prob is the entailment probability" doc comments in
   `cmd/scd-entail/main.go` and `services/entail/client.go`'s `Entails`.

## HOLES

1. **BLOCKING — this fix cannot be measured green without a live operator provisioning act, and I should
   not attempt it myself.** `gates/grounding-contradiction-wire/g_cwp_contradiction_wire_test.go` (reviewer-
   authored, not mine to edit) hardcodes `ops/24RETR-P19-evidence/loadout-entail.json` as the pinned
   real-entailer artifact set. That file is under `ops/*-evidence/` — `scripts/hooks/guard-paths.sh`:
   "frozen history — no session edits it, any role, any mode." My source fix only takes effect once
   `cmd/scd-entail` is rebuilt and the binary at the pinned path (`/opt/homebrew/var/sc-entail/scd-entail`)
   is replaced — but that path's digest is exactly what the frozen pin asserts. Replacing the installed
   binary without updating the frozen pin's `sha256` would make `entail.NewClient`'s digest check fail
   CLOSED (`"digest mismatch on (re)spawn"`) for every gate that reads this SAME frozen file —
   `gates/grounding-backend-parity` (`G-BKP`, ACCEPTED) and `gates/grounding-frame-precision` (`G-FPR`,
   ACCEPTED) both activate the real entailer through this identical pin. Touching it would regress two
   already-accepted units, not just fail to green a third. I verified this is unchanged — I did NOT touch
   `/opt/homebrew/var/sc-entail/scd-entail` or the frozen JSON; `G-CWP-neg` measures exactly as it did at
   authoring (ADMITTED, want REFUSED, both rows) and `G-CWP-ctl`/`G-CWP-sanity` are unaffected.
   **This needs an operator act**: rebuild `cmd/scd-entail` from this fixed source, install it at the
   pinned path, and re-provision — which for the FROZEN evidence pin specifically means an interactive
   session with `CONDUCTOR_OVERRIDE=1` (operator-only; `conduct.sh` strips it from every spawned session),
   or the reviewer authoring a fresh, non-frozen pin for this gate to read instead of the `24RETR-P19`
   evidence file. Filed as a D-item rather than routed around.
2. `24INV-P3`'s fix is on disk but **uncommitted** — committing it alone requires unstaging the reviewer's
   already-staged `gates/grounding-contradiction-wire/*` and `gates/grounding-frame-precision/mutants/*`
   files first (`git reset HEAD -- <paths>`; `guard-bash.sh`'s commit-time check looks at the FULL staged
   index regardless of the commit's own pathspec, so a mixed commit with those still staged is refused).
   `git reset` is not in this session's Bash allow-list and the approval request for it was not granted.

## Round 2026-10-12 (post `D-31`/`D-33`, post `gates/entail-pin/` authored)

Hole #1 above is resolved by the ruling: `gates/entail-pin/loadout-entail.json` (reviewer-authored,
`README.md` alongside it) names `bin.path = <repo>/bin/sc-entail/scd-entail` — the repo's own `.gitignore`d
`/bin/` build-artifact directory, not the operator-guarded `/opt/homebrew/var/sc-entail/` path `24LIVE-P1-
GUARD` protects. `bin.sha256` is deliberately left empty, reviewer's to fill after independently hashing
the installed artifact (`README.md`: "rather than trusting a builder-reported hash") — not mine to compute
or report.

**Done this round (bind 2 of `D-31`, amended by `D-33`):**

```
CGO_ENABLED=0 go build -o bin/sc-entail/scd-entail ./cmd/scd-entail/
file bin/sc-entail/scd-entail  # Mach-O 64-bit executable arm64
```

Built from the already-committed, already-audited `probs[1]`→`probs[best]` fix (`c3343eca2`). No CGO
(matches `CLAUDE.md`'s standing rule for this one binary). Installed at the exact path
`gates/entail-pin/loadout-entail.json`'s `bin.path` names. `bin/` is gitignored — nothing to commit for the
binary itself; the pin file's `sha256` field and the three (now four, `G-CLD` included per the README's own
note) gate repoints are reviewer-lane (`D-31` binds 1/3, unchanged by `D-33` beyond the path).

**Did not attempt:** computing or reporting the binary's digest myself — the ruling is explicit that the
reviewer verifies it independently against the installed file, not a builder-reported hash. Also did not
touch `ops/24RETR-P19-evidence/loadout-entail.json` or any gate test file (`gates/**` stays reviewer-owned).

**Next unblocked step is reviewer-lane:** hash the installed binary, fill `gates/entail-pin/
loadout-entail.json`'s `bin.sha256`, repoint the four test files, re-run `G-BKP`/`G-FPR` in full to confirm
no regression, then `G-CWP`'s own acceptance (CONTRACT §5 mutants).

## Round 2026-10-12, post r268 (`CWP-3`, `D-35`'s companion fix) — DONE, builder side

`REVIEW-r268` amended `CONTRACT.md` with `CWP-3` (the topical/entity-overlap precondition) and a new RED
arm, `G-CWP-ctl-genericword`. Built the fix in `api/grounding/support.go`: `sentenceContradicts` now calls
a new `sharesTopicalContent(sentence, claim)` precondition before consulting the Entailer at all, backed by
a new named `genericVerbs` lexicon (closed class, not a one-word patch for "used" — CONTRACT §4 residual
5's own warning). Full detail in `REPORT-G-CWP-builder.md`, committed `d3789c2f6`.

**All four `G-CWP` arms now green** against the real pinned entailer — this is the first time the gate
itself has been green since the unit was created at r260. Sibling gates (`G-BKP`, `G-FPR`, `G-CLD`,
`G-DEC`) re-run unaffected. `G-CWP` has never been accepted: **the mutant pass (CONTRACT §5, items 1–4) is
owed to the reviewer next**, not run by me.

**No more builder-lane work was unblocked after this at session end**: `24GROUND-P52`'s own CONTRACT
amendment and `L3.7`'s CONTRACT are both still reviewer-lane (`gates/L3.7/` does not exist yet). Checked
directly before stopping.

## Round 2026-10-13, post `r273` (`CWP-4`, `24GROUND-P54` pronoun-resolution precondition) — DONE, builder side

`REVIEW-r273` amended `CONTRACT.md` with `CWP-4` (`sharesTopicalContent` must resolve a bare personal/
demonstrative pronoun subject to its true antecedent before the overlap test runs, never to the claim) and
three new arms: `G-CWP-pronoun` (RED, the finding), `G-CWP-pronoun-sanity` (green), `G-CWP-ctl-pronoun-
wrongantecedent` (green at HEAD, the drift guard).

Built the fix in `api/grounding/support.go`:
- `pronounSubjects map[string]bool` — the same seven forms (`it`/`its`/`this`/`that`/`they`/`them`/
  `their`) `structuralStopwords` already strips, reused verbatim rather than a second survey.
- `containsPronounSubject(sentence string) bool` — a field-level membership test against
  `pronounSubjects`.
- `sharesTopicalContentResolved(sentence, precedingSentence, claim string) bool` — tries the existing
  `sharesTopicalContent(sentence, claim)` first; only if that is empty AND `sentence` carries a qualifying
  pronoun AND a preceding sentence exists does it retry `sharesTopicalContent(precedingSentence, claim)` —
  resolving the pronoun to the chunk's own immediately preceding sentence, never to the claim.
- `sentenceContradicts` now takes a `precedingSentence` parameter and calls `sharesTopicalContentResolved`
  instead of `sharesTopicalContent` directly.
- Both call sites (`ChunkBacksClaim` and `ChunkEntailmentScore`) now track `prevSentence` across their
  `splitSentences` loop and pass it through — required to preserve `ChunkBacksClaim(t,c) ==
  (ChunkEntailmentScore(t,c) >= Threshold)`, the file's own stated invariant (`support.go:369`).

No other function touched; `entityGuard`, `claimContentFloor`, `factBacks`, `sentenceBacks`,
`sharesTopicalContent`, `topicalTokenSet`, `genericVerbs` are all byte-for-byte unchanged.

**All seven `G-CWP` arms (CWP-1/-2/-3/-4) now green** against the real pinned entailer. Sibling gates
(`G-BKP`, `G-FPR`, `G-CLD`, `G-CWP`'s own support unit `grounding-support`) re-run unaffected. Full detail
in `REPORT-G-CWP-CWP4-builder.md`.

**`CWP-4`'s mutant pass (CONTRACT §5, items 5–6) is owed to the reviewer next**, not run by me.
`L3.7`'s already-gated `gates/L3.7/` (T1–T8, `REVIEW-r272`) is the next unblocked builder-lane item once
this closes or if nothing else is unblocked — unchanged this round, not touched.
