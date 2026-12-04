// This file is the surf at a face of the shore. A cliff meets the waves
// with its face and not with a beach: they surge against it and fall back
// rather than break across a surf zone, and the white water is a narrow
// line along the waterline that thins seaward. A bed laid before a cliff,
// where the ground's model holds none, is a stand-in, and the waves are
// not broken across it as they are across a beach.

package arid

import (
	"container/heap"
	"math"
)

// around are the steps, in columns and rows, from a sample to the eight
// round it.
var around = [...][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1},
	{1, -1}, {-1, 1}}

// faces works out, for every sample, how much its nearest shore is a face
// (faced) and how far that shore's waterline is (fromShore). Each sample
// of the waterline takes its shore's slope (shoreSlope) and from it its
// share as a face (faceShare); the samples round it take the share of the
// waterline sample nearest them (spread).
func (waves *surf) faces(given arrival) {
	shore := waves.shore
	waves.faced = make([]float64, len(shore.height))
	waves.fromShore = make([]float64, len(shore.height))
	waves.counted.Collar = waves.collar
	reach := math.Max(given.length, shore.step)
	var front shoreQueue
	for at := range shore.height {
		if !shore.waterline(at) {
			continue
		}
		share := faceShare(shore.shoreSlope(at, reach), given.significant,
			given.length)
		waves.faced[at] = share
		if share > faceCounted {
			waves.counted.Faces++
		}
		front = append(front, reached{at: at, from: at})
	}
	heap.Init(&front)
	waves.spread(&front)
}

// spread settles the samples nearest first, out from the waterline. A
// sample of water the open sea reaches takes the face share of the
// waterline sample it was reached from, and its distance from it, and
// passes them on to the samples round it. Land beside the water is
// settled at no distance and passes nothing on, so a share does not cross
// land to other water.
func (waves *surf) spread(front *shoreQueue) {
	shore := waves.shore
	settled := make([]bool, len(shore.height))
	for front.Len() > 0 {
		next, _ := heap.Pop(front).(reached)
		if settled[next.at] {
			continue
		}
		settled[next.at] = true
		waves.faced[next.at] = waves.faced[next.from]
		if shore.height[next.at] >= 0 {
			continue
		}
		waves.fromShore[next.at] = next.distance
		for _, beside := range shore.round(next.at) {
			if !settled[beside] && !shore.cut[beside] {
				heap.Push(front, reached{at: beside, from: next.from,
					distance: shore.apart(beside, next.from)})
			}
		}
	}
}

// round is the samples round one, on the grid.
func (shore *coast) round(at int) []int {
	column, row := at%shore.across, at/shore.across
	found := make([]int, 0, len(around))
	for _, step := range around {
		next, down := column+step[0], row+step[1]
		if next >= 0 && down >= 0 && next < shore.across && down < shore.down {
			found = append(found, down*shore.across+next)
		}
	}
	return found
}

// apart is how far two samples are from each other, in metres.
func (shore *coast) apart(one, other int) float64 {
	columns := float64(one%shore.across - other%shore.across)
	rows := float64(one/shore.across - other/shore.across)
	return math.Hypot(columns, rows) * shore.step
}

// shoreSlope is how steeply the land rises from a sample of the
// waterline: the highest ground within reach metres of it, over reach.
// reach is the deep-water length of the peak wave: the face a wave meets
// is taken as the ground within one of its own lengths of the waterline,
// as the surf similarity number weighs a slope against that length.
// Picked: a beach with a cliff behind it reads as part face.
func (shore *coast) shoreSlope(at int, reach float64) float64 {
	span := int(math.Ceil(reach / shore.step))
	column, row := at%shore.across, at/shore.across
	var highest float64
	for down := max(row-span, 0); down <= min(row+span, shore.down-1); down++ {
		for across := max(column-span, 0); across <= min(column+span,
			shore.across-1); across++ {
			away := math.Hypot(float64(across-column), float64(down-row))
			if away*shore.step <= reach {
				highest = math.Max(highest,
					shore.height[down*shore.across+across])
			}
		}
	}
	return highest / reach
}

// faceShare is how much a shore of a slope, rise over run, meets waves of
// a significant height and a deep-water length as a face and not as a
// beach, from none to all: none where Battjes's surf similarity number
// calls the breaker spilling, all where it calls it surging, and between
// by the number's logarithm, so a plunging shore is part of each.
func faceShare(slope, height, length float64) float64 {
	similar := slope / math.Sqrt(height/length)
	share := math.Log(similar/spillingBelow) /
		math.Log(surgingAbove/spillingBelow)
	return math.Min(math.Max(share, 0), 1)
}

// white is the share of the sea at a spot that is white water. On a beach
// it is the share of the waves breaking (shoal); at a face it is the
// collar of the face's waterline (collarAt); between, the two by the
// face's share. Either is held to collarCover, so where every wave breaks
// the white water is still broken by the crests and is not a sheet. A
// rock's collar (rocky) is laid over that as a cover of its own.
func (waves *surf) white(place spot, east, south float64) float64 {
	shore := waves.shore
	faced := shore.blend(place, waves.faced)
	breaking := math.Min(shore.blend(place, waves.breaking), collarCover)
	broken := (1-faced)*breaking +
		faced*waves.collarAt(shore.blend(place, waves.fromShore))
	return 1 - (1-broken)*(1-waves.rocky(east, south))
}

// collarAt is the white water at a distance, in metres, from the
// waterline of a face or a rock: collarCover there, thinning to one over
// e over each collar width seaward.
func (waves *surf) collarAt(distance float64) float64 {
	return collarCover * math.Exp(-distance/waves.collar)
}

// reached is a sample reached from a sample of the waterline, so many
// metres from it.
type reached struct {
	at, from int
	distance float64
}

// shoreQueue is the samples reached and not yet settled, nearest their
// waterline first, kept as container/heap keeps a heap.
type shoreQueue []reached

// Len is how many samples wait.
func (front shoreQueue) Len() int { return len(front) }

// Less is whether one sample is nearer its waterline than another.
func (front shoreQueue) Less(one, other int) bool {
	return front[one].distance < front[other].distance
}

// Swap trades two samples' places.
func (front shoreQueue) Swap(one, other int) {
	front[one], front[other] = front[other], front[one]
}

// Push adds a sample at the end, for heap.Push.
func (front *shoreQueue) Push(item any) {
	sample, _ := item.(reached)
	*front = append(*front, sample)
}

// Pop takes the last sample off, for heap.Pop.
func (front *shoreQueue) Pop() any {
	old := *front
	last := old[len(old)-1]
	*front = old[:len(old)-1]
	return last
}
