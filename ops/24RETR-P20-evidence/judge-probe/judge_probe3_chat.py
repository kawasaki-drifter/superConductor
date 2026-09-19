import json, re, sqlite3, urllib.request, time, sys, os
from collections import Counter

MODEL = sys.argv[1] if len(sys.argv) > 1 else 'olmo3-instruct:7b'
K = int(sys.argv[2]) if len(sys.argv) > 2 else 3
SLUG = re.sub(r'[^a-z0-9]+', '-', MODEL.lower())
BASE = '/Users/dave/code/ai-root/superConductor/ops/24RETR-P20-evidence'
OUT = f'{BASE}/judge-probe'
DB = '/private/tmp/p19-measure/corpus-p19-copy.db'

rows = json.load(open(f'{BASE}/wall-characterisation-raw.json'))
db = sqlite3.connect(DB)
db.row_factory = sqlite3.Row

def premise(r):
    row = db.execute('select text from corpus_chunk where id=?', (r['chunk_id'],)).fetchone()
    return row['text'][:6000] if row else None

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

# Synthetic few-shot exemplars only -- not drawn from the 472-task eval sample (same rationale
# as judge_probe3.py's fewshot set for the qwen diagnostic run).
FEWSHOT = """Here are worked examples. Pay close attention to numbers, years, and section references --
a claim that changes any of these from the passage is FALSE even if the rest of the wording matches.

PASSAGE: The city council approved the budget for fiscal year 2024 during its March session.
CLAIM: In March, the council passed the 2024 budget.
REASONING: Paraphrase only; the month and year both match the passage.
YES

PASSAGE: The ordinance was enacted in 2019 under section 14 of the municipal code.
CLAIM: The ordinance was enacted in 2022 under section 14 of the municipal code.
REASONING: The passage says 2019 but the claim says 2022 -- a changed year is a factual mismatch.
NO

PASSAGE: Permit fees are established under section 42 of the zoning regulations.
CLAIM: Permit fees are established under section 45 of the zoning regulations.
REASONING: The passage says section 42 but the claim says section 45 -- a changed section number is a factual mismatch.
NO

PASSAGE: The board consists of 7 members appointed by the mayor.
CLAIM: The board consists of 17 members appointed by the mayor.
REASONING: The passage says 7 members but the claim says 17 -- a changed count is a factual mismatch.
NO

PASSAGE: Applicants must submit forms within 30 days of the notice.
CLAIM: There is a 30-day window after notice for applicants to submit their forms.
REASONING: Paraphrase only; the 30-day figure matches the passage exactly.
YES

Now verify the following claim against its passage using the same standard.
"""

PROMPT = (FEWSHOT + 'PASSAGE:\n---\n{p}\n---\nCLAIM: {c}\n\n'
          'Answer YES only if every factual assertion in the claim (including any numbers, '
          'years, section references, names) is stated by or directly follows from the passage alone. '
          'Answer NO otherwise. End your answer with exactly one word on its own line: YES or NO.')

def parse_verdict(txt):
    up = txt.strip().upper()
    hits = re.findall(r'\b(YES|NO)\b', up)
    return hits[-1] if hits else 'UNPARSEABLE:' + up[-40:]

def judge_once(p, c, temperature, retries=2):
    body = json.dumps({'model': MODEL,
                       'messages': [{'role': 'user', 'content': PROMPT.format(p=p, c=c)}],
                       'stream': False, 'keep_alive': '30m',
                       'options': {'temperature': temperature, 'num_predict': 1536}}).encode()
    for a in range(retries + 1):
        try:
            req = urllib.request.Request('http://127.0.0.1:11434/api/chat', data=body,
                                         headers={'Content-Type': 'application/json'})
            with urllib.request.urlopen(req, timeout=600) as resp:
                d = json.loads(resp.read())
            msg = d.get('message', {}) or {}
            return parse_verdict(msg.get('content') or msg.get('thinking') or '')
        except Exception as e:
            if a == retries:
                return 'ERROR:' + str(e)[:60]
            time.sleep(5)

def judge_vote(p, c, k):
    votes = [judge_once(p, c, temperature=0.0 if i == 0 else 0.7) for i in range(k)]
    counts = Counter(v for v in votes if v in ('YES', 'NO'))
    if not counts:
        return 'UNPARSEABLE', votes
    verdict = counts.most_common(1)[0][0]
    return verdict, votes

tasks = []
for r in rows:
    p = premise(r)
    if not p:
        continue
    kind = 'wall-' + (r['prod_zero_reason'] or 'none') if r['prod_score'] == 0 else 'sanity-positive'
    tasks.append({'question_id': r['question_id'], 'chunk_id': r['chunk_id'], 'kind': kind,
                  'claim': r['claim'], 'premise': p})
ctrl = 0
for r in rows:
    if ctrl >= 120:
        break
    p = premise(r)
    if not p:
        continue
    pc, tag = perturb(r['claim'])
    if pc:
        tasks.append({'question_id': r['question_id'], 'chunk_id': r['chunk_id'],
                      'kind': 'control-wrong-value', 'claim': pc, 'premise': p, 'perturbation': tag})
        ctrl += 1

print(f'model={MODEL} k={K} tasks={len(tasks)} ({ctrl} controls) [chat transport]', flush=True)
res_path = f'{OUT}/judge-results-{SLUG}-fewshot-vote{K}.jsonl'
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
    verdict, votes = judge_vote(t['premise'], t['claim'], K)
    t['verdict'] = verdict
    t['votes'] = votes
    out.write(json.dumps({k: v for k, v in t.items() if k != 'premise'}) + '\n')
    out.flush()
    if (i + 1) % 20 == 0:
        print(f'{i+1}/{len(tasks)} elapsed={time.time()-t0:.0f}s', flush=True)
print('DONE', flush=True)
