package primates

// ChestForms are the studies of the chest's form, by the name each is made
// under: a broad one, a long one and an asymmetric one, each a change to the
// reference adult's torso and breasts.
func ChestForms() map[string]ChestStudy {
	reference := AdultHuman()
	return map[string]ChestStudy{
		"adult-chest-study-broad":      {broadChest(reference)},
		"adult-chest-study-long":       {longChest(reference)},
		"adult-chest-study-asymmetric": {asymmetricChest(reference)},
	}
}

// broadChest is the reference with wide, projecting breasts of full upper
// poles.
func broadChest(reference HumanSpec) HumanSpec {
	broad := reference
	broad.Torso.Left.Width, broad.Torso.Right.Width = .098, .093
	broad.Torso.Left.Projection, broad.Torso.Right.Projection = .035, .032
	broad.Torso.Left.AreolaRadius, broad.Torso.Right.AreolaRadius = .015, .014
	broad.Breasts.Left = BreastSideForm{
		RootOutward: -.009, UpperFullness: .42, LowerFullness: -.31,
		LowerPoleLength: -.37, AreolaUp: .008,
	}
	broad.Breasts.Right = BreastSideForm{
		RootOutward: -.007, UpperFullness: .34, LowerFullness: -.26,
		LowerPoleLength: -.30, AreolaUp: .005,
	}
	return broad
}

// longChest is the reference with narrower, longer breasts of full lower
// poles, on an older and more compliant torso.
func longChest(reference HumanSpec) HumanSpec {
	long := reference
	long.Torso.Left.Width, long.Torso.Right.Width = .082, .085
	long.Torso.Left.Projection, long.Torso.Right.Projection = .070, .069
	long.Torso.Left.PapillaProjection, long.Torso.Right.PapillaProjection = .0035, .0033
	long.Torso.Compliance, long.Torso.AgeYears = .61, 50
	long.Breasts.Left = BreastSideForm{
		RootOutward: .006, UpperFullness: -.45, LowerFullness: .37,
		LowerPoleLength: .49, AreolaOutward: .003, AreolaUp: -.012,
		PapillaOutwardTilt: .10, PapillaUpTilt: -.08,
	}
	long.Breasts.Right = BreastSideForm{
		RootOutward: .005, UpperFullness: -.38, LowerFullness: .31,
		LowerPoleLength: .42, AreolaOutward: .002, AreolaUp: -.010,
		PapillaOutwardTilt: .08, PapillaUpTilt: -.07,
	}
	return long
}

// asymmetricChest is the reference with one projecting side and one flat
// side that has no areola.
func asymmetricChest(reference HumanSpec) HumanSpec {
	asymmetric := reference
	asymmetric.Torso.Left.Projection, asymmetric.Torso.Right.Projection = .066, 0
	asymmetric.Torso.Left.Width = .088
	asymmetric.Breasts.Left = BreastSideForm{
		RootOutward: .008, UpperFullness: .23, LowerFullness: .18,
		AreolaOutward: .008, PapillaOutwardTilt: .22,
	}
	asymmetric.Breasts.Right.WithoutAreola = true
	return asymmetric
}
