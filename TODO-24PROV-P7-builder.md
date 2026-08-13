# TODO — 24PROV-P7 / G-POT (the appliance owns its interpreter)

Gate: `gates/provision-owns-its-interpreter` (G-POT), authored RED-by-run at HEAD by r108.
Livegate (`gate && livegate`): needs Ollama + python. Both present on this box.

## The property
Provision must, on a box with no `python3` on PATH and `SCD_PYTHON` unset, EITHER resolve a
working interpreter from the appliance's own config (ingest) OR refuse with a message that
**names the remedy `SCD_PYTHON`** — not a bare `exit 127` / "python3: not found".

Gate accepts either P1 (Swift/launchd interpreter-pin — beyond the Go harness) or P2
(Go preflight-with-remedy). I build P2 — the Go-gateable half.

## Plan
1. [x] Read gate + CONTRACT + provision_ingest.go + ingest.sh + ingestor_bundle.go
2. [x] Verify RED at HEAD: G-POT-a FAIL (422 "python3: not found", no remedy), G-POT-b GREEN
3. [x] Fix: preflight the interpreter in provision_ingest.go BEFORE spawning ingest.sh —
       resolve `${SCD_PYTHON:-python3}` (as ingest.sh:27), RUN it (`-c pass`, catches both
       absent AND broken no-CLT stub), refuse 500 with a body naming SCD_PYTHON on failure.
4. [x] Verify GREEN: both arms pass. G-POT-a legible-refusal (500, names SCD_PYTHON); G-POT-b ingests.
       No regression: G-POI, gates/provision, gates/provision-reopen all green.
5. [x] REPORT-24PROV-P7-builder.md written.

## HOLES
- P1 (`Anchors.swift` injects SCD_PYTHON into launchd domain) is packaging/Swift, beyond the Go
  gate — recorded, NOT built (mirrors G-POI's UNARMED leg). Gate green does not attest it.
- Go preflight duplicates ingest.sh:27's `${SCD_PYTHON:-python3}` default — coupled, documented at
  the seam.
