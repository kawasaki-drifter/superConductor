# VERIFY-REPORT — SPILL/STAGE re-measurement (prover appends; operator adjudicates closes)

Each entry: a finding re-measured against HEAD. STALE-FIXED → operator closes it in OPEN-FINDINGS.md.
REPRODUCIBLE → stays a real open finding. BLOCKED → needs a live box / harness; operator decides.

## 24SPILL-P5 — STALE-FIXED
Wall (core/opaque) v2 closure. Re-measured 0 leaks across all 7 v1 routes (struct{r Ref} %v/%+v/%#v, nested,
ptr, []hidden, errwrap); gates/opaque implements the {verb}×{container}×{exported,UNEXPORTED} matrix, green.
Closed by operator (commit 761c644f6).

## 24SPILL-P43 — STALE-FIXED
withheldEngineWords seam now on every call site (store.go:196/245/465/612/741, sealed_open.go:148/389, etc.);
P46's own text confirms "P43 CLOSED THE SEAM'S CALL-SITE AXIS." Closed by operator (commit 70e7dc82d).

## 24SPILL-P17 — STALE-FIXED
Sixth egress (ollama ls, vendored binary) no longer invoked; run.sh replaces it with a pinned curl to
/api/tags. Closed by operator (commit 3292b9895).

## 24SPILL-P46 — REPRODUCIBLE
SQLite sentence-axis: withheldEngineWords' discriminator is strings.Contains over 4 image-refusal sentences;
every other engine sentence walks through all call sites. Live frontier. Fix: withhold by engine-error TYPE.

## 24SPILL-P47 — REPRODUCIBLE
Instance of P46: OpenSealed's boot corruption sentence ("database disk image is malformed") is not one of the
4 sampled sentences, so it leaks despite being on the seam. Fixes with P46.
