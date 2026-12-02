# Continue the local Slayer model work

Updated 2026-11-30, after a source-preservation review. The maintained source is
on `feat/slayer-local-runtime-source` in the Slayer repository. Model weights,
training state, immutable runs and build inputs live in shared training data.
Develop here; keep run folders as evidence.

Later work is on `feat/slayer-local-batch-eval`; the preservation branch stays
stable for review. Read history sections 44–49 before continuing. Tensor
batching passed its initial benchmark and gate but is now withdrawn after
seven serial-valid regressions in the larger training replay.

Use serial
execution. Ridge 0.01 repaired seven training replay cases, then tied the
ridge-10 reference at 51/60 on new held-out turns and missed the promotion
criterion. Keep the ridge-10 reference. Exact already-satisfied target no-ops were approved; the verifier
version is `target-state-v2-satisfied-noop`, with old scores preserved.

## What is ready

This is a Qwen3.5-4B causal language model with a blend-95 LoRA adapter,
separately supervised task readouts and a native MLX execution path. The
readout can return an explicit empty action; that is recorded separately
from the model generating EOS. No base weights were pruned or forgotten.
It is not a stock adapter-only or GGUF deployment.

Two interfaces have different qualification:

| Interface | Result | Limit |
|---|---|---|
| Canonical seven-field human patch | 184/184 open; 24 fresh negatives repaired and 24 companions kept; direct early port matches 312 references | Human-dimension extraction under its original instruction |
| Current-source two-control action | 96/96 open actions; 16 historic responses exact; 10/10 open and 24/24 fresh three-turn profiles complete | Hip and shoulder breadth; set/add/multiply or an empty action |

The latter carries actual accepted state. Its 72 fresh turns used no retry,
repair, substituted gold state or operation correction. Those 24 profiles
are variations within this human-control fixture, not 24 unseen scene
families.

All copies of their manifests are consumed and quarantined.
Four checked CPU renders, shots 1005–1008, are published in the render
archive and `latest.html`. The exact gallery path is recorded in the
qualified evaluation's `render-published.json`.

General scene authoring, buildings, engines, camera placement and a 262k
context have not earned qualification from these results. Native requests
have a 1,024-token input limit and a 96-token output limit.

## Paths and the simplest verified call

Set these in your Game environment, using your own Game home/configuration.
None of the maintained callers selects an agent home.

```sh
export SHARED_ROOT=/path/to/shared-root  # a folder you choose
export MLX_DATA_ROOT="$SHARED_ROOT/data/training/mlx"
export MLX_TOOLCHAIN_ROOT="$MLX_DATA_ROOT/toolchains/mlx-swift-20261130"
export MLX_NATIVE_BUILD="$MLX_TOOLCHAIN_ROOT/build"
export MLX_NATIVE_PACKAGES="$MLX_TOOLCHAIN_ROOT/packages"
export MLX_OPERATOR_OUTPUT="$MLX_TOOLCHAIN_ROOT/operators"
export MLX_CLIENT_OUTPUT="$MLX_TOOLCHAIN_ROOT/clients/human-action-maintained-1"
export DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer
export GOMAXPROCS=2 VECLIB_MAXIMUM_THREADS=2
```

From this Slayer checkout:

```sh
game run native-human-action <<'JSON'
{"source":{"hip_breadth_ratio":0.98,"shoulder_breadth_ratio":1.03},"request":"Set the hip breadth multiplier to 1.04, keeping shoulder breadth unchanged."}
JSON
```

The launcher owns the GPU lane: do not wrap it in a second GPU lane. Its
stdout is the proposed action, for example
`{"field":"hip_breadth_ratio","op":"set","value":1.04}`. Stderr identifies
a receipt containing native output, token accounting and proposed controls.

It checks shape, fields, arithmetic and bounds. A new request's meaning
still needs a trusted verifier. It does not apply a scene, assess, render or
accept training data. `request_semantics_verified` remains false in a
normal caller receipt.

