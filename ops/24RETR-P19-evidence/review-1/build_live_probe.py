import json, re, sqlite3, glob

base = '/private/tmp/p19-measure'
order = [e['question']['id'] for e in json.load(open(f'{base}/after-arm-results.json'))]
ids43 = set(open(f'{base}/replay-out.txt').read().split('rescued question ids: [')[1].split(']')[0].split())
ids43 -= {'ncsc-review2023-6', 'jdp200-2'}  # the two non-zero-fate cases

def parse(log):
    blocks, cur = [], None
    for line in open(log, errors='replace'):
        if 'funnel-instrument' in line:
            if cur is not None:
                blocks.append(cur)
            cur = {'kept': [], 'claims': []}
        if cur is None:
            continue
        k = re.search(r'funnel-trace store=\S+ chunk=([0-9a-f]{64}) .*kept=true', line)
        if k:
            cur['kept'].append(k.group(1))
        v = re.search(r'verifier-trace claim="(.*?)" cited_chunk= score=0\.0000 class=ungrounded\b', line)
        if v:
            cur['claims'].append(v.group(1))
    if cur is not None:
        blocks.append(cur)
    return blocks

FB = dict(zip(order, parse(f'{base}/after-run/scd.log')))
dbf = glob.glob(f'{base}/after-run/staging/corpus-*.db')[0]
import shutil
shutil.copy(dbf, f'{base}/corpus-p19-copy.db')
db = sqlite3.connect(f'{base}/corpus-p19-copy.db')
db.row_factory = sqlite3.Row

out = []
for q in sorted(ids43):
    blk = FB[q]
    admitted = []
    for h in blk['kept']:
        r = db.execute('select text, doc_id from corpus_chunk where id=?', (h,)).fetchone()
        if r:
            admitted.append({'chunk_id': h, 'text': r['text'],
                             'doc_id': r['doc_id'], 'is_answer': True})
    out.append({'id': q, 'gold_fact': '', 'claims': blk['claims'], 'admitted': admitted})

json.dump(out, open(f'{base}/live-claims-probe.json', 'w'), indent=1)
n = sum(1 for e in out if e['claims'] and e['admitted'])
print('live probe questions:', len(out), 'with claims+chunks:', n)
print('example live claim:', out[0]['id'], '|', out[0]['claims'][:1])
print('example doc_id:', out[0]['admitted'][0]['doc_id'])
