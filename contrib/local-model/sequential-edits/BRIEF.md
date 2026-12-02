# Slayer sequential film edit fixture

Use this fixture to measure whether a local model can turn a request into a bounded Slayer film edit, then apply a follow-up to the film state its own first answer produced. It covers field of view, exposure, frame dimensions, and rays per pixel side. The named camera and source set remain fixed. Scene authoring, geometry edits, and repair need their own fixtures. See the [object-move fixture](../object-edits/README.md) for an existing geometry example.

## Start here

The fixture source first landed on the Slayer road as `feat/slayer-sequential-edits` at `617348e22543acaebfec080eb9a1f9dd13a0805d`. Use a Slayer checkout containing that fixture and the source sets. Run the core fixture from `contrib/local-model/sequential-edits` with Ruby, Git, a built Slayer executable, and the shared Slayer cache. For model inference, the default runner uses a local OpenAI-compatible endpoint with JSON Schema response formatting. Its defaults are `qwen3:0.6b` on port `11434`.

```sh
export SLAYER_CACHE=/absolute/path/to/shared-cache
export SLAYER_BIN=/absolute/path/to/slayer
run_dir=$(mktemp -d)
ruby select-scenes.rb > "$run_dir/scenes.jsonl"
env SLAYER_SEQUENCE_EVAL=0 ruby run-sequences.rb \
  < "$run_dir/scenes.jsonl" > "$run_dir/references.jsonl"
SLAYER_SEQUENCE_EVAL=1 ruby run-sequences.rb \
  < "$run_dir/scenes.jsonl" > "$run_dir/baseline.jsonl"
```

Use `SLAYER_SEQUENCE_MODEL` and `SLAYER_SEQUENCE_PORT` to change the local target. An inference failure stops the runner. Check that the output has the expected line count before scoring. Reuse the frozen `scenes.jsonl` for a paired comparison. Assessment timeouts and cache availability can change which scenes make a new selection.

## Corpus and prompts

The selector walks tracked YAML under `sets/`, removes exact byte duplicates by SHA-256, requires a named camera, and uses `slayer assess` to check each candidate as a standalone CPU job. It interleaves inferred families and stops at 200. The frozen run selected 200 of 325 authored candidates across 88 inferred families. The split counts were 169 train, 17 validation, and 14 test, with nine inferred families in the test set. Family assignment uses path and name rules. Audit near-duplicates and family boundaries before treating it as an external generalization benchmark.

Keep the ordered manifest intact. The runner uses row index to choose the starting film settings and request template. For the original fixture, evaluate the full manifest and filter results by split afterward. A runner that invokes only held-out scenes must skip unwanted rows **after** assigning the original manifest index. Never feed held-out cases into the trainer.

Each of the four sequences appears 50 times in the frozen manifest:

- Widen the field of view, then set the exposure factor using the current angle.
- Increase width by 25 percent, then subtract 90 pixels from height.
- Set rays per pixel side, then choose an exposure factor using the current ray count.
- Add height, then choose a field of view using the current height.

The model gets a scene ID, the current film state, and the current request. The prompt gives the allowed fields and operations. The edit uses a single JSON object such as `{"field":"height","op":"add","value":-90}`. Supported operations are `set`, `add`, and `multiply`. The resolver checks the exact keys, allowed field and operation, finite numeric values, legal result range, and whole-pixel or whole-ray results where applicable. A rejected action leaves the current film state unchanged.

## How to score a run

- **First edit** compares the resulting state to the requested state.
- **Follow-up** compares it to the correct answer for the state actually handed to the model. A model can get this turn right after a wrong first turn.
- **Full sequence** requires both turns to pass and the final state to match the reference chain computed from the correct first edit.
- **Rejected actions** counts malformed or out-of-range actions. Track this separately from accepted edits with the wrong field, operation, or amount.
- **Matched pairs** use two independent requests over identical film states. In the axis pairs, the target changes between width and height. In the sign pairs, the amount flips between positive and negative with the field fixed. Score a pair only when both action objects match their respective labels. This measures intent directly and avoids floating-point rounding differences when applying percentage changes to integer dimensions.

