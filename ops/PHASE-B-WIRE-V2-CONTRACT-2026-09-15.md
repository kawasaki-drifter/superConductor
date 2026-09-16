# Wire-v2 contract — /v1/ask and /v1/report, post Phase B (B1/B2/B3-partial/B6)

Per `ops/CAMPAIGN-2026-09-10.md` B4: "wire version bump + contract doc in the same commit as the shape
change." This is that doc — the AUTHORITATIVE record of what actually shipped in this pass, extending
`docs/07-APP-API.md` §3-§4 (not amending that file directly: it is the operator's own committed spec,
"the reviewer and builder are forbidden from inventing the product API" per its own header, and everything
below is additive detail on an already-decided shape, not a new decision).

The version bump itself is `api/wire/wire.go`'s existing content-derived mechanism — `/v1/ask` and
`/v1/report` are now entries in the manifest's `routes` list (they were registered handlers with no
manifest entry before this commit; a pre-existing gap this pass found and closed for these two verbs only,
not for `/v1/compute` or `/v1/provision/*`, which remain out of scope). Adding them changes
`wire.Version()`'s input, which is the ENTIRE mechanism — there is no second, hand-maintained version
integer to bump. Measured, not asserted: `wire-v1-sha256:47744ed6...920d58` (HEAD `75cb185b4`, this
session's start) → `wire-v1-sha256:d57f8cdff0...1934fc` (this commit), computed by running `wire.Version()`
against both trees in a standalone scratch module (not against `gates/`).

## Event sequence, `/v1/ask`

`POST /v1/ask {question: string}` → `text/event-stream`:

1. Zero or more `stage` events — `{"stage": "retrieved" | "drafted" | "attributed"}`. Coarse process
   markers only; never draft/think content. (B6)
2. **Either** the answer is content-blocked: exactly one `screened` event —
   `{"blocked": true, "note": string, "categories": [string], "screening": string}` — and the stream ends.
   Nothing else is ever emitted in this case, not even the progress-lane events below (B1/24REDACT-P2's
   invariant, unchanged: a block covers every channel).
3. **Or** the answer is served — after the same screen+record gate the terminal event waits behind:
   - Zero or more `source` events, one per POST-ATTRIBUTION admitted chunk (a chunk actually cited by the
     served answer, not every chunk the funnel merely retrieved) —
     `{"chunk_id": string, "doc_id": string?, "section": string?, "section_grade": "advisory"?,
     "store": string?, "text": string}`. (B2 citation shape + B6)
   - One `adjudication` event per proposed claim —
     `{"class": string, "citations": [string]?, "text": string?}` — `text` present **only** when
     `class != "ungrounded"`. A refused claim's drafted words (including attacker-shaped text) never
     appear on this event. (B6, B1's anti-laundering rule at claim granularity)
   - Exactly one `guard` event — `{"screening": string, "flagged": bool, "categories": [string]?}` — the
     served-path verdict (the `screened` event above covers the blocked path). (B6)
   - Exactly one terminal `result` event —
     ```
     {
       "kind": string, "class": string,
       "producer": {"model": string, "tier": string, "prompt_version": string,
                    "artefact": string?, "attestation": string?},
       "claims": [
         {"text": string, "class": "measured",
          "citations": [{"chunk_id": string, "doc_id": string?, "section": string?,
                          "section_grade": string?, "store": string?}],
          "grounded_child_only": bool?}
       ],
       "refused_claims": int, "refusal": bool
     }
     ```
     `claims[]` is **measured-only** (B7, below) — every entry's `class` is `"measured"`, never
     `"ungrounded"`. (B2 citation objects, B3 partiality declaration + deliberate refusal notice, B7
     tightening)

**What is NOT on this wire, by design**: no `token` event (B1 — the provisional, pre-grounding channel is
deleted, not narrowed or filtered); no think text; no refused-claim text anywhere, full stop.

**CORRECTION (B7, `ops/PHASE-B-STEP-B7-2026-09-16.md`, HIGH, the rifle glass-drill FAIL)**: the paragraph
this replaces was WRONG the moment it was written, not merely outdated by a later change. It argued that a
downgraded claim keeping its drafted Text in the terminal `result` was "pre-existing, unchanged, documented
behavior, not new disclosure" and therefore not a Phase-B-B6 concern — treating "this bug predates my own
commit" as a reason it wasn't a wire-contract violation. It was still a violation: an operator asked a real
question on the deployed B5 binary, the verifier refused the claim (score 0, no surviving citation), and the
app rendered the refused sentence as the answer, sourced from exactly the field this paragraph excused.
**`claims[]`/`lines[]` now carry `measured`-class entries only** (`cmd/scd/verbs.go`'s `servedOnly`,
applied in `streamAnswer`/`streamReport` after `partiality()` counts the full set, before the `result`/
`report` event is built) — a refused claim contributes to `refused_claims`/`refusal` and nothing else, with
no carve-out for "this was already true before my change."

## Event sequence, `/v1/report`

Identical to `/v1/ask`, with two differences: the request body is `{request: string}`, and the terminal
event's array key is `lines` instead of `claims` (`agent.AssembleReport`'s own shape — an ungroundable
line's `text` is the literal `"UNKNOWN"`, never its drafted prose, and its `class` is `ungrounded` the same
as any other refused claim). Post-B7, `lines[]` is measured-only exactly like `claims[]` — an ungroundable
line no longer appears in the array at all (not even as the `"UNKNOWN"` placeholder); it counts toward
`refused_claims`/`refusal` and nothing else, via the SAME `servedOnly` filter both verbs share.

## What changed from the PRE-Phase-B wire (for a reader diffing against an older client)

| | before | after |
|---|---|---|
| pre-terminal events | `token` (raw draft text, one per proposed claim, no provenance) | `stage`, `source`, `adjudication`, `guard` (B6) — zero draft/think/refused text |
| `claims[].citations` / `lines[].citations` | `[string]` (bare chunk id) + a separate `citation_stores` map | `[{chunk_id, doc_id, section, section_grade, store}]` — one resolved object per citation (B2) |
| terminal event | `{kind, class, producer, claims}` | adds `refused_claims: int`, `refusal: bool` (B3, partial — see below) |

**Explicitly NOT part of this wire yet**: the claim-set consistency check (B3's third item, "taiwan shape
demotes to enumerated alternatives") is deferred — `ops/PHASE-B-STEP-B3-2026-09-15.md` states the
rationale. A contradictory claim group (same citation, differing only in a bare value) still ships today
as N separate claims, exactly as before Phase B. This doc does not claim otherwise.

## Answer-neutrality and latency — NOT MEASURED in this session

B4 also asks for "answer-neutrality asserted (emission-only diff scope + sample-w3-55 paired run within
known floors); latency reported honestly: time-to-first-verified-claim AND time-to-first-progress-event,
vs old time-to-first-token." **Neither has been run.** This is stated plainly rather than glossed:

- The diff scope IS emission-only by construction — every commit in this pass (B1/B2/B3/B6) touched only
  `cmd/scd/verbs.go`'s SSE-encoding layer (plus the wire-manifest entry and Swift decode structs) and
  never `services/agent`, `api/grounding`, or `services/knowledge`'s retrieval/grounding logic. That is a
  structural claim, checkable by `git diff` file list, and it IS checked (every work-record in this
  session names exactly which files it touched). It is not the same claim as "the served answers are
  measurably identical," which requires the actual paired run.
- A live model/eval environment DOES exist on this box (`ollama list`: `gpt-oss:20b`, `llama-guard3:1b`,
  etc.; `eval/cmd/goldrun` is the established harness; `eval/goldset/sample-w3-55.md` is the named 55-
  question stratified sample this item asks for) — this is not blocked on missing infrastructure, only on
  wall-clock this session did not spend. Prior comparable paired runs in this campaign (`ops/PHASE-A2-
  MCNEMAR-2026-09-11.md`, `ops/A2-FIX3B-STEP4-FULL-MEASUREMENT-2026-09-14.md`) took hours for the full
  773-question set; the 55-question sample is proportionally smaller but still a real background job (boot
  a real, non-gate `scd`, run `goldrun` twice — before/after — score, McNemar).

This campaign's own standing rule applies here without exception (`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`:
*"A1 landed-but-unmeasured = unshipped until the full paired run lands"*): **the emission-scope claim above
is a code-structure fact, verified; the neutrality and latency NUMBERS B4 names are not yet measured, and
this pass does not claim they are.** Running them is the immediate next step, not done here.

## Next

Stop for adjudication, per the directive: B1/B2/B3(partial)/B6 shipped and are individually pinned-test-
green; the wire-v2 contract is documented and version-bumped; the paired neutrality/latency run is queued,
not run. B5 (the glass drill on operator zero) remains operator-scheduled, as ever, and untouched here.
