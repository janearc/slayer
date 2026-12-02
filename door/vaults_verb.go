package door

// vaults queries one authored camera of a Caprica Vaults document
// against a vault database, by the vaults/inspect package, and prints
// the result as JSON. It does not render or stage fish meshes. With
// --dry-run it says what it would query and touches nothing.

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/janearc/slayer/vaults/inspect"
)

// The flags vaults takes.
const (
	vaultsCameraFlag  = "camera"
	vaultsStoreFlag   = "store"
	vaultsAtFlag      = "at"
	vaultsPreviewFlag = "orbital-preview"
)

// vaultsHelp is vaults's page.
const vaultsHelp = `# vaults

slayer vaults DOCUMENT.yaz --camera NAME --store ABSOLUTE
    [--at DURATION] [--orbital-preview]

Inspects the Caprica Vaults catalogue prototype: queries one authored
Caprica camera of DOCUMENT.yaz against the bbolt database at --store, an
absolute path, made if it is not there. --at is the elapsed scene time,
for example 1h. --orbital-preview translates body-attached catalogue
metadata along the native orbit.

Reports catalogue metadata and scope visits as JSON; it does not render or
stage fish meshes.
`

// declareVaults adds the vaults verb to the tool.
func declareVaults(made verbDeclarations) {
	queries := verb.NewFacts(verb.WritesTo("the named vault database"),
		verb.Changes, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("vaults", verb.NoShort,
		"inspect the Caprica Vaults catalogue prototype", vaultsHelp,
		"Example_vaults", queries, vaulted,
		pzm.Value(vaultsCameraFlag, verb.NoShort, "authored camera name"),
		pzm.Value(vaultsStoreFlag, verb.NoShort,
			"absolute bbolt database path"),
		pzm.Value(vaultsAtFlag, verb.NoShort,
			"elapsed scene time, for example 1h"),
		pzm.Switch(vaultsPreviewFlag, verb.NoShort, "translate "+
			"body-attached catalogue metadata along the native orbit"))
}

// vaulted queries the document given, or says what it would query.
func vaulted(call pzm.Call) error {
	request, err := vaultsRequest(call)
	if err != nil {
		return err
	}
	if call.DryRun() {
		return vaultsWould(call.Out(), request)
	}
	return inspect.Run(*request, call.Out())
}

// vaultsRequest is the query the call asks for, refused where it does
// not name one .yaz, a camera and an absolute store, or gives a time
// that is not a duration.
func vaultsRequest(call pzm.Call) (*inspect.Request, error) {
	args := call.Args()
	if len(args) != 1 || !call.Given(vaultsCameraFlag) ||
		!call.Given(vaultsStoreFlag) {
		return nil, errors.New("vaults: needs one .yaz, --camera and an " +
			"absolute --store")
	}
	name, err := filepath.Abs(args[0])
	if err != nil {
		return nil, err
	}
	var at time.Duration
	if call.Given(vaultsAtFlag) {
		at, err = time.ParseDuration(call.Value(vaultsAtFlag))
		if err != nil {
			return nil, fmt.Errorf("vaults: --%s: %w", vaultsAtFlag, err)
		}
	}
	if !filepath.IsAbs(call.Value(vaultsStoreFlag)) {
		return nil, errors.New("vaults: --store must be an absolute path")
	}
	return &inspect.Request{Document: name,
		Camera: call.Value(vaultsCameraFlag),
		Store:  call.Value(vaultsStoreFlag), At: at,
		OrbitalPreview: call.On(vaultsPreviewFlag)}, nil
}

// vaultsWould says what the request would query, and the time and mode
// where the preview is asked for.
func vaultsWould(out io.Writer, request *inspect.Request) error {
	if request.OrbitalPreview {
		_, err := fmt.Fprintf(out, "would inspect %s with camera %s using "+
			"%s at %s in orbital preview\n", request.Document,
			request.Camera, request.Store, request.At)
		return err
	}
	_, err := fmt.Fprintf(out, "would inspect %s with camera %s using %s\n",
		request.Document, request.Camera, request.Store)
	return err
}
