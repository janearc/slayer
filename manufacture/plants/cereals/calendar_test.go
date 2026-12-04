package cereals_test

import (
	"testing"
	"time"

	"github.com/janearc/slayer/manufacture/plants/cereals"
)

// the days of the calendar tests
const (
	// firstDay and lastDay are the first and the last day of a year of
	// 365 days. Defined.
	firstDay = 1
	lastDay  = 365
	// leapDay's number is the first of March's. Defined.
	leapDay = 60
)

// Each stage is chosen by its date in the carried maize's calendar: the
// stubble through the winter to the day it is tilled, bare ground till
// the seedlings are up, then each stage from its day to the next's, and
// stubble again from the harvest.
func TestEachStageIsChosenByItsDate(t *testing.T) {
	profile := carried(t)
	for _, day := range []struct {
		month time.Month
		of    int
		want  string
	}{
		{time.January, 15, cereals.Stubble},
		{time.April, 19, cereals.Stubble},
		{time.April, 20, cereals.Bare},
		{time.May, 5, cereals.Bare},
		{time.May, 25, cereals.Seedling},
		{time.June, 25, cereals.KneeHigh},
		{time.July, 10, cereals.Green},
		{time.July, 30, cereals.Tasselled},
		{time.September, 23, cereals.Ripe},
		{time.October, 9, cereals.Ripe},
		{time.October, 10, cereals.Stubble},
		{time.December, 10, cereals.Stubble},
	} {
		if got := profile.On(day.month, day.of).Stage; got != day.want {
			t.Errorf("%s %d: %s, want %s", day.month, day.of, got, day.want)
		}
	}
}

// The shares climb through the year: the plant grows every day from the
// day it is up to the day it tassels, and its flowering and its drying
// climb through their own stages, each from nought toward one.
func TestGrowthClimbsThroughTheYear(t *testing.T) {
	profile := carried(t)
	start := time.Date(2026, time.May, 12, 0, 0, 0, 0, time.UTC)
	before := cereals.Growth{}
	for day := start; day.Month() < time.November; day = day.AddDate(0, 0,
		1) {
		growth := profile.On(day.Month(), day.Day())
		if growth.Stage == cereals.Stubble {
			break
		}
		if growth.Grown < before.Grown || growth.Flowered < before.Flowered ||
			growth.Ripened < before.Ripened || growth.Grown > 1 ||
			growth.Flowered > 1 || growth.Ripened >= 1 {
			t.Fatalf("%s: %+v after %+v", day.Format(time.DateOnly), growth,
				before)
		}
		before = growth
	}
	if before.Stage != cereals.Ripe || before.Ripened == 0 {
		t.Errorf("the last day before the harvest is %+v", before)
	}
}

// A day of the year counts from the first of January in a year of 365
// days, so the twenty-ninth of February is the first of March.
func TestDayOfYearCountsACommonYear(t *testing.T) {
	if first := cereals.DayOfYear(time.January, 1); first != firstDay {
		t.Errorf("the first of January is day %d", first)
	}
	if last := cereals.DayOfYear(time.December, 31); last != lastDay {
		t.Errorf("the last of December is day %d", last)
	}
	if leap := cereals.DayOfYear(time.February, 29); leap != leapDay {
		t.Errorf("the twenty-ninth of February is day %d", leap)
	}
}
