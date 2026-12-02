# maths

rg search terms: Vec, Ray, Box, Orientation, Subspace, Light, RGB, linear light, LookAt, View, Fresnel, Bisect, Smooth, Portion, Percent, Band, nanometres, right-handed y up

**What it is.** The shared geometry and linear-light arithmetic: points and directions (`Vec`), rays, boxes, orientations, subspaces (a frame with origin, orientation and scale), RGB light, a wavelength `Band`, fractions (`Portion`), and small functions such as `Fresnel`, `Bisect`, `Smooth` and `CountBetween`. Coordinates are right-handed, y up, negative z forward. It reads no files and keeps no state.

**Where it sits.** The base of the module: 2533 files import it (measured with rg), nearly every package that does geometry. It imports no other slayer package. `maths/hexes`, `maths/noise` and `maths/strategies` are separate packages that this one does not import.
**Start reading at.** `README.md` for the contract; `space.go` for `Vec`, rays and boxes; `light.go` for `Light`; `view.go` for cameras.

**Notes.** The README says package values (the axes, `Up`, `Identity`) and fields are publicly writable, by design for now.
