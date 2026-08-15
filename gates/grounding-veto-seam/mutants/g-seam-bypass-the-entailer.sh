#!/usr/bin/env sh
# MUTANT (G-SEAM): sentenceBacks bypasses the injected Entailer and calls the lexical logic directly. The
# seam stops being load-bearing — a Neutral Entailer no longer refuses — which is the EXACT regression U1
# exists to prevent. G-SEAM must red.
set -eu
f=api/grounding/support.go
grep -q "v.Entailer.Entails(ctx, chunkText, claim)" "${f}" || { echo "g-seam-bypass: anchor not found in ${f}" >&2; exit 1; }
perl -0pi -e 's/lab, prob, err := v\.Entailer\.Entails\(ctx, chunkText, claim\).*?return lab == LabelEntailment && prob >= v\.Threshold/_ = ctx\n\treturn sentenceBacksClaim(chunkText, claim) \/\/ MUTANT g-seam-bypass/s' "${f}"
grep -q "MUTANT g-seam-bypass" "${f}" || { echo "g-seam-bypass: mutation did not apply" >&2; exit 1; }
exit 0
