package seasonal

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/janearc/slayer/manufacture/branching"
	"github.com/janearc/slayer/maths"
)

// plantAxis is a seeded woody scaffold, shared by every surface detail.
type plantAxis struct {
	root, end   maths.Vec
	radius, tip float64
	order       int
	seed        branching.Seed
}

// Plan separates the permanent scaffold from the foliage representation.
// It keeps the ground it was grown on, so its hanging shoots stop over it.
type Plan struct {
	axes   []plantAxis
	tips   []int
	roots  []plantAxis
	burls  []plantAxis
	ground Ground
}

// errScaffoldBudget is the refusal of a plan with more axes than its
// budget.
var errScaffoldBudget = errors.New(
	"manufacture: plant scaffold exceeds its axis budget")

// woody is every woody axis the plan draws: the scaffold, the roots that
// show above the ground, then the burls on the bole. Only the scaffold's
// tips carry foliage.
func (plan Plan) woody() []plantAxis {
	return slices.Concat(plan.axes, plan.roots, plan.burls)
}

// Plan applies bounded parametric branching rules directly, without
// strings, on flat ground. Length contraction and child-radius powers
// adapt ABOP chapter2 and Weber-Penn.
func (profile Profile) Plan(from branching.Seed) (Plan, error) {
	return profile.PlanOn(from, nil)
}

// PlanOn is the plan of a plant told the ground it stands on: its stems
// rooted at the lowest ground about each foot, its roots landing in the
// ground, its hanging shoots stopping their clearance over it. Told none,
// it stands on flat ground, as Plan stands it.
func (profile Profile) PlanOn(from branching.Seed, ground Ground) (Plan,
	error) {
	if ground == nil {
		ground = flat
	}
	plan := Plan{ground: ground}
	scale := profile.Scale.Minimum +
		(profile.Scale.Maximum-profile.Scale.Minimum)*from.Draw(picking, spaceZero, spaceZero)
	if profile.Orders < spaceZero || profile.Children < spaceOne ||
		profile.Stems < spaceOne || !positive(scale) {
		return plan, fmt.Errorf("manufacture: invalid branching profile %q", profile.Kind)
	}
	budget, err := profile.footing(&plan, from, scale)
	if err != nil {
		return Plan{}, err
	}
	return profile.branched(plan, budget, scale)
}

// footing grows what stands at a plan's foot, its roots over the ground,
// its stems and the burls on them, and is the budget of axes it leaves.
// It refuses roots, stems or burls past the budget or of no shape.
func (profile Profile) footing(plan *Plan, from branching.Seed,
	scale float64) (int, error) {
	if err := profile.validRoots(); err != nil {
		return spaceZero, err
	}
	plan.roots = profile.exposed(from, scale, plan.ground)
	budget := int(profile.value("maximum-axes"))
	if len(plan.roots) >= budget {
		return spaceZero, errScaffoldBudget
	}
	for _, axis := range plan.roots {
		if !validPlantAxis(axis) {
			return spaceZero, fmt.Errorf("manufacture: invalid exposed root axis")
		}
	}
	if err := profile.roots(plan, from, scale); err != nil {
		return spaceZero, err
	}
	plan.burls = profile.burls(plan.axes, from)
	budget -= len(plan.burls)
	if len(plan.roots) >= budget {
		return spaceZero, errScaffoldBudget
	}
	for _, axis := range slices.Concat(plan.axes, plan.burls) {
		if !validPlantAxis(axis) {
			return spaceZero, fmt.Errorf("manufacture: invalid plant stem axis")
		}
	}
	return budget, nil
}

