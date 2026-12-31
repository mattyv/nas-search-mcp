// Package RoutineClock
// Dafny module RoutineClock compiled into Go

package RoutineClock

import (
	os "os"

	m_Core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	m_RoutineSchedule "github.com/mattyv/nas-search-mcp/generated/core/RoutineSchedule"
	m__System "github.com/mattyv/nas-search-mcp/generated/core/System_"
	_dafny "github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

var _ = os.Args
var _ _dafny.Dummy__
var _ m__System.Dummy__
var _ m_Core.Dummy__
var _ m_RoutineSchedule.Dummy__

type Dummy__ struct{}

// Definition of class Default__
type Default__ struct {
	dummy byte
}

func New_Default___() *Default__ {
	_this := Default__{}

	return &_this
}

type CompanionStruct_Default___ struct {
}

var Companion_Default___ = CompanionStruct_Default___{}

func (_this *Default__) Equals(other *Default__) bool {
	return _this == other
}

func (_this *Default__) EqualsGeneric(x interface{}) bool {
	other, ok := x.(*Default__)
	return ok && _this.Equals(other)
}

func (*Default__) String() string {
	return "RoutineClock.Default__"
}
func (_this *Default__) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = &Default__{}

func (_static *CompanionStruct_Default___) RemainingMillis(now _dafny.Int, deadline _dafny.Int) _dafny.Int {
	if (now).Cmp(deadline) < 0 {
		return (deadline).Minus(now)
	} else {
		return _dafny.Zero
	}
}
func (_static *CompanionStruct_Default___) DisplayMinutes(remaining _dafny.Int) _dafny.Int {
	return (((remaining).Plus(Companion_Default___.MinuteMillis())).Minus(_dafny.One)).DivBy(Companion_Default___.MinuteMillis())
}
func (_static *CompanionStruct_Default___) CanReplace(running bool, confirmed bool) bool {
	return (!(running)) || (confirmed)
}
func (_static *CompanionStruct_Default___) MayStart(running bool, confirmed bool, expected _dafny.Int, current _dafny.Int) bool {
	return ((expected).Cmp(current) == 0) && (Companion_Default___.CanReplace(running, confirmed))
}
func (_static *CompanionStruct_Default___) OfflineAction(now _dafny.Int, deadline _dafny.Int, expected _dafny.Int, current _dafny.Int, running bool, confirmed bool, online bool) _dafny.Int {
	if (deadline).Cmp(now) <= 0 {
		return Companion_Default___.DiscardExpired()
	} else if !(online) {
		return Companion_Default___.WaitOffline()
	} else if ((expected).Sign() == -1) || (!(Companion_Default___.MayStart(running, confirmed, expected, current))) {
		return Companion_Default___.ReviewOffline()
	} else {
		return Companion_Default___.SendOffline()
	}
}
func (_static *CompanionStruct_Default___) InSlot(now _dafny.Int, start _dafny.Int, end _dafny.Int) bool {
	return (((start).Sign() != -1) && ((now).Cmp(start) >= 0)) && ((now).Cmp(end) < 0)
}
func (_static *CompanionStruct_Default___) ValidSlot(previousEnd _dafny.Int, start _dafny.Int, end _dafny.Int, until _dafny.Int) bool {
	return ((((previousEnd).Sign() != -1) && ((previousEnd).Cmp(start) <= 0)) && (Companion_Default___.InSlot(start, start, end))) && ((end).Cmp(until) <= 0)
}
func (_static *CompanionStruct_Default___) CacheTime(savedBoot _dafny.Int, boot _dafny.Int, received _dafny.Int, elapsed _dafny.Int, server _dafny.Int, wall _dafny.Int, until _dafny.Int) _dafny.Int {
	if (((((((savedBoot).Sign() == -1) || ((boot).Cmp(savedBoot) < 0)) || ((received).Sign() == -1)) || ((elapsed).Sign() == -1)) || ((server).Sign() == -1)) || ((until).Cmp(server) <= 0)) || ((until).Cmp(Companion_Default___.Highest()) > 0) {
		return _dafny.IntOfInt64(-1)
	} else {
		var _0_now _dafny.Int = (func() _dafny.Int {
			if (boot).Cmp(savedBoot) == 0 {
				return (server).Plus((elapsed).Minus(received))
			}
			return wall
		})()
		_ = _0_now
		if ((boot).Cmp(savedBoot) != 0) && (((_0_now).Minus(elapsed)).Cmp(server) < 0) {
			return _dafny.IntOfInt64(-1)
		} else if Companion_Default___.InSlot(_0_now, server, until) {
			return _0_now
		} else {
			return _dafny.IntOfInt64(-1)
		}
	}
}
func (_static *CompanionStruct_Default___) PauseMillis(now _dafny.Int, deadline _dafny.Int) _dafny.Int {
	return Companion_Default___.RemainingMillis(now, deadline)
}
func (_static *CompanionStruct_Default___) ResumeDeadline(now _dafny.Int, remaining _dafny.Int) _dafny.Int {
	if (((remaining).Sign() != 1) || ((now).Cmp(Companion_Default___.Lowest()) < 0)) || (((now).Plus(remaining)).Cmp(Companion_Default___.Highest()) > 0) {
		return now
	} else {
		return (now).Plus(remaining)
	}
}
func (_static *CompanionStruct_Default___) ExpiryAction(now _dafny.Int, deadline _dafny.Int, hasQueued bool) _dafny.Int {
	if (now).Cmp(deadline) < 0 {
		return Companion_Default___.NotDue()
	} else if hasQueued {
		return Companion_Default___.Advance()
	} else {
		return Companion_Default___.Complete()
	}
}
func (_static *CompanionStruct_Default___) ShouldChime(enabled bool, quiet bool, now _dafny.Int, deadline _dafny.Int) bool {
	return ((enabled) && (!(quiet))) && (((deadline).Cmp(now) <= 0) && ((now).Cmp((deadline).Plus(Companion_Default___.CompletionMillis())) < 0))
}
func (_static *CompanionStruct_Default___) Quiet(minute _dafny.Int, start _dafny.Int, stop _dafny.Int) bool {
	if !(((((minute).Sign() != -1) && ((minute).Cmp(Companion_Default___.DayMinutes()) < 0)) && (((start).Sign() != -1) && ((start).Cmp(Companion_Default___.DayMinutes()) < 0))) && (((stop).Sign() != -1) && ((stop).Cmp(Companion_Default___.DayMinutes()) < 0))) {
		return false
	} else if (start).Cmp(stop) > 0 {
		return ((minute).Cmp(start) >= 0) || ((minute).Cmp(stop) < 0)
	} else {
		return ((start).Cmp(minute) <= 0) && ((minute).Cmp(stop) < 0)
	}
}
func (_static *CompanionStruct_Default___) ValidTimer(t Timer) bool {
	return ((((_dafny.IntOfUint32(((t).Dtor_applied()).Cardinality())).Cmp((t).Dtor_revision()) <= 0) && (((t).Dtor_revision()).Cmp(Companion_Default___.Highest()) <= 0)) && (_dafny.Quantifier(((t).Dtor_applied()).UniqueElements(), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_id _dafny.Int
		_0_id = interface{}(_forall_var_0).(_dafny.Int)
		return !(_dafny.Companion_Sequence_.Contains((t).Dtor_applied(), _0_id)) || ((_0_id).Sign() == 1)
	}))) && ((func() bool {
		if ((t).Dtor_activity()).Sign() == 0 {
			return (((t).Dtor_started()).Sign() == 0) && (((t).Dtor_ends()).Sign() == 0)
		}
		return (((t).Dtor_activity()).Sign() == 1) && ((((Companion_Default___.Lowest()).Cmp((t).Dtor_started()) <= 0) && (((t).Dtor_started()).Cmp((t).Dtor_ends()) < 0)) && (((t).Dtor_ends()).Cmp(Companion_Default___.Highest()) <= 0))
	})())
}
func (_static *CompanionStruct_Default___) Reserve(steps _dafny.Sequence) _dafny.Int {
	if (_dafny.IntOfUint32((steps).Cardinality())).Sign() == 0 {
		return _dafny.Zero
	} else {
		var _0_rest _dafny.Int = Companion_Default___.Reserve((steps).Drop(1))
		_ = _0_rest
		if ((steps).Select(0).(_dafny.Int)).Sign() != 1 {
			return _dafny.IntOfInt64(-1)
		} else if (_0_rest).Sign() == -1 {
			return _dafny.IntOfInt64(-1)
		} else {
			return ((steps).Select(0).(_dafny.Int)).Plus(_0_rest)
		}
	}
}
func (_static *CompanionStruct_Default___) Extension(t Timer, now _dafny.Int, extra _dafny.Int, cutoff _dafny.Int, steps _dafny.Sequence) Decision {
	var _pat_let_tv0 = t
	_ = _pat_let_tv0
	var _pat_let_tv1 = extra
	_ = _pat_let_tv1
	if !(Companion_Default___.CanExtend(t, now, extra, cutoff, steps)) {
		return Companion_Decision_.Create_Decision_(t, _dafny.UnicodeSeqOfUtf8Bytes("invalid"), _dafny.Zero)
	} else {
		var _0_room _dafny.Int = ((cutoff).Minus(Companion_Default___.Reserve(steps))).Minus((t).Dtor_ends())
		_ = _0_room
		if (extra).Cmp(_0_room) > 0 {
			return Companion_Decision_.Create_Decision_(t, _dafny.UnicodeSeqOfUtf8Bytes("offer"), _0_room)
		} else {
			return Companion_Decision_.Create_Decision_(func(_pat_let0_0 Timer) Timer {
				return func(_1_dt__update__tmp_h1 Timer) Timer {
					return func(_pat_let1_0 _dafny.Int) Timer {
						return func(_2_dt__update_hends_h1 _dafny.Int) Timer {
							return Companion_Timer_.Create_Timer_((_1_dt__update__tmp_h1).Dtor_activity(), (_1_dt__update__tmp_h1).Dtor_started(), _2_dt__update_hends_h1, (_1_dt__update__tmp_h1).Dtor_revision(), (_1_dt__update__tmp_h1).Dtor_applied())
						}(_pat_let1_0)
					}(((_pat_let_tv0).Dtor_ends()).Plus(_pat_let_tv1))
				}(_pat_let0_0)
			}(t), _dafny.UnicodeSeqOfUtf8Bytes("applied"), _dafny.Zero)
		}
	}
}
func (_static *CompanionStruct_Default___) CanExtend(t Timer, now _dafny.Int, extra _dafny.Int, cutoff _dafny.Int, steps _dafny.Sequence) bool {
	return (((((Companion_Default___.ValidTimer(t)) && (((t).Dtor_activity()).Sign() == 1)) && ((((t).Dtor_started()).Cmp(now) <= 0) && ((now).Cmp((t).Dtor_ends()) < 0))) && ((extra).Sign() == 1)) && ((Companion_Default___.Reserve(steps)).Sign() != -1)) && (((((t).Dtor_ends()).Plus(Companion_Default___.Reserve(steps))).Cmp(cutoff) <= 0) && ((cutoff).Cmp(Companion_Default___.Highest()) <= 0))
}
func (_static *CompanionStruct_Default___) Propose(t Timer, now _dafny.Int, request Request, cutoff _dafny.Int, steps _dafny.Sequence) Decision {
	var _source0 Request = request
	_ = _source0
	{
		if _source0.Is_Extend() {
			var _0_extra _dafny.Int = _source0.Get_().(Request_Extend).Extra
			_ = _0_extra
			return Companion_Default___.Extension(t, now, _0_extra, cutoff, steps)
		}
	}
	{
		var _1_target _dafny.Int = _source0.Get_().(Request_Start).Target
		_ = _1_target
		var _2_until _dafny.Int = _source0.Get_().(Request_Start).Until
		_ = _2_until
		var _3_confirmed bool = _source0.Get_().(Request_Start).Confirmed
		_ = _3_confirmed
		if !(Companion_Default___.CanReplace(((t).Dtor_activity()).Sign() != 0, _3_confirmed)) {
			return Companion_Decision_.Create_Decision_(t, _dafny.UnicodeSeqOfUtf8Bytes("conflict"), _dafny.Zero)
		} else if ((((((_1_target).Sign() != 1) || ((now).Cmp(Companion_Default___.Lowest()) < 0)) || ((_2_until).Cmp(now) <= 0)) || ((Companion_Default___.Reserve(steps)).Sign() == -1)) || (((_2_until).Plus(Companion_Default___.Reserve(steps))).Cmp(cutoff) > 0)) || ((cutoff).Cmp(Companion_Default___.Highest()) > 0) {
			return Companion_Decision_.Create_Decision_(t, _dafny.UnicodeSeqOfUtf8Bytes("invalid"), _dafny.Zero)
		} else {
			return Companion_Decision_.Create_Decision_(Companion_Timer_.Create_Timer_(_1_target, now, _2_until, (t).Dtor_revision(), (t).Dtor_applied()), _dafny.UnicodeSeqOfUtf8Bytes("applied"), _dafny.Zero)
		}
	}
}
func (_static *CompanionStruct_Default___) Apply(t Timer, now _dafny.Int, command _dafny.Int, expected _dafny.Int, request Request, cutoff _dafny.Int, steps _dafny.Sequence) Decision {
	var _pat_let_tv0 = t
	_ = _pat_let_tv0
	var _pat_let_tv1 = command
	_ = _pat_let_tv1
	var _pat_let_tv2 = t
	_ = _pat_let_tv2
	if ((!(Companion_Default___.ValidTimer(t))) || ((command).Sign() != 1)) || ((expected).Sign() == -1) {
		return Companion_Decision_.Create_Decision_(t, _dafny.UnicodeSeqOfUtf8Bytes("invalid"), _dafny.Zero)
	} else if _dafny.Companion_Sequence_.Contains((t).Dtor_applied(), command) {
		return Companion_Decision_.Create_Decision_(t, _dafny.UnicodeSeqOfUtf8Bytes("duplicate"), _dafny.Zero)
	} else if (expected).Cmp((t).Dtor_revision()) != 0 {
		return Companion_Decision_.Create_Decision_(t, _dafny.UnicodeSeqOfUtf8Bytes("stale"), _dafny.Zero)
	} else if ((t).Dtor_revision()).Cmp(Companion_Default___.Highest()) == 0 {
		return Companion_Decision_.Create_Decision_(t, _dafny.UnicodeSeqOfUtf8Bytes("invalid"), _dafny.Zero)
	} else {
		var _0_p Decision = Companion_Default___.Propose(t, now, request, cutoff, steps)
		_ = _0_p
		if !_dafny.Companion_Sequence_.Equal((_0_p).Dtor_status(), _dafny.UnicodeSeqOfUtf8Bytes("applied")) {
			return _0_p
		} else {
			var _1_dt__update__tmp_h1 Decision = _0_p
			_ = _1_dt__update__tmp_h1
			var _2_dt__update_hstate_h0 Timer = func(_pat_let2_0 Timer) Timer {
				return func(_3_dt__update__tmp_h2 Timer) Timer {
					return func(_pat_let3_0 _dafny.Sequence) Timer {
						return func(_4_dt__update_happlied_h1 _dafny.Sequence) Timer {
							return func(_pat_let4_0 _dafny.Int) Timer {
								return func(_5_dt__update_hrevision_h1 _dafny.Int) Timer {
									return Companion_Timer_.Create_Timer_((_3_dt__update__tmp_h2).Dtor_activity(), (_3_dt__update__tmp_h2).Dtor_started(), (_3_dt__update__tmp_h2).Dtor_ends(), _5_dt__update_hrevision_h1, _4_dt__update_happlied_h1)
								}(_pat_let4_0)
							}(((_pat_let_tv2).Dtor_revision()).Plus(_dafny.One))
						}(_pat_let3_0)
					}(_dafny.Companion_Sequence_.Concatenate((_pat_let_tv0).Dtor_applied(), _dafny.SeqOf(_pat_let_tv1)))
				}(_pat_let2_0)
			}((_0_p).Dtor_state())
			_ = _2_dt__update_hstate_h0
			return Companion_Decision_.Create_Decision_(_2_dt__update_hstate_h0, (_1_dt__update__tmp_h1).Dtor_status(), (_1_dt__update__tmp_h1).Dtor_offer())
		}
	}
}
func (_static *CompanionStruct_Default___) MinuteMillis() _dafny.Int {
	return _dafny.IntOfInt64(60000)
}
func (_static *CompanionStruct_Default___) DiscardExpired() _dafny.Int {
	return _dafny.Zero
}
func (_static *CompanionStruct_Default___) WaitOffline() _dafny.Int {
	return _dafny.One
}
func (_static *CompanionStruct_Default___) ReviewOffline() _dafny.Int {
	return _dafny.IntOfInt64(2)
}
func (_static *CompanionStruct_Default___) SendOffline() _dafny.Int {
	return _dafny.IntOfInt64(3)
}
func (_static *CompanionStruct_Default___) Highest() _dafny.Int {
	return _dafny.IntOfInt64(9223372036854775807)
}
func (_static *CompanionStruct_Default___) Lowest() _dafny.Int {
	return _dafny.IntOfInt64(-9223372036854775808)
}
func (_static *CompanionStruct_Default___) NotDue() _dafny.Int {
	return _dafny.Zero
}
func (_static *CompanionStruct_Default___) Complete() _dafny.Int {
	return _dafny.One
}
func (_static *CompanionStruct_Default___) Advance() _dafny.Int {
	return _dafny.IntOfInt64(2)
}
func (_static *CompanionStruct_Default___) CompletionMillis() _dafny.Int {
	return _dafny.IntOfInt64(15000)
}
func (_static *CompanionStruct_Default___) DayMinutes() _dafny.Int {
	return _dafny.IntOfInt64(1440)
}

