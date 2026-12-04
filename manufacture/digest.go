package manufacture

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"reflect"
	"sort"
	"strings"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/texture"
	"github.com/janearc/slayer/scene/thing"
)

// digestWord is the width of one number or integer written into a digest.
const digestWord = 8

// The marks a digest writes in place of a value that has no bytes to give.
const (
	// digestNoMaterial is what a thing with no material holds.
	digestNoMaterial = -1
	// digestAbsent is a nil pointer, a nil interface or a value not there.
	digestAbsent = -2
	// digestCycle is a pointer met again while it is being written.
	digestCycle = -3
	// digestBlind is a function, channel or unsafe pointer: it is written
	// as this and as whether it is nil, and counted in boxed.
	digestBlind = -4
)

// syncPackage is the start of the import path of the packages that hold
// locks and once flags, which a digest leaves out.
const syncPackage = "sync"

// Boxed counts the values a digest could not read inside, by type name: a
// function, a channel or an unsafe pointer, whose behaviour has no bytes.
type Boxed map[string]int

// readSet is what a digest writes of a type whose other fields are made
// from these: data is written whole, and present is written as whether it
// is nil, for a field whose own contents are not read.
type readSet struct {
	data, present []string
}

// readFields are the types that keep a tree or a lock beside their data.
// Only the fields named are written, so that whether a tree has been built
// does not change a digest. A mesh's fibre field is written as there or
// not; its contents are not read.
var readFields = map[reflect.Type]readSet{
	reflect.TypeFor[mesh.Mesh](): {
		data:    []string{"rest", "points", "faces", "normals", "smooth"},
		present: []string{"fibres"},
	},
	reflect.TypeFor[shape.Mesh](): {
		data: []string{"Vertices", "Faces", "Normals", "Smooth"},
	},
}

// Line is what a kind made from a seed comes to, in one line: how many
// things it made and their digest, or the refusal and why. A refusal that
// changes shows as a changed line, as a changed object does.
func Line(row Kind, from uint64, boxed Boxed) string {
	grown, err := makeOf(row, sow(from))
	if err != nil {
		return "refused " + err.Error()
	}
	made, err := grown.Things(maths.Subspace{})
	if err != nil {
		return "refused " + err.Error()
	}
	return fmt.Sprintf("%d %s", len(made), Digest(made, boxed))
}

// Digest is the SHA-256, in hex, of what was made: how many things, and for
// each its material, its attributes, its placement at time zero and its
// shape. A material is written field by field, and so is a shape: a mesh by
// its corners, faces, normals and smoothness (and a mesh in a group by its
// member's placement), any other shape by every field it holds. A texture
// is written by its fields and by the colours it gives at six places.
//
// Equal digests mean the covered values agree byte for byte. Functions,
// channels, unsafe pointers and mesh fibre fields are recorded only as
// present or absent. The digest skips internal caches and locks and
// samples motion at time zero.
//
// A nil boxed counter is allowed. A material shared by several things
// is counted once.
func Digest(made []thing.Thing, boxed Boxed) string {
	if boxed == nil {
		boxed = Boxed{}
	}
	sum := sha256.New()
	writer := bufio.NewWriter(sum)
	out := digestWriter{Writer: writer, boxed: boxed,
		under: map[uintptr]bool{}, looks: map[*thing.Material][]byte{},
		layouts: map[reflect.Type][]digestField{}}
	out.whole(len(made))
	for _, one := range made {
		out.material(one.Material)
		out.space(one.At(0))
		out.value(reflect.ValueOf(one.Attrs))
		out.shape(one.Shape)
	}
	_ = writer.Flush() // The SHA-256 writer never returns an error.
	return fmt.Sprintf("%x", sum.Sum(nil))
}

// digestWriter is a hash that takes numbers by their bits, and counts the
// values that were written as there or not, and not read. under holds the
// pointers being written, which a cycle would meet again, and looks the
// sum of each material already written.
type digestWriter struct {
	io.Writer
	bits    [digestWord]byte
	boxed   Boxed
	under   map[uintptr]bool
	looks   map[*thing.Material][]byte
	layouts map[reflect.Type][]digestField
}

// number writes one float by its bits.
func (out *digestWriter) number(value float64) {
	binary.LittleEndian.PutUint64(out.bits[:], math.Float64bits(value))
	out.Write(out.bits[:])
}

// whole writes one integer.
func (out *digestWriter) whole(value int) {
	binary.LittleEndian.PutUint64(out.bits[:], uint64(value))
	out.Write(out.bits[:])
}

// flag writes a yes or a no.
func (out *digestWriter) flag(value bool) {
	if value {
		out.whole(1)
		return
	}
	out.whole(0)
}

