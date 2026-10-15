# AUDIT-FINDINGS — 2026-10-15 — PROVER PASS 23 (surface/code) — `24CODE-P65`

**Scope.** Units accepted since pass twenty-two (`629f9db23..HEAD`, 2675293a3, 10 commits): the builder's
fix for `24CODE-P61` (`a1e85cf35`: `wrapperFor`'s `PythonUnittest` extraction changed from the literal
last line to a reverse line-scan skipping diff-marker-prefixed lines; verified by builder r79
`e6dd935fa`), accepted at r83 (`c4d960be0`: all four `G-CODEbg` subtests re-verified GREEN, one mutant
`g-codebg-unittest-last-line-not-scanned` verified RED/GREEN-before, `--verify-applies gates/code` clean
at 93 — `G-CODEbg` DONE, `24CODE-P61` CLOSED, report `a04bc5d1d`). Also in range: the operator's hand
filing `24CODE-P62` (`62059618a`), its gating by r82 (`ae97695f3`, this tree's OWN pass-22 widening —
already covered above) and the reviewer's r84 gate of `24CODE-P62` items 1+2 together with `24CODE-P55`
(`2675293a3`) — **NOT YET BUILT** (builder b80, `1a2f29e59`, explicitly "no new builder work"), so
outside this pass's falsification scope, same treatment pass 22 gave `24CODE-P60`'s then-uncommitted
gate. The ninth conformance audit (`839df225f`, `AUDIT-CONFORM-2026-10-15C-CODE.md`) also landed in this
range — read, not re-run (auditor-lane work, not this role's).

**Also observed, not touched.** The live tree carries uncommitted, untracked-by-this-pass WIP in
`services/agent/loop.go` and `services/codeagent/check.go` (plus `eval/code_bakeoff.py`), present at
session start, matching the shape of `24CODE-P62` item 1 (narrowing windowing to `edit`'s own `data`
field) and item 2 (success-path diagnosis counts) — apparently an interrupted builder session per the
ADDENDUM's own named failure mode ("ending your turn ENDS this session... whatever you had not
committed stays uncommitted"). Not committed, therefore not accepted, therefore not this pass's to
falsify or fix; left exactly as found (`git diff --stat` before/after this pass, unchanged). A
`.wip-parked/b81-backup/` directory of pre-edit `.bak` copies sits alongside it, also untouched.

## Finding — `24CODE-P65` (HIGH): the r82/b79 widening of `G-CODEbg(b)` fixes the ONE non-scalar shape its own fixture measured (dict) and leaves three more ordinary ones — set, plain short list, long/pprint-multiline list — producing a bare, unlabelled VALUE instead of the exception.

**Where.** `services/codeagent/check.go` `wrapperFor`'s `PythonUnittest` case, the reverse line-scan:
`for _sc_ln in reversed(tb_text.rstrip().splitlines()): if _sc_ln.strip() and _sc_ln[0] not in " +-?":
last = _sc_one_line(_sc_ln); break` × `gates/code/g_code_bg_test.go`'s `bgDictMismatchSource` — the
single non-scalar fixture the widening added, a dict-vs-dict mismatch whose ENTIRE multi-line body
(every line of the `difflib.ndiff` block) happens to start with one of the four skipped characters,
which is exactly why the heuristic recovers the right line for THAT shape and no other has been tried.

**The property claimed (same as `24CODE-P61`, unchanged by the widening).** `python.unittest`'s
sanitized reply names "the first failure's test name and its one-line assertion message" — in
particular, the exception TYPE (`AssertionError`), not an arbitrary trailing fragment of the failure
text.

**The effect measured.** Same method as pass 22: reproduced the three shapes in plain CPython 3 first
(to see `unittest`'s own exact text), then confirmed the identical sanitized output through the REAL
jail. This role may not write under `gates/**` (guard-paths hook, confirmed by direct attempt — blocked
mechanically, not by choice), so the real-jail probe was built as a standalone package
(`.prover-scratch/probe_test.go`, package `proverprobe`, `//go:build gate && livegate`) that reimplements
`g_code_bg_test.go`'s own harness (`bgRealRegistry`/`bgSeed`/`bgInvoke`) using only the exported
constructors (`codeagent.NewWorkspace`/`NewMirror`/`NewChangeSet`/`RegisterTools`,
`sandbox.NewRunner`, `agent.NewToolRegistry`) — never touching `gates/` itself. Run via
`CGO_ENABLED=1 go test -tags "gate livegate" -run TestProbe -v ./.prover-scratch/`, then deleted
(`rm -rf .prover-scratch`; `git status --porcelain -- gates cmd services api core scripts superConductor
.prover-scratch` confirmed clean afterward, modulo the pre-existing builder WIP named above, which this
pass did not touch).

Three real-jail runs, all against the ALREADY-ACCEPTED (r83) fix:

```
assertEqual(set([1,2,3]), set([1,2,4]))
  -> "ran 1, failures 1, errors 0: test_set_mismatch (codeagent_check.T) 4"

assertEqual([1,2,3,4,5,6,7,8], [1,2,3,4,5,6,7,9])   # 8 elements, no pprint multi-line
  -> "ran 1, failures 1, errors 0: test_list_mismatch (codeagent_check.T) 9"

assertEqual(list(range(50)), list(range(49)) + [999])   # pprint-multiline
  -> "ran 1, failures 1, errors 0: test_long_seq_mismatch (codeagent_check.T) 999"
```

None of the three replies contains the string `AssertionError` anywhere. Mechanism, confirmed by
reproducing the raw `unittest.TestResult` text directly in plain CPython for each shape:

- **Set mismatch** has no `difflib` block at all: `unittest`'s own message is literally
  `"Items in the first set but not the second:\n3\nItems in the second set but not the first:\n4"`.
  The reverse scan's first non-blank line from the end is the bare token `4` — it does not start with
  `" +-?"`, so it is accepted immediately, never reaching the real `AssertionError:` line two lines
  above it.
- **Plain 8-element list mismatch**: `unittest`'s text is `"AssertionError: Lists differ: [...] != [...]
  \n\nFirst differing element 7:\n8\n9\n\n- [...]\n?...\n+ [...]\n?...\n"`. The scan correctly walks
  PAST the trailing `difflib.ndiff` block (every one of those lines IS marker-prefixed) — but then
  stops at the first bare value it meets going further up, `9`, which is `assertSequenceEqual`'s own
  "First differing element" report, not the diff block, and is never reached by `P61`'s fix because
  that fix was built against a fixture (dict) whose diff block is adjacent to the `AssertionError:`
  line with nothing bare in between.
- **Long/pprint-multiline list** is the same `assertSequenceEqual` mechanism at a scale where
  `pprint.pformat` also renders the full lists across many lines — same "First differing element"
  bare-value lines ahead of the (also marker-prefixed) pprint diff, same result (`999` picked).

**Why the widened gate missed it — structural, and named in its own change-log entry without being
acted on.** `gates/code/CONTRACT.md`'s r82 row (line 3260) states the widening adds exactly one fixture,
`bgDictMismatchSource`, and that no mutant was added because "the underlying defect this widening
exposes is still unfixed." The fix that landed (`a1e85cf35`) is shaped precisely to that one fixture:
dict-vs-dict mismatches render as `difflib.ndiff`, where the diff block is 100% of the text between the
`AssertionError:` line and the end, so "skip the four marker prefixes, take the first survivor" happens
to work. The same CONTRACT entry's own words — a mutant reverting to `splitlines()[-1]` "would be
indistinguishable from the code as it stands" — shows the round was aware the fix was narrow to its one
driving fixture, but the generalization question ("what if a DIFFERENT unittest shape puts a bare,
non-marker-prefixed value on a trailing line, ahead of a diff block the scan would otherwise skip
correctly?") was never asked. This is the third round running on this exact extraction site
(`24CODE-P48`/`P51`/`P57` named the same proxy-vs-effect class elsewhere in this tree; `P61` and now this
finding are the same class on this one function) where the gate verifies ONE measured shape rather than
the stated property across the family of shapes the property actually has to hold for.

**Reachability — at least as high as `P61`'s own, arguably higher.** `assertEqual` on two lists or two
sets is, if anything, a MORE common first reach for a generated test than a dict comparison, and the
8-element short-list case needs no large-data or pprint trigger at all — any two differing lists of
ordinary length hit `assertSequenceEqual`'s "First differing element" report. A model debugging its own
failing list- or set-comparison test gets back a lone digit with no indication it is even part of an
assertion failure (worse than the pre-D-25 "no result" sentence, which at least said something went
wrong) — the identical reachability argument `P61` made, now shown to survive that finding's own fix.

**Not a `docs/01` §8 breach.** No frame, path, or raw traceback in any of the three measured replies —
same class as `P61`: over-sanitization discarding the informative line, not under-sanitization leaking
one.

**Shape of the fix (property, not code).** Stop classifying lines as "noise" by a closed set of leading
characters — a bare value line will always evade that filter by construction, in any shape where
`unittest` places non-diff content on its own line ahead of (not only inside) a diff block. Instead,
recognize the SIGNAL directly: scan from the end for a line matching `^\w+(Error|Exception):` (the
sanitizer's own non-unittest branch, `_sc_diag`, already does the equivalent — take the type/message
directly from the exception object, never from positional text-scanning of a rendered block) — or, more
robustly, extract the failure's `(type(exc), str(exc))` structurally from the `unittest` machinery rather
than text-scanning `TestResult`'s already-formatted string at all, since `result.failures`/`.errors`
pairs `(test_case, tb_text)` but the ORIGINAL exception object is not retained by that API; a
custom `TestResult` subclass overriding `addFailure`/`addError` to capture `exc_info` directly would
remove the text-scanning problem at its root rather than widening it fixture by fixture. Whichever
shape, verify against a set-mismatch fixture AND a plain short-list-mismatch fixture (no pprint
multi-line needed to reproduce either) in addition to the already-covered dict fixture.

## Cleared / corroborated this pass, not reopened

- **The custom-message-with-indented-continuation-lines shape, considered and found a softer,
  non-blocking variant of the same class, not filed separately.** `assertEqual(1, 2, msg="Error
  occurred:\n  - item A\n  - item B")` → reverse scan skips both indented continuation lines (each
  starts with a space) and correctly lands on `"AssertionError: 1 != 2 : Error occurred:"` — it loses
  the itemized detail but still names the exception type, unlike the three shapes above. Not filed: this
  is a real information loss but not the "zero information, not even the exception type" failure mode
  `P61`/`P65` name, and a false finding costs the builder a real cycle.
- **The sanitizer's non-unittest branch (`_sc_diag`, used by `python.syntax`/`python.run`), probed for
  an analogous defeat.** A raised exception with an embedded-newline message
  (`ValueError("line one\nline two")`) is handled by a DIFFERENT mechanism (`_sc_one_line` takes the
  FIRST non-empty line, not a last-line or reverse-scan), which correctly keeps `"ValueError: line one"`
  — this mechanism does not share the reverse-scan's failure mode because it never looks past the first
  line at all. Cleared for this one case; not exhaustively adversarially probed beyond it (same gap pass
  22 already named as standing).

## Tripwires (this pass)

`sh scripts/citations.sh --check` → `violations=0` (`cited=459 resolving=454`, after this pass's own
`OPEN-FINDINGS.md` append). `sh scripts/lineage.sh --check` → `violations=0` (`files=453
json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
`just tripwire` → run in the foreground to completion: **deterministic subset GREEN**, every line
printed its own observed count, including the real-codesign `seal-fails-closed` family (signed as
`Apple Development: dave@davehill.org`). Same standing LIVE/unbuilt set as every prior pass on this tree
(`sandbox-denies-network`, `provenance-never-launders` (tier), `zeroize-RUNTIME-trigger`, the three
`provision-*` lines, both `opaccess-*` lines, `seal-persistent POSITIVE round-trip`) — unreachable from
this sandboxed session, named not assumed clear, not a regression from pass twenty-two's recording of
the same set.

## Probe classes run this pass

(1) orientation — compared units accepted since pass twenty-two (`629f9db23..HEAD`) against `git log`,
identifying one accepted unit (`24CODE-P61`'s fix) and one gated-but-unbuilt one (`24CODE-P62`
items 1+2 / `24CODE-P55`, correctly left out of scope). (2) read `gates/code/g_code_bg_test.go`'s r82
change-log entry and its own fixture (`bgDictMismatchSource`) against the fix it drove
(`a1e85cf35`/`check.go`), per the charter's proxy-vs-effect framing, forming the hypothesis that the new
heuristic's skip-set (leading characters `" +-?"`) would be defeated by any `unittest`-generated shape
that places a bare, non-prefixed VALUE on a trailing line rather than only inside a diff block. (3)
cheap falsification first, in plain CPython outside the jail, across six candidate shapes (dict, list,
multiline-str, set, custom indented message, long/pprint list) before spending any jail runs — three of
six reproduced the hypothesis, one (dict) is the already-fixed case, two (multiline-str, custom message)
did not defeat the heuristic or only partially did. (4) confirmed the three defeating shapes through the
REAL jail via a disposable, exported-API-only probe package (not a hand-faked stand-in), since this role
may not write under `gates/**`. (5) re-verified the existing `G-CODEbg` dict fixture's behavior was
unaffected by this pass (read-only; not re-run, since no code change was made this pass to risk
regressing it). (6) re-execution of all four standing integrity tripwires, foregrounded, full output
read to completion.

**NOT RUN, gap visible, standing.** Did not re-derive or re-run the ninth conformance audit
(`AUDIT-CONFORM-2026-10-15C-CODE.md`) — auditor-lane work, already done this range, not this role's to
repeat; its own findings (`24CODE-P63`, `24CODE-P64`) are read but not independently re-verified by this
pass. Did not probe `24CODE-P62`'s still-uncommitted windowing/success-path WIP — not yet built or
accepted, outside this pass's falsification scope by the same rule pass 22 applied to `24CODE-P60`. Did
not run §4b (the intent pass) — no whole-tier landing since the last full `docs/00`/`docs/design` read,
and this pass's own differential-use judgement favored chasing the live, measured extraction defeat
within budget; flagging the omission per the project's standing rule, same as pass 22. Did not exhaustively
enumerate every unittest assertion method's own failure-text shape (`assertAlmostEqual`,
`assertRaisesRegex`, `assertIn`/`assertNotIn`, custom `assertEqual`-type-registered comparators) beyond
the six tried — the four that DID defeat or partially-defeat the heuristic (dict already-fixed; set,
plain-list, long-list newly found) are named as a CLASS ("any shape with a bare non-marker-prefixed
trailing value ahead of or instead of a diff block"), not claimed exhaustive.
