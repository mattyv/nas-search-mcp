// Package RoutineClock
// Dafny module RoutineClock compiled into Go

package RoutineClock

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
func (_static *CompanionStruct_Default___) MayStart(running bool, confirmed bool, expected _dafny.Int, current _dafny.Int) bool {
	return ((expected).Cmp(current) == 0) && ((!(running)) || (confirmed))
}
func (_static *CompanionStruct_Default___) MinuteMillis() _dafny.Int {
	return _dafny.IntOfInt64(60000)
}

// End of class Default__