The maintained caller passed a real three-turn smoke: hips 0.98 to 1.04,
empty action on an unrelated question, then shoulders 1.03 to 1.0506.
See `runs/qwen35-maintained-client-smoke.20261130/completed.json`.
The original 13:04 public caller failed after valid inference because its
strict JSON hash was reused as mutable state. That failed run is preserved;
the maintained boundary regression catches that bug and three fault variants.

The older seven-field early caller remains in
`runs/qwen35-single-early.20261130-103557-8b4fb6`. Its historical shell wrapper
selects the original agent Game home.

To use its unchanged Ruby entry with your own
configuration, run `ruby "$EARLY/client/ready.rb"` followed by
`game lane gpu -- ruby "$EARLY/client/run.rb" < request.json`, setting
`EARLY` to that absolute run directory. Its protocol is different from the
two-control caller; read its `client/README.md` first.

## The source and identities

The shared source checkout is `$MLX_DATA_ROOT/source/slayer-local-runtime`.
The original review branch `feat/slayer-sequential-edits` stays at `5969aa0b7`;
review the new preservation branch separately. Never release
or merge as part of a training run.

- Base: `$MLX_DATA_ROOT/Qwen3.5-4B`, official BF16 Safetensors, upstream
  revision `851bf6e806efd8d0a36b00ddf55e13ccb7b8cd0a`.
- Adapter: `runs/qwen35-domain-relevance.6ICk9g/blend-95/adapter`, SHA256
  `dd57b004e67b3efcdfb1bf5a879d46607d9e607b3c4d9032413802a03e1cf7c9`.
- Current-source head: definition-conditioned ridge 10, 2,561 parameters,
  SHA256 `7ff88786a1d31f1a287206277b7320914cc855b00a5bd26f9f2943d7e78f1aa0`.
  Its exact instruction and recorded model pins are locked in the deployment.
- New trainer: `$MLX_TOOLCHAIN_ROOT/runtime/llm-tool`, SHA256
  `6cfe3af5acc1eba493c38ccf2c3f9a1f241f9fdbecf53556e1de63ed21428788`.
  The old stock inference runtime remains unchanged.

[Native operators](native-operators/README.md) maintains seven programs and
six audits. Its inventory preserves 198 original Swift paths as 86 unique
historical snapshots. The active targets share compatible implementations
selected in `programs.json`; rejected intent-refiner code is retained for
reproduction and is not adopted. Historical source is not a development fork.

[Native toolchain](native-toolchain/README.md) records the complete 134-line
trainer CLI patch and 38-line dependency patch, three full overlays, three
base fixtures and all 21 actual Xcode package revisions.

The older 83-line
`native-training/recorded-cli.diff` is a later loss/constraint experiment on
top of that trainer. It is preserved separately, not replaced or treated as
the complete base patch. The upstream top-level package lock is stale; use
the recorded Xcode lock. Shared package Git object stores also live here,
so deleting an agent home does not strand their alternates.

Original experiments recorded Swift 6.4 (`swiftlang-6.4.0.27.1`). The new
shared build records Swift 6.2.4 (`swiftlang-6.2.4.1.4`) selected by the Xcode
path above. These are separate toolchain observations; their execution
comparison passed. Read the build receipt rather than assuming the default
`xcrun` selects the same Xcode. Harnesses support system Ruby 2.6.10.

## Build and verify

CPU builds and audits use Game's `tests` or `mutants` lane. Inference and
training use `gpu`; `tests` is not the inference lane. Set the three Slayer
shared paths in your Game config when assessing or rendering:

```sh
export SLAYER_SHELF="$SHARED_ROOT/data/slayer/sources"
export SLAYER_CACHE="$SHARED_ROOT/renders/cache"
export SLAYER_DATA="$SHARED_ROOT/data/slayer"
```

For a rebuild, first select a NEW shared root, not the deployed paths above.
From a clean, committed source checkout:

