package workingview

import (
	"time"

	"github.com/janearc/slayer/internal/observability"
)

const (
	workingCullMetric   = "ferruccio_working_cull_seconds"
	workingUploadMetric = "ferruccio_working_upload_prepare_seconds"
	workingEncodeMetric = "ferruccio_working_encode_seconds"
	workingSubmitMetric = "ferruccio_working_submit_seconds"
)

// drawTiming splits host-side work without using additional clocks when disabled.
type drawTiming struct {
	enabled bool
	uploads time.Duration
}

// now starts a measurement only when working-view timing is enabled.
func (timing *drawTiming) now() time.Time {
	if timing.enabled {
		return time.Now()
	}
	return time.Time{}
}

// uploaded adds a completed upload interval to this frame’s timing.
func (timing *drawTiming) uploaded(start time.Time) {
	if !start.IsZero() {
		timing.uploads += time.Since(start)
	}
}

// culling records the elapsed culling phase when timing is enabled.
func (timing *drawTiming) culling(start, end time.Time) {
	if timing.enabled {
		observability.Observe(workingCullMetric, (end.Sub(start) - timing.uploads).Seconds())
	}
}

// preparation records preparation time alongside the accumulated upload work.
func (timing *drawTiming) preparation(start, end time.Time) {
	if timing.enabled {
		observability.Observe(workingUploadMetric, (end.Sub(start) + timing.uploads).Seconds())
	}
}

// observeDrawPhase records a draw phase measured from a nonzero start time.
func observeDrawPhase(name string, start time.Time) {
	if !start.IsZero() {
		observability.Observe(name, time.Since(start).Seconds())
	}
}
