package pterosaurs

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// hatzSourceBones are the four bone lengths of the wing chain. The motions
// and the lengths are authored.
var hatzSourceBones = [4]float64{.85, 1.02, 1.11, 1.39}

// hatzSourceJoints samples one pterosaur wing’s reference joint chain at the supplied phase.
func hatzSourceJoints(phase, side float64) []maths.Vec {
	root := maths.V(.15, .14, side*.21)
	recovery := math.Max(0, math.Sin(phase))
	lengths := hatzSourceBones[:]
	baseSweep := []float64{-.05, -.15, -.20, -.16}
	fold := []float64{.13, .45, .60, .50}
	lift := []float64{.48, .53, .62, .67}
	lag := []float64{0, .12, .23, .34}
	joints := []maths.Vec{root}
	for i, length := range lengths {
		sweep := baseSweep[i] - recovery*fold[i]
		elevation := lift[i] * math.Sin(phase-lag[i])
		direction := maths.V(math.Sin(sweep), math.Sin(elevation), side*math.Cos(sweep)*math.Cos(elevation)).Unit()
		joints = append(joints, joints[len(joints)-1].Add(direction.Scale(length)))
	}
	return joints
}
