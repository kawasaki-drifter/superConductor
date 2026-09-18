import json, re, sqlite3, collections

base = '/private/tmp/p4-measure'
after = json.load(open(f'{base}/after-arm-results-v2.json'))
A = {e['question']['id']: e for e in after}
before = json.load(open(f'{base}/before-arm-results-v2.json'))
B = {e['question']['id']: e for e in before}
order = [e['question']['id'] for e in after]

def parse(log):
    blocks, cur = [], None
    for line in open(log, errors='replace'):
        if 'funnel-instrument' in line:
            if cur is not None:
                blocks.append(cur)
            cur = {'kept': [], 'admitted': None, 'entity_filtered': None,
                   'docids': [], 'verifier': []}
        if cur is None:
            continue
        k = re.search(r'funnel-trace store=\S+ chunk=([0-9a-f]{64}) .*kept=true', line)
        if k:
            cur['kept'].append(k.group(1))
        m = re.search(r'question-entity-guard-trace mechanism=\S+ entities=\[[^\]]*\] admitted=(\d+) entity_filtered=(\d+) docids=\[([^\]]*)\]', line)
        if m:
            cur['admitted'] = int(m.group(1))
            cur['entity_filtered'] = int(m.group(2))
            cur['docids'] = m.group(3).split()
        v = re.search(r'verifier-trace claim="(.*?)" cited_chunk=(\S*) score=([\d.]+) class=(\S+)', line)
        if v:
            cur['verifier'].append({'claim': v.group(1), 'chunk': v.group(2),
                                    'score': float(v.group(3)), 'cls': v.group(4)})
    if cur is not None:
        blocks.append(cur)
    return blocks

FB = dict(zip(order, parse(f'{base}/after-run-v2/scd.log')))
gold = [i for i in order if A[i]['question'].get('gold_fact')]
stable = [i for i in gold if A[i]['false_refused'] and B[i]['false_refused']]

def bucket(qid):
    e, blk = A[qid], FB[qid]
    golddoc = e['question']['answering_document'].split('/')[-1]
    docids = [d.split('/')[-1] for d in blk['docids']]
    if blk['entity_filtered'] == 0:
        return 'entity-filter'
    if golddoc not in docids:
        return 'gold-doc-absent'
    if e['served']['Class'] == 'measured':
        return 'answered-wrong'
    if any(v['cls'].startswith('ungrounded-premise-mismatch') for v in blk['verifier']):
        return 'premise-veto'
    if any(v['cls'] == 'ungrounded' and not v['chunk'] for v in blk['verifier']):
        return 'no-citation'
    return 'other'

nc = [q for q in stable if bucket(q) == 'no-citation']
print('no-citation questions:', len(nc))

db = sqlite3.connect(f'{base}/corpus-after-copy.db')
db.row_factory = sqlite3.Row

def norm(s):
    s = s.lower().replace('per cent', 'percent')
    return re.sub(r'[^a-z0-9]+', ' ', s).strip()

def shingles(s, n=8):
    w = norm(s).split()
    return {' '.join(w[i:i+n]) for i in range(max(1, len(w)-n+1))} if w else set()

chunk_text = {}
need = sorted({h for q in nc for h in FB[q]['kept']})
for i in range(0, len(need), 500):
    qs = need[i:i+500]
    for r in db.execute(f"select id, text from corpus_chunk where id in ({','.join('?'*len(qs))})", qs):
        chunk_text[r['id']] = r['text']
print('kept chunks resolved:', len(chunk_text), 'of', len(need))

doc_cache = {}
def doc_chunks(basename):
    if basename not in doc_cache:
        doc_cache[basename] = [r['text'] for r in db.execute(
            "select text from corpus_chunk where doc_id like ?", (f'%{basename}%',))]
    return doc_cache[basename]

def passage_in(texts, passage, fact):
    sh = shingles(passage)
    for t in texts:
        nt = norm(t)
        if sh and any(s in nt for s in sh):
            return True
        if fact and len(norm(fact)) >= 6 and norm(fact) in nt:
            return True
    return False

res = collections.Counter()
detail = collections.defaultdict(list)
for q in nc:
    e, blk = A[q], FB[q]
    passage = e['question']['answering_passage']
    fact = e['question']['gold_fact']
    golddoc = e['question']['answering_document'].split('/')[-1]
    kept_texts = [chunk_text[h] for h in blk['kept'] if h in chunk_text]
    in_pool = passage_in(kept_texts, passage, fact)
    in_corpus = in_pool or passage_in(doc_chunks(golddoc), passage, fact)
    if in_pool:
        k = 'answer-in-admitted-pool (attribution failed to cite)'
    elif in_corpus:
        k = 'answer-in-corpus-NOT-in-pool (chunk-level retrieval miss)'
    else:
        k = 'answer-not-in-corpus (ingestion gap)'
    res[k] += 1
    if len(detail[k]) < 8:
        detail[k].append(q)

print('\n== Decisive split of the 401 no-citation failures ==')
for k, v in res.most_common():
    print(f'{v:5d}  {k}')
    print(f'       e.g. {detail[k][:8]}')

# cross-tab vs question category and entity-filter attrition
cat = collections.defaultdict(collections.Counter)
attr = collections.Counter()
for q in nc:
    e, blk = A[q], FB[q]
    passage = e['question']['answering_passage']
    fact = e['question']['gold_fact']
    kept_texts = [chunk_text[h] for h in blk['kept'] if h in chunk_text]
    in_pool = passage_in(kept_texts, passage, fact)
    key = 'in-pool' if in_pool else 'not-in-pool'
    cat[key][e['question']['category']] += 1
    if in_pool and blk['entity_filtered'] < blk['admitted']:
        attr['in-pool but entity filter dropped >=1 chunk (could be the answer chunk)'] += 1
print('\ncategory split:', {k: dict(v) for k, v in cat.items()})
print(dict(attr))
