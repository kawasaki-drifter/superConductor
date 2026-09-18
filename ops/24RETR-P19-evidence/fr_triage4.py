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
                   'entities': [], 'docids': [], 'verifier': []}
        if cur is None:
            continue
        k = re.search(r'funnel-trace store=\S+ chunk=([0-9a-f]{64}) .*kept=true', line)
        if k:
            cur['kept'].append(k.group(1))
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

db = sqlite3.connect(f'{base}/corpus-after-copy.db')
db.row_factory = sqlite3.Row
need = sorted({h for q in order for h in FB[q]['kept']})
chunk = {}
for i in range(0, len(need), 500):
    qs = need[i:i+500]
    for r in db.execute(f"select id, text, retrieval_text from corpus_chunk where id in ({','.join('?'*len(qs))})", qs):
        chunk[r['id']] = (r['text'], r['retrieval_text'])
print('chunks resolved:', len(chunk), 'of', len(need))

def survives(h, ents, mode, field):
    if h not in chunk:
        return False
    t = (chunk[h][0] if field == 'text' else chunk[h][0] + ' ' + chunk[h][1]).lower()
    hits = [e.lower() in t for e in ents]
    return all(hits) if mode == 'all' else any(hits)

# calibrate the filter simulation against logged entity_filtered counts
for mode in ('all', 'any'):
    for field in ('text', 'text+rt'):
        ok = tot = 0
        for q in order:
            blk = FB[q]
            if blk['entity_filtered'] is None or not blk['entities']:
                continue
            sim = sum(survives(h, blk['entities'], mode, field) for h in blk['kept'])
            tot += 1
            ok += (sim == blk['entity_filtered'])
        print(f'filter-sim mode={mode:3s} field={field:8s} agreement={ok}/{tot} ({ok/tot:.0%})')

def norm(s):
    s = s.lower().replace('per cent', 'percent')
    return re.sub(r'[^a-z0-9]+', ' ', s).strip()

def shingles(s, n=8):
    w = norm(s).split()
    return {' '.join(w[i:i+n]) for i in range(max(1, len(w)-n+1))} if w else set()

def is_answer_chunk(h, passage, fact):
    if h not in chunk:
        return False
    nt = norm(chunk[h][0])
    sh = shingles(passage)
    if sh and any(s in nt for s in sh):
        return True
    return bool(fact) and len(norm(fact)) >= 6 and norm(fact) in nt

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
BEST = ('all', 'text+rt')  # overridden below if calibration says otherwise; edit after reading output
res = collections.Counter()
ex = collections.defaultdict(list)
for q in nc:
    e, blk = A[q], FB[q]
    passage, fact = e['question']['answering_passage'], e['question']['gold_fact']
    ans = [h for h in blk['kept'] if is_answer_chunk(h, passage, fact)]
    if not ans:
        res['answer-not-in-admitted-pool'] += 1
        continue
    if any(survives(h, blk['entities'], *BEST) for h in ans):
        res['answer-survived-filter -> attribution bug'] += 1
        if len(ex['attr']) < 10:
            ex['attr'].append(q)
    else:
        res['answer-chunk-KILLED-by-entity-filter'] += 1
        if len(ex['killed']) < 10:
            ex['killed'].append(q)

print('\n== no-citation refined (sim mode', BEST, ') ==')
for k, v in res.most_common():
    print(f'{v:5d}  {k}')
print('attribution-bug examples:', ex['attr'])
print('filter-killed examples:  ', ex['killed'])
