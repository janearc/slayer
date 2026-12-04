package swatches

import "github.com/janearc/libtheme-css/primitives/swatch"

// The numbers of CIE 1976 L*a*b*, each defined by CIE 15:2004 and none
// chosen: the lightness scale and its offset, the two colour axes'
// scales, and the cube root's edge, under which the curve is a line.
const (
	// labScale is defined: L* is 116 times the cube root, less labOffset.
	labScale = 116
	// labOffset is defined: the 16 taken from 116 times the cube root.
	labOffset = 16
	// labRed is defined: a* is 500 times the difference of two roots.
	labRed = 500
	// labYellow is defined: b* is 200 times the difference of two roots.
	labYellow = 200
	// labEdge is defined: 6/29, where the cube root meets its line.
	labEdge = 6.0 / 29
	// labFoot is defined: 4/29, where the line meets nought light.
	labFoot = 4.0 / 29
	// labSlope is defined: 3 (6/29)^2, the slope of the line below.
	labSlope = 3 * labEdge * labEdge
)

// Lab is a colour a colorimeter reads in CIE 1976 L*a*b* against D65
// white: its lightness from nought to a hundred, and a and b, how red
// against green and how yellow against blue it is. A wood's colour is
// measured so, and Light turns it into slayer's light.
func Lab(lightness, red, yellow float64) swatch.Swatch {
	white := swatch.WhitePoint()
	x, y, z := white.XYZ()
	middle := (lightness + labOffset) / labScale
	return swatch.FromXYZ(x*unrooted(middle+red/labRed), y*unrooted(middle),
		z*unrooted(middle-yellow/labYellow))
}

// unrooted is the share of white a Lab root stands for: its cube above
// the edge, and below it the line that keeps the dark end straight.
func unrooted(root float64) float64 {
	if root > labEdge {
		return root * root * root
	}
	return labSlope * (root - labFoot)
}
