#!/usr/bin/env bash
# provision-docling.sh — the operator step that pins the Docling PDF-extraction payload BY CONTENT into the
# signed loadout, alongside the weights and (if present) the entail block. 24INGEST-P6.
#
#   provision-docling.sh <payload_root> <loadout_in.json> > loadout_out.json
#
#   payload_root   the directory holding the self-contained Docling payload: python/ (a standalone CPython
#                  build), venv/ (docling + torch + onnxruntime, installed with --link-mode copy so nothing
#                  is a symlink out of this tree), and models/ (docling-tools' own `models download`
#                  output — layout, tableformer, rapidocr). Built by build-docling-payload.sh.
#   loadout_in.json  an existing loadout document (from provision-loadout.sh / provision-entail.sh, or a
#                    bare `{"entries":[...]}`). This script ADDS a `pdf_extraction` block; it does not
#                    generate the models half, the same division provision-entail.sh makes.
#
# WHY A MANIFEST DIGEST, NOT FOUR NAMED FILES LIKE entail.Pinned. The entail artifacts are four files; this
# payload is ~1.9 GB across ~34,000 files (a whole Python runtime plus its model weights) — naming each
# individually would make the loadout itself multi-megabyte and unreadable. Instead this reuses the OTHER
# pinning shape already in this document: LoadoutEntry.Digest is "the sha256 of the MANIFEST file bytes — a
# Merkle root over every blob digest" (services/inference/loadout.go). Here the manifest lists every file
# under payload_root with its own sha256 (the standard `shasum -a 256` format, so `shasum -c manifest.sha256`
# from payload_root independently verifies it by hand), and the loadout pins the sha256 OF THAT MANIFEST.
# Tampering with any one file changes that file's line, which changes the manifest bytes, which changes the
# pinned digest — exactly the same causal chain as the Ollama manifest, extended to a directory this large
# rather than inventing a second scheme (24INGEST-P6 acceptance).
#
# THE PAYLOAD MUST BE SELF-CONTAINED, and that is a REQUIREMENT this script checks, not an accident of the
# build. A uv venv's default `bin/python3.11` is a symlink to python outside the venv (uv's shared managed
# install under ~/.local/share/uv) — pin THAT tree instead of this one and the appliance verifies bytes it
# does not control. build-docling-payload.sh installs a standalone interpreter INTO payload_root/python and
# points the venv at it with --link-mode copy, so every byte the runtime touches lives under payload_root.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: provision-docling.sh <payload_root> <loadout_in.json> > loadout_out.json" >&2
  exit 2
fi

payload_root="$1"
loadout_in="$2"

if [ ! -d "${payload_root}" ]; then
  echo "provision-docling.sh: ${payload_root} is not a directory" >&2
  exit 2
fi
for sub in python venv models; do
  if [ ! -d "${payload_root}/${sub}" ]; then
    echo "provision-docling.sh: ${payload_root}/${sub} is missing — run build-docling-payload.sh first" >&2
    exit 2
  fi
done
if [ ! -f "${loadout_in}" ]; then
  echo "provision-docling.sh: ${loadout_in} does not exist" >&2
  exit 2
fi

# Refuse a payload that is not self-contained BEFORE spending minutes hashing it: the venv's own interpreter
# symlink must resolve to a path INSIDE payload_root, never to a shared install this document cannot pin.
py_link="${payload_root}/venv/bin/python3.11"
if [ ! -e "${py_link}" ]; then
  echo "provision-docling.sh: ${py_link} does not exist" >&2
  exit 2
fi
resolved=$(python3 -c "import os,sys; print(os.path.realpath(sys.argv[1]))" "${py_link}")
case "${resolved}" in
  "${payload_root}"/*) ;;
  *)
    echo "provision-docling.sh: ${py_link} resolves to ${resolved}, OUTSIDE ${payload_root} — this venv" >&2
    echo "  depends on a shared interpreter install this loadout cannot pin. Rebuild with" >&2
    echo "  build-docling-payload.sh, which installs a standalone interpreter INTO payload_root." >&2
    exit 2
  ;;
esac

echo "provision-docling.sh: hashing ${payload_root} (this takes a few seconds per GB)..." >&2

# The manifest: one `shasum -a 256`-format line per regular file under payload_root, sorted, paths relative
# to payload_root, EXCLUDING manifest.sha256 itself (a file cannot attest its own bytes). Symlinks are
# excluded by `find -type f`, which does not follow them into this list — the self-containment check above
# is what makes that safe (nothing load-bearing is a symlink), and Go's verifier (cmd/scd/docling_pins.go)
# additionally refuses to open a symlink at verify time (O_NOFOLLOW) should one appear later.
manifest="${payload_root}/manifest.sha256"
rm -f "${manifest}"
# The temp file MUST live OUTSIDE payload_root: `find` scans payload_root, so a temp file written inside it
# (payload_root/manifest.sha256.tmp) is itself a file `find` would discover mid-write, and excluding it by
# name would only invite the next differently-named temp file to repeat the bug.
tmp=$(mktemp)
trap 'rm -f "${tmp}"' EXIT
( cd "${payload_root}" && find . -type f ! -name manifest.sha256 -print0 \
    | LC_ALL=C sort -z \
    | xargs -0 shasum -a 256 ) > "${tmp}"
mv "${tmp}" "${manifest}"
trap - EXIT

manifest_digest=$(shasum -a 256 "${manifest}" | awk '{print $1}')
file_count=$(wc -l < "${manifest}" | tr -d ' ')
echo "provision-docling.sh: manifest covers ${file_count} files, digest ${manifest_digest}" >&2

# THE TWO HALVES ARE JOINED BY A JSON PARSER (provision-entail.sh's lesson, same reason): assembling a
# signed document by text surgery is the wrong kind of fragile for something the appliance verifies before
# running a Python interpreter with network access denied but full filesystem access otherwise.
python3 - "${loadout_in}" "${payload_root}" "${manifest_digest}" <<'PY'
import json, sys
loadout_path, root, digest = sys.argv[1:4]
with open(loadout_path) as f:
    doc = json.load(f)
if "pdf_extraction" in doc:
    sys.exit("provision-docling.sh: the loadout already carries a `pdf_extraction` block — refusing to overwrite it")
doc["pdf_extraction"] = {"path": root, "manifest_sha256": digest}
print(json.dumps(doc, indent=2))
PY
