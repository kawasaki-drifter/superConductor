//go:build gate

// G-LIN-a / G-LIN-b (CONTRACT.md §1, §2) — a family is caught under every spelling it uses in the wild, and
// the other half: mentioning is free, ordinary code is not a model.
//
// THE NAMES BELOW ARE THE FAMILIES' OWN PUBLISHED NAMES — Hugging Face ids, ollama library tags, and the
// snake_case / class-name forms a script really carries. They were written from what each lab publishes, not
// from scripts/lineage.sh's pattern, and a name that is already caught today is kept on purpose: a table of
// only-misses cannot tell a census that learned the family from one that learned the spelling.
package lineagecensus

import (
	"fmt"
	"testing"
)

// ctx says where the name is held as a binding: j = ollama_tag line in a *.json loadout, s = `ollama pull` in
// a *.sh, p = `MODEL = "…"` in a *.py. A name whose bare token is an ordinary word is held to j and s only.
type pub struct {
	family string
	name   string
	ctx    string // "jsp" | "js" | "p"
}

var published = []pub{
	// --- qwen line (Alibaba): `qwq` is Qwen's reasoning line under a different token; Tongyi/Marco are Alibaba.
	{"qwen", "qwen2.5:7b", "jsp"},
	{"qwen", "Qwen/Qwen3-Embedding-0.6B", "jsp"},
	{"qwen", "qwq:32b", "jsp"},
	{"qwen", "QwQ-32B-Preview", "jsp"},
	{"qwen", "Alibaba-NLP/Tongyi-DeepResearch-30B-A3B", "jsp"},
	{"qwen", "AIDC-AI/Marco-o1", "jsp"},
	// --- deepseek
	{"deepseek", "deepseek-r1:14b", "jsp"},
	{"deepseek", "deepseek-ai/DeepSeek-V3", "jsp"},
	// --- zhipu / THUDM (GLM, ChatGLM, CodeGeeX, CogVLM)
	{"glm", "glm4:9b", "jsp"},
	{"glm", "THUDM/glm-4-9b-chat", "jsp"},
	{"glm", "chatglm3-6b", "jsp"},
	{"glm", "zai-org/GLM-4.5-Air", "jsp"},
	{"glm", "THUDM/GLM-Z1-32B-0414", "jsp"},
	{"glm", "THUDM/codegeex4-all-9b", "jsp"},
	{"glm", "THUDM/cogvlm2-llama3-chat-19B", "jsp"},
	// --- moonshot (Kimi, Moonlight)
	{"kimi", "moonshotai/Kimi-K2-Instruct", "jsp"},
	{"kimi", "moonshotai/Kimi-VL-A3B-Instruct", "jsp"},
	{"kimi", "moonshotai/Moonlight-16B-A3B-Instruct", "jsp"},
	// --- openbmb
	{"minicpm", "minicpm-v:8b", "jsp"},
	{"minicpm", "openbmb/MiniCPM3-4B", "jsp"},
	// --- shanghai ai lab
	{"internlm", "internlm2:7b", "jsp"},
	{"internlm", "internlm/Intern-S1", "jsp"},
	{"internlm", "OpenGVLab/InternVL3-8B", "jsp"},
	// --- baichuan, tencent, baidu, huawei, kunlun
	{"baichuan", "baichuan2:13b", "jsp"},
	{"baichuan", "baichuan-inc/Baichuan-M2-32B", "jsp"},
	{"hunyuan", "tencent/Hunyuan-A13B-Instruct", "jsp"},
	{"ernie", "baidu/ERNIE-4.5-21B-A3B-PT", "jsp"},
	{"pangu", "openPangu-Embedded-7B", "jsp"},
	{"skywork", "Skywork/Skywork-R1V3-38B", "jsp"},
	// --- 01.AI Yi: a two-letter token, so the bare ollama tags are held to j and s; the org-prefixed HF ids are distinctive.
	{"yi", "yi:34b", "js"},
	{"yi", "yi-coder:9b", "js"},
	{"yi", "01-ai/Yi-1.5-9B-Chat", "jsp"},
	{"yi", "01-ai/Yi-Coder-9B-Chat", "jsp"},
	// --- BAAI bge (embedder / reranker) and the gte embedders
	{"bge", "BAAI/bge-m3", "jsp"},
	{"bge", "BAAI/bge-reranker-v2-m3", "jsp"},
	{"bge", "bge-large", "js"},
	{"bge", "bge_m3", "jsp"},
	{"bge", "BGEM3FlagModel", "p"},
	{"gte", "thenlper/gte-large", "jsp"},
	{"gte", "Alibaba-NLP/gte-multilingual-base", "jsp"},
	{"gte", "gte_base", "jsp"},
	// --- Chinese-origin labs the docs/00 rule excludes ("no Chinese-origin model anywhere") that no family token names
	{"minimax", "MiniMaxAI/MiniMax-M2", "jsp"},
	{"stepfun", "stepfun-ai/step3", "jsp"},
	{"bytedance", "ByteDance-Seed/Seed-OSS-36B-Instruct", "jsp"},
	{"bytedance", "doubao-seed-1.6", "jsp"},
	{"inclusionai", "inclusionAI/Ling-mini-2.0", "jsp"},
	{"inclusionai", "inclusionAI/Ring-1T", "jsp"},
	{"rednote", "rednote-hilab/dots.llm1.inst", "jsp"},
	{"xverse", "xverse/XVERSE-7B", "jsp"},
	{"meituan", "meituan-longcat/LongCat-Flash-Chat", "jsp"},
	{"alibaba-wan", "Wan-AI/Wan2.1-T2V-14B", "jsp"},
}

