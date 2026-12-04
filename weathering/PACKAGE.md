# weathering

rg search terms: weathering, surface wear, rust, moss, ivy, soot, graffiti,
rain streaks, dust, vacancy, agent and layer, Apply, shelter, wet, nanomachines

**What it is.** Lays what happens to a place over every surface in a set's world, by
rules, not building by building. An agent is a cause (rain from a sill, soot, dust,
moss, ivy, spray paint, rust, a mine upwind, a festival's splatter, a dwelling left
empty).

Each has a rule for where it can land, as a function of a site (point, facing, material,
what stands above), and an age that only lays more. A layer is a list of agents; `Apply`
puts a layer over a world as a texture that asks the layer at each drawn point.

**Where it sits.** Imported by `session` and `manufacture`. It leans on
`maths`, `maths/noise`, `mesh`, `scene/shape`, `scene/texture` and
`scene/thing`. Not to be confused with `weather`, which is atmosphere flow.

**Start reading at.** `weathering.go` for the model; `rules.go` for the agents'
rules; `apply.go` for `Apply`.

**Notes.** The doc comment says each number is named in the set file that asks
for the layer; I did not check that.
