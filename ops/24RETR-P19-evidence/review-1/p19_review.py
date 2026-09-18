import json, re, collections

base = '/private/tmp/p19-measure'
A = {e['question']['id']: e for e in json.load(open(f'{base}/after-arm-results.json'))}
Bf = {e['question']['id']: e for e in json.load(open(f'{base}/before-arm-results.json'))}
order = [e['question']['id'] for e in json.load(open(f'{base}/after-arm-results.json'))]

rescued = open(f'{base}/replay-out.txt').read().split('rescued question ids: [')[1].split(']')[0].split()

def parse(log):
    blocks, cur = [], None
    for line in open(log, errors='replace'):
        if 'funnel-instrument' in line:
            if cur is not None:
                blocks.append(cur)
            cur = {'cand': [], 'best': None, 'verifier': []}
        if cur is None:
            continue
        c = re.search(r'attribution-candidate-trace chunk=(\S+) score=([\d.]+)', line)
        if c:
            cur['cand'].append(float(c.group(2)))
        t = re.search(r'attribution-tier-trace .*best_score=([\d.]+)', line)
        if t:
            cur['best'] = float(t.group(1))
        v = re.search(r'verifier-trace claim="(.*?)" cited_chunk=(\S*) score=([\d.]+) class=(\S+)', line)
        if v:
            cur['verifier'].append({'claim': v.group(1), 'chunk': v.group(2),
                                    'score': float(v.group(3)), 'cls': v.group(4)})
    if cur is not None:
        blocks.append(cur)
    return blocks

blocks = parse(f'{base}/after-run/scd.log')
print('blocks:', len(blocks), 'questions:', len(order))
FB = dict(zip(order, blocks))

# headline verification
gold = [i for i in order if A[i]['question'].get('gold_fact')]
negs = [i for i in order if not A[i]['question'].get('gold_fact')
        and i not in ('rifle-inferred-1', 'bolton-inferred-1')]
b = sum(1 for i in gold if not Bf[i]['false_refused'] and A[i]['false_refused'])
c = sum(1 for i in gold if Bf[i]['false_refused'] and not A[i]['false_refused'])
fr_b = sum(1 for i in gold if Bf[i]['false_refused'])
fr_a = sum(1 for i in gold if A[i]['false_refused'])
fa_b = [i for i in negs if Bf[i]['served']['Class'] == 'measured']
fa_a = [i for i in negs if A[i]['served']['Class'] == 'measured']
print(f'FR: {fr_b}/{len(gold)} -> {fr_a}/{len(gold)}  b={b} c={c}')
print(f'FA: {len(fa_b)} -> {len(fa_a)}  new={sorted(set(fa_a)-set(fa_b))} fixed={len(set(fa_b)-set(fa_a))}')

# fate of the 45 rescued IDs in the live after-run
buckets = collections.Counter()
detail = collections.defaultdict(list)
for q in rescued:
    e, blk = A[q], FB[q]
    vr = blk['verifier']
    fr_now = e['false_refused']
    fixed = Bf[q]['false_refused'] and not fr_now
    empty = (not vr) or all('drafted no claim' in v['claim'].lower() for v in vr)
    best = max([v['score'] for v in vr], default=0.0)
    cbest = max(blk['cand'], default=None) if blk['cand'] else None
    if fixed:
        k = 'FIXED live (refused before, correct after)'
    elif not fr_now:
        k = 'was already OK in this before-run (not discordant)'
    elif empty:
        k = 'still FR: EMPTY DRAFT this run (draft-presence noise)'
    elif e['served']['Class'] == 'measured':
        k = 'still FR: measured but wrong fact (draft content variance)'
    elif best >= 0.5 or (cbest is not None and cbest >= 0.5):
        k = 'still FR: candidate cleared 0.5 yet refused (DOWNSTREAM VETO - investigate)'
    elif best == 0.0 and (cbest in (None, 0.0)):
        k = 'still FR: all candidates scored 0.0 LIVE (guard re-zeroed the NEW draft claims)'
    else:
        k = 'still FR: candidates scored >0 but <0.5 (entailer under threshold)'
    buckets[k] += 1
    if len(detail[k]) < 8:
        detail[k].append(q)

print('\n== live after-run fate of the 45 guard-rescued IDs ==')
for k, v in buckets.most_common():
    print(f'{v:4d}  {k}')
    print(f'      {detail[k]}')
