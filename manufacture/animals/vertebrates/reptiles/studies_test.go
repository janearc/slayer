package reptiles

import "testing"

// TestCheckStudyChoosesWhatEachScaffoldOffers checks the study an empty
// name selects and a name each scaffold offers.
func TestCheckStudyChoosesWhatEachScaffoldOffers(t *testing.T) {
	for _, test := range []struct {
		scaffold, study, want string
	}{
		{"pliosaur", "", "baseline"}, {"pliosaur", "continuous", "continuous"},
		{"crocodylian", "", "study"}, {"crocodylian", "study", "study"},
		{"pterosaur", "", "composite"}, {"pterosaur", "soaring", "soaring"},
		{"pterosaur", "detailed-silver", "detailed-silver"},
	} {
		got, err := (Profile{Scaffold: test.scaffold}).CheckStudy(test.study)
		if err != nil || got != test.want {
			t.Errorf("%s %q: got %q, %v; want %q", test.scaffold, test.study, got, err, test.want)
		}
	}
}

// TestCheckStudyRefusals is the anti-test: a study another scaffold offers,
// a scaffold the book does not have, and a bank on a study that cannot
// bank are each refused, and none of them names a study.
func TestCheckStudyRefusals(t *testing.T) {
	for _, test := range []struct {
		profile Profile
		study   string
	}{
		{Profile{Scaffold: "pliosaur"}, "composite"},
		{Profile{Scaffold: "crocodylian"}, "baseline"},
		{Profile{Scaffold: "pterosaur"}, "continuous"},
		{Profile{Scaffold: "dragon"}, ""},
		{Profile{Scaffold: "pterosaur", Bank: .2}, "cage"},
		{Profile{Scaffold: "pterosaur", Bank: .2}, ""},
	} {
		if got, err := test.profile.CheckStudy(test.study); err == nil || got != "" {
			t.Errorf("%s %q bank %v accepted as %q", test.profile.Scaffold, test.study, test.profile.Bank, got)
		}
	}
	if _, err := (Profile{Scaffold: "pterosaur", Bank: .2}).CheckStudy("detailed"); err != nil {
		t.Errorf("a detailed study refused a bank: %v", err)
	}
}
