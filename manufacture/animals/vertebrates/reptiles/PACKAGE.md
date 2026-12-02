# manufacture/animals/vertebrates/reptiles

rg search terms: reptile, reptile profiles, pliosaur, purussaurus, hatzegopteryx, Tooth, Book, Profile, Embedded, reptile book, profiles.yaml

**What it is.** The shared reptile profile book and one helper. The
embedded `profiles.yaml` has three rows: `pliosaur`, `purussaurus` and
`hatzegopteryx`. `Book` and `Read` load and check them; `Tooth` builds
a tooth mesh. The makers are in the three child packages.

**Where it sits.** Imported by `manufacture` and by the child packages
`crocodylians`, `pliosaurs` and `pterosaurs`. It leans on
`manufacture/profilecheck`, `maths` and `scene/shape`. Not to be
confused with `reptiles/snakes`, which keeps its own book.

**Start reading at.** `profiles.go` for `Book` and `Profile`;
`tooth.go`.

**Notes.** `snakes` is a child directory but does not import this.
