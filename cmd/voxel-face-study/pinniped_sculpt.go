package main

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// walrus builds the standalone walrus portrait and its hide and tusk finishes.
func (s *sculptor) walrus() {
	hide := paint("walrus hide", maths.RGB(.27, .13, .082), .13, func(p maths.Vec, _ float64) maths.Light {
		muzzle := maths.Smooth(.70, 1.01, p.Z) * (1 - maths.Smooth(.44, .72, math.Abs(p.X)))
		mottle := .50 + .24*grain(p, 5, 741) + .15*grain(p, 19, 74) + .14*grain(p, 58, 8)
		seam := math.Exp(-math.Pow((p.Y+.399+.042*p.X*p.X)/.020, 2)-math.Pow(p.X/.50, 6)) * maths.Smooth(.60, .95, p.Z)
		noseX := math.Abs(p.X) - .102
		nostril := math.Exp(-math.Pow(noseX/.063, 2)-math.Pow((p.Y-.271+.37*noseX)/.025, 2)) * maths.Smooth(.78, .96, p.Z)
		return tone(maths.RGB(.15, .064, .041), maths.RGB(.41, .228, .144), mottle).Scale(1 - .57*seam - .65*nostril).
			Scale(1 + .43*muzzle)
	})
	skull := ellipsoid(0, .57, -.18, .84, .80, .78)
	neck := roll(ellipsoid(0, -.85, -.70, 1.54, 1.61, 1.20), -.85, -.70, -.18)
	cheeks := mirror(ellipsoid(.54, .19, .23, .46, .67, .49))
	jowl := ellipsoid(0, -.47, .31, .70, .47, .48)
	bosses := mirror(ellipsoid(.29, -.045, .73, .40, .39, .47))
	brow := mirror(ellipsoid(.47, .59, .475, .27, .245, .24))
	head := join(.24, skull, neck, cheeks, jowl, bosses, brow)
	orbit := mirror(ellipsoid(.57, .55, .667, .116, .083, .136))
	nostrils := mirror(ellipsoid(.108, .269, 1.035, .085, .046, .131))
	mouth := ellipsoid(0, -.395, 1.004, .487, .018, .135)
	head = carve(head, .044, orbit, nostrils, mouth)
	s.field(hide, xyz(-1.67, -2.61, -2.13), xyz(1.67, 1.49, 1.31), .036, func(p maths.Vec) float64 {
		neckWeight := (1 - maths.Smooth(-.45, .31, p.Y)) * (1 - maths.Smooth(.48, .95, p.Z))
		wrinkle := math.Sin(19*(p.Y+.23*p.X*p.X+.08*p.Z) + 2.3*grain(p, 2.5, 31))
		return head(p) + .010*neckWeight*wrinkle + .005*grain(p, 15, 771) + .0018*grain(p, 43, 13)
	})
	eye := paint("walrus dark eyes", maths.RGB(.048, .025, .016), .85, nil)
	ivory := paint("walrus ivory", maths.RGB(.68, .51, .30), .28, func(p maths.Vec, _ float64) maths.Light {
		age := maths.Smooth(-.83, -.33, p.Y)
		band := .08*math.Sin(90*p.Y+12*p.X) + .12*grain(p, 17, 86)
		return tone(maths.RGB(.69, .57, .40), maths.RGB(.41, .264, .117), .14+.57*age+band)
	})
	tan := paint("coarse tan vibrissae", maths.RGB(.42, .28, .157), .24, nil)
	light := paint("pale vibrissae", maths.RGB(.66, .48, .29), .19, nil)
	for _, sign := range []float64{-1, 1} {
		x := .572 * sign
		c := xyz(x, .543, .622)
		s.eyeBall(eye, c, xyz(.111, .078, .094))
		length := 1.0
		if sign < 0 {
			length = .91
		}
		s.strand(ivory, xyz(sign*.373, -.303, .884), xyz(sign*.51, -.61-length, .99), xyz(sign*.114, 0, -.039), .115, .014, .013)
		for i := 0; i < 62; i++ {
			col, row := float64(i%8), float64(i/8)
			j := math.Sin(float64(i)*13.7 + sign)
			u := .094 + .059*col + .019*j
			v := .097 - .042*row + .013*j
			z := .72 + .447*math.Sqrt(max(.05, 1-math.Pow((u-.29)/.4, 2)-math.Pow((v+.045)/.39, 2)))
			root := xyz(sign*u, v, z)
			tip := xyz(sign*(u+.10+.048*j), v-.193-.014*col-.046*j, z+.115+.065*j)
			hair := tan
			if i%3 == 0 {
				hair = light
			}
			s.strand(hair, root, tip, xyz(sign*.027, 0, .033), .0079, .0028, .0042)
		}
	}
}