The sequence JSONL preserves the source set path, named camera, split, prompt, expected action, actual response, states before and after each turn, and reference state. The model never sees raw scene YAML in this fixture. The source set comes into play during assessment and rendering.

## Local tuning runs

All twelve LoRA runs used the same pinned `mlx-community/Qwen3-0.6B-4bit` checkpoint at `73e3e38d981303bc594367cd910ea6eb48349da8`. The local native MLX runner used `mlx-swift-examples` at `ef1084dd5692611a8758b24b07efdad5404ac3ce` with the [local llm-tool patch](../object-edits/mlx-swift-pilot.patch). The patch supplies prompt masking, adapter loading, and raw Qwen prompt evaluation. See the [build notes](../object-edits/README.md). Each run initialized a new adapter from the same base. Rank was 8, scale 10, and eight layers were tuned with batch size 1 and learning rate 0.0001. Native evaluation used temperature zero, a 96-token limit, and the same raw chat formatting for every adapter. Native output was checked by the fixture after generation. The initial Ollama baseline used constrained decoding and a different runtime.

| Run | Training turns | Steps | Data |
| --- | ---: | ---: | --- |
| Reference | 338 | 512 | The two oracle turns from each training scene |
| Wording and branch variants | 1,736 | 1,200 | Original turns with paraphrases and training states on both sides of each condition |
| Matched axis and sign edits | 3,764 | 1,200 | The 1,736-turn mix with 2,028 matched single edits added |
| Problem descriptions and corrective edits | 5,116 | 1,200 | The 3,764-turn mix with 1,352 matched deficit and excess examples added |
| Explicit direction | 5,116 | 1,200 | Same wording and scene data as the correction run, using increase or decrease with a nonnegative magnitude |
| Contextual correction wording | 9,172 | 1,800 | The explicit-direction mix with 4,056 added descriptions of an excess or shortfall |
| Contextual correction with doubled steps | 9,172 | 3,600 | Same data, base, optimizer settings, and held-out inputs as the 1,800-step run |
| Matched width-versus-height wording | 9,172 | 1,800 | Replaced 1,352 contextual examples with matched axis edits crossed with both directions |
| Follow-ups after wrong first edits | 9,172 | 1,800 | Replaced 792 contextual rows with four copies of 198 labeled turns from 99 training-scene failures |
| Matched condition states | 9,172 | 1,800 | Replaced 1,014 contextual rows with 507 matched pairs differing only in the tested film field |
| Conditional plans | 256 | 1,800 | Specialized adapter translating requests into one predicate and two named actions |
| Independent exposure actions | 1,303 | 1,800 | Conditional plans with independently varied exposure factors, verbal fractions, and clause order |

Reference generation produces 400 labeled turns in total, split 338 train, 34 validation, and 28 test. Use the oracle first result for the second training prompt. Formal evaluation always passes the model's actual first result. Counterfactual branch examples are intentionally supplied as individual turns rather than claimed as naturally reached sequence states.

For a new training run, use the Qwen chat delimiters and empty thinking stub shown in [the native pilot script](../object-edits/run-pilot.sh). Convert the existing labeled turns into the same `{"text":"…"}` form or copy the prepared training files listed below. An example invocation from another checkout:

```sh
mkdir -p "$run_dir/adapter"
printf '%s\n' '{"num_layers":8,"fine_tune_type":"lora","lora_parameters":{"rank":8,"scale":10}}' \
  > "$run_dir/adapter/adapter_config.json"
"$MLX_TOOL" lora train --model "$MLX_BASE" --data "$run_dir/data" \
  --adapter "$run_dir/adapter/adapters.safetensors" --batch-size 1 --lora-layers 8 \
  --iterations 1200 --learning-rate 0.0001 --cache-size 1024 \
  --steps-per-report 100 --steps-per-eval 400 --validation-batches 34 --save-every 400
```

