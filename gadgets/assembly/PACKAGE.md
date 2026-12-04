# gadgets/assembly

rg search terms: mechanism, solved mechanism, rigid, attachment, pin,
cylinder role, fit report, FitIssue, local frame, pose, assembly check

**What it is.** Verifies solved mechanisms in their local frame. It holds the types for
attachments, cylinders (with a role such as `Pin`), a `FitReport` made of `FitIssue`s,
and `Rigid`, which tests that a frame is rigid. It checks fit; it does not make
geometry. It also keeps `gadget-assembly.schema.json`, the schema of the profiles
`manufacture` reads assemblies from and makes their parts by; the notes on lamps and
bulbs below are that schema's, and `manufacture` makes what they say.

**Where it sits.** Used by `manufacture` and `vaults/gadget`. It leans
only on `maths`. Not to be confused with `manufacture`, which builds the
parts it checks.

**Start reading at.** `assembly.go` for the types; `fit.go` for fit
checks; `pose.go`.

**Lamps.** A part with a `solid` may carry `lamp: {kelvin, watts}`: a
black body of 1000 to 10000 kelvin shining every way from the part's
middle, one light for each repeat. `watts` is not a power. It is the
lamp's strength in the kit's relative light, 0.1 luminance at a metre a
watt, and is not scaled by the picture's exposure: 40 is luminance 4.

The part wears glowing glass in place of its finish, which is still
required. The glass has no colour of its own: it glows with its own
lamp's light alone. A lamp on or under a joint is refused, and so is one
on a solid under 2 cm across at its narrowest, as the part stands.

```yaml
- {id: bulb, at: [0.4, 2.06, 0], rotate-deg: [-90, 0, 0],
   repeat: {count: 6, step: [0.4, 0, 0]}, lamp: {kelvin: 2200, watts: 40},
   solid: {kind: bulb, finish: brass, radius: 0.032, length: 0.14}}
```

`bulb {radius, length}` is a glass globe drawn out to its neck along
local z, the tip at nought: an Edison bulb's shape.

A lamp may say `candela` in place of `watts`: a luminous intensity, as a
candle's is measured. It is then a light of watts a steradian, scaled by
the picture's exposure as the sun is, and its part is a flame as bright
as that light spread over it, with no thin floor.

**Paper.** The `kraft-paper` finish is a sheet: opaque to the eye, it
lets a share of each colour of a lamp's light through diffusely, so a bag
glows with the candle inside it and by nothing of its own. `wax` is a
candle's matte paraffin.

**Varying and settling.** `vary: {seed, turn-deg, lean-deg, swing-deg,
size}` turns, leans, swings and grows each copy of a part by its own draw
of the seed and its path, about its origin. `settle: {reach}` moves each
copy along the assembly's up until its origin rests on the highest box
made before it under it, within reach: a line of bags laid at a flight's
slope stands each bag on the tread under it.
