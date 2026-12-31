// Package RoutineSchedule
// Dafny module RoutineSchedule compiled into Go

package RoutineSchedule

import (
	os "os"

	m_Core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	m__System "github.com/mattyv/nas-search-mcp/generated/core/System_"
	_dafny "github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

var _ = os.Args
var _ _dafny.Dummy__
var _ m__System.Dummy__
var _ m_Core.Dummy__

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
	return "RoutineSchedule.Default__"
}
func (_this *Default__) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = &Default__{}

func (_static *CompanionStruct_Default___) CalendarPriority(allDay bool) _dafny.Int {
	if allDay {
		return Companion_Default___.SchoolHoliday()
	} else {
		return Companion_Default___.CustomWeek()
	}
}
func (_static *CompanionStruct_Default___) Covers(e Entry, t _dafny.Int) bool {
	return (((e).Dtor_begin()).Cmp(t) <= 0) && ((t).Cmp((e).Dtor_finish()) < 0)
}
func (_static *CompanionStruct_Default___) Valid(entries _dafny.Sequence) bool {
	return (_dafny.Quantifier((entries).UniqueElements(), true, func(_forall_var_0 Entry) bool {
		var _0_e Entry
		_0_e = interface{}(_forall_var_0).(Entry)
		return !(_dafny.Companion_Sequence_.Contains(entries, _0_e)) || (((((_0_e).Dtor_id()).Sign() == 1) && (((_0_e).Dtor_begin()).Cmp((_0_e).Dtor_finish()) < 0)) && (((Companion_Default___.Weekday()).Cmp((_0_e).Dtor_priority()) <= 0) && (((_0_e).Dtor_priority()).Cmp(Companion_Default___.Intervention()) <= 0)))
	})) && (_dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((entries).Cardinality())), true, func(_forall_var_1 _dafny.Int) bool {
		var _1_i _dafny.Int
		_1_i = interface{}(_forall_var_1).(_dafny.Int)
		return _dafny.Quantifier(_dafny.IntegerRange((_1_i).Plus(_dafny.One), _dafny.IntOfUint32((entries).Cardinality())), true, func(_forall_var_2 _dafny.Int) bool {
			var _2_j _dafny.Int
			_2_j = interface{}(_forall_var_2).(_dafny.Int)
			return !((((_1_i).Sign() != -1) && ((_1_i).Cmp(_2_j) < 0)) && ((_2_j).Cmp(_dafny.IntOfUint32((entries).Cardinality())) < 0)) || ((((((entries).Select((_1_i).Uint32()).(Entry)).Dtor_priority()).Cmp(((entries).Select((_2_j).Uint32()).(Entry)).Dtor_priority()) != 0) || ((((entries).Select((_1_i).Uint32()).(Entry)).Dtor_finish()).Cmp(((entries).Select((_2_j).Uint32()).(Entry)).Dtor_begin()) <= 0)) || ((((entries).Select((_2_j).Uint32()).(Entry)).Dtor_finish()).Cmp(((entries).Select((_1_i).Uint32()).(Entry)).Dtor_begin()) <= 0))
		})
	}))
}
func (_static *CompanionStruct_Default___) Priority(c Choice) _dafny.Int {
	if (c).Is_Active() {
		return ((c).Dtor_source()).Dtor_priority()
	} else {
		return _dafny.Zero
	}
}
func (_static *CompanionStruct_Default___) Resolve(entries _dafny.Sequence, start _dafny.Int, stop _dafny.Int) (bool, _dafny.Sequence) {
	var ok bool = false
	_ = ok
	var parts _dafny.Sequence = _dafny.EmptySeq
	_ = parts
	var _rhs0 bool = ((start).Cmp(stop) < 0) && (Companion_Default___.Valid(entries))
	_ = _rhs0
	var _rhs1 _dafny.Sequence = _dafny.SeqOf()
	_ = _rhs1
	ok = _rhs0
	parts = _rhs1
	if !(ok) {
		return ok, parts
	}
	var _0_cursor _dafny.Int
	_ = _0_cursor
	_0_cursor = start
	for (_0_cursor).Cmp(stop) < 0 {
		var _1_c Choice
		_ = _1_c
		var _out0 Choice
		_ = _out0
		_out0 = Companion_Default___.Winner(entries, _0_cursor)
		_1_c = _out0
		var _2_end _dafny.Int
		_ = _2_end
		var _out1 _dafny.Int
		_ = _out1
		_out1 = Companion_Default___.Until(entries, _0_cursor, stop, _1_c)
		_2_end = _out1
		parts = _dafny.Companion_Sequence_.Concatenate(parts, _dafny.SeqOf(Companion_Segment_.Create_Segment_(_0_cursor, _2_end, _1_c)))
		_0_cursor = _2_end
	}
	return ok, parts
}
func (_static *CompanionStruct_Default___) Winner(entries _dafny.Sequence, t _dafny.Int) Choice {
	var c Choice = Companion_Choice_.Default()
	_ = c
	c = Companion_Choice_.Create_Idle_()
	var _0_i _dafny.Int
	_ = _0_i
	_0_i = _dafny.Zero
	for (_0_i).Cmp(_dafny.IntOfUint32((entries).Cardinality())) < 0 {
		var _1_e Entry
		_ = _1_e
		_1_e = (entries).Select((_0_i).Uint32()).(Entry)
		if (Companion_Default___.Covers(_1_e, t)) && (((_1_e).Dtor_priority()).Cmp(Companion_Default___.Priority(c)) > 0) {
			c = Companion_Choice_.Create_Active_(_1_e)
		}
		_0_i = (_0_i).Plus(_dafny.One)
	}
	return c
}
func (_static *CompanionStruct_Default___) Until(entries _dafny.Sequence, t _dafny.Int, stop _dafny.Int, c Choice) _dafny.Int {
	var end _dafny.Int = _dafny.Zero
	_ = end
	if ((c).Is_Active()) && ((((c).Dtor_source()).Dtor_finish()).Cmp(stop) < 0) {
		end = ((c).Dtor_source()).Dtor_finish()
	} else {
		end = stop
	}
	var _0_i _dafny.Int
	_ = _0_i
	_0_i = _dafny.Zero
	for (_0_i).Cmp(_dafny.IntOfUint32((entries).Cardinality())) < 0 {
		var _1_e Entry
		_ = _1_e
		_1_e = (entries).Select((_0_i).Uint32()).(Entry)
		if (((_1_e).Dtor_priority()).Cmp(Companion_Default___.Priority(c)) > 0) && (((t).Cmp((_1_e).Dtor_begin()) < 0) && (((_1_e).Dtor_begin()).Cmp(end) < 0)) {
			end = (_1_e).Dtor_begin()
		}
		_0_i = (_0_i).Plus(_dafny.One)
	}
	return end
}
func (_static *CompanionStruct_Default___) Weekday() _dafny.Int {
	return _dafny.One
}
func (_static *CompanionStruct_Default___) SpecificDate() _dafny.Int {
	return _dafny.IntOfInt64(6)
}
func (_static *CompanionStruct_Default___) SchoolHoliday() _dafny.Int {
	return _dafny.IntOfInt64(4)
}
func (_static *CompanionStruct_Default___) CustomWeek() _dafny.Int {
	return _dafny.IntOfInt64(5)
}
func (_static *CompanionStruct_Default___) Intervention() _dafny.Int {
	return _dafny.IntOfInt64(7)
}
func (_static *CompanionStruct_Default___) Weekend() _dafny.Int {
	return _dafny.IntOfInt64(2)
}
func (_static *CompanionStruct_Default___) PublicHoliday() _dafny.Int {
	return _dafny.IntOfInt64(3)
}

