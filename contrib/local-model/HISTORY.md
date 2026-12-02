# Local Slayer model: experiment history

This record covers the route from the local Bonsai camera fixture to the verified Qwen3.5-4B human-edit adapter, including the failed continuations, renderer checks, native training fixes and neuron experiments. It was assembled from the preserved receipts on 2026-11-30 UTC. Per-run recipes, raw responses and checksums remain the evidence behind each result.

Set `SLAYER_TRAINING_ROOT` to the shared local training directory and `SLAYER_RENDER_ROOT` to the render archive when resolving the artifact references below. This source copy carries the history and experiment IDs; model weights and machine receipts live in those directories. Use this document for chronology and decisions. Use the operating brief (`$SLAYER_TRAINING_ROOT/slayer-self-refinement-brief.md`) for the workflow, the machine-readable ledger (`$SLAYER_TRAINING_ROOT/slayer-experiment-ledger.json`) for artifact locations and digests, and the source history (`$SLAYER_TRAINING_ROOT/slayer-source-history.txt`) for exact fixture commits. The ledger records filesystem observations; file timestamps do not establish experiment chronology.

The maintained [continuation handoff](CONTINUE.md) is the current operating
guide. The table below describes the starting adapter; later sections record
the qualified readouts, runtime changes, rejected trials and source closure.
Later sections use `MLX_DATA_ROOT` for the same shared training directory.

## Starting adapter and comparison control

| Item | Recorded state |
|---|---|
| Base | Official `Qwen/Qwen3.5-4B`, local BF16 Safetensors |
| Base revision | `851bf6e806efd8d0a36b00ddf55e13ccb7b8cd0a` |
| Verified candidate | domain relevance blend-95 adapter (`$SLAYER_TRAINING_ROOT/runs/qwen35-domain-relevance.6ICk9g/blend-95/adapter/`) |
| Adapter SHA256 | `dd57b004e67b3efcdfb1bf5a879d46607d9e607b3c4d9032413802a03e1cf7c9` |
| Frozen comparison control | model-selected-repaired (`$SLAYER_TRAINING_ROOT/runs/qwen35-reasoned-repair.bIVzG1/model-selected-repaired/`) |
| Control SHA256 | `9ebe262c488688cde38aa8401514871da37c2947e3168df8bebbecc538fb89be` |
| Runtime | `qwen35-local-runtime/llm-tool` |
| Runtime SHA256 | `228b8663c09e054a13ca7b7e4c46a7954b84a5627394dc740eb979ea37329156` |
| Selection receipt | selected-candidate.json (`$SLAYER_TRAINING_ROOT/runs/qwen35-domain-relevance.6ICk9g/selected-candidate.json`) |

| Check | Frozen control | Verified candidate |
|---|---:|---:|
| Original dimension requests | 44/44 | 44/44 |
| Relative-action responses | 16/16 | 16/16 |
| Relevance challenge | 6/12 | 10/12 |
| Separate confirmation | 12/16 | 13/16 |

The relevance and confirmation slices were used while selecting the parameter blend. Treat these scores as selection evidence and retention checks, not an untouched final generalization test. Future promotion requires a fresh locked gate whose candidate outcomes remain closed until checkpoint selection is frozen.

All twelve valid confirmation edits remain correct. The candidate gains one of four unrelated confirmation questions. Eight stock-runtime completion checks match the experiment backend exactly. These are small, scoped results for seven human-dimension fields and two relative-action fields. Repeated regression prompts establish retention. They do not establish unseen scene-family transfer, building design, arbitrary YAML authoring or reliable behavior over a 262k-token input.

The latest continuation is rejected. The verified adapter above remains the starting point. Shared runtime binaries and model aliases have not been replaced.

## 1. The goal and the model taxonomy

The goal is a useful local Slayer operator without paid inference. Efficiency and accuracy are prioritized; reducing disk size is secondary. Scene authoring, scene editing and repair are separate skills, each requiring its own verification. A model's ability to answer trivia is not the acceptance criterion.

The original server identified its model as `Ternary-Bonsai-27B-Abliterated-LowDeg-Q2_0.gguf`. Its saved server metadata reports 26,895,998,464 parameters, 7,154,128,896 weight bytes, 65,536 configured context tokens and 262,144 training-context tokens. These are server-reported properties of that artifact. They do not describe the later 0.6B or 4B checkpoints. Original server receipt (`$SLAYER_TRAINING_ROOT/legacy-qwen06/slayer-specialist/run.8UYlK6/models.json`)

The small sequence model is the separate `mlx-community/Qwen3-0.6B-4bit` checkpoint at `73e3e38d981303bc594367cd910ea6eb48349da8`. The current model is official Qwen3.5-4B BF16 with LoRA adapters. Neither the current adapter nor our neuron tests turn it into a ternary model. No new GGUF export or Hugging Face model publication is recorded here.

Earlier Flan attempts were described as unreliable, and Qwen and Mistral material was asked about. Those remarks motivated the fixture. They are not a scored model comparison in this record.

## 2. A constrained camera fixture before training

The first fixture supplied the trusted scene, front-camera position, aim and ball centre. The model emitted typed JSON; a deterministic resolver applied the action to Slayer YAML, assessed it and drew a CPU preview. This let us distinguish a valid render from the edit the user requested.

Bonsai initially completed six film/camera requests exactly with byte-identical reference PNGs. A transfer test moved the ball and camera. Its first three answers reused the old coordinates. Supplying each example and request with its own scene context fixed all three. A southward example then repaired a regression when moving from a negative Y. The final nine-case Bonsai smoke matched all nine edits and reference pictures.

Ollama's 523 MB `qwen3:0.6b` rendered all nine under the same prompt and grammar, but matched three requests with absolute coordinates. A named-direction action protocol increased this to eight of nine; the remaining miss aimed at the ball centre rather than half a metre above it. Runtime and quantization differ between Bonsai and Ollama, so these measurements are not a controlled speed comparison.

Evidence: preserved specialist notes (`$SLAYER_TRAINING_ROOT/legacy-qwen06/slayer-specialist/README.txt`), [source fixture brief](BRIEF.md), and the archived request, response, assessment and image files beside the specialist notes.

The early Python `lens_probe.py` was a proposed diagnostic entry point. It is not evidence that a fitted lens ran at that stage. Later native integration provides that evidence.

## 3. The first scene, the lookbook and render-backed examples

The request “hey can you create a scene with a blue gas giant orbiting very close to a star” produced a Bonsai plan for a turbulent blue giant and a gold star at two stellar radii centre to centre. The shot was fictional. The camera, exposure and fill were authored for the preview. A first view silhouetted the blue bands; the lit revision made them visible.

The recorded CPU render used 768 by 480 pixels and one ray per pixel side. Azazel job 641 succeeded. The recipe pins Slayer `fb25405da30f763c0d327848536e5e0ff01e0f7a`. This is model-assisted scene construction with explicit human/harness contribution, rather than an unassisted text-to-image benchmark. Render and recipe (`$SLAYER_RENDER_ROOT/frames/2026-11-27-<owner>-qwen-blue-giant/index.html`)

The lookbook work ran the path in reverse: authored images and their scene/job recipes supplied descriptions and model plans, then Slayer supplied the rendered check. Preserved examples include lookbook view 3 (`$SLAYER_RENDER_ROOT/frames/2026-11-27-<owner>-lookbook-view-3/index.html`), view 12 retry (`$SLAYER_RENDER_ROOT/frames/2026-11-27-<owner>-lookbook-view-12-retry/index.html`), and the Heard lantern retry (`$SLAYER_RENDER_ROOT/frames/2026-11-27-<owner>-heard-lantern-retry/index.html`). Recipes distinguish model plans from authored staging choices.

The starter corpus contains twelve Caprica descriptions paired with authored jobs. Its scene-grouped split is six train, three validation and three test. It teaches selection/configuration of existing scenes. Two replays, Azure and Fresno close-up, matched archived reference PNGs byte for byte at 1080 by 960; the other ten passed assessment and had archived references. Five Heard hero candidates require frame/time provenance before admission.

The archive scanner finds PNGs and adjacent YAML, distinguishes declared outputs from weaker basename/adjacency candidates, and exports a disposition for every input. The batch assesses original scenes, rewrites paths to logical roots, groups related source scenes into a split, deduplicates identical answers and records conflicts. Metadata-derived captions are not automatically verified descriptions of the image.

The conversation's “669 plus 15” was an intake estimate. This record does not turn that number into an accepted training-example count without a corresponding disposition/export receipt. The actual 10,499-row later 4B training corpus described below is an edit/plan corpus, not 10,499 verified image captions. [Corpus tools and contract](corpus/README.md)

## 4. The 0.6B object-edit pilot

The next fixture translated an object ID, camera-relative direction and distance into one bounded position change. Seventy-two reference moves covered six synthetic scene families. Three trained the model, one validated it and two held out scene families, distances and wording. The camera and unrelated state stayed fixed.

Under the native MLX comparison, the tuned adapter produced 16/16 exact moves as bare JSON. The base contained the correct three move fields in 16/16; nine passed after removing a single Markdown fence, while seven contained extra fields. An untuned constrained Ollama run also scored 16/16 under a different backend and quantization. This exposed formatting and output constraints as experimental variables.

Two rendered checks moved the blue repeater 25.717 pixels left and the red buoy 33.693 pixels right, while the other object's horizontal centre stayed fixed. All 72 reference edits preserved unrelated scene state. [Object-edit fixture and native patch](object-edits/README.md)

Native MLX Swift Examples was pinned to `ef1084dd5692611a8758b24b07efdad5404ac3ce`. The local patch added prompt masking, explicit adapter loading and raw Qwen prompt evaluation. The pilot used rank 8 and eight tuned layers. The preserved pilot data, native-run receipts and base checkpoint now live under legacy-qwen06/slayer-lora-pilot (`$SLAYER_TRAINING_ROOT/legacy-qwen06/slayer-lora-pilot/`).

## 5. Two hundred scenes and twelve sequence-training runs

The sequence selector deduplicated tracked YAML, required a named camera and assessed standalone CPU loadability. The frozen manifest selected 200 of 325 candidates across 88 inferred families: 169 train, 17 validation and 14 test scenes, with nine test families. Family labels came from path/name rules and need a near-duplicate audit before external generalization claims.

Each request emits `{field, op, value}`. The resolver performs `set`, `add` or `multiply`, validates the result and preserves unrelated film state. Four sequence types cover field of view, exposure, image dimensions and rays per pixel side. The follow-up receives the model's actual first result. Full-sequence success requires both turns and the correct reference chain. Scoring a follow-up alone can hide a bad first edit.

