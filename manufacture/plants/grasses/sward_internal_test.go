package grasses

import (
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/janearc/slayer/manufacture/plants/grasses/mocks"
	"github.com/janearc/slayer/maths"
)

// the numbers the key tests are drawn with
const (
	// keyBlades is how many blades a key test draws. Picked: enough that
	// a share drawn by chance lands near its mean.
	keyBlades = 4000
	// keyTolerance is how near two lengths must be to be one, metres.
	keyTolerance = 1e-12 // picked: a rounding
	// shareSlack is how far a share drawn by chance may stray from the
	// share said. Picked: past three deviations at keyBlades.
	shareSlack = 0.025
	// strayedShare is how far past the middle of a range some of the
	// drawn values must reach, as a share of the range's half, so a range
	// that is said is used. Picked.
	strayedShare = 0.5
	// keyDry and keyTussocks are the shares the key tests say. Picked.
	keyDry      = 0.25
	keyTussocks = 0.3
	// keyNear is the reach the tussock test lays over, and
	// keyTussockHeight its tussocks' height, metres. Picked.
	keyNear          = 4
	keyTussockHeight = 0.3
)

// keySward is a sward every key test changes one key of: one colour, no
// straw, no spread, no bend, no tussocks.
func keySward() Sward {
	return Sward{Height: 0.1, Width: 0.004, Density: 3000, Near: 3,
		Seed: 5, Colours: []maths.Light{maths.RGB(0.1, 0.2, 0.05)},
		Straw: maths.RGB(0.3, 0.3, 0.2)}
}

// blades is keyBlades blades of a sward's plain tufts.
func (sward Sward) blades() []bladeShape {
	made := make([]bladeShape, 0, keyBlades)
	for blade := range keyBlades {
		made = append(made, sward.blade(blade%tuftKinds, blade, false))
	}
	return made
}

// A blade's length strays by the spread and no more: with none, every
// blade standing straight is the height tall; with some, lengths fill
// the range either side.
func TestSpreadIsHonoured(t *testing.T) {
	sward := keySward()
	for _, blade := range sward.blades() {
		if math.Abs(blade.tip.Y-sward.Height) > keyTolerance {
			t.Fatalf("with no spread a blade stands %v, want %v",
				blade.tip.Y, sward.Height)
		}
	}
	sward.Spread = 0.4
	low, high := math.Inf(1), math.Inf(-1)
	for _, blade := range sward.blades() {
		low, high = min(low, blade.tip.Y), max(high, blade.tip.Y)
	}
	least := sward.Height * (1 - sward.Spread)
	most := sward.Height * (1 + sward.Spread)
	reach := sward.Height * sward.Spread * strayedShare
	if low < least || high > most || low > sward.Height-reach ||
		high < sward.Height+reach {
		t.Errorf("lengths %v to %v, want within %v to %v and filling it",
			low, high, least, most)
	}
}

// A blade's width at its foot is half the sward's width, strayed by
// widthStray either way and no more.
func TestWidthIsHonoured(t *testing.T) {
	sward := keySward()
	halfWide := sward.Width * half
	for _, blade := range sward.blades() {
		wide := blade.width.Len()
		if wide < halfWide*(1-widthStray)-keyTolerance ||
			wide > halfWide*(1+widthStray)+keyTolerance {
			t.Fatalf("a blade half %v wide, want %v either way of %v", wide,
				widthStray, halfWide)
		}
	}
}

// With no bend a blade's tip stands over its root; with some, no tip
// leans past the bend's share of its length, and some lean far.
func TestBendIsHonoured(t *testing.T) {
	sward := keySward()
	for _, blade := range sward.blades() {
		if lean := level(blade.tip.Sub(blade.root)); lean > keyTolerance {
			t.Fatalf("with no bend a tip leans %v", lean)
		}
	}
	sward.Bend = 0.5
	farthest := 0.0
	for _, blade := range sward.blades() {
		share := level(blade.tip.Sub(blade.root)) / blade.tip.Y
		farthest = max(farthest, level(blade.tip.Sub(blade.root))/
			sward.Height)
		if share > sward.Bend/math.Sqrt(1-sward.Bend*sward.Bend)+
			keyTolerance {
			t.Fatalf("a tip leans %v of its rise, past the bend", share)
		}
	}
	if farthest < sward.Bend*strayedShare {
		t.Errorf("the farthest lean is %v of the height, want past %v",
			farthest, sward.Bend*strayedShare)
	}
}