// End of class Default__

// Definition of datatype Entry
type Entry struct {
	Data_Entry_
}

func (_this Entry) Get_() Data_Entry_ {
	return _this.Data_Entry_
}

type Data_Entry_ interface {
	isEntry()
}

type CompanionStruct_Entry_ struct {
}

var Companion_Entry_ = CompanionStruct_Entry_{}

type Entry_Entry struct {
	Id       _dafny.Int
	Begin    _dafny.Int
	Finish   _dafny.Int
	Priority _dafny.Int
}

func (Entry_Entry) isEntry() {}

func (CompanionStruct_Entry_) Create_Entry_(Id _dafny.Int, Begin _dafny.Int, Finish _dafny.Int, Priority _dafny.Int) Entry {
	return Entry{Entry_Entry{Id, Begin, Finish, Priority}}
}

func (_this Entry) Is_Entry() bool {
	_, ok := _this.Get_().(Entry_Entry)
	return ok
}

func (CompanionStruct_Entry_) Default() Entry {
	return Companion_Entry_.Create_Entry_(_dafny.Zero, _dafny.Zero, _dafny.Zero, _dafny.Zero)
}

func (_this Entry) Dtor_id() _dafny.Int {
	return _this.Get_().(Entry_Entry).Id
}

func (_this Entry) Dtor_begin() _dafny.Int {
	return _this.Get_().(Entry_Entry).Begin
}

