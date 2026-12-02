package assembly

import "fmt"

// FixedRingPlanetary derives motion ratios from the tooth counts.
// Carrier is relative to the housing. Planet is relative to the carrier.
func FixedRingPlanetary(sun, planet, ring int) (carrier, localPlanet float64, err error) {
	if sun < 6 || planet < 6 || ring > 160 || ring != sun+2*planet {
		return 0, 0, fmt.Errorf("a fixed-ring stage needs compatible sun, planet and ring tooth counts")
	}
	carrier = float64(sun) / float64(sun+ring)
	localPlanet = -float64(sun) / float64(planet) * (1 - carrier)
	return carrier, localPlanet, nil
}
