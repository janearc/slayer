# manufacture/animals/vertebrates/dinosaurs/sauropods

rg search terms: sauropod, diplodocus, apatosaurus, brachiosaurus, alamosaurus, Profile, Station, Head, Limb, Build, Extent, Result, sauropod profiles, paint

**What it is.** Checked, illustrative sauropod profiles and the maker
that builds them. The embedded book (`profiles.yaml`) has four rows:
`alamosaurus-sanjuanensis`, `diplodocus-carnegii`,
`apatosaurus-louisae` and `brachiosaurus-altithorax`. `Build` turns a
`Profile` (stations along the body, head, limbs) into a `Result`;
`Extent` boxes it without building.

**Where it sits.** Imported by `manufacture`, `set`, `job` and `gpu`.
It leans on `manufacture/geometry`, `profilecheck`, `maths`, `mesh`,
`scene/shape` and `scene/thing`. Its sibling `reptiles/snakes` has the
same file layout and the same API shape (`Book`, `Profile`, `Build`,
`Extent`).

**Start reading at.** `engine.go` for `Build`; `profiles.go` for
`Read`; `paint.go` for colouring.

**Notes.** Directly imported by `set`, `job` and `gpu`, unlike most
animal packages, which only `manufacture` imports.
