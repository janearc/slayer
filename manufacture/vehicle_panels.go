package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

type vehiclePanels struct {
	Along  int `yaml:"along"`
	Around int `yaml:"around"`

	openStations [2]int
}

// valid checks the panel counts and their relation to the loft stations.
func (p vehiclePanels) valid(stations int) bool {
	return p.Along >= 1 && p.Along <= 8 && p.Around >= 3 && p.Around <= 20 &&
		(stations-1)*p.Along*p.Around <= 768
}

// panelLoft draws separate closed plates over a continuous inner shell.
// Panel edges follow the same piecewise ruled surface as the unpanelled loft.
func (b *showcaseBuild) panelLoft(role slot, rings [][]maths.Vec, panels *vehiclePanels) {
	if panels == nil {
		b.add(alfaLoft{rings}, maths.Local(), role)
		return
	}
	const gap = .007
	const plateDepth = .025
	const backingSurface = .005
	const backingBase = .038
	centres := make([]maths.Vec, len(rings))
	for i, ring := range rings {
		centres[i] = geometry.Middle(ring)
	}
	var backing surface
	open := func(station int) bool {
		return station >= panels.openStations[0] && station < panels.openStations[1]
	}
	for i := 1; i < len(rings); i++ {
		from, to := rings[i-1], rings[i]
		near, far := centres[i-1], centres[i]
		full := float64(len(from))
		// A cutaway keeps the lower backing intact and exposes the top
		// between two stations. Cap the edges where the top backing ends.
		backing = append(backing, panelStrip(from, to, near, far, 0, 1, full/2, full, backingSurface, backingBase,
			i == 1, i == len(rings)-1, open(i-1))...)
		if !open(i - 1) {
			backing = append(backing, panelStrip(from, to, near, far, 0, 1, 0, full/2, backingSurface, backingBase,
				i == 1 || open(i-2), i == len(rings)-1 || open(i), false)...)
		}
		for band := range panels.Along {
			y0, y1 := (float64(band)+gap)/float64(panels.Along), (float64(band+1)-gap)/float64(panels.Along)
			first := 0
			if open(i - 1) {
				first = panels.Around / 2
			}
			for panel := first; panel < panels.Around; panel++ {
				start := (float64(panel) + gap) * float64(len(from)) / float64(panels.Around)
				end := (float64(panel+1) - gap) * float64(len(from)) / float64(panels.Around)
				skin := panelStrip(from, to, near, far, y0, y1, start, end, 0, plateDepth, true, true, true)
				b.add(vehicleSkin{outwardMechanismSkin(skin)}, maths.Local(), role)
			}
		}
	}
	seam := showcasePanelSeam
	if role == showcaseAccent {
		seam = showcaseTrimSeam
	}
	b.add(vehicleSkin{outwardMechanismSkin(backing)}, maths.Local(), seam)
	// Close the ends independently. The central cavity remains hollow.
	for _, index := range []int{0, len(rings) - 1} {
		neighbour := 1
		if index > 0 {
			neighbour = index - 1
		}
		end := rings[index]
		inset := make([]maths.Vec, len(end))
		for i := range end {
			inset[i] = panelMix(end[i], rings[neighbour][i], .014)
		}
		b.add(alfaLoft{[][]maths.Vec{end, inset}}, maths.Local(), role)
	}
}

type vehicleSkin struct{ surface }

// skin returns the panel triangles already built for this skin.
func (skin vehicleSkin) skin(cut) surface { return skin.surface }

// panelMix interpolates two panel points in the same frame.
func panelMix(a, b maths.Vec, fraction float64) maths.Vec { return a.Add(b.Sub(a).Scale(fraction)) }

// panelStrip builds a closed strip between neighbouring panel boundaries.
func panelStrip(from, to []maths.Vec, near, far maths.Vec,
	along0, along1, start, end, outer, inner float64, closeNear, closeFar, closeSides bool,
) surface {
	var triangles surface
	point := func(along, around, depth float64) maths.Vec {
		n := int(math.Floor(around))
		next := (n + 1) % len(from)
		arc := around - float64(n)
		n %= len(from)
		a := panelMix(from[n], from[next], arc)
		b := panelMix(to[n], to[next], arc)
		return panelMix(panelMix(a, b, along), panelMix(near, far, along), depth)
	}
	for prior := start; prior < end; {
		next := min(end, math.Floor(prior)+1)
		a, b := point(along0, prior, outer), point(along0, next, outer)
		c, d := point(along1, next, outer), point(along1, prior, outer)
		e, f := point(along0, prior, inner), point(along0, next, inner)
		g, h := point(along1, next, inner), point(along1, prior, inner)
		triangles = geometry.Quad(triangles, a, b, c, d)
		triangles = geometry.Quad(triangles, f, e, h, g)
		if closeNear {
			triangles = geometry.Quad(triangles, b, a, e, f)
		}
		if closeFar {
			triangles = geometry.Quad(triangles, d, c, g, h)
		}
		if closeSides && prior == start {
			triangles = geometry.Quad(triangles, a, d, h, e)
		}
		if closeSides && next == end {
			triangles = geometry.Quad(triangles, c, b, f, g)
		}
		prior = next
	}
	return triangles
}