func (_this Entry) Dtor_finish() _dafny.Int {
	return _this.Get_().(Entry_Entry).Finish
}

func (_this Entry) Dtor_priority() _dafny.Int {
	return _this.Get_().(Entry_Entry).Priority
}

func (_this Entry) String() string {
	switch data := _this.Get_().(type) {
	case nil:
		return "null"
	case Entry_Entry:
		{
			return "RoutineSchedule.Entry.Entry" + "(" + _dafny.String(data.Id) + ", " + _dafny.String(data.Begin) + ", " + _dafny.String(data.Finish) + ", " + _dafny.String(data.Priority) + ")"
		}
	default:
		{
			return "<unexpected>"
		}
	}
}

func (_this Entry) Equals(other Entry) bool {
	switch data1 := _this.Get_().(type) {
	case Entry_Entry:
		{
			data2, ok := other.Get_().(Entry_Entry)
			return ok && data1.Id.Cmp(data2.Id) == 0 && data1.Begin.Cmp(data2.Begin) == 0 && data1.Finish.Cmp(data2.Finish) == 0 && data1.Priority.Cmp(data2.Priority) == 0
		}
	default:
		{
			return false // unexpected
		}
	}
}

func (_this Entry) EqualsGeneric(other interface{}) bool {
	typed, ok := other.(Entry)
	return ok && _this.Equals(typed)
}

func Type_Entry_() _dafny.TypeDescriptor {
	return type_Entry_{}
}

type type_Entry_ struct {
}

func (_this type_Entry_) Default() interface{} {
	return Companion_Entry_.Default()
}

func (_this type_Entry_) String() string {
	return "RoutineSchedule.Entry"
}
func (_this Entry) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = Entry{}

// End of datatype Entry

// Definition of datatype Choice
type Choice struct {
	Data_Choice_
}

func (_this Choice) Get_() Data_Choice_ {
	return _this.Data_Choice_
}

type Data_Choice_ interface {
	isChoice()
}

type CompanionStruct_Choice_ struct {
}

var Companion_Choice_ = CompanionStruct_Choice_{}

type Choice_Idle struct {
}

func (Choice_Idle) isChoice() {}

func (CompanionStruct_Choice_) Create_Idle_() Choice {
	return Choice{Choice_Idle{}}
}

func (_this Choice) Is_Idle() bool {
	_, ok := _this.Get_().(Choice_Idle)
	return ok
}

type Choice_Active struct {
	Source Entry
}

func (Choice_Active) isChoice() {}

func (CompanionStruct_Choice_) Create_Active_(Source Entry) Choice {
	return Choice{Choice_Active{Source}}
}

func (_this Choice) Is_Active() bool {
	_, ok := _this.Get_().(Choice_Active)
	return ok
}

func (CompanionStruct_Choice_) Default() Choice {
	return Companion_Choice_.Create_Idle_()
}

func (_this Choice) Dtor_source() Entry {
	return _this.Get_().(Choice_Active).Source
}

