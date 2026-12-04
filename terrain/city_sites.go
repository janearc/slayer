package terrain

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strings"

	"github.com/janearc/slayer/maths/noise"
)

// CityPoint is an east/north point in a terrain window's metre coordinates.
type CityPoint struct {
	East  float64 `json:"east_m"`
	North float64 `json:"north_m"`
}

// CityAssignment reserves the exact site an author picked. Elevation, if
// given, is kept as written and is independent of the sampled ground.
type CityAssignment struct {
	Name string `json:"name"`
	CityPoint
	Elevation *float64 `json:"elevation_m,omitempty"`
}

// CityPreference rewards proximity to a class of features. The weight is
// the maximum reward, reached at the feature, and the reach is where the
// reward halves.
type CityPreference struct {
	Weight float64 `json:"weight"`
	Reach  float64 `json:"reach_m"`
}

// CitySearch configures deterministic placement for one supplied terrain.
// Requested is the number of generated sites, beyond the assignments.
type CitySearch struct {
	Seed           uint64           `json:"seed"`
	Requested      int              `json:"requested"`
	Candidates     int              `json:"candidates"`
	FootprintCells int              `json:"footprint_radius_cells"`
	SeaLevel       float64          `json:"sea_level_m"`
	Freeboard      float64          `json:"minimum_freeboard_m"`
	MaximumSlope   float64          `json:"maximum_slope"`
	Separation     float64          `json:"minimum_separation_m"`
	Shore          CityPreference   `json:"shore"`
	Freshwater     CityPreference   `json:"freshwater"`
	Trade          CityPreference   `json:"trade_access"`
	WaterPoints    []CityPoint      `json:"freshwater_points,omitempty"`
	AccessPoints   []CityPoint      `json:"trade_access_points,omitempty"`
	Assigned       []CityAssignment `json:"assigned,omitempty"`
}

// CityCandidate records a proposal's independent measurements and result.
// A missing distance means there was no corresponding feature in the data.
type CityCandidate struct {
	Draw int `json:"draw"`
	CityPoint
	Elevation     float64  `json:"elevation_m"`
	MinGround     *float64 `json:"lowest_footprint_m,omitempty"`
	MaxSlope      *float64 `json:"maximum_footprint_slope,omitempty"`
	ShoreDistance *float64 `json:"shore_distance_m,omitempty"`
	WaterDistance *float64 `json:"freshwater_distance_m,omitempty"`
	TradeDistance *float64 `json:"trade_access_distance_m,omitempty"`
	ShoreScore    float64  `json:"shore_score"`
	WaterScore    float64  `json:"freshwater_score"`
	TradeScore    float64  `json:"trade_access_score"`
	Score         float64  `json:"score"`
	ModelSeed     uint64   `json:"constructor_seed"`
	Rank          int      `json:"selection_rank,omitempty"`
	Status        string   `json:"status"`
	Reasons       []string `json:"reasons,omitempty"`
}

// CityAssignedSite retains the exact assignment, with sampled warnings.
type CityAssignedSite struct {
	CityAssignment
	Warnings []string `json:"warnings,omitempty"`
}

// CitySiteReport retains search settings and all labeled candidates, even
// when the terrain cannot fit the requested number.
type CitySiteReport struct {
	Version    int                `json:"version"`
	Settings   CitySearch         `json:"settings"`
	Assigned   []CityAssignedSite `json:"assigned"`
	Candidates []CityCandidate    `json:"candidates"`
	Selected   int                `json:"selected"`
}

// FindCitySites proposes discrete sites on a bounded terrain window.
// Assignments reserve space even if they have warnings. Coast proximity
// measures crossings of SeaLevel approximated on the sampled grid. Water
// and trade points are independently authored, not inferred from height.
func FindCitySites(window Window, request CitySearch) (CitySiteReport, error) {
	if err := checkCitySearch(window, request); err != nil {
		return CitySiteReport{}, err
	}
	report := CitySiteReport{
		Version: 1, Settings: request,
		Assigned:   make([]CityAssignedSite, 0, len(request.Assigned)),
		Candidates: make([]CityCandidate, 0, request.Candidates),
	}
	for index, assigned := range request.Assigned {
		warnings := assignedCityWarnings(window, request, index)
		report.Assigned = append(report.Assigned, CityAssignedSite{assigned, warnings})
	}
	shore := window.cityShore(request.SeaLevel)
	stream := rand.New(rand.NewPCG(request.Seed, noise.Mix(request.Seed)))
	order := make([]int, 0, request.Candidates)
	for draw, cell := range stream.Perm(len(window.heights))[:request.Candidates] {
		column, row := cell%window.across, cell/window.across
		site := proposeCity(window, request, shore, draw, column, row)
		report.Candidates = append(report.Candidates, site)
		if len(site.Reasons) == 0 {
			order = append(order, draw)
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		return report.Candidates[order[i]].Score > report.Candidates[order[j]].Score
	})
	report.selectCities(order)
	return report, nil
}

