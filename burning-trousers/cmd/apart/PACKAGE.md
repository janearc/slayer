# burning-trousers/cmd/apart

rg search terms: apart, compare two raws, pfm, just-noticeable difference,
JND, worst pixel, picture difference, budget verdict, -raw

**What it is.** A command that says how far apart two raw pictures of
one scene are, pixel by pixel, in just-noticeable differences: the share
of pixels past one, the worst pixel and where it is, and the budget's
verdict. Use `apart one.pfm other.pfm`. It exits zero when the two were
compared, one when they could not be, two for arguments it cannot take.

**Where it sits.** A command; nothing imports it. It reads files in
slayer's raw format (as the commands keep with `-raw`) through `raw` and
`render/frame`, and judges with `burning-trousers/divergence`.

**Start reading at.** `main.go`; `main_test.go` for the exit codes.
