# bioforms/relief

rg search terms: relief, skin pores, furrows, wrinkles, footprint-filtered slope, bump slope, Pores, Furrows, procedural finish, surface detail

**What it is.** Footprint-filtered slopes for procedural skin finish:
`Pores` and `Furrows`. A slope is what a bump map supplies to shading;
filtering by footprint stops fine detail from aliasing at a distance.
One file, about 90 lines.

**Where it sits.** Imported by one file,
`manufacture/animals/vertebrates/mammals/primates/human_skin.go`. It
leans on `maths`, `maths/noise` and `scene/texture`.

**Start reading at.** `relief.go`, the whole package.

**Notes.** One importer, and it is the human body only. The package
doc says "bioform surface finishes" in general; measured use is one
species.
