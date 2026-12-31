package policy

import (
	clock "github.com/mattyv/nas-search-mcp/generated/core/RoutineClock"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// TimerState holds Unix milliseconds and a snapshot of previously applied command IDs.
// Activity zero represents an idle timer with both timestamps zero.
type TimerState struct {
	Activity, Started, Ends, Revision int64
	Applied                           []int64
}

// Amount is the absolute deadline for start and a duration for extend.
// Cutoff is the next immovable deadline. Minima are the intervening step budgets.
type TimerCommand struct {
	Now, ID, Expected int64
	Kind              string
	Target, Amount    int64
	Confirmed         bool
	Cutoff            int64
	Minima            []int64
}

type TimerDecision struct {
	State  TimerState
	Status string
	Offer  int64
}

func ApplyTimer(state TimerState, command TimerCommand) TimerDecision {
	request, ok := command.request()
	if !ok {
		return TimerDecision{State: state, Status: "invalid"}
	}
	decision := clock.Companion_Default___.Apply(state.timer(), dafny.IntOfInt64(command.Now),
		dafny.IntOfInt64(command.ID), dafny.IntOfInt64(command.Expected), request,
		dafny.IntOfInt64(command.Cutoff), clockSequence(command.Minima))
	return TimerDecision{readTimer(decision.Dtor_state()), decision.Dtor_status().VerbatimString(false), decision.Dtor_offer().Int64()}
}

// Boundary between Go command fields and generated Dafny datatypes.
func (c TimerCommand) request() (clock.Request, bool) {
	switch c.Kind {
	case "start":
		return clock.Companion_Request_.Create_Start_(dafny.IntOfInt64(c.Target), dafny.IntOfInt64(c.Amount), c.Confirmed), true
	case "extend":
		return clock.Companion_Request_.Create_Extend_(dafny.IntOfInt64(c.Amount)), true
	default:
		return clock.Request{}, false
	}
}

func (s TimerState) timer() clock.Timer {
	return clock.Companion_Timer_.Create_Timer_(dafny.IntOfInt64(s.Activity), dafny.IntOfInt64(s.Started),
		dafny.IntOfInt64(s.Ends), dafny.IntOfInt64(s.Revision), clockSequence(s.Applied))
}

func clockSequence(values []int64) dafny.Sequence {
	items := make([]any, len(values))
	for i, value := range values {
		items[i] = dafny.IntOfInt64(value)
	}
	return dafny.SeqOf(items...)
}

func readTimer(t clock.Timer) TimerState {
	var ids []int64
	applied := t.Dtor_applied()
	for i := range applied.Cardinality() {
		ids = append(ids, applied.Select(i).(dafny.Int).Int64())
	}
	return TimerState{t.Dtor_activity().Int64(), t.Dtor_started().Int64(), t.Dtor_ends().Int64(), t.Dtor_revision().Int64(), ids}
}
