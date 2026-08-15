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

## HOLES

*(filled as found; this is the highest-value thing this pass produces)*

- **H1 — `G0.9` has not been asked the same question, and this unit cannot ask it.** The census's own header
  claims its recogniser is *identical to `G0.9`'s*. `G0.9` is in `gates/` and is not mine. Contract §6
  defers the two-extractor differential with a stated reason, so after F1 the census and the control may
  differ at column 1 and **the header's sentence would be false in the direction the header forbids** (the
  census is supposed to be the STRICTER of the two — if `G0.9` still refuses column 1, the census is now
  stricter, which is the permitted direction, but it is a *widening* of the divergence the header denies
  exists at all). To be measured, not assumed, and reported either way.
