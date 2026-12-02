# bioforms/framing

rg search terms: framing, camera for a posed figure, face camera, view front, Shot, Request, Settings, Feature, FeatureVisibility, ThingsPose, Source, tracker, perspective view

**What it is.** Suggests and tracks perspective camera views of posed
geometry. A `Request` carries a pose source and features (face, hands
and so on); `New` returns a tracker that yields a `Shot` for a named
`View` (`Front` and the others) as the pose moves. `ThingsPose` builds
a `Pose` from sampled `thing.Thing` bounds.

**Where it sits.** Imported by `set` and `session` (each has a
`face_camera.go`), `vaults/human` and the primates package. It leans on
`camera`, `maths` and `scene/thing`. Not to be confused with `camera`,
which holds checked moves and holds, not subject-aware framing.

**Start reading at.** `framing.go` for `New` and `Request`;
`pose.go` and `features.go` for what it measures.

**Notes.** PACKAGES.md points to `doc/bioform-framing.md` for design.