// End of class Default__

// Definition of datatype Timer
type Timer struct {
	Data_Timer_
}

func (_this Timer) Get_() Data_Timer_ {
	return _this.Data_Timer_
}

type Data_Timer_ interface {
	isTimer()
}

type CompanionStruct_Timer_ struct {
}

var Companion_Timer_ = CompanionStruct_Timer_{}

type Timer_Timer struct {
	Activity _dafny.Int
	Started  _dafny.Int
	Ends     _dafny.Int
	Revision _dafny.Int
	Applied  _dafny.Sequence
}

func (Timer_Timer) isTimer() {}

func (CompanionStruct_Timer_) Create_Timer_(Activity _dafny.Int, Started _dafny.Int, Ends _dafny.Int, Revision _dafny.Int, Applied _dafny.Sequence) Timer {
	return Timer{Timer_Timer{Activity, Started, Ends, Revision, Applied}}
}

func (_this Timer) Is_Timer() bool {
	_, ok := _this.Get_().(Timer_Timer)
	return ok
}

func (CompanionStruct_Timer_) Default() Timer {
	return Companion_Timer_.Create_Timer_(_dafny.Zero, _dafny.Zero, _dafny.Zero, _dafny.Zero, _dafny.EmptySeq)
}

func (_this Timer) Dtor_activity() _dafny.Int {
	return _this.Get_().(Timer_Timer).Activity
}

