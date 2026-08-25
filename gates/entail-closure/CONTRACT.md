# gates/entail-closure — CONTRACT

**Unit:** the NLI runner's dependency closure. **Subject:** `cmd/scd-entail`.
**Finding:** `24ENTAIL-P3`. **Authority:** docs/00 §1 · docs/05 §4.

## 1. The property

`cmd/scd-entail`'s transitive dependency closure contains no HTTP client.

Not "makes no request" — **cannot make one**. `docs/00 §1`'s air-gap is a claim that the appliance
*cannot* speak, not that it chooses not to, and a binary linking an HTTP client has broken that
before any packet moves.

## 2. What this unit is holding up

`gates/remote-host`'s `declaredNonOutboundSeams` declares
`services/entail/client.go:c.bin.Path` not-outbound-capable. That declaration rests on a claim about
the **program** — that it has nothing to speak with. Nothing else keeps that claim true.

## 3. Why it needed a gate

`24ENTAIL-P3`: the claim was **false for nine days and nothing failed**. `cmd/scd-entail` linked
`net/http` through `github.com/sugarme/tokenizer`, whose root package imported it for HuggingFace
download helpers the appliance never calls. The runner classified correctly and made no request the
entire time, because the defect was in what it **could** do.

That asymmetry is the argument for gating it. An outbound call that *happens* is loud — something
routes it, something can log it, `G-RH-a` censuses the client surface. An outbound capability that
merely *exists* is silent: it costs nothing, breaks nothing, and waits.

`bc45beadf` vendored the dependency and deleted its one HTTP-importing file. The next dependency
added to the runner can restore one silently.

## 4. The arms

| arm | asserts | inconclusive when |
|---|---|---|
| **G-ECL-a** | no forbidden package in `cmd/scd-entail`'s closure | `go list -deps` returns fewer than 20 packages — a toolchain failure, not a clean closure |
| **G-ECL-b** | the same discriminator DOES catch `cmd/scd`, which serves HTTP | — |

**G-ECL-b exists because G-ECL-a's green is otherwise unfalsifiable.** "No forbidden package was
found" is equally true of an empty `forbidden` map, a closure lookup returning nothing, and a
comparison that never matches. Pointing the same machinery at a package that certainly links an HTTP
client is what makes the first arm's silence mean something.

## 5. What the forbidden list does and does not name

`net/http` and its client-bearing siblings. **`net` and `net/url` are deliberately absent:**
`net/url` is string parsing with no socket, and `net` can arrive through DNS or unix-socket code that
speaks to nothing remote. The claim being defended is about HTTP capability, and a gate that failed
for reasons the declaration does not rest on would be pinning more than the property.

The list is also not a mechanism pin. The vendoring, the tokenizer library and the current dependency
set may all be replaced freely; a replacement that brings no HTTP client passes on its merits (r47).

## 6. Certifying mutant

`mutants/gecl-a-relink-http.sh` adds an unused `net/http` import to a vendored package the runner
already depends on — a **link, not a call**, which is the shape 24ENTAIL-P3 actually shipped in.

The mutant verifies its own reach: it fails loudly if `net/http` does not appear in
`go list -deps ./cmd/scd-entail` afterwards, so a mutation that failed to change what the linker sees
is reported rather than being mistaken for a gate that held.

Measured: **G-ECL-a RED**, **G-ECL-b GREEN** (its subject is untouched), clean revert.

## 7. Change log

| # | date | change | consequence |
|---|---|---|---|
| 1 | 2026-08-25 | Unit created with G-ECL-a/b and its certifying mutant, after `24ENTAIL-P3` was closed by removing the dependency. Fixes in place the property the seam declaration in `gates/remote-host` rests on. | **OPEN-FINDINGS `24ENTAIL-P3`** residual discharged. |
