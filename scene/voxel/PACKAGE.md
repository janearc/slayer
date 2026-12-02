# scene/voxel

rg search terms: voxel, Grid, cube, palette, Smooth, ray stepping, grid
walk, Hit, Normal, Paint, blocky shape, New, Dims, Size, refuses, mostVoxels

**What it is.** Shapes made of cubes: a `Grid` of voxels in a box, each one
empty or filled with a paint from the grid's own palette of 255 colours.
A `shape.Shape` centred on its own origin. `Distance` looks at every voxel,
right and slow; `Hit` walks a ray cube to cube, and `Normal` and `Paint`
give the face and the colour where it lands.

**Making one.** `New` takes the voxel counts as a `maths.Vec` and a voxel
size. It refuses counts that are not whole numbers of one or more, a size
that is not above zero and finite, and more than `mostVoxels` voxels; the
counts and size read back as `Dims` and `Size` and do not change.

**Faces and paint.** `Normal` is for a point on the surface: the cube's
face, or the slope of the voxels round it for a `Smooth` paint, and the zero
vector with no filled voxel beside the point. `Paint` is the palette as a
`texture.Texture`: the paint of the nearest filled voxel in the point's own
cube or the ones touching it, and the zeroth palette entry when there is none.

**Where it sits.** Leans on `maths`, `scene/texture`. Used with
`scene/shape` and `scene/thing`: a grid is placed in a world like any other
shape. Nothing in the tree uses it yet. Not to be confused with `volume`
fields in `scene/thing`, which are density, not cubes.

**Start reading at.** `voxel.go` for `Grid`, `New`, `At` and `Set`;
`hit.go` for the ray walk and the normals. The tests: `refusals_test.go` for
`New` and `Paint`, `hit_test.go` and `gaps_test.go` for rays and normals.