Set `MLX_TOOL` to the patched native binary, `MLX_BASE` to the pinned local checkpoint, and populate `data/train.jsonl` and `data/valid.jsonl` first. Save the input hashes, checkpoint hashes, transcript, and metric summary with every run. There is no released model or GGUF in this fixture.

## Recorded results

The initial constrained Ollama run scored 80/200 first edits, 33/200 follow-ups, and 6/200 full sequences. On the held-out 14, that run scored 0/14 full sequences. In the paired native setup, the untuned base scored 0/14 on both the original wording and first paraphrases. It produced no accepted actions for those native tests, so use the constrained Ollama result as a separate baseline.

| Held-out check | Reference adapter | Wording and branch adapter | Matched-pair adapter |
| --- | ---: | ---: | ---: |
| Original full sequences | 12/14 | 12/14 | 11/14 |
| First paraphrases, full sequences | 6/14 | 12/14 | — |
| Second paraphrases, full sequences | 6/14 | 6/14 | 6/14 |
| Fresh width vs. height pairs, both correct | — | 0/14 | 14/14 |
| Fresh positive vs. negative pairs, both correct | — | 0/14 | 0/14 |

The wording and branch adapter reduced rejections from 7/28 to 0/28 on the second paraphrases. Matched training improved fresh axis actions from 5/28 to 28/28 and fresh sign actions from 9/28 to 11/28. It did not increase full-sequence accuracy on the second paraphrases. For general two-turn use the wording and branch adapter remains the better starting point on this evidence. Use the matched-pair adapter as the axis comparison checkpoint.

One renderer smoke test ran through Azazel. The Webb specimen rendered at baseline, at 48° → 60° field of view, and after exposure rose from 0.4 to 0.5 while keeping the new framing. The original batch assessed scene loadability and scored edits in state. It did not render all predicted states.

## Handoff to another Slayer process on this machine

The Git branch carries selection, reference generation, and the constrained sequence runner. The MLX experiment helpers, datasets, and adapters live in the original experiment workspace. Start from the other Slayer checkout for the core workflow. Use the following directories as read-only inputs and copy the files you need to your own run directory. The scratch shell wrappers assume that workspace's working directory. The Ruby helpers take their input on stdin and accept the fixture script or predictor path as an argument.

All four run directories are under the `scratch/` folder of the original experiment workspace.

| Directory | Useful files |
| --- | --- |
| `slayer-sequences.iyy0xB` | Frozen `scenes.jsonl`, `references.jsonl`, constrained `baseline.jsonl`, `metrics.json`, and per-split chat examples in `tuning/` |
| `slayer-sequence-tune.B2yNAs` | Native `evaluate.rb`, first paraphrase prompts, native baseline, first adapter, training log, and metrics |
| `slayer-sequence-variants.JyiouM` | `augment.rb`, `data-check.json`, second paraphrase evaluator, expanded data, adapter, paired transcripts, and metrics |
| `slayer-sequence-contrast.UtjZd8` | `pairs.rb`, `pairs-test.jsonl`, `eval-pairs.rb`, `score.rb`, mixed training data, adapter, paired transcripts, and metrics |
| `slayer-sequence-correction.3pjvp9` | `corrections.rb`, fresh correction pairs, mixed training data, adapter, regression transcripts, `metrics.json`, and the sign-rule prompt trial |
| `slayer-sequence-direction.hXa9XA` | `protocol.rb`, directional sequence evaluator, matched correction and stress suites, crossed wording test, training data, adapter, and metrics |
| `slayer-sequence-context.P7ACdz` | `augment.rb`, known and fresh pair inputs, evaluation transcripts, `metrics.json`, per-field breakdown, adapter, and live Barkeep capture |
| `slayer-sequence-3600.Kn7mPt` | Training log, saved 1,800-step midpoint, final adapter, frozen comparison transcripts, `metrics.json`, and `midpoint-metrics.json` |
| `slayer-sequence-axis.PnAPWa` | `axis.rb`, held-out axis pairs, 600- and 1,200-step checkpoints, final adapter, axis and regression metrics |
| `slayer-sequence-recovery.de5YbT` | Recovery data generator, actual-and-oracle-state comparison, checkpoints, adapter, recovery and end-to-end metrics |
| `slayer-sequence-branches.2tYh3S` | Matched-state generator, held-out branch pairs, checkpoint snapshots, adapter, `matched-metrics.json`, and regression transcripts |
| `slayer-sequence-plans.oYXsFA` | Plan generator, plan resolver, matched inputs, sequence replays, adapter, metrics, and disjoint train and validation inputs |
| `slayer-sequence-exposure.uWZhxU` | Exposure generator, fresh else-action contrasts, frozen and fresh results, saved 1,200-step checkpoint, and final adapter |
| `slayer-lora-pilot` | `base-qwen3-0.6b-mlx/`, `base-checkpoint.sha256`, and `swift-build/Build/Products/Release/llm-tool` |