```sh
export MLX_TOOLCHAIN_ROOT="$MLX_DATA_ROOT/toolchains/mlx-swift-NEW-REVISION"
export MLX_NATIVE_BUILD="$MLX_TOOLCHAIN_ROOT/build"
export MLX_NATIVE_PACKAGES="$MLX_TOOLCHAIN_ROOT/packages"
export MLX_OPERATOR_OUTPUT="$MLX_TOOLCHAIN_ROOT/operators"
game lane tests -- game run native-local-sources-check
game lane tests -- game build native-mlx-toolchain
game lane tests -- game run native-toolchain-check
game lane tests -- game build native-local-operators
game lane tests -- game run native-local-audits
game lane tests -- game run native-action-boundary-check
```

Do not rebuild into a deployed directory while a run is using it. Select a
new shared toolchain/output directory for a changed compiler or source.
Build receipts record source revision, compiler, source and binary hashes.

`game run native-local-freeze` accepts stdin JSON with `program`,
`runtime_dir` and a new absolute `output` receipt path. It refuses dirty
source, incompatible build revision, changed binaries and existing output.
Freeze each executable needed by the run before inference.

`native-local-verify-rebuild` takes absolute `data_root`, `runtime_dir` and
new `output` paths on stdin, and runs inside the GPU lane. It replays only
open execution references. The committed rebuild check passed six direct,
six streamed and two early responses on every nonvolatile field, plus six
normalized feature hashes. All eight CPU audit checks passed.

Compilation
alone never transfers accuracy qualification. See
`runs/qwen35-source-preservation-check.20261130-committed/completed.json`.

After that proof, `native-local-install-action` takes absolute `data_root`,
`runtime_dir`, `rebuild_proof` and a new `output` directory. It requires clean
committed caller source and locks the copied deployment.

The subsequent
`native-local-verify-action` takes `client_dir`, `data_root`, new `output`;
its caller acquires the GPU lane itself. These operations do not alter model
aliases. Component and verifier commits are recorded separately: the checked
native build is `e82f73d10`, rebuild verifier `dd2a952af`, caller `275e4339e`.

## Train, evaluate and render a new experiment

First create a new named run under shared `runs/`, with a written hypothesis,
parent, protocol, unchanged floors, exact objective and unused gate. Commit
code, build, freeze source and hash all inputs before any model call or
optimizer update. Snapshot the parent adapter into the new run; never point
training at the parent file.

For the established LoRA protocol, the trainer
uses `lora train --model <base> --data <run/data> --adapter
<run/adapter/adapters.safetensors> --resume --batch-size 1 --lora-layers 8
--iterations N --learning-rate RATE --save-every N`. The last eight blocks
are layers 24–31. Resume loading now uses the preserved trainer patch.

Run the recipe through `game lane gpu`. The maintained
`sequential-edits/training-progress.rb` wraps the command and publishes to
shared `training.json` for Barkeep. Set `SLAYER_TRAINING_NAME`,
`SLAYER_TRAINING_STEPS` and `SLAYER_TRAINING_PROGRESS` explicitly.

It forwards
existing trainer arguments; it is not a second CLI parser. Training data,
objective, progress and snapshots belong to that run, outside source/scratch.
The later loss/constraint trainer is a distinct experiment, not an implicit
replacement for this trainer.

For a task head, use `feature-export` and `fit-heads`, preserve feature hashes
and independent scalar checks, and choose coefficients on open data only.
For either intervention, compare actual cached model execution against the
frozen parent, score with the strict independent request contract, and count
first attempts, failures, retries, complete sequences and protected-state
preservation.

The generic trainer's `lora eval` generates completions and `lora test`
reports language-model loss. Neither supplies a Slayer behavior gate by itself.
Model choice is a proposal, not approval.

Render only after numeric, preservation and Slayer assessment checks. Submit
pinned absolute commands and distinct outputs to the shared Azazel queue at
`renders/applications/azazel/queue`. This deployed ledger is v1; use
`renders/applications/azazel/bin/azazel-ef539aeb`, not a newer incompatible
client.