func (_this Timer) Dtor_started() _dafny.Int {
	return _this.Get_().(Timer_Timer).Started
}

func (_this Timer) Dtor_ends() _dafny.Int {
	return _this.Get_().(Timer_Timer).Ends
}

func (_this Timer) Dtor_revision() _dafny.Int {
	return _this.Get_().(Timer_Timer).Revision
}

func (_this Timer) Dtor_applied() _dafny.Sequence {
	return _this.Get_().(Timer_Timer).Applied
}

func (_this Timer) String() string {
	switch data := _this.Get_().(type) {
	case nil:
		return "null"
	case Timer_Timer:
		{
			return "RoutineClock.Timer.Timer" + "(" + _dafny.String(data.Activity) + ", " + _dafny.String(data.Started) + ", " + _dafny.String(data.Ends) + ", " + _dafny.String(data.Revision) + ", " + _dafny.String(data.Applied) + ")"
		}
	default:
		{
			return "<unexpected>"
		}
	}
}

func (_this Timer) Equals(other Timer) bool {
	switch data1 := _this.Get_().(type) {
	case Timer_Timer:
		{
			data2, ok := other.Get_().(Timer_Timer)
			return ok && data1.Activity.Cmp(data2.Activity) == 0 && data1.Started.Cmp(data2.Started) == 0 && data1.Ends.Cmp(data2.Ends) == 0 && data1.Revision.Cmp(data2.Revision) == 0 && data1.Applied.Equals(data2.Applied)
		}
	default:
		{
			return false // unexpected
		}
	}
}

