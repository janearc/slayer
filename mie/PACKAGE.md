# mie

rg search terms: Mie scattering, scattering by a sphere, extinction efficiency,
asymmetry parameter, cloud droplets, log-normal population, NewPopulation,
Average, single scattering albedo, Bohren Huffman

**What it is.** Mie scattering of light by a homogeneous sphere, worked from
Maxwell's equations by the method of Bohren and Huffman. For one sphere it
gives the extinction and scattering efficiencies and the asymmetry parameter.

`Population` is a log-normal distribution of radii (the shape of cloud
droplets); its `Average` gives a radiative transfer solver the mean cross
section, single-scattering albedo and asymmetry at one wavelength. No
polarisation, no non-spherical particles.

**Where it sits.** Imported by `airs` only. It imports no slayer package. Not
to be confused with `skylight`, which solves the light in the air using such
numbers.

**Start reading at.** `doc.go` for scope; `sphere.go` for the sphere;
`population.go` for averaging.