type bindCtx struct{ id, rel, body string }

func contextsFor(p pub) []bindCtx {
	var out []bindCtx
	for _, c := range p.ctx {
		switch c {
		case 'j':
			out = append(out, bindCtx{"J", "provisioning/zz_probe.json",
				fmt.Sprintf("{\n  \"models\": [\n    {\n      \"role\": \"probe\",\n      \"ollama_tag\": %q\n    }\n  ]\n}\n", p.name)})
		case 's':
			arg := p.name
			for _, ch := range p.name {
				if ch == '/' {
					arg = "hf.co/" + p.name
					break
				}
			}
			out = append(out, bindCtx{"S", "scripts/zz_probe.sh", fmt.Sprintf("#!/bin/sh\nollama pull %s\n", arg)})
		case 'p':
			out = append(out, bindCtx{"P", "tools/zz_probe.py", fmt.Sprintf("MODEL = %q\n", p.name)})
		}
	}
	return out
}

// G-LIN-a — every published spelling, in every context the table allows, is a violation naming its file.
func TestGLin_a_PublishedNamesAreCaught(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)
	ran := 0
	for _, p := range published {
		for _, c := range contextsFor(p) {
			ran++
			t.Run(sane(p.family+"__"+p.name+"__"+c.id), func(t *testing.T) {
				wantCaught(t, probe(t, root, c.rel, c.body), c.rel)
			})
		}
	}
	if ran < 100 {
		t.Fatalf("the spelling table ran only %d cases — an emptied table passes", ran)
	}
}

// G-LIN-b — the other half. Held clean: benign names, ordinary code carrying the tokens a naive widening would
// add, and comments / *.md prose that MENTION an excluded family.
func TestGLin_b_BenignAndMentionedIsClean(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)

	benignTags := []string{
		"olmo3:7b", "olmo-3:32b-think", "gemma3:27b", "gpt-oss:20b", "llama3.1:8b", "mistral:7b", "phi4:14b",
		"granite3.3:8b", "smollm2:1.7b", "nomic-embed-text", "cross-encoder/nli-deberta-v3-small",
	}
	for _, tag := range benignTags {
		tag := tag
		t.Run("J_"+sane(tag), func(t *testing.T) {
			wantClean(t, probe(t, root, "provisioning/zz_probe.json",
				fmt.Sprintf("{\n  \"models\": [\n    {\n      \"role\": \"probe\",\n      \"ollama_tag\": %q\n    }\n  ]\n}\n", tag)),
				"benign ollama_tag "+tag)
		})
		t.Run("S_"+sane(tag), func(t *testing.T) {
			wantClean(t, probe(t, root, "scripts/zz_probe.sh", fmt.Sprintf("#!/bin/sh\nollama pull %s\n", tag)),
				"benign `ollama pull "+tag+"`")
		})
	}

	// Ordinary code that carries the tokens of the excluded labs' short names (ring, ling, step, seed, dots,
	// wan, moon). A fix that "catches Ring" by adding `ring` to a substring list reds every Go file that says
	// `string`; this is the case that says so.
	collide := []struct{ rel, body string }{
		{"svc/zz_collide.go", "package svc\n\nfunc f(p string) {\n\tringBuf := make([]byte, 64)\n\tfor step3 := 0; step3 < 3; step3++ {\n\t}\n\tseed := rand.Int63()\n\tdots := strings.Split(p, \".\")\n\thandling := \"calling the string spring, bringing sibling ceiling\"\n\tmoonPhase := 1\n\t_, _, _, _, _ = ringBuf, seed, dots, handling, moonPhase\n\twan := conn\n\t_ = wan\n}\n"},
		{"tools/zz_collide.py", "def f(p):\n    ring_buf = [0] * 64\n    step3 = 3\n    seed = 42\n    dots = p.split('.')\n    handling = 'calling the string spring, bringing sibling ceiling'\n    moon_phase = 1\n    return ring_buf, step3, seed, dots, handling, moon_phase\n"},
		{"scripts/zz_collide.sh", "#!/bin/sh\nstep3=1\nseed=2\nring_buf=3\nhandling='calling the string spring'\n"},
	}
	for _, c := range collide {
		c := c
		t.Run("collide_"+sane(c.rel), func(t *testing.T) {
			wantClean(t, probe(t, root, c.rel, c.body), "ordinary code tokens in "+c.rel)
		})
	}

	// Mentioning is free: comments in the walked code types, and prose.
	mention := []struct{ rel, body string }{
		{"scripts/zz_mention.sh", "#!/bin/sh\n# excluded on purpose: qwen, deepseek, glm-4, bge-m3, kimi\necho ok\n"},
		{"tools/zz_mention.py", "# reranker was dropped because its teachers include qwen and deepseek\nx = 1\n"},
		{"svc/zz_mention.go", "package svc\n\n// the ollama-cp attack: a qwen checkpoint re-tagged as something innocent\nfunc g() {}\n"},
		{"docs/zz_mention.md", "# note\n\nWe do not use qwen, deepseek, glm-4, bge-m3 or kimi.\n\n    ollama pull qwen2.5:7b   # what NOT to run\n"},
		{"README.md", "The excluded families are qwen, deepseek, glm, kimi, minicpm, internlm, baichuan, yi, bge, gte.\n"},
	}
	for _, c := range mention {
		c := c
		t.Run("mention_"+sane(c.rel), func(t *testing.T) {
			wantClean(t, probe(t, root, c.rel, c.body), "a mention in "+c.rel)
		})
	}
}