// level is how far a way runs across the ground, not up it.
func level(way maths.Vec) float64 { return math.Hypot(way.X, way.Z) }

// The dry share is the share of blades in the straw's slot: none with
// none said, about as many as said with some.
func TestDryIsHonoured(t *testing.T) {
	sward := keySward()
	straw := len(sward.Colours)
	for _, blade := range sward.blades() {
		if blade.slot == straw {
			t.Fatal("a blade is straw, with no dry share said")
		}
	}
	sward.Dry = keyDry
	dry := 0
	for _, blade := range sward.blades() {
		if blade.slot == straw {
			dry++
		}
	}
	if share := float64(dry) / keyBlades; math.Abs(share-keyDry) >
		shareSlack {
		t.Errorf("%v of blades are straw, want about %v", share, keyDry)
	}
}

// Each living colour is drawn about as often as the others, and no blade
// is a slot past them.
func TestEveryColourIsDrawn(t *testing.T) {
	sward := keySward()
	sward.Colours = []maths.Light{maths.RGB(0.1, 0.2, 0.05),
		maths.RGB(0.12, 0.22, 0.06), maths.RGB(0.08, 0.16, 0.04)}
	counts := make([]int, len(sward.Colours)+1)
	for _, blade := range sward.blades() {
		counts[blade.slot]++
	}
	even := 1 / float64(len(sward.Colours))
	for slot := range sward.Colours {
		if share := float64(counts[slot]) / keyBlades; math.Abs(share-even) >
			shareSlack {
			t.Errorf("colour %d is %v of blades, want about %v", slot, share,
				even)
		}
	}
	if counts[len(sward.Colours)] != 0 {
		t.Error("a blade is straw, with no dry share said")
	}
}

// Every blade roots within footReach of its tuft's middle, tuft or
// tussock, at the sparsest density and the tallest tussock.
func TestEveryRootIsWithinTheFoot(t *testing.T) {
	sward := keySward()
	sward.Density = 1
	sward.Tussocks, sward.TussockHeight = 1, 2
	for kind, made := range sward.tufts() {
		for _, root := range made.roots {
			if level(root) > footReach+keyTolerance {
				t.Fatalf("tuft %d roots a blade %v m out", kind, level(root))
			}
		}
	}
}

// The tussock share is the share of tufts that are tussocks: none with
// none said, about as many as said with some.
func TestTussocksAreHonoured(t *testing.T) {
	for _, share := range []float64{0, keyTussocks} {
		sward := keySward()
		sward.Near = keyNear
		sward.Tussocks, sward.TussockHeight = share, keyTussockHeight
		laid, err := Lay(sward, flatGround(t), maths.V(0, 1, 0))
		if err != nil || len(laid.placed) == 0 {
			t.Fatalf("share %v: %d tufts, err %v", share, len(laid.placed),
				err)
		}
		tussocks := 0
		for _, spot := range laid.placed {
			if spot.kind >= tuftKinds {
				tussocks++
			}
		}
		drawn := float64(tussocks) / float64(len(laid.placed))
		if math.Abs(drawn-share) > shareSlack {
			t.Errorf("%v of tufts are tussocks, want about %v", drawn, share)
		}
	}
}

// flatGround is the generated mock of level ground at nought, all of it
// the sward's surface and seen.
func flatGround(t *testing.T) *mocks.MockGround {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			return maths.V(x, 0, z), maths.YAxis, true
		}).AnyTimes()
	ground.EXPECT().Share(gomock.Any(), gomock.Any()).Return(1.0).AnyTimes()
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(true).AnyTimes()
	return ground
}
