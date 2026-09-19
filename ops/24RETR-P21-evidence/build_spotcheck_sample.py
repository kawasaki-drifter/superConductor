"""
Builds a fresh, non-eval, non-wall spot-check sample for the 24RETR-P21 Phase-1 reframe test.

Hygiene, by construction (no subjective/generative claim authoring):
- Source chunks exclude every chunk_id already used in the wall/control set
  (ops/24RETR-P20-evidence/wall-characterisation-raw.json) and any chunk whose text overlaps
  verbatim with an eval `answering_passage` from eval/goldset/questions.json (the reserved
  686-gold/93-negative eval set -- Do-Not: never train/calibrate/spot-check against it).
- Positives are produced by a small set of MECHANICAL clause-reorder templates (e.g.
  "In <YEAR>, X." -> "X, in <YEAR>.") -- pure word-for-word reordering, so truth is guaranteed
  by the transform, not by my judgment call on what "counts" as a correct paraphrase.
- Negatives reuse the existing trusted perturb() (same wrong-value mutation already used for the
  120 wall controls) applied to the reordered positive claim -- "NO by construction," same as
  the existing control-wrong-value cohort.
"""
import json, re, sqlite3

BASE = '/Users/dave/code/ai-root/superConductor/ops/24RETR-P20-evidence'
OUT = '/Users/dave/code/ai-root/superConductor/ops/24RETR-P21-evidence'
DB = '/private/tmp/p19-measure/corpus-p19-copy.db'

wall = json.load(open(f'{BASE}/wall-characterisation-raw.json'))
used_chunks = set(r['chunk_id'] for r in wall)

qs = json.load(open('/Users/dave/code/ai-root/superConductor/eval/goldset/questions.json'))
passages = [q['answering_passage'] for q in qs if q.get('answering_passage')]

def overlaps_eval(text):
    for p in passages:
        if len(p) > 30 and (p in text or text[:200] in p):
            return True
    return False

db = sqlite3.connect(DB)
db.row_factory = sqlite3.Row
rows = db.execute('select id, doc_id, text from corpus_chunk').fetchall()

def cap(s):
    return s[:1].upper() + s[1:] if s else s

TEMPLATES = [
    (re.compile(r'^In (\d{4}), (.+)$'), lambda y, rest: f'{cap(rest)}, in {y}.'),
    (re.compile(r'^Since (\d{4}), (.+)$'), lambda y, rest: f'{cap(rest)}, since {y}.'),
    (re.compile(r'^On (\d{1,2} \w+ \d{4}), (.+)$'), lambda d, rest: f'{cap(rest)}, on {d}.'),
    (re.compile(r'^Under [Ss]ection (\d+) of (the [^,]+), (.+)$'),
     lambda n, act, rest: f'{cap(rest)}, under section {n} of {act}.'),
]

def perturb(claim):
    m = re.search(r'\bsection (\d+)', claim, re.I)
    if m:
        n = int(m.group(1))
        return claim[:m.start(1)] + str(n + 1) + claim[m.end(1):], f'section {n}->{n+1}'
    m = re.search(r'\b(19|20)\d{2}\b', claim)
    if m:
        y = int(m.group(0))
        return claim[:m.start()] + str(y + 3) + claim[m.end():], f'year {y}->{y+3}'
    m = re.search(r'\b(\d{2,3})\b', claim)
    if m:
        n = int(m.group(1))
        return claim[:m.start(1)] + str(n + 10) + claim[m.end(1):], f'count {n}->{n+10}'
    return None, None

ABBREVIATIONS = ('Rt Hon.', 'Mr.', 'Mrs.', 'Ms.', 'Dr.', 'Prof.', 'St.', 'No.', 'vs.',
                  'U.S.', 'U.K.', 'Gen.', 'Col.', 'Lt.', 'Sgt.', 'Capt.', 'Adm.', 'Sen.', 'Rep.')

def split_sentences(text):
    # naive split, then re-merge any piece that ends on a title/rank abbreviation into the
    # next piece -- a plain (?<=[.!?])\s+ split treats "Rt Hon." as a sentence end and
    # truncates the real sentence (found in review: isc_annual-report_2017-2018.pdf,
    # isc_annual-report_2018-2019.pdf).
    raw = [s.strip() for s in re.split(r'(?<=[.!?])\s+', text) if s.strip()]
    merged = []
    for s in raw:
        if merged and any(merged[-1].endswith(ab) for ab in ABBREVIATIONS):
            merged[-1] = merged[-1] + ' ' + s
        else:
            merged.append(s)
    return merged

results = []
seen_docs = {}
for r in rows:
    if r['id'] in used_chunks or overlaps_eval(r['text']):
        continue
    if seen_docs.get(r['doc_id'], 0) >= 4:  # cap per-document for family diversity
        continue
    for sent in split_sentences(r['text']):
        if len(sent) < 25 or len(sent) > 300:
            continue
        matched = None
        for pat, fn in TEMPLATES:
            m = pat.match(sent)
            if m:
                claim = fn(*m.groups())
                matched = claim
                break
        if not matched:
            continue
        neg_claim, tag = perturb(matched)
        if not neg_claim:
            continue
        results.append({
            'chunk_id': r['id'], 'doc_id': r['doc_id'],
            'premise': r['text'][:6000],
            'orig_sentence': sent, 'pos_claim': matched,
            'neg_claim': neg_claim, 'perturbation': tag,
        })
        seen_docs[r['doc_id']] = seen_docs.get(r['doc_id'], 0) + 1
        break  # one item per chunk
    if len(results) >= 50:
        break

print(f'built {len(results)} fresh positive/negative template-matched pairs '
      f'across {len(seen_docs)} documents')
json.dump(results, open(f'{OUT}/spotcheck-raw.json', 'w'), indent=2)
