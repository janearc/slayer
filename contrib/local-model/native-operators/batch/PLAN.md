# Equal-length batched evaluation experiment

Freeze the adapted model, definition-conditioned head and 96 open action
requests. No training or fresh evaluation gate is involved. Independent
requests may share a tensor batch; dependent turns may not substitute state.

Group by actual input-token count, stable within each length. Use no padding,
position adjustment, token shortlist, head change or model-source change.
Measure batch capacities 1, 2, 4 and 8. A partial group remains a smaller
batch. Each row keeps its own generated tokens, EOS and readout accounting;
finished rows receive EOS and their subsequent logits are ignored.

Use canonical generation at capacity 1. Before timing a larger capacity,
require every output token, text, completion kind and routing decision to
match the canonical output and existing open reference. Report score and
feature differences separately: batch kernels may change floating arithmetic.
A mismatch rejects that capacity; do not repair responses or relax parity.

The first pass executes all capacities once. If any capacity passes all
96 cases, freeze it and run an alternated benchmark against capacity 1.
Benchmark all 96 independent requests, including partial length buckets and
any routed no-ops.

Report warm native arm wall time and cumulative process peak memory. All arms
share a loaded model and full-vocabulary projection; grouping is outside
timing, generation tokenization is inside it. No cold-start, quality-gain,
weight-reduction, long-context or general-throughput claim follows.

New maintained code is committed, built into a new shared output and source
frozen before GPU inference. Bound one invocation to 300 seconds. Keep the
preservation branch and deployed caller unchanged. Record failure and stop
an invalid comparison; a changed implementation starts a new named run.

## Budget revision after the first invocation

The original four-capacity invocation reached its real 300-second watchdog.
Its capacity-1 arm completed all 96 cases in 288.552 seconds; only 12 rows
of capacity 2 followed. The invocation failed and the partial capacity-2
arm does not qualify. Preserve its raw output and stderr.

Run capacities 8, 4 and 2 separately against the same 96 cases. Reuse the
completed canonical arm only after all its output/feature/score fields match
the old reference and the new executable is byte-identical to that control.
Record the failed enclosing invocation explicitly.

This changes scheduling,
not cases, parity criteria or the 300-second limit. Benchmarking is a separate
next phase after full-capacity parity. Choose the largest passing capacity;
do not choose it using these descriptive timing values.

The split wrapper's first attempted rebuild was not byte-identical, so its
control bridge refused before inference. Keep that refusal. Execute the
original frozen component instead. The later verifier commit is recorded
separately and must contain the component commit, every manifest source hash
must still match, and the actual executable must match both freezes byte for
byte. A rebuilt executable is not silently substituted for the original.

## Frozen benchmark design

Capacity 8 passes all 96 outputs. Its 92 changed feature hashes and maximum
score movement of about 0.00237 are diagnostics, not exact feature parity.
Use it only for the scoped output comparison. Feature fitting remains serial;
new/fresh behavioral qualification is still required before broader adoption.

Benchmark all original 96 cases as two fixed 48-case halves. Run ABBA for
each half, A capacity 1 and B capacity 8. Each native invocation first warms
one full tensor of a fixed positive request (one copy for A, eight for B),
records/verifies that warmup, then times its 48 cases.

Across eight samples,
score 384 measured records and 36 warmup records; every output must match.
Keep model load, full projection setup, lane waits, hash checks and warmup
outside the native arm timer. Report cumulative process memory. Four samples
per mode are descriptive, not evidence of statistical significance. Enforce
the 15:00 UTC campaign cutoff as well as each native 300-second watchdog.
