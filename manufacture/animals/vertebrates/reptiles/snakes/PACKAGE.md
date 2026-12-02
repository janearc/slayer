# manufacture/animals/vertebrates/reptiles/snakes

rg search terms: snake, python, boa, anaconda, titanoboa, palaeophis, snake scales, snake pattern, Station, Head, Pattern, Profile, Build, Extent, snake face, snakes profiles

**What it is.** Checked, static snake profiles and their construction,
in local metres. The embedded `profiles.yaml` has nine rows, from
`palaeophis-colossaeus`, `titanoboa-cerrejonensis` and
`madtsoia-bai` to living pythons, boas, the anaconda and a viper. `Build` turns a `Profile` (stations
along the body, head, `Pattern`) into a `Result`; `Extent` boxes it.

**Where it sits.** Imported by `manufacture`, `set`, `job` and `gpu`.
It leans on `bioforms/pigment`, `manufacture/geometry`, `profilecheck`,
`maths`, `maths/noise`, `mesh`, `scene/shape` and `scene/thing`. Its
sibling `dinosaurs/sauropods` has the same API shape.

**Start reading at.** `engine.go` for `Build`; `face.go` for the head;
`patterns.go` for markings; `profiles.go` for `Read`.

**Notes.** The package has two doc comments that disagree on wording
("builds the checked, static snake profiles" and "holds checked snake
profiles and their construction"). It does not use `reptiles`.
