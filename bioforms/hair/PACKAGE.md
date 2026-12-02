# bioforms/hair

rg search terms: hair, groom, follicle, strand, scalp, pelage, body hair, guide hairs, clumps, wisp field, tangent field, hairline, shaft taper, SurfaceGuides, PinSurface

**What it is.** Grows hair geometry from an indexed rest surface. Each
follicle stays on its triangle when the surface is posed, so `Groom.At`
returns hair parts for any posed copy of the skin. A `Layer` says
material, candidate density and a profile of the skin (face groups or
rest-space landmarks to feather a hairline). Guides, waves, tails,
clumps and wisps shape the strands.

**Where it sits.** Imported by `manufacture` and the primates package.
It leans on `manufacture/geometry`, `maths`, `maths/noise`, `mesh` and
`scene/thing`. Not to be confused with `materials/fibre`, which is the
light scattering of one shaft; this package makes the geometry.

**Start reading at.** `README.md` beside it for use; `groom.go` for
`New` and `Groom`; `guide.go` and `surface_guides.go` for guides.

**Notes.** The largest of the bioform packages (about 1,700 lines).
