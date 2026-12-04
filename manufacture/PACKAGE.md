# manufacture

rg search terms: manufactory, kind, KindNames, KindNamed, Make, seed, ExtentOf, row of numbers, span, Complexities, Building, SpacecraftFrom, boats, observatory, city, pterosaur, maturity, embedded profile book

**What it is.** The manufactory: it makes objects from a kind and a seed. A kind is a
row of numbers with ranges; the seed picks every number the row leaves open. `KindNames`
lists the kinds, `Make` builds one, `ExtentOf` boxes it without building. It holds
hundreds of kinds: boats, observatories, spacecraft, cities, retail, pterosaurs, owls,
plants, animals and more. Animals and plants delegate to the subpackages below, which
hold the profile books.

**Where it sits.** Called by `session` (44 files), `set` (28),
`catalogue`, `job`, `gpu` and `scene/named`. It leans on about 50
slayer packages: the `manufacture/*` subpackages, `bioforms/*`,
`materials`, `geom`, `maths` and `scene/*`. Not to be confused with
`set`, which reads the scene file and names a kind, or `session`.

**Start reading at.** `offered.go` for the public surface; `kinds.go`
for the row types and ranges; `maturity.go` for what each kind is made
of; `building.md` for the shared component vocabulary.

**Notes.** About 81,000 lines in 579 files (36,000 lines are tests) in one package; the
file-name prefix is the only grouping (city, assembly, spacecraft, ground, gadget, boat,
retail and others). The animal and plant makers are in subpackages, with their profile
books.

What stays here, for bird, kelp, coral, cactus, fish, seal, whale, reptile, human and
conifer kinds, is the per-family registry line: a row in the kind table that calls the
family package and wraps what it makes. The public wrappers `walrus_study.go`,
`purussaurus_study.go`, `pliosaur_continuous_skin.go`, `allosaurus_bioform.go` and
`adult_torso.go` stay for the same reason: each is a few lines that call the family
package for callers of `manufacture`.

`KindOwner` (`kind_owner.go`) says which package builds a kind, from the kind's own row,
and a test fails for an animal or human kind that answers manufacture. `digest.go` is
the digest that `slayer catalogue hash` records for a kind made from a seed. `kinds.go`
says the numbers in the rows are fiction unless a row says otherwise.

`tree_stages.go` draws the Yoshino cherry, the American elm and the
London plane at each stage of their year (`TreeStage`, `WithStage`,
`StagedTree`). A stage an old kind drew is that kind; the new stages'
shares, colours and litter are authored, and `stageLooks` says each.