func (_this Timer) EqualsGeneric(other interface{}) bool {
	typed, ok := other.(Timer)
	return ok && _this.Equals(typed)
}

func Type_Timer_() _dafny.TypeDescriptor {
	return type_Timer_{}
}

type type_Timer_ struct {
}

func (_this type_Timer_) Default() interface{} {
	return Companion_Timer_.Default()
}

func (_this type_Timer_) String() string {
	return "RoutineClock.Timer"
}
func (_this Timer) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = Timer{}

// End of datatype Timer

// Definition of datatype Request
type Request struct {
	Data_Request_
}

func (_this Request) Get_() Data_Request_ {
	return _this.Data_Request_
}

type Data_Request_ interface {
	isRequest()
}

type CompanionStruct_Request_ struct {
}

var Companion_Request_ = CompanionStruct_Request_{}

type Request_Start struct {
	Target    _dafny.Int
	Until     _dafny.Int
	Confirmed bool
}

func (Request_Start) isRequest() {}

func (CompanionStruct_Request_) Create_Start_(Target _dafny.Int, Until _dafny.Int, Confirmed bool) Request {
	return Request{Request_Start{Target, Until, Confirmed}}
}

func (_this Request) Is_Start() bool {
	_, ok := _this.Get_().(Request_Start)
	return ok
}