// seal builds the seal portrait with its spotted coat and eyes.
func (s *sculptor) seal() {
	skin := paint("mottled seal coat", maths.RGB(.26, .24, .22), .24, func(p maths.Vec, _ float64) maths.Light {
		base := .39 + grain(p, 4.4, 247)*.52 + grain(p, 14.9, 874)*.17
		belly := maths.Smooth(-.8, -.31, -p.Y) * maths.Smooth(.08, .9, p.Z)
		spots := maths.Smooth(.08, .33, grain(p, 8.3, 93)+.33*grain(p, 18.7, 21))
		spots *= 1 - .7*maths.Smooth(.74, 1.02, p.Z)
		base += .29*belly - .56*spots
		seam := math.Exp(-math.Pow((p.Y+.449+.087*p.X*p.X)/.019, 2)-math.Pow(p.X/.515, 6)) * maths.Smooth(.63, .87, p.Z)
		return tone(maths.RGB(.067, .062, .058), maths.RGB(.52, .48, .395), base).Scale(1 - .65*seam)
	})
	head := join(.24, ellipsoid(0, .41, -.12, .87, .77, .77),
		roll(ellipsoid(0, -.82, -.62, 1.21, 1.69, 1.10), -.82, -.62, -.28),
		ellipsoid(0, -.31, .21, .64, .50, .67),
		mirror(ellipsoid(.254, -.20, .63, .355, .34, .515)),
		mirror(ellipsoid(.417, .31, .375, .357, .32, .298)))
	sockets := mirror(ellipsoid(.49, .255, .694, .176, .141, .185))
	mouth := ellipsoid(0, -.448, 1.014, .46, .016, .154)
	head = carve(head, .032, sockets, mouth)
	s.field(skin, xyz(-1.34, -2.65, -1.95), xyz(1.34, 1.39, 1.27), .029, func(p maths.Vec) float64 {
		return head(p) + .005*grain(p, 21, 13) + .0022*grain(p, 55, 19)
	})
	nose := paint("slate seal nose", maths.RGB(.04, .036, .032), .43, func(p maths.Vec, _ float64) maths.Light {
		return maths.RGB(.057, .052, .048).Scale(.86 + .23*grain(p, 36, 21) + .21*maths.Smooth(-.25, .04, p.Y))
	})
	leather := join(.048, ellipsoid(0, -.12, 1.046, .253, .131, .161),
		ellipsoid(0, -.211, 1.064, .116, .102, .106))
	nares := mirror(roll(ellipsoid(.106, -.157, 1.174, .036, .049, .056), -.157, 1.174, -.32))
	leather = carve(leather, .019, nares, ellipsoid(0, -.295, 1.175, .020, .086, .047))
	s.field(nose, xyz(-.34, -.43, .80), xyz(.34, .07, 1.28), .012, leather)
	eye := paint("seal wet eyes", maths.RGB(.012, .009, .008), .98, func(p maths.Vec, _ float64) maths.Light {
		r := math.Hypot(math.Abs(p.X)-.502, p.Y-.268)
		return tone(maths.RGB(.010, .014, .017), maths.RGB(.075, .046, .022), maths.Smooth(.09, .165, r)*.52)
	})
	cream := paint("seal whiskers", maths.RGB(.59, .54, .43), .27, nil)
	for _, sign := range []float64{-1, 1} {
		x := .484 * sign
		c := xyz(x, .262, .627)
		s.eyeBall(eye, c, xyz(.164, .139, .145))
		for i := 0; i < 13; i++ {
			row, col := float64(i%3), float64(i/3)
			j := math.Sin(17*float64(i) + sign)
			root := xyz(sign*(.202+.064*col), -.223-.066*row+.015*j, 1.11-.019*col-.024*row)
			tip := xyz(sign*(.77+.095*col+.07*j), -.24-.171*row-.04*col+.04*j, 1.125+.099*j)
			s.strand(cream, root, tip, xyz(0, .08, .08), .0065, .0025, .0038)
		}
		for i := 0; i < 3; i++ {
			j := float64(i)
			s.strand(cream, xyz(sign*(.47+.051*j), .503-.035*j, .60), xyz(sign*(.53+.093*j), .74-.035*j, .67), xyz(0, .012, .03), .005, .0022, .0038)
		}
	}
}