| Run | Training rows | Steps | Main result or limit |
|---|---:|---:|---|
| Reference | 338 | 512 | 12/14 original sequences; 6/14 paraphrases |
| Wording and branch variants | 1,736 | 1,200 | First paraphrases 12/14; second paraphrases 6/14 |
| Matched axis/sign edits | 3,764 | 1,200 | Fresh axis pairs 14/14; sign pairs 0/14 |
| Problem descriptions/corrections | 5,116 | 1,200 | Earlier sign pairs 11/14; fresh deficits 14/14, excesses 0/14 |
| Explicit increase/decrease protocol | 5,116 | 1,200 | Earlier indirect pairs 11/14; direct controls 14/14; reworded sequences 3/14 |
| Contextual correction | 9,172 | 1,800 | Fresh pairs 9/14; reworded sequences 6/14 |
| Same mix, doubled steps | 9,172 | 3,600 | Fresh pairs 7/14; reworded sequences still 6/14 |
| Matched width/height wording | 9,172 | 1,800 | New axis pairs 20/28 versus 17/28; deficit/surplus regression 14/14 |
| Follow-ups after wrong first edits | 9,172 | 1,800 | Actual-state follow-ups 6/11 to 10/11; reworded full sequences 6/14 to 0/14 |
| Matched conditional states | 9,172 | 1,800 | Complete new branch pairs stayed 0/14; original sequences 11/14 to 12/14 |
| Conditional planner | 256 | 1,800 | Complete branch pairs 5/14; predicate 14/14, else action 5/14 |
| Independent exposure actions | 1,303 | 1,800 | Frozen branch pairs 12/14; fresh else contrasts 5/14 |

All twelve runs start a new adapter from the pinned 0.6B base; the table is not a single uninterrupted checkpoint lineage. Rank 8, scale 10, eight layers, batch size 1 and learning rate 0.0001 were held across these runs. The doubled-step comparison reused the same data and test inputs. It gave no broad improvement and is evidence against assuming more iterations alone will fix the limit.

The planner emits a checked predicate and two actions. A deterministic resolver executes the selected branch. A routed replay reached 14/14 original sequences and 7/14 reworded sequences with independent exposure actions. The fixture supplied the routing labels, so automatic routing was not established.

A first planner attempt stopped after duplicate train/validation requests were found. The recorded 256-row run uses disjoint request sets. That interruption belongs in the history; its partial output is not a successful model.

The initial constrained baseline was 6/200 full sequences and 0/14 held-out sequences. The paired native untuned base accepted no actions in the original/paraphrase tests. Different backend constraints make those separate baselines.

A Webb smoke rendered the baseline, widened field of view from 48 to 60 degrees and increased exposure from 0.4 to 0.5 while preserving framing. The 200-scene state-scoring batch did not render every predicted state. Webb comparison (`$SLAYER_RENDER_ROOT/frames/2026-11-28-<owner>-sequential-edits-webb/`)

The [sequence brief](sequential-edits/BRIEF.md) contains the detailed per-test results. Exact historical directories and their copies are in preservation.json (`$SLAYER_TRAINING_ROOT/legacy-qwen06/preservation.json`); use that mapping when an older prose path has stale capitalization.

## 6. Training visibility and persistent state

Barkeep gained an optional training snapshot alongside its render display. The producer writes a JSON snapshot atomically with name, `train` or `eval` phase, processed count, total, timestamp and optional rate/ETA. A PTY wrapper receives native MLX reports promptly, refreshes a heartbeat and preserves the trainer exit status.

The source checkout for the status change is on `feat/training-status` at `2afad90a3f02080455b05594adbe4009190a7b15`. The shared snapshot is `data/training/mlx/training.json`. Barkeep reads it with `barkeep strip --training /absolute/path/to/training.json`. The reader marks stale output after 120 seconds without a heartbeat. Completion uses `done == total` with a valid phase. Evaluation counts are processed cases, not optimizer steps or successful answers.

Training state is directed into this shared directory. Current 4B runs obey that location. This history pass also copied 22 older experiment roots there: 791 files, 538,986,725 regular-file bytes. Every copied regular file matched its source SHA256; symlink targets were preserved. Original paths remain untouched. Compiler build trees were excluded. Preservation receipt (`$SLAYER_TRAINING_ROOT/legacy-qwen06/preservation.json`)

## 7. The move to official Qwen3.5-4B

The larger open-weight base provided an inspectable starting point for native training, adapters and lens work. The source revision is pinned above. A first film/plan dataset used 10,499 unique examples and 235 validation examples. That corpus and its hashes are preserved in first-pass (`$SLAYER_TRAINING_ROOT/runs/qwen35-slayer-first-pass.wLKLWj/`).

The initial native training attempt lacked a gradient for the Qwen3.5 custom Metal GatedDelta kernel. A local patch routed the cache-free training forward through differentiable MLX operations. A two-step smoke completed updates and saved weights before the longer attempt.

The longer attempt saved step 1,750, logged step 1,760 and then aborted after Metal discarded a command buffer as an innocent victim of GPU recovery. On the recorded M3 Max, macOS 27.3 build 26C5047e, the retained logs do not identify an initiating GPU fault or its workload. A 75-step fresh retry completed. It did not reproduce the original elapsed duration or input order and did not establish a cause. Repro record (`$SLAYER_TRAINING_ROOT/runs/qwen35-metal-repro.oAHUab/README.md`)

A strict resume loader then loaded a verified copy of the step-1,750 adapter and froze the base before attaching LoRA. The resume segment requested 8,749 further steps with a fresh optimizer and shuffle. Its exit-status receipt is zero; the final regular progress report is step 8,740. The final checkpoint and checksums are preserved. This is not bitwise continuation of the previous optimizer trajectory. Resume recipe (`$SLAYER_TRAINING_ROOT/runs/qwen35-slayer-resume1750.e6YwP6/README.md`)

Evaluation did not justify replacing the small specialist planner. The broad 4B candidate scored 0/14 full sequences and 0/14 complete conditional pairs. The 0.6B exposure specialist scored 6/14 sequences and 12/14 conditional pairs in that comparison. Model size and low training loss did not establish better task execution. Paired metrics (`$SLAYER_TRAINING_ROOT/runs/qwen35-slayer-eval.VZSc6M/metrics.json`)

The local VLM path also produced a caption for a real rendered image. Retained non-thinking caption (`$SLAYER_TRAINING_ROOT/runs/qwen35-caption-nonthinking.pJxnow/caption.txt`). Caption smoke and the camera-pair work are related inputs; those generated descriptions have not silently become human-reviewed human-control supervision. The larger context configuration has not been validated by these short tests.

## 8. Human forms and the 250-to-275 replay recovery

Human control work bounded the output to stature, shared/left/right canonical chart diameter, and shoulder, hip and nasal breadth factors. These are scene controls with units and anatomical laterality. The model does not receive permission to rewrite the whole scene.

An early 120-step human run and the later step-250 run are separate artifacts. On the 28-case comparison, the base 4B was exact on 26, the tuned 4B on 27, and a smaller comparison model on 24. Adding 25 steps without the later targeted/replay design reduced the 4B result to 25/28. Human comparison (`$SLAYER_TRAINING_ROOT/runs/qwen35-human-controls.GrjvVc/metrics.json`) · plain continuation (`$SLAYER_TRAINING_ROOT/runs/qwen35-human-controls-plus25.DeMTMt/metrics.json`)

| Human-controls variant | Fresh prompts | Original regression |
|---|---:|---:|
| Step 250 | 15/16 | 27/28 |
| Targeted-only 25-step continuation | 11/16 | 16/28 |
| Targeted plus replay, 25 steps | 16/16 | 28/28 |

The replay continuation restarted from step 250 and mixed 25 targeted examples with 75 earlier examples at learning rate 0.00002. It recovered the two measured omissions and became replay275. The 44-case retention floor combines these sixteen and twenty-eight requests. Targeted failure (`$SLAYER_TRAINING_ROOT/runs/qwen35-human-targeted25.yEMVsf/metrics.json`) · replay recovery (`$SLAYER_TRAINING_ROOT/runs/qwen35-human-replay25.oISABV/metrics.json`)

The shoulder-follow-up render preserved the earlier scene while changing its permitted control. Render receipt (`$SLAYER_TRAINING_ROOT/runs/qwen35-human-followup.TJvGAY/`) · matched gallery (`$SLAYER_RENDER_ROOT/frames/2026-11-29-<owner>-human-shoulder-followup/`)

## 9. Verified repair examples and selective rollback

The first self-refinement cycle generated twelve two-turn exact sequences. Ten passed the first turn with one repair allowed, three completed both turns, and three of twelve repair attempts passed. Sixteen distinct verified outputs, including accepted repairs, were mixed with 48 replay examples.

| Variant | Original cases | New fractional sequences |
|---|---:|---:|
| Replay275 parent | 44/44 | 0/4 |
| 25 steps at 0.00002 | 40/44 | 0/4 |
| 10 steps at 0.000002 | 44/44 | 0/4 |
| Keep updates in layers 24–27; restore 28–31 | 44/44 | 0/4 |

All 124 adapter tensors changed in the first student. Restoring later-layer updates recovered the four strict regressions. It did not improve fractional edits, and it did not remove base parameters. The parent remained preferred.

A qualitative shoulder-then-hip smoke rendered six matched views. Replay275 chose shoulders 0.95 to 0.98 and hips 0.97 to 1.02, preserving prior edits and stance. The shoulder change was subtle at 480 by 640. Those chosen magnitudes were excluded from training pending human judgment. Full results (`$SLAYER_TRAINING_ROOT/runs/qwen35-self-refinement.Il5N7y/RESULTS.md`) · gallery (`$SLAYER_RENDER_ROOT/frames/2026-11-29-<owner>-self-refinement-smoke/index.html`)

## 10. Relative actions and Qwen modifying a Qwen adapter

Direct numeric percentage output and a prompt with an explicit arithmetic formula both completed 0/4 difficult sequences. A 1,024-token reasoning repair budget yielded no final answer on its first case. The successful change was the action contract: Qwen emits a field, `set`/`add`/`multiply`, and a value; the resolver performs exact decimal-rational arithmetic before checking the scene.

The parent then completed 4/4 sequences with eight correct first attempts. A larger collection yielded 24 verified model-generated actions across twelve sequences. Fifty training steps at 0.000002 mixed those actions with 72 replay examples. The student scored 40/44 original cases and 8/8 fractional sequences; its parent already scored 44/44 and 8/8 under the same protocol. The protocol gain is not a training gain.

Qwen's controller could propose a bounded list of adapter MLP/attention groups to restore from the parent. The harness validated the proposal and copied tensors into a fresh candidate. Qwen selected layer-30 and layer-31 MLP restoration: twelve of 124 adapter tensors, 565,248 of 4,058,112 adapter parameters. That candidate regained 44/44 and retained 8/8 sequences.

With native lens observations, Qwen instead selected only the layer-31 MLP. The six-tensor restoration fixed three of four regressions and was rejected. After verifier feedback Qwen selected both MLP groups. Its repaired proposal produced a byte-identical adapter to the independently verified twelve-tensor variant. This is the demonstrated bounded Qwen-to-Qwen edit loop; the harness executed the mutation and enforced the checks.

The initial parsed controller proposal and prompt are retained, but its raw-transcript filename was reused by a later lens trial. The reused file is `choose-mask.raw.txt`; its current contents are the later lens-observation proposal restoring only layer31.mlp. The artifact ledger flags this ambiguity explicitly. The later lens and correction transcripts are separate. That is a provenance limitation, not a reason to reconstruct a missing original transcript.

