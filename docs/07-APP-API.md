# 07 — The app-facing product API (the H2 spec)

> **STATUS: decisions resolved — ready for the operator to commit.** This file closes hole **H2**
> (`REPORT-L5.md`, `gates/L5/CONTRACT.md`): *"the agent's app-facing product HTTP API is unspecified in
> `docs/`."* The method makes the spec a **human decision** — the reviewer and builder are forbidden from
> inventing the product API (`docs/README.md`, `docs/03-METHOD.md` §0/§3). The four open questions have
> been decided by the operator (recorded in §7); this document reflects those decisions. It is written for
> Dave to commit as the spec. Until it is committed, the builder keeps treating L5.2–L5.5 and the A03 seams
> as H2-blocked.

---

## 0. The one thing this settles, and the principle it settles it with

The appliance already serves exactly one app-facing endpoint — D0's `GET /v1/status`
(`cmd/scd/main.go`). Every other product surface (Ask, Report, Compute, Library, System, Provision) has
built, gated, **mutant-accepted** deterministic cores sitting in `services/` with **no HTTP consumer** —
which is why `TestA03_NoTestOnlyExports` is RED at 25 and `just gates` exits non-zero. That red is
honest, not a defect: it is the ledger of seams built ahead of the API they ride. This document specifies
that API so the seams can be wired and A03 can go green **by wiring, never by deletion or a stub**
(`docs/04` #11/#12).

**The principle is the S.6 pattern applied to the wire** (`docs/02` S.6; `gates/L5/CONTRACT.md` H2's own
recommendation): **one versioned, content-derived wire-contract manifest is the single source of truth,
consumed by both the Go server and the Swift client, and gated against the real binary.** There is no
second list. v1's Ask client shipped a surface that 403'd because the client's idea of the contract
drifted from the server's; the fix is to make drift **impossible to represent** — both sides derive from
the same artifact, and a conformance gate boots the real binary and checks it.

---

## 1. The wire manifest — the single source of truth

A versioned artifact at **`api/wire/`** (the home for "contracts everything shares", `docs/05` §2),
built the same way as `api/prompts/`: **content-derived version, never a hand-bumped integer**
(`api/prompts/prompts.go:VersionOf`, `docs/04` #15). It enumerates every app-facing route, its method,
its request shape, and its response envelope shape.

- The **server** serves the manifest at `GET /v1/wire` and stamps its version into a response header
  (`X-Wire-Version`) on every app-facing response.
- The **Swift client** carries the manifest as a bundled resource and refuses to talk to a server whose
  `X-Wire-Version` it does not match — a **legible** refusal ("appliance updated, update the app"), never
  a silent drift onto a retired shape.
- The **version is derived from the manifest's own bytes**, so a route or shape change that isn't
  reflected in a re-derived version is a build-breaking inconsistency, not a runtime surprise.

This is the artifact the L5 conformance gate (§5) reads; it is what makes "the two sides cannot drift"
mechanically true rather than a promise.

---

## 2. Transport, discovery, and auth

Grounded in `docs/05` §4 (only the agent binds a TCP port; loopback only) and `gates/L5/CONTRACT.md`.

- **Discovery, never a hardcoded port.** The client reads the base URL from `.run/address` (one line,
  written by `just run`). No compiled-in port on either side.
- **Loopback only.** Bound to `127.0.0.1`/`::1`, **never `0.0.0.0`** — a reachability precondition and a
  security invariant (gated today by G-L5b).
- **JSON over HTTP/1.1.** `Content-Type: application/json` for unary responses; the verbs stream (see
  §3, `text/event-stream`).
- **App reads are answered, never rejected for drift.** A read the chrome depends on, presenting the
  **current declared handshake**, returns `200`, **never `401`/`403`** — the exact v1 drift class (gated
  by G-L5a). A `401` is reserved for the one honest case below (a missing/stale token), returned
  legibly with a re-read remedy, never as a silent protocol the client cannot perform.

**Auth (H3) — DECIDED: a per-run capability token, now.** The app-facing surface is authenticated, not
open loopback. The mechanism reuses the topology that already secures the box rather than adding a PKI:

- `just run` **mints a fresh random token each run** and writes it to **`.run/token` (mode `0600`,
  owner-only)** — the same owner-readable-only channel as `.run/address`. Only a process running as the
  same user on the same box can read it; the token dies when the run ends and is re-minted next run.
- The app reads `.run/token` and presents it as **`Authorization: Bearer <token>`** on every
  app-facing request. The server rejects a request with a missing/wrong token as **`401`** (legible:
  *"re-read `.run/token`"*), which the correctly-configured local app never triggers.
- **`/v1/status` is the one unauthenticated carve-out.** It is D0's **liveness** surface behind the
  L5.1 health dot and the recovery shell, which must answer even in degraded states *before* the app has
  read a token — requiring a token for basic liveness would make the health dot fragile in exactly the
  states it exists for. So `/v1/status` answers `200` tokenless (its shape floor `G-L5a` is unchanged);
  **every other** app read and verb requires the token. Recorded as the amendment
  `gates/L5/CONTRACT.md` H3 anticipated; gated by `gates/wire` G-WIRE-a.
- **The scheme is declared in the wire manifest (§1)**, so the client cannot drift onto a retired
  handshake — the v1 defect's own fix (single source of truth), now covering auth as well as shape. Any
  future change to the scheme is a recorded contract change and a **re-derived wire version**.
- Loopback binding still holds underneath (defense in depth). This is **app transport** auth and is
  distinct from `core/auth` (S.4), which remains **operator** auth for zeroize/op-access; the mutating
  provision routes (§3) require the token but zeroize continues to sit behind S.4, not this scheme.

---

## 3. The endpoints

Every route below binds to an **already-frozen Go signature** — the point of this spec is to name the
consumer, not to invent new shapes. Signatures are quoted so the builder wires, and the reviewer gates,
against the real symbol.

### Reads (GET) — L5.1 / L5.3 / L5.4

| Route | Surface | Backs onto | Response |
|---|---|---|---|
| `GET /v1/status` | L5.1 health dot, L5.4 System | **exists** — `capability.Registry.Status()` | JSON object: capability-name → known state string (`never-fired`\|`exercised`). Unchanged; the floor gate G-L5a already guards it. |
| `GET /v1/roster` | L5.4 model roster + origin policy, **read-only**; L5.7 System's loadout table (P8) | `router.Manifest` (the signed loadout) | array of `{name, capability, tier, origin, resident, digest, lineage}` from the manifest entries. **`digest`/`lineage` (L5.7 P8, `24CONF-P15`-adjacent)** surface values ALREADY PRESENT on the signed loadout file (`services/inference/loadout.go`) — not a new computation, an exposure of an already-attested value. **No field override** — read-only by contract (`docs/02` §D-L5). |
| `GET /v1/library` | L5.3 Library; L5.7 Library table (P7); L5.7 R3-4 document reader; L3.8 X4 (a footnote opens its source) | `services/knowledge` corpus/store (`store.Open`) + the appliance's own pre-built self-knowledge store, both read | array of chunk rows `{id, doc_id, provenance, text, store, parent_text, loc_start}`. **`provenance` is sourceable now** (chunk-level, `corpus_chunk`); `source`, `last_refreshed`, **`category`, `ingested`, and `attestation`** (`docs/02` §D-L5; L5.7 P7, `gates/L5.7` H-L57-1) ALL require the SAME document-level read-model that **provisioning stamps at ingest (Phase 4)** — the store has none of the five today; they complete with provisioning, together, not field-by-field. **`loc_start` (int, R3-4)** surfaces `Chunk.Locator.Start` — a value ALREADY COMPUTED on every `Retrieve` call from ingest-time `corpus_chunk.loc_start`; ascending `(loc_start, id)` within one `doc_id` is that document's true store order. **Two scoped reads (decided 2026-10-11, §8 rev 2) — both additive query parameters; the bare route is unchanged:** **`?doc_id=<doc_id>`** returns ONLY that document's rows, ascending by `(loc_start, id)`, at most `knowledge.MaxLimit` rows per call; `&after=<loc_start>,<id>` (the last row received, exclusive on the ordered pair) fetches the next page; a page shorter than `MaxLimit` is the last; an unknown `doc_id` returns `[]`. **`?view=documents`** returns one row per onboard document, `{doc_id, store, chunks}` (`chunks` = that document's true chunk count), ascending by `(store, doc_id)`, paged the same way with `&after=<store>,<doc_id>`. **The document reader, any footnote/citation "open the source" path, and the Library table's document list and totals MUST use the scoped reads.** The BARE route is bounded at `MaxLimit` rows per store in chunk-id order: on a corpus larger than that it is a SAMPLE, not the corpus (`24LIB-P1` — measured 2026-10-11: 1,000 of ~43.8k mission chunks, ids `000058…`–`05c836…`), and reassembling a document or counting a library from it is a correctness failure, not a cosmetic one. Read-only. Each row also carries **`store`**: `"mission"` (the operator's provisioned corpus) or `"appliance"` (the appliance's own shipped documentation, `docs/00` §6) — the two are never merged unlabeled. |
| `GET /v1/posture` | L5.7 rail + status strip (P2); Provision's post-dark readback (P9) | the seal's custody state (`cmd/scd/provision.go`, `services/seal`), the persisted go-dark state, the open mission id | JSON object `{custody, network, mission_id, model_server}` — four strings. `network` is `"dark"` \| `"online"` \| `"unknown"`; `custody`'s closed vocabulary is fixed by the reviewer's CONTRACT against what the server can actually attest; a value the appliance cannot establish is the literal `"unknown"` — never omitted, never guessed. **Requires the §2 token.** Deliberately a NEW route, not new keys on `/v1/status` (decided 2026-10-11, §8 rev 2): `/v1/status` is the tokenless liveness carve-out (§2), and custody posture and a mission id do not belong on an unauthenticated route; a separate route also leaves `/v1/status`'s frozen shape floor (`G-L5a`) and `gates/wire` untouched and needs no reserved-key convention. Read-only; re-presents, decides nothing (D-15). **Model server (24SERVE-P1, additive):** `model_server` is `"ok"` \| `"unresponsive"` — the result of a budgeted direct probe of the appliance's configured model server (`GET {root}/api/ps` AND `POST {root}/api/generate`, both within `SC_MODEL_SERVER_PROBE_BUDGET`, default 5s; `root` is `applianceEndpoint()` with its trailing `/v1` stripped — the one endpoint resolution `24SPILL-P14` established, never a second knob). Reflects the MOST RECENT probe, not a boot-time-only value. This is the verdict half of `24SERVE-P1`; the remediation half (a Recovery lifeboat lever restarting the appliance's OWN model-server agent) is separate, SwiftUI, Track B work and depends on `24SERVE-P2`. |
| `GET /v1/inventory` | L5.4 System: the models in use and their provenance; component versions | the loadout the verbs route by (`inference.LoadManifest` + the challenger seam as `wireVerbs` applies it), the boot record of the entail/rerank activations, the ONE artefact binding's read-only questions to the engine (`services/inference/engine_identity.go`), and versions compiled into `scd` or readable as names in the pinned Docling tree | JSON object `{loadout, models, tools}`. `loadout` is `"loaded"` \| `"none"` \| `"unreadable"`. `models` is an array of `{role, name, runtime, tier, origin, license, digest, digest_source, pinned_by, state}`; `tools` is an array of `{name, version, kind, source}` with `kind` one of `"runtime"` \| `"go-module"` \| `"python-package"`. **A value nothing on the appliance records is the empty string — never a guess, never general knowledge of what a file probably is.** `digest_source` is `"loadout"` \| `"environment"` \| `"boot"` \| `"engine"` \| `""`; `pinned_by` is `"loadout"` \| `"environment"` \| `"none"` \| `"built in"`; `state` is the closed set `verified` \| `mismatch` \| `not confirmed` \| `held by engine` \| `active` \| `inactive` \| `checked at ingest`. Host-chosen text reaches this response only as a version-shaped token or a 64-hex digest. GET only; token required. Read-only: nothing on this route changes the appliance. |
| `GET /v1/transparency` | L5.4 transparency log | the record/`envelope` log | ordered array of envelopes (§4 shape). Read-only. |
| `GET /v1/wire` | client conformance | `api/wire` manifest | the wire manifest (§1). |

### Verbs (POST) — L5.2 Ask, Report, Compute

**`POST /v1/ask`** — the ANSWER verb (L5.2).
- Request: `{ "question": string, "voice"?: bool }`.
- `documents` — optional, `[]string` of library `doc_id`s (as `GET /v1/library` serves them). When present, the
  retrieval funnel's candidate set is restricted to passages of those documents BEFORE fusion (`24REPORT-P1`). An
  unknown id is a 4xx naming it; the scope is never silently widened. Absent or empty = the whole corpus.
- Pipeline the handler wires (all frozen): retrieve → **`funnel.FuseRRF(lists…)` then `funnel.Trim`** to
  the keep-3–5 candidate set → **`router.Serve(ctx, "reason", class)`** to get the verified model
  session → model produces proposed claims → **`agent.AssembleAnswer(id, t, model, tier, promptText,
  claims, known)`** grounds and returns the `Answer`.
- Response: **DECIDED — streamed** as `text/event-stream` (SSE). The stream is a sequence of provisional
  `token` events (raw generation, for the live-typing UX) terminated by exactly one authoritative
  `result` event carrying the full **`Answer` envelope** (§4): `kind: "answer"`, a `class`, a `producer`
  carrying `model`, `tier`, and the **derived `prompt_version`**, and `claims[]` each `{text,
  citations[], class, citation_stores}` — **`citation_stores`** (self-knowledge corpus arc, `docs/00`
  §6) maps each cited id to `"mission"` or `"appliance"`, so the app can render "the appliance says
  this about itself" apart from "your corpus says this" without a second `/v1/library` lookup; a
  citation absent from the map is one no retrieval seam has tagged. An answer with nothing to cite
  terminates **`class: "ungrounded"`**, **never a
  4xx, never a fabricated citation** (`docs/00` §2–§3). A mid-stream failure is a terminal `error` event.
  **The anti-laundering rule for streaming (§4) is load-bearing: `token` events carry no provenance and
  are provisional; only the terminal `result` envelope is the answer of record.**

**`POST /v1/report`** — the REPORT verb.
- Request: `{ "request": string }` (the report to draft).
- `documents` — optional, as on `/v1/ask` (`24REPORT-P1`).
- `template` — optional, `{ "name": string, "text": string }`: an attached document's extracted text, supplied by
  the app (the daemon opens no files). `docs/00` §6 2026-10-15: a template SHAPES and never SOURCES — it yields an
  ordered outline (headings + what belongs under each) and nothing else from it reaches a section's generation;
  its text is never a retrieval candidate, never citable, never in the known set; instruction-shaped content in
  it has no effect (`24REPORT-P2`).
- Pipeline: same retrieval + serve, then **`agent.AssembleReport(id, t, model, tier, promptText, lines,
  known)`**.
- Response: **streamed** (same SSE pattern and terminal-envelope rule as `/v1/ask`). The terminal
  `result` event carries the **`Report` envelope**: `kind: "report"`, `lines[]` where each line is
  **either cited or the literal `UNKNOWN`** — never its drafted text uncited, never dropped (`docs/00`
  §2, the confabulated-report failure).
- `sections[]` — when a template or default outline was used (`24REPORT-P3`): `{ "heading": string, "lines": [...] }`
  with the same per-line rule as `lines[]` (cited or the literal `UNKNOWN`); a section whose retrieval admitted
  nothing carries exactly one `UNKNOWN` line. Each citation additionally carries `doc_id`.
- `template` — `{ "name": string, "sha256": string }` when one was applied; absent otherwise. The text is never
  re-served.

**`POST /v1/compute`** — the COMPUTE verb (the escape hatch). **DECIDED — full substance in scope.**
- Request: `{ "question": string }`.
- Pipeline: the model generates code → the code runs in the **sandbox** (Python-in-sandbox, the one
  place Python is the point, `docs/05` §2) → the sandbox returns a result → the handler returns **the
  answer, not the code** (`docs/00` §2).
- Response: streamed (same terminal-envelope rule); the terminal `result` is a **computation envelope**
  (`kind: "computation"`, `class: "computed"`). A computed result is `computed` and **can never be
  silently cited as measured** (`docs/00` §3). The sandbox executor is a **new build unit with its own
  reviewer-authored gate** (execution isolation, no-network, result-not-code, resource bounds) — in
  scope, tracked alongside the wiring work, not deferred.

### Code (L3.9 / L5.8) — the workspace agent. **Added on the `surface/code` branch 2026-10-11 (rev 6 of this file once merged at D-C16).**

Spec and gate properties: `docs/design/L3.9-L5.8-code-surface.md` (C1–C13, S1–S8). Every route requires the
per-run token. Nothing below is built or gated yet: the reviewer gates each shape first, against the real
binary, and the builder wires to green.

| Route | Does | Response |
|---|---|---|
| `GET /v1/code` | what the Code surface may draw (S1) | `{serving, model, workspace, session}` — `serving` is false when no verified `code` model is served; `workspace` is `null` or `{root, files, checks[]}`, where `checks` is the closed `check_id` set this workspace supports; `session` is `null` or the open session id. |
| `POST /v1/code/workspace` | register the operator's folder (C1) and mirror it (C2). Request `{path, supersedes?}` — while a session is open, `supersedes` must name it or the request is refused `422` and the open session is untouched; with no session open it must be absent or empty (D-3, `24CODE-P35`) | `200 {root, files, checks[]}`. A refused path (inside appliance state, not a directory, over the mirror cap) is a legible `422` with the reason in plain words. The `422` body is `{error, refusal}`: `error` is the plain words, `refusal` is exactly one of `appliance-path`, `not-a-directory`, `over-cap` — the closed code by which a gate and the surface tell the three refusals apart without reading prose (`24CODE-P10`). Registering a new folder closes any open session, but not while an operator-started check is in flight (`409 {error, refusal:"check-running"}`, `24CODE-P27`); a task's own `run_check` does not refuse, but the switch WAITS for it to exit before the old session's mirror is touched (`24CODE-P28`). While an operator zeroize is in progress (`24CODE-P41`, `D-18`), this call is refused immediately — never waits on any zeroize half — `503 {error, refusal:"zeroize-in-progress"}`; the flag that governs this clears once the zeroize's own shred has fully returned, success or failure. |
| `POST /v1/code/task` | one turn of the agent (C4, C5, C10, C11, C13). Request `{task, session?}` | `text/event-stream`: `stage` events (`planning`·`reading`·`editing`·`checking`·`result`) and `tool` events (`{tool, path, outcome}`), then exactly one terminal `result` carrying the **Code envelope**, or one terminal `error`. **No `token` events.** A model that fails verification is a non-200 before the stream opens. |
| `POST /v1/code/check` | an operator-started check (C7). Request `{session, check_id, target?}` | a computed envelope: `{id, time, kind: "computation", class: "computed", producer, check_id, outcome, body}`; `outcome` ∈ `passed`·`failed`·`limit`. |
| `GET /v1/code/file` | the file pane. Query `session`, `path`, `side` = `workspace`\|`mirror`, optional `from` / `count` lines | `{path, side, digest, from, lines[]}`; root-confined (C1); paged, never the whole of a large file. |
| `POST /v1/code/apply` | the operator's act (C6). Request `{session, change_set, files[]}` | `{apply_id, applied[], refused[]}`, each refusal `{path, reason}` with `reason` ∈ `stale`·`outside-root`·`not-in-change-set`. Recorded before it answers (C9). |
| `POST /v1/code/revert` | undo an apply while the session is open (C6). Request `{apply_id}` | the same shape as apply. |
| `POST /v1/code/close` | end the session and remove its mirror (C13). Request `{session}` — it must name the currently open session, or the request is refused `422` with the reason in plain words and nothing is torn down (D-3, `24CODE-P35`); a close that waited behind another closer re-checks this when it is granted the lock | `204`. Refused `409 {error, refusal:"check-running"}` while an operator-started check is in flight (`24CODE-P27`) — the same reason a workspace switch is. A task's own `run_check` does not refuse, but close WAITS for it to exit before the mirror is removed (`24CODE-P28`). |

**The Code envelope** (the terminal `result` of `/v1/code/task`):

```
{ "id", "time", "kind": "code", "class": "inferred",
  "producer": { "model", "tier", "prompt_version" },
  "session", "body",
  "refs":       [ { "path", "line_start", "line_end", "digest" } ],
  "change_set": null | { "id", "files": [ { "path", "op", "base_digest", "new_digest", "diff" } ] },
  "checks":     [ { "check_id", "outcome", "class": "computed", "body" } ],
  "finished": true | false, "reason" }
```

- `kind` gains `code`; the closed `class` set (§4) is unchanged, and a Code envelope is **never
  `measured`**. It carries no `claims`, no `citations` and no `citation_stores`: `refs` are locators into
  the workspace and never resolve through `/v1/library`.
- `op` ∈ `create`·`modify`·`delete`. `change_set.id` is derived from the files' digests and diffs, so the
  id the operator approves names exactly the bytes that are written.
- **One writer at a time (`24CODE-P22`).** A session runs at most one task. While a task is in flight,
  `POST /v1/code/task`, `POST /v1/code/apply` and `POST /v1/code/revert` on that session answer `409`
  with `{error, refusal: "task-running"}` and change nothing; the operator applies when the task has
  ended. A task cannot start while an apply or revert is in flight. So nothing can edit the mirror
  between the moment an apply checks the change-set id and the moment it writes.
  **An operator-started check is a writer too (`24CODE-P24`):** a jailed check may write inside the
  mirror. While one is in flight, task, apply, revert and a second check answer `409` with
  `refusal: "check-running"`; while a task is in flight `POST /v1/code/check` answers `409`
  `task-running`. A session does one of task · check · apply · revert at a time. (A check the agent
  runs through its own tool call is part of its task.) **A workspace switch or close is a writer too
  (`24CODE-P27`):** a check's real subprocess writes directly to the mirror with ordinary OS syscalls,
  never through the handle `Mirror.Close`'s own snapshot-then-delete pass can see — so while a check is
  in flight, `POST /v1/code/workspace` and `POST /v1/code/close` also answer `409 {error,
  refusal:"check-running"}` and change nothing, rather than ending the session out from under the still-
  writing process. This does NOT extend to a task: a workspace switch or close never refuses a task,
  because a task's writes are always Mirror-mediated and the superseded result is discarded safely once
  the handle closes (`24CODE-P11`). **Ending a session WAITS for the jail (`24CODE-P28`):** a task's own
  `run_check` tool call is a jailed subprocess too, so a workspace switch, a close, or zeroize does not
  end the session the instant it is called while that subprocess is still running — it marks the session
  ENDING, waits for the jailed run already in flight to exit (bounded by the jail's own wall limit, so
  this cannot hang), and only then touches the mirror; the task's own result is still discarded, same as
  before. No NEW jailed run (task or operator-started) may start once a session has been marked ending.
  Zeroize never refuses and never skips this wait: `{"zeroized":true}` is not sent until the jail has
  actually exited.
- **Apply and revert in the record (C9, `24CODE-P16`).** Each is one appended envelope, `kind:
  "computation"`, `class: "computed"`, produced as `/v1/code/check`'s envelope is, whose body is
  `{act, session, apply_id, change_set, files[], refused[]}`: `act` ∈ `apply`·`revert`; each of `files` is
  `{path, before_digest, after_digest}` (SHA-256, `null` for a side where the file does not exist);
  `refused` is the wire's own list. An apply links the Code envelope whose change-set it applied; a revert
  links its apply. The append happens before the answer, and an act whose append fails is undone before the
  error is answered. A workspace or close call does not complete while an apply or revert is in flight.
- `finished: false` with a plain `reason` is the honest result of a loop that hit a bound (C11): a result,
  never an `error` event and never an empty body.
- **Every engine turn carries a fixed output bound (`24CODE-P40`/D-14).** `services/inference/ollama.go`'s
  `chatRequest` sends `max_tokens: maxTurnTokens` (a frozen constant, not a knob) on every
  `/chat/completions` call the Ask/Report/Code verbs make — run-1 of `Q-CODE-EVAL` measured one unbounded
  turn running ~100 minutes / 250,392 tokens after the driver's own watchdog had closed the client,
  because the request carried no bound at all and Ollama's own decode can simply never emit EOS. **The
  arithmetic:** the largest legitimate Turn output the gates' own scripted corpus is measured to produce
  today is 1,638 bytes (`gates/L3.8/g_l38_x10_composed_prose_test.go`'s `l38ComposeQuestion`, the widest
  real combined-topic question any committed gate drives through `cmd/scd/verbs_gate.go`'s scripted
  model) — roughly 410 tokens at 4 bytes/token; ×4 headroom over that measured ceiling is 1,640, rounded
  up to `maxTurnTokens = 2048`. A reply whose `finish_reason` is `"length"` is a Turn **error**, never an
  ordinary `Step{Final: ...}` — a budget-truncated fragment is parsed and applied exactly never, and the
  task ends on the bounded, honest incomplete terminal (C11) the same way a step-cap exhaustion already
  does. The request Turn builds already carries the caller's context (`http.NewRequestWithContext`), so
  a client disconnect ends scd's own half of the HTTP exchange promptly; Ollama's own non-propagation on
  its side is the separate, out-of-box reason the fixed bound above is the one that actually holds.
- **Every engine turn carries an explicit context window and a pinned reasoning level, and the output
  bound is re-derived to cover a HIGH reasoning level's chain-of-thought cost (`24CODE-P44`, ruled `D-C6`
  — this entry is tagged `D-C6`, not the plain `D-15` the ruling's own text names, because `D-15` is
  already in use in this same file, §8 rev 2 / `H-L57-1`, for an unrelated 2026-09-21 decision; a fresh
  adjudicator pass should correct the ruling text and `gates/code/CONTRACT.md`'s own prose at its
  convenience — the gates themselves assert only field shape, never this label, so the collision blocks
  nothing).** `docs/design/L3.9-L5.8-code-surface.md` C11 names an explicit context window ("the runtime
  default is never relied on") and a pinned reasoning level as "requirements, not tuning" — gpt-oss's
  published coding scores were reproduced only with native tool-calling, an explicit window AND a pinned
  reasoning level together. `services/inference/ollama.go`'s `chatRequest` now sends `reasoning_effort:
  "high"` (top level) and `options: {num_ctx: 32768}` (nested, matching Ollama's native `/api/chat`
  options shape) on every `/chat/completions` call Turn makes, both frozen constants, identical on every
  call, never a per-request or per-caller choice — `reasoning_effort` per the model-lineage review's own
  line 137 (gpt-oss needs high reasoning to reproduce its published scores); `num_ctx` at 32768, a power
  of two, comfortably past Ollama's own too-small-for-agents runtime default and within gpt-oss's
  supported window; the operator's hand verifies the served engine's actual `n_ctx_slot` against this
  value on the box in `Q-CODE-EVAL` run-2, per the ruling. **`maxTurnTokens` (D-14, above) is re-derived
  from 2048 to 16384:** D-14's arithmetic was sized off the gates' own NON-REASONING scripted corpus
  ceiling, before a pinned HIGH reasoning level was a requirement — a HIGH-effort model spends output
  tokens on a chain-of-thought before its answer, a cost that arithmetic never priced in. 16384 is 8x
  D-14's original ceiling, comfortably clear of the 8192 floor the ruling names.
- **§5's conformance gate gains one step:** boot the real binary, register a fixture workspace, run a task
  with the gate's scripted model, and assert the terminal envelope's `kind` and `class`, the absence of
  `token` events and of any citation field, a stale apply refused with the folder untouched, and a fresh
  apply writing exactly the diffed bytes.

### Provision (POST) — L5.5, online-only. **DECIDED — full substance in scope.**

`POST /v1/provision/ingest`, `POST /v1/provision/refresh`, `POST /v1/provision/dark`. These **mutate**,
require the §2 token, and are only meaningful while briefly online. Substance is backed by `ingestion/`
(Python `uv`, provisioning-time, outside the self-heal path, `docs/05` §2). The ingest/refresh pipeline
is a **new build unit with its own reviewer-authored gate** (provenance stamped at ingest, loadout
refresh atomicity, the "go dark" transition) — in scope, tracked alongside the wiring work. `dark` is the
unambiguous return-to-resting-state transition (`docs/02` §D-L5). **`ingest`'s `{ingested, staging}` and
`refresh`'s `{refreshed}` each gain one additive key, `attestation` (string) — L5.7 P9's per-step
attestation (`gates/L5.7` H-L57-1), naming the pipeline's own already-run staging/canary integrity check
on the wire rather than adding a new one.**

---

## 4. Provenance is on every response — the laundering boundary is the wire

Every verb response is an **`api/envelope.Envelope`** (or an array of the `grounding.Claim`s inside one),
so the four-class provenance boundary the whole platform defends (`docs/00` §3) survives all the way to
the app:

```
{ "id", "time", "kind", "class", "producer": { "model", "tier", "prompt_version" }, "body" | "claims" }
```

- `class` ∈ `measured` | `inferred` | `computed` | `ungrounded` — the **closed set**; the server rejects
  its own attempt to emit anything else (`envelope.New` refuses an unknown/zero Class). The app renders
  the class; it must not collapse `measured` and `inferred` into "sourced". A `class=ungrounded` claim MAY
  additionally carry `citation_withheld: true` (below) — this does not add a fifth class.
- `producer.prompt_version` is **derived** from the prompt text (`prompts.VersionOf`), so what the app
  displays as the provenance of an answer cannot drift from the prompt that produced it.
- Citations are ids that resolve in the answer's `known` set; a dangling citation was already dropped
  server-side (`AssembleAnswer`/`AssembleReport`), so the app never renders a footnote pointing at
  nothing.
- `citation_stores` distinguishes the mission corpus from the appliance's own shipped documentation
  (self-knowledge corpus arc, `docs/00` §6) — additively, on both `/v1/ask`'s `claims[]` and
  `/v1/report`'s `lines[]`, and on `/v1/library`'s rows. It is NOT a fifth `class`: a self-knowledge
  answer is still `measured` (it IS measured against a corpus, `gates/provenance-class-closure`), and
  the distinction rides on the citation, never on the class.
- `citation_withheld` — additive, `omitempty`, `bool`, on each `Claims[]`/`Lines[]` entry (`cmd/scd/
  verbs.go`'s `wireClaim`, alongside `GroundedChildOnly`; REPLACES the rev-3/`D-30` `downgrade_reason`
  string field — no code or gate ever shipped reading a value other than "present with one of
  frame/projection/adjunct" or "absent", and no app-side consumer exists, confirmed by repo-wide grep at
  authoring time). `true` ONLY on a `class=ungrounded` claim that carried an ATTEMPTED citation — model-
  supplied or product-upgrade-attached — which ANY product-side mechanism (`docs/00` §3's anti-
  confabulation guards; the base support veto; class-token closure; the absence cap; or any mechanism
  found after this revision) declined to let stand as `measured`. **The field asserts PRESENCE ONLY —
  that a product-side mechanism acted — and NEVER which mechanism, and never why.** A field, name, or
  value implying a diagnosis (e.g. a per-mechanism name, a reason string, a cause code) is OUT OF SCOPE
  for this signal by design (`docs/04` #5) — a future mechanism found to strip a real, resolved citation
  sets this same bool; it is never filed as a new wire-vocabulary member. **When `true`, `servedOnly`
  (`cmd/scd/verbs.go`) does NOT strip the claim from the served array** — its `text` and the attempted
  `citations` stay visible, `class` stays `ungrounded` (unchanged: the app must not render it as backed).
  A claim the model never attempted to cite at all — B7's own target, `ops/DEPLOY-
  WINDOW-RECORD-2026-09-10.md` — carries `citation_withheld: false` (omitted) and is stripped exactly as
  today; B7's fix is unchanged for that case. `false`/absent on a `class=measured` claim is required,
  exactly as the retired field's "never non-empty when measured" rule required.

**This is the anti-laundering guarantee stated at the API boundary:** the wire carries provenance, and a
measured claim that lost its citation arrives as `ungrounded`, not as a bare assertion.

**Streaming does not weaken this — it is where it could quietly break.** Grounding happens server-side
*after* generation (`AssembleAnswer`/`AssembleReport` ground the model's proposed claims), so the raw
`token` deltas streamed for UX are **pre-grounding and carry no provenance**. The contract is therefore
explicit: `token` events are **provisional display only**; the terminal `result` envelope is the
**answer of record**, and the client **must render the terminal envelope's grounded claims/classes as
the truth** — a token streamed as fluent prose that grounds out to `ungrounded` (or whose citation was
dropped) must not remain on screen as if sourced. A streaming UI that presented pre-terminal tokens as
cited would reintroduce exactly the laundering the four classes exist to prevent. The conformance gate
(§5) asserts the terminal envelope, not the token stream, is what carries provenance.

---

## 5. The conformance gate the reviewer must author (real-binary)

This spec makes L5.2–L5.5 gate-able for the first time. The gates stay the **reviewer's** to write
(`docs/03` §3); this only says what they must observe, so "L5 runs against the real binary" (`docs/02`
§D-L5) becomes real:

1. Boot the real binary from a clean clone via `just run` (the G0.1 idiom); read `.run/address` and
   `.run/token`.
2. `GET /v1/wire`; assert `X-Wire-Version` on every subsequent response equals the manifest's
   content-derived version. **A drifted version is red** — this is the v1 defect, mechanized.
3. **Auth:** a request with the correct `.run/token` bearer is answered `200`; a request with a
   missing/wrong token is a **legible `401`** (not a hang, not a `500`), and the token scheme the client
   uses is the one the manifest declares — **a client deriving auth from anything but the manifest is
   red** (the v1 retired-protocol drift, now covering auth).
4. `POST /v1/ask` (SSE) with a fixture corpus; assert the stream terminates in exactly one `result`
   event whose `Answer` envelope is valid, `class` is in the closed set, every citation resolves, an
   **uncited-measured fixture terminates `ungrounded`**, and `producer.prompt_version` matches the
   served prompt. **Assert `token` events carry no provenance fields** — provenance lives only in the
   terminal envelope (§4).
5. `POST /v1/report`; assert an ungroundable line is the literal `UNKNOWN`, never its drafted text.
6. `POST /v1/compute`; assert the terminal envelope is `class: "computed"` and returns a result, not the
   generated code. (The sandbox-isolation gate is the compute unit's own; this only checks the wire.)
7. G-L5a/G-L5b (already green) continue to hold: an authenticated read is `200` not `403`, loopback-only.

When the handlers exist and this gate is green, the 25 A03 symbols have production callers and **A03 goes
green by wiring** — the intended discharge.

---

## 6. What this deliberately does NOT specify

- **The recovery shell (L5.6).** Repair/Restart/Zeroize is a **separate, always-alive** surface on the
  supervisor's blunt primitive, not this HTTP API (`docs/02` §D-L5, `docs/01` §5). It has its own
  premise ("works when everything is broken") and must not depend on the agent's HTTP layer.
- **The Swift client itself (H1) — DECIDED: LIVE.** This spec is the **server** side of the wire.
  L5's client-side conformance (a real device running the real app against the real binary) is accepted
  as a **LIVE obligation, like L2.3/L0.6** — proven on hardware, not by `just gates`, which stays Go-only.
  The server-side conformance gate (§5) is what `just gates` owns; the client half is signed off LIVE.

---

## 7. Resolved decisions (operator, this revision)

The four open questions are decided. Recorded here as the rationale-of-record so a later reader knows
these were chosen, not defaulted:

1. **H1 — Swift client exam → accepted LIVE.** `just gates` stays Go-only; L5 client conformance is a
   LIVE obligation proven on the real device (like L2.3/L0.6). Reflected in §5–§6.
2. **H3 — transport auth → a scheme now.** A per-run capability token minted by `just run` into
   `.run/token` (owner-only), presented as `Authorization: Bearer`, declared in the wire manifest so the
   client cannot drift. Fully specified in §2; gated in §5.3. *(Chosen over deferral — the operator wants
   the app-facing surface authenticated from the first cut, not just loopback-scoped.)*
3. **Ask/Report/Compute responses → streaming (SSE) now.** `text/event-stream` with provisional `token`
   events and one authoritative terminal `result` envelope. The streaming anti-laundering rule (§4) is
   the load-bearing consequence and is gated in §5.4.
4. **COMPUTE and Provision → full substance in scope.** The sandbox executor and the ingest/refresh
   pipeline are real build units with their own reviewer-authored gates, tracked alongside the wiring
   work (§3), not deferred.

**Build-queue consequence.** This revision turns the crank on three fronts at once: (a) wire the 25 A03
seams into the `/v1/*` handlers → A03 goes green; (b) build the per-run token auth + the SSE streaming
layer + the wire manifest; (c) build two new substance units (sandbox executor, ingest pipeline) with
their own gates. The reviewer authors the §5 conformance gate and the two new unit gates **before** the
builder builds each — the method's order is unchanged.

---

## 8. Change log

- *(rev 7 — 2026-10-16, operator word in chat, 20:55: "Do the git push and three diffs for me")* Applies
  `prepared-diffs/SERVE-P1-docs07-posture-model-server.md` as written: `GET /v1/posture` gains one additive field,
  `model_server` (`"ok"` | `"unresponsive"`, budgeted direct probe of the appliance's configured model server; verdict half
  of `24SERVE-P1`). Decision rows `docs/00` §6 2026-10-14 (owned model server + lifeboat lever, 24SERVE-P1/P2) and
  2026-10-16 (guard model `granite3-guardian:8b`, 24GUARD-P2) applied the same minute.
- *(rev 6 — 2026-10-15, merged from the `surface/code` branch at D-C16; filed there as "rev 3" on 2026-10-11, operator word)* Adds the **Code** routes
  (`/v1/code`, `/v1/code/workspace`, `/v1/code/task`, `/v1/code/check`, `/v1/code/file`, `/v1/code/apply`,
  `/v1/code/revert`, `/v1/code/close`) and the Code envelope (`kind: "code"`, class `inferred`, never
  `measured`, no citation fields) for L3.9 / L5.8 (`docs/00` §6, `docs/02`). The shapes are the filing's and
  are reopenable; nothing is built or gated — reviewer first, real binary, as ever. Ratified for the
  `surface/code` tree; it reaches `main` only by merge at the operator's word.
- *(rev 5 — 2026-10-15, operator word in chat, 12:17: "Sort `prepared-diffs/REPORT-docs00-template-shapes-never-sources.md`
  (the §6 row) and `REPORT-docs07-scoped-and-templated-report.md` for me please")* Applies
  `prepared-diffs/REPORT-docs07-scoped-and-templated-report.md` as written (24REPORT-P1/P2/P3; decision row
  `docs/00` §6 2026-10-15 applied the same minute). All additive, optional: `documents: [doc_id…]` on `/v1/ask` and
  `/v1/report` (scope before fusion; unknown id → 4xx; absent = whole corpus); `template: {name, text}` on
  `/v1/report` — a template SHAPES and never SOURCES; `Report` envelope gains `sections[]` (per heading, cited-or-
  `UNKNOWN` per line, `doc_id` on each citation) and `template: {name, sha256}`. Not ruled: cross-document
  inference, unchanged (refused). No code changed by this revision.
- *(rev 4 — 2026-10-14, operator word in chat, 20:41: "Sort the docs/07 diff please")* Applies
  `prepared-diffs/D-40-docs07-downgrade-reason-presence-reframe.md` as written (D-40, ruled 2026-10-14, option A;
  ordered by D-39 bind 3). §4's `downgrade_reason` (string, closed set `frame`/`projection`/`adjunct`, rev 3) is
  RETIRED and replaced by `citation_withheld` (`bool`, `omitempty`): presence-keyed — a product-side mechanism
  declined to let an attempted citation stand as `measured` — never which mechanism, never why (`docs/04` #5).
  `D-37` (`"support"`) and `D-38` (`"class"`) never landed and are superseded, not applied. `servedOnly`'s
  keep-the-claim rule and B7's strip-the-uncited-claim rule are unchanged. Consequence, per D-40 binds 2–3:
  the reviewer re-authors `gates/grounding-frame-class` and `gates/grounding-projection` (frozen, green —
  mechanical field/type edit, D-40's document is the recorded reason) in the same round as
  `gates/grounding-veto-coverage` `G-VCV-w`, `gates/provenance-class-closure` `G-PCC-w` and
  `gates/grounding-absence-cap` `G-ABSCAP-a/-b/-c`, CONTRACT-first, before the builder wires the field.
  No code changed by this revision.
- *(rev 3 — 2026-10-12, operator word in chat, 18:08: "apply the inventory route and D-30 diffs")* Applies two
  staged amendments as written. **(a) `prepared-diffs/INV-docs07-inventory-route.md`:** `GET /v1/inventory`
  added to §3 (operator request of 08:06 the same day; built by the session hand, gated after the fact —
  `24INV-P1`). **(b) `prepared-diffs/D-30-docs07-attempted-citation-disposition.md` (D-30 bind 3):** §4 gains
  the additive, `omitempty` per-claim `downgrade_reason` (`"frame"` | `"projection"` | `"adjunct"`; **retired at rev 4 in favour of `citation_withheld`**); a
  `class=ungrounded` claim that carries it is NOT stripped by `servedOnly`. The closed `class` set is
  unchanged. The inventory route is already built and is not yet gated. `downgrade_reason` is neither built
  nor gated: the reviewer re-authors `G-PRJ-w`/`G-PRJ-a`/`G-FRC-w` against it first, then the builder wires
  it (`24CONF-P34`/`24CONF-P35`).
- *(rev 2 — 2026-10-11, operator word; choices made in the attended session at the operator's delegation
  and reopenable at his word)* Applies the two staged amendments, both AMENDED on application.
  **(a) `prepared-diffs/D-15-docs07-l57-minimal-fields.md` (H-L57-1):** `/v1/roster` gains `digest`/
  `lineage`; `/v1/library` names `category`/`ingested`/`attestation` as Phase-4 stamps; the provision verbs
  gain a per-step `attestation` — all three as prepared. Row 4 is decided as NEITHER offered shape: custody
  / network / mission id go on a new token-requiring `GET /v1/posture`, because `/v1/status` is the
  tokenless liveness carve-out and must not carry custody posture or a mission id; this also leaves
  `G-L5a` and `gates/wire` untouched. **(b) `prepared-diffs/R3-4-docs07-library-chunk-order.md` (R3-4):**
  `loc_start` is added as prepared — but the diff's premise that `/v1/library` returns a document's rows
  "already fully" is FALSE at corpus scale (the bare route serves the first `MaxLimit` chunk ids per store:
  1,000 of ~43.8k mission chunks, measured — `24LIB-P1`), so two scoped reads are added: `?doc_id=` (the
  reader's and the footnote's data path, in store order, paged) and `?view=documents` (the complete
  document index for the Library table). Nothing here is built or gated yet: per this document's header,
  the reviewer gates each new shape first — per `24COND-GATELIVE-1`, against a fixture corpus LARGER than
  `MaxLimit` — and the builder wires to green.
- *(rev 1 — operator decisions folded in)* App-facing product HTTP API, S.6 single-source-of-truth wire
  manifest, the three verbs + read surfaces bound to frozen signatures, real-binary conformance gate
  defined. **Decisions:** H1 client conformance LIVE; H3 per-run `.run/token` bearer auth (declared in
  the manifest); Ask/Report/Compute stream via SSE with an authoritative terminal envelope and an
  explicit streaming anti-laundering rule; COMPUTE (sandbox executor) and Provision (ingest pipeline) in
  scope as gated units. Discharges the A03 built-but-unwired ledger by wiring. Ready for operator commit.
- *(draft)* Initial H2 spec — authored for operator review with four open decisions.
