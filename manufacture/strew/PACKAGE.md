# manufacture/strew

rg search terms: strew, stones, scree, rubble, boulder, pebble, cobble,
talus, dry-stone wall, field wall, Lay, Laid, Ground, instanced stones

**What it is.** Stones lying on the ground. A `Strew` (density, smallest
and largest stone, the power their lengths fall off by, how the density
rises with slope, how far uphill a face counts, reach, sinks, colours,
clearings, walls, seed) is laid by `Lay` on a `Ground` about an eye, from
a few shapes made once, each a shared flat mesh a metre long.

Lengths fall in classes, each twice the last; each class has a grid of
cells as wide as holds one stone on the steepest ground, and is laid as
far from the eye as its longest stone times the reach. A stone is kept
as often as the ground's slope, or the slope uphill of it, asks; none in
a clearing.

Each stone stands upright on the ground's normal, turned as drawn, and
sinks by a share of its height that grows with its length. Walls are
stacked whole along their lines, course on course, through any clearing.
A strew that cannot be laid is refused with `ErrStrew`, saying which wall
and why, or how many stones it may lay.

**Where it sits.** Imported by `session` (`ground_strew.go`) and `set`
(`terrain_strew.go`, for the cap). It leans on `maths`, `maths/noise`,
`mesh` and `scene/shape`. It knows no place and no rock: the set says
what the stones are, and `manufacture.Stone` makes their shapes.

**Start reading at.** `strew.go` for `Strew`, its classes and its cap;
`lay.go` for `Ground`, `Lay` and `Laid`; `wall.go` for walls.

**Notes.** `Stones` is a strict bound: no eye lays more than each
class's square of cells and each wall's stones, and `MostStones` bounds
that. `mocks` holds the generated mock of `Ground`.
