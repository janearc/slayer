# bioforms/ocular

rg search terms: eye, iris, pupil, sclera, cornea, eye reflectance, eye chart, HumanIris, Morphology, Palette, NewSurface, Human, iris colour brown blue

**What it is.** Procedural reflectance for an eye, evaluated in the
eye's rest chart. A `Spec` (palette, pupil, morphology) becomes a
`Surface` through `NewSurface`; `Human` gives the spec for a chosen
`HumanIris` colour. It makes no geometry.

**Where it sits.** Imported by `manufacture` and the primates package.
It leans on `maths` and `maths/noise` only. Not to be confused with
`bioforms/pigment`, which is skin and coat markings.

**Start reading at.** `surface.go` for `Spec` and `NewSurface`;
`human.go` for the human iris choices.