// text writes a string, and how long it is.
func (out *digestWriter) text(value string) {
	out.whole(len(value))
	io.WriteString(out.Writer, value)
}

// vector writes a point.
func (out *digestWriter) vector(point maths.Vec) {
	out.number(point.X)
	out.number(point.Y)
	out.number(point.Z)
}

// space writes a placement.
func (out *digestWriter) space(place maths.Subspace) {
	out.vector(place.Origin)
	out.vector(place.Orientation.Out(maths.XAxis))
	out.vector(place.Orientation.Out(maths.YAxis))
	out.vector(place.Orientation.Out(maths.ZAxis))
	out.number(place.Scale)
}

// shape writes a shape: a group of meshes by each member's placement and
// mesh, any other shape by its type and every field it holds.
func (out *digestWriter) shape(held shape.Shape) {
	out.text(typeName(held))
	group, ok := held.(*shape.MeshGroup)
	if !ok {
		out.value(reflect.ValueOf(held))
		return
	}
	out.group(group)
}

// meshReplay holds reusable bytes for a mesh already seen in the group.
type meshReplay struct {
	data     []byte
	captured bool
}

// meshReplayBudget bounds the encoded geometry held for one group.
const meshReplayBudget = 4 << 20

// group writes placements in order, replaying the exact wire bytes for
// meshes reused by multiple members.
func (out *digestWriter) group(group *shape.MeshGroup) {
	members := group.Members()
	out.whole(len(members))
	seen := make(map[shape.Shape]meshReplay)
	budget := meshReplayBudget
	for _, member := range members {
		out.space(member.Space)
		replay, known := seen[member.Mesh]
		switch {
		case len(replay.data) > 0:
			out.Write(replay.data)
		case known && !replay.captured && budget > 0:
			capture := meshDigestCapture{limit: budget}
			writer := *out
			writer.Writer = io.MultiWriter(out.Writer, &capture)
			writer.shape(member.Mesh)
			budget -= len(capture.data)
			seen[member.Mesh] = meshReplay{data: capture.data, captured: true}
		default:
			out.shape(member.Mesh)
			if !known {
				seen[member.Mesh] = meshReplay{}
			}
		}
	}
}

// meshDigestCapture saves the bytes of a single encoding if they fit.
type meshDigestCapture struct {
	data  []byte
	limit int
}

// fits discards the capture when the next write would exceed the limit.
func (capture *meshDigestCapture) fits(size int) bool {
	if size > capture.limit-len(capture.data) {
		capture.data = nil
		capture.limit = 0
		return false
	}
	return true
}

// Write captures bytes without interrupting the hash on overflow.
func (capture *meshDigestCapture) Write(data []byte) (int, error) {
	if capture.fits(len(data)) {
		capture.data = append(capture.data, data...)
	}
	return len(data), nil
}

// WriteString captures field names without allocating a byte slice.
func (capture *meshDigestCapture) WriteString(data string) (int, error) {
	if capture.fits(len(data)) {
		capture.data = append(capture.data, data...)
	}
	return len(data), nil
}

// material writes every field of a material, and the colours its textures
// give at the probes. A material already written is written again as the
// sum it made, so that a material on many things is read once.
func (out *digestWriter) material(held *thing.Material) {
	if held == nil {
		out.whole(digestNoMaterial)
		return
	}
	sum, known := out.looks[held]
	if !known {
		part := sha256.New()
		inner := *out
		inner.Writer = part
		inner.value(reflect.ValueOf(held))
		for _, paint := range []texture.Texture{held.Texture, held.Shine,
			held.Rough} {
			inner.probe(paint)
		}
		sum = part.Sum(nil)
		out.looks[held] = sum
	}
	out.Write(sum)
}

// probe writes the colours a texture gives at the probes, so that two
// textures that differ in what they paint differ in the digest.
func (out *digestWriter) probe(paint texture.Texture) {
	if paint == nil {
		out.whole(digestAbsent)
		return
	}
	for _, point := range textureProbes {
		fmt.Fprintf(out, "%v", paint.At(point))
	}
}

// textureProbes are the places a texture is asked its colour.
var textureProbes = []maths.Vec{
	maths.V(0, 0, 0), maths.V(.3, .1, -.2), maths.V(-1.1, .5, .9),
	maths.V(2.2, -.7, 1.3), maths.V(.91, .17, .4), maths.V(.05, 3.1, -2.4),
}

// value writes whatever a value holds, by what it is made of.
func (out *digestWriter) value(held reflect.Value) {
	if out.scalar(held) {
		return
	}
	switch held.Kind() {
	case reflect.Pointer:
		out.pointer(held)
	case reflect.Interface:
		out.dynamic(held)
	case reflect.Struct:
		out.fields(held)
	case reflect.Slice, reflect.Array:
		out.items(held)
	case reflect.Map:
		out.entries(held)
	default:
		out.blind(held)
	}
}

