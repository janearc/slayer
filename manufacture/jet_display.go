package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
)

// Stations, dimensions, skins and hardware here are authored for display.
// Stage rows are visual cues. XA102 represents the public concept.
type jetProfile struct {
	name                       string
	length, radius             float64
	fanEnd, coldEnd, hotStart  float64
	turbineEnd, exhaustStart   float64
	fanRows, coreRows, hotRows int
	cowl, hardware             maths.Light
}

var jetProfiles = []jetProfile{
	{name: "f110", length: 4.65, radius: .64,
		fanEnd: .20, coldEnd: .48, hotStart: .58, turbineEnd: .70, exhaustStart: .88,
		fanRows: 3, coreRows: 9, hotRows: 3, cowl: maths.RGB(.34, .36, .33), hardware: maths.RGB(.65, .49, .23)},
	{name: "yj93", length: 5.65, radius: .56,
		coldEnd: .46, hotStart: .56, turbineEnd: .63, exhaustStart: .88,
		coreRows: 11, hotRows: 2, cowl: maths.RGB(.45, .46, .42), hardware: maths.RGB(.66, .41, .21)},
	{name: "f119", length: 4.8, radius: .66,
		fanEnd: .23, coldEnd: .43, hotStart: .53, turbineEnd: .65, exhaustStart: .82,
		fanRows: 3, coreRows: 6, hotRows: 2, cowl: maths.RGB(.34, .39, .45), hardware: maths.RGB(.52, .57, .63)},
	{name: "xa102", length: 5.2, radius: .77,
		fanEnd: .23, coldEnd: .49, hotStart: .60, turbineEnd: .70, exhaustStart: .86,
		fanRows: 2, coreRows: 5, hotRows: 2, cowl: maths.RGB(.27, .37, .40), hardware: maths.RGB(.35, .62, .64)},
	{name: "f135", length: 5.55, radius: .73,
		fanEnd: .24, coldEnd: .49, hotStart: .60, turbineEnd: .69, exhaustStart: .84,
		fanRows: 3, coreRows: 6, hotRows: 3, cowl: maths.RGB(.40, .40, .43), hardware: maths.RGB(.56, .39, .28)},
}

type jetDisplay struct {
	profile     jetProfile
	view        string
	afterburner bool
}

type jetSection struct {
	node *assembly.Node
	draw func(j58Build)
}

const (
	jetCase     = "case"
	jetExposed  = "exposed"
	jetExploded = "exploded"
)

// jetDisplayRows registers the embedded jet profiles as display constructors.
func jetDisplayRows() map[string]maker {
	rows := make(map[string]maker, len(jetProfiles))
	for _, profile := range jetProfiles {
		rows[profile.name] = jetDisplay{profile: profile}
	}
	return rows
}

// JetDisplay selects the case, exposed or exploded assembly, or a single
// named section. Every installed view uses the same engine frame.
func JetDisplay(name, view string) (Kind, error) {
	return JetDisplayEffect(name, view, false)
}

// JetDisplayEffect optionally fits display plumes to the complete specimen.
func JetDisplayEffect(name, view string, afterburner bool) (Kind, error) {
	if afterburner && view != "" {
		return Kind{}, fmt.Errorf("manufacture: afterburner requires a complete display")
	}
	if name == A12DisplayKind {
		if view != "" && view != "cutaway" {
			return Kind{}, fmt.Errorf("manufacture: %s component %q; choose cutaway", name, view)
		}
		return kind{name: name, how: a12Display{afterburner: afterburner, cutaway: view == "cutaway"}}, nil
	}
	if name == WS110DisplayKind {
		if view != "" {
			return Kind{}, fmt.Errorf("manufacture: %s is a complete flight study", name)
		}
		return kind{name: name, how: ws110Display{afterburner: afterburner}}, nil
	}
	for _, profile := range jetProfiles {
		if profile.name != name {
			continue
		}
		row := jetDisplay{profile: profile, view: view, afterburner: afterburner}
		switch view {
		case "":
			return kind{name: name, how: row}, nil
		case jetCase, jetExposed, jetExploded:
			return kind{name: name + "-" + view, how: row}, nil
		default:
			for _, section := range profile.sections() {
				if section.node.Name == view {
					return kind{name: name + "-" + view, how: row}, nil
				}
			}
			return Kind{}, fmt.Errorf("manufacture: %s has no jet display component %q", name, view)
		}
	}
	return Kind{}, fmt.Errorf("manufacture: unknown jet display %q", name)
}

