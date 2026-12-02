# bioforms/assembly

rg search terms: assemble parts, skin and attachment meshes, pose a figure, NewAnimation, AnimationInput, BoneAttachment, Part, Build, clip and skin binding, rest skeleton, thing.Keyed root

**What it is.** Takes a skin mesh and separately supplied attachment
meshes (hair, eyes and the like) and poses them together on one
skeleton, returning `thing.Thing` values. `NewAnimation` pairs a pose
clip with a skin binding on the same ordered rest skeleton and samples
it over time. `Build` does the same for a still.

**Where it sits.** Nothing imports it. Its only user was
`studies/portrait`, which has been removed. It leans on `bioforms/skeleton`, `manufacture/geometry`, `maths`, `mesh`
and `scene/thing`. Not to be confused with `manufacture`, which makes
the species, or `bioforms/skeleton`, which owns bones and poses.

**Start reading at.** `assembly.go` for `Build` and `Part`;
`animation.go` for `NewAnimation`; `ANIMATION.md` beside it for a
worked example.

**Notes.** No species code lives here; the caller supplies the skin,
faces and material. With `studies/` gone, nothing calls it; the
bioforms README still tells users to supply an `assembly.Part`.
