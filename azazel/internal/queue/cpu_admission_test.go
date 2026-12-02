package queue

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/janearc/slayer/azazel/internal/budget"
	"go.uber.org/mock/gomock"
)

// The mock is the actual host/GPU observation boundary; no GPU work is
// started and each case controls one condition of extra CPU admission.
func TestExtraCPURendersFollowHostAndGPUObservations(t *testing.T) {
	for _, tc := range []struct {
		name      string
		load      float64
		loadKnown bool
		gpu       int
		gpuKnown  bool
		want      bool
	}{
		{"room", 7, true, 30, true, true},
		{"load high", 14, true, 30, true, false},
		{"gpu busy", 7, true, 70, true, false},
		{"load unknown", 0, false, 30, true, false},
		{"gpu unknown", 7, true, 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, r := fixture(t)
			r.Lane = "render"
			for _, key := range []string{"one", "two", "three"} {
				r.Key = key
				if _, err := s.Submit(t.Context(), r); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.Tune(t.Context(), Tuning{CPUJobs: 4}); err != nil {
				t.Fatal(err)
			}
			source := NewMockCapacitySystem(gomock.NewController(t))
			source.EXPECT().Host(gomock.Any(), s.root).Return(budget.HostObservation{
				Ready: true, Pressure: "normal", Load: tc.load, LoadKnown: tc.loadKnown,
			}, nil)
			source.EXPECT().GPU().Return(tc.gpu, tc.gpuKnown)
			sample, err := readCapacity(t.Context(), s.root, source)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			for i := 0; i < 2; i++ {
				if _, err := s.claimAvailable(t.Context(), fmt.Sprintf("worker-%d", i), sample, now); err != nil {
					t.Fatal(err)
				}
			}
			_, err = s.claimAvailable(t.Context(), "third", sample, now.Add(11*time.Second))
			if tc.want && err != nil {
				t.Fatal(err)
			}
			if !tc.want && !errors.Is(err, ErrActive) {
				t.Fatalf("got %v", err)
			}
		})
	}
}
