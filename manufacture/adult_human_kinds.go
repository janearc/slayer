package manufacture

import (
	"fmt"
	"time"

	"github.com/janearc/slayer/bioforms/ocular"
	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/mammals/primates"
	"github.com/janearc/slayer/maths"
)

// The adult human is built by the primates package. This file holds what
// the kind table keeps of it: a row for each study, and for each row the
// few lines that call the package and wrap what it makes as a good.

// adultHumanStudy is the row of a studio study of the reference adult.
type adultHumanStudy struct{ study primates.Study }

// owner is the package that builds the adult human.
func (adultHumanStudy) owner() string { return packagePath[primates.Human]() }

// HumanReference returns the editable anatomy of a native adult study.
func HumanReference(row Kind) (primates.HumanSpec, error) {
	study, ok := row.how.(adultHumanStudy)
	if !ok {
		return primates.HumanSpec{}, fmt.Errorf("human controls require a native adult human kind")
	}
	return study.study.Reference(), nil
}

// WithHumanSpec keeps the study's grooming and pose while replacing its anatomy.
func WithHumanSpec(row Kind, spec primates.HumanSpec) (Kind, error) {
	study, ok := row.how.(adultHumanStudy)
	if !ok {
		return Kind{}, fmt.Errorf("human controls require a native adult human kind")
	}
	if err := spec.Validate(); err != nil {
		return Kind{}, err
	}
	study.study.Spec = &spec
	row.how = study
	return row, nil
}

// bareStudy is the study with no scalp hair, which the iris and chest
// studies stand on, and take their extent from.
var bareStudy = adultHumanStudy{primates.Study{BareScalp: true}}

// humanMade wraps what the package made as a good, keeping the pose.
func humanMade(made primates.Made, err error) (good, error) {
	if err != nil {
		return good{}, err
	}
	return good{native: made.Things, humanPose: made.Pose}, nil
}

// made is the study with the eyes' own gaze.
func (row adultHumanStudy) made(from seed) (good, error) {
	return row.withGaze(from, primates.Gaze{})
}

// withGaze is the study with the eyes looking where the gaze says.
func (row adultHumanStudy) withGaze(from seed, gaze primates.Gaze) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	return humanMade(row.study.Make(from.number, gaze))
}

// extent is the box the package gives the study.
func (row adultHumanStudy) extent(from seed) (maths.Box, error) {
	return row.study.Extent(from.number)
}

// poseRig lets a pose clip drive the study's skeleton.
func (row adultHumanStudy) poseRig(from seed) (poseRig, error) {
	rig, err := row.study.Rig(from.number)
	if err != nil {
		return poseRig{}, err
	}
	return poseRig{
		bones: rig.Bones,
		pose: func(key skeleton.Pose) (good, skeleton.BoneFrames, error) {
			made, frames, err := rig.Pose(key)
			posed, err := humanMade(made, err)
			return posed, frames, err
		},
	}, nil
}

// adultHumanReachClip is the row of the studio reach, held and returned.
type adultHumanReachClip struct{}

// owner is the package that builds the adult human.
func (adultHumanReachClip) owner() string { return packagePath[primates.Human]() }

// made is the neutral study, at rest.
func (adultHumanReachClip) made(from seed) (good, error) {
	return (adultHumanStudy{}).made(from)
}

// extent is the box the package gives the clip.
func (adultHumanReachClip) extent(seed) (maths.Box, error) {
	return primates.ReachExtent(), nil
}

// prepareDeformation is the clip in the quick representation, as a function
// from a time into it to the things at that time.
func (adultHumanReachClip) prepareDeformation(from seed, detail string) (func(time.Duration) (good, error), error) {
	if detail != "quick" {
		return nil, fmt.Errorf("adult human reach: unsupported complexity %q", detail)
	}
	frame, err := primates.ReachClip(from.number)
	if err != nil {
		return nil, err
	}
	return func(at time.Duration) (good, error) {
		return humanMade(frame(at))
	}, nil
}

// adultIrisStudy is the row of the adult with irises of one colour.
type adultIrisStudy struct{ colour ocular.Colour }

// owner is the package that builds the adult human.
func (adultIrisStudy) owner() string { return packagePath[primates.Human]() }

// extent is the bare study's.
func (row adultIrisStudy) extent(from seed) (maths.Box, error) {
	return bareStudy.extent(from)
}

// made is the bare study with the colour's eyes.
func (row adultIrisStudy) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	gaze, err := primates.IrisGaze(row.colour, from.number)
	if err != nil {
		return good{}, err
	}
	return bareStudy.withGaze(from, gaze)
}

