# manufacture/plants/cereals

rg search terms: cereal, maize, corn, Zea mays, field, crop, rows, stalk,
tassel, ear, husk, silk, stubble, Lay, Laid, Ground, Profile, Growth, On

**What it is.** The cereal grasses that stand one stalk to a plant and are
sown in rows. A `Profile`, read from a book (`profiles.yaml` is the one
slayer carries), says a crop's year by date, the sizes and counts of its
parts and its colours; `On` is how far it has grown on a day of the year:
bare, seedling, knee-high, green, tasselled, ripe or stubble.

A plant is a stalk with nodes, strap leaves alternate in two ranks, folded
along the midrib and waved at the edge, a tassel whose spike and branches
are beaded with spikelets, and ears in husk close along the stalk with
their flags and silks out of the tip, hanging on their shanks once ripe;
or a cut stalk with a leaf or two.

`Lay` stands a `Field` on
a `Ground`: a plant at each place of its rows inside its outline, founded
on the ground under it, drawn at demo, quick or hull by its distance from
the eye, a few variants of each shared by every plant, one group of
meshes a colour.

**Where it sits.** Imported by `set` (`field.go`, a set's fields and the
cap on their places) and `session` (`ground_field.go`, a field laid on the
drawn ground). It leans on `manufacture/geometry`,
`manufacture/profilecheck`, `maths`, `maths/noise`, `mesh` and
`scene/shape`. It knows no place: the set says where a field is, and the
book what the crop is.

**Start reading at.** `profile.go` for `Profile` and `Read`;
`calendar.go` for the stages and `On`; `plant.go` for one plant; `field.go`
for `Field`, `Ground` and `Lay`.

**Notes.** A stalk runs on 5 cm under the ground below its foot, so a
plant on sloping or bent ground stands in it. A field may walk at most
`MostPlants` places, and the set refuses one past that when it is read.
`mocks` holds the generated mock of `Ground`.
