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
            cur = {'entity_filtered': None, 'docids': [], 'verifier': []}
        if cur is None:
            continue
        m = re.search(r'question-entity-guard-trace mechanism=\S+ entities=\[([^\]]*)\] admitted=(\d+) entity_filtered=(\d+) docids=\[([^\]]*)\]', line)
        if m:
            cur['entity_filtered'] = int(m.group(3))
            cur['docids'] = m.group(4).split()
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

def norm(s):
    return re.sub(r'[^a-z0-9]+', ' ', s.lower()).strip()

def facts(q):
    qq = A[q]['question']
    return [qq['gold_fact']] + (qq.get('gold_fact_alternatives') or [])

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
hit = [q for q in nc if any(
    norm(f) in norm(' '.join(v['claim'] for v in FB[q]['verifier']))
    for f in facts(q))]
print(f'no-citation bucket: {len(nc)}; claims containing the gold fact verbatim: {len(hit)} ({len(hit)/len(nc):.0%})')

print('\n== 10 examples: correct claim, zero citation ==')
for q in hit[:10]:
    gf = A[q]['question']['gold_fact']
    cl = ' / '.join(v['claim'] for v in FB[q]['verifier'])[:160]
    print(f'  {q}\n    gold: {gf}\n    claim: {cl}')

print('\n== 6 examples: no-citation, claim does NOT contain gold ==')
miss = [q for q in nc if q not in set(hit)]
for q in miss[:6]:
    gf = A[q]['question']['gold_fact']
    cl = ' / '.join(v['claim'] for v in FB[q]['verifier'])[:160]
    print(f'  {q}\n    gold: {gf}\n    claim: {cl}')

aw = [q for q in stable if bucket(q) == 'answered-wrong']
awhit = [q for q in aw if any(norm(f) in norm(A[q]['served']['AnswerText']) for f in facts(q))]
print(f'\nanswered-wrong bucket: {len(aw)}; served answers actually containing gold fact: {len(awhit)}')
for q in awhit[:8]:
    print(f'  {q}: gold={A[q]["question"]["gold_fact"]!r} | served={A[q]["served"]["AnswerText"][:120]!r}')

pv = [q for q in stable if bucket(q) == 'premise-veto']
print(f'\npremise-veto bucket: {len(pv)} — veto reasons:')
for q in pv:
    reasons = {v['cls'] for v in FB[q]['verifier'] if v['cls'].startswith('ungrounded-premise')}
    print(f'  {q}: {reasons} scores={[v["score"] for v in FB[q]["verifier"]]}')
