package pterosaurs

import "math"

// clamp limits value to the range from low to high.
func clamp(value, low, high float64) float64 {
	return math.Max(low, math.Min(high, value))
}
