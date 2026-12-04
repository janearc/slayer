package terrace

import (
	"math"
	"slices"
)

// Water is led down a flight as the andenes of the Andes carry it: along
// each tread in a channel at the foot of the wall over it, falling gently
// along the contour; at the tread's downstream end across the tread to the
// wall below, out through a spout in it and down into the next channel.

// Each channel runs back the way the one over it came, so the water
// zigzags from the head to the outfall. Over the top channel the water
// comes across the tread above from the way toward the head; off the
// lowest it is led toward the outfall until it leaves the tread.

// samplesPerWidth is how many places a channel's way is read at for each
// width of the channel along it, to cut it where it leaves its tread.
// Picked: a quarter of its width, finer than its lining.
const samplesPerWidth = 4

// Water is how a flight carries water down it, in the map's metres.
type Water struct {
	// Head is where the water comes to the flight, [x, z]: the top channel
	// begins at its end nearest it. Outfall is where the water goes, [x,
	// z]: the lowest channel's water is led toward it off the lowest tread.
	Head, Outfall [2]float64
	// Width is a channel's width between its linings, Depth how far its
	// bed lies under the tread where it begins, and Flow how deep the
	// water runs in it, metres.
	Width, Depth, Flow float64
	// Fall is how far a channel's bed falls along it, rise over run.
	Fall float64
	// Spout is how far a spout reaches past the face of the wall it runs
	// through, metres.
	Spout float64
}

// Run is the water's way across one tread.
type Run struct {
	// Tread is the tread it runs on.
	Tread int
	// Line is its middle, each corner [x, z]: from where the water comes
	// onto the tread, along the channel, across the tread to the wall
	// below and out to the spout's lip; or, on the lowest tread, off the
	// tread toward the outfall.
	Line [][2]float64
	// Beds is the height of its bed at each corner of its line, metres:
	// the water's depth under the tread's level at the first, falling by
	// the water's fall along the line.
	Beds []float64
	// Channel is how many of its line's corners, from the first, are its
	// channel along the tread: none for the run over the top channel.
	Channel int
	// Spouted is whether it ends in a spout through the wall below it,
	// whose lip is its line's last corner, falling into the next run.
	Spouted bool
}

// sayable is whether water can run: a channel of some width, water in it
// under its depth, a fall, and a spout of nought or more.
func (water Water) sayable() bool {
	return water.Width > 0 && water.Flow > 0 && water.Depth > water.Flow &&
		water.Fall > 0 && water.Spout >= 0
}

// watered is the water's runs down the flight, from the head to the
// outfall: none where the flight carries no water.
func (laid Laid) watered() ([]Run, error) {
	water := laid.flight.Water
	if water == nil {
		return nil, nil
	}
	channels, low := laid.channels()
	if len(channels) == 0 {
		return nil, ErrDry
	}
	top := len(channels) - 1
	channels[top] = fromNearest(channels[top], water.Head)
	for at := top; at > 0; at-- {
		above := channels[at]
		end := above[len(above)-1]
		through := nearestOn(laid.Risers[low+at-1].Lines, end)
		below := [][][2]float64{channels[at-1]}
		channels[at-1] = thinned(backFrom(channels[at-1],
			nearestOn(below, through), wayOf(above), water.Width),
			water.Width)
	}
	runs := []Run{laid.headRun(low+top+1, channels[top][0])}
	for at := top; at >= 0; at-- {
		var next [][2]float64
		if at > 0 {
			next = channels[at-1]
		}
		runs = append(runs, laid.channelRun(low+at, channels[at], next))
	}
	return runs, nil
}

// channels is the flight's stair of channels, each at the foot of the
// wall over its tread, its middle from end to end: from the lowest tread
// one fits on, up each tread until one does not fit; and the tread the
// first is on. The lowest and highest treads may lie in the margin.
func (laid Laid) channels() ([][][2]float64, int) {
	var channels [][][2]float64
	low := 0
	for tread := range laid.Risers {
		channel := laid.channelOn(tread)
		switch {
		case len(channel) >= leastRun:
			channels = append(channels, channel)
		case len(channels) == 0:
			low = tread + 1
		default:
			return channels, low
		}
	}
	return channels, low
}

// channelOn is the channel on a tread: along the riser over it, as far
// from the riser as its wall stands out and half the channel's width, the
// longest run of that line that keeps to the tread.
func (laid Laid) channelOn(tread int) [][2]float64 {
	riser := laid.Risers[tread]
	water := laid.flight.Water
	out := laid.Footprint(riser) + half*water.Width
	var longest [][2]float64
	for _, line := range riser.Lines {
		run := laid.keptOn(offset(line, -out), tread)
		if lengthOf(run) > lengthOf(longest) {
			longest = run
		}
	}
	return thinned(longest, water.Width)
}