The repaired adapter rendered shoulders 0.95 to 0.9975, then hips 0.97 to 0.99, with six successful Azazel views. Controller and training results (`$SLAYER_TRAINING_ROOT/runs/qwen35-reasoned-repair.bIVzG1/RESULTS.md`) · gallery (`$SLAYER_RENDER_ROOT/frames/2026-11-29-<owner>-refined-qwen-human/index.html`)

## 11. A real native Jacobian lens

The original native lens integration used 31 FP16 matrices of size 2560 by 2560 from the published Neuronpedia artifact, fitted on 417 prompts. A Go converter validates a known archive layout and metadata digest without executing Python or pickle. An owned Swift MLX reader captures residuals and compares the captured and ordinary forwards. The underlying model source license and modifications are recorded beside it.

Calibration passed exact forward agreement and next-token agreement with the existing inference tool on the parent, student and repaired adapter. The layer-30 transported readout sometimes predicts a closing brace when the actual model continues. The smaller lens-informed rollback proposal also failed verification. No causal or accuracy advantage from lens guidance was demonstrated. The original fit's exact base-weight revision is not recorded.

Native lens receipts (`$SLAYER_TRAINING_ROOT/runs/qwen35-native-jlens.91UTHf/RESULTS.md`) · [reader provenance](native-lens/PROVENANCE.md)

## 12. Whole-MLP bypasses and timing

The native ablation fixture skips complete MLP residual branches on inference copies and records actual masks, token IDs, timing and memory. A 160-case screen tested layers 24 through 31 with unchanged/restored controls. Layers 28–30 damaged precision, field names, laterality or inclusion of requested fields. Layer 31 mainly damaged answer formatting; the apparent trivia loss was not evidence that facts had disappeared.

| Full comparison | Dimensions | Relevance | Conditional relative responses |
|---|---:|---:|---:|
| Control | 44/44 | 6/12 | 16/16 |
| Qwen proposal: bypass 24 and 26 | 41/44 | 6/12 | 16/16 |
| Bypass 24 alone | 44/44 | 6/12 | 16/16 |

The two-block proposal was rejected. Repeated warm ABBA measurements gave 67.539 seconds for layer-24 bypass versus 66.834 for control, about 1.06 percent slower. The descriptive case-bootstrap interval includes a tiny speedup and a slowdown. No inference improvement is established.

The first screen had severe time drift, so its timings were excluded from speed conclusions. One owned unbounded process was stopped to add a 512 MiB MLX free-buffer cache budget and drain temporary allocations per case. The partial run and interruption are retained separately. The budget can be exceeded transiently before reclamation. The bounded runtime reproduced calibration completions.

Twenty-two native probes included eight at actual first-divergent saved-token prefixes. Those eight reproduced their saved decisions, but late lens readouts were sometimes wrong. Forced partial responses can mask a free-generation failure. These are diagnostics, not verifier substitutes. Full study (`$SLAYER_TRAINING_ROOT/runs/qwen35-contrastive-ablation.2ugNwN/RESULTS.md`)

## 13. Neuron Explorer, R/J++ and Hedwig