// checkCitySearch checks the raster window, candidate budget and requested site settings.
func checkCitySearch(window Window, request CitySearch) error {
	const maxCells, maxCandidates, maxSites = 16384, 4096, 128
	const maxCoordinate = 1e13
	if window.across < 2 || window.down < 2 || window.across > maxCells || window.down > maxCells ||
		!validCityNumber(window.step, 1e-6, maxCoordinate) ||
		len(window.heights) > maxCells || len(window.heights) != window.across*window.down {
		return fmt.Errorf("city sites require a metre window with 2 to %d samples", maxCells)
	}
	for _, corner := range []CityPoint{window.cityPoint(0, 0), window.cityPoint(window.across-1, window.down-1)} {
		if !cityPointOK(corner) {
			return fmt.Errorf("city window coordinates exceed the supported finite range")
		}
	}
	if !cityAxisRepresentable(window.west, window.step, window.across) ||
		!cityAxisRepresentable(window.north, -window.step, window.down) {
		return fmt.Errorf("city window sample spacing is not representable in its metre coordinates")
	}
	for _, ground := range window.heights {
		if !validCityNumber(ground, -maxCoordinate, maxCoordinate) {
			return fmt.Errorf("city window contains an invalid height")
		}
	}
	if request.Requested < 0 || request.Requested > maxSites || request.Candidates < request.Requested ||
		request.Candidates < 1 || request.Candidates > min(maxCandidates, len(window.heights)) {
		return fmt.Errorf("city sites need up to %d requested cities and 1 to %d candidates within the window", maxSites, min(maxCandidates, len(window.heights)))
	}
	if request.FootprintCells < 1 || request.FootprintCells > 8 ||
		!validCityNumber(request.SeaLevel, -maxCoordinate, maxCoordinate) ||
		!validCityNumber(request.Freeboard, 0, maxCoordinate) ||
		!validCityNumber(request.MaximumSlope, 0, 1000) ||
		!validCityNumber(request.Separation, 0, maxCoordinate) {
		return fmt.Errorf("city sites require a footprint radius of 1 to 8 cells and finite land, slope and spacing constraints")
	}
	for _, pref := range []CityPreference{request.Shore, request.Freshwater, request.Trade} {
		if !validCityNumber(pref.Weight, 0, 1e6) || !validCityNumber(pref.Reach, 0, maxCoordinate) ||
			(pref.Weight > 0 && pref.Reach == 0) {
			return fmt.Errorf("city site preferences require finite nonnegative weights and positive reach when enabled")
		}
	}
	for _, features := range [][]CityPoint{request.WaterPoints, request.AccessPoints} {
		if len(features) > maxSites {
			return fmt.Errorf("city sites support up to %d points per feature class", maxSites)
		}
		for _, point := range features {
			if !cityPointOK(point) {
				return fmt.Errorf("city features require bounded finite coordinates")
			}
		}
	}
	if len(request.Assigned) > maxSites {
		return fmt.Errorf("city sites support up to %d assignments", maxSites)
	}
	names := map[string]bool{}
	for _, site := range request.Assigned {
		if strings.TrimSpace(site.Name) == "" || names[site.Name] || !cityPointOK(site.CityPoint) ||
			(site.Elevation != nil && !validCityNumber(*site.Elevation, -maxCoordinate, maxCoordinate)) {
			return fmt.Errorf("city assignment %q requires a unique name and bounded finite coordinates", site.Name)
		}
		names[site.Name] = true
	}
	return nil
}

// Refuse rounded grids before their nominally different cells become
// indistinguishable or their reported coordinates contradict their spacing.
func cityAxisRepresentable(origin, step float64, count int) bool {
	const relativeTolerance = 1e-6
	before := origin
	for index := 1; index < count; index++ {
		next := origin + float64(index)*step
		if math.Abs((next-before)-step) > math.Abs(step)*relativeTolerance {
			return false
		}
		before = next
	}
	return true
}

// validCityNumber requires a value inside the closed range, excluding NaN.
func validCityNumber(value, low, high float64) bool {
	return value >= low && value <= high
}

// cityPointOK bounds both coordinates of an authored city point.
func cityPointOK(point CityPoint) bool {
	const limit = 1e13
	return validCityNumber(point.East, -limit, limit) && validCityNumber(point.North, -limit, limit)
}

// cityPoint converts a raster cell index to east and north coordinates.
func (window Window) cityPoint(column, row int) CityPoint {
	return CityPoint{window.west + window.step*float64(column), window.north - window.step*float64(row)}
}

// assignedCityWarnings reports suitability issues around an already assigned city position.
func assignedCityWarnings(window Window, request CitySearch, index int) []string {
	site := request.Assigned[index]
	x := (site.East - window.west) / window.step
	y := (window.north - site.North) / window.step
	var warnings []string
	if x < 0 || y < 0 || x > float64(window.across-1) || y > float64(window.down-1) {
		warnings = append(warnings, "outside_window")
	} else {
		_, _, warnings = cityFootprint(window, request, int(math.Round(x)), int(math.Round(y)))
	}
	for other, assigned := range request.Assigned {
		if other != index && tooClose(site.CityPoint, assigned.CityPoint, request.Separation) {
			return append(warnings, "near_assignment")
		}
	}
	return warnings
}

