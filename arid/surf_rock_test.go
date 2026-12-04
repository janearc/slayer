package arid

import (
	"math"
	"strings"
	"testing"
)

// rocked is the surf sea, at time nought, seed 7, over a ground whose
// first sample is at the sea's middle, with rocks standing in it.
func rocked(t *testing.T, ground Ground, rocks ...Footing) (*Sea,
	Surfline) {
	t.Helper()
	open, err := NewSea(surfSea, 0, 7)
	if err != nil {
		t.Fatal(err)
	}
	shored, counted, err := open.Surf(surfSea, ground, 0, 0, 0, rocks...)
	if err != nil {
		t.Fatal(err)
	}
	return shored, counted
}

// square is a footing of 10 by 10 cells a metre on a side, all filled or
// all empty: a rock from 150 to 160 m east and south, or none.
func square(filled bool) Footing {
	solid := make([]bool, 100)
	for at := range solid {
		solid[at] = filled
	}
	return Footing{East: 150.5, South: 150.5, Step: 1, Across: 10,
		Down: 10, Solid: solid}
}

// deep is a ground 200 m under the sea, 320 m a side: open water with no
// shore.
func deep() Ground { return shaped(40, 40, 8, evenHeight(200)) }

// whiteAt is the share of white water at an east and a south.
func whiteAt(sea *Sea, east, south float64) float64 {
	return sea.surf.white(sea.coast.locate(east, south), east, south)
}

func TestARockStandingInTheSeaWearsACollar(t *testing.T) {
	sea, counted := rocked(t, deep(), square(true))
	if counted.Rocks != 1 || !strings.Contains(counted.String(), "1 rocks") {
		t.Fatalf("the line counts %d rocks: %s", counted.Rocks, counted)
	}
	// a metre off its east face, the collar is collarCover thinned by one
	// metre over the collar's width
	want := collarCover * math.Exp(-1/sea.surf.collar)
	if got := whiteAt(sea, 161, 155); math.Abs(got-want) > 1e-9 {
		t.Fatalf("a metre off the rock the sea is %g white, want %g", got,
			want)
	}
	shares := []float64{whiteAt(sea, 155, 161), whiteAt(sea, 155, 164),
		whiteAt(sea, 155, 168)}
	if !(shares[0] > shares[1] && shares[1] > shares[2] && shares[2] > 0) {
		t.Fatalf("1, 4 and 8 m south of the rock the sea is %v white",
			shares)
	}
	// deep water's own breaking is under a million millionth
	if far := whiteAt(sea, 155, 190); far > deepBreaking {
		t.Fatalf("30 m off the rock the sea is %g white", far)
	}
}

// deepBreaking is the most white water 200 m of water leaves the waves of
// the surf sea, which break there by a share too small to see: picked as a
// bound well over it.
const deepBreaking = 1e-12

func TestAFootingThatFillsNoCellLaysNoCollar(t *testing.T) {
	sea, _ := rocked(t, deep(), square(false))
	for _, east := range []float64{150, 155, 161} {
		if got := whiteAt(sea, east, 155); got > deepBreaking {
			t.Fatalf("an empty footing whitens %g of the sea at %g m east",
				got, east)
		}
	}
}

func TestTwoRocksCollarsLayOverEachOther(t *testing.T) {
	one, _ := rocked(t, deep(), square(true))
	two, _ := rocked(t, deep(), square(true), square(true))
	single := whiteAt(one, 161, 155)
	if got, want := whiteAt(two, 161, 155), 1-(1-single)*(1-single); math.Abs(
		got-want) > 1e-12 {
		t.Fatalf("two collars lay %g, want %g", got, want)
	}
}

func TestSurfRefusesAFootingItCannotRead(t *testing.T) {
	open, err := NewSea(surfSea, 0, 7)
	if err != nil {
		t.Fatal(err)
	}
	bad := map[string]func(*Footing){
		"no step":       func(footing *Footing) { footing.Step = 0 },
		"no place":      func(footing *Footing) { footing.East = math.NaN() },
		"no cells":      func(footing *Footing) { footing.Across = 0 },
		"too few cells": func(footing *Footing) { footing.Solid = nil },
		"too many cells": func(footing *Footing) {
			footing.Across, footing.Down = 1<<13, 1<<12
		},
	}
	for name, spoil := range bad {
		footing := square(true)
		spoil(&footing)
		if _, _, err := open.Surf(surfSea, deep(), 0, 0, 0,
			footing); err == nil {
			t.Errorf("accepted a footing with %s", name)
		}
	}
}
