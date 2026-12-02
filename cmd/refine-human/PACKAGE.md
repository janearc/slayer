# cmd/refine-human

rg search terms: refine human, shoulder_breadth_ratio, hip_breadth_ratio, edit attempts, repair, probe verb, ablate verb, neuron ablation, field op value, decimal arithmetic, adult scenes

**What it is.** A command that records bounded editor and repair attempts on adult human scenes. A language model is asked for one JSON edit (`field`, `op`, `value`) to one of two body ratios, `shoulder_breadth_ratio` and `hip_breadth_ratio`; the command applies it in decimal arithmetic, checks it against fixed bounds and verifies it before it is kept. Verbs: `run`, `probe` (query the model) and `ablate` (neuron ablation runs with their audits).

**Where it sits.** A main package; nothing imports it, and it imports no slayer package. It reads and writes scene data as plain maps. Not to be confused with the `human` code in the manufactory; this command edits two numbers of a scene file.

**Start reading at.** `main.go` for the verbs; `action.go` for the field, op and value protocol; `patch.go` for applying it; `ablate.go` and `probe.go` for the model runs.

**Notes.** The bounds (shoulder 0.91 to 1.10, hip 0.94 to 1.12) are constants in code.