// nativeChestStudy is the row of the adult skin with a chest form.
type nativeChestStudy struct{ study primates.ChestStudy }

// owner is the package that builds the adult human.
func (nativeChestStudy) owner() string { return packagePath[primates.Human]() }

// extent is the box the package gives the posed skin.
func (row nativeChestStudy) extent(from seed) (maths.Box, error) {
	return row.study.Extent(from.number)
}

// made is the skin alone.
func (row nativeChestStudy) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	skin, err := row.study.Skin(from.number)
	if err != nil {
		return good{}, err
	}
	return good{native: skin}, nil
}

// chestMaterialStudy is the row of the adult skin with a pigment study.
type chestMaterialStudy struct{ study primates.ChestStudy }

// owner is the package that builds the adult human.
func (chestMaterialStudy) owner() string { return packagePath[primates.Human]() }

// extent is the bare study's: the same anatomy, with its allowance for the
// scalp groom, which is conservative for this bare mesh.
func (row chestMaterialStudy) extent(from seed) (maths.Box, error) {
	return bareStudy.extent(from)
}

// made is the skin alone.
func (row chestMaterialStudy) made(from seed) (good, error) {
	return (nativeChestStudy{row.study}).made(from)
}

// adultHumanRows are the kinds of the adult human: the studio studies, the
// irises, and the chest studies of form and of pigment.
func adultHumanRows() map[string]maker {
	rows := map[string]maker{
		"adult-human-neutral":      adultHumanStudy{},
		"adult-human-reach-clip":   adultHumanReachClip{},
		"adult-human-reaching":     studyRow(primates.Study{Reaching: true}),
		"adult-human-male-study":   studyRow(primates.Study{Male: true}),
		"adult-human-wider-stance": studyRow(primates.Study{BareScalp: true, WiderStance: true}),
		"adult-human-iris-brown":   adultIrisStudy{colour: ocular.Brown},
		"adult-human-iris-hazel":   adultIrisStudy{colour: ocular.Hazel},
		"adult-human-iris-blue":    adultIrisStudy{colour: ocular.Blue},
	}
	for name, one := range adultHumanSkinRows() {
		rows[name] = one
	}
	for name, one := range adultHumanHairRows() {
		rows[name] = one
	}
	for name, form := range primates.ChestForms() {
		rows[name] = nativeChestStudy{form}
	}
	for name, material := range primates.ChestMaterials() {
		rows[name] = chestMaterialStudy{material}
	}
	return rows
}

// studyRow is the row of a study.
func studyRow(one primates.Study) adultHumanStudy { return adultHumanStudy{one} }

// adultHumanSkinRows are the studies of marks, scars, thin skin and ears,
// each on a bare scalp.
func adultHumanSkinRows() map[string]adultHumanStudy {
	marked := primates.Study{BareScalp: true, SkinMarks: true}
	scarred, thin, eared := marked, marked, marked
	scarred.ScarRake = true
	thin.ThinSkin = true
	eared.Auricles = true
	both := thin
	both.Auricles = true
	return map[string]adultHumanStudy{
		"adult-human-details":           studyRow(marked),
		"adult-human-cheek-scar":        studyRow(scarred),
		"adult-human-thin-skin":         studyRow(thin),
		"adult-human-auricle":           studyRow(eared),
		"adult-human-auricle-thin-skin": studyRow(both),
	}
}

// adultHumanHairRows are the studies of the scalp groom and of the hair
// on the body and the face.
func adultHumanHairRows() map[string]adultHumanStudy {
	fibre := primates.Study{FibreScalp: true}
	medium := primates.Study{FibreScalp: true, MediumScalp: true}
	layered, field, wisps := medium, medium, medium
	layered.CrownLift = .9
	field.ScalpField = true
	wisps.ScalpField, wisps.FieldWisps = true, true
	return map[string]adultHumanStudy{
		"adult-human-groom-fibre":              studyRow(fibre),
		"adult-human-groom-medium":             studyRow(medium),
		"adult-human-groom-medium-layered":     studyRow(layered),
		"adult-human-groom-medium-field":       studyRow(field),
		"adult-human-groom-medium-field-wisps": studyRow(wisps),
		"adult-human-body-hair":                studyRow(primates.Study{BareScalp: true, BodyHair: true}),
		"adult-human-facial-hair": studyRow(primates.Study{BareScalp: true, SkinMarks: true,
			FacialHair: true}),
		"adult-human-vellus-study": studyRow(primates.Study{BareScalp: true, SkinMarks: true,
			VellusHair: true}),
	}
}
