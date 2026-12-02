package primates

import (
	"math"

	"github.com/janearc/slayer/bioforms/hair"
	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/materials/tissue"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// Study is one authored studio study of the reference adult: the pose, the
// skin, the ears and the hair its fields choose. A scene seed selects hair
// and pigment on the rest skin.
type Study struct {
	Male, Reaching, BareScalp bool
	WiderStance               bool
	FibreScalp, BodyHair      bool
	FacialHair, VellusHair    bool
	MediumScalp, SkinMarks    bool
	ScarRake                  bool
	ThinSkin, Auricles        bool
	CrownLift                 float64
	ScalpField                bool
	FieldWisps                bool
	// Spec, when set, is the anatomy the study stands on in place of the
	// reference adult.
	Spec *HumanSpec
}

// Made is what a study makes: its things, and the pose they stand in.
type Made struct {
	Things []thing.Thing
	Pose   *HumanPose
}

// Rig is a study's rest skeleton and a way to pose it: from a pose of the
// bones it makes the things, and the frames the bones stand in.
type Rig struct {
	Bones *skeleton.Skeleton
	Pose  func(skeleton.Pose) (Made, skeleton.BoneFrames, error)
}

// posedStudy is a body and the pose a study puts it in.
type posedStudy struct {
	body *Human
	pose *HumanPose
}

// Constants of the studio studies.
const (
	// longestStudyStrand is the longest strand of the short scalp groom, in metres.
	longestStudyStrand = .058
	// strandClearance is the allowance for a shaft's radius and the
	// sampled clearance of the scalp, in metres.
	strandClearance = .0005
	// mediumScalpReach is the allowance for the medium parted groom, in metres.
	mediumScalpReach = .32
	// stanceAbduction is how far a wider stance turns each thigh out, in radians.
	stanceAbduction = math.Pi / 36
)

// maleSkinTone is the skin tone of the male study.
var maleSkinTone = SkinTone{
	Melanin:   .57,
	Vascular:  .49,
	Undertone: Chroma{Gold: .16, Olive: .10},
}

// Reference is the editable anatomy of the study: the adult it begins with,
// or the anatomy that replaced it.
func (study Study) Reference() HumanSpec {
	if study.Spec != nil {
		return *study.Spec
	}
	spec := AdultHuman()
	if study.Male {
		spec = AdultMaleHuman().WithSkinTone(maleSkinTone)
	}
	if study.Auricles {
		spec = spec.WithAuricles(AuricleForm{Asymmetry: .025})
	}
	return spec
}

// spec is the adult the study begins with, before its seed is put in.
func (study Study) spec(seed uint64) (HumanSpec, error) {
	spec := study.Reference()
	if study.SkinMarks {
		marks, err := SkinMarks(seed, study.ScarRake)
		if err != nil {
			return spec, err
		}
		spec = spec.WithPaint(marks)
	}
	if study.ThinSkin {
		profile, err := thinSkinProfile(study.Auricles)
		if err != nil {
			return spec, err
		}
		spec = spec.WithSkinTransmission(profile)
	}
	return spec, nil
}

// thinSkinProfile is the study's illustrative layers, in metres. The
// shorter auricle cutoff applies across the thinner pinna walls.
func thinSkinProfile(auricles bool) (thing.ThinTissue, error) {
	outer := tissue.Layer{Thickness: .001, Absorption: maths.RGB(85, 145, 220),
		Backscatter: maths.RGB(230, 300, 390)}
	inner := tissue.Layer{Thickness: .020, Absorption: maths.RGB(30, 65, 110),
		Backscatter: maths.RGB(130, 205, 290)}
	if auricles {
		inner.Thickness = .007
	}
	return thing.NewThinTissue([]tissue.Layer{outer, inner, outer}, .20)
}

// body is the study's adult at rest.
func (study Study) body(seed uint64) (*Human, error) {
	spec, err := study.spec(seed)
	if err != nil {
		return nil, err
	}
	return NewHuman(spec.WithSkinMottleSeed(seed).
		WithSkinDiffusion(AdultSkinDiffusion()))
}

// ReachPose is the studio reach: the thorax and head turn, and the left
// arm lifts and bends.
func ReachPose() skeleton.Pose {
	return skeleton.Pose{}.With("thorax", skeleton.NewTurn(maths.YAxis, .14)).
		With("head", skeleton.NewTurn(maths.YAxis, -.10)).
		With("left-clavicle", skeleton.NewTurn(maths.ZAxis, .10)).
		With("left-upper-arm", skeleton.NewTurn(maths.ZAxis, .40)).
		With("left-forearm", skeleton.NewTurn(maths.XAxis, -.25))
}

// posed is the study's adult in the study's pose.
func (study Study) posed(seed uint64) (posedStudy, error) {
	body, err := study.body(seed)
	if err != nil {
		return posedStudy{}, err
	}
	var pose skeleton.Pose
	if study.Reaching {
		pose = ReachPose()
	}
	if study.WiderStance {
		pose = pose.With("left-thigh", skeleton.NewTurn(maths.ZAxis, stanceAbduction)).
			With("right-thigh", skeleton.NewTurn(maths.ZAxis, -stanceAbduction))
	}
	posed, err := body.Pose(pose)
	return posedStudy{body: body, pose: posed}, err
}

// Make is the study from a scene seed, its eyes looking where the gaze
// says. A zero gaze is the eyes' own.
func (study Study) Make(seed uint64, gaze Gaze) (Made, error) {
	posed, err := study.posed(seed)
	if err != nil {
		return Made{}, err
	}
	groom, err := study.groom(posed.body, seed)
	if err != nil {
		return Made{}, err
	}
	return Frame(posed.pose, gaze, groom)
}

// Rig is the study's skeleton and a pose function over it, from a scene
// seed. The groom is made once, and follows each pose.
func (study Study) Rig(seed uint64) (Rig, error) {
	body, err := study.body(seed)
	if err != nil {
		return Rig{}, err
	}
	groom, err := study.groom(body, seed)
	if err != nil {
		return Rig{}, err
	}
	return Rig{
		Bones: body.RestSkeleton(),
		Pose: func(key skeleton.Pose) (Made, skeleton.BoneFrames, error) {
			pose, err := body.Pose(key)
			if err != nil {
				return Made{}, nil, err
			}
			made, err := Frame(pose, Gaze{}, groom)
			return made, pose, err
		},
	}, nil
}

// groom is the study's hair on the body, or none when it has none.
func (study Study) groom(body *Human, seed uint64) (*hair.Groom, error) {
	style, err := study.hairStyle(seed)
	if err != nil || style == (HumanHair{}) {
		return nil, err
	}
	return body.Groom(style)
}

// Extent is the box that holds the study at its pose, with room for the
// strands of its groom.
func (study Study) Extent(seed uint64) (maths.Box, error) {
	posed, err := study.posed(seed)
	if err != nil {
		return maths.Box{}, err
	}
	points := posed.pose.Points()
	bounds := geometry.GrowBox(maths.Box{Min: points[0], Max: points[0]}, points[1:])
	reach := longestStudyStrand + strandClearance
	if study.MediumScalp {
		reach = mediumScalpReach
	}
	margin := maths.V(reach, reach, reach)
	return maths.Box{Min: bounds.Min.Sub(margin), Max: bounds.Max.Add(margin)}, nil
}