type Request_Extend struct {
	Extra _dafny.Int
}

func (Request_Extend) isRequest() {}

func (CompanionStruct_Request_) Create_Extend_(Extra _dafny.Int) Request {
	return Request{Request_Extend{Extra}}
}

func (_this Request) Is_Extend() bool {
	_, ok := _this.Get_().(Request_Extend)
	return ok
}

func (CompanionStruct_Request_) Default() Request {
	return Companion_Request_.Create_Start_(_dafny.Zero, _dafny.Zero, false)
}

func (_this Request) Dtor_target() _dafny.Int {
	return _this.Get_().(Request_Start).Target
}

func (_this Request) Dtor_until() _dafny.Int {
	return _this.Get_().(Request_Start).Until
}

func (_this Request) Dtor_confirmed() bool {
	return _this.Get_().(Request_Start).Confirmed
}

func (_this Request) Dtor_extra() _dafny.Int {
	return _this.Get_().(Request_Extend).Extra
}

func (_this Request) String() string {
	switch data := _this.Get_().(type) {
	case nil:
		return "null"
	case Request_Start:
		{
			return "RoutineClock.Request.Start" + "(" + _dafny.String(data.Target) + ", " + _dafny.String(data.Until) + ", " + _dafny.String(data.Confirmed) + ")"
		}
	case Request_Extend:
		{
			return "RoutineClock.Request.Extend" + "(" + _dafny.String(data.Extra) + ")"
		}
	default:
		{
			return "<unexpected>"
		}
	}
}

