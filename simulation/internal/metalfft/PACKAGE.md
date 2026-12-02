# simulation/internal/metalfft

rg search terms: metal fft, fft.metal, Fourier dispatch, Encoder, Shape, Kernels, Source, caller-owned session, gpu fourier transform

**What it is.** The Metal Fourier-transform kernels (`fft.metal`) and an `Encoder` that appends their dispatches to a Metal session the caller owns, without committing or reading results back. `Source` returns the shader text and `Kernels` lists the kernel names.

**Where it sits.** Imported by `simulation/flow`, `simulation/optics`, `simulation/spectral`, `simulation/waves`, `simulation/internal/metalfield` and `simulation/internal/metalwave`. It leans on `metal`. Not to be confused with `simulation/spectral`, the public CPU and Metal transform that wraps it.

**Start reading at.** `encoder_darwin.go` for `Encoder`; `fft.metal` for the kernels; `source.go` for how the shader is loaded.

**Notes.** The encoder is darwin only; `source.go` has no build tag.