For the native sequence evaluator, set `EDIT_TOOL`, `EDIT_BASE`, and `EDIT_ADAPTER` to the binary, base checkpoint directory, and adapter directory. Set `SLAYER_SEQUENCE_EVAL=1`, pass the tracked `run-sequences.rb` as its argument, and stream the full frozen manifest on stdin. It defaults to the test split and preserves original manifest indices. Set `EDIT_REPHRASE=0` for original wording or `1` for fresh wording. Use the evaluator from the run corresponding to the desired paraphrase set.

For matched pairs, use `ruby eval-pairs.rb /path/to/variants/evaluate.rb < pairs-test.jsonl` with those same three `EDIT_*` variables. Use identical pair inputs for both adapters. Save the emitted JSONL for each mode. The contrast run's `score.rb` reads `previous-*.jsonl` and `contrast-*.jsonl` next to itself, using `pairs`, `novel`, and `original` as the three suffixes.

The Webb render recipe, model transcript, original and edited jobs, and three images are under `$SLAYER_RENDER_ROOT/frames/2026-11-28-<owner>-sequential-edits-webb/`. The recipe records how to replay the render through Azazel.

## Sign correction follow-up

The fourth adapter retained the earlier axis result at 14/14 pairs and improved the earlier sign test from 0/14 to 11/14 complete pairs. On the fresh correction test, it handled all 14 deficits and missed all 14 excesses. Every excess response chose the right dimension and added the positive amount. An explicit rule pairing excess with a negative value left those scores unchanged. The original two-turn suite held at 11/14. The reworded two-turn suite fell from 6/14 to 3/14, so keep the wording and branch adapter as the general sequence checkpoint.

## Explicit direction follow-up

The experimental protocol takes `increase` or `decrease` with a finite nonnegative magnitude. The resolver converts that action to a signed delta before applying the existing field and result checks. The run changed the operation contract and action labels on the same 5,116 training rows. Every new action label round-tripped to its original signed label.

| Complete held-out pairs or sequences | Signed correction adapter | Explicit direction adapter |
| --- | ---: | ---: |
| Earlier indirect correction pairs | 0/14 | 11/14 |
| Indirect correction pairs with new amounts | 7/14 | 10/14 |
| Direct increase/decrease controls with those same amounts | 14/14 | 14/14 |
| Original two-turn sequences | 11/14 | 12/14 |
| Second-paraphrase two-turn sequences | 3/14 | 3/14 |

