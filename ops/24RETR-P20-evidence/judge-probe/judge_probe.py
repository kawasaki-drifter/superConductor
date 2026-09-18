import json, re, sqlite3, urllib.request, time, sys, os

BASE = '/Users/dave/code/ai-root/superConductor/ops/24RETR-P20-evidence'
OUT = f'{BASE}/judge-probe'
os.makedirs(OUT, exist_ok=True)
MODEL = 'qwen3:14b'
DB = '/private/tmp/p19-measure/corpus-p19-copy.db'

rows = json.load(open(f'{BASE}/wall-characterisation-raw.json'))
db = sqlite3.connect(DB)
db.row_factory = sqlite3.Row
cols = {r[1] for r in db.execute('PRAGMA table_info(corpus_chunk)')}
print('parent col available:', 'parent_text' in cols, flush=True)

def premise(r):
    row = db.execute('select * from corpus_chunk where id=?', (r['chunk_id'],)).fetchone()
    if row is None:
        return None
    if r.get('used_parent') and 'parent_text' in cols and (row['parent_text'] or '').strip():
        return row['parent_text'][:6000]
    return row['text'][:6000]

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

PROMPT = ('You are a strict fact verifier. PASSAGE:\n---\n{p}\n---\nCLAIM: {c}\n\n'
          'Answer YES only if every factual assertion in the claim (including any numbers, '
          'years, section references, names) is stated by or directly follows from the passage alone. '
          'Answer NO otherwise. Answer with exactly one word: YES or NO.')

def judge(p, c, retries=2):
    body = json.dumps({'model': MODEL, 'prompt': PROMPT.format(p=p, c=c), 'stream': False,
                       'think': False, 'keep_alive': '30m',
                       'options': {'temperature': 0, 'num_predict': 8}}).encode()
    for a in range(retries + 1):
        try:
            req = urllib.request.Request('http://127.0.0.1:11434/api/generate', data=body,
                                         headers={'Content-Type': 'application/json'})
            with urllib.request.urlopen(req, timeout=240) as resp:
                txt = json.loads(resp.read())['response'].strip().upper()
            if 'YES' in txt[:12]:
                return 'YES'
            if 'NO' in txt[:12]:
                return 'NO'
            return 'UNPARSEABLE:' + txt[:40]
        except Exception as e:
            if a == retries:
                return 'ERROR:' + str(e)[:60]
            time.sleep(3)

tasks = []
for r in rows:
    p = premise(r)
    if not p:
        continue
    kind = 'wall-' + (r['prod_zero_reason'] or 'none') if r['prod_score'] == 0 else 'sanity-positive'
    tasks.append({'question_id': r['question_id'], 'chunk_id': r['chunk_id'], 'kind': kind,
                  'claim': r['claim'], 'premise': p, 'expect': 'YES' if kind == 'sanity-positive' else None})

ctrl = 0
for r in rows:
    if r['prod_score'] != 0 or ctrl >= 120:
        continue
    # controls are built from SANITY-POSITIVE pairs too; loop over all rows below
for r in rows:
    if ctrl >= 120:
        break
    p = premise(r)
    if not p:
        continue
    pc, tag = perturb(r['claim'])
    if pc:
        tasks.append({'question_id': r['question_id'], 'chunk_id': r['chunk_id'],
                      'kind': 'control-wrong-value', 'claim': pc, 'premise': p,
                      'perturbation': tag, 'expect': 'NO'})
        ctrl += 1

print(f'tasks: {len(tasks)} ({ctrl} wrong-value controls)', flush=True)
res_path = f'{OUT}/judge-results.jsonl'
done = set()
if os.path.exists(res_path):
    for line in open(res_path):
        d = json.loads(line)
        done.add((d['question_id'], d['chunk_id'], d['kind'], d['claim']))
out = open(res_path, 'a')
t0 = time.time()
for i, t in enumerate(tasks):
    key = (t['question_id'], t['chunk_id'], t['kind'], t['claim'])
    if key in done:
        continue
    t['verdict'] = judge(t['premise'], t['claim'])
    rec = {k: v for k, v in t.items() if k != 'premise'}
    out.write(json.dumps(rec) + '\n')
    out.flush()
    if (i + 1) % 25 == 0:
        print(f'{i+1}/{len(tasks)} elapsed={time.time()-t0:.0f}s', flush=True)
print('DONE', flush=True)
