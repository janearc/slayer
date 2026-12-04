package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const galleryWords = "make a gadget display with a gallery plinth on the left and a label on the right"
const galleryExample = `{"name":"gallery-display","view":"assembled","parts":[{"id":"plinth","template":"gallery-plinth","at":[-0.17,0,0]},{"id":"label","template":"curatorial-label","at":[0.24,0,0]}]}`

func TestGadgetGalleryRequestNamesBothSides(t *testing.T) {
	for _, one := range []struct {
		request, left string
		handled       bool
	}{
		{galleryWords, "plinth", true},
		{"Could you show me a gallery display with the plinth on the right and a curatorial label to the left?", "label", true},
		{"make a gadget display with a plinth and a label", "", true},
		{"show a gadget display with a plinth on the left and a label on the left", "", true},
		{"make a display of a blue clock", "", false},
	} {
		left, handled := gallerySubject(one.request)
		if left != one.left || handled != one.handled {
			t.Errorf("%q routed as %q, %v", one.request, left, handled)
		}
	}
}

func TestGadgetGalleryChecksExactNativePartsAndCoordinates(t *testing.T) {
	parts, err := galleryParts(galleryExample, galleryPlinth)
	if err != nil || len(parts) != 2 || parts[0].At[0] != -0.17 || parts[1].At[0] != 0.24 {
		t.Fatalf("parts %v, error %v", parts, err)
	}
	if _, err := galleryParts(galleryExample, galleryLabel); err == nil {
		t.Fatal("accepted a reply with the wrong requested sides")
	}
	for _, one := range []struct{ from, to string }{
		{`"name":"gallery-display"`, `"name":"invented"`},
		{`"view":"assembled"`, `"view":"exploded"`},
		{`"id":"label"`, `"id":"plinth"`},
		{`"template":"curatorial-label"`, `"template":"gallery-plinth"`},
		{`[0.24,0,0]`, `[0.7,0,0]`},
		{`[0.24,0,0]`, `[0.02,0,0]`},
		{`[0.24,0,0]`, `[0.24,null,0]`},
		{`[0.24,0,0]`, `[0.24,0,0.05]`},
		{`"view":"assembled"`, `"view":"assembled","view":"exploded"`},
		{`"view":"assembled"`, `"view":"assembled","note":"extra"`},
	} {
		if _, err := galleryParts(strings.Replace(galleryExample, one.from, one.to, 1), galleryPlinth); err == nil {
			t.Errorf("accepted %s", one.to)
		}
	}
}

func TestGadgetGallerySketchPersistsModelPlacementAndShippedLibrary(t *testing.T) {
	settings := filepath.Join(t.TempDir(), "slayer.conf")
	t.Setenv("SLAYER_CONFIG", settings)
	t.Setenv(renderHomeVariable, t.TempDir())
	t.Setenv(queueVariable, "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			return
		}
		var asked struct {
			Messages []message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&asked); err != nil {
			t.Error(err)
		}
		if len(asked.Messages) != 2 || asked.Messages[1].Content != galleryWords {
			t.Errorf("wrong model request %+v", asked.Messages)
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": message{Content: galleryExample}}}}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	if err := os.WriteFile(settings, []byte("rash-local-model recorded-gallery\nrash-local-endpoint "+server.URL+"\n"), fileMode); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	work := workflow{ctx: t.Context(), stderr: &errs}
	code := toolFor(work).RunWith([]string{"sketch", "--provider", "local", galleryWords}, strings.NewReader(""), &out, &errs)
	if code != 0 {
		t.Fatalf("sketch exited %d: %s", code, &errs)
	}
	folder := filepath.Dir(strings.TrimSpace(out.String()))
	for file, snippet := range map[string]string{
		gallerySetFile: "gadget-assembly", galleryBeforeFile: "Gallery display", galleryAssemblyFile: `"use": "gallery-plinth"`,
		galleryLibraryFile: galleryPlinthStock, gadgetSketchReceipt: "recorded-gallery", "model-reply.json": galleryExample,
	} {
		raw, err := os.ReadFile(filepath.Join(folder, file))
		if err != nil || !strings.Contains(string(raw), snippet) {
			t.Errorf("%s carries %q, error %v", file, raw, err)
		}
	}
	authored, err := os.ReadFile(filepath.Join("..", "..", galleryLibrarySource))
	if err != nil {
		t.Fatal(err)
	}
	copied, err := os.ReadFile(filepath.Join(folder, galleryLibraryFile))
	if err != nil || !bytes.Equal(copied, authored) {
		t.Fatalf("the packaged gallery library was not copied verbatim: %v", err)
	}
}
