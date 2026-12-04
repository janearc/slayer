package manufacture

import (
	"reflect"
	"testing"
)

func TestJ58ComponentsRegisterWithTheCompleteDisplay(t *testing.T) {
	spec := J58BypassSpec{DiameterM: .13, EnvelopeM: 1.58}
	full := j58Display.laid("quick").object.parts
	remaining := append([]part(nil), full...)
	for _, name := range []string{
		"case", "bypass-ducts", "compressor", "combustor-manifold",
		"turbine", "afterburner", "nozzle",
	} {
		component, err := J58Component(name, spec)
		if err != nil {
			t.Fatal(err)
		}
		row := component.how.(j58Component)
		section := &instrumentAssembly{fine: cut{around: int(spacecraftValue("sides-quick"))}}
		row.draw(row.size, j58Build{assembly: section, place: row.size.lying()})
		if section.trouble != nil || len(section.object.parts) == 0 {
			t.Fatalf("%s has no usable parts: %v", name, section.trouble)
		}
		for _, piece := range section.object.parts {
			found := false
			for index, installed := range remaining {
				if piece.of == installed.of && piece.space == installed.space && reflect.DeepEqual(piece.shape, installed.shape) {
					remaining = append(remaining[:index], remaining[index+1:]...)
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s part %v has no matching geometry and frame in the installed engine", name, piece.of)
			}
		}
	}
	if len(remaining) != 0 {
		t.Fatalf("%d of %d installed parts were not assigned to a component", len(remaining), len(full))
	}
}

func TestLitJ58NozzleUsesTheStockOutlet(t *testing.T) {
	spec := J58BypassSpec{DiameterM: .13, EnvelopeM: 1.58}
	component, err := J58Component("lit-nozzle", spec)
	if err != nil {
		t.Fatal(err)
	}
	row := component.how.(j58Component)
	built, err := row.made(Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	want := gadgetAt(0, row.size.Length, 0).Within(row.size.lying())
	volumes := built.LocalVolumes()
	if len(volumes) != 2 {
		t.Fatalf("lit nozzle produced %d volumes, want halo and core", len(volumes))
	}
	for _, volume := range volumes {
		if at := volume.At(0); at != want {
			t.Fatalf("plume frame: got %v want %v", at, want)
		}
	}
}
