# gates/provision-owns-its-interpreter — G-POT

**Finding:** `OPEN-FINDINGS.md` → `24PROV-P7` (MED, REVIEWER lane, gate first). Detail in
`AUDIT-FINDINGS-2026-08-13-PROVER137.md`. Recorded gate spec: `REVIEW-r107-accept-24PROV-P6-owns-its-ingestor.md`
§"The next OPEN REVIEWER-lane item".

**Authority:** `docs/00-PRODUCT.md` §1 (the box is a single unit that provisions itself while briefly online),
§5 (the field box has no terminal); `docs/07` §3 (the three provision routes are in scope as full substance).
Do not restate these; they govern.

## The property this unit freezes

**The appliance owns its ingestion INTERPRETER as much as its script.** `24PROV-P6`/`G-POI` made provision
resolve its ingestion *program* from the box's own install location (by embedding), so it no longer depends on
where the daemon stands (CWD). But the extracted `ingest.sh` still resolves the *interpreter* by
`${SCD_PYTHON:-python3}` — a **PATH lookup** — and the appliance's committed config pins neither PATH nor
`SCD_PYTHON` for the launchd daemon domain (measured pass 137: the plist `EnvironmentVariables` and
`Anchors.swift`'s two `launchctl setenv` calls carry neither). This is `G-POI`'s exact structure **one axis
over**: the ambient, unpinned environment is now the PATH instead of the CWD.

On a box whose launchd-domain PATH lacks a working `python3` and where `SCD_PYTHON` is not injected — a
Homebrew-only box (python under `/opt/homebrew/bin`, off the launchd default PATH) or a no-CLT box — provision
spawns the interpreter, gets `exit 127` (`python3: not found`), and returns a **bare 422** whose only content
is the raw shell error. The box that `docs/00` §1 says provisions itself cannot ingest, and the terminal-less
operator (`docs/00` §5) is handed `/bin/bash: line 32: exec: python3: not found` with no named remedy — even
though the escape hatch `SCD_PYTHON` exists and `ingest.sh:14` documents it.

The property frozen here is the finding's **gateable half (P2 / config-differential)**: on a box with no
`python3` on PATH and `SCD_PYTHON` unset, provision must **either** resolve a working interpreter from the
appliance's own config **or** refuse with a message that **NAMES the remedy** (`SCD_PYTHON`) — **not** a bare
`exit 127`. It must not brick silently or illegibly a route `docs/07` §3 calls full substance.

## Why no existing arm and no mutant caught it

`G-POI` and `gates/provision` hold the daemon's PATH constant at the tester's python-bearing PATH — no arm
varies the interpreter-resolution axis, so the arm supplies the box configuration it grades over (pass 122's
law, pointed at the PATH). And a source mutant edits product source; it **cannot reach the launchd-domain
PATH** the supervisor hands the daemon, any more than it could the CWD launchd sets (pass 125's law). The
composition *launchd-domain PATH → `${SCD_PYTHON:-python3}` → interpreter* is graded by nobody. The gate's
whole content is therefore a **configuration differential**: the daemon's `PATH` (and whether `SCD_PYTHON` is
set) is the only axis that varies between the two arms.

## Gates (executable, `//go:build gate && livegate`)

Both arms boot the SAME binary from the SAME working directory (repo root) and POST the SAME valid corpus. The
ONLY axis that varies is the daemon's environment: the finding arm gets a PATH mirror that contains the full
system toolchain **minus every `python*`** (so the ONLY missing tool is the interpreter — any other failure
would be a different, wrong-reason RED) and has `SCD_PYTHON` stripped; the control gets the tester's real
python-bearing environment.

Livegate: the control ingests a real corpus through the resident embedder (nomic-embed via Ollama), exactly as
`gates/provision` / `G-POI` do. The finding arm does not need the embedder to go RED at HEAD (it fails at
interpreter resolution, before any embedding), but both arms live in one livegate file so the control's green
is produced on the same box, same run, same binary.

- **`TestGPOTa_NoPythonBoxResolvesOrNamesTheRemedy`** — THE FINDING (`24PROV-P7`). Boots scd with a PATH that
  has no `python3` and `SCD_PYTHON` unset (the Homebrew-only / no-CLT field box), supplies
  `--provision-staging-dir` (so the UNARMED leg is not what fails), POSTs a valid corpus.
  **PASS iff EITHER** the corpus ingests (200 + staging chunks > 0 — a working interpreter was resolved from
  the appliance's own config) **OR** the response is a refusal whose operator-visible body **names the remedy**
  (contains `SCD_PYTHON`, case-insensitive). **RED at HEAD:** a bare 422 carrying `python3: not found` and no
  `SCD_PYTHON` — the terminal-less operator cannot act on it.
- **`TestGPOTb_PythonPresentBoxIngests_control`** — THE SECOND HALF. Same binary, same corpus, the tester's
  real python-bearing PATH. **Must ingest (200 + chunks > 0)** — proves G-POT-a's RED is caused by the missing
  interpreter, not by a broken corpus/pipeline/embedder. GREEN at HEAD and after the fix. (Needs the resident
  embedder — this is why the file is livegate.)

## Status at authoring (gate-first, RED-by-run over EXISTING code)

Unlike a frontier unit whose implementation does not yet exist, the provision route and `ingest.sh` are
already shipped, so this gate compiles and runs at HEAD. Authored RED-by-run: **G-POT-a RED at HEAD**
(bare 127 → 422, no remedy), **G-POT-b GREEN** (control ingests). Verbatim result in the accompanying
`REVIEW-*.md`. No implementation was read to author it — the assertion is entirely black-box over the HTTP
response and the staging chunk count. (`scripts/ingest.sh`'s interpreter branch was NOT read; per the recorded
spec, authoring it black-box is what keeps the gate from learning the code's shape.)

## Owed at acceptance — the certifying mutant(s)

Two mutants are owed once the fix exists (none owed now — the defect is live at authoring, so G-POT-a is RED at
HEAD with no mutant; the mutant is owed only once the fix makes the arm a positive guard, the r97 law):

1. **Finding arm (named by the finding):** drop the interpreter-pin / preflight the fix introduces → G-POT-a
   goes RED again (bare 127 / no remedy) while G-POT-b stays GREEN.
2. **Control arm (the r107 `--verify-coverage` lesson — a control that cannot fail is a flagged failure mode;
   every top-level Test fn needs a covering mutant):** force the ingest to fail for the control too (e.g. break
   the embedded extraction, as `G-POI`'s `g-poi-b` mutant does) → G-POT-b's `200 + chunks > 0` assertion reds,
   proving it is a live assertion and not a rubber stamp. **Run `--verify-coverage`, not just `--apply-all`.**

## Legs deliberately NOT covered here (recorded, not buried)

- **The `Anchors.swift` interpreter-pin (finding P1):** injecting `SCD_PYTHON` (the box's provisioned
  interpreter) into the launchd user domain is a packaging / Swift-side property that spans **beyond the Go
  gate harness** — there is no launchd domain or `Anchors.swift` execution in a `go test`. This is a distinct
  follow-on, exactly like `G-POI`'s UNARMED leg. This gate's green does **not** attest it; it attests only that
  provision itself resolves a working interpreter or refuses legibly with a named remedy.
- This gate takes no position on WHICH acceptable shape the builder chooses (pin a resolvable interpreter, or
  preflight-and-name-the-remedy); it accepts either. If the builder lands only the Swift-side pin (P1), the
  Go-gateable behaviour that greens G-POT-a is the preflight-with-remedy (P2) — the finding splits these
  exactly this way.

## Change log (docs/06 §3)

- **2026-08-13 — authored (reviewer, gate-first).** New unit, RED-by-run at HEAD over existing code. No
  product change; no implementation read. Mutants owed at acceptance per the section above.
- **2026-08-13 — ACCEPTED (reviewer r109).** Builder built the P2 preflight (`6eb321ed`, refined by
  `24PROV-P8` remedy 2 `4bf3ef2f`). Both owed mutants written and RED on the box (`--apply-live`), each GREEN
  before its mutation: **(1)** `g-pot-a-drop-the-interpreter-preflight` deletes the whole preflight block →
  `TestGPOTa` RED (bare 422 `python3: not found`, no `SCD_PYTHON` — the exact pre-fix defect) while
  `TestGPOTb` stays GREEN; **(2)** `g-pot-b-preflight-false-refuses-a-good-box` forces the probe to exit
  non-zero → `TestGPOTb` RED (500 `tried /opt/homebrew/bin/python3: exit status 1`, proving the control is a
  live assertion, not a rubber stamp) while `TestGPOTa` is unaffected (it refuses at resolution, before the
  probe). `--verify-coverage` GREEN (both top-level Test fns covered). Gate test unchanged. Mutants run on a
  clean tree; a re-run after any tracked-file edit (this change-log included) requires committing first —
  the mutant diff-guards false-rot on a dirty tree (r107 lesson).