// made builds the jet display at the default detail.
func (row jetDisplay) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt builds the selected view of the jet and its optional exhaust.
func (row jetDisplay) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	profile := row.profile
	finishes := gadgetFinishes()
	finishes[gadgetCasting].Colour = profile.cowl
	finishes[gadgetTip].Colour = profile.hardware
	finishes[gadgetBlade].Colour = maths.RGB(.37, .43, .48)
	finishes[gadgetBlade].Gloss = .14
	display := &instrumentAssembly{fine: cut{around: int(spacecraftValue("sides-" + detail))},
		object: good{dressed: finishes}}
	sections := profile.sections()
	hierarchy := profile.hierarchy(sections)
	if report := assembly.CheckReference(hierarchy); report.HasViolation() {
		return good{}, fmt.Errorf("manufacture: %s display frame check: %+v", profile.name, report.Issues)
	}
	if row.view == "" || row.view == jetCase {
		profile.casework(j58Build{assembly: display, place: hierarchy.Frame})
	}
	for index, section := range sections {
		switch row.view {
		case jetExploded:
			// Separate adjacent modules evenly while preserving their orientation.
			spread := (float64(index) - float64(len(sections)-1)*.5) * profile.length * .105
			section.node.Frame.Origin = section.node.Frame.Origin.Add(maths.Up.Scale(spread))
		case "", jetExposed:
		default:
			if row.view != section.node.Name {
				continue
			}
		}
		section.draw(j58Build{assembly: display, place: section.node.Frame.Within(hierarchy.Frame)})
	}
	if err := display.shareRepeats(); err != nil {
		return good{}, err
	}
	if row.afterburner {
		row.exhaustForDisplay(&display.object)
	}
	return display.object, nil
}

// hierarchy records installed references for sections from inlet to exhaust.
func (p jetProfile) hierarchy(sections []jetSection) *assembly.Node {
	// Local +Y runs inlet to exhaust. As displayed, the inlet is at +X.
	frame := maths.NewSubspace(maths.V(p.length*.5, p.radius*1.34, 0),
		maths.Orientation{X: maths.ZAxis.Neg(), Y: maths.XAxis.Neg(), Z: maths.Up}, 1)
	root := &assembly.Node{Name: p.name, Frame: frame}
	for index, section := range sections {
		root.Children = append(root.Children, section.node)
		if index == 0 {
			continue
		}
		previous := sections[index-1].node.Name
		root.Mates = append(root.Mates, assembly.Mate{
			Name:      previous + "-to-" + section.node.Name,
			A:         assembly.AttachmentRef{Child: previous, Name: "aft"},
			B:         assembly.AttachmentRef{Child: section.node.Name, Name: "forward"},
			Tolerance: assembly.FrameTolerance{MaxPosErrM: 1e-8, MaxAngleRad: 1e-8},
		})
	}
	return root
}

