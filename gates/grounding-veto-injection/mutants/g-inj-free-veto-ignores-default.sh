#!/usr/bin/env sh
# MUTANT (G-INJ): the free ChunkBacksClaim ignores the injected defaultVeto and always builds a fresh lexical
# veto — so UseEntailer becomes inert and the product ships lexical in production. G-INJ must red.
set -eu
f=api/grounding/support.go
grep -q "return defaultVeto.ChunkBacksClaim(context.Background(), chunkText, claim)" "${f}" || { echo "g-inj: anchor not found" >&2; exit 1; }
perl -0pi -e 's/return defaultVeto\.ChunkBacksClaim\(context\.Background\(\), chunkText, claim\)/return NewLexicalVeto().ChunkBacksClaim(context.Background(), chunkText, claim)/' "${f}"
grep -q "return NewLexicalVeto().ChunkBacksClaim(context.Background(), chunkText, claim)" "${f}" || { echo "g-inj: did not apply" >&2; exit 1; }
exit 0
