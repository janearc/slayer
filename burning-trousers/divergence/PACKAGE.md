# burning-trousers/divergence

rg search terms: just-noticeable difference, JND, how far apart two
pictures, Compare, Apart, Divergence, share past a limit, ErrSizes,
picture distance, yardstick

**What it is.** The yardstick for anything that draws a scene another
way. It measures each pixel's distance between two frames as an eye would
see it, in just-noticeable differences, and the share of pixels past a
limit. A shortcut, cache or kernel is near enough while no more than a
fiftieth of the pixels move past one. Each light is linear sRGB at its
own level, with no exposure and no grade.

**Where it sits.** Used by `burning-trousers/cmd/apart`, `exact`,
`kernel` and `mesh`. It leans on `maths` and `render/frame`. It
refuses two pictures of different sizes with `ErrSizes`.

**Start reading at.** `divergence.go`; `divergence_test.go` for the
cases (NaN is infinitely far, a light is not apart from itself).

**Notes.** Its importers other than `cmd/apart` are test files.
