# lantern

rg search terms: Dyson swarm, star with panels, pierced lantern, light shafts,
Zappy, Beamed, Played, Lantern, Shells, wear, zappy.yaml, black glass panels

**What it is.** Builds a star inside a Dyson swarm: inward-facing panels on
tilted orbits that let light escape in shafts, with a point emitter as the
star. Sizes are relative to the star and scaled by its radius when placed.
`Zappy()` is a ready-made beamed arrangement, with channels read from
`zappy.yaml` and `zappy-channels.yaml`; `played.go` plays a sequence of
them; `wear.go` and `wearfield.go` age the panels.

**Where it sits.** Imported by `scene/named`, `gpu` and `improv/searching`.
It leans on `emit`, `maths`, `maths/noise`, `mesh`, `scene/shape` and
`scene/thing`.

**Start reading at.** `lantern.go` for the arrangement; `panels.go` for the
panels; `zappy.go` for `Zappy`.

**Notes.** The doc comment gives about 87% light interception for the baseline
arrangement, taken from `lantern_test.go`; I did not run it.
