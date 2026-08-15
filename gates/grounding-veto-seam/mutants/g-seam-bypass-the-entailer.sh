#!/usr/bin/env sh
# MUTANT (G-SEAM): sentenceBacks bypasses the injected Entailer and calls the lexical logic directly. The
# seam stops being load-bearing — a Neutral Entailer no longer refuses — which is the EXACT regression U1
# exists to prevent (a "simplification" that routes around the injection point). G-SEAM must red.
set -eu
f=api/grounding/support.go
before='	lab, prob, err := v.Entailer.Entails(ctx, chunkText, claim)
	if err != nil {
		return false
	}
	return lab == LabelEntailment && prob >= v.Threshold'
grep -qF "${before}" "${f}" || { echo "g-seam-bypass: anchor not found in ${f}" >&2; exit 1; }
perl -0pi -e 'BEGIN{$b=q{	lab, prob, err := v.Entailer.Entails(ctx, chunkText, claim)
	if err != nil {
		return false
	}
	return lab == LabelEntailment && prob >= v.Threshold}; $a=q{	_ = ctx
	return sentenceBacksClaim(chunkText, claim) // MUTANT g-seam-bypass}} s/\Q$b\E/$a/' "${f}"
grep -qF "${before}" "${f}" && { echo "g-seam-bypass: mutation did not apply" >&2; exit 1; }
exit 0