| Resource | What was used | What remains limited |
|---|---|---|
| [Neuron Explorer](https://github.com/lyramakesmusic/neuron-explorer) | MIT source at `7ec363d2d9686802a1b4aa7c6d8a2627b1759159`; four cached indexes/graph/vocabulary files checked against Git blobs | Isolated write labels and static weight links are hypotheses; its Python server was not run |
| [R/J++ release](https://huggingface.co/bubskee/qwen3.5-4b-r-jpp-lenses) | Apache-2.0 release `c1b9747f3861977df31482adc142eb3b38811546`; both approximately 812.7 MB map archives and eleven published checksums verified | Native prompt reader still needs the release's FP32 normalization and tied-head readout contract |
| [Hedwig experiment](https://www.hedwigai.com/blog/qwen-personality-neurons) | Method of shortlisting, actual interventions and matched random controls | Personality steering is not evidence that a named topic can be removed safely |

The R/J++ release pins the same base revision as the local 4B model. Its maps have not silently replaced the original FP16 J reader. The semantic token filter excludes punctuation, so syntax analysis needs a raw view too. Opaque pickle metadata was not executed. No paid service or cloud inference was used for these experiments.

The Explorer indexes nominated L1.N803 for Romania, L2.N8003 for Disney, L2.N7019 for Caesar and L3.N923 for baseball. The owned backend zeros their actual `silu(gate) * up` channels before `down_proj`. It also records unchanged protected channels and the actual echoed mask.

Twelve variants over eight prompts produced 96 token-identical responses. Four matched-layer random units, combined masks and restored controls were included. There were 112 sampled audits with positive original target magnitudes, zero target magnitude after masking and zero protected-channel difference. Audits describe the sampled last forward, not the maximum activation over the whole prompt.

A static graph trace follows 24 direct links per side and the strongest three per hop for two hops. Paths reach direction/geometry write labels such as “left” and “angle.” The graph excludes contextual gates, attention paths and adapted updates; product signs do not establish excitation or inhibition. It is not a removable knowledge tree.

Eight finer probes compare L1.N803, random L1.N4534 and restored controls at two fixed prefixes. Greedy tokens stay unchanged. For `Buch` versus `B`, the labelled-unit ablation changes the logit margin by +0.003426; the random control changes it by -0.021684. The numeric margin changes by -0.000559 versus +0.002833. Restored readouts match exactly. These are relative token odds, not sequence losses or a full target probability. One random unit is not a distributional null result.

Dense channel zeroing does not remove dense matrix work. No useful knowledge erasure, compression or runtime gain has been established. Masks, raw results and margin probes (`$SLAYER_TRAINING_ROOT/runs/qwen35-contrastive-ablation.2ugNwN/RESULTS.md`)

## 14. Teaching the model when to leave the scene alone

The repaired reference invents dimensions or returns an error object on all six pure unrelated questions; it handles six valid edits with distractions. A longer empty-patch instruction scored 43/44 dimensions and did not repair those six negatives, so it was rejected.

The first training attempt added forty fixture-authored empty-target examples twice, 96 scalar replay examples and 24 previously accepted relative actions. Twenty-five steps at learning rate 0.000002 learned all six empty patches but dropped four descriptive dimension cases.

| Attempt | Dimensions | Relevance | Relative responses | Decision |
|---|---:|---:|---:|---|
| First 25-step update | 40/44 | 12/12 | 16/16 | Reject |
| Qwen-selected declarative replay, 25 more steps | 32/44 | 8/12 | 16/16 | Reject |
| Qwen-selected late-MLP restoration | Four regressions recovered | 0/6 pure negatives | Diagnostic only | Reject |
| Investigator balance trial, 200 steps | 2/6 fragile positives | 6/6 pure negatives | Not rerun | Reject |

The balance trial restarted from the reference with forty negatives and 160 positives repeated five times: 840 rows, 4.76 percent negative. The trainer averages masked loss within each answer. A short empty answer gives its first output decision more per-example weight than that decision gets in a long patch. This is a weighting hypothesis; the trial did not isolate a cause. Lower positive-only validation loss did not predict routing accuracy.

A separate clarified-instruction trial also failed and was not substituted for the frozen prompt. Qwen had recommended retaining the reference before the investigator's balance experiment. The later parameter blending was also an investigator choice, not a Qwen-selected operation.

Convex interpolation of corresponding F32 adapter parameters tested strengths 0.25, 0.50, 0.75, 0.85, 0.90 and 0.95. This is neither output interpolation nor a claim that the effective low-rank weight update is exactly linear in that coefficient.

Strength 0.85 passed 44/44 dimensions, 16/16 relative responses and 7/12 relevance, but tied the reference at 12/16 confirmation. Strength 0.95 passed the same dimension/action floor, reached 10/12 relevance and 13/16 confirmation, retaining all twelve valid confirmation edits. Eight normal-runtime completion checks agreed. That is the verified candidate at the start of this record.

The remaining repeated relevance failures are Disney movie questions, which still invent dimensions, and gnocchi, which yields an error object instead of `{}`. Three of four separate unrelated confirmation questions remain unresolved. The original six questions were not training examples. The gain is better measured task routing; it is not proof of forgotten facts. Complete recovery and selection record (`$SLAYER_TRAINING_ROOT/runs/qwen35-domain-relevance.6ICk9g/RESULTS.md`)

## 15. The next continuation and its limit

This history pass continued from the verified 0.95 candidate. It froze eight pairs before training: an unrelated question and the same question beside an explicit legitimate dimension edit. Training used forty new off-task questions, forty corresponding edit-plus-distraction requests and 120 positive replay rows. It ran 25 steps at the smaller learning rate 0.0000005, with no exact evaluation prompt in its training rows.

The parent already passed all sixteen new cases: 8/8 empty patches and 8/8 legitimate edits. This set therefore had a baseline ceiling and could not demonstrate a further gain. It remained useful for preservation.

The new student passed 8/8 empty patches and only 3/8 legitimate edits. On the earlier diagnostic it passed 2/6 fragile positive cases while gaining all six empty patches. The continuation was rejected before spending time on the full 88-case guard. It did not replace the verified adapter.

Eight native probes examined first-divergent saved-token decisions. Seven reproduced the saved decision and all eight matched captured versus ordinary forward evaluation exactly. On a hip statement and two unrelated questions, the update shifted the empty-object versus nonempty-object opening toward `{}` by roughly one logit unit. The late base-fitted lens still preferred the nonempty opening. These observations support investigating a broad empty-patch bias rather than treating every routing miss as a missing topic example.

The parent's nasal-plus-chart omission probe did not reproduce its earlier cached-generation decision: under re-prefill the close-brace token beat the continuation by about 0.003 logit. This case is excluded from causal attribution. Exact captured-forward agreement does not establish agreement between full re-prefill and cached autoregressive execution at a near tie.

New continuation recipe, measurements and limits (`$SLAYER_TRAINING_ROOT/runs/qwen35-paired-relevance.9yxQ9v/RESULTS.md`)

## 16. Reproduction, custody and remaining work

Every new run belongs under `data/training/mlx/runs` with its own copied adapter, recipe, datasets, prompt manifests, raw outputs and digests. Use the managed GPU lane. Read a completed checkpoint copy; do not load another process's actively overwritten adapter. Retain the frozen parent after rejecting a derivative.

The stock CLI accepts the verified adapter with `llm-tool lora eval --model /absolute/path/to/Qwen3.5-4B --adapter /absolute/path/to/blend-95/adapter --prompt @/absolute/path/to/formatted-prompt.txt --temperature 0 --seed 0 --max-tokens 96 --quiet`. The measured human extractor uses raw Qwen chat delimiters and an empty thinking stub. Different prompt wrapping is a different experiment. The exact executable path and digest are in the selection receipt.

The permitted Python entry point is disabled, so the implemented training, inference and lens workflows use native MLX, Go and Ruby without executing Python or pickle. Native builds use the matching Swift/Xcode toolchain. Fixture commands and flags use the project's command machinery. Application renders use Azazel and appear under `renders/frames` with provenance; `renders/latest.html` is the usual gallery entry.

The local base shards and frozen control retained their original digests after the ablation/training study. Integrity receipt (`$SLAYER_TRAINING_ROOT/runs/qwen35-contrastive-ablation.2ugNwN/final-weight-integrity.json`). The ledger pins adapter snapshots and important receipts. It is an inventory, not an assertion that all experiments passed.

The completed fixture code before this documentation pass is on Slayer's branch `feat/slayer-sequential-edits` at `5889d7be6fbf3f347c34ed249773f905769f0f7b`. Earlier scoped Go tests/vet, native builds and standard Game builds passed. This history adds documentation; it does not claim a new full repository release gate, merge or distribution. Releases and external publication are the maintainer's. The source copy of this history and native gradient audits were added for branch review at the user’s request. Shared runtime binaries and model aliases remain unchanged.

The next controlled investigation is the routing objective: measure the first output decision separately on valid targets, pure unrelated questions and paired mixtures; compare an update that preserves those contrasts with the current per-answer mean-loss objective. Freeze a fresh test with demonstrated baseline failures before further tuning, retain the 44-case floor and complete relative-action checks, and compare actual cached generation as well as probes. The native FP32 R/J++ reader remains unfinished. Wider scene families, autonomous repair, architecture planning, long context, model compression and public model distribution each require their own evidence.

## 17. Controlled loss normalization and Qwen-selected update constraints

The next comparison retained the exact 200 paired/replay rows and 25-step, 0.0000005 budget. Private native trainer copies fixed Swift shuffle and MLX seed to 2026113002. Actual row indices and tokenizations matched across arms. Analytical gradient tests passed and deliberate denominator/mask faults were detected. Four untrained runtime parity checks passed.

Empty answers have three supervised tokens; nonempty answers average 20.43125. Their combined corpus mean is 16.945. Per-answer mean loss gives forty empty openings a summed coefficient of 13.3333 versus 8.43969 for 160 nonempty openings. Dividing all masked token sums by the corpus mean changes those coefficients to 2.36058 and 9.44231. These are objective coefficients, not actual gradient magnitudes or a complete explanation of Adam behavior.

| Arm | Fragile valid edits | Old unrelated | Development unrelated | Development valid edits |
|---|---:|---:|---:|---:|
| Unchanged reference | 6/6 | 4/6 | 13/16 | 16/16 |
| Per-answer mean control | 2/6 | 6/6 | 16/16 | 12/16 |
| Corpus-token mean | 5/6 | 5/6 | 13/16 | 16/16 |
| Token mean plus constrained updates | 5/6 | 6/6 | 13/16 | 16/16 |

Qwen selected a mask on layer-30 and layer-31 MLP adapter updates after seeing the controlled comparison. The harness resolved the validated groups to twelve tensors and projected their gradients to zero before fresh Adam updates. All twelve final tensors remained byte-identical to the parent and the other 112 changed. Pass-through and all-zero gradient mutants failed their audits. Dense gradients were still computed; no inference-cost saving is claimed.

Token normalization preserved more measured behavior than the sequence control, but the compound nasal omission remained and the new negatives did not improve. Every arm failed the preservation floor. The larger guard and student confirmation were not run. The verified blend-95 adapter remains unchanged. Full controlled comparison and source provenance (`$SLAYER_TRAINING_ROOT/runs/qwen35-loss-normalization.c0jOmx/RESULTS.md`)

## 18. Review feedback, locked gates and longer fitting

Review identified the selection bias in treating the small blend-selection slices as a final test. The history now labels those results as selection evidence. The fresh gate policy is frozen before candidate testing. It targets 24 distinct baseline-failure families with successful companion edits, selected from a prehashed 240-request parent-only pool. At least six failures must be repaired and all companions retained. Candidate choice and hashes are fixed on open data before a single gate attempt. The gate is not reused as a tuning slice.

The ledger separately flags the reused raw controller transcript with evidence hashes. Its present contents belong to the later one-group lens proposal. The initial prompt and parsed two-group proposal remain preserved, while the original raw completion is unavailable at that reused filename. A documentation-only source follow-up was pushed at `5969aa0b7bee0a7d426548cc5df5d55b2b5e9d76`.

The 25-step domain curriculum retained the six fragile edits but regressed a known development question and left novel negatives unchanged. It was rejected and its unnecessary full guard stopped with partial results retained. A fit check found only four of forty new negatives and five new positives had been visited; even seen positive targets stayed 2/4 correct. The subsequent `qwen35-domain-epochs.R5nh2O` trial therefore trains the same fixed data for 400 steps. The actual row log confirms two complete permutations of all 200 rows. Eight snapshots were saved, and the final snapshot matches the final adapter. Checkpoint evaluation and selection remain open development work; no new candidate is promoted by training loss.

An untuned-base control is also prepared under the same 184 open prompts and strict verifier, with no LoRA module loaded. It requires stock-runtime calibration before its main comparison. Output-vocabulary projection is a planned efficiency study; no speedup from it has yet been measured or claimed.

## 19. Two complete curriculum epochs: sparse exposure ruled out, retention still fails

The 400-step run (`$MLX_DATA_ROOT/runs/qwen35-domain-epochs.R5nh2O/RESULTS.md`) repeated the same constrained token-loss curriculum from a fresh blend-95 copy and preserved eight 50-step snapshots. Logged row indices verify two complete permutations of the 200 training rows. All eight checkpoints learned the six old empty-target requests, but none retained all six fragile valid edits: scores were 3, 3, 5, 4, 4, 4, 5 and 5 of six. The hip request slayer-13 failed at every snapshot. The selector rejected all eight before development/full regression evaluation; the fresh failure gate remained unused. Twelve protected adapter tensors stayed byte-identical at every checkpoint, while all 112 unprotected tensors changed. Decreasing training/validation loss did not override the behavioral rejection criteria.

The initial fresh-gate baseline pool contained forty new rendering-concept families, each with three unrelated/valid-edit pairs. Only thirteen families supplied a failed negative with a successful companion, short of the frozen twenty-four-family requirement. The original status (`$MLX_DATA_ROOT/runs/qwen35-locked-gate.0sw6ID/initial-pool-status.json`) is preserved. A locked supplement policy (`$MLX_DATA_ROOT/runs/qwen35-locked-gate.0sw6ID/supplement-policy.json`) adds forty architecture, astrophysics and physical-concept families before any candidate gate attempt. The twenty-four-family and six-repair floors remain unchanged. This is an adversarial baseline-selected tail test within the existing seven-field extractor, not a population estimate or an unseen scene-family evaluation.

## 20. True untuned-base comparison on the current open interface

A real no-adapter control (`$MLX_DATA_ROOT/runs/qwen35-base-control.l3IGJv/RESULTS.md`) scored 93/184 versus blend-95's 167/184 on identical open requests and the strict verifier. The adaptation repaired 74 cases and lost none of the base's successes. Two ordinary stock-runtime completion calibrations matched exactly before the full run. Native loading used adapter:nil; the stock calibration's deliberately absent adapter path also loads the actual base. Earlier base4b receipts used the same absent-path behavior, so they remain valid historical controls.

The base scored 33/44 original dimensions, 6/12 old relevance requests, 16/16 conditional actions, 10/16 earlier confirmation, 7/16 paired continuation, 8/32 development, 4/16 later confirmation and 9/32 novel curriculum requests. These are selection/development slices and frozen conditional action prompts, not untouched tests or independently rolled-out sequences. The adaptation helps this interface substantially; remaining routing failures do not imply the tuning achieved nothing, and a successful local control does not establish general Slayer competence. No fresh failure gate was opened.

## 21. Output-head specialization saves measured native inference work

The corrected projection trial (`$MLX_DATA_ROOT/runs/qwen35-output-head-fixed.20261129-28435-1dttwxq/RESULTS.md`) compared four modes on all 184 open cases: original full-sequence head, last-position-only full head, full head with a vocabulary mask, and actual selected-row multiplication with scattering into original token IDs. All retained 167/184 correct requests, with no repairs or losses. The first two reproduced every historical token sequence; masking and selected rows changed two already-failed completions without repairing them. A good analytical audit, three injected faults and six exact runtime calibrations preceded the comparison. The initial scatter-rank failure remains in its separate run.

The output vocabulary contains 1,741 of 248,320 tokens, derived from the numeric patch/action schema, JSON/numeric fragments, one-byte ASCII fallback and EOS rather than evaluation answers. Input embeddings and checkpoint weights remain intact. This restricts output work in the current interface; it does not erase knowledge or establish smaller weights.

A preregistered eight-case benchmark ran 192 inferences: 64 warmups and 128 measured observations across four same-process ABBA comparisons, using fresh per-case caches and a 512 MiB MLX cache budget. Every repeated benchmark token, text and termination decision matched. Original-to-selected-row mean warm cost fell from 3,638.84 ms to 2,103.82 ms, a 42.18% reduction with case-bootstrap 95% interval 39.05% to 44.88%. Last-position projection alone saved 2.36%; masking alone established no saving. Process-wide peak allocation is cumulative and cannot establish per-mode memory. This is a bounded native fixture result, not stock-runtime deployment, a checkpoint-size reduction or untouched generalization. No alias changed and the checkpoint gate stayed unused.

## 22. Qwen's behavior-only rollback and a matched random control both fail preservation

The behavior-only curation run (`$MLX_DATA_ROOT/runs/qwen35-adapter-curation-behavior.20261129-33302-16vkg6w/RESULTS.md`) generated a uniquely preserved strict JSON proposal after twelve parent/student controls matched historical outputs. Qwen selected layer-24 attention for restoration from the parent into the rejected 400-step student. The seeded, kind/shape/dtype/key-suffix-matched random control selected layer-26 attention. Exact tensor-copy custody passed its independent byte-layout test and three fault checks.

Both rollbacks still failed the hip-width request. They retained two negative repairs but were rejected at the diagnostic floor, before full development/open evaluation or the fresh gate. No R/J++ readout was used, so this is not a lens-guided comparison. The older two-arm curation plan was prepared but never executed and explicitly points to this separate experiment. The parent remains the reference.

## 23. Production-synchronized capture resolves the cached nasal near tie

A standalone cached-state audit (`$MLX_DATA_ROOT/runs/qwen35-cached-capture.20261129-40770-um2e5t/RESULTS.md`) now reproduces all thirteen historical next-token decisions without lens maps or altered output projections. At every production-synchronized prefill/decode step, captured and ordinary paths with independent caches have exactly equal logits. Saved continuation prefixes were also verified to have been greedy. Thirty-two raw final-position states per request are preserved with payload hashes, shapes and finite checks.

For the parent's ten-token nasal-plus-chart prefix, cached execution continues with token 1288 while full re-prefill closes with token 92. The cached continuation margin is approximately 0.000086; maximum cached-versus-re-prefill logit difference is 0.03998041. The student closes in both modes. This establishes separate cached evidence and does not retroactively make the earlier re-prefill attribution valid. First-token routing, cached continuation, re-prefill and an FP32 lens readout remain distinct measurements.

## 24. Published R/J++ norm discrepancy remains unresolved

The exact approved R/J++ map payloads and the analytical FP32 equation passed custody and scalar audits, but the original native run stopped at its publication-statistics guard before any of thirteen model probes. All 62 published maxima match, but zero published Frobenius norms match at the frozen tolerance. Native GPU and independent CPU Float64 values agree to relative error below 0.0000001; the publication differs by up to approximately 0.000660. Sequential Float32 accumulation also fails to reproduce the publication values.

A separate preregistered reduction-order check (`$MLX_DATA_ROOT/runs/qwen35-rjpp-reader.20261129-9122-60izao/norm-reference-order/RESULTS.md`) tested one documented PyTorch v2.9.0 contiguous CPU norm order with 16-lane Float32 vectors. It also matched zero of 62 values at the unchanged tolerance and zero bit-exactly. Independent positive, tail/nonfinite and three mutation checks passed. The historical publication runtime/ISA is unknown. No adaptive vector-width search was performed, no original threshold was relaxed, and no full native R/J++ calibration or model benefit is claimed.

## 25. A trained task readout targets the remaining empty-patch boundary

Across the current 184 open cases, every one of 126 actual edit/action requests is correct and all seventeen remaining failures expect an empty patch. A separate experiment therefore freezes Qwen and blend-95 and trains a small supervised no-op readout on native final normalized decision features. This is a task head, not J-Lens, base-knowledge erasure or a LoRA-only/GGUF drop-in.

The policy and second data revision were locked before any feature extraction or fit. Six hundred training rows include 240 no-ops and 360 valid edits, drawn from the exact earlier training corpora plus matched numeric-context distractions in both classes. No exact open prompt or closed-gate case is included. Four ridge coefficients are fixed in advance; a shuffled-label control preserves class counts. Each fit has 2,561 learned parameters, an unpenalized intercept and an exact Float64 solution exported as Float32. Independent solver/readout audits and all six deliberate faults pass their expected checks.

The exported Float32 readout scores match independent CPU dot products to below 0.000000000000002. Calibration uses only open data: maximum score on the 126 valid requests plus a fixed 0.01 guard band. Replay against saved parent completions predicts 184, 183, 181 and 178 correct cases for coefficients 0.01, 0.1, 1 and 10, versus 167 with shuffled labels. Those are selection replay results, not actual cached generation or untouched validation. Open positive retention is partly built into the threshold calibration, so the untouched failure gate is essential for assessing transfer. Full native generation is running under all six variants, including a disabled-router control.

The runtime records task-head-produced literal empty patches separately from model-generated tokens and EOS. Any candidate must retain all old successes in actual generation, freeze its full base/LoRA/head/backend/protocol identity, then face the same one-attempt 48-case failure gate. A new architecture-aware gate runner shares the original exclusive attempt latch and unchanged six-repair/all-companion floors. Its absent-plan anti-test refused before consuming an attempt. No candidate has been promoted.

The first trained head (coefficient 0.01) completed actual native execution at 184/184 under a copied strict verifier: 58 explicit task-head no-ops and 126 original decoder completions, with all seventeen former failures repaired. The other comparisons and final selection are still running. This remains open selection evidence; the untouched gate has not yet been opened. The receipt is observations/first-head-184/completed.json in the no-op-head run.

## 26. The frozen task readout passes the untouched failure gate and real renders

The complete native comparison (`$MLX_DATA_ROOT/runs/qwen35-noop-head.20261129-81821-1simcif/RESULTS.md`) evaluated 1,104 records. Correct counts for the disabled router, ridge coefficients 0.01/0.1/1/10 and shuffled-label control are respectively 167, 184, 183, 181, 178 and 167 of 184. No arm loses a parent success. Every feature hash and original decoder branch matches the frozen source. The fixed selector chooses coefficient 0.01 with seventeen repairs; its full identity was frozen before the first gate request.

The one-use fresh gate (`$MLX_DATA_ROOT/runs/qwen35-locked-gate.0sw6ID/gate-result.json`) passed at 06:44:47 UTC: 24/24 baseline failures repaired, 24/24 valid companions retained and zero old losses. The original decoder first reproduced all 24 failures and 24 successes in the same native process. The gate's attempt is consumed and its families remain quarantined, despite the pass. These are baseline-selected adversarial request families within the seven-field human interface, not a population or unseen scene-family estimate.

The actual saved model hip patch was then applied to a trusted neutral-adult scene: hip ratio 0.97 to 1.04, with all other paired controls preserved. The actual Disney/gnocchi empty patches preserve the complete scene. The first assessment failed solely because the standalone process lacked SLAYER_CACHE; the failed setup is preserved. With the shared paths explicit, four shots succeeded through Azazel. The inherited front camera clipped the crown; raising its position and look target identically in both scenes corrected presentation without changing the model patch. The final four shots (jobs 1000-1003) succeeded and were visually inspected, with image hashes and dimension checks recorded. Their gallery (`$SLAYER_RENDER_ROOT/frames/2026-11-30-<owner>-qwen-noop-head-framed/index.html`) appears in latest.html. The final recipes are committed locally in the isolated renders worktree at 8fc350a211fefe17e1b75d188b2b081061d7b27b; no renders remote is configured.

The deployed validation client and v1 shared queue were identified, preventing an incompatible newer-client submission. Worker starts/restarts were explicitly authorized as needed for this work, so future drains need no repeated approval. Existing caps, shared queue and pinned executables remain in force. Stock original-decoder parity is queued behind the separate full-vocabulary performance study; the shared model alias remains unchanged.

The efficiency study now tests a persistent Float32 full output matrix, preserving all 248,320 tokens and adding about 2.54 GB of persistent projection storage. A separate original-J diagnostic is queued on thirteen already-verified cached cases, with direct and seeded channel-permutation controls. It must pass all final-state calibration checks before producing layer readouts. It uses the older pinned F16 J maps, not the unresolved R/J++ release, and makes no early-exit or causal-pruning claim.

## 27. Stock parity completes; unrestricted output caching lowers measured cost

Eight original-decoder branches match stock CLI completion text exactly. Together with the completed open comparison, consumed fresh failure gate and inspected Slayer renders, this completes the planned frozen-interface task-head qualification. The stock CLI does not implement the added head, and no shared alias changed.

The separate full-vocabulary cache (`$MLX_DATA_ROOT/runs/qwen35-full-head-cache.20261130-7677-k5nvpq/RESULTS.md`) preserves exact tokens/text/completion on all 184 old and 128 fresh requests across three modes. Its 96-record warm ABBA study measures 44.33% lower original-to-cache cost (3.08177 to 1.71555 s), case-bootstrap 95% reduction interval 42.88%–45.16%. All 248,320 tokens remain; the extra persistent allocation is 2,542,796,800 bytes. Setup and cumulative peaks are reported separately. This is runtime equivalence and selected-case performance, not accuracy improvement or smaller weights.

## 28. Cached J transfer is mostly indiscriminate; actual source-context actions expose a new limit

The original-J diagnostic (`$MLX_DATA_ROOT/runs/qwen35-cached-j-task-readout.20261130-33030-cii43d/RESULTS.md`) passes final-state calibrations and all four parent feature hashes. Direct earlier-layer transfer always predicts no-op, scoring 6/11. Jacobian layer 12 reaches 8/11; the other layers score 6/11. One permuted-control layer scores 0/11; the others 6/11. No layer was selected for an intervention. Primary reference code confirms transport orientation but provides no guarantee that the adapted final-layer task classifier transfers. The unresolved R/J++ guard remains failed and separate.

The actual-state sequence check (`$MLX_DATA_ROOT/runs/qwen35-sequential-context.20261130-91111-1i4n0o/RESULTS.md`) completes only one of ten open profiles. Nine first turns confuse set-to-1.04 with multiply-by-1.04. The one surviving profile passes its unrelated no-op and relative shoulder edit. Actual accepted state feeds subsequent prompts; no retries, repairs or gold substitutions occur. The sealed ten-profile confirmation remains unused. This supplies a specific next training target without changing the successful frozen-interface baseline or reopening its consumed failure gate.

The output-cache memory record was tightened after inspecting allocator samples:512MiB is a configured cache target, and MLX documents temporary excess. The shared-process benchmark allocates the persistent matrix for every arm;2.54GB is extra persistent storage, not an isolated process-peak difference. Allocator observation (`$MLX_DATA_ROOT/runs/qwen35-full-head-cache.20261130-7677-k5nvpq/cache-limit-observation.json`) preserves per-mode samples without relabeling them as peaks.

## 29. Qwen chooses operation replay; auditing corrects the next fixture

The local adapted Qwen selected balanced_operations with replay from three bounded curricula. The training run (`$MLX_DATA_ROOT/runs/qwen35-context-operations.20261130-074625-5d0e8d/README.md`) resumes a separate parent copy for 736 updates on 368 rows: 144 balanced set/add/multiply requests, 24 context no-ops and 200 prior replay rows. The actual row log confirms two complete permutations and four snapshots. All 124 adapter tensors changed, exclusively in layers 24 through 31; base, parent and input hashes remain unchanged. The final adapter digest is 8e2eafb30374a05cbbdd472efa3cc2b75bad4b6d24d150bc94aeff672570168a. Training completion is not behavioral acceptance.

Before checkpoint inference, an audit found only ten unique prompts in 18 development rows and twelve in 24 sealed rows. The number expansion used the linear row index instead of the numeric-group index. Only the verified waiting evaluator was cancelled, before its start latch. Original data and refusal receipts remain preserved. The separate evaluation revision (`$MLX_DATA_ROOT/runs/qwen35-context-operations-eval.20261130-080613-06e846/README.md`) locks 34 unique diagnostics and 24 unique confirmation prompts before testing any checkpoint. It retains the all-184 preservation floor, permits at most two full guards, and requires at least six fresh parent failures before one candidate confirmation. The consumed no-op gate remains quarantined. This tests operation requests within the human interface, not unseen scene families.

Earlier task features (`$MLX_DATA_ROOT/runs/qwen35-early-task-features.20261130-075831-2aead5/README.md`) use fixed depths 7, 15 and 23 with direct/J/permuted maps. All 784 final-feature hashes must match before fitting 45 ridge/control heads. No early exit is implemented. The direct entry point (`$MLX_DATA_ROOT/runs/qwen35-single-operator.20261130-081202-f403c4/README.md`) removes comparison generation and makes persistent caching optional. Its request and caller tests pass; exact native qualification and separate-process memory/timing remain pending.

## 30. Composition preserves the operator and its speed benefit

The composed runtime (`$MLX_DATA_ROOT/runs/qwen35-composed-operator.20261130-075153-4bdbe0/RESULTS.md`) completed at 08:47:05 UTC. All 184 old headed answers reproduce the qualified operator, and all 128 fresh requests match under original/cached projection. Responses, routing scores and feature hashes are exact.

The selected eight-case benchmark measures 44.08% lower warm cost, from 1.73502 to 0.97018 seconds, with a case-bootstrap 95% reduction interval of 33.49% to 46.03%. Its four no-op requests already bypass projection and change little; the mean describes this four-edit/four-no-op mixture. Full vocabulary and model/head parameters remain unchanged.

Persistent storage increases by 2,542,796,800 bytes. The shared-process study preallocates the matrix for every arm, so it cannot establish net per-arm memory peaks. The direct entry point and separate-process memory study remain pending. Earlier-feature calibration is now running; operation checkpoint evaluation follows it in the GPU queue. No alias changed.

## 31. Direct execution qualifies with separate-process memory evidence

The direct operator (`$MLX_DATA_ROOT/runs/qwen35-single-operator.20261130-081202-f403c4/RESULTS.md`) passed at 09:32:55 UTC. All 624 records match prior headed outputs, features and scores across two cache settings and 312 requests. It requires one actual inference per request and no comparison decoding. The fresh requests measure runtime equivalence, not new accuracy.

Four fresh processes in original/cache/cache/original order measure 41.57% lower warm cost: 1.69292 to 0.98921 seconds, with a case-bootstrap 95% reduction interval of 34.36% to 43.59%. The eight-case mix includes four no-ops that already bypass projection. Cached process MLX peaks are about 12.372 GB against 11.310 GB uncached, about 1.061 GB higher in these runs. Persistent matrix storage remains 2.543 GB; it is not equivalent to net peak growth. Startup, verification, queue wait and projection setup are separate from warm cost. These are MLX allocation metrics, not OS resident memory.

## 32. Operation replay regresses retention; earlier features motivate a new test

The corrected operation evaluation (`$MLX_DATA_ROOT/runs/qwen35-context-operations-eval.20261130-080613-06e846/README.md`) rejects every snapshot. Parent headed accuracy is 34/34 versus 31, 31, 33 and 31. The same old hip edit fails at every checkpoint. No full preservation guard or sealed confirmation was opened. All 18 rewritten operation probes already pass the parent, showing that those probes did not reproduce the original source-state failure. The replay audit contains none of the six fragile exact prompts or same-target answers; accepted original completions are now curated separately for possible future replay, not claimed as unseen evaluation.

The earlier-feature study (`$MLX_DATA_ROOT/runs/qwen35-early-task-features.20261130-075831-2aead5/README.md`) reproduces all 784 final feature hashes and completes 45 fits. At ridge1 the direct layer7 head catches all 58 old no-ops, compared with 53 through original-J, 58 through a permuted-J head and zero under shuffled labels. Thresholding partly calibrates in positive retention. A retrained head can relearn an invertible transform, and J shows no advantage here.

Local Qwen selected direct layer7 for a separately frozen native prefix experiment (`$MLX_DATA_ROOT/runs/qwen35-early-prefix.20261130-085928-d152b8/README.md`). Its implementation must preserve one shared prefill mask/cache context, prove actual block-call counts, pass injected-fault refusals and preserve old outputs before an independent gate. A fresh quoted-command pool produced 25 eligible failed-negative/successful-companion families; the frozen policy keeps the first 24. Its original Ruby2.6 report step failed at filter_map after all 336 parent records completed. Equivalent map.compact postprocessing recovered selection without rerunning inference or changing policy; the original immutable source and raw data are retained. No early-exit qualification or speed claim exists yet.

## 33. Defining the reference-body multiplier repairs the exact diagnostic

The taxonomy diagnosis (`$MLX_DATA_ROOT/runs/qwen35-action-taxonomy.20261130-092018-ae230a/RESULTS.md`) reproduces the historical first-turn failure exactly. “Set the hip breadth multiplier” passes 1/10 original states; replacing multiplier with ratio passes 10/10. The precise definition passes all 40 noun/operation controls. A word-count-matched neutral note passes 0/10 multiplier setters and preserves other cells. It is not tokenizer-length matched. Both actual raw and headed variants agree across 120 prompts, and no task-head false no-op occurs.

This supports a reference-body versus current-state language ambiguity, not a neuron-level explanation. No weights changed. The next actual-state experiment (`$MLX_DATA_ROOT/runs/qwen35-context-definition.20261130-095817-85d2d9/README.md`) freezes the exact definition, old action preservation, ten open rollouts and one fresh 24-profile confirmation before testing. It requires an adequate parent failure baseline and complete candidate rollouts. It does not reuse the original sealed states or earlier consumed gates.

The canonical human-patch caller also passed its live positive smoke at 09:56:25 UTC. Its actual returned patch is hip_breadth_ratio 1.04; the retained call receipt explicitly marks shape validation, no Slayer assessment and no automatic training acceptance.

## 34. The earlier readout repairs fresh failures and reduces no-op work

The native prefix experiment (`$MLX_DATA_ROOT/runs/qwen35-early-prefix.20261130-085928-d152b8/RESULTS.md`) passes all 936 preservation records, then repairs 20/24 fresh quoted-command failures while retaining 24/24 valid companions. Four chart-related negative requests still fail. The one-use gate and all 336 screened requests remain quarantined. A provenance sidecar clarifies that these are 336 request rows across 56 field/template cells, not 336 independent families.

Actual early exits construct eight block calls instead of 32, have zero model-generated tokens and report no fabricated final computation. Three native implementation faults and the CPU schedule/record faults are caught. The original benchmark wrapper fails before native inference on internal Symbol/String metadata; a separately identified correction preserves the preregistered design and unchanged native binary.

The corrected 96-record warm study reduces selected no-op cost from 183.117 to 55.160 ms, 69.88%. Edit means are essentially unchanged; no edit speedup is established. The four-edit/four-no-op mixture improves 6.83%, with case-bootstrap 95% reduction interval 1.35% to 31.87%. Both arms already cache the full vocabulary. This is per-arm research execution, not startup-inclusive launcher performance or model shrinkage. A separately tested single-response port is pending; no shared alias changed.

## 35. Actual-state protocol trials preserve their failures

The first definition trial passes 16 old actions, then fails on a Ruby case-key mismatch before applying any state. A separate wrapper revision (`$MLX_DATA_ROOT/runs/qwen35-context-definition-rev2.20261130-102804-b4b928/RESULTS.md`) preserves unchanged wire bytes, reuses the original actual Qwen proposal without resampling, reproduces all 16 records and completes 8/10 actual three-turn sequences. Both failures occur on unrelated-question turns; all reached set and relative edits pass. Its fresh confirmation remains unopened.

An explicit action-or-empty rewrite (`$MLX_DATA_ROOT/runs/qwen35-context-contract.20261130-103205-e3ebc9/RESULTS.md`) loses all 16 old actions by emitting dimension patches rather than action objects. A minimal appended rule (`$MLX_DATA_ROOT/runs/qwen35-context-contract-minimal.20261130-103501-a21d36/RESULTS.md`) retains 11/16. Neither invokes task-head no-op routes on those action failures, so these are decoder-format regressions. Both are rejected before further rollout or confirmation. No verifier floor changes or prompt tuning follows gate exposure.

## 36. Self-teacher data and a separately authored training control

Forty actual raw-decoder answers generated under the precise definition pass exact decimal verification. Their distillation dataset (`$MLX_DATA_ROOT/datasets/definition-distillation.20261130-101007-8f4d64/README.md`) explicitly pairs them with the original instruction and identical source/request. It does not claim the answers were generated under the original prompt. Adding 126 accepted parent completions and 48 extra copies of six fragile edits gives 214 rows, with nine copies of each fragile edit. No head-produced empty patches or gate rows enter training.

The local controller votes retain_reference, and that original experiment does not train. Its evaluator refuses before inference or gate consumption. A separately identified researcher control (`$MLX_DATA_ROOT/runs/qwen35-distillation-control.20261130-103849-fe5368/README.md`) then tests the same bounded recipe: 428 updates, two full passes, learning rate 1e-7 and snapshots at 107/214/321/428. This is an authored comparison, not a resampled model proposal. The original vote, transcript and untrained directory remain intact. Its separately frozen evaluation keeps every original preservation and fresh-gate floor.

Training completes at 10:47:42 UTC. The row log verifies two complete 214-row permutations. Every snapshot changes all 124 adapter tensors, exclusively in layers 24 through 31, preserving shapes, Float32 dtype and finite values. Post-training base, parent and final-head hashes remain unchanged. Final adapter SHA is 60e43b7887d0c800822ec743886863b216442957f1b52b90d3baff0a92575bd1. Behavioral selection is running; no accuracy improvement or promotion follows from training loss or weight changes alone.

At 11:23:16 UTC, behavioral selection (`$MLX_DATA_ROOT/runs/qwen35-distillation-control-eval.20261130-103849-808dcf/RESULTS.md`) rejects all four snapshots. Parent headed accuracy is 45/54 and every snapshot remains 45/54. All retain the six fragile valid edits but none repairs the nine multiplier-setter failures. Raw accuracy falls from 42/54 to 37/54 because old no-op responses worsen; the existing readout protects those eight headed cases. No full 184-case guard or fresh confirmation is opened. The keep-reference proposal agrees with this measured outcome for one recipe, not a general controller-reliability claim.

The next separately frozen experiment trains small action-intent readouts over unchanged model features. Six hundred balanced source-context examples match set/multiply factors and source states; 96 open checks and a separate 96-case fresh challenge are locked before export or fitting. The planned refiner preserves raw generation and field/value, changes only a confident operation choice, or emits a tagged head no-op. Its independent exact-state verifier remains unchanged. No new action-readout accuracy is claimed before actual execution.

## 37. A usable direct early caller and guarded action-intent replay

The direct earlier-readout port (`$MLX_DATA_ROOT/runs/qwen35-single-early.20261130-103557-8b4fb6/RESULTS.md`) passes 312/312 actual single responses, with zero comparison generations, then passes actual hip and Disney caller checks. The Disney response exits after eight blocks with no model-generated tokens. No alias changes; the canonical seven-field workflow is usable, with separate Slayer application and assessment.

The action-intent study exports 696 native features: 600 balanced training examples and 96 open cases. Four one-versus-rest readouts at each of four fixed regularizations plus a consistently shuffled-label control give 20 fits. An independent audit compares 13,920 Float64 dot products, maximum discrepancy 9.33e-15. Correct-label classification is 88/96; all eight errors classify old percentage-multiplication requests as addition. The shuffled control classifies 15/96. These are open selection results, not held-out accuracy.

The original baseline driver refuses before any inference because the composed backend requires its first disabled arm to use original projection. A separately identified scoped revision changes that wire mode while reusing unchanged features and fits. It reproduces 56 historical cases per arm exactly, then measures 57/96 raw and 84/96 with the existing no-op head. The existing model misses nine absolute setters and three headed no-ops; all 46 relative edits pass.

A guarded refiner leaves addition and multiplication predictions to the decoder. It permits a multiply-to-set correction only when the actual generated value equals the sole numeric literal in the request; percentage, arithmetic, ambiguous-number and derived-value cases defer. Original raw text, tokens, EOS and field/value remain recorded. Readout no-ops are tagged completions with zero generated tokens. CPU tests fail before implementation, then pass with three actual injected faults caught. This conservative lexical witness is not a general semantic proof.

Open replay reaches 96/96 final actions and preserves all 16 old relative actions at fixed ridge0.01/0.1/1; the largest passing choice is ridge1. Classification remains 88/96. The shuffled-control refiner reaches 58/96. Replay is explicitly not new model generation. Native execution, full identity freeze and the unchanged one-use fresh96 challenge remain required. All fresh requests were locked before fitting and remain unopened at this stage.

## 38. The fresh action-intent gate rejects the apparent open-set win

Native execution (`$MLX_DATA_ROOT/runs/qwen35-action-intent-scoped.20261130-114225-a55d42/RESULTS.md`) passes96/96 open final actions, with all feature hashes and nonrouted raw decoder outputs exact. Nine guarded operation corrections and30head no-ops are real executions. The maximum native-vs-independent score discrepancy is1.784e-7.

The fresh gate rejects it: parent86/96 versus candidate88/96. Both retain all48relative companions and score16/24absolute setters; the candidate fixes the two remaining no-ops. All eight failed setters are also predicted multiply by the readout, six confidently. This exposes operation-classification transfer failure rather than a numeric guard problem. The score gap is not lowered, and no gate rows or paraphrase families enter training. All96requests across24source profiles are quarantined. The next state/render trials skip; their original24profile confirmation remains unopened. This is precisely why open selection results do not establish generalization.

A separate earlier-feature diagnostic uses only the original600training plus96open rows. It compares direct, original-J and permuted-J readouts at layers7/15/23. The previous audited export algorithm changes only the fixed row-count contract784to696. Every final-feature hash and all nine matrices still require independent checks. No new early-exit or J benefit is claimed from fitting alone.

## 39. Earlier feature controls tie; the next controller retains reference

The earlier action-feature diagnostic (`$MLX_DATA_ROOT/runs/qwen35-early-action-features.20261130-120939-d1b0dc/RESULTS.md`) preserves all696finalfeature hashes and independently verifies nine matrices. All36correct-label readouts catch30/30open no-ops and retain66/66edits under partly calibrated open retention. Direct, original-J and permuted-J tie; no J advantage, causal pruning or actual early-exit gain follows. Shuffled-label controls perform substantially worse at layer7.

Local Qwen retains the reference (`$MLX_DATA_ROOT/runs/qwen35-definition-decline.20261130-122058-16179a/RESULTS.md`) for the fixed cross-protocol definition/decline composition. Stock quiet output still includes a banner; exact-prefix validation recovers the single actual JSON proposal without resampling. That experiment performs zero state calls and opens no profile gate. A separate authored control now trains a binary decline readout under the exact definition itself, using the existing600training and96open rows with only the fixed system instruction replaced. No failed fresh96case or paraphrase family enters its training, and the never-opened24profile state confirmation stays sealed until native96and10open profiles pass.

## 40. Train decline under the definition, then verify the actual sequence

The separately authored binary decline control (`$MLX_DATA_ROOT/runs/qwen35-definition-noop-fit.20261130-122620-365193/RESULTS.md`) trains under the exact previously tested definition. It reuses600training and96open rows with only that fixed system instruction replaced, adding no failed-gate examples. Five fixed fits preserve audited math;3,480independent dots agree within4.44e-16and16historical definition features match. All four real fits catch30/30open no-ops, versus2/30shuffled. Largest passing ridge10is selected. The head adds2,561parameters and changes neither base nor LoRA.

Native and actual-state qualification (`$MLX_DATA_ROOT/runs/qwen35-definition-noop-eval.20261130-122857-7b04f5/RESULTS.md`) passes96/96open final actions,16historical exact responses and10/10open three-turn profiles. The never-opened24profile confirmation then passes24/24sequences and72/72accepted turns using actual accepted state, without retry, repair, gold substitution or operation correction. Parent static controls fail14setters and retain24relative companions. A parent full-sequence completion score is not measured. All24profiles and eight identical copied manifests are quarantined; the consumed earlier96action-intent requests stay excluded.

Four real Slayer CPUshots1005–1008verify the accepted sequence: hip0.98to1.04, unchanged state on an unrelated question, then shoulder1.03to1.0506. All four images are inspected and published in latest.htmlwith the adult base, cameras and other scene state preserved. The deployed worker also drains the already queued CPUjob1004 under standing authorization, without changing caps. Exact request matching corrects a verification-wrapper metadata assumption without rerendering. No shared model alias or review-branch change occurs.

This result supports a precise two-control action interface plus a learned decline head. It does not show forgotten world knowledge, a smaller base, J superiority, a stockLoRA-only/GGUFpackage, broad scene-family generalization or long-context qualification.

## 41. Bounded sessions preserve outputs and reduce whole-conversation cost

The bounded stream in `runs/qwen35-bounded-stream.20261130-123840-048fc2` matches 126 open execution records, including token, feature and routing fields. Its independent real deadline exits 124 while stdin remains open; the one-case cap closes normally. Request and watchdog audits catch deliberate faults. It runs serial requests in one bounded process, not tensor batching or an unbounded daemon.

The alternated four-open-profile comparison in `runs/qwen35-stream-conversation-timing.20261130-125418-f9e515` measures eight complete three-turn conversations per arm, with 48 scored records and six warmup records. Actual outputs and states agree. Whole native process wall time falls from 8.8504 to 6.3281 seconds, 28.499 percent. Both arms peak near 12.430 GB. This warm-filesystem measurement includes startup and excludes lane waiting, verification, human time and rendering. It is not a cold-start, memory-reduction or general-throughput claim.

The first public source-state caller, `runs/qwen35-human-action-client.20261130-130009-39059a`, failed after valid native inference. Strict duplicate-key JSON hashes were reused as mutable state copies, raising a duplicate-key exception on a valid setter. No action was returned and no scene was applied. The run remains a failure. The maintained caller validates strict wire input, then copies accepted controls to ordinary mutable hashes; a boundary regression and three deliberate faults cover that distinction.

## 42. Preserve maintained source, actual trainer and an independent shared build

A source-preservation review was prioritized before further learning experiments. The new branch `feat/slayer-local-runtime-source` lives in shared `source/slayer-local-runtime`, independent of the original experiment workspace. The old review branch remains at 5969aa0b7. The native inventory preserves all 198 original Swift paths as 86 unique historical blobs, with seven maintained targets and six audit programs. Historical run copies remain immutable evidence. New development uses committed maintained source and a clean build/source freeze before any scientific run.

The complete trainer has a 134-line CLI patch against examples ef1084dd5692611a8758b24b07efdad5404ac3ce and a 38-line dependency patch against mlx-swift-lm 1c05248bb0899e2a7a4962b84d319cf12f4e12aa. Three complete overlays, three upstream fixtures and 21 actual Xcode package pins are committed. The older 83-line recorded-cli.diff is a later loss/constraint experiment layered on that trainer; it remains separate. Both reconstruction and incompatible-context anti-tests pass. The stale upstream top-level package lock is not substituted for the actual Xcode lock.

Shared `toolchains/mlx-swift-20261130` now contains examples, packages and their relocated Git object stores, derived data, trainer, resource bundles and native operators. Source bytes and all package revisions match. The independently built trainer SHA256 is 6cfe3af5acc1eba493c38ccf2c3f9a1f241f9fdbecf53556e1de63ed21428788. Its receipt records Swift 6.2.4 (swiftlang-6.2.4.1.4), distinct from the historical Swift 6.4 observation. Do not conflate the installed default Xcode with the selected compiler. No source, Git alternates or maintained build recipe requires the original experiment workspace.

All thirteen programs/audits built at clean native source e82f73d10c2fb05da22deefd92a9916eb60ae6d3. All eight CPU audit checks pass. Rebuild verifier dd2a952afc5882edf920abdc24f1afcfe19475a0 matches six direct, six streamed and two early responses on every nonvolatile field, plus six normalized feature hashes, using open references only. The receipt is `runs/qwen35-source-preservation-check.20261130-committed/completed.json`. No fresh gate is replayed.

Maintained caller source 275e4339eafd06997b020abe394131b2f1555db5 deploys to shared `toolchains/mlx-swift-20261130/clients/human-action-maintained-1`, with source/model/operator locks. Its actual three-turn smoke passes using real accepted state: hip 0.98 to 1.04, empty action, shoulder 1.03 to 1.0506. See `runs/qwen35-maintained-client-smoke.20261130/completed.json`. The launcher respects the caller's Game configuration and owns its GPU lane. CPU builds/checks use tests or mutants; GPU inference/training uses gpu. Normal caller output is a shape-and-bounds-checked proposal, not independently verified request semantics or automatically accepted training data.

The maintained `contrib/local-model/CONTINUE.md` records current calls, rebuild/deploy contracts, six trust rules, source-first prerequisite, timing limits, taxonomy and ordered next work. The historical handoff is preserved. New learning remains paused for preservation review; no rejected adapter, lens result or intent refiner is promoted, and no shared model alias changes.

## 43. True tensor batching preserves open outputs and improves measured throughput

The maintained batching experiment is on `feat/slayer-local-batch-eval`, separate from the stable source-preservation review branch. Equal-length buckets avoid padding, retain the full vocabulary and keep independent per-row EOS/no-op accounting. The grouping audit fails before implementation, then passes positive/boundary/property checks and catches three deliberate faults. New code is committed, built and source-frozen before inference.

The first all-capacity invocation reaches its real 300-second watchdog: its 96-case canonical arm completes in 288.552 seconds, followed by only 12 partial capacity-2 rows. The invocation fails. A later rebuilt executable also fails the byte-identity bridge before inference. The split verifier preserves both failures, verifies every canonical field/score/feature, and uses the original exact executable with separate component/verifier commits. No partial capacity arm qualifies.

Separate capacities 2, 4 and 8 each match all 96 open output/token/routing/completion records. Capacity 8 changes 92 feature hashes, with maximum absolute score movement about 0.00237; output parity does not imply feature parity. Head fitting stays serial and broader adoption still needs an unused behavioral gate.

The frozen ABBA benchmark (`$MLX_DATA_ROOT/runs/qwen35-batch-abba.20261130-a/RESULTS.md`) then completes all eight samples before the cutoff: 384 measured records plus 36 verified real warmups, every output exact. Two fixed 48-case halves cover the entire 96-case corpus twice per mode. Native measured totals are 534.655 seconds serial versus 189.187 seconds at capacity 8, 64.615 percent lower; per full-corpus pass, 267.328 versus 94.594 seconds. The timer excludes load, projection setup, warmup, hash checks, lane wait and Slayer. First-half serial samples vary 230.961 to 161.056 seconds and none is dropped. This is descriptive local throughput, not statistical significance, steady-state token speed or interactive latency. Peaks are about 12.445 versus 14.528 GB: no memory or weight-size reduction.

Frozen benchmark source is 46eb5c755edb6f2803b6c3df2a67ffb0fc6e79b0, with all receipts and raw outputs under the named runs. No checkpoint, trained head, shared alias or Slayer scene changes, and no new training/fresh gate occurs. The existing qualified human operator remains the reference. Next work should use fresh source-profile parity before enabling the batching path, then test earlier definition-conditioned routing or cache compaction independently.

## 44. Fresh actual-state parity qualifies scoped batching and renders

The work was explicitly continued beyond the original 07:00 cutoff. The fixed capacity-8 operator then enters a source-frozen one-use gate with sixteen new source profiles and three turns each: hip set, unrelated question, shoulder percentage change. Two questions use body vocabulary in unrelated senses. Exact requests/source pairs are checked against recorded training/open fixtures and explicitly consumed manifests, without inspecting unopened gates. This is source-profile testing within the same human interface, not unseen scene-family generalization.

The fresh gate (`$MLX_DATA_ROOT/runs/qwen35-batch-profile-gate.20261130-a/RESULTS.md`) passes 48/48 response pairs and every independent semantic, decimal-target, bounds and protected-control check in both modes. Actual accepted state feeds each subsequent wave. No retry, repair, operation correction or gold substitution occurs, and full eight-row groups execute. All sixteen profiles/families are consumed and quarantined. The creator now refuses attempts to recreate that consumed set before any model inference.

A proof-checked adoption descriptor enables capacity 8 only for registered two-control evaluation fixtures. Its first integration stops before inference because the legacy fixture stores wrapped prompts instead of a request column. The failed run remains. A separate adapter revision reconstructs all 96 prompts byte for byte, refuses missing envelopes, and the new replay passes 96/96 independent scalar contracts. These are open-regression results, not fresh accuracy; training eligibility remains false pending Slayer assessment/visual review.

Saved rose-fruit controls then produce four checked CPU images, jobs 1009–1012: hips 0.979 to 1.04, unchanged state for the unrelated rose-hips question, shoulders 1.039 to 1.05978. No gate inference is repeated. The first preparation fails assessment because the new adapter uses underscored model fields instead of hyphenated Slayer proportion names; it is preserved without drawing. A source-maintained audited mapping and new named preparation pass all four assessments, with three deliberate mapping faults caught. All four actual images are inspected; the no-op pair is byte-identical. The gallery is published in latest.html, with authored base/pose/camera/lighting fixed and the pinned renderer warning retained.

Archive intake previously ignored training_eligible:false. Discovery, import and assessment now inherit explicit parent exclusions, refuse malformed provenance, and keep ordinary folders unchanged. Positive/boundary tests and three fault checks pass; an actual stale declared-output record for the held-out gallery is refused. This prevents the rendered confirmation from leaking into automatic training intake. The 600-case training replay is a separate ongoing capacity/chunking diagnostic, explicitly labeled training replay rather than validation.

## 45. Larger replay withdraws batching and exposes head-selection limits

The 600-case training replay completes at 16:02:50 UTC with 584 strict-v1
passes. Empty actions are then explicitly approved for exact already-satisfied
targets.

A separate saved-raw review under target-state-v2 accepts 585/600:
only intent-train-set-70 changes status. The old score, every raw answer and
input lock remain unchanged. This is an acceptance-contract correction, not
new inference or a model accuracy gain. Exact decimal target equality, real
change refusal and neutral set/add/multiply cases pass focused checks and
three injected faults.

The failure-only serial diagnostic compares all fifteen remaining batch
failures with identical prompts and unchanged model/head. Seven succeed in
serial and fail in the original batch context.

Eight fail in both modes:
seven incorrect no-op routes and one wrong multiplication operand. It is a
selected-subset diagnostic, not a full serial accuracy or timing baseline.
All seven batching regressions involve generated operands, without a routing
change. The prior 96 open pairs and sixteen-profile gate missed this limit.

Scoped tensor-batch adoption is therefore withdrawn. Maintained adoption
and replay refuse the exact warm runtime binary for capacities above one.
Historical descriptors, successful measurements and consumed gates remain
intact; capacity-1 diagnostic execution remains available. No shared model
alias or public human-action caller changes. The availability audit fails
before implementation, then passes and catches three deliberate faults.

Saved serial training-feature scores expose a second limit: the original
largest-ridge selection used only the 96 open routing checks. Ridge 10 and 1
each misroute eight of the 600 training labels, ridge 0.1 misroutes three,
and ridge 0.01 misroutes none. All four passed the old open routing check.

The shuffled control misroutes 128 training labels. The already-fit ridge
0.01, with its original threshold unchanged, is a justified next serial
candidate. This is training-data selection, not validation; it must undergo
actual generation and untouched confirmation before any promotion.

## 46. The lower-ridge training gain does not transfer to the new gate

The 696-pair serial replay completes with 592/600 parent and 599/600
candidate training cases accepted. Both pass all 96 open regression
cases. Ridge 0.01 fixes seven false declines, loses none of the parent's
accepted cases, and shares the single wrong multiplication operand.

All matched feature hashes and all shared-generation tokens agree.
The eighth training routing change turns an already-satisfied empty
patch into a valid redundant set. The two heads produce 9,501 and
9,675 training decode tokens respectively and 1,375 open tokens each.
These counts describe generated work under the two heads.

The predeclared 12-profile held-out confirmation then finishes with
51 accepted, two failed, and seven blocked turns per arm, from 60
planned. Both miss the same two required edits with empty patches.
All 53 actual same-source replies have identical text and completion
kind.

The independent verifier replays native outputs, prior accepted
states, blocked turns and the exclusive quarantine claim. Ridge 0.01
fails the all-turn criterion and ridge 10 remains the reference. All
held-out profiles and their derived evidence are excluded from training.

A separate direct BF16 projection diagnostic preserves all 13 saved
next-token choices including the cached-prefix near tie. Its maximum
absolute logit difference is 3.81e-6. Median recorded projection time
on those states is 6.817 ms cached and 3.540 ms direct. The isolated
probe qualifies for the queued full serial open comparison on the
projection branch. It provides no full decoding or memory result yet.

## 47. Direct BF16 removes the projection copy on exact open replay

The pinned ridge-10 serial reference and both projection modes agree
on every generated token, route, completion and verified action across
96 open cases per mode. The independent replay checks all 192 raw
responses and 102 frozen inputs.

In four separate processes, the
maximum observed MLX peak falls from 12,445,413,964 bytes to
9,902,617,164 bytes. The measured 2,542,796,800-byte reduction equals
the removed Float32 projection setup allocation.

Observed wall time is 202.094 seconds cached and 197.343 seconds direct
across the two fixed halves, with mode order reversed on the second
half. Both emit 1,375 tokens.

The 2.35% lower direct total describes
these samples. The result supports lower runtime memory on the checked
workflow with exact open retention. The source remains isolated and
the shared default remains cached. Fresh independent confirmation is
still needed for qualification beyond the known replay.

The small three-arm operand probe also completes. The original prompt
matches the saved 15/16 training result. Both the neutral sentence and
the explicit factor rule reach 16/16 without changing routing. The
paired additions do not isolate a benefit from factor semantics.
The original instruction remains in use.

## 48. Fresh projection parity exposes shared routing failures

The one-use BF16 gate uses 12 new five-turn profiles. Both modes
accept 30/60 planned turns. The same six first-turn hip scale
requests receive a task-head empty patch while their target is
unsatisfied, and 24 later turns are blocked per arm.

The independent
replay verifies exact scores, features, routes, tokens and text for
all 36 reached pairs, plus all 109 locked inputs. The gate requires
60 accepted turns and 60 exact pairs per mode, and fails. The cached
operator with the ridge-10 head remains the reference.

Observed maximum MLX allocation is 12.441 GB cached and 9.898 GB
direct, again differing by 2,542,796,800 bytes. Ten processes total
71.828 seconds cached and 68.976 seconds direct. The numbers describe
the reached trajectories of this experiment. Its failures cluster in
one action and wording family.

The first attempt consumed its manifest then exited before model
inference on Ruby 2.6.10. The fixed recipe passed an installed-Ruby
check and used a separate manifest with the same decision criteria.
Both claims are kept. All involved profiles are excluded from
training, selection and future confirmation. See
`$MLX_DATA_ROOT/runs/qwen35-direct-projection-confirm.20261130-b/RESULTS.md`.

A saved-score threshold audit uses only the original training/open
replays. For ridge 10, an interval from −0.52933264 inclusive to
−0.5267083 exclusive clears the seven forced-empty edits while
preserving all open routes and prior valid declines. This is a
0.00262434-wide calibration interval. The audit makes no claim about
new full generation and leaves both checkpoints and thresholds fixed.

The separate training-derived wording diagnostic compares the two
unchanged heads. See
`$MLX_DATA_ROOT/runs/qwen35-serial-threshold-*.20261130-a/RESULTS.md`.

## 49. Whole-family folds favor the stronger ridge penalty

The two unchanged heads both pass all 32 training-derived wording
checks across original multiplication, equivalent wording, absolute
set and an informational question. The independent audit reproduces
sixteen historical anchor replies exactly and checks 106 frozen
inputs. This narrow wording set gives no selection advantage.

A 600-row fit audit compares five whole-family folds with five
balanced row-level splits. It withholds complete edit templates and
question concepts together and calibrates on the 480 training rows
of each fold. Ridge 0.01 misroutes 18 grouped rows versus one in the
row-level control. Ridge 0.1 and ridge 1 each misroute one per plan.

Ridge 10 has zero errors in both. The shuffled-label fits misroute
102 grouped rows and 125 row-control rows. The independent replay
checks all ten partitions and 150 boundary dot products. The result
concerns readout routing on saved training features.

The calibration midpoint −0.528020441532135 is stored as the only
changed scalar in a separate ridge-10 head copy. The live native
replay reaches all seven exact training targets that previously
received empty patches and reproduces sixteen open anchors exactly.

That historical replay justifies evaluating the frozen candidate
on the separately authored one-use set. The maintained head and
threshold remain as before pending the independent result.

See `$MLX_DATA_ROOT/runs/qwen35-readout-family-folds.20261130-a/RESULTS.md`,
`$MLX_DATA_ROOT/runs/qwen35-routing-wording-study.20261130-a/RESULTS.md`
and `$MLX_DATA_ROOT/runs/qwen35-ridge10-midpoint-replay.20261130-a/RESULTS.md`.

The one-use midpoint confirmation finishes with 36/36 in both arms,
all twelve no-ops accepted, all features and scores exact, and zero
routing changes, repairs or regressions. The mandatory repair is
absent because the baseline had no failures. This establishes
retention on those cases and leaves the reference threshold in use.

Use a separately frozen baseline-only failure screen before another
improvement test. The independent audit verifies all 72 native
records and 112 input hashes. See
`$MLX_DATA_ROOT/runs/qwen35-ridge10-midpoint-confirm.20261130-a/RESULTS.md`.

## 50. Baseline passes the new failure screen without a candidate

The baseline-only pool contains 24 challenge/companion/question
triplets in twelve authored wording families. The original ridge-10
cached path accepts all 72 requests. Zero families exhibit the
predeclared failure-plus-companions outcome, below the threshold of
four independent families. No candidate invocation follows.

The independent audit checks 107 frozen inputs and reconstructs all
72 exact target decisions from raw replies. Earlier failed gates
remain intact. This pool is now quarantined in full.
See `$MLX_DATA_ROOT/runs/qwen35-readout-failure-screen.20261130-a/RESULTS.md`.
