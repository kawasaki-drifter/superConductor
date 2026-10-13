# L5.7 P13 — the Ask surface as a scrolling thread: what was built and how it was read (2026-10-13)

Built by the session hand, as `ops/conductor/ADDENDUM.md` §4's `L3.7` pin assigns ("the Ask surface's
scrolling thread view (L5.7 P13) is the session hand's once the verb exists"). The verb existed on main from
`b9b8354dd`; `gates/L3.7` went 8 of 8 green at `a285e4476`. **Ungated**: `docs/design/L3.7-thread.md` says P13
is filed into L5.7 "once this verb exists"; the property and its gate are the reviewer's to write.

## What changed (three shell files, nothing else)

- `AskResult.swift` — `AskResult.thread(in:)` reads `thread` off the terminal envelope; absent or empty is nil.
- `AskClient.swift` — `AskStream.ask(_:thread:on:)` sends `thread` only when it has one (an appliance without
  thread memory receives today's request, byte for byte) and returns `AskOutcome {result, thread}`.
- `AskView.swift` — `AskModel` keeps `turns` (finished turns, oldest first), the question in flight, and the
  appliance's thread id. `AskView` draws prior turns above and the input below, moves to the top of the
  newest turn, and states in words what the thread is to the appliance.

## Properties the build was read against (offered as P13 candidates, not as a gate)

1. **The shell sends an id and nothing else.** It never sends earlier questions or answers; what a follow-up
   is grounded in is decided by the appliance alone.
2. **The id is the appliance's.** Taken from a terminal result, never minted in the shell; omitted from the
   request until one has been returned.
3. **No implied memory.** When a result carries no `thread`, the surface says "This appliance answers each
   question on its own. Earlier questions are not carried forward.", counts "questions on screen" rather
   than "in this thread", and offers "Clear" rather than "New thread".
4. **Every earlier turn keeps its own badge, its own citations and its own reading line**, drawn by the same
   views the single-result surface used. Only an earlier turn's SOURCES CONSULTED list folds away.
5. **A failed ask is a turn**: the question stays with what went wrong, returns to the input for a retry, and
   changes nothing about the thread.
6. **"New thread" deletes nothing on the appliance.** It clears the screen and drops the id.

## How it was read

- Offscreen harness over the real `AskView`/`AskModel` (`askharness-main.swift.txt`; compiled with every shell
  source except `App.swift`), `SC_RUN_DIR` pointed at the DEVELOPMENT instance built from `dd1abab9e`.
  "What is the L129A1?" then "What cartridge does it use?": the second request carried the id the first
  result returned; the second answer was about the L129A1 ("The L129A1 uses the 7.62×51mm NATO cartridge.");
  the surface showed two turns, "2 questions in this thread", and had moved to the newest turn. Wire-level
  transcript of the same pair: `devthread-dd1abab9e.txt`.
- The same harness over a local stand-in with no thread memory (`no-thread-stub.py.txt`: one saved result
  with no `thread`, then HTTP 500): request bodies carried `question` only, all three times; the surface
  showed property 3's wording and property 5's failed turn.
- `gates/L5.7` and `gates/L3.7` green with the change in the tree. Two screenshots are here:
  `thread-two-turns-dev.png` and `no-thread-appliance-and-failed-turn.png` (harness renders, no bundled
  fonts).

## Not done, not claimed

- Never run against the installed appliance, and not built into a bundle. The installed build has no thread
  memory, so on it this surface would show property 3's wording.
- That follow-up answer on main came back UNVERIFIED, not measured: the passage states the cartridge and the
  veto refused it. That is the over-refusal of `24GROUND-P53`, visible in a thread; it is not a thread defect.
- The worth-a-look panel drew fifteen rows of record ids on the development instance. Not part of this
  change; noted for `24WALR-P3`.

## Addendum, same night: the worth-a-look panel says what its rows are

Seen while reading the thread view on the development instance: main's `/v1/worthalook` now resolves a
document for most rows, so the panel draws — fifteen cards titled with record ids under the caption "Passages
that scored near the answer but were not cited." That sentence was the shell's own (the design doc says only
"not an answer, a reading list"), and it is not what the route serves: `cmd/scd/worthalook.go` ranks entries
of the appliance's RECORD newest first, whatever the question on screen. The installed build never showed
this because it resolves no document and the panel hides itself.

Changed in `AskView.swift` (`WorthALookPanel`), shell only: the caption now reads "Documents that recent
entries in this appliance's record drew on, newest first. Not an answer — a reading list."; each DOCUMENT is
listed once, titled with its name, with the newest entry's reason and a count of earlier ones; every card
opens its document. Read on the development instance: `worth-a-look-by-document-dev.png` (two documents
where there were fifteen cards). Whether worth-a-look SHOULD be passages near the answer is a product
question this change does not answer (ledger `24WALR-P4`).
