import json, re, collections

base = '/private/tmp/p19-measure'
order = [e['question']['id'] for e in json.load(open(f'{base}/after-arm-results.json'))]
rescued_live = set(open(f'{base}/replay-out.txt').read().split('rescued question ids: [')[1].split(']')[0].split())

def parse(log):
    blocks, cur = [], None
    for line in open(log, errors='replace'):
        if 'funnel-instrument' in line:
            if cur is not None:
                blocks.append(cur)
            cur = []
        if cur is None:
            continue
        c = re.search(r'attribution-candidate-trace chunk=\S+ score=([\d.]+) used_fallback=(\w+)', line)
        if c:
            cur.append((float(c.group(1)), c.group(2) == 'true'))
    if cur is not None:
        blocks.append(cur)
    return blocks

FB = dict(zip(order, parse(f'{base}/after-run/scd.log')))

# live-probe re-rescued 23 (guard passes on live claims offline)
probe = json.load(open(f'{base}/live-claims-probe.json'))
live23 = ['chatham-uk-engagement-4','contest-4','contest-x6','dcp-4','dcp-x3','eq-2','eq-x4','eq-x7',
          'geostrategy-deterrence-1','ipa2016-5','ipco2021-x6','irr-x6','isa1994-1-lc','isa1994-x1',
          'ncsc-review2022-1','nsa2023-3','nsa2023-3-lc','nsa2023-x2','rusi-gbad-c2-1',
          'rusi-mobilisation-1','rusi-ransomware-1','rusi-ransomware-1-lc','sdr-1']

fb_yes = [q for q in live23 if any(f for _, f in FB[q])]
print(f'of the 23 offline-guard-passing rescued IDs: {len(fb_yes)} show used_fallback=true live (guard PROVABLY passed, entailer ran)')
print('  ids:', fb_yes)

# corpus-wide baseline: fraction of questions with any used_fallback=true, and among measured questions
A = {e['question']['id']: e for e in json.load(open(f'{base}/after-arm-results.json'))}
allq = [q for q in order if FB[q]]
anyfb = [q for q in allq if any(f for _, f in FB[q])]
meas = [q for q in allq if A[q]['served']['Class'] == 'measured']
meas_fb = [q for q in meas if any(f for _, f in FB[q])]
print(f'baseline: {len(anyfb)}/{len(allq)} questions show any fallback; among measured: {len(meas_fb)}/{len(meas)}')

# score shape on the 23: any candidate in (0, 0.5)?
mid = [q for q in live23 if any(0 < s < 0.5 for s, _ in FB[q])]
hi = [q for q in live23 if any(s >= 0.5 for s, _ in FB[q])]
print(f'of the 23: {len(mid)} have a candidate score in (0,0.5); {len(hi)} have >=0.5')
