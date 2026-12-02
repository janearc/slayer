package terrain

import (
	"reflect"
	"slices"
	"testing"
)

func TestFindCitySitesRetainsAssignmentsAndReportsRejectedCandidates(t *testing.T) {
	window, err := BuildWindow(-300, 300, 7, 7, 100, func(column, row int) (float64, error) {
		switch {
		case column == 0:
			return -2, nil
		case column == 6:
			return 250, nil
		default:
			return 25, nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	elevation := 58.25
	assignment := CityAssignment{Name: "author-town", CityPoint: CityPoint{0.25, -0.5}, Elevation: &elevation}
	request := CitySearch{Seed: 41, Requested: 2, Candidates: 49, FootprintCells: 1,
		Freeboard: 3, MaximumSlope: 0.2, Separation: 140,
		Shore: CityPreference{Weight: 3, Reach: 150}, Freshwater: CityPreference{Weight: 2, Reach: 100},
		WaterPoints: []CityPoint{{-100, -180}}, Assigned: []CityAssignment{assignment}}
	first, err := FindCitySites(window, request)
	if err != nil {
		t.Fatal(err)
	}
	second, err := FindCitySites(window, request)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatalf("same seed or inputs changed the choice: %v", err)
	}
	if first.Selected != 2 || len(first.Candidates) != 49 || len(first.Assigned) != 1 ||
		!reflect.DeepEqual(first.Assigned[0].CityAssignment, assignment) {
		t.Fatalf("selected=%d candidates=%d assignments=%+v", first.Selected, len(first.Candidates), first.Assigned)
	}
	var rejected []string
	var winner CityCandidate
	for _, candidate := range first.Candidates {
		rejected = append(rejected, candidate.Reasons...)
		if candidate.Rank == 1 {
			winner = candidate
		}
		if candidate.Status == "selected" && tooClose(candidate.CityPoint, assignment.CityPoint, request.Separation) {
			t.Fatalf("new proposal invaded the authored reservation: %+v", candidate)
		}
	}
	for _, expected := range []string{"footprint_outside_window", "wet_footprint", "steep_footprint", "near_assignment", "near_selected"} {
		if !slices.Contains(rejected, expected) {
			t.Fatalf("no %q among %v", expected, rejected)
		}
	}
	if winner.Rank == 0 || winner.ShoreDistance == nil || winner.WaterDistance == nil ||
		winner.TradeDistance != nil || winner.Score != winner.ShoreScore+winner.WaterScore {
		t.Fatalf("missing or invented score component: %+v", winner)
	}
}

func TestFindCitySitesKeepsARejectedAssignmentAndPartialSearch(t *testing.T) {
	window, err := BuildWindow(0, 0, 3, 3, 100, func(int, int) (float64, error) { return -5, nil })
	if err != nil {
		t.Fatal(err)
	}
	report, err := FindCitySites(window, CitySearch{Requested: 1, Candidates: 9, FootprintCells: 1,
		Assigned: []CityAssignment{{Name: "author keep", CityPoint: CityPoint{100.5, -101.25}}}})
	if err != nil || report.Selected != 0 || len(report.Assigned) != 1 ||
		!slices.Contains(report.Assigned[0].Warnings, "wet_footprint") ||
		report.Assigned[0].East != 100.5 || report.Assigned[0].North != -101.25 {
		t.Fatalf("partial=%+v err=%v", report, err)
	}
}

func TestFindCitySitesRejectsDiagonalSlopeAndRoundedGrid(t *testing.T) {
	diagonal, err := BuildWindow(0, 0, 3, 3, 100, func(x, y int) (float64, error) {
		return 100 + 19*float64(x+y), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	request := CitySearch{Requested: 1, Candidates: 9, FootprintCells: 1, MaximumSlope: 0.2}
	report, err := FindCitySites(diagonal, request)
	if err != nil || report.Selected != 0 {
		t.Fatalf("accepted the diagonal slope: %+v %v", report, err)
	}
	for _, site := range report.Candidates {
		if site.East == 100 && site.North == -100 &&
			(site.MaxSlope == nil || *site.MaxSlope <= 0.2 || !slices.Contains(site.Reasons, "steep_footprint")) {
			t.Fatalf("diagonal site slope: %+v", site)
		}
	}
	rounded, err := BuildWindow(1e13, 1e13, 3, 3, 1e-6, func(int, int) (float64, error) { return 20, nil })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FindCitySites(rounded, request); err == nil {
		t.Fatal("accepted coordinates too coarse to distinguish adjacent cells")
	}
}
