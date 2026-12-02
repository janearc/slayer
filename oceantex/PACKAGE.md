# oceantex

rg search terms: sea surface, ocean texture, waves, View, Render, glint, Cox and
Munk, sea state, SeaState, swell, foam, shore, tide, chlorophyll, sources.yaml

**What it is.** A CPU reference for drawing the sea from any point of view,
beach to orbit, from published formulas and measurements. `View` is a picture
from any camera; `Render` is a square tiling texture from straight above. Waves
at least as long as a pixel are drawn; shorter ones become roughness that
widens the sun's glint. Also sea state, swell, foam, shore, tide and water
colour. Every measured number lives in `sources.yaml` and `limits.yaml`.

**Where it sits.** Imported by `arid`, `gpu`, `manufacture`, `scene/bay`,
`scene/hanauma`, `scene/honopu`, `scene/seaside` and `improv/moonlake/ocean`,
`seawater` and `omnipositor`. It leans on `maths` and `titan`. Not to be
confused with `session/ocean_*.go`, which stage the sea for a draw.

**Start reading at.** `doc.go` and `README.md` for scope; `view.go` for `View`;
`sources.yaml` for the numbers.

**Notes.** The README says several derivations still need review.