// keptOn is the longest run of places along a line that a channel on a
// tread may run through.
func (laid Laid) keptOn(line [][2]float64, tread int) [][2]float64 {
	var longest, run [][2]float64
	step := laid.flight.Water.Width / samplesPerWidth
	for _, point := range samplesOf(line, step) {
		if !laid.channelled(point, tread) {
			run = nil
			continue
		}
		run = append(run, point)
		if len(run) > len(longest) {
			longest = run
		}
	}
	return longest
}

// channelled is whether a channel on a tread may run through a place: on
// the tread, its sides clear of the margin and of the cope of the wall
// under the tread.
func (laid Laid) channelled(point [2]float64, tread int) bool {
	clear := half * laid.flight.Water.Width
	if !laid.leadable(point, tread, clear) {
		return false
	}
	return tread == 0 || distanceTo(point,
		laid.Risers[tread-1].Lines) >= laid.overhang()+clear
}

// leadable is whether water may be led through a place on a tread: on the
// tread, and past its margin by a distance.
func (laid Laid) leadable(point [2]float64, tread int, clear float64) bool {
	on, inside := laid.TreadUnder(point[0], point[1])
	return inside && on == tread &&
		laid.depth(point[0], point[1]) >= laid.flight.Margin+clear
}

// headRun is the water's run on the tread over the top channel: from
// where the way toward the head leaves the tread, to the wall under it and
// out through its spout over the top channel's first end.
func (laid Laid) headRun(tread int, first [2]float64) Run {
	line := laid.spout(tread-1, first)
	on := laid.reached(line[0], laid.flight.Water.Head, tread)
	if between(on, line[0]) >= laid.flight.Water.Width {
		line = append([][2]float64{on}, line...)
	}
	return laid.runOf(tread, line, 0, true)
}

// channelRun is the water's run on a tread with a channel: along it, and
// across the tread to the wall below and out through its spout over the
// next channel's first end; or where there is no next, off the tread
// toward the outfall.
func (laid Laid) channelRun(tread int, channel, next [][2]float64) Run {
	line := slices.Clone(channel)
	end := channel[len(channel)-1]
	if next != nil {
		line = append(line, laid.spout(tread-1, end)...)
		return laid.runOf(tread, line, len(channel), true)
	}
	off := laid.reached(end, laid.offToward(tread, channel), tread)
	if between(off, end) >= laid.flight.Water.Width {
		line = append(line, off)
	}
	return laid.runOf(tread, line, len(channel), false)
}

// offToward is the place the lowest channel's water is led toward off its
// tread: the outfall, or where the way to it turns back on the channel by
// more than a right angle, as far straight down the tread from its end.
func (laid Laid) offToward(tread int, channel [][2]float64) [2]float64 {
	end := channel[len(channel)-1]
	outfall := laid.flight.Water.Outfall
	last := [][2]float64{channel[len(channel)-2], end}
	if dotOf(wayOf(last), wayOf([][2]float64{end, outfall})) >= 0 {
		return outfall
	}
	down := downhillAt(laid.Risers[tread].Lines, end)
	far := between(end, outfall)
	return [2]float64{end[0] + down[0]*far, end[1] + down[1]*far}
}

// spout is where water leaves a tread from a place on it through the wall
// of the riser under it: the place on the riser nearest it, and the
// spout's lip, square out from the riser down the hill, past the face of
// the wall's top by the spout's reach.
func (laid Laid) spout(riser int, from [2]float64) [][2]float64 {
	lines := laid.Risers[riser].Lines
	through := nearestOn(lines, from)
	away := downhillAt(lines, through)
	reach := laid.face() + laid.flight.Water.Spout
	return [][2]float64{through,
		{through[0] + away[0]*reach, through[1] + away[1]*reach}}
}

// downhillAt is the level way square to some lines down the hill, to their
// left, at the part of them nearest a place: a riser's lines have the
// higher tread on their right.
func downhillAt(lines [][][2]float64, point [2]float64) [2]float64 {
	way, best := [2]float64{}, math.Inf(1)
	for _, line := range lines {
		for at := 1; at < len(line); at++ {
			if far := fromRun(point, line[at-1], line[at]); far < best {
				right := rightOf(line[at-1], line[at])
				way, best = [2]float64{-right[0], -right[1]}, far
			}
		}
	}
	return way
}

