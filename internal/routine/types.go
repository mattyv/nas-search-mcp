package routine

// Times are Unix milliseconds. Duration is an interval in milliseconds.
type State struct {
	Revision int64
	Current  *Activity
	Queue    []Plan
	Now      int64
}

type Activity struct {
	Plan    Plan
	Actor   string
	Started int64
	Ends    int64
}

type Plan struct {
	Name     string
	Duration int64
	Deadline int64
	Untimed  bool `json:",omitempty"`
}

type Command struct {
	ID, Actor, Device, Choice string
	Expected                  int64
	Plan                      Plan
}

type Result struct {
	AppliedRevision int64
	Status          string
	State           State
}
