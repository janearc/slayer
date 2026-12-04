# scene/voxel/carve

rg search terms: carve, fill, spec, voxel asset, box, ellipsoid, capsule,
tube, noise, bands, .vox, Carve, Bytes

**What it is.** A .vox model made from a spec: `dims` cubes along x, y and z (the file's
axes, z up), a `palette` of srgb bytes by paint, `ops` done in order, each a `fill` or a
`carve` of one shape (`box`, `ellipsoid`, `capsule` or `tube`) with optional `noise`, an
optional `keep: grounded` that empties cubes no face-to-face path joins to the floor,
and `bands` that paint the filled cubes by height last. It knows no things; all is in
cube units. The grounding walk is a queue, not recursion.

**How a cube is held.** A cube is held when its middle is: the shape's
distance there, less the noise's push, is nought or below. Noise is
octaves of gradient noise from `maths/noise`, held to one, times `amount`,
so a surface moves at most `amount` cubes. Only cubes in the shape's box
widened by `amount` are asked.

**The same bytes.** One spec gives identical bytes on the same
architecture. Carving's own products are each rounded (`product` in
`shapes.go`), so Go cannot fuse them; across architectures the bytes agree
only where gradient noise does, whose last bit is the machine's. Limits:
256 ops, 1024 tube points, noise 0.01 to a million cubes wide.

**Where it sits.** `Read` checks a spec, `Spec.Carve` makes the
`vox.File`, `Bytes` does both and encodes. The verb is `slayer voxels
carve`, in `door/voxels.go`, whose page `door/voxels-carve.md` has a worked
spec.