// sections orders the authored axial sections of the jet display.
func (p jetProfile) sections() []jetSection {
	var sections []jetSection
	add := func(name string, start, end float64, draw func(j58Build, float64)) {
		length := (end - start) * p.length
		node := &assembly.Node{Name: name, Frame: gadgetAt(0, start*p.length, 0),
			Attachments: map[string]assembly.Attachment{
				"forward": {Frame: maths.Local()},
				"aft":     {Frame: gadgetAt(0, length, 0)},
			}}
		sections = append(sections, jetSection{node: node, draw: func(build j58Build) { draw(build, length) }})
	}
	if p.fanRows > 0 {
		add("fan", 0, p.fanEnd, func(b j58Build, span float64) {
			r := p.radius
			b.turned([][2]float64{{0, .04 * span}, {.13 * r, .10 * span}, {.30 * r, .33 * span}, {.32 * r, .95 * span}, {0, .95 * span}}, gadgetHardware)
			jetDiskRows(b, span*.29, span*.94, r*.28, r*.89, r*.67, p.fanRows, 23, gadgetBlade)
		})
	}
	add("compressor", p.fanEnd, p.coldEnd, func(b j58Build, span float64) {
		r := p.radius
		tip := .64 * r
		if p.fanRows == 0 {
			tip = .78 * r
		}
		b.turned([][2]float64{{0, 0}, {.20 * r, 0}, {.39 * r, .9 * span}, {0, .9 * span}}, gadgetFin)
		jetDiskRows(b, .03*span, .96*span, .26*r, tip, .57*r, p.coreRows, 31, gadgetBlade)
	})
	add("combustor", p.coldEnd, p.hotStart, func(b j58Build, span float64) {
		r := p.radius
		jetShell(b, gadgetExhaust, .07*r, [2]float64{.57 * r, 0}, [2]float64{.75 * r, .23 * span},
			[2]float64{.74 * r, .76 * span}, [2]float64{.54 * r, span})
		for _, along := range []float64{.28 * span, .68 * span} {
			b.turned(j58Ring(.75*r, .82*r, along, along+.03*span), gadgetHardware)
		}
	})
	add("turbine", p.hotStart, p.turbineEnd, func(b j58Build, span float64) {
		r := p.radius
		b.turned(j58Ring(0, .29*r, 0, span*.95), gadgetFin)
		jetDiskRows(b, .07*span, .95*span, .29*r, .67*r, .71*r, p.hotRows, 30, gadgetTip)
	})
	add("exhaust", p.turbineEnd, p.exhaustStart, func(b j58Build, span float64) {
		r := p.radius
		b.turned([][2]float64{{0, 0}, {.29 * r, 0}, {.22 * r, .24 * span}, {0, .52 * span}}, gadgetExhaust)
		for _, ring := range []float64{.26 * r, .42 * r, .58 * r} {
			b.turned(j58Ring(ring, ring+.028*r, .61*span, .67*span), gadgetTip)
		}
		for index := range 8 {
			out := j58Radial(float64(index) * math.Pi / 4)
			centre := maths.Up.Scale(span * .65)
			b.pipe(out.Scale(.24*r).Add(centre), out.Scale(.71*r).Add(centre), .013*r, gadgetHardware)
		}
	})
	add("nozzle", p.exhaustStart, 1, p.nozzle)
	return sections
}

// Rings of skewed display fins. Hub, tip and spacing are proportions of
// the illustration rather than a blade design.
func jetDiskRows(b j58Build, start, end, root, frontTip, aftTip float64, rows, fins int, metal slot) {
	pitch := (end - start) / float64(rows)
	for index := range rows {
		share := float64(index) / float64(max(rows-1, 1))
		tip := frontTip + (aftTip-frontTip)*share
		centre := start + (float64(index)+.5)*pitch
		b.turned(j58Ring(root*.81, root*1.24, centre-pitch*.16, centre+pitch*.16), gadgetHardware)
		for fin := range fins {
			angle := 2 * math.Pi * (float64(fin) + .40*float64(index)) / float64(fins)
			b.add(boxShape(.03*tip, tip-root, min(pitch*.55, tip*.30)),
				j58Blading(angle, root, centre, .37), metal)
		}
	}
}

// jetShell turns an authored profile into a hollow exhaust or intake shell.
func jetShell(b j58Build, metal slot, wall float64, profile ...[2]float64) {
	b.turned(j58Shell(profile, wall), metal)
}

// casework builds the exterior cases and axial collars of the jet.
func (p jetProfile) casework(b j58Build) {
	r, l := p.radius, p.length
	cold := max(p.fanEnd, .17)
	inlet := .90 * r
	collar := .83 * r
	if p.fanRows == 0 {
		inlet, collar = .81*r, .77*r
	}
	jetShell(b, gadgetCasting, .045*r, [2]float64{inlet, 0},
		[2]float64{inlet, cold * l * .76}, [2]float64{collar, l * (cold + .08)},
		[2]float64{collar * .88, l * p.coldEnd}, [2]float64{r * .82, l * (p.coldEnd + .04)},
		[2]float64{r * .80, l * p.turbineEnd}, [2]float64{r * .72, l * (p.turbineEnd + .05)},
		[2]float64{r * .71, l * p.exhaustStart})
	for index, station := range []float64{.025, cold, p.coldEnd + .04, p.hotStart, p.turbineEnd, p.exhaustStart - .015} {
		rim := []float64{inlet, inlet * .98, .83 * r, .825 * r, .81 * r, .72 * r}[index]
		b.turned(j58Ring(rim-.022*r, rim+.072*r, l*station, l*station+.027*r), gadgetHardware)
	}
	if p.name == "xa102" {
		jetShell(b, gadgetFin, .038*r, [2]float64{1.025 * r, .10 * l}, [2]float64{1.02 * r, .37 * l},
			[2]float64{.88 * r, .63 * l})
		jetShell(b, gadgetTip, .029*r, [2]float64{1.054 * r, .145 * l}, [2]float64{1.054 * r, .165 * l})
	}
	if p.name == "f135" {
		p.caseLattice(b)
	}
	for _, angle := range []float64{-.92, .96, 2.13} {
		out := j58Radial(angle)
		line := []maths.Vec{
			out.Scale((inlet + .02*r)).Add(maths.Up.Scale(.12 * l)),
			out.Scale(1.04 * r).Add(maths.Up.Scale(.20 * l)),
			out.Scale(1.01 * r).Add(maths.Up.Scale(.46 * l)),
			out.Scale(.89 * r).Add(maths.Up.Scale(.57 * l)),
		}
		for index := 1; index < len(line); index++ {
			b.pipe(line[index-1], line[index], r*.024, gadgetTip)
		}
	}
	for _, x := range []float64{-.78 * r, .78 * r} {
		for _, station := range []float64{.35, .73} {
			b.add(boxShape(.21*r, .22*r, .34*r), gadgetAt(x, station*l, -.07*r), gadgetFin)
		}
	}
}

