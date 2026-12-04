// Package observe defines the geometry and value types exchanged by observation
// planners and providers. Adapters translate domain objects into these values.
package observe

// Purpose identifies the contribution a query asks a provider to consider.
type Purpose uint8

const (
	PurposePrimary Purpose = iota + 1
	PurposeShadow
	PurposeTransmission
	PurposeReflection
	PurposeIllumination
)

// Valid recognizes the defined query purposes.
func (p Purpose) Valid() bool { return p >= PurposePrimary && p <= PurposeIllumination }

// Outcome applies only to the answer's scope and the originating query.
type Outcome uint8

const (
	// OutcomeUnknown is the zero value. The provider could not prove what to do.
	OutcomeUnknown Outcome = iota
	OutcomeEmpty
	OutcomeResolved
	OutcomeRefine
)

// StatusKind describes execution independently of the geometric outcome.
type StatusKind uint8

const (
	StatusOK StatusKind = iota
	StatusBudgetExceeded
	StatusCancelled
	StatusError
)

// Status reports execution. Code is a provider-specific machine-readable detail.
type Status struct {
	Kind StatusKind
	Code string
}

// Instant is an exact offset from the Unix epoch. Nanoseconds is the
// nonnegative fractional part, so half a second before the epoch is
// Instant{Seconds: -1, Nanoseconds: 500000000}. Adapters identify propagation
// and handle any conversion from their own time scales.
type Instant struct {
	Seconds     int64
	Nanoseconds uint32
}

// Valid requires a normalized fractional part, even before the Unix epoch.
func (t Instant) Valid() bool { return t.Nanoseconds < 1_000_000_000 }

// Before compares normalized instants without converting to total nanoseconds.
func (t Instant) Before(other Instant) bool {
	return t.Seconds < other.Seconds || (t.Seconds == other.Seconds && t.Nanoseconds < other.Nanoseconds)
}

// TimeWindow is a closed interval. PropModel identifies how the provider relates
// the observation time to source time.
type TimeWindow struct {
	Start, End Instant
	PropModel  string
}

// Valid requires normalized endpoints in chronological order.
func (w TimeWindow) Valid() bool {
	return w.Start.Valid() && w.End.Valid() && !w.End.Before(w.Start)
}

// Footprint is a rectangle in pixel-edge coordinates, before filter or motion
// expansion. MotionPx is a conservative maximum displacement per axis.
type Footprint struct {
	MinPxX, MinPxY float64
	MaxPxX, MaxPxY float64
	FilterRadiusPx float64
	MotionPx       float64
}

// Valid requires finite, ordered pixel bounds and nonnegative expansion.
func (f Footprint) Valid() bool {
	return finite(f.MinPxX) && finite(f.MinPxY) && finite(f.MaxPxX) && finite(f.MaxPxY) &&
		f.MinPxX <= f.MaxPxX && f.MinPxY <= f.MaxPxY &&
		finite(f.FilterRadiusPx) && f.FilterRadiusPx >= 0 &&
		finite(f.MotionPx) && f.MotionPx >= 0
}

// Tolerance describes an absolute error in the units of the queried quantity,
// a dimensionless relative error, and a minimum transmitted fraction in [0, 1].
// Providers specify the quantity and units when applying these limits.
type Tolerance struct {
	MaxRelErr      float64
	MaxAbsErr      float64
	MinTransmitted float64
}

// Valid checks the error limits and the minimum transmission fraction.
func (t Tolerance) Valid() bool {
	return finite(t.MaxRelErr) && t.MaxRelErr >= 0 &&
		finite(t.MaxAbsErr) && t.MaxAbsErr >= 0 &&
		finite(t.MinTransmitted) && t.MinTransmitted >= 0 && t.MinTransmitted <= 1
}

// Budget describes upper limits for a query, in node opens and bytes.
type Budget struct {
	MaxNodeOpens uint64
	MaxMemBytes  uint64
}

// Query requests an observation of one scope at the given revision.
type Query struct {
	ID        string
	Revision  uint64
	ScopeID   string
	Purpose   Purpose
	Time      TimeWindow
	Frustum   Frustum
	Footprint Footprint
	Tol       Tolerance
	Budget    Budget
}

// Answer describes the provider's result. EstErr uses the units of the queried
// quantity, CostUnits is provider-defined, and ReuseToken is opaque to callers.
type Answer struct {
	ScopeID    string
	Outcome    Outcome
	Status     Status
	Bounds     Bounds3
	EstErr     float64
	CostUnits  uint64
	ReuseToken string
}

// EffectiveOutcome returns Unknown for a failed execution or unrecognized
// outcome. Callers should use this value before acting on an answer.
func (a Answer) EffectiveOutcome() Outcome {
	if a.Status.Kind != StatusOK {
		return OutcomeUnknown
	}
	switch a.Outcome {
	case OutcomeEmpty, OutcomeResolved, OutcomeRefine:
		return a.Outcome
	default:
		return OutcomeUnknown
	}
}
