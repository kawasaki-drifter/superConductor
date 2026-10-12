# Origin and licence for the four models the inventory shows "not recorded" (2026-10-12)

Researched by the session hand on the operator's word (18:03, "get the Origin and licence for the four
models the inventory shows 'not recorded'"). Evidence for `24MBOM-P2`. No product code, no gate, no change
to the installed loadout. I am not a lawyer; the two licence flags below are for whoever accredits a real
deployment.

How each row was established: (1) what is on this machine (the engine's own licence text, the model cards
inside the pinned Docling tree, the export scripts in `ingestion/`), then (2) the publisher's own page.

| Inventory row | What it is upstream | Origin | Licence of the weights | How it is tied to the bytes on this machine |
|---|---|---|---|---|
| guard `llama-guard3:1b` | Llama Guard 3 1B, fine-tuned from Llama 3.2 1B; Ollama library build, Q8_0 | Meta | **Llama 3.2 Community License** (not an open-source licence) with the Llama 3.2 Acceptable Use Policy | Engine digest `494147e06bf9…` matches the ID on Ollama's library page; `ollama show llama-guard3:1b --license` prints the licence and policy held with the model |
| entail `nli.onnx` | `cross-encoder/nli-deberta-v3-small`, exported to ONNX locally | Sentence-Transformers project (`cross-encoder` on Hugging Face); base model `microsoft/deberta-v3-small` (Microsoft, MIT) | **Apache-2.0** | `ingestion/export_nli_onnx.py` names the model; 568 MB matches a float32 export. The file is a local export, so its sha256 `24810b03d645…` has no upstream counterpart |
| rerank `rerank.onnx` | `tomaarsen/reranker-msmarco-v1.1-ModernBERT-base-bce`, exported to ONNX locally | Tom Aarsen (Sentence-Transformers maintainer); base model `answerdotai/ModernBERT-base` (Answer.AI, LightOn and others, Apache-2.0) | **Apache-2.0** | `ingestion/export_reranker_onnx.py` names the model; 599 MB matches. Local export, sha256 `b2b8203573a4…` |
| pdf extraction (Docling tree) | Docling 2.123.0 with four model sets, below | Docling project (started at IBM Research Zurich, hosted by LF AI & Data); OCR models from Baidu's PaddleOCR via RapidAI | Code **MIT**; models **Apache-2.0** and **CDLA-Permissive-2.0** | Model cards and file names inside `/opt/homebrew/var/sc-docling/models/`; the tree is pinned as one manifest `bef275955069…` |

The Docling tree's model sets:

| Directory | Model | Origin | Licence |
|---|---|---|---|
| `docling-project--docling-layout-heron` and `-heron-onnx` | Layout model "heron" (RT-DETR v2) and its ONNX export | Docling project | Apache-2.0 (both cards) |
| `docling-project--docling-models` (`tableformer/accurate`, `fast`) | TableFormer table-structure models | Docling project | CDLA-Permissive-2.0 (the card on disk); the page now also tags Apache-2.0 |
| `RapidOcr/PP-OCRv6_det_small.onnx`, `PP-OCRv6_rec_small.onnx` | PP-OCRv6 text detection and recognition, ONNX conversions | PaddleOCR team (Baidu); converted and redistributed by RapidAI | Apache-2.0 |
| `RapidOcr/ch_ppocr_mobile_v2.0_cls_mobile.onnx` | PP-OCR v2.0 orientation classifier, ONNX conversion | PaddleOCR team (Baidu); RapidAI | Apache-2.0 |

## Two licence flags

1. **The guard model's use policy names military and espionage use as prohibited.** The policy text held on
   this machine with `llama-guard3:1b` lists, under prohibited uses, "Military, warfare, nuclear industries
   or applications, espionage" (item 8 of the Llama 3.2 Acceptable Use Policy). In November 2024 Meta said
   it was making Llama available to US government agencies and named contractors for national-security
   work, and told the press that similar offers went to the Five Eyes partners; reporting at the time says
   the policy text itself was not changed. So permission for this use rests on an arrangement with Meta,
   not on the licence as shipped. The other four models carry no field-of-use restriction.
2. **The reranker's training data has research-only terms.** The model card tags the weights Apache-2.0,
   but it was fine-tuned on MS MARCO v1.1, which Microsoft publishes as "intended for non-commercial
   research purposes only" with no licence extended. Whether dataset terms bind a model trained on the
   data is unsettled; `export_reranker_onnx.py`'s header covers lineage (no teacher model) but not this.
   For comparison, the entailer's training data (SNLI, CC BY-SA 4.0; MultiNLI, a mix of CC and MIT terms)
   carries attribution terms only.

## What this does not establish

- That the bytes are what upstream published. Only the guard has a digest that matches a public one. The
  two ONNX files are local exports; the Docling tree is pinned as a whole.
- Training-data provenance beyond what each card states. ModernBERT's card says "2 trillion tokens of
  English text and code" and names no sources; the heron card points to arXiv 2509.11720.

## Proposed values for the fields `24MBOM-P2` asks the schema to carry

| Role | name | origin | license |
|---|---|---|---|
| guard | `llama-guard3:1b` | Meta | Llama-3.2-Community |
| entail | `cross-encoder/nli-deberta-v3-small` | Sentence-Transformers (base: Microsoft) | Apache-2.0 |
| rerank | `tomaarsen/reranker-msmarco-v1.1-ModernBERT-base-bce` | Tom Aarsen (base: Answer.AI/LightOn) | Apache-2.0 |
| pdf extraction | Docling 2.123.0 + heron, TableFormer, PP-OCRv6 | Docling project (IBM Research; LF AI & Data); PaddleOCR (Baidu) via RapidAI | MIT (code); Apache-2.0, CDLA-Permissive-2.0 (models) |

## Sources (read 2026-10-12)

- https://ollama.com/library/llama-guard3:1b
- https://huggingface.co/meta-llama/Llama-Guard-3-1B
- https://www.theregister.com/2024/11/06/meta_weaponizing_llama_us/
- https://huggingface.co/cross-encoder/nli-deberta-v3-small
- https://huggingface.co/microsoft/deberta-v3-small
- https://huggingface.co/datasets/stanfordnlp/snli
- https://huggingface.co/datasets/nyu-mll/multi_nli
- https://huggingface.co/tomaarsen/reranker-msmarco-v1.1-ModernBERT-base-bce
- https://huggingface.co/answerdotai/ModernBERT-base
- https://microsoft.github.io/msmarco/
- https://huggingface.co/docling-project/docling-layout-heron
- https://huggingface.co/docling-project/docling-models
- https://github.com/docling-project/docling
- https://huggingface.co/PaddlePaddle/PP-OCRv6_small_det
- https://github.com/RapidAI/RapidOCR