CPU jobs name `renderer: cpu` and request `lane: tests`. Worker authorization
is recorded in the machine handoff. Keep worker and job receipts. Publish verified shots beneath `renders/frames/` through that
client and inspect the actual images before claiming visual acceptance.

## Six rules and the source prerequisite

1. Commit maintained code, then freeze every identity: base, adapter, head,
   source/build/verifier, prompts, inputs, objective and gate. A run snapshot
   supplements maintained source; it does not replace it.
2. Select on open data only; open a fresh gate once. Passing or failing
   consumes its families and every identical copy. Never train or tune on it.
3. Fit shuffled-label controls for learned heads. Use matched random controls
   for interventions. A permuted J matrix is a different control.
4. Promote on behavior and measured cost, never falling loss. Re-prefill
   diagnostics cannot substitute for cached-generation execution.
5. Reject regressions and keep the parent unchanged. Readout, prompt,
   adapter and runtime changes have separate identities and qualifications.
6. Preserve failures and original denominators. A fixed wrapper or hypothesis
   gets a new named revision; do not overwrite the failed evidence.

## What to do next

The definition-conditioned decline head qualified this bounded state interface;
the four-class intent head and all recent LoRA continuations failed their
selection or fresh gates. Keep their rejected status.

Direct/J/permuted-J
readouts tied, Romania ablation did less than random, and R/J++ still matches
zero of 62 published norm values. None supports knowledge erasure or a
lens-guided promotion. Loss-coefficient arithmetic is a hypothesis about
routing bias, not proof about post-Adam updates.

The bounded stream reuses one model process while executing cases serially.
It is not tensor batching or a permanent daemon. It matches 126 open records
and enforces deadlines/case caps.

An alternated four-profile warm comparison
measures whole three-turn native wall time 8.8504 to 6.3281 seconds, 28.5%
lower. It excludes lane wait, verification, human time and rendering. Both
arms peak near 12.43 GB.

Persistent cached projection storage is 2.543 GB;
the older separate-process cached/uncached peak difference was about
1.061 GB. Do not equate allocation size with net peak overhead.

For new routing candidates, group edit templates and question concepts before
splitting. The saved-feature audit found eighteen ridge-0.01 errors with
whole-family folds and one in balanced row splits. Ridge 10 had zero in
both. Choose training proposals on development data and verify actual cached
generation before spending a new independent gate.

Keep the known tensor-batch regressions visible in review. For the separate
direct BF16 projection, all 96 open replies and all 36 reached fresh pairs
matched, with 2.543 GB lower observed MLX peak. The fresh acceptance floor
failed because both modes shared six routing errors. The maintained
runtime remains cached.

Broaden authored scene fixtures with independently locked gates and carry
forward only accepted prior state. Keep the source branches and conclusions
for readout, adapter and runtime qualification separate.

Then consider another
schema specialist such as engines with its own verifier and provenance.
Adapter swapping, multi-model memory and engine competence remain untested.
Work was explicitly extended beyond the original 07:00 PST cutoff.

The shared `slayer-experiment-history.md` and `slayer-experiment-ledger.json`
retain the full successes, nulls, failures and the reused-transcript anomaly.
The original 04:34 snapshot is preserved as a historical handoff; this
page records the subsequent corrections and maintained path forward.

Refresh the shared ledger with `game run native-local-catalog`, setting
`MLX_DATA_ROOT`, `MLX_SOURCE_CHECKOUT`, `MLX_RENDER_ROOT` (the absolute frames
directory) and `MLX_RENDER_PREFIX` (the literal agent segment in dated folder names).

Set `MLX_EXTRA_SOURCE_CHECKOUTS` to a JSON array of absolute worktree paths
to include additional experiment branches. All listed revisions must be
available to the primary checkout so the history can follow their shared
ancestry. The ledger records each worktree and its exact commit.
It indexes preserved receipts and adapter hashes without running a model or
opening a fresh evaluation gate. Related render folders do not prove authorship.