func (_this Choice) String() string {
	switch data := _this.Get_().(type) {
	case nil:
		return "null"
	case Choice_Idle:
		{
			return "RoutineSchedule.Choice.Idle"
		}
	case Choice_Active:
		{
			return "RoutineSchedule.Choice.Active" + "(" + _dafny.String(data.Source) + ")"
		}
	default:
		{
			return "<unexpected>"
		}
	}
}

func (_this Choice) Equals(other Choice) bool {
	switch data1 := _this.Get_().(type) {
	case Choice_Idle:
		{
			_, ok := other.Get_().(Choice_Idle)
			return ok
		}
	case Choice_Active:
		{
			data2, ok := other.Get_().(Choice_Active)
			return ok && data1.Source.Equals(data2.Source)
		}
	default:
		{
			return false // unexpected
		}
	}
}

func (_this Choice) EqualsGeneric(other interface{}) bool {
	typed, ok := other.(Choice)
	return ok && _this.Equals(typed)
}

func Type_Choice_() _dafny.TypeDescriptor {
	return type_Choice_{}
}

type type_Choice_ struct {
}

func (_this type_Choice_) Default() interface{} {
	return Companion_Choice_.Default()
}

func (_this type_Choice_) String() string {
	return "RoutineSchedule.Choice"
}
func (_this Choice) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = Choice{}

// End of datatype Choice

// Definition of datatype Segment
type Segment struct {
	Data_Segment_
}

func (_this Segment) Get_() Data_Segment_ {
	return _this.Data_Segment_
}

type Data_Segment_ interface {
	isSegment()
}

type CompanionStruct_Segment_ struct {
}

var Companion_Segment_ = CompanionStruct_Segment_{}

type Segment_Segment struct {
	Begin  _dafny.Int
	Finish _dafny.Int
	Choice Choice
}

func (Segment_Segment) isSegment() {}

func (CompanionStruct_Segment_) Create_Segment_(Begin _dafny.Int, Finish _dafny.Int, Choice Choice) Segment {
	return Segment{Segment_Segment{Begin, Finish, Choice}}
}

func (_this Segment) Is_Segment() bool {
	_, ok := _this.Get_().(Segment_Segment)
	return ok
}

func (CompanionStruct_Segment_) Default() Segment {
	return Companion_Segment_.Create_Segment_(_dafny.Zero, _dafny.Zero, Companion_Choice_.Default())
}

func (_this Segment) Dtor_begin() _dafny.Int {
	return _this.Get_().(Segment_Segment).Begin
}

func (_this Segment) Dtor_finish() _dafny.Int {
	return _this.Get_().(Segment_Segment).Finish
}

func (_this Segment) Dtor_choice() Choice {
	return _this.Get_().(Segment_Segment).Choice
}

func (_this Segment) String() string {
	switch data := _this.Get_().(type) {
	case nil:
		return "null"
	case Segment_Segment:
		{
			return "RoutineSchedule.Segment.Segment" + "(" + _dafny.String(data.Begin) + ", " + _dafny.String(data.Finish) + ", " + _dafny.String(data.Choice) + ")"
		}
	default:
		{
			return "<unexpected>"
		}
	}
}

func (_this Segment) Equals(other Segment) bool {
	switch data1 := _this.Get_().(type) {
	case Segment_Segment:
		{
			data2, ok := other.Get_().(Segment_Segment)
			return ok && data1.Begin.Cmp(data2.Begin) == 0 && data1.Finish.Cmp(data2.Finish) == 0 && data1.Choice.Equals(data2.Choice)
		}
	default:
		{
			return false // unexpected
		}
	}
}

func (_this Segment) EqualsGeneric(other interface{}) bool {
	typed, ok := other.(Segment)
	return ok && _this.Equals(typed)
}

func Type_Segment_() _dafny.TypeDescriptor {
	return type_Segment_{}
}

type type_Segment_ struct {
}

func (_this type_Segment_) Default() interface{} {
	return Companion_Segment_.Default()
}

func (_this type_Segment_) String() string {
	return "RoutineSchedule.Segment"
}
func (_this Segment) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = Segment{}

// End of datatype Segment
