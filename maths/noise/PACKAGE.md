# maths/noise

rg search terms: noise, hash, Hash3, Bits3, Gradient, Fractal, Fractals, Cellular, Nearest, seeded, deterministic, golden ratio, Mix, Unit, worley

**What it is.** Deterministic hashes and smooth seeded noise: values that look irregular but come from a seed with no mutable random state. `Hash`, `Hash2`, `Hash3` and `Bits3` are whole-number work, the same on every machine; `Gradient`, `Fractal`, `Fractals` and `Cellular` (nearest-point cells) are floating point.

**Where it sits.** Imported by 169 files (measured with rg), among them `bioforms/*`, `biome`, `embers`, `flame`, `forest`, `gpu`, `lantern` and `improv/*`. It imports no other slayer package. Not to be confused with `maths`, which holds geometry.

**Start reading at.** `noise.go` for hashes and gradient noise; `cellular.go` for cell noise.

**Notes.** The package doc says the float functions are not bit-exact across machines (arm64 fuses multiply-add; amd64 does not), and the recorded-bit tests hold arm64's results (`recorded_arm64_test.go`).
