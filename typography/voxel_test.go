package typography

import (
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestVoxelTextPreservesCounterAndAdvance(t *testing.T) {
	font, err := Named("go-bold", "")
	if err != nil {
		t.Fatal(err)
	}
	letters, err := VoxelText(font, Text{Words: "O O", Size: 1, Depth: 0.2}, 0.025, maths.Grey(0.8))
	if err != nil || len(letters) != 2 {
		t.Fatalf("voxel letters %v, %v", letters, err)
	}
	if letters[0].At.X >= 0 || letters[1].At.X <= 0 {
		t.Fatal("spacing and centering were lost")
	}
	grid := letters[0].Grid
	dims := grid.Dims()
	if grid.At(int(dims.X)/2, int(dims.Y)/2, int(dims.Z)/2) != 0 || !grid.Uses(1) {
		t.Fatal("O must have a hole and solid strokes")
	}
}

func TestVoxelEmojiUsesLocalColorAndTransparency(t *testing.T) {
	picture := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	picture.SetNRGBA(1, 0, color.NRGBA{R: 255, A: 255})
	grid, err := VoxelEmoji(picture, 2, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	slot := grid.At(1, 1, 1)
	if slot == 0 || grid.Palette[slot] != maths.RGB(1, 0, 0) || grid.At(0, 0, 0) != 0 {
		t.Fatal("emoji red and transparency were lost")
	}
}

func TestSystemEmojiLoadsMiamiStyleColorStrike(t *testing.T) {
	if _, err := os.Stat(SystemEmojiFont); os.IsNotExist(err) {
		t.Skip("system sbix font is unavailable")
	}
	picture, err := Emoji(SystemEmojiFont, '🌊')
	if err != nil {
		t.Fatal(err)
	}
	if picture.Bounds().Dx() < 32 {
		t.Fatalf("unexpectedly small emoji %v", picture.Bounds())
	}
}