// A coarse exterior lattice distinguishes the F135 display case. The
// pattern and its spacing follow the visual treatment of the side view.
func (p jetProfile) caseLattice(b j58Build) {
	for _, band := range [][4]float64{
		{p.coldEnd + .042, p.turbineEnd - .013, .88, .86},
		{p.turbineEnd + .054, p.exhaustStart - .010, .78, .77},
	} {
		for row := range 3 {
			for column := range 18 {
				spot := func(level, index int) maths.Vec {
					fraction := float64(level) / 3
					angle := (float64(index) + .5*float64(level%2)) * 2 * math.Pi / 18
					return j58Radial(angle).Scale(p.radius * (band[2] + (band[3]-band[2])*fraction)).
						Add(maths.Up.Scale(p.length * (band[0] + (band[1]-band[0])*fraction)))
				}
				far := column + row%2
				b.pipe(spot(row, column), spot(row+1, far-1), .010*p.radius, gadgetHardware)
				b.pipe(spot(row, column), spot(row+1, far), .010*p.radius, gadgetHardware)
			}
		}
	}
}

// nozzle constructs the visible nozzle for the requested section span.
func (p jetProfile) nozzle(b j58Build, span float64) {
	r := p.radius
	if p.name == "f119" {
		// The static display has the F119's recognizable flat exhaust opening.
		b.turned(j58Ring(.63*r, .78*r, 0, .23*span), gadgetHardware)
		for _, side := range []float64{-1, 1} {
			b.add(boxShape(.13*r, .84*span, .94*r), gadgetAt(side*.65*r, .11*span, 0), gadgetFin)
			face := maths.NewSubspace(maths.V(0, .12*span, side*.47*r),
				maths.Rotation(maths.XAxis, side*-.13), 1)
			b.add(boxShape(1.33*r, .88*span, .11*r), face, gadgetExhaust)
			for _, x := range []float64{-.40 * r, 0, .40 * r} {
				b.add(boxShape(.085*r, .56*span, .07*r), gadgetAt(x, .24*span, side*.52*r), gadgetHardware)
			}
		}
		return
	}
	throat := .67 * r
	if p.name == "yj93" {
		throat = .72 * r
	}
	jetShell(b, gadgetExhaust, .065*r, [2]float64{throat, 0},
		[2]float64{throat * .85, .8 * span}, [2]float64{throat * .87, span})
	if p.name == "f135" {
		for panel := range 14 {
			turn := float64(panel) * 2 * math.Pi / 14
			b.add(boxShape(.225*r, .048*r, span*(.80+.09*float64(panel%2))),
				j58Blading(turn, .65*r, .53*span, 0), gadgetFin)
		}
		return
	}
	for fin := range 14 {
		turn := float64(fin) * 2 * math.Pi / 14
		out := j58Radial(turn)
		from := out.Scale(throat + .07*r).Add(maths.Up.Scale(.07 * span))
		to := out.Scale(throat*.88 + .06*r).Add(maths.Up.Scale(.94 * span))
		b.pipe(from, to, .023*r, gadgetHardware)
	}
}
