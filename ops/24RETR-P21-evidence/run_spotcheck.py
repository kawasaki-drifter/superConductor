import json, re, urllib.request, time, sys, os

OUT = '/Users/dave/code/ai-root/superConductor/ops/24RETR-P21-evidence'
MODEL = sys.argv[1]
SLUG = re.sub(r'[^a-z0-9]+', '-', MODEL.lower())

items = json.load(open(f'{OUT}/spotcheck-raw.json'))

PROMPT = ('You are a strict fact verifier. PASSAGE:\n---\n{p}\n---\nCLAIM: {c}\n\n'
          'Answer YES only if every factual assertion in the claim (including any numbers, '
          'years, section references, names) is stated by or directly follows from the passage alone. '
          'Answer NO otherwise. End your answer with exactly one word on its own line: YES or NO.')

def parse_verdict(txt):
    up = txt.strip().upper()
    hits = re.findall(r'\b(YES|NO)\b', up)
    return hits[-1] if hits else 'UNPARSEABLE:' + up[-40:]

def judge(p, c, retries=2):
    body = json.dumps({'model': MODEL, 'prompt': PROMPT.format(p=p, c=c), 'stream': False,
                       'keep_alive': '30m',
                       'options': {'temperature': 0, 'num_predict': 1536}}).encode()
    for a in range(retries + 1):
        try:
            req = urllib.request.Request('http://127.0.0.1:11434/api/generate', data=body,
                                         headers={'Content-Type': 'application/json'})
            with urllib.request.urlopen(req, timeout=600) as resp:
                d = json.loads(resp.read())
            return parse_verdict(d.get('response') or d.get('thinking') or '')
        except Exception as e:
            if a == retries:
                return 'ERROR:' + str(e)[:60]
            time.sleep(5)

tasks = []
for it in items:
    tasks.append({'chunk_id': it['chunk_id'], 'doc_id': it['doc_id'], 'kind': 'spotcheck-positive',
                  'claim': it['pos_claim'], 'premise': it['premise']})
    tasks.append({'chunk_id': it['chunk_id'], 'doc_id': it['doc_id'], 'kind': 'spotcheck-negative',
                  'claim': it['neg_claim'], 'premise': it['premise'], 'perturbation': it['perturbation']})

print(f'model={MODEL} tasks={len(tasks)}', flush=True)
res_path = f'{OUT}/spotcheck-results-{SLUG}.jsonl'
done = set()
if os.path.exists(res_path):
    for line in open(res_path):
        d = json.loads(line)
        done.add((d['chunk_id'], d['kind'], d['claim']))
out = open(res_path, 'a')
t0 = time.time()
for i, t in enumerate(tasks):
    key = (t['chunk_id'], t['kind'], t['claim'])
    if key in done:
        continue
    t['verdict'] = judge(t['premise'], t['claim'])
    out.write(json.dumps({k: v for k, v in t.items() if k != 'premise'}) + '\n')
    out.flush()
    if (i + 1) % 20 == 0:
        print(f'{i+1}/{len(tasks)} elapsed={time.time()-t0:.0f}s', flush=True)
print('DONE', flush=True)