On the earlier indirect test, the new adapter handled all 14 decreases and 11 increases. Applying the new contract in the prompt alone to the signed adapter yielded zero exact actions. On the new-amount test, a crossover gave each scene and amount both indirect phrasings. This exposed a vocabulary limit alongside the two-turn limit. See `crossed-metrics.json` for the paired breakdown. The pipeline change remains experimental and lives in the local run directory. The tracked fixture continues to use the signed operation contract.

Use a larger independent holdout before choosing a release checkpoint. For the next integration comparison, test contextual intent independently from arithmetic and use the frozen two-turn tests to catch regressions.

## Contextual correction follow-up

The 1,800-step run improved the deficit/surplus regression from 6/14 to 8/14 complete pairs and reworded sequences from 3/14 to 6/14. Original sequences moved from 12/14 to 11/14. The fresh wording and amounts tied at 9/14 complete pairs. On those 28 fresh actions, direction was correct on 28, the field on 20, and magnitude on 27. The previous adapter scored 27, 20, and 28 respectively. The biggest observed failure is grounding the references to rows and columns in Slayer's height and width fields. Future tests should vary how an axis is described independently of the direction and amount.

This run changed both the data mix and step budget, so the difference cannot isolate the contribution of additional examples. The same 14 held-out scenes were reused with fresh request wording and amounts.

## Doubling the training steps

The controlled rerun reused the 9,172 training rows and held-out inputs byte for byte. Compared with the previous 1,800-step run, the final checkpoint went from 9/14 to 7/14 on fresh correction pairs, from 8/14 to 7/14 on deficit/surplus pairs, held at 6/14 on reworded sequences, and moved from 11/14 to 12/14 on original sequences. The saved 1,800-step midpoint from this same run already scored 7/14 on fresh pairs and 6/14 on reworded sequences. The two checkpoints matched on aggregate field, direction, and value scores on the 28 fresh actions. This was one rerun on a small holdout.

## Matched axis wording

This run held the 1,800-step budget and the dataset size fixed. The new holdout covered two wording patterns absent from the training mix, using 14 test scenes, both directions, and 28 pairs total. The prior checkpoint got 45/56 axes and 17/28 exact pairs. The 1,200- and 1,800-step checkpoints each scored 48/56 axes and 20/28 exact pairs. Direction and amount were correct on all 56 actions for all three checkpoints.

The 1,800-step checkpoint raised the deficit/surplus regression from 8/14 to 14/14 and original sequences from 11/14 to 12/14. It fell from 9/14 to 8/14 on the older fresh correction test and from 6/14 to 5/14 on reworded sequences. The training mix is useful for axis comparison. The previous contextual checkpoint remains the general reworded-sequence baseline. Follow-up training can use wrong first-turn states generated on training scenes and apply the fixture oracle to each resulting state.

## Follow-ups after a wrong first edit

This pass used logged first-turn failures from the original constrained Ollama baseline. In 53 of the 99 training-scene failures, the correct follow-up action differed from the action for the correct first state. The 198 examples use two phrasings for each failed first state and appear four times each in the training mix. The training objective is to follow the second request on the current state. It does not repair the first edit.

The paired holdout compared 11 actual states with the corresponding 11 correct first states under identical follow-up wording. Against the prior contextual adapter, the new adapter rose from 6/11 to 10/11 on the actual failure states and fell from 9/11 to 7/11 on correct first states. Among the five cases where the answer changed, both adapters scored 0/5 on getting both states right. The normal reworded two-turn score fell from 6/14 to 0/14, and the original wording fell from 11/14 to 8/14. Keep the prior contextual checkpoint for general sequences. The next comparison should train matched states on both sides of each condition with the same request text and require both answers to pass.

## Matched condition states

The run held the step budget and row count fixed. Each new pair has identical instructions and differs only in the film field named by the condition. Training covers angle thresholds, ray-count equality, and height thresholds. The 14 held-out pairs vary wording and threshold together, with seven ray-count pairs, five height pairs, and two angle pairs.

