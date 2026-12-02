package manufacture

import (
	"fmt"
	"math"
)

const crankRevolutionDeg = 360
const fourStrokeCycleDeg = 2 * crankRevolutionDeg
const tdcComparisonDeg = 1e-7

// pinPhaseDeg describes the journal in the crank's local frame.
// The crank phase list is the right bank, and the left bank adds the lead.
func (spec VEngineThrowSpec) pinPhaseDeg(station, bank int) float64 {
	phase := spec.CrankPhasesDeg[station]
	if bank == 0 {
		phase += spec.LeftCrankpinLeadDeg
	}
	return phase
}

// checkFiringOrder validates an even-fire four-stroke order. Cylinder
// numbers run front to rear on the right bank, then front to rear on
// the left bank. The first cylinder defines the cycle's angular origin.
func (spec VEngineDisplaySpec) checkFiringOrder() error {
	p := spec.RotatingThrow
	perBank := spec.Cylinders / 2
	if len(p.CrankPhasesDeg) != perBank {
		return fmt.Errorf("firing order needs one right-bank crank phase per throw")
	}
	if len(p.FiringOrder) != spec.Cylinders {
		return fmt.Errorf("firing order needs all %d cylinders", spec.Cylinders)
	}
	for _, phase := range p.CrankPhasesDeg {
		if !(phase >= 0 && phase < crankRevolutionDeg) {
			return fmt.Errorf("crank phase %g is outside [0, 360)", phase)
		}
	}
	var seen [16]bool
	var firstTDC float64
	step := fourStrokeCycleDeg / float64(spec.Cylinders)
	for index, cylinder := range p.FiringOrder {
		if cylinder < 1 || cylinder > spec.Cylinders || seen[cylinder-1] {
			return fmt.Errorf("invalid or repeated firing cylinder %d", cylinder)
		}
		seen[cylinder-1] = true
		station := (cylinder - 1) % perBank
		bank, axis := 1, -spec.BankAngleDeg/2
		if cylinder > perBank {
			bank, axis = 0, spec.BankAngleDeg/2
		}
		tdc := axis - p.pinPhaseDeg(station, bank)
		if index == 0 {
			firstTDC = tdc
		}
		angle := float64(index) * step
		errDeg := math.Remainder(firstTDC+angle-tdc, crankRevolutionDeg)
		if math.Abs(errDeg) > tdcComparisonDeg {
			return fmt.Errorf("firing cylinder %d at %g° from the first event misses TDC by %g°", cylinder, angle, math.Abs(errDeg))
		}
	}
	return nil
}
