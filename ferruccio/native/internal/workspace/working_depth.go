package workspace

import (
	"fmt"

	"github.com/janearc/slayer/session/placement"
)

// farClipNotice reports objects beyond the working view’s nominal depth limit.
func farClipNotice(count int, groups string) string {
	return fmt.Sprintf("%s entirely beyond the nominal %d scene-unit depth limit at the staged camera (%d). Full renders use the scene’s geometry.",
		groups, placement.DisplayFar, count)
}

// omittedGiantNotice reports giant atmospheres that require volumetric rendering.
func omittedGiantNotice(count int) string {
	return fmt.Sprintf("Gas giant atmospheres are volumetric and omitted from the working view (%d).", count)
}
