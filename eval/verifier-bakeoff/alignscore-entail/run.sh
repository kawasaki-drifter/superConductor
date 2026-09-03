#!/bin/bash
# 24RETR-P4 Phase 1 Step 3a wiring: wrapper so scd's real entail.Client (which always execs its bin with
# --ort-lib/--model/--tokenizer flags, cmd/scd/entail_pins.go) can spawn the AlignScore Python server
# unmodified -- no Go-side protocol change needed. The three flags are accepted and discarded: AlignScore
# loads its own checkpoint path internally (alignscore_entail_server.py's CKPT_PATH), it does not take an
# ONNX runtime/model/tokenizer triple the way the incumbent does.
#
# Point SC_ENTAIL_CHALLENGER_BIN at this script; SC_ENTAIL_CHALLENGER_ORT_LIB/_MODEL/_TOKENIZER at any
# three readable regular files (their content is hashed for entail.Pinned's boot-time digest check but
# otherwise unused -- see cmd/scd/main.go's activateEntail).
exec /Users/dave/sc-verifier-bakeoff/venv-alignscore/bin/python3 \
  "$(dirname "$0")/alignscore_entail_server.py"
