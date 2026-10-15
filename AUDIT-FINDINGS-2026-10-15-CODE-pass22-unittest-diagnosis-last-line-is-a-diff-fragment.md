# AUDIT-FINDINGS — 2026-10-15 — PROVER PASS 22 (surface/code) — `24CODE-P61`

**Scope.** Units accepted since pass twenty-one (`8b8f7e598..HEAD`, 23 commits): D-23/`G-CODEbc`/
`G-CODEbd` (transcript windowing + pre-send context bound for `24CODE-P57`, built `9f91e87c6`,
accepted r78/r79 `2ff1317ca`/`f39373a8b`) — pass twenty-one's own finding, now built and gated; D-22
(`24CODE-P56`, the edit tool's per-op wire contract, final rebuild `546f1b872`, accepted r78
`2ff1317ca`); D-24 items 1+2 (`24CODE-P58`, `run_check`'s wire contract made visible, built `fa8c5c6ae`,
accepted r80 `17becc975` after reconciling a schema conflict); D-25/`G-CODEbg` (`24CODE-P58` item 3,
`D-C14`'s sanitized check-diagnosis ruling, built `acf322e56`, accepted r81 `a3e74ae68`); and
`24CODE-P60` (mirror-root-on-`sys.path` + syntax-check-never-writes, built b78 `553922b5e` — **NOT YET
ACCEPTED**, its gate `G-CODEbh` left uncommitted by the builder per `REPORT-CODE-b78.md`, so this pass
does not falsify it; the next reviewer round owns that gate first). The eighth conformance audit
(`a5e793804`) also landed in this range — read, not re-run (auditor-lane work, not this role's).

## Finding — `24CODE-P61` (HIGH): D-25/`G-CODEbg`'s sanitized unittest diagnosis takes the LITERAL LAST LINE of `unittest`'s own failure text — for any non-scalar `assertEqual` (dict, list, multi-line string), that line is a bare `difflib` fragment, not the exception.

**Where.** `services/codeagent/check.go:161-183` (`wrapperFor`'s `PythonUnittest` case: `last =
_sc_one_line(tb_text.rstrip().splitlines()[-1])`) × `check.go:109-136` (`_sc_diag`'s own non-unittest
branch takes the FIRST non-empty line via `_sc_one_line` — a different, inconsistent extraction from
the unittest branch's own `splitlines()[-1]`, despite one CONTRACT covering both) ×
`gates/code/g_code_bg_test.go:182-221` (`G-CODEbg(b)`'s own fixture,
`self.assertEqual(1, 2, "distinctive assertion failure text")` — a bare two-scalar comparison, the one
shape where `unittest`'s failure text has no multi-line diff block at all).

**The property claimed (D-24 item 3 / `D-C14`, `24CODE-P58`).** On a failing check, the model gets back
a sanitized DIAGNOSIS — never a raw traceback (`docs/01` §8) — and for `python.unittest` specifically:
"the counts ... plus the first failure's test name and its one-line assertion message" (ruling text,
restated in `g_code_bg_test.go:17-19`). Accepted at r81: `G-CODEbg` verified GREEN directly, four
mutants each verified RED/GREEN-before, `--verify-applies gates/code` clean.

**The effect measured.** Reproduced the mechanism in plain CPython 3 first (outside the jail, to see
the exact text `unittest` itself produces), then confirmed the SAME output through the real jail via
`RunCheck`+`sandbox.NewRunner()` — a disposable probe, `services/codeagent/zz_prover22_sanitize_test.go`,
written, run, then deleted (`git status --porcelain -- gates cmd services api core scripts
superConductor` confirmed clean before and after, modulo the pre-existing untracked
`gates/code/g_code_bh_test.go` left by builder b78, which this pass does not touch).

`unittest.TestResult.failures`' stored text is the FULL exception-info string — for a non-scalar
`assertEqual`, `unittest` renders the comparison as `AssertionError: <left> != <right>` FOLLOWED BY a
`difflib.ndiff`-style multi-line diff block (`-`/`+`/`?`-prefixed lines). `.splitlines()[-1]` is
therefore the LAST line of THAT block, not the exception line. Two real-jail runs:

```
assertEqual(dict(a=1, b=2, c=3), dict(a=1, b=99, c=3))
  -> sanitized reply: "ran 1, failures 1, errors 0: test_dict_mismatch (codeagent_check.T) ?               ^^"

assertEqual(dict(a=1), dict(z=99))
  -> sanitized reply's trailing fragment: "+ {'z': 99}"
```

The first case's entire "diagnosis" past the test name is a difflib CARET-MARKER line — no exception
type, no key name, no values, nothing connecting it to `b`/`99` at all. The second shows only the
SECOND operand with no indication this is even a failure. Confirmed by reproducing the raw
`unittest.TestResult` text directly in CPython (outside the jail, same test body) — the full formatted
block is:

```
Traceback (most recent call last):
  File "<string>", line 7, in test_x
    self.assertEqual(a, b)
AssertionError: {'a': 1, 'b': 2, 'c': 3} != {'a': 1, 'b': 99, 'c': 3}
- {'a': 1, 'b': 2, 'c': 3}
?               ^

+ {'a': 1, 'b': 99, 'c': 3}
?               ^^

```

`.splitlines()[-1]` on this (after `.rstrip()`) is exactly `?               ^^` — confirming the
mechanism precisely, not just the jail's black-box output.

**Why the gate missed it — the structural reason.** Same proxy-vs-effect class this ledger already
names (`24CODE-P48`/`P51`/`P57`): `G-CODEbg(b)` observes "does the reply carry the counts, the failing
test's name, and a specific single-line message" against a fixture engineered so that message IS a
single line by construction (`assertEqual` on two bare integers). It never asks what the SAME
extraction does when `unittest`'s own failure text is not single-line to begin with — which is the
ORDINARY shape for any test asserting on structured data, not a contrived or hostile one. The gate's
RED-to-GREEN measurement at r80/r81 never drove this code path.

**Reachability — not an edge case, the capability's own ordinary acceptance path.** Comparing a
function's return value against an expected dict/list is one of the most common things a coding agent
writes a test for; this is precisely the scenario `24CODE-P58`'s own row names as "the last gap before
a task completes end to end." A model whose own test fails this way gets back a diagnosis strictly
LESS informative than the pre-D-25 one-size-fits-all sentence for this shape (that sentence at least
said "an error occurred"; this gives an opaque fragment with no error framing at all). Per the
`24CODE-P60` row immediately above this one in `OPEN-FINDINGS.md`, `python.unittest` is the exact check
this tree's own live re-probe showed the model actively reasoning about — in its own words,
mis-attributing one tool failure to the wrong cause — so an uninformative diagnosis on this same path
directly feeds the confusion D-24/D-C14 exist to prevent.

**Not a `docs/01` §8 breach.** No frame, no path, no raw traceback reaches the model in either
measured case — the sanitizer did not leak anything forbidden. This is the opposite failure: the
sanitizer is too aggressive against a body shape it was never measured against, discarding the one
line (the exception line itself) the model actually needs, in favor of an artifact of how `difflib`
happens to format its diff.

**Shape of the fix (property, not code).** The unittest branch's extraction must locate the actual
`{ExceptionType}: {message}` line rather than assuming it is always the literal last line of the
block — e.g. scan from the end for the first line NOT prefixed by a diff marker (`+`, `-`, `?`) and not
blank, or match `^\w+(Error|Exception):` from the end backward. Whichever shape, it must be verified
against at least one non-scalar `assertEqual` fixture (dict or list), not only the scalar one
`G-CODEbg(b)` already covers — and the two sanitizer paths (`_sc_diag`'s generic first-line extraction
vs. the unittest branch's own last-line extraction) are worth reconciling to one mechanism while this
is open, since they currently diverge under one CONTRACT for no stated reason.

## Cleared / corroborated this pass, not reopened

- **D-23/`G-CODEbc`/`G-CODEbd` (pass twenty-one's own finding, now built).** Re-executed the real,
  unmodified `agent.Loop`+`inference.NewOllamaCodeProvider`+`ollamaCodeModel.Turn` chain (disposable
  probe, `services/inference/zz_prover22_probe_test.go`, written/run/deleted) over 40 successive large
  `edit` rounds — 7x the gate's own 6-round fixture, and past `codeMaxSteps=8` by a wide margin to see
  the shape beyond the product's own step bound. Confirmed: request growth is NOT flat (the CONTRACT's
  "O(S) bytes per request" framing is not literal) — each round past the second still adds a small,
  constant ~288 bytes (a short reference string plus a tiny tool-reply JSON, independent of the
  23,000-byte edit payload) — but this is categorically different from pass twenty-one's measured
  ~23.6 KB/round UNBOUNDED growth: at round 40 the request sits at 37,830 bytes, nowhere near the
  pinned 49,152-byte (16,384-token × 3 bytes/token) pre-send ceiling, and reaching that ceiling via
  this residual term alone would take roughly 77 rounds — far past `codeMaxSteps=8`. Also confirmed the
  pre-send refusal and the windowing survive a UTF-8 multi-byte-rune truncation boundary (3000×"漢",
  guaranteed to slice mid-rune at the 4096-byte cap since 4096 is not divisible by 3): no panic, the
  resulting request still marshals to valid JSON (Go's `encoding/json` substitutes the replacement
  character for the split rune — cosmetic, not a crash or corruption of the surrounding structure).
  **Cleared**, with the residual-growth nuance named rather than silently assumed flat.
- **`estimateTranscriptTokens`'s own fixed blind spot, considered and found immaterial.** The pre-send
  estimate (`services/inference/ollama_code.go:170-179`) sums only transcript content and tool-call
  name/args bytes — it does not count the `tools` array (the five registered tools' full JSON schemas
  and descriptions, sent on EVERY request) or the request envelope's other fixed fields. Measured the
  five tools' source-literal schema+description lines directly (`awk` line lengths,
  `services/codeagent/tools.go:87-108`): on the order of 2–2.5 KB total, well under 5% of the
  16,384-token/49,152-byte budget. Real omission, immaterial at the current budget size — named, not
  filed, per this role's "a false finding costs the builder a real cycle."
- **Whether the frozen `contextBudgetByteDivisor=3` bytes/token could UNDER-count real tokens for some
  content (pathological short-token-dense text), letting an estimated-safe request actually overflow
  the real tokenizer's count.** Considered as the single most interesting open question about this
  unit's correctness, but **unreachable-by-prover this pass**: obtaining a real token count needs
  either live network access to a running engine or an offline tokenizer matching gpt-oss's own BPE
  vocabulary, and both were blocked by this session's permission system (`curl` to the local Ollama
  port on loopback required approval that was not available; the repo's only vendored tokenizer,
  `vendor/github.com/sugarme/tokenizer`, is BERT-family and would not be the right vocabulary to trust
  a measurement against). Marked unreachable-by-prover, not cleared — named so a future pass with live
  access can settle it rather than re-deriving this same blocked attempt.

## Tripwires (this pass)

`sh scripts/citations.sh --check` → `violations=0` (`cited=457 resolving=452`, after this pass's own
`OPEN-FINDINGS.md` append). `sh scripts/lineage.sh --check` → `violations=0` (`files=453
json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
`just tripwire` → run in the foreground to completion: **deterministic subset GREEN**, every line
printed its own observed count. Same standing LIVE/unbuilt set as every prior pass on this tree
(`sandbox-denies-network`, `provenance-never-launders` (tier), `zeroize-RUNTIME-trigger`, the three
`provision-*` lines, both `opaccess-*` lines) and the same `seal-persistent POSITIVE round-trip`
LIVE-hardware-only line — unreachable from this sandboxed session, named not assumed clear, not a
regression from pass twenty-one's recording of the same set.

## Probe classes run this pass

(1) orientation — compared units accepted since pass twenty-one (`8b8f7e598..HEAD`) against `git log`,
identifying five accepted units and one still-pending (`24CODE-P60`/`G-CODEbh`, gate left uncommitted —
not falsified, correctly outside this pass's scope until gated). (2) re-executed D-23's fix (pass
twenty-one's own finding) at 7x the gate's own scale and past the product's step bound, measuring real
byte counts rather than reasoning abstractly about the CONTRACT's "O(S)" claim — found the claim
imprecise but the practical risk nil given `codeMaxSteps=8`. (3) read `G-CODEbc`/`G-CODEbd`'s own
stated scope against D-23's actual property, per the charter's proxy-vs-effect framing, before writing
any probe. (4) adversarial UTF-8 boundary test against the real windowing+truncation code, direct
execution, not inferred. (5) for D-25/`G-CODEbg`: read `_sc_diag`'s two divergent extraction
mechanisms side by side, formed the hypothesis that `unittest`'s own multi-line diff rendering would
defeat the `splitlines()[-1]` extraction, reproduced the exact mechanism in plain CPython first (fast,
cheap falsification of the hypothesis before spending a jail run on it), then confirmed the identical
output through the REAL jail via `RunCheck`+`sandbox.NewRunner()` — never a hand-faked stand-in for
what the sandboxed interpreter actually emits. (6) measured the `tools` array's real fixed-overhead
size against the pre-send budget rather than asserting it immaterial from inspection alone. (7)
attempted a live-engine real-tokenizer cross-check of the frozen bytes/token divisor; blocked by the
session's own permission system, recorded as unreachable rather than silently dropped. (8) re-execution
of all four standing integrity tripwires, foregrounded, full output read to completion.

**NOT RUN, gap visible, standing.** Did not re-derive or re-run the eighth conformance audit
(`AUDIT-CONFORM-2026-10-15B-CODE.md`) — auditor-lane work, already done this range, not this role's to
repeat. Did not probe `24CODE-P60`'s still-uncommitted `G-CODEbh` gate or b78's build — not yet
accepted, outside this pass's falsification scope; the reviewer's next round is the gate for it. Did
not attempt the real-tokenizer cross-check beyond the one blocked attempt recorded above. Did not probe
`_sc_diag`'s generic (`python.syntax`/`python.run`) path for an analogous multi-line-message defeat
beyond the single embedded-newline case tested (which passed: `_sc_one_line`'s FIRST-non-empty-line
extraction correctly kept the exception type and first line for a `ValueError` whose message itself
contained an embedded `\n`) — that path's extraction is a different mechanism from the one this finding
breaks and was not exhaustively adversarially probed beyond this one case.
