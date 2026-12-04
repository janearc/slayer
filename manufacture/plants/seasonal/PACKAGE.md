# manufacture/plants/seasonal

rg search terms: seasonal plants, broadleaf, deciduous, twig, rosette, valley oak, alder, poplar, manzanita, chaparral, joshua tree, mangrove, Plan, Profile, Policy, Attachment, Roots, scaffold

**What it is.** Profile-driven woody and broadleaf plants. The embedded
`profiles.yaml` has rows such as `valley-oak`, `alder`, `poplar`,
`manzanita`, `chaparral-brush`, `joshua-tree` and the mangroves
`kandelia-obovata` and `aegiceras-corniculatum`.
It also holds the broadleaf [tree allometry
profiles](../../../doc/model/vegetation/tree-allometry.md).

A `Plan` separates the permanent woody scaffold from the leaf
representation; `Roots`, `Attachment` and the broad-leaf code build the
parts. A profile's form is `twig` or `rosette`.

A row may also say a `bole` (its trunk's lean and burls, `bole.go`),
`weeping` (shoots drawn once a length and hung from every tip of the
crown, `weeping.go`) and a `spring` colour for leaves just opening;
`salix-sepulcralis`, the weeping willow, says all three.

**Where it sits.** Imported by `manufacture` only. It leans on
`manufacture/branching`, `geometry`, `profilecheck`, `maths` and
`mesh`. Not to be confused with `plants/conifers` and `plants/ferns`,
which have their own books.

**Start reading at.** `plan.go` for `Plan`; `profile.go` for the
checks on a row; `profiles.go` for `Read`.

**Notes.** Named for seasons; the code shows leaf-form and scaffold
logic, and no season handling was read here. Unclear whether the name
is current.
