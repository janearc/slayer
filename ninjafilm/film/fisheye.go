package film

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// Fisheye projects a ray at angle theta from the optical axis to a
// radius proportional to theta. Wide is the angle across the horizontal
// diameter, in radians. The image uses square pixels.
type Fisheye struct {
	Wide float64
}

// Ray is the direction through the centre of a pixel.
func (lens Fisheye) Ray(x, y, w, h int, band maths.Band) maths.Ray {
	return lens.RayThrough(x, y, 0, 0, w, h, band)
}

// RayThrough is the direction through an offset within a pixel, in pixel
// units to the right and down.
func (lens Fisheye) RayThrough(x, y int, across, down float64, w, h int,
	_ maths.Band) maths.Ray {
	ahead := maths.Ray{Dir: maths.V(0, 0, -1)}
	if w <= 0 || h <= 0 {
		return ahead
	}
	radiansPerPixel := lens.Wide / float64(w)
	right := (float64(x) + 0.5 + across - float64(w)/2) * radiansPerPixel
	up := (float64(h)/2 - float64(y) - 0.5 - down) * radiansPerPixel
	angle := math.Hypot(right, up)
	if angle == 0 {
		return ahead
	}
	sine, cosine := math.Sincos(angle)
	scale := sine / angle
	return maths.Ray{Dir: maths.V(right*scale, up*scale, -cosine)}
}
