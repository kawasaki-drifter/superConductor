# TODO — `24TRIP-P21` / `G-CPB` (builder)

**Unit:** `gates/citation-position` — gated at r135, RED at HEAD (`55dcfc52`).
**Under exam:** `scripts/citations.sh` (the census). **Nothing in `gates/` is mine to touch.**

**The property (contract §1):** a citation is recognised by its BYTES AND ITS NEIGHBOURS, never by its
OFFSET IN THE LINE; an ABSENT neighbour is the same answer as a space, on both sides.

---

## 0. RED AT HEAD — reproduced by run, before any edit

```
$ go test -tags gate -count=1 ./gates/citation-position/    → FAIL, 6 leaf assertions RED
  G-CPB-a  TheVerdictDoesNotDependOnTheCitationsOffset
  G-CPB-b  undeclared at the first byte of a line is refused, at its own line
  G-CPB-b  undeclared at the first byte of the FIRST line is refused
  G-CPB-c  ADMIT — preceded by nothing at all — the first byte of the line
  G-CPB-e  the SECOND, undeclared citation is at column 1
  G-CPB-f  exactly 20 distinct ids, all at column 1, is enough to answer
```

`G-CPB-d` green (uncertified — the reviewer's mutants 2 and 4 are what make it evidence).

## 1. DIAGNOSIS — measured, not read off the finding's line numbers

The census's leading-boundary test reads the byte before the match. At the first byte of a line there is no
such byte, and the expression that asks for it is `substr(line, start - 1, 1)` with `start == 1`, i.e.
`substr(line, 0, 1)`.

**Measured on this host's `awk` (`awk version 20200816`):**

```
$ echo x | awk '{ s="ABC"; printf "[%s]\n", substr(s,0,1) }'   → [A]
$ echo x | awk '{ s="ABC"; printf "[%s]\n", substr(s,-1,1) }'  → [A]
```

So the "preceding byte" comes back as **the id's own first byte** — `2`, a word character — and the token is
refused. This is not a missing case; it is a case answered by the wrong byte. **The token is judged against
itself.**

**The trailing side is right today by a different accident:** `substr(line, start+RLENGTH, 1)` past the end
of the string returns `""`, and `wordchar("")` already returns 0. That is why `G-CPB-d` is green and why it
needs mutants rather than a fix.

**Scope check — is this the only site?** The `p - 1` / `start - 1` shape appears once in the script, in the
id extractor. `readdecl` indexes forward only (`substr(rest,1,1)`), never behind. To be re-verified by grep
before the fix is called complete.

## 2. THE FIX — one item, and it may not be wider than the defect

**F1 — an absent leading neighbour is not a word character.** Ask for the preceding byte only when there
IS one; when `start == 1`, the neighbour is the empty string, which `wordchar` already answers correctly.

**What F1 must NOT do, each a real defect someone could ship (contract §5):**

- it must not delete or weaken the boundary check — that is the cheapest green and it makes every version
  string and every date a citation (`G-CPB-c` refuse column exists to catch it);
- it must not special-case *reporting* while leaving *counting* unfixed — the fix belongs in the extractor,
  so the floor sees the same sites the violation list does (`G-CPB-f` mutant 7's shape);
- it must not touch the trailing side, which is already correct;
- **no new flag, no new output field, no new mode** (contract §3).

## 3. ORDER OF WORK

1. ~~Reproduce RED at HEAD, whole package.~~ **DONE** — §0.
2. ~~Diagnose by measurement, not by the row's line numbers.~~ **DONE** — §1.
3. **F1.** Then: prove the fix bites the way it is supposed to, in BOTH directions, before trusting green —
   a hand-run before/after on a constructed tree, plus the deliberate wrong fix (delete the boundary check)
   to confirm `G-CPB-c`'s refuse column reds it.
4. `go test -tags gate -count=1 ./gates/citation-position/` → green.
5. **The whole-tree check r133's law demands, over the LIVE tree, BEFORE claiming done:**
   `sh scripts/citations.sh --check` must stay `violations=0` exit 0. The reviewer measured the standing
   corpus at 36 column-1 lines / 26 distinct ids, all with rows — so the fix should add no violation. **Do
   not carry that number: re-derive it after the fix, because the fix is what changes which sites exist.**
6. `go test -tags gate -count=1 ./gates/citation-routing/` — the sibling that shares this recogniser. Its
   12 arms are accepted; the fix must not red one.
7. `go test -tags gate -count=1 ./gates/D0/` — whole package, six minutes, per `REPORT-g07-clear` HOLE 4 and
   r135 §1. `G0.9` reads the same citation shape and the tripwire's verdict depends on the census.
8. `just tripwire` — green, exit 0.
9. Commit. Then `REPORT-24TRIP-P21-builder.md`.

## 4. DONE — `46eae093`, and every step of §3 run

All six arms green (36 subtests, 42 assertions, 0 FAIL). `gates/citation-routing` ok, `gates/D0` ok (whole
package, 356s), `just citations` exit 0, `just tripwire` GREEN, live tree `violations=0` with 36 column-1
lines / 26 distinct ids re-derived independently. `gates/` untouched. **Full account, with the commands and
the holes, in `REPORT-24TRIP-P21-builder.md`.**

## HOLES

*(the report carries these in full — H1..H6. Summarised here because this file is the memory.)*

- **H1 — the census/`G0.9` divergence CLOSES rather than widens.** Measured on `G0.9`'s actual pattern:
  Go's `\b` admits a token at the start of a string and refuses both word-character cases, so the two
  extractors now give the same five answers. **The header's *"identical to `G0.9`'s"* is still a claim no
  check tests** (contract §6 defers the differential); it is simply true in one more place now. The symlink
  half of the same sentence is untouched.
- **H2 — the awk program is one single-quoted shell word and nothing checks it.** One apostrophe, even in a
  comment, turns the census into shell. I did it to myself on the first draft. The convention was held in
  the previous author's head and written nowhere; I added it as a comment, which is not a check, and the
  check would live in `gates/`. **Mitigating and measured: it exits 2, prints no summary, and the tripwire
  seam reds on `cit -ne 0`.**
- **H3 — the fix removes a dependence on undefined behaviour** (`substr` with `m < 1`), which lowers rather
  than raises the priority of contract §6's portability revival condition.
- **H4 — I built a fake control and the census caught it** (`--root` omitted → `CANNOT ANSWER`, not a silent
  clean diff). Evidence that `24TRIP-P20`'s anti-vacuity design works — from the same mechanism whose other
  floor `G-CPB-f` just proved blind.
- **H5 — the defect was unobservable in EVERY per-round target**, including the live census in both
  directions: pre-fix and post-fix answer byte-identically over the live tree. Reachable only by a
  constructed tree. A fresh instance of `24GATE-P1` arriving while `REVIEW-r135` §7 item 6 is still open.
- **H6 — `G-CPB-d` is green and I did not make it so.** The trailing half stays as uncertified as the
  leading half was when the finding was filed, until contract §5 mutants 2 and 4 are run.
