# ninjafilm/roll

rg search terms: roll of film, load stock, shutter opening, develop grain by
grain, Print, Roll, Load, Stock, NewStock, Shelf, Rated, Clearest, glimpses,
motion blur

**What it is.** A loaded stock. `Load` takes a `Shelf` (the source of
stock descriptions), a name and a seed; the `Roll` then integrates the
light received over a shutter opening and develops it grain by grain.
`Print(which, glimpses)` returns the linear light the developed frame
passes under projection; `Rated` changes the exposure rating.

**Where it sits.** Used by `ninjafilm` (`Roll`), `ninjafilm/shelf` and
`render/finish`. It leans on `maths`, `crystal`, `film`, `frame`, `lay`,
`number` and `record` under `ninjafilm/`. `ninjafilm/mocks` holds a mock
of `Shelf`. Not to be confused with `shelf`, which builds stocks.

**Start reading at.** `roll.go`, the only source file; `clearest_test.go`.