// scalar writes a value that is a number, a flag or a string, and says
// whether it was one.
func (out *digestWriter) scalar(held reflect.Value) bool {
	switch held.Kind() {
	case reflect.Invalid:
		out.whole(digestAbsent)
	case reflect.Bool:
		out.flag(held.Bool())
	case reflect.String:
		out.text(held.String())
	default:
		return out.numeric(held)
	}
	return true
}

// numeric writes a value that is a number, and says whether it was one.
func (out *digestWriter) numeric(held reflect.Value) bool {
	switch held.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32,
		reflect.Int64:
		out.whole(int(held.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32,
		reflect.Uint64, reflect.Uintptr:
		out.whole(int(held.Uint()))
	case reflect.Float32, reflect.Float64:
		out.number(held.Float())
	case reflect.Complex64, reflect.Complex128:
		out.number(real(held.Complex()))
		out.number(imag(held.Complex()))
	default:
		return false
	}
	return true
}

// pointer writes what a pointer points at, once: a pointer met again while
// it is being written is written as a cycle.
func (out *digestWriter) pointer(held reflect.Value) {
	if held.IsNil() {
		out.whole(digestAbsent)
		return
	}
	at := held.Pointer()
	if out.under[at] {
		out.whole(digestCycle)
		return
	}
	out.under[at] = true
	defer delete(out.under, at)
	out.value(held.Elem())
}

// dynamic writes the type an interface holds, and what it holds.
func (out *digestWriter) dynamic(held reflect.Value) {
	if held.IsNil() {
		out.whole(digestAbsent)
		return
	}
	out.text(withoutPackage(held.Elem().Type().String()))
	out.value(held.Elem())
}

// fields writes a struct field by field, by name, leaving out the locks. A
// type in readFields is written by its read set.
func (out *digestWriter) fields(held reflect.Value) {
	kind := held.Type()
	if set, ok := readFields[kind]; ok {
		out.chosen(held, set)
		return
	}
	layout, known := out.layouts[kind]
	if !known {
		layout = digestFields(kind)
		if out.layouts == nil {
			out.layouts = make(map[reflect.Type][]digestField)
		}
		out.layouts[kind] = layout
	}
	for _, field := range layout {
		out.text(field.name)
		out.value(held.Field(field.index))
	}
}

// digestField locates a reflected field and names it in the digest.
type digestField struct {
	index int
	name  string
}

// digestFields records the layout once per type, excluding internal locks.
func digestFields(kind reflect.Type) []digestField {
	layout := make([]digestField, 0, kind.NumField())
	for index := range kind.NumField() {
		field := kind.Field(index)
		if !strings.HasPrefix(field.Type.PkgPath(), syncPackage) {
			layout = append(layout, digestField{index: index, name: field.Name})
		}
	}
	return layout
}

// chosen writes the fields of a read set: the data whole, and the others
// as whether they are there.
func (out *digestWriter) chosen(held reflect.Value, set readSet) {
	for _, name := range set.data {
		out.text(name)
		out.value(held.FieldByName(name))
	}
	for _, name := range set.present {
		out.text(name)
		out.flag(!held.FieldByName(name).IsNil())
	}
}

// items writes how many a slice or array holds, and each.
func (out *digestWriter) items(held reflect.Value) {
	out.whole(held.Len())
	for index := range held.Len() {
		out.value(held.Index(index))
	}
}

// entries writes a map's entries in the order of their keys as printed.
func (out *digestWriter) entries(held reflect.Value) {
	keys := held.MapKeys()
	sort.Slice(keys, func(first, second int) bool {
		return fmt.Sprint(keys[first]) < fmt.Sprint(keys[second])
	})
	out.whole(len(keys))
	for _, key := range keys {
		out.value(key)
		out.value(held.MapIndex(key))
	}
}

// blind writes a function, channel or unsafe pointer as what it is, and
// whether it is nil, and counts it: there are no bytes to read of what it
// does.
func (out *digestWriter) blind(held reflect.Value) {
	out.boxed[held.Type().String()]++
	out.whole(digestBlind)
	out.flag(held.IsNil())
}

// typeName is the name of a value's type without the package that holds
// it, so that moving a type to another package does not change a digest.
func typeName(value any) string {
	return withoutPackage(fmt.Sprintf("%T", value))
}

// withoutPackage is a type's name without its package.
func withoutPackage(name string) string {
	return name[strings.LastIndex(name, ".")+1:]
}
