# Local model: Qwen 3.5 4B for Slayer scene edits

This folder holds the records of specializing a Qwen 3.5 4B checkpoint
(official `Qwen/Qwen3.5-4B`, BF16 Safetensors) to propose typed edits to a
Slayer scene, run locally with MLX.

The model proposes one small typed
change. Slayer's own code does the arithmetic and the bounds, and Slayer's
reader and assessor decide whether the change stands. The records are the
corpus, the training and evaluation scripts, the native operators and the
dated history, including the trials that failed.

## What is measured

The current adapter is a blend-95 LoRA with separately supervised task
readouts, run on a native MLX path. Two interfaces are qualified, each on
its own checks (`CONTINUE.md`, "What is ready"):

| Interface | Result |
|---|---|
| Seven-field human patch | 184/184 open; 24 fresh negatives repaired, 24 companions kept |
| Two-control action (hip and shoulder breadth) | 96/96 open actions; 10/10 open and 24/24 fresh three-turn profiles complete |

Limits, as the records state them. The 24 fresh profiles are variations
within one human-control fixture, not 24 unseen scene families.

Several
earlier selection slices were used while choosing the adapter, so those
scores are selection evidence, not an untouched final test. General scene
authoring, buildings, engines, camera placement and a 262k-token context
are not qualified. Native requests are limited to 1,024 input tokens and
96 output tokens.

Rejected results are kept with the accepted ones. Tensor batching was
withdrawn after seven serial-valid regressions on a larger replay
(`HISTORY.md` sections 43 to 45). A lower ridge penalty repaired seven
replay cases, then tied the reference at 51/60 on new held-out turns and
missed its promotion criterion (section 46).

## Where the results are

- `HISTORY.md`: the chronology in numbered sections, with the result tables
  and the decision after each experiment. The measured numbers are here.
- `CONTINUE.md`: the current state, what is ready, the trust rules and the
  commands to rebuild and rerun.
- `native-operators/batch/RESULTS.md` and `SERIAL-STUDY.md`: the batching
  and serial-routing studies.

Model weights, run folders and receipts are not in this repository. The
records name them by `SLAYER_TRAINING_ROOT`, `MLX_DATA_ROOT` and
`SLAYER_RENDER_ROOT`, which you set to your own directories. Render folders
are named `DATE-owner-what`; where a record shows `<owner>`, or no owner,
the name has been neutralized.

## Where to start

Read `HISTORY.md` from its opening table, then `CONTINUE.md`. Each folder
has its own README:

| Folder | Holds |
|---|---|
| `corpus/` | the first 12 prompt and job pairs, with export and assessment |
| `object-edits/` | the 0.6B camera-relative object move pilot |
| `sequential-edits/` | the two-turn edit benchmark and its runner |
| `human-controls/` | the adult human controls the model edits |
| `self-refinement/` | the edit-and-repair pilot |
| `native-toolchain/` | the pinned trainer patches and build |
| `native-training/` | loss and constraint audits for training |
| `native-lens/` | a native Jacobian lens experiment |
| `native-operators/` | the maintained operator sources and batch studies |
