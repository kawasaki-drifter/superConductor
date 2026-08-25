# gates/citation-store — CONTRACT

**Unit:** the store tag on a citation. **Subject:** `knowledge.Chunk.Store` and its setters in `cmd/scd`.
**Authority:** docs/00 §6 (2026-08-25, the two-store decision) · docs/07 `citation_stores`.

## 1. The property

Every chunk that can become a citation names the store it came from, using one of two named
constants, and those constants are distinct and non-empty.

## 2. What it is holding up

The appliance serves two corpora: the operator's mission corpus and its own shipped documentation.
They are **separate stores precisely so that a claim about the appliance and a claim about the
mission stay distinguishable at the citation** — the operator must always be able to tell "the
appliance says this about itself" from "your corpus says this".

That entire distinction is carried by one string.

## 3. Why it is fragile

`Chunk.Store` is **not set by the store**. It is set post-hoc by the retrieval caller —
`store.go`: *"populated by the Go RETRIEVAL CALLER (cmd/scd) after Retrieve/Query returns, one store
at a time, and is empty ("") for any caller that has not opted in"*.

**The zero value is the untagged value.** A retrieval path that forgets to tag does not fail, does
not warn, and does not look different: its chunks ground normally and cite normally with their
origin silently absent.

**The downstream is honest, which is exactly why it cannot catch this.** `toWireClaims` omits
`citation_stores` for an id it has no tag for, rather than guessing — correct, and it means an
untagged chunk produces a citation with *no* provenance instead of a wrong one. Nothing errors. A
reader who assumes untagged means mission gets it wrong in the one direction the split exists to
prevent.

So the property is fixed **upstream, at the retrieval seam**.

## 4. Why a source census

The risk is a site that **does not exist yet** — a third store, a new retrieval path, a second
`/v1/library`-shaped reader. No behavioural test can fail for code nobody has written. Same argument
`gates/remote-host` records for its own census.

## 5. The arms

| arm | asserts | inconclusive when |
|---|---|---|
| **G-CST-a** | every `.Store` assignment in `cmd/scd` uses `storeMission`/`storeAppliance` | fewer than 2 assignments found — the AST walk is broken, and its silence would read as a clean census |
| **G-CST-b** | the two constants are distinct, non-empty, and are the values the wire promises | either constant cannot be read from source |

**G-CST-b guards the collapse case.** If either constant were ever `""`, chunks from that store would
tag "successfully", ground normally, and reach a wire function that omits an empty tag exactly as it
omits a missing one — every citation from that corpus would silently stop naming its origin, with
nothing failing anywhere.

## 6. What is deliberately NOT fixed

Which store a given chunk belongs to; the retrieval budget split; the wire field's name; the number
of stores. Only: a citable chunk carries an origin, and that origin is one the product recognises.

## 7. Certifying mutant

`mutants/gcst-a-bare-literal-tag.sh` tags the self-knowledge half with a bare `"self"` instead of the
constant — the drift in its most plausible shape: someone adds a path, types the value rather than
importing the constant, and picks a reasonable synonym. Nothing else fails, and the wire now carries
three names for two corpora.

Measured: **G-CST-a RED**, **G-CST-b GREEN** (the constants are untouched, so the mutant exercises
the use-the-constant axis alone), clean revert.

## 8. Change log

| # | date | change | consequence |
|---|---|---|---|
| 1 | 2026-08-25 | Unit created with G-CST-a/b and its certifying mutant, discharging the gate owed by the self-knowledge corpus arc. | docs/00 §6's two-store citation property fixed in place. |
