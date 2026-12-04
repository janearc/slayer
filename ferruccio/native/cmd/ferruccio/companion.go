package main

import (
	"os"

	"github.com/janearc/slayer/slayerconfig"
)

// companionSets uses the same settings and environment precedence as Slayer.
func companionSets() (string, error) {
	if root, set := os.LookupEnv("SLAYER_SETS"); set {
		return root, nil
	}
	settings, _, err := slayerconfig.Read()
	return settings.Sets, err
}
