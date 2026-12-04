package manufacture

import (
	"fmt"

	"github.com/janearc/slayer/maths"
)

// Each section is drawn in the complete engine's frame. The axial offsets
// are used only in the exploded display to make the core sections readable.
var j58CoreSections = []struct {
	name       string
	explodeAft float64
	draw       func(j58Sizes, j58Build)
}{
	{"compressor", -1.1, j58Sizes.compressor},
	{"combustor-manifold", -.3, j58Sizes.burnerCans},
	{"turbine", .5, j58Sizes.turbine},
	{"afterburner", 1.15, j58Sizes.afterburnerInside},
	{"nozzle", 1.75, j58Sizes.nozzle},
}

// compressor assembles the J58 compressor stages behind the spinner.
func (size j58Sizes) compressor(build j58Build) {
	size.spinner(build)
	size.vanes(build)
	size.compressorBlades(build)
}

// J58Component draws a named section, the exposed core, or its exploded
// display. Sections and the exposed core share the full display's origin,
// scale and orientation, so coincident scene placements register them.
func J58Component(name string, spec J58BypassSpec) (Kind, error) {
	size, err := j58Read.withBypass(spec)
	if err != nil {
		return Kind{}, err
	}
	var draw func(j58Sizes, j58Build)
	switch name {
	case "lit-nozzle":
		draw = func(size j58Sizes, build j58Build) {
			size.nozzle(build)
			size.afterburnerInside(build)
		}
	case "case":
		draw = func(size j58Sizes, build j58Build) {
			size.cases(build)
			size.flanges(build)
			size.lugs(build)
		}
	case "bypass-ducts":
		draw = j58Sizes.bypassTubes
	case "exposed", "exploded":
		draw = func(size j58Sizes, build j58Build) {
			for _, section := range j58CoreSections {
				placed := build
				if name == "exploded" {
					shift := maths.NewSubspace(maths.Up.Scale(section.explodeAft),
						maths.Identity, spaceOne)
					placed.place = shift.Within(build.place)
				}
				section.draw(size, placed)
			}
		}
	default:
		for _, section := range j58CoreSections {
			if section.name == name {
				draw = section.draw
				break
			}
		}
		if draw == nil {
			return Kind{}, fmt.Errorf("manufacture: unknown J58 component %q", name)
		}
	}
	return kind{name: "j58-" + name, how: j58Component{size: size, draw: draw, lit: name == "lit-nozzle"}}, nil
}

type j58Component struct {
	size j58Sizes
	draw func(j58Sizes, j58Build)
	lit  bool
}

// made builds a standalone J58 component at the default detail.
func (row j58Component) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt builds and finishes the selected J58 component at the requested detail.
func (row j58Component) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	assembly := &instrumentAssembly{fine: cut{around: int(spacecraftValue("sides-" + detail))},
		object: good{dressed: row.size.dressedCopy()}}
	frame := row.size.lying()
	row.draw(row.size, j58Build{assembly: assembly, place: frame})
	if row.lit {
		assembly.object.volumes = row.size.displayFlame(frame, 0)
	}
	if err := assembly.shareRepeats(); err != nil {
		return good{}, err
	}
	if assembly.trouble != nil {
		return good{}, assembly.trouble
	}
	return assembly.object, nil
}
