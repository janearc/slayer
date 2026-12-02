# manufacture/animals/vertebrates/reptiles/crocodylians

rg search terms: crocodylian, crocodile, purussaurus, NewCrocodylian, caiman, giant caiman, posture, yaw

**What it is.** Builds a crocodylian from a `reptiles.Profile`:
`NewCrocodylian(profile, phase, yaw, posture)` returns the posed
`thing.Thing` parts. One file, `purussaurus.go`, about 140 lines.

**Where it sits.** Imported by `manufacture` (`purussaurus_study.go`).
It leans on `reptiles`, `manufacture/geometry`, `maths`, `scene/shape`
and `scene/thing`.

**Start reading at.** `purussaurus.go`.

**Notes.** Named for the group; the only file is for one species, and
the only profile row for it is `purussaurus` in `reptiles/profiles.yaml`.
