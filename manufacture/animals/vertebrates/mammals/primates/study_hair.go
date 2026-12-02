package primates

import (
	"github.com/janearc/slayer/materials/fibre"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/thing"
)

// hairStyle gives the study populations independent materials and draws.
func (study Study) hairStyle(seed uint64) (HumanHair, error) {
	var style HumanHair
	if !study.BareScalp {
		material, err := study.scalpMaterial()
		if err != nil {
			return HumanHair{}, err
		}
		style.Scalp = study.scalpHair(seed, material)
	}
	if study.BodyHair {
		body, err := studyBodyHair(seed)
		if err != nil {
			return HumanHair{}, err
		}
		style.Body = body
	}
	if study.FacialHair {
		style.Eyebrows, style.Eyelashes = studyBrowsAndLashes(seed)
	}
	if study.VellusHair {
		style.Vellus = studyVellus(seed)
	}
	return style, nil
}

// scalpHair is the study's scalp: the short groom, or the medium parted
// one with the crown, the field and the wisps its fields choose.
func (study Study) scalpHair(seed uint64, material *thing.Material) *ScalpHair {
	scalp := &ScalpHair{
		Seed: seed, Length: longestStudyStrand, Material: material,
		Line: Hairline{FrontRise: .003, TempleRecession: .005, Peak: .0015, Asymmetry: .002},
		Part: -.018, Curl: .22,
	}
	if !study.MediumScalp {
		return scalp
	}
	scalp.Style = PartedMedium
	scalp.Length = 0
	scalp.Curl = .39
	scalp.MediumSweep = .94
	scalp.CrownLift = study.CrownLift
	scalp.ScalpField = study.ScalpField
	if study.FieldWisps {
		scalp.FieldWisps = &ScalpWispShape{BlendPart: true}
	}
	return scalp
}

// studyBodyHair is the forearm and shin hair of the body-hair study.
func studyBodyHair(seed uint64) (*BodyHair, error) {
	model, err := fibre.New(fibre.Optics{
		Index: 1.55, Absorption: maths.RGB(.50, .87, 1.33),
		Longitudinal: .36, Azimuthal: .43, Cuticle: .04,
	})
	if err != nil {
		return nil, err
	}
	return &BodyHair{
		Seed:    noise.Mix(seed ^ 0x626f64792d686169),
		Density: 65_000, Length: .014, Radius: .000071,
		Regions:  BodyHairRegions{Arms: .80, Legs: .70},
		Material: &thing.Material{Name: "forearm and shin fibres", Fibre: model},
	}, nil
}

// studyBrowsAndLashes are the eyebrows and the eyelashes of the facial-hair
// study.
func studyBrowsAndLashes(seed uint64) (*Eyebrows, *Eyelashes) {
	brows := &Eyebrows{
		Seed:  noise.Mix(seed ^ 0x65796562726f7773),
		Left:  BrowShape{Rise: .00048, Fullness: 1.04},
		Right: BrowShape{Arch: -.00055, Fullness: .96},
		Material: &thing.Material{
			Name: "brown eyebrow hair", Colour: maths.RGB(.044, .025, .016),
			Gloss: .10, Index: 1.54, Satin: .52,
		},
	}
	lashes := &Eyelashes{
		Seed:  noise.Mix(seed ^ 0x6579656c61736865),
		Upper: &LashLine{Curl: .43},
		Lower: &LashLine{Curl: .25},
		Material: &thing.Material{
			Name: "dark eyelash hair", Colour: maths.RGB(.023, .013, .009),
			Gloss: .16, Index: 1.54, Satin: .47,
		},
	}
	return brows, lashes
}

// studyVellus is the fine pale hair of the vellus study.
func studyVellus(seed uint64) *VellusHair {
	return &VellusHair{
		Seed:    noise.Mix(seed ^ 0x76656c6c75736872),
		Density: 150_000, Length: .0026, Radius: .000016,
		Regions: VellusRegions{Cheeks: .94, Fingers: .81, Toes: .74},
		Material: &thing.Material{
			Name: "light fine skin hair", Colour: maths.RGB(.32, .218, .147),
			Gloss: .15, Index: 1.54, Satin: .47,
		},
	}
}

// scalpMaterial is the material of the study's scalp hair: a plain dark
// one for the short groom, and fibres for the male and the fibre studies.
func (study Study) scalpMaterial() (*thing.Material, error) {
	if !study.Male && !study.FibreScalp {
		return &thing.Material{
			Name: "short scalp hair", Colour: maths.RGB(.044, .025, .018),
			Gloss: .11, Index: 1.54, Satin: .57,
		}, nil
	}
	model, err := fibre.New(fibre.Optics{
		Index: 1.55, Absorption: maths.RGB(.72, 1.19, 1.77),
		Longitudinal: .30, Azimuthal: .35, Cuticle: .04,
	})
	if err != nil {
		return nil, err
	}
	return &thing.Material{Name: "short scalp fibres", Fibre: model}, nil
}