// proposeCity scores one candidate from its footprint and preferred nearby features.
func proposeCity(window Window, request CitySearch, shore []CityPoint, draw, column, row int) CityCandidate {
	point := window.cityPoint(column, row)
	low, slope, reasons := cityFootprint(window, request, column, row)
	site := CityCandidate{
		Draw: draw, CityPoint: point, Elevation: window.At(column, row),
		MinGround: low, MaxSlope: slope, Status: "eligible", Reasons: reasons,
		ModelSeed: 1 + noise.Mix(request.Seed^uint64(row*window.across+column))%((1<<31)-1),
	}
	site.ShoreDistance, site.ShoreScore = cityReward(point, shore, request.Shore)
	site.WaterDistance, site.WaterScore = cityReward(point, request.WaterPoints, request.Freshwater)
	site.TradeDistance, site.TradeScore = cityReward(point, request.AccessPoints, request.Trade)
	site.Score = site.ShoreScore + site.WaterScore + site.TradeScore
	if len(site.Reasons) != 0 {
		site.Status = "rejected"
	}
	return site
}

// cityFootprint measures the lowest elevation and steepest grade over a candidate’s footprint.
func cityFootprint(window Window, request CitySearch, column, row int) (low, steep *float64, reasons []string) {
	radius := request.FootprintCells
	west, east := column-radius, column+radius
	north, south := row-radius, row+radius
	if west < 0 || north < 0 || east >= window.across || south >= window.down {
		return nil, nil, []string{"footprint_outside_window"}
	}
	lowest, slope := window.At(west, north), 0.0
	for y := north; y <= south; y++ {
		for x := west; x <= east; x++ {
			height := window.At(x, y)
			lowest = min(lowest, height)
			if x < east && y < south {
				right, below, corner := window.At(x+1, y), window.At(x, y+1), window.At(x+1, y+1)
				eastRise := max(math.Abs(right-height), math.Abs(corner-below))
				southRise := max(math.Abs(below-height), math.Abs(corner-right))
				// The largest pairing conservatively bounds the planar
				// gradient of either triangulation of this cell.
				slope = max(slope, math.Hypot(eastRise, southRise)/window.step)
			}
		}
	}
	if lowest <= request.SeaLevel+request.Freeboard {
		reasons = append(reasons, "wet_footprint")
	}
	if slope > request.MaximumSlope {
		reasons = append(reasons, "steep_footprint")
	}
	return &lowest, &slope, reasons
}

// cityShore finds grid points next to the configured waterline.
func (window Window) cityShore(level float64) []CityPoint {
	var shore []CityPoint
	for row := range window.down {
		for column := range window.across {
			height := window.At(column, row)
			from := window.cityPoint(column, row)
			for _, next := range [2][2]int{{column + 1, row}, {column, row + 1}} {
				if next[0] >= window.across || next[1] >= window.down {
					continue
				}
				other := window.At(next[0], next[1])
				if (height <= level) != (other <= level) {
					share := (level - height) / (other - height)
					to := window.cityPoint(next[0], next[1])
					shore = append(shore, CityPoint{
						from.East + share*(to.East-from.East),
						from.North + share*(to.North-from.North),
					})
				}
			}
		}
	}
	return shore
}

// cityReward scores proximity to the nearest preferred feature.
func cityReward(point CityPoint, features []CityPoint, preference CityPreference) (*float64, float64) {
	if len(features) == 0 {
		return nil, 0
	}
	best := math.Inf(1)
	for _, feature := range features {
		east, north := feature.East-point.East, feature.North-point.North
		best = min(best, east*east+north*north)
	}
	distance := math.Sqrt(best)
	if preference.Weight == 0 {
		return &distance, 0
	}
	return &distance, preference.Weight / (1 + distance/preference.Reach)
}

// tooClose checks coincident points and the minimum spacing between sites.
func tooClose(a, b CityPoint, separation float64) bool {
	distance := math.Hypot(a.East-b.East, a.North-b.North)
	return distance == 0 || distance < separation
}

// selectCities chooses ranked candidates until the requested count or usable candidates run out.
func (report *CitySiteReport) selectCities(order []int) {
	selected := make([]CityPoint, 0, report.Settings.Requested)
	for _, index := range order {
		site := &report.Candidates[index]
		for _, fixed := range report.Settings.Assigned {
			if tooClose(site.CityPoint, fixed.CityPoint, report.Settings.Separation) {
				site.Reasons = append(site.Reasons, "near_assignment")
				break
			}
		}
		for _, found := range selected {
			if tooClose(site.CityPoint, found, report.Settings.Separation) {
				site.Reasons = append(site.Reasons, "near_selected")
				break
			}
		}
		switch {
		case len(site.Reasons) != 0:
			site.Status = "rejected"
		case len(selected) < report.Settings.Requested:
			selected = append(selected, site.CityPoint)
			site.Status, site.Rank = "selected", len(selected)
		}
	}
	report.Selected = len(selected)
}
