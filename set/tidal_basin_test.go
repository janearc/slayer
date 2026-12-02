package set_test

import (
	"os"
	"testing"

	"github.com/janearc/slayer/set"
)

func TestTidalBasinSceneReadsWithPinnedTerrain(t *testing.T) {
	file := movedSet(t, "tidal-basin/spring.yaml")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := set.Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	ground, found := scene.Ground()
	if !found || ground.From() != "dcgis-tidal-basin-dtm-2024" {
		t.Fatal("missing the Tidal Basin lidar pin")
	}
	_, layers, covered := ground.Cover()
	if !covered || len(layers) != 3 || layers[1].Mottle().ReliefM <= 0 || len(layers[2].Strips()) < 300 {
		t.Fatal("missing the authored turf relief or the dirt path strips")
	}
	kinds := make(map[string]int)
	for _, placed := range scene.Things() {
		kinds[placed.Kind()]++
	}
	if kinds["jefferson-memorial"] != 1 || kinds["mlk-memorial"] != 1 || kinds["washington-monument"] != 1 ||
		kinds["yoshino-cherry"] != 1515 || kinds["basin-meadow"] < 50 || kinds["american-elm"] < 90 || kinds["basin-fine-turf"] < 400 || kinds["fallen-cherry-petals"] < 500 {
		t.Fatalf("missing parts of the scene: %v", kinds)
	}
}
