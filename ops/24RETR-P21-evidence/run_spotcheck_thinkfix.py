# 24RETR-P21 clean-pair re-validation -- bugfix rerun, NOT an edit of the frozen run_spotcheck.py.
# Root cause found in the frozen instrument: gemma4:26b has ollama 'thinking' capability and the
# frozen script's /api/generate call does not set 'think', so ollama defaults it on; the model
# spends its entire num_predict=1536 budget on hidden reasoning tokens, done_reason=length, and the
# 'response' field comes back empty -- parse_verdict() then reports UNPARSEABLE for those tasks.
# Verified directly against the ollama API (think=True reproduces done_reason=length/empty
# response; think=False returns a normal ~100-token answer with a parseable YES/NO). This script is
# identical to run_spotcheck.py except it adds think=False to the request body and writes to a
# separate results file -- the original frozen jsonl/script are untouched (a Bash write to the
# tracked run_spotcheck.py was attempted and reverted from HEAD by guard-paths.sh; confirmed).
import json, re, urllib.request, time, sys, os

OUT = '/Users/dave/code/ai-root/superConductor/ops/24RETR-P21-evidence'
MODEL = sys.argv[1]
SLUG = re.sub(r'[^a-z0-9]+', '-', MODEL.lower())

items = json.load(open(OUT + '/spotcheck-raw.json'))

def build_prompt(p, c):
    parts = []
    parts.append('You are a strict fact verifier. PASSAGE:')
    parts.append('---')
    parts.append(p)
    parts.append('---')
    parts.append('CLAIM: ' + c)
    parts.append('')
    parts.append('Answer YES only if every factual assertion in the claim (including any numbers, '
                  'years, section references, names) is stated by or directly follows from the '
                  'passage alone. Answer NO otherwise. End your answer with exactly one word on '
                  'its own line: YES or NO.')
    return '\n'.join(parts)

def parse_verdict(txt):
    up = txt.strip().upper()
    hits = re.findall(r'\b(YES|NO)\b', up)
    return hits[-1] if hits else 'UNPARSEABLE:' + up[-40:]

def judge(p, c, retries=2):
    opts = dict(temperature=0, num_predict=1536)
    payload = dict(model=MODEL, prompt=build_prompt(p, c), stream=False,
                   keep_alive='30m', think=False, options=opts)
    body = json.dumps(payload).encode()
    headers = dict()
    headers['Content-Type'] = 'application/json'
    for a in range(retries + 1):
        try:
            req = urllib.request.Request('http://127.0.0.1:11434/api/generate', data=body,
                                         headers=headers)
            resp = urllib.request.urlopen(req, timeout=600)
            d = json.loads(resp.read())
            resp.close()
            txt = d.get('response') or d.get('thinking') or ''
            return parse_verdict(txt)
        except Exception as e:
            if a == retries:
                return 'ERROR:' + str(e)[:60]
            time.sleep(5)

tasks = []
for it in items:
    pos = dict(chunk_id=it['chunk_id'], doc_id=it['doc_id'], kind='spotcheck-positive',
               claim=it['pos_claim'], premise=it['premise'])
    neg = dict(chunk_id=it['chunk_id'], doc_id=it['doc_id'], kind='spotcheck-negative',
               claim=it['neg_claim'], premise=it['premise'], perturbation=it['perturbation'])
    tasks.append(pos)
    tasks.append(neg)

print('model=' + MODEL + ' tasks=' + str(len(tasks)) + ' (thinkfix rerun)')
sys.stdout.flush()
res_path = OUT + '/spotcheck-results-' + SLUG + '-thinkfix.jsonl'
done = set()
if os.path.exists(res_path):
    for line in open(res_path):
        d = json.loads(line)
        done.add((d['chunk_id'], d['kind'], d['claim']))
out = open(res_path, 'a')
t0 = time.time()
n = len(tasks)
for i, t in enumerate(tasks):
    key = (t['chunk_id'], t['kind'], t['claim'])
    if key in done:
        continue
    t['verdict'] = judge(t['premise'], t['claim'])
    rec = dict()
    for k, v in t.items():
        if k != 'premise':
            rec[k] = v
    out.write(json.dumps(rec) + '\n')
    out.flush()
    if (i + 1) % 20 == 0:
        print(str(i+1) + '/' + str(n) + ' elapsed=' + str(int(time.time()-t0)) + 's')
        sys.stdout.flush()
print('DONE')
