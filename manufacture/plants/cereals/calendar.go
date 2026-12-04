package cereals

import (
	"fmt"
	"time"
)

// A cereal's year turns on the days its calendar says: tilled to bare
// ground, sown, up as seedlings, knee-high, in full green leaf, tasselled
// with ears, ripe and drying, and cut to stubble that stands till it is
// tilled again the next spring.

// the stages a field can be drawn in, by the day of the year
const (
	// Bare is ground tilled and sown, before the seedlings are up.
	Bare = "bare"
	// Seedling is a plant of a few leaves, newly up.
	Seedling = "seedling"
	// KneeHigh is a plant of half its leaves, as high as a knee.
	KneeHigh = "knee-high"
	// Green is a plant in full green leaf, not yet tasselled.
	Green = "green"
	// Tasselled is a plant at its height, tasselled, its ears silked.
	Tasselled = "tasselled"
	// Ripe is a plant ripe and drying, gold and brown, its ears hanging.
	Ripe = "ripe"
	// Stubble is the field cut: short stalks in rows.
	Stubble = "stubble"
)

// the marks of a calendar, in the order they fall in a year
const (
	markTilled = iota
	markSown
	markEmerged
	markKneeHigh
	markGreen
	markTasselled
	markRipe
	markHarvested
	marks
)

// the arithmetic of days
const (
	// dayLayout is how a calendar writes a day: month and day, the time
	// package's reference day written that way. Defined.
	dayLayout = "01-02"
	// commonYear is a year of 365 days that days of the year are counted
	// in, so the same day is the same number every year. Defined.
	commonYear = 2001
)

// Calendar is the days a cereal's year turns on, each written month-day,
// "05-01", and each after the one before it in one year.
type Calendar struct {
	Tilled    string `yaml:"tilled"`
	Sown      string `yaml:"sown"`
	Emerged   string `yaml:"emerged"`
	KneeHigh  string `yaml:"knee-high"`
	Green     string `yaml:"green"`
	Tasselled string `yaml:"tasselled"`
	Ripe      string `yaml:"ripe"`
	Harvested string `yaml:"harvested"`
}

// Growth is how far a field has grown on a day: its stage, the share of
// the way from coming up to tasselling, the share of the tasselled days
// gone, and the share of the drying, each nought to one.
type Growth struct {
	Stage                    string
	Grown, Flowered, Ripened float64
}

// days is the calendar as days of the year, refused where a mark is not
// a day written month-day or falls on or before the one before it.
func (calendar Calendar) days() ([marks]int, error) {
	var made [marks]int
	written := [marks]string{calendar.Tilled, calendar.Sown,
		calendar.Emerged, calendar.KneeHigh, calendar.Green,
		calendar.Tasselled, calendar.Ripe, calendar.Harvested}
	for mark, day := range written {
		read, err := time.Parse(dayLayout, day)
		if err != nil {
			return made, fmt.Errorf("the calendar's day %q is not a day "+
				"written month-day", day)
		}
		made[mark] = DayOfYear(read.Month(), read.Day())
		if mark > markTilled && made[mark] <= made[mark-1] {
			return made, fmt.Errorf("the calendar's %q falls on or before "+
				"%q; its days fall in order in one year", day,
				written[mark-1])
		}
	}
	return made, nil
}

// DayOfYear is the number of a day in a year of 365 days, the first of
// January one. The twenty-ninth of February is the first of March.
func DayOfYear(month time.Month, day int) int {
	return time.Date(commonYear, month, day, 0, 0, 0, 0, time.UTC).YearDay()
}

// On is how far a field of a profile read from a book has grown on a day
// of the year: stubble from its harvest till it is tilled, bare till its
// seedlings are up, then growing, tasselled, and ripe and drying.
func (profile Profile) On(month time.Month, day int) Growth {
	today, days := DayOfYear(month, day), profile.days
	switch {
	case today < days[markTilled] || today >= days[markHarvested]:
		return Growth{Stage: Stubble, Grown: whole, Flowered: whole,
			Ripened: whole}
	case today < days[markEmerged]:
		return Growth{Stage: Bare}
	case today < days[markTasselled]:
		return Growth{Stage: profile.growing(today),
			Grown: share(days[markEmerged], days[markTasselled], today)}
	case today < days[markRipe]:
		return Growth{Stage: Tasselled, Grown: whole,
			Flowered: share(days[markTasselled], days[markRipe], today)}
	}
	return Growth{Stage: Ripe, Grown: whole, Flowered: whole,
		Ripened: share(days[markRipe], days[markHarvested], today)}
}

// growing is the stage of a plant come up and not yet tasselled.
func (profile Profile) growing(today int) string {
	switch {
	case today < profile.days[markKneeHigh]:
		return Seedling
	case today < profile.days[markGreen]:
		return KneeHigh
	}
	return Green
}

// share is how far a day is from one day to a later one, nought to one.
func share(from, until, today int) float64 {
	return float64(today-from) / float64(until-from)
}
