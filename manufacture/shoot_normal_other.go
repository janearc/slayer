//go:build !darwin || !arm64

package manufacture

import "github.com/janearc/slayer/maths"

// shootNormal normalizes the foliage direction on platforms using the standard calculation.
func shootNormal(v maths.Vec) maths.Vec { return v.Unit() }
