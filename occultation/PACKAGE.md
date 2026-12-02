# occultation

rg search terms: ring optical depth, stellar occultation, PDS Ring-Moon Systems,
Profile, Baked, Joined, Read, normal optical depth, radial profile, Saturn
rings

**What it is.** Reads ring optical-depth profiles published by the PDS
Ring-Moon Systems Node. A stellar occultation measures normal optical depth
against radius; `Read(table)` makes a `Profile` you can query over a radial
interval, `Joined` splices profiles, and `Baked` is a form prepared for the
renderer. `Floor` is the smallest depth used.

**Where it sits.** Imported by `planet` and `gpu`. It imports no slayer
package.

**Start reading at.** `profile.go` for `Profile` and `Read`; `baked.go` for the
prepared form.
