#!/usr/bin/env bash
# provision-rerank.sh — pins the retrieval funnel's interim cross-encoder reranker's four artifacts BY
# CONTENT into an EXISTING signed loadout. docs/design/reranker-serving.md; the schema is
# services/inference.RerankArtifacts.
#
#   provision-rerank.sh <rerank_dir> <loadout_in.json> > <loadout_out.json>
#
#   rerank_dir    the directory holding scd-rerank, libonnxruntime*.dylib, rerank.onnx and tokenizer.json
#   loadout_in.json  an existing loadout document (from provision-loadout.sh / provision-entail.sh /
#                    provision-docling.sh, or a bare `{"entries":[...]}`)
#
# Modelled on provision-docling.sh's shape (merge ONE block into an existing document), not
# provision-entail.sh's (build the whole document from provision-loadout.sh) — this script does not know
# or care whether the models half has already been written; it only adds `rerank`, and refuses if the
# document already carries one, exactly as provision-docling.sh refuses to overwrite `pdf_extraction`.
#
# EVERY PATH MUST BE A REGULAR FILE — scd opens these with O_NOFOLLOW (core/artefact.OpenRegularNoFollow),
# so a symlink fails at activation and the funnel silently serves unreranked. A package manager's
# versioned dylib is usually such a link; copy the real file into <rerank_dir> rather than linking it.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: provision-rerank.sh <rerank_dir> <loadout_in.json> > <loadout_out.json>" >&2
  exit 2
fi

dir="$1"
loadout_in="$2"

if [ ! -d "${dir}" ]; then
  echo "provision-rerank.sh: ${dir} is not a directory" >&2
  exit 2
fi
if [ ! -f "${loadout_in}" ]; then
  echo "provision-rerank.sh: ${loadout_in} does not exist" >&2
  exit 2
fi

# The dylib carries its version in its name, so it is globbed rather than named — but exactly one must
# match, same rule provision-entail.sh applies for the identical reason.
ort=""
for c in "${dir}"/libonnxruntime*.dylib; do
  if [ -e "${c}" ]; then
    if [ -n "${ort}" ]; then
      echo "provision-rerank.sh: more than one libonnxruntime*.dylib in ${dir} — remove the spare" >&2
      exit 2
    fi
    ort="${c}"
  fi
done
if [ -z "${ort}" ]; then
  echo "provision-rerank.sh: no libonnxruntime*.dylib in ${dir}" >&2
  exit 2
fi

bin="${dir}/scd-rerank"
model="${dir}/rerank.onnx"
tokenizer="${dir}/tokenizer.json"

digest_of() {
  p="$1"
  if [ -L "${p}" ]; then
    echo "provision-rerank.sh: ${p} is a SYMLINK — scd opens these O_NOFOLLOW and would serve unreranked at boot; copy the real file" >&2
    exit 2
  fi
  if [ ! -f "${p}" ]; then
    echo "provision-rerank.sh: ${p} is missing or not a regular file" >&2
    exit 2
  fi
  shasum -a 256 "${p}" | awk '{print $1}'
}

bin_d=$(digest_of "${bin}")
ort_d=$(digest_of "${ort}")
model_d=$(digest_of "${model}")
tok_d=$(digest_of "${tokenizer}")

# THE BLOCK IS JOINED BY A JSON PARSER, NOT TEXT SURGERY — provision-entail.sh's lesson (a `sed '$ d'` +
# bare comma once dropped the sibling block's own final line).
python3 - "${loadout_in}" "${bin}" "${bin_d}" "${ort}" "${ort_d}" "${model}" "${model_d}" "${tokenizer}" "${tok_d}" <<'PY'
import json, sys
loadout_path, b, bd, o, od, m, md, t, td = sys.argv[1:10]
with open(loadout_path) as f:
    doc = json.load(f)
if "rerank" in doc:
    sys.exit("provision-rerank.sh: the loadout already carries a `rerank` block — refusing to overwrite it")
doc["rerank"] = {
    "bin":       {"path": b, "sha256": bd},
    "ort_lib":   {"path": o, "sha256": od},
    "model":     {"path": m, "sha256": md},
    "tokenizer": {"path": t, "sha256": td},
}
print(json.dumps(doc, indent=2))
PY
