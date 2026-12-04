package typography

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
	"golang.org/x/image/draw"
)

// VoxelLetter is a grid centered at At, relative to the line's baseline.
type VoxelLetter struct {
	Grid *voxel.Grid
	At   maths.Vec
}

// VoxelText samples the same closed outlines used for solid text. Pitch
// is the width of one cube in the text's units. The line keeps its original
// advance, baseline, counters and bevel.
func VoxelText(face *Font, text Text, pitch float64, ink maths.Light) ([]VoxelLetter, error) {
	if !(pitch > 0) || math.IsInf(pitch, 0) {
		return nil, fmt.Errorf("text voxel pitch must be positive and finite")
	}
	letters, err := Make(face, text)
	if err != nil {
		return nil, err
	}
	const cellsPerLine = 2 << 20
	var made []VoxelLetter
	budget := float64(cellsPerLine)
	for _, letter := range letters {
		if letter.Mesh == nil {
			continue
		}
		box := letter.Mesh.Bounds()
		size := box.Max.Sub(box.Min).Scale(1 / pitch)
		dims := maths.V(math.Ceil(size.X), math.Ceil(size.Y), math.Ceil(size.Z))
		quantity := dims.X * dims.Y * dims.Z
		if !(quantity <= budget) {
			return nil, fmt.Errorf("text exceeds %d voxels. Increase voxel-pitch", cellsPerLine)
		}
		budget -= quantity
		grid, err := voxel.New(dims, pitch)
		if err != nil {
			return nil, err
		}
		grid.Palette[1] = ink
		centre := box.Min.Add(box.Max).Scale(0.5)
		sampleLetter(grid, letter, centre, text.Bevel > 0)
		if !grid.Uses(1) {
			return nil, fmt.Errorf("voxel-pitch is too coarse to resolve %q", letter.Letter)
		}
		made = append(made, VoxelLetter{Grid: grid, At: letter.At.Add(centre)})
	}
	return made, nil
}

// sampleLetter fills cells inside the glyph, mirroring its beveled depth.
func sampleLetter(grid *voxel.Grid, letter Letter, centre maths.Vec, bevel bool) {
	dims, pitch := grid.Dims(), grid.Size()
	min := centre.Add(grid.Bounds().Min)
	for y := range int(dims.Y) {
		for x := range int(dims.X) {
			at := min.Add(maths.V((float64(x)+0.5)*pitch, (float64(y)+0.5)*pitch, 0))
			if !bevel {
				if at.Z = centre.Z; letter.Mesh.Distance(at) > 0 {
					continue
				}
				for z := range int(dims.Z) {
					grid.Set(x, y, z, 1)
				}
				continue
			}
			for z := range (int(dims.Z) + 1) / 2 {
				at.Z = min.Z + (float64(z)+0.5)*pitch
				if letter.Mesh.Distance(at) <= 0 {
					grid.Set(x, y, z, 1)
					grid.Set(x, y, int(dims.Z)-1-z, 1)
				}
			}
		}
	}
}

// VoxelEmoji extrudes a color bitmap into a voxel stamp of the requested
// height and depth. Transparent pixels become empty cells, with the
// remaining pixels fitted to a shared palette of 216 colors.
func VoxelEmoji(glyph image.Image, height, depth, pitch float64) (*voxel.Grid, error) {
	if glyph == nil || glyph.Bounds().Empty() || !(height > 0 && depth > 0 && pitch > 0) ||
		!sane(height) || !sane(depth) || !sane(pitch) {
		return nil, fmt.Errorf("emoji voxels need a bitmap, height, depth and pitch")
	}
	bounds := glyph.Bounds()
	h, z := math.Ceil(height/pitch), math.Ceil(depth/pitch)
	w := max(1, math.Round(h*float64(bounds.Dx())/float64(bounds.Dy())))
	if w*h*z > 2<<20 {
		return nil, fmt.Errorf("emoji exceeds %d voxels. Increase voxel-pitch", 2<<20)
	}
	grid, err := voxel.New(maths.V(w, h, z), pitch)
	if err != nil {
		return nil, err
	}
	scaled := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	draw.BiLinear.Scale(scaled, scaled.Bounds(), glyph, bounds, draw.Src, nil)
	for y := range int(h) {
		for x := range int(w) {
			ink := scaled.NRGBAAt(x, int(h)-1-y)
			if ink.A < 128 {
				continue
			}
			slot, light := emojiPaint(ink)
			grid.Palette[slot] = light
			for layer := range int(z) {
				grid.Set(x, y, layer, slot)
			}
		}
	}
	return grid, nil
}

// emojiPaint maps a pixel to its shared palette slot and linear color.
func emojiPaint(ink color.NRGBA) (voxel.Voxel, maths.Light) {
	red, green, blue := sixLevels(ink.R), sixLevels(ink.G), sixLevels(ink.B)
	slot := 1 + 36*red + 6*green + blue
	return voxel.Voxel(slot), maths.RGB(linearLevel(red), linearLevel(green), linearLevel(blue))
}

// sixLevels quantizes an encoded color channel to the nearest palette level.
func sixLevels(value uint8) int { return (int(value)*5 + 127) / 255 }

// linearLevel converts a palette level from sRGB to linear light.
func linearLevel(level int) float64 {
	encoded := float64(level) / 5
	if encoded <= 0.04045 {
		return encoded / 12.92
	}
	return math.Pow((encoded+0.055)/1.055, 2.4)
}
