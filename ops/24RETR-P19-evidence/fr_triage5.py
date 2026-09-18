import json, re, sqlite3, collections, statistics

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
                   'entities': [], 'docids': [], 'verifier': []}
        if cur is None:
            continue
        k = re.search(r'funnel-trace store=\S+ chunk=([0-9a-f]{64}) .*rerank_rank=(\d+) .*kept=true', line)
        if k:
            cur['kept'].append((int(k.group(2)), k.group(1)))
        m = re.search(r'question-entity-guard-trace mechanism=\S+ entities=\[([^\]]*)\] admitted=(\d+) entity_filtered=(\d+) docids=\[([^\]]*)\]', line)
        if m:
            cur['entities'] = m.group(1).split()
            cur['admitted'] = int(m.group(2))
            cur['entity_filtered'] = int(m.group(3))
            cur['docids'] = m.group(4).split()
        v = re.search(r'verifier-trace claim="(.*?)" cited_chunk=(\S*) score=([\d.]+) class=(\S+)', line)
        if v:
            cur['verifier'].append({'chunk': v.group(2), 'cls': v.group(4)})
    if cur is not None:
        blocks.append(cur)
    return blocks

FB = dict(zip(order, parse(f'{base}/after-run-v2/scd.log')))
gold = [i for i in order if A[i]['question'].get('gold_fact')]
stable = [i for i in gold if A[i]['false_refused'] and B[i]['false_refused']]

kl = [len(FB[q]['kept']) for q in order]
ad = [FB[q]['admitted'] for q in order if FB[q]['admitted'] is not None]
print(f'kept per question: min={min(kl)} median={statistics.median(kl)} max={max(kl)}; admitted: min={min(ad)} max={max(ad)}')

db = sqlite3.connect(f'{base}/corpus-after-copy.db')
db.row_factory = sqlite3.Row
need = sorted({h for q in order for _, h in FB[q]['kept']})
chunk = {}
for i in range(0, len(need), 500):
    qs = need[i:i+500]
    for r in db.execute(f"select id, text from corpus_chunk where id in ({','.join('?'*len(qs))})", qs):
        chunk[r['id']] = r['text']

def norm(s):
    s = s.lower().replace('per cent', 'percent')
    return re.sub(r'[^a-z0-9]+', ' ', s).strip()

def shingles(s, n=8):
    w = norm(s).split()
    return {' '.join(w[i:i+n]) for i in range(max(1, len(w)-n+1))} if w else set()

def is_answer(h, passage, fact):
    if h not in chunk:
        return False
    nt = norm(chunk[h])
    sh = shingles(passage)
    if sh and any(s in nt for s in sh):
        return True
    return bool(fact) and len(norm(fact)) >= 6 and norm(fact) in nt

doc_cache = {}
def doc_has(basename, passage, fact):
    if basename not in doc_cache:
        doc_cache[basename] = [r['text'] for r in db.execute(
            "select text from corpus_chunk where doc_id like ?", (f'%{basename}%',))]
    sh = shingles(passage)
    for t in doc_cache[basename]:
        nt = norm(t)
        if sh and any(s in nt for s in sh):
            return True
        if fact and len(norm(fact)) >= 6 and norm(fact) in nt:
            return True
    return False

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
res = collections.Counter()
lower_bound_attr = 0
ex = collections.defaultdict(list)
for q in nc:
    e, blk = A[q], FB[q]
    passage, fact = e['question']['answering_passage'], e['question']['gold_fact']
    golddoc = e['question']['answering_document'].split('/')[-1]
    ranked = sorted(blk['kept'])
    admitted_set = [h for _, h in ranked[:blk['admitted'] or 8]]
    overflow_set = [h for _, h in ranked[blk['admitted'] or 8:]]
    if any(is_answer(h, passage, fact) for h in admitted_set):
        k = 'answer-in-admitted-top8'
        ents = blk['entities']
        ansh = [h for h in admitted_set if is_answer(h, passage, fact)]
        if ents and any(all(t.lower() in chunk[h].lower() for t in ents) for h in ansh):
            lower_bound_attr += 1
            if len(ex['lb']) < 8:
                ex['lb'].append(q)
    elif any(is_answer(h, passage, fact) for h in overflow_set):
        k = 'answer-kept-but-below-admission-cutoff'
        if len(ex['cut']) < 8:
            ex['cut'].append(q)
    elif doc_has(golddoc, passage, fact):
        k = 'answer-in-corpus-not-retrieved'
    else:
        k = 'answer-not-in-corpus'
    res[k] += 1

print('\n== no-citation (401) vs the ACTUAL admitted top-8 ==')
for k, v in res.most_common():
    print(f'{v:5d}  {k}')
print(f'\nof answer-in-admitted-top8: {lower_bound_attr} have answer chunks that literally contain ALL entity tokens')
print('   (safe lower bound on attribution failures - no sane entity filter drops these)')
print('lower-bound examples:', ex['lb'])
print('cutoff-miss examples:', ex['cut'])
