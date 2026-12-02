package primates

// The skin tones of the pigment studies: the melanin of each complexion.
const (
	lightComplexion  = .15 // picked: a light skin
	mediumComplexion = .47 // picked: a medium skin
	darkComplexion   = .85 // picked: a dark skin
	studyVascular    = .50 // picked: the blood colour under every complexion
)

// ChestMaterials are the studies of the areolar pigment, by the name each is
// made under: three complexions, each with a low-contrast, a high-contrast
// and a high-chroma areola and papilla.
func ChestMaterials() map[string]ChestStudy {
	complexions := [...]struct {
		name    string
		melanin float64
	}{{"light", lightComplexion}, {"medium", mediumComplexion}, {"dark", darkComplexion}}
	variants := areolarVariants()
	rows := make(map[string]ChestStudy, len(complexions)*len(variants))
	for _, complexion := range complexions {
		for _, variant := range variants {
			spec := AdultHuman().
				WithSkinTone(SkinTone{Melanin: complexion.melanin, Vascular: studyVascular}).
				WithAreolarTone(variant.tone)
			rows["adult-chest-"+complexion.name+"-"+variant.name] = ChestStudy{spec}
		}
	}
	return rows
}

// areolarVariant is a named areolar tone.
type areolarVariant struct {
	name string
	tone AreolarTone
}

// areolarVariants are the low-contrast, high-contrast and high-chroma
// areolar tones, as shifts from the skin around them.
func areolarVariants() []areolarVariant {
	low := AreolarTone{
		Left: AreolarSideTone{
			Areola:  PigmentShift{Melanin: -.62},
			Papilla: PigmentShift{Melanin: -.35},
		},
		Right: AreolarSideTone{
			Areola:  PigmentShift{Melanin: -.54},
			Papilla: PigmentShift{Melanin: -.27},
		},
	}
	high := AreolarTone{
		Left: AreolarSideTone{
			Areola:  PigmentShift{Melanin: .38},
			Papilla: PigmentShift{Melanin: .20},
		},
		Right: AreolarSideTone{
			Areola:  PigmentShift{Melanin: .48},
			Papilla: PigmentShift{Melanin: .28},
		},
	}
	chroma := high
	chroma.Left.Areola.Chroma = Chroma{Red: .58, Gold: -.32}
	chroma.Right.Areola.Chroma = Chroma{Red: .51, Gold: -.25}
	chroma.Left.Papilla.Chroma = Chroma{Red: .30, Gold: -.18}
	chroma.Right.Papilla.Chroma = Chroma{Red: .36, Gold: -.18}
	return []areolarVariant{{"low-contrast", low}, {"high-contrast", high}, {"high-chroma", chroma}}
}
