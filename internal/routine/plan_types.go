package routine

// Week and its slots use Hong Kong civil dates and minutes since midnight.
// Mask starts with Monday at bit zero. A dated rule with no template is a day off.
type Week struct {
	Revision     int64
	Templates    []Template
	Rules        []Rule
	Days         []Day
	HolidayCount int
	SchoolCount  int
}
type Template struct {
	Name  string
	Steps []Step
}
type Step struct {
	Name    string
	Minutes int
}
type Rule struct {
	Template     string
	Mask         int
	End          int
	SkipHolidays bool
	SkipSchool   bool
	Date         string
}
type Day struct {
	Date        string
	Holiday     string
	SchoolBreak string
	Steps       []Slot
}
type Slot struct {
	Name       string
	Start, End int
	Untimed    bool `json:",omitempty"`
}
type PlanChange struct {
	Event         CalendarEvent
	Expected      int64
	Actor, Action string
	Template      Template
	Rule          Rule
	Index         int
}

type Calendar struct {
	LastCheck     string
	Revision      int64
	Demo, Enabled bool
	Events, Saved []CalendarEvent
}

type CalendarEvent struct {
	Key, Title, Label         string
	Start, End                int64
	AllDay, Follow, Cancelled bool
}
