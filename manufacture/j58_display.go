package manufacture

import (
	"fmt"

	"github.com/janearc/slayer/maths"
)

// J58BypassSpec controls the external display ducts and their enclosing
// diameter in metres. The sourced study remains in j58.yaml.
type J58BypassSpec struct {
	DiameterM float64
	EnvelopeM float64
}

// Both dimensions are authored for the Manufactory display.
var j58Display, j58DisplayError = j58Read.withBypass(J58BypassSpec{
	DiameterM: .13, EnvelopeM: 1.58,
})

// withBypass validates and applies authored J58 bypass dimensions.
func (size j58Sizes) withBypass(spec J58BypassSpec) (j58Sizes, error) {
	size.Tubes.Across, size.Envelope = spec.DiameterM, spec.EnvelopeM
	for _, check := range []func() error{size.sound, size.fits, size.tubesFit, size.coreFits, size.mountsFit} {
		if err := check(); err != nil {
			return j58Sizes{}, err
		}
	}
	return size, nil
}

// J58Display returns a standalone engine or a test stand with a checked
// display duct size. Either kind keeps the regular placement interface.
func J58Display(name string, spec J58BypassSpec) (Kind, error) {
	size, err := j58Read.withBypass(spec)
	if err != nil {
		return Kind{}, err
	}
	switch name {
	case "j58":
		return kind{name: name, how: j58Engine{size: &size}}, nil
	case "j58-test-stand":
		if err := j58StandRead.fits(size); err != nil {
			return Kind{}, err
		}
		return kind{name: name, how: j58Stand{engine: &size}}, nil
	default:
		return Kind{}, fmt.Errorf("manufacture: %q is not a J58 display kind", name)
	}
}

// displaySize returns the configured J58 dimensions or the reference dimensions.
func (row j58Engine) displaySize() j58Sizes {
	if row.size != nil {
		return *row.size
	}
	return j58Display
}

// extent bounds the engine with its configured display dimensions.
func (row j58Engine) extent(_ seed) (maths.Box, error) {
	size := row.displaySize()
	return size.extentIn(size.lying()), nil
}

// displayEngine returns the configured engine size used by the stand.
func (row j58Stand) displayEngine() j58Sizes {
	if row.engine != nil {
		return *row.engine
	}
	return j58Display
}

// extent bounds the stand around its configured engine.
func (row j58Stand) extent(_ seed) (maths.Box, error) {
	return j58StandRead.extent(row.displayEngine()), nil
}