// reached is how far water may be led on a tread from a place straight
// toward another: the last place on the way before it leaves the tread or
// comes within half a channel of the margin, or the place it began.
func (laid Laid) reached(from, toward [2]float64, tread int) [2]float64 {
	clear := half * laid.flight.Water.Width
	way := samplesOf([][2]float64{from, toward},
		laid.flight.Water.Width/samplesPerWidth)
	last := from
	for _, point := range way[1:] {
		if !laid.leadable(point, tread, clear) {
			return last
		}
		last = point
	}
	return last
}

// runOf is a run along a line on a tread: its bed under the tread's level
// by the water's depth at its first corner, falling by the water's fall
// along the line.
func (laid Laid) runOf(tread int, line [][2]float64, channel int,
	spouted bool) Run {
	water := laid.flight.Water
	beds := make([]float64, len(line))
	beds[0] = laid.Treads[tread].Level - water.Depth
	for at := 1; at < len(line); at++ {
		beds[at] = beds[at-1] - water.Fall*between(line[at-1], line[at])
	}
	return Run{Tread: tread, Line: line, Beds: beds, Channel: channel,
		Spouted: spouted}
}

// dry is whether a crop may stand at a place clear of the water: half a
// row past the side of every run.
func (laid Laid) dry(point [2]float64, rows float64) bool {
	if len(laid.Runs) == 0 {
		return true
	}
	clear := half * (laid.flight.Water.Width + rows)
	for _, run := range laid.Runs {
		if distanceTo(point, [][][2]float64{run.Line}) < clear {
			return false
		}
	}
	return true
}

// fromNearest is a line run from whichever of its ends is nearer a place.
func fromNearest(line [][2]float64, place [2]float64) [][2]float64 {
	if between(line[len(line)-1], place) >= between(line[0], place) {
		return line
	}
	turned := slices.Clone(line)
	slices.Reverse(turned)
	return turned
}

// backFrom is a line begun at a place on it and run to the end that lies
// back against a way, however long that is; or to the other end where the
// part back against the way is shorter than a least length, too short to
// be a channel at all.
func backFrom(line [][2]float64, place, way [2]float64,
	least float64) [][2]float64 {
	part, best := 1, math.Inf(1)
	for at := 1; at < len(line); at++ {
		if far := fromRun(place, line[at-1], line[at]); far < best {
			part, best = at, far
		}
	}
	after := append([][2]float64{place}, line[part:]...)
	before := append([][2]float64{place}, line[:part]...)
	slices.Reverse(before[1:])
	back, on := before, after
	if dotOf(wayOf(after), way) < 0 {
		back, on = after, before
	}
	if lengthOf(back) < least {
		return on
	}
	return back
}

// wayOf is the way a line runs, from its first corner to its last.
func wayOf(line [][2]float64) [2]float64 {
	first, last := line[0], line[len(line)-1]
	return [2]float64{last[0] - first[0], last[1] - first[1]}
}

// dotOf is two ways multiplied along each other.
func dotOf(one, other [2]float64) float64 {
	return one[0]*other[0] + one[1]*other[1]
}

// thinned is a line with the corners dropped that lie on the straight
// from the last kept to the next, or nearer the last kept than a distance:
// its ends are kept, so no part of it is shorter than the distance but
// one.
func thinned(line [][2]float64, apart float64) [][2]float64 {
	if len(line) < leastRun {
		return line
	}
	kept := [][2]float64{line[0]}
	for at := 1; at+1 < len(line); at++ {
		last := kept[len(kept)-1]
		if between(line[at], last) >= apart &&
			fromRun(line[at], last, line[at+1]) > joined {
			kept = append(kept, line[at])
		}
	}
	end := line[len(line)-1]
	if len(kept) > 1 && between(kept[len(kept)-1], end) < apart {
		kept = kept[:len(kept)-1]
	}
	return append(kept, end)
}

// nearestOn is the place on some lines nearest a place.
func nearestOn(lines [][][2]float64, point [2]float64) [2]float64 {
	nearest, best := point, math.Inf(1)
	for _, line := range lines {
		for at := 1; at < len(line); at++ {
			on := closestOn(point, line[at-1], line[at])
			if far := between(point, on); far < best {
				nearest, best = on, far
			}
		}
	}
	return nearest
}

// lengthOf is how long a line is, metres.
func lengthOf(line [][2]float64) float64 {
	total := 0.0
	for at := 1; at < len(line); at++ {
		total += between(line[at-1], line[at])
	}
	return total
}

// between is how far apart two places are, metres.
func between(one, other [2]float64) float64 {
	return math.Hypot(other[0]-one[0], other[1]-one[1])
}

// unitToward is the unit way from one place to another.
func unitToward(from, to [2]float64) [2]float64 {
	length := between(from, to)
	return [2]float64{(to[0] - from[0]) / length, (to[1] - from[1]) / length}
}