func (_this Request) Equals(other Request) bool {
	switch data1 := _this.Get_().(type) {
	case Request_Start:
		{
			data2, ok := other.Get_().(Request_Start)
			return ok && data1.Target.Cmp(data2.Target) == 0 && data1.Until.Cmp(data2.Until) == 0 && data1.Confirmed == data2.Confirmed
		}
	case Request_Extend:
		{
			data2, ok := other.Get_().(Request_Extend)
			return ok && data1.Extra.Cmp(data2.Extra) == 0
		}
	default:
		{
			return false // unexpected
		}
	}
}

func (_this Request) EqualsGeneric(other interface{}) bool {
	typed, ok := other.(Request)
	return ok && _this.Equals(typed)
}

func Type_Request_() _dafny.TypeDescriptor {
	return type_Request_{}
}

type type_Request_ struct {
}

func (_this type_Request_) Default() interface{} {
	return Companion_Request_.Default()
}

func (_this type_Request_) String() string {
	return "RoutineClock.Request"
}
func (_this Request) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = Request{}

// End of datatype Request

// Definition of datatype Decision
type Decision struct {
	Data_Decision_
}

func (_this Decision) Get_() Data_Decision_ {
	return _this.Data_Decision_
}

type Data_Decision_ interface {
	isDecision()
}

