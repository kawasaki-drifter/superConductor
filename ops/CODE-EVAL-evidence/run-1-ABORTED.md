## Evidence captured 2026-10-14 09:20:12 before abort

### ollama server.log, task 1075 (gemma4:26b slot 0): first lines
slot launch_slot_: id  0 | task 1075 | processing task, is_child = 0
slot   operator(): id  0 | task 1075 | new prompt, n_ctx_slot = 262144, n_keep = 4, task.n_tokens = 258
slot   operator(): id  0 | task 1075 | checking checkpoint with [0, 244] against 0...
slot   operator(): id  0 | task 1075 | checking checkpoint with [0, 243] against 0...
slot   operator(): id  0 | task 1075 | forcing full prompt re-processing due to lack of cache data (likely due to SWA or hybrid/recurrent memory, see https://github.com/ggml-org/llama.cpp/pull/13194#i
slot   operator(): id  0 | task 1075 | erased invalidated context checkpoint (pos_min = 0, pos_max = 243, n_tokens = 244, n_swa = 1024, pos_next = 0, size = 47.660 MiB)
slot   operator(): id  0 | task 1075 | erased invalidated context checkpoint (pos_min = 0, pos_max = 244, n_tokens = 245, n_swa = 1024, pos_next = 0, size = 47.855 MiB)
slot   operator(): id  0 | task 1075 | cached n_tokens = 0, memory_seq_rm [0, end)
slot   operator(): id  0 | task 1075 | cached n_tokens = 254, memory_seq_rm [254, end)
slot init_sampler: id  0 | task 1075 | init sampler, took 0.02 ms, tokens: text = 258, total = 258
slot create_check: id  0 | task 1075 | created context checkpoint 1 of 32 (pos_min = 0, pos_max = 253, n_tokens = 254, size = 49.613 MiB)
slot print_timing: id  0 | task 1075 | n_gen =    292, tg =  96.44 t/s, tg_3s =  96.77 t/s
slot print_timing: id  0 | task 1075 | n_gen =    567, tg =  94.01 t/s, tg_3s =  91.58 t/s
slot print_timing: id  0 | task 1075 | n_gen =    840, tg =  92.82 t/s, tg_3s =  90.43 t/s
slot print_timing: id  0 | task 1075 | n_gen =   1098, tg =  91.05 t/s, tg_3s =  85.76 t/s
...
### last lines at capture
slot print_timing: id  0 | task 1075 | n_gen = 252622, tg =  31.47 t/s, tg_3s =  18.50 t/s
slot print_timing: id  0 | task 1075 | n_gen = 252678, tg =  31.47 t/s, tg_3s =  18.39 t/s
slot print_timing: id  0 | task 1075 | n_gen = 252734, tg =  31.46 t/s, tg_3s =  18.42 t/s

### task 1075 print_timing lines: 2621
### nearest timestamps around launch (line 785156)
784920: time=2026-10-14T07:06:05.365+01:00 level=WARN source=images.
784922: time=2026-10-14T07:06:05.371+01:00 level=WARN source=images.
784954: time=2026-10-14T07:06:07.310+01:00 level=WARN source=images.
784956: time=2026-10-14T07:06:07.316+01:00 level=WARN source=images.

### processes at capture
 7545    02:15:25   0.0 sh -c \012out="$1"; script="$2"; header="$3"; ollama_host="$4"\012printf "%s\n" "$header" > "$ou
 7550    02:15:25   0.5 /opt/homebrew/Cellar/python@3.14/3.14.6/Frameworks/Python.framework/Versions/3.14/Resources/Pyth
20703    02:14:45   0.0 /tmp/codeeval-clone-xsq2qhhw/scd --run-dir /tmp/codeeval-rundir-s13lg80k
21578    02:14:37  16.0 /Applications/Ollama.app/Contents/Resources/llama-server --model /Users/dave/.ollama/models/blob

### run-1.txt at capture
EVAL: code-bakeoff-v1
INPUT-SET: eval/code-bakeoff/tasks.json blob=fc1f9f17479c89ea74196c21bfacb2ac3271bbb2
MODEL: gpt-oss:20b digest=17052f91a42e
MODEL: gemma4:26b digest=08ae7ec1744b
MODEL: gemma4:31b-it-qat digest=e0812a55773b
LINEAGE: violations=0
DECODE: {"temperature":0}
NOTE: Q-CODE-EVAL (TODO-CODE-EVAL.md, gates/code-eval/CONTRACT.md): live model generation through the real CODE agent loop (cmd/scd/services/codeagent, the codeeval-tagged model-override lever), never
START: 2026-10-14T06:04:49Z
code-bakeoff-v1: no arguments given -- this is the real run
code-bakeoff-v1: entrant gpt-oss:20b
code-bakeoff-v1: entrant gemma4:26b
