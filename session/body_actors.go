package session

import (
	"fmt"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
	"github.com/janearc/slayer/set"
)

// attachedActorsWorld selects the world-half route only when every
// placement belongs to a world body. Ordinary space sets keep their route.
func attachedActorsWorld(read set.Set) bool {
	actors := read.Things()
	_, world := read.World()
	_, ground := read.Ground()
	_, planet := read.Planet()
	_, air := read.GroundlessAir()
	if len(actors) == 0 || !world || ground || planet || air || !read.InSpace() || len(read.Stands()) > 0 {
		return false
	}
	for _, actor := range actors {
		if actor.Body() == "" {
			return false
		}
	}
	return true
}

func refuseAttachedActors(read set.Set, given asked) error {
	for _, actor := range read.Things() {
		if actor.Body() == "" {
			continue
		}
		switch {
		case !attachedActorsWorld(read):
			return fmt.Errorf("%s: thing %s: body attachment requires a space world with only body-attached things and no stands", given.set, actor.Name())
		case given.onGPU:
			return fmt.Errorf("%s: thing %s: body attachment currently requires the CPU renderer", given.set, actor.Name())
		case given.cameraPath || read.Light() != "none" || len(read.FlatAir()) != 0:
			return fmt.Errorf("%s: thing %s: body attachment requires a fixed camera and authored world lighting", given.set, actor.Name())
		}
		return nil
	}
	return nil
}

func (making *staging) attachBodyActors(read set.Set, world set.World, framed bool) error {
	if !attachedActorsWorld(read) {
		return nil
	}
	if err := making.groundless(read); err != nil {
		return err
	}
	scale := 1 / world.Unit()
	if scale <= 0 || math.IsInf(scale, 0) {
		return fmt.Errorf("body attachment has invalid metre-to-world scale")
	}
	if framed {
		reference, err := bodyActorRayReference(scale)
		if err != nil {
			return err
		}
		making.world.RayOriginReference = reference
	}
	making.have, making.recipes = stock{}, read
	for _, actor := range read.Things() {
		if err := making.attachBodyActor(actor, world, scale); err != nil {
			return fmt.Errorf("thing %s: %w", actor.Name(), err)
		}
	}
	making.given.authoredOrigins = making.places
	return nil
}

// A kilometre expressed in world units calibrates the base lift near the
// eye. The hit magnitude still contributes independently at far objects.
func bodyActorRayReference(scale float64) (thing.RayOriginReference, error) {
	const localRayReferenceMetres = 1000
	return thing.NewRayOriginReference(measure.Metres(localRayReferenceMetres * scale))
}

func (making *staging) attachBodyActor(actor set.Thing, world set.World, scale float64) error {
	recipe, has := making.recipes.Recipe(actor.Recipe())
	city := actor.IsAttachmentCity()
	animal := has && recipe.IsAnimal() && !recipe.HasPoseClip()
	if !city && !animal {
		return fmt.Errorf("body attachment requires a static animal recipe or direct clustered city kind")
	}
	centre, err := world.AttachmentBodyCentre(actor.Body())
	if err != nil {
		return err
	}
	local := afloatAt(actor)
	if surface, has := actor.SurfaceFrame(); has {
		local.Orientation = surface.Orientation().Then(local.Orientation)
	}
	at := local.Within(maths.Subspace{Origin: centre.Add(making.worldShift), Scale: scale})
	if math.IsNaN(at.Origin.Len()) || math.IsInf(at.Origin.Len(), 0) {
		return fmt.Errorf("body attachment has a non-finite placement")
	}
	one, err := making.stockedCraft(actor)
	if err != nil {
		return err
	}
	if one.deform != nil {
		return fmt.Errorf("deforming geometry cannot use body attachment")
	}
	start := len(making.world.Things)
	if err := making.add(one, actor.Kind(), at, actor.Seed(), false); err != nil {
		return err
	}
	making.places[actor.Name()] = at.Origin
	making.recordThingAuthor(start, actor.Name())
	return nil
}