type CompanionStruct_Decision_ struct {
}

var Companion_Decision_ = CompanionStruct_Decision_{}

type Decision_Decision struct {
	State  Timer
	Status _dafny.Sequence
	Offer  _dafny.Int
}

func (Decision_Decision) isDecision() {}

func (CompanionStruct_Decision_) Create_Decision_(State Timer, Status _dafny.Sequence, Offer _dafny.Int) Decision {
	return Decision{Decision_Decision{State, Status, Offer}}
}

func (_this Decision) Is_Decision() bool {
	_, ok := _this.Get_().(Decision_Decision)
	return ok
}

func (CompanionStruct_Decision_) Default() Decision {
	return Companion_Decision_.Create_Decision_(Companion_Timer_.Default(), _dafny.EmptySeq, _dafny.Zero)
}

func (_this Decision) Dtor_state() Timer {
	return _this.Get_().(Decision_Decision).State
}

func (_this Decision) Dtor_status() _dafny.Sequence {
	return _this.Get_().(Decision_Decision).Status
}

func (_this Decision) Dtor_offer() _dafny.Int {
	return _this.Get_().(Decision_Decision).Offer
}

func (_this Decision) String() string {
	switch data := _this.Get_().(type) {
	case nil:
		return "null"
	case Decision_Decision:
		{
			return "RoutineClock.Decision.Decision" + "(" + _dafny.String(data.State) + ", " + data.Status.VerbatimString(true) + ", " + _dafny.String(data.Offer) + ")"
		}
	default:
		{
			return "<unexpected>"
		}
	}
}

func (_this Decision) Equals(other Decision) bool {
	switch data1 := _this.Get_().(type) {
	case Decision_Decision:
		{
			data2, ok := other.Get_().(Decision_Decision)
			return ok && data1.State.Equals(data2.State) && data1.Status.Equals(data2.Status) && data1.Offer.Cmp(data2.Offer) == 0
		}
	default:
		{
			return false // unexpected
		}
	}
}

func (_this Decision) EqualsGeneric(other interface{}) bool {
	typed, ok := other.(Decision)
	return ok && _this.Equals(typed)
}

func Type_Decision_() _dafny.TypeDescriptor {
	return type_Decision_{}
}

type type_Decision_ struct {
}

func (_this type_Decision_) Default() interface{} {
	return Companion_Decision_.Default()
}

func (_this type_Decision_) String() string {
	return "RoutineClock.Decision"
}
func (_this Decision) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = Decision{}

// End of datatype Decision