// branched is a plan with its branches grown from its stems, as many as
// the budget leaves after its roots, each order's children by the
// profile.
func (profile Profile) branched(plan Plan, budget int, scale float64) (
	Plan, error) {
	axes, tips, err := branching.Expand(plan.axes, budget-len(plan.roots),
		func(axis plantAxis, _ int) (int, error) {
			if axis.order >= profile.Orders {
				return 0, nil
			}
			return profile.Children, nil
		},
		func(axis plantAxis, index, child int) (plantAxis, error) {
			next, err := profile.child(axis, index, child, scale)
			if err != nil {
				return plantAxis{}, err
			}
			if !validPlantAxis(next) {
				return plantAxis{}, fmt.Errorf("manufacture: invalid plant branch axis")
			}
			return next, nil
		})
	if errors.Is(err, branching.ErrBudget) {
		return Plan{}, errScaffoldBudget
	}
	if err != nil {
		return Plan{}, err
	}
	plan.axes, plan.tips = axes, tips
	return plan, nil
}

// validPlantAxis refuses nonfinite or degenerate derived geometry before it
// reaches the mesh builder. Root tips may legitimately taper to zero.
func validPlantAxis(axis plantAxis) bool {
	for _, value := range []float64{axis.root.X, axis.root.Y, axis.root.Z,
		axis.end.X, axis.end.Y, axis.end.Z, axis.tip} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return positive(axis.radius) && axis.tip >= 0 && positive(axis.end.Sub(axis.root).Len())
}

// roots gives multi-stem shrubs their own bases instead of scaled tree
// trunks. Each stem's foot goes down to the lowest ground about it, so on
// a slope its downhill side stands in the ground, not over it; its top
// stays where flat ground would put it.
func (profile Profile) roots(plan *Plan, from branching.Seed, scale float64) error {
	if profile.Stems > int(profile.value("maximum-axes")) {
		return fmt.Errorf("manufacture: excessive plant stem count")
	}
	lean := profile.leaning(from, scale)
	for index := range profile.Stems {
		angle := fullTurn * float64(index) / float64(profile.Stems)
		sine, cosine := math.Sincos(angle)
		radius := scale * profile.Slenderness
		root := maths.V(profile.StemSpread*cosine, spaceZero,
			profile.StemSpread*sine)
		bend := scale * profile.value("root-lean") * from.Swing(picking, index, spaceOne)
		end := root.Add(maths.V(bend*cosine, scale*profile.Trunk, bend*sine)).
			Add(lean)
		root.Y = math.Min(spaceZero, plan.ground.lowestAbout(root, radius))
		plan.axes = append(plan.axes, plantAxis{root: root, end: end,
			radius: radius, tip: radius * profile.Taper, seed: from.Sprout(index, spaceZero)})
	}
	return nil
}

// child retains local branch planes and gives a leader a different contraction.
func (profile Profile) child(parent plantAxis, index, child int,
	scale float64,
) (plantAxis, error) {
	from := parent.seed.Sprout(index, child)
	run := parent.end.Sub(parent.root)
	length := run.Len() * profile.Contraction
	if parent.order == spaceZero {
		length = scale * profile.Reach
	}
	angle := profile.Fork * maths.Degree
	if profile.Leader && child == spaceZero {
		angle *= profile.value("leader-angle-share")
		length *= profile.LeaderGain
	}
	length *= spaceOne + profile.value("length-variation")*from.Swing(growing, index, child)
	turn := fullTurn*float64(child)/float64(profile.Children) +
		profile.Twist*maths.Degree*from.Swing(growing, child, spaceOne)
	sinTurn, cosTurn := math.Sincos(turn)
	sinAngle, cosAngle := math.Sincos(angle)
	local := maths.V(sinAngle*cosTurn, cosAngle, -sinAngle*sinTurn)
	orientation := maths.Upright(run)
	direction := orientation.Out(local)
	direction = profile.arched(direction.Scale(spaceOne-profile.Upward).
		Add(maths.YAxis.Scale(profile.Upward)).Unit(), parent.order+spaceOne)
	radius := profile.childRadius(parent, length)
	if !positive(radius) || !positive(length) {
		return plantAxis{}, fmt.Errorf("manufacture: invalid contracted plant axis")
	}
	inset := direction.Scale(radius * profile.value("branch-inset"))
	base := profile.forkPoint(parent, child)
	root := base.Sub(inset)
	return plantAxis{root: root, end: base.Add(direction.Scale(length)),
		radius: radius, tip: radius * profile.Taper,
		order: parent.order + spaceOne, seed: from}, nil
}
