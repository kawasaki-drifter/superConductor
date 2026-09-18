import json, re, collections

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
            cur = {'kept': 0, 'admitted': None, 'entity_filtered': None,
                   'entities': '', 'docids': [], 'verifier': []}
        if cur is None:
            continue
        if 'funnel-trace' in line and 'kept=true' in line:
            cur['kept'] += 1
        m = re.search(r'question-entity-guard-trace mechanism=(\S+) entities=\[([^\]]*)\] admitted=(\d+) entity_filtered=(\d+) docids=\[([^\]]*)\]', line)
        if m:
            cur['mech'] = m.group(1)
            cur['entities'] = m.group(2)
            cur['admitted'] = int(m.group(3))
            cur['entity_filtered'] = int(m.group(4))
            cur['docids'] = m.group(5).split()
        v = re.search(r'verifier-trace claim="(.*?)" cited_chunk=(\S*) score=([\d.]+) class=(\S+)', line)
        if v:
            cur['verifier'].append({'chunk': v.group(2), 'score': float(v.group(3)), 'cls': v.group(4)})
    if cur is not None:
        blocks.append(cur)
    return blocks

blocks = parse(f'{base}/after-run-v2/scd.log')
print('blocks:', len(blocks), 'questions:', len(order))
assert len(blocks) == len(order)
FB = dict(zip(order, blocks))

gold = [i for i in order if A[i]['question'].get('gold_fact')]
stable = [i for i in gold if A[i]['false_refused'] and B[i]['false_refused']]
print('stable FR:', len(stable))

def family(qid):
    doc = A[qid]['question']['answering_document']
    name = doc.split('/')[-1]
    return name

def bucket(qid):
    e = A[qid]
    blk = FB[qid]
    golddoc = e['question']['answering_document'].split('/')[-1]
    docids = [d.split('/')[-1] for d in blk['docids']]
    served_cls = e['served']['Class']
    vcls = [v['cls'] for v in blk['verifier']]
    if blk['entity_filtered'] == 0:
        return 'entity-filter-killed-all'
    if golddoc not in docids:
        return 'gold-doc-absent-from-candidates'
    if served_cls == 'measured':
        return 'answered-wrong-fact (gold doc in pool)'
    if any(c.startswith('ungrounded-premise-mismatch') for c in vcls):
        return 'verifier-premise-mismatch-veto'
    if any(v['cls'] == 'ungrounded' and v['chunk'] and v['score'] < 0.5 for v in blk['verifier']):
        return 'nli-entailment-veto (cited but low score)'
    if any(v['cls'] == 'ungrounded' and not v['chunk'] for v in blk['verifier']):
        return 'claim-with-no-citation'
    if not blk['verifier']:
        return 'no-claim-generated'
    return 'other'

buckets = collections.Counter(bucket(q) for q in stable)
print('\n== Failure-stage histogram (all 546 stable FR, after arm) ==')
for k, v in buckets.most_common():
    print(f'{v:5d}  {k}')

# per-family breakdown for the top buckets
fam_bucket = collections.defaultdict(collections.Counter)
for q in stable:
    fam_bucket[bucket(q)][family(q)] += 1
print('\n== Top doc families per bucket ==')
for bk, _ in buckets.most_common():
    print(f'\n-- {bk} --')
    for f, c in fam_bucket[bk].most_common(8):
        print(f'   {c:4d}  {f}')

# category split
cat_bucket = collections.defaultdict(collections.Counter)
for q in stable:
    cat_bucket[bucket(q)][A[q]['question']['category']] += 1
print('\n== Question category per bucket ==')
for bk, _ in buckets.most_common():
    print(f'  {bk}: {dict(cat_bucket[bk])}')

# sample qids per bucket for spot-reading
samples = collections.defaultdict(list)
for q in stable:
    bk = bucket(q)
    if len(samples[bk]) < 6:
        samples[bk].append(q)
print('\n== Sample question ids per bucket ==')
for bk, qs in samples.items():
    print(f'  {bk}: {qs}')
