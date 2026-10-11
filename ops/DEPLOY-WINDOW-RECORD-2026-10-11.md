# Deploy window — 2026-10-11 15:39–15:58 — HEAD `9e46009ec` (carries the R3-1-LIVE wire fix `c50fb8249`)

Executed by Claude via Desktop Commander at the operator's word ("Deploy"), operator present. Runsheet:
ops/DEPLOY-RUNSHEET.md + the 2026-09-15 amendment. **Step 4 (replace /Applications, notarize, staple) was
run by the operator by hand in his own terminal** — the session's permission layer refused it for Claude;
steps 1–3 and 6–8 were Claude's. Purpose: put the only shippable code change since r3 (`7fd62c84d`) on the
glass — `cmd/scd/worthalook.go` +9/−3 — so the operator can do the LIVE read R3-1-LIVE is waiting on.

## Timeline
- 15:39 preflight: loop quiescent (no conduct.sh, no tmux); `CGO_ENABLED=1 go build ./cmd/scd/` clean;
  loadout `ops/loadout-champion-merged.json` byte-identical to the installed one (step 5 skipped).
- 15:41 `xcodebuild -scheme superConductor -configuration Release` BUILD SUCCEEDED, 0 errors. Freshness:
  exactly one Release bundle, all four binaries mtime 15:41:14; scd sha `66aa9c7a83207d4d` vs deployed
  `d83bffb4dd14e708` — new; Developer ID signed, TeamIdentifier 2Y3P7V649D; 3 Plex TTFs in bundle.
- 15:43 STOP: superd + recovery booted out (no pkill); GUI was not running; scd exit CONFIRMED after 12s.
  Binary -> ~/ops-backup/superConductor.app.20261011-1543 (diff -rq identical); store.db + .dek + .mission
  -> ~/ops-backup/store.20261011-1543 with SHA256SUMS, live hashes MATCH 3/3 — rollback path valid.