The prior and new adapters each got 14/28 individual actions and 0/14 complete pairs. The new adapter emitted identical action objects for both states in all 14 pairs. On the earlier recovery branch-switch check, both adapters scored 0/5 complete pairs. Reworded sequences held at 6/14 and original sequences improved from 11/14 to 12/14. Deficit/surplus correction pairs improved from 8/14 to 14/14, while fresh correction pairs fell from 9/14 to 7/14.

The next interface comparison can ask the model to emit the predicate and both actions, then let the resolver evaluate the condition. Score condition translation and branch execution separately on the frozen pairs.

## Conditional plans

The specialized planner sees the request text without the film state and emits an `if` predicate and `then` and `else` actions. The experimental resolver checks the structure, evaluates the predicate on the supplied state, and passes the selected edit through the existing bounded film resolver. The reference plans reproduced every expected state. The first training attempt was stopped when duplicate train and validation requests were found. The recorded run uses 256 distinct training and 48 distinct validation requests with no exact overlap.

On the frozen 14 branch-switch pairs, the trained planner got 14 predicates, 12 then actions, and five else actions exactly right. It executed 17/28 states correctly and passed both sides of 5/14 pairs. The untuned plan prompt and the earlier direct-action adapters each passed 0/14 complete pairs. The biggest translation failure was the else action. For example, for the five-ray test the model repeated the half-exposure action for both branches.

The sequence replay kept the contextual adapter's logged first-turn outputs and direct follow-ups. It routed nine known conditional follow-ups per wording suite to the planner. Full sequences moved from 11/14 to 12/14 on original wording and held at 6/14 on reworded requests. The fixture supplied the routing labels. This result measures conditional translation and execution with a known route.

## Independent exposure actions

The specialized planner ran for 1,800 steps on 1,303 unique training requests with 201 disjoint validation requests. The expanded set varies both exposure factors independently and includes both clause orders. Complete frozen pairs improved from 5/14 to 12/14, with 24/28 correct resulting states. The same conditional routing replay improved from 12/14 to 14/14 on original two-turn requests and from 6/14 to 7/14 on reworded requests.

The fresh contrast holds the predicate and then action fixed and changes the else action. Across 28 fresh plans, else accuracy improved from 4 to 21 and exact plans from 3 to 13. Complete contrasts improved from 0/14 to 5/14, while then accuracy fell from 16/28 to 13/28. Automatic routing remains outside this replay. Keep the separate branch scores when testing routing and new phrasing.

## Live progress in Barkeep








The native MLX trainer can publish an optional local progress file while it runs. Use the same total in `SLAYER_TRAINING_STEPS` and the trainer's `--iterations` argument. The default shared snapshot is `$MLX_DATA_ROOT/training.json`. Use `SLAYER_TRAINING_PROGRESS` to choose a separate existing directory for a concurrent run. Wrap the training command like this:

```sh
export SLAYER_TRAINING_STEPS=1200 SLAYER_TRAINING_NAME=Qwen
ruby training-progress.rb "$MLX_TOOL" lora train \
  --model "$MLX_BASE" --data "$run_dir/data" \
  --adapter "$run_dir/adapter/adapters.safetensors" --iterations 1200 \
  --batch-size 1 --lora-layers 8 --learning-rate 0.0001 \
  --steps-per-report 20 > "$run_dir/train.log" 2>&1
```

Point a Barkeep build that supports the feature at the same file with `barkeep strip --training "$MLX_DATA_ROOT/training.json"`. Keep any existing `--render` option to show both. The producer uses a PTY to receive MLX reports promptly even when stdout is redirected. It publishes phase, step, rate, and ETA atomically, refreshes the heartbeat every ten seconds, and preserves the trainer's exit status. Barkeep clears the display after 120 seconds without a heartbeat. This wrapper reports training. A separate evaluator can publish the same snapshot format with the `eval` phase and its own counts.
