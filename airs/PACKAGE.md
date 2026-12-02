# airs

rg search terms: planet air, shells from the ground up, Venus air, Earth
air, venus.yaml, earth.yaml, rayleigh cross section, extinction albedo
asymmetry, ozone, ground albedo, per metre, cloud, column

**What it is.** The air of a planet as the solver of light in air takes
it: shells from the ground up, each with the gas's scattering and
absorption and the particles' extinction, albedo and asymmetry, per
metre at one wavelength, plus the ground's albedo. Venus is the first
air and Earth the second. Everything each is made of is in `venus.yaml`
and `earth.yaml`, each number marked as read from a source or picked.

**Where it sits.** Read by `airlight` and `session`. It leans on `mie`
for the scattering of cloud and haze droplets. Not to be confused with
`airlight`, which turns an air into sky and sun, or `skylight`, which
solves the light.

**Start reading at.** `doc.go` for the model and its sources;
`profile.go` for the shape of an air; `earth.go` and `sun.go`.

**Notes.** None.
