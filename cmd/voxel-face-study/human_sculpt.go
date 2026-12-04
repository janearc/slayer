package main

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// mouthHeight shapes the mouth centreline across the face.
func mouthHeight(x float64) float64 {
	return -.442 + .025*math.Exp(-math.Pow((math.Abs(x)-.09)/.065, 2)) + .035*x
}

// eyelidHeight sets the eyelid curve across the eye opening.
func eyelidHeight(x float64) float64 {
	side := 1.0
	if x < 0 {
		side = -1
	}
	u := (math.Abs(x) - .275) / .192
	return .194 + .060*u*u + .019*u + .011*side
}

// human builds the sculpted human portrait and assigns its surface finishes.
func (s *sculptor) human() {
	skin := paint("portrait skin", maths.RGB(.55, .31, .199), .12, func(p maths.Vec, _ float64) maths.Light {
		body := maths.RGB(.49, .278, .177)
		front := maths.Smooth(.41, .57, p.Z)
		cheek := math.Exp(-math.Pow((math.Abs(p.X)-.36)/.18, 2)-math.Pow((p.Y+.035)/.19, 2)) * front
		eye := math.Exp(-math.Pow((math.Abs(p.X)-.28)/.18, 2)-math.Pow((p.Y-.24)/.095, 2)) * front
		lip := math.Exp(-math.Pow(p.X/.209, 4)-math.Pow((p.Y+.45)/.083, 4)) * maths.Smooth(.53, .65, p.Z)
		crease := math.Exp(-math.Pow((p.Y-eyelidHeight(p.X))/.009, 2)-math.Pow((math.Abs(p.X)-.28)/.168, 6)) * maths.Smooth(.32, .50, p.Z)
		mouth := math.Exp(-math.Pow((p.Y-mouthHeight(p.X))/.009, 2)-math.Pow(p.X/.212, 6)) * maths.Smooth(.55, .66, p.Z)
		browY := .363 + .058*math.Exp(-math.Pow((math.Abs(p.X)-.30)/.15, 2)) - .013*p.X
		brow := math.Exp(-math.Pow((p.Y-browY)/.018, 2)-math.Pow((math.Abs(p.X)-.27)/.207, 8)) * front
		pore := grain(p, 86, 46)*.055 + grain(p, 19, 52)*.052
		freckle := maths.Smooth(.30, .50, grain(p, 77, 5)) * .32 * math.Exp(-math.Pow((p.Y+.096)/.115, 2)) * maths.Smooth(.39, .59, p.Z)
		body = tone(body, maths.RGB(.58, .255, .178), .43*cheek)
		body = tone(body, maths.RGB(.272, .124, .124), .39*eye+.66*crease)
		body = tone(body, maths.RGB(.374, .127, .12), .68*lip+.33*mouth)
		body = tone(body, maths.RGB(.078, .043, .032), .62*brow*(1+.30*grain(p, 85, 6)))
		return body.Scale(1 + pore - freckle - .23*mouth)
	})
	cranium := ellipsoid(0, .48, -.12, .68, .855, .694)
	midface := ellipsoid(0, .08, .107, .582, .61, .518)
	jaw := ellipsoid(.009, -.365, .058, .508, .492, .481)
	chin := ellipsoid(.016, -.644, .349, .289, .218, .264)
	cheek := mirror(ellipsoid(.377, -.048, .302, .223, .255, .264))
	neck := roll(ellipsoid(.029, -1.05, -.21, .376, .735, .399), -1.05, -.21, .22)
	shoulders := ellipsoid(-.015, -1.77, -.24, 1.43, .64, .685)
	head := join(.167, cranium, midface, jaw, chin, cheek, neck, shoulders)
	// The cheek rises into the lower lid. The upper lid follows a flatter,
	// slightly longer arc, with a shallow fold over it.
	sockets := mirror(ellipsoid(.298, .234, .586, .229, .132, .176))
	head = carve(head, .043, sockets)
	ridges := mirror(ellipsoid(.275, .392, .412, .238, .089, .179))
	lowerLid := mirror(ellipsoid(.257, .159, .437, .205, .082, .154))
	upperLid := mirror(ellipsoid(.263, .240, .440, .192, .083, .143))
	bridge := roll(ellipsoid(-.018, .086, .551, .111, .317, .211), .086, .551, -.37)
	tip := ellipsoid(-.029, -.153, .729, .142, .131, .183)
	wingL := ellipsoid(-.137, -.212, .671, .096, .076, .105)
	wingR := ellipsoid(.089, -.215, .668, .096, .077, .109)
	philtrum := ellipsoid(-.010, -.297, .54, .134, .127, .139)
	upperLip := join(.028, ellipsoid(-.100, -.414, .540, .151, .049, .124),
		ellipsoid(.089, -.413, .554, .147, .052, .114))
	lowerLip := ellipsoid(.007, -.493, .548, .221, .065, .114)
	ear := mirror(ellipsoid(.626, .024, -.029, .136, .232, .139))
	head = join(.071, head, ridges, lowerLid, upperLid, bridge, tip, wingL, wingR, philtrum, upperLip, lowerLip, ear)
	nostrilL := roll(ellipsoid(-.103, -.243, .753, .062, .040, .083), -.243, .753, .47)
	nostrilR := roll(ellipsoid(.046, -.246, .750, .054, .036, .080), -.246, .750, .42)
	concha := mirror(ellipsoid(.693, .024, .042, .069, .138, .110))
	head = carve(head, .018, nostrilL, nostrilR, concha)
	s.field(skin, xyz(-1.57, -2.48, -1.00), xyz(1.57, 1.40, 1.02), .023, func(p maths.Vec) float64 {
		return head(p) + .0020*grain(p, 19, 71) + .00065*grain(p, 81, 27)
	})
	hair := paint("dark sculpted hair", maths.RGB(.054, .027, .015), .22, func(p maths.Vec, _ float64) maths.Light {
		wave := .53 + .11*math.Sin(71*p.X+44*p.Y+12*math.Sin(2.2*p.Z+2*p.Y)+2*grain(p, 8, 81)) + .16*grain(p, 46, 68)
		return tone(maths.RGB(.023, .013, .009), maths.RGB(.096, .051, .025), wave)
	})
	dome := join(.083, ellipsoid(-.03, .588, -.192, .730, .830, .807),
		roll(ellipsoid(.473, -.10, -.39, .279, .831, .408), -.10, -.39, -.14),
		roll(ellipsoid(-.54, -.06, -.27, .239, .836, .435), -.06, -.27, .37))
	hairline := func(p maths.Vec) float64 {
		x := p.X
		temple := .49 * math.Pow(math.Abs(x)/.75, 2)
		overhang := .156 * math.Sin(x*3.7+.49)
		threshold := .732 - temple + overhang
		behind := maths.Smooth(-.19, .40, p.Z)
		return (threshold-p.Y)*behind + (-.88-p.Y)*(1-behind)
	}
	locks := match(dome, hairline)
	s.field(hair, xyz(-.88, -.95, -1.02), xyz(.88, 1.51, .70), .026, func(p maths.Vec) float64 {
		return locks(p) + .004*math.Sin(38*p.X+23*p.Y+5*math.Sin(2.6*p.Y+2*p.Z)) + .0035*grain(p, 8, 61)
	})
}
