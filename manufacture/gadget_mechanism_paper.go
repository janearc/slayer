package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// kraftPaperSource is where the kraft paper finish's numbers come from:
// picked, not measured. Nothing could be read for a paper bag's diffuse
// transmittance; these are a brown kraft bag's, by eye and recalled, and
// a spectrophotometer reading of one is what would replace them.
const kraftPaperSource = "picked: unbleached kraft, a brown paper bag of " +
	"about 70 g a square metre, reflecting about 0.45 of red light and " +
	"less toward blue, by eye; letting about 0.15 of red light through " +
	"diffusely, less of blue, recalled of thin brown paper held to a lamp"

// kraftPaperReflects is what brown kraft paper reflects of red, green and
// blue: picked, a tan brown by eye.
var kraftPaperReflects = maths.RGB(.45, .30, .15)

// kraftPaperLets is what brown kraft paper lets through diffusely of red,
// green and blue: picked, about a sixth of red and less of blue, so a lamp
// behind it glows warmer than the lamp. Each colour reflects and passes no
// more than all of it between them.
var kraftPaperLets = maths.RGB(.16, .10, .05)

// waxSource is where the wax finish's colour comes from.
const waxSource = "picked: a white paraffin candle, by eye"

// waxColour is a white paraffin candle's colour: picked, a warm white.
var waxColour = maths.RGB(.80, .78, .70)

// dressPaper puts the kraft paper and wax finishes among an assembly's
// finishes: a thin sheet that lets a lamp's light through it diffusely and
// glows by nothing of its own, and a candle's matte wax.
func dressPaper(finishes looks) {
	finishes[mechanismKraftPaper] = &thing.Material{Name: "kraft paper",
		Source: kraftPaperSource, Colour: kraftPaperReflects,
		Sheet: kraftPaperLets}
	finishes[mechanismWax] = &thing.Material{Name: "paraffin wax",
		Source: waxSource, Colour: waxColour}
}