- ~15:45–15:53 DEPLOY (operator's hand): /Applications replaced; notarytool submission
  28c9b2be-6675-4c78-9182-bcd83475923f — **Accepted**; stapled and validated. Verified after: all four
  installed binaries sha == built; `stapler validate` ok; `spctl` accepted, source=Notarized Developer ID.
- 15:53 RELAUNCH via plain `open /Applications/superConductor.app` — **worked** (backend was not resident;
  the 2026-09-21 "open silently exits" friction is specific to a resident backend). scd serving at
  127.0.0.1:52364 at 15:53:47 (15s), sealed store reopened clean, no REFUSING TO BOOT. No re-ingest.
- 15:55 SMOKE, same three goldset ids as 2026-09-10/-21, parsed from the SSE `result` event:
  producer.model=gpt-oss:20b and artefact 17052f91a42e 3/3.
  chatham-countermeasures-1: **measured**, gold "$25 million" present, 52.2s.
  chatham-countermeasures-2: ungrounded, 67.4s (known P32 FalseRefused class).
  chatham-nuclear-cyber-1: ungrounded, 29.1s (the documented flapper).
  Classes identical to the 2026-09-21 window. No rollback trigger. Single runs, not claims.

## FINDING — R3-1-LIVE is STILL DEAD on the glass with the fix deployed
`GET /v1/worthalook` after the measured countermeasures-1 answer: 20 rows, **0 carry `doc_id`** — including
the just-written measured row (`5bae6369…`), whose one claim cites chunk `2ea11065…` and whose `/v1/ask`
result resolves that citation to `chatham-house_countermeasures-international-law-cyberspace_2024.pdf`.
Same for the six older measured rows. So the per-claim gating fix (`c50fb8249`, G-WALR-c) is running and
the cards are still inert.

Mechanism, traced by READING the code (not yet by execution): `chunkDocIDs` (`cmd/scd/worthalook.go`)
builds its chunk→doc map from `st.Retrieve(ctx, RetrieveQuery{TopK: knowledge.MaxLimit})`. With empty
`Text` that is `... FROM corpus_chunk ... ORDER BY c.id LIMIT ?` and `MaxLimit = 1000`
(`services/knowledge/store.go`). The live corpus is ~43.8k chunks and ids are content hashes, so the map
holds only the lexically-first ~2% of ids; a cited chunk resolves only if its id happens to sort into
that slice (`2ea1…` does not). `G-WALR-c` seeds ONE corpus_chunk row, so the map always contains it —
green at fixture scale, dead at corpus scale. Third instance of `24COND-GATELIVE-1`; also the standing
"reuse is a change — components revalidate at new scale" invariant.

Not filed in OPEN-FINDINGS.md by this session (operator-curated). Suggested shape: R3-1-LIVE stays OPEN and
gains a reviewer note; fix = resolve the specific cited chunk ids (a bounded lookup by id), not a capped
scan of the whole table; gate = a fixture corpus with MORE than MaxLimit chunks where the cited chunk
sorts after the cap.

## Addendum 16:10 — clean smoke re-run, and the operator's first ask timed out
- **The 15:55 smoke was contaminated**: the operator asked "Tell me about the SA80" in the app at 15:54:38,
  overlapping it (four retrieval bursts in the log for three smoke asks). Ollama ran the generations one at
  a time; his ask saw >60 s of wire silence and the app reported `NSURLErrorDomain -1001`. Classes from that
  run stand; its latencies do not.
- **Clean re-run 16:09–16:10, appliance otherwise idle** (same three ids; gpt-oss:20b + artefact
  17052f91a42e 3/3): countermeasures-1 **measured**, gold present, 33.2s (max silent gap 20.1s);
  countermeasures-2 ungrounded, 41.6s (31.4s); nuclear-cyber-1 ungrounded, 16.4s (16.0s). Classes identical
  to both earlier runs today and to 2026-09-21 (28.0 / 41.5 / 21.9s). Endpoints the shell reads all 200:
  /v1/status, /v1/roster (`[]`, H-L57-1), /v1/library (1,372 rows), /v1/worthalook (20), /v1/transparency.
- **Timeout mechanism, reproduced on the wire**: nothing is emitted between `stage:retrieved` and
  `stage:drafted`; the client uses the default 60 s URLSession idle timeout. Solo SA80 ask: 46.5s total,
  37.5s gap (works). Two overlapping asks: 72.9s and 97.4s gaps (both would fail in the app). Drafted as
  finding R3-5 for the operator's approval — not yet in OPEN-FINDINGS.md.
- /v1/worthalook after the clean re-run: still 20 rows, 0 with `doc_id`.

## SECOND WINDOW 16:26–16:56 — HEAD `b7dd019df` (R3-5 interim: ask idle timeout 60 s -> 600 s, client only)

Why: the operator re-asked "Tell me about the SA80" at 16:22:06 with the appliance otherwise idle and got
`-1001` again. Cause: Ollama had unloaded the models (idle > ~5 min); cold generator load + drafting put
more than 60 s of silence on the wire. The 16:10 "all clear" above was wrong — it was tested warm.

- 16:26 at the operator's word ("make that change and start the window"): one line in
  `superConductor/AskClient.swift` (`req.timeoutInterval = 600`), committed on main as `b7dd019df`. No
  wire, gate or Go change. citations violations=0, lineage violations=0, `just tripwire` GREEN.
- 16:29 Release build AT `b7dd019df`, 0 errors; GUI sha `0c3c07e180a26c22`, scd sha `25d04afc3c08c4fa`
  (Go source unchanged; the sha moves with the build stamp); Developer ID signed; 3 Plex TTFs.
- 16:30 STOP: booted out, GUI quit (amendment), scd exit CONFIRMED after 28s. Binary + store ->
  ~/ops-backup/*.20261011-1630, live hashes MATCH 3/3, binary copy identical.
- ~16:35–16:50 DEPLOY (operator's hand again): notarytool **Accepted**; stapled and validated. Verified:
  four installed binaries sha == built; `spctl` accepted, Notarized Developer ID.
- 16:51 RELAUNCH via `open`: READY 15s, scd at 127.0.0.1:56206, sealed store reopened clean.
- 16:52 **APP-LEVEL COLD TEST (the failing case, on the glass)**: with no model loaded (`ollama ps` empty),
  "Tell me about the SA80" typed into the shell's Ask field and submitted through the UI. Server log:
  retrieval 16:52:12, first verifier trace 16:53:25 — **73 s of wire silence**, past the old limit. The shell
  held, lit `retrieved` then `drafted`, and rendered the result: "answered in 96.9s", NOT GROUNDED header,
  "2 of 17 claims did not ground", measured claims with citations, worth-a-look panel present with every
  row marked "no document to open" (honest affordance; the links themselves remain dead — `24WALR-P3`).
- 16:54 SMOKE (warm, appliance otherwise idle; gpt-oss:20b + artefact 17052f91a42e 3/3):
  countermeasures-1 **measured**, gold present, 33.3s; countermeasures-2 ungrounded, 48.4s;
  nuclear-cyber-1 ungrounded, 34.2s. Endpoints 200.
- R3-5 is NOT closed by this: the server still emits nothing while drafting, 600 s is a ceiling not a
  liveness signal, and a transport failure is still rendered as a raw error string.

## For the operator's LIVE read
- Worth-a-look tap-through will still do nothing — do not spend the read on it until the above is fixed
  and redeployed.
- Everything else on the glass is as r3 (2026-09-22): R3-2 persistence, citations → Library, dispatcher
  behaviour unconfirmed live, H-L57-1 placeholders, no document reader (R3-4).

## Not done
- Runsheet step 9 (relaunch-during-seal drill) not run, as in the previous shell windows.
- Runsheet step 8's recipe still shows the pre-SSE `json.load` form (2026-09-21 finding 1, unfixed).

## Rollback
Second window: binary + store -> ~/ops-backup/*.20261011-1630 (the 15:53 build), sums valid.
First window: ~/ops-backup/*.20261011-1543 (r3, 2026-09-22), sums valid.
