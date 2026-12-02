# manufacture/branching

rg search terms: branching, recursive structure, Expand, Parts, Growth, Limb, Sleeve, Whorls, Ring, Habit, Joint, Place, Seed, Arrangement, node budget, ErrBudget, tree growth, shoot

**What it is.** Generic bounded recursive growth with no shape, material
or randomness of its own. `Expand` grows roots breadth first under a
node budget (`ErrBudget`). On it sit the plant-shaped parts: `Limb` (a
jointed run), `Sleeve` (a skin round joints), `Whorls` and `Ring` (how
children sit round a parent), `Habit` and `Growth` (what a stem
carries), and `Parts`, which turns a `Growth` into placed parts.

**Where it sits.** Imported by `manufacture` and by kelp, coral, birds,
fishes, cacti, conifers, ferns and seasonal. It leans on `maths` only.
Not to be confused with `plants/seasonal`, which decides what a plant
is; this only expands whatever it is given.

**Start reading at.** `branching.go` for `Expand`; `growth.go` and
`place.go` for `Growth` and `Parts`; `limb.go` and `sleeve.go`.

**Notes.** `ErrHabit` reads "manufacture: no plant has this habit": a
plant message in a generic package. Birds and fishes use it too, so the
name "branching" is wider than trees.
