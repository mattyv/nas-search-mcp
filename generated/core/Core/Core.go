// Package Core
// Dafny module Core compiled into Go

package Core

import (
	os "os"

	m__System "github.com/mattyv/nas-search-mcp/generated/core/System_"
	_dafny "github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

var _ = os.Args
var _ _dafny.Dummy__
var _ m__System.Dummy__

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
	return "_module.Default__"
}
func (_this *Default__) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = &Default__{}

func (_static *CompanionStruct_Default___) ProtectPlannedSteps(device _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("clock-mcp"), _dafny.UnicodeSeqOfUtf8Bytes("clock-voice"))).Contains(device)
}
func (_static *CompanionStruct_Default___) VoiceProvider(p _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("codex"), _dafny.UnicodeSeqOfUtf8Bytes("claude"))).Contains(p)
}
func (_static *CompanionStruct_Default___) VoiceUsesAPI(model _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("api-sonnet-medium"), _dafny.UnicodeSeqOfUtf8Bytes("api-haiku"))).Contains(model)
}
func (_static *CompanionStruct_Default___) VoiceNeedsKey(enabled bool, primary _dafny.Sequence, fallback bool, claude _dafny.Sequence) bool {
	return ((enabled) && ((_dafny.Companion_Sequence_.Equal(primary, _dafny.UnicodeSeqOfUtf8Bytes("claude"))) || (fallback))) && (Companion_Default___.VoiceUsesAPI(claude))
}
func (_static *CompanionStruct_Default___) ValidVoiceModel(provider _dafny.Sequence, model _dafny.Sequence) bool {
	return ((_dafny.Companion_Sequence_.Equal(provider, _dafny.UnicodeSeqOfUtf8Bytes("codex"))) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("gpt-6-luna"), _dafny.UnicodeSeqOfUtf8Bytes("gpt-6-sol"), _dafny.UnicodeSeqOfUtf8Bytes("gpt-6-astra"), _dafny.UnicodeSeqOfUtf8Bytes("gpt-6.1-sol"), _dafny.UnicodeSeqOfUtf8Bytes("gpt-6.1-terra"))).Contains(model))) || ((_dafny.Companion_Sequence_.Equal(provider, _dafny.UnicodeSeqOfUtf8Bytes("claude"))) && ((Companion_Default___.VoiceUsesAPI(model)) || ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("haiku"), _dafny.UnicodeSeqOfUtf8Bytes("sonnet"), _dafny.UnicodeSeqOfUtf8Bytes("sonnet-medium"), _dafny.UnicodeSeqOfUtf8Bytes("opus"))).Contains(model))))
}
func (_static *CompanionStruct_Default___) VoiceModel(provider _dafny.Sequence, codex _dafny.Sequence, claude _dafny.Sequence) _dafny.Sequence {
	var _0_requested _dafny.Sequence = (func() _dafny.Sequence {
		if _dafny.Companion_Sequence_.Equal(provider, _dafny.UnicodeSeqOfUtf8Bytes("codex")) {
			return codex
		}
		return claude
	})()
	_ = _0_requested
	if !(Companion_Default___.VoiceProvider(provider)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("")
	} else if _dafny.Companion_Sequence_.Equal(_0_requested, _dafny.UnicodeSeqOfUtf8Bytes("")) {
		if _dafny.Companion_Sequence_.Equal(provider, _dafny.UnicodeSeqOfUtf8Bytes("codex")) {
			return _dafny.UnicodeSeqOfUtf8Bytes("gpt-6-luna")
		} else {
			return _dafny.UnicodeSeqOfUtf8Bytes("haiku")
		}
	} else if Companion_Default___.ValidVoiceModel(provider, _0_requested) {
		return _0_requested
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("")
	}
}
func (_static *CompanionStruct_Default___) VoiceFallback(primary _dafny.Sequence, enabled bool, failed bool) _dafny.Sequence {
	if ((!(enabled)) || (!(failed))) || (!(Companion_Default___.VoiceProvider(primary))) {
		return _dafny.UnicodeSeqOfUtf8Bytes("")
	} else if _dafny.Companion_Sequence_.Equal(primary, _dafny.UnicodeSeqOfUtf8Bytes("codex")) {
		return _dafny.UnicodeSeqOfUtf8Bytes("claude")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("codex")
	}
}
func (_static *CompanionStruct_Default___) VoiceAction(action _dafny.Sequence, name _dafny.Sequence, minutes _dafny.Int, current _dafny.Sequence) _dafny.Sequence {
	var _0_matchesActive bool = (!_dafny.Companion_Sequence_.Equal(current, _dafny.UnicodeSeqOfUtf8Bytes(""))) && ((_dafny.Companion_Sequence_.Equal(name, current)) || (_dafny.Companion_Sequence_.Equal(name, _dafny.UnicodeSeqOfUtf8Bytes(""))))
	_ = _0_matchesActive
	if (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("query"))) && ((minutes).Sign() == 0) {
		return _dafny.UnicodeSeqOfUtf8Bytes("query")
	} else if (((_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("start"))) && (_dafny.Companion_Sequence_.Equal(current, _dafny.UnicodeSeqOfUtf8Bytes("")))) && (Companion_Default___.RoutineMinutes(minutes))) && (((_dafny.One).Cmp(_dafny.IntOfUint32((name).Cardinality())) <= 0) && ((_dafny.IntOfUint32((name).Cardinality())).Cmp(_dafny.IntOfInt64(48)) <= 0)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("start")
	} else if ((_0_matchesActive) && (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("cancel")))) && ((minutes).Sign() == 0) {
		return _dafny.UnicodeSeqOfUtf8Bytes("cancel")
	} else if ((_0_matchesActive) && (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("extend")))) && (Companion_Default___.RoutineMinutes(minutes)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("extend")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("clarify")
	}
}
func (_static *CompanionStruct_Default___) VacuumUniqueID(ids _dafny.Sequence) _dafny.Int {
	if (_dafny.IntOfUint32((ids).Cardinality())).Cmp(_dafny.One) == 0 {
		return (ids).Select(0).(_dafny.Int)
	} else {
		return _dafny.Zero
	}
}
func (_static *CompanionStruct_Default___) VacuumRoomCentre(b _dafny.Tuple) _dafny.Tuple {
	return _dafny.TupleOf((((*(b).IndexInt(0)).(_dafny.Int)).Plus((*(b).IndexInt(2)).(_dafny.Int))).DivBy(_dafny.IntOfInt64(2)), (((*(b).IndexInt(1)).(_dafny.Int)).Plus((*(b).IndexInt(3)).(_dafny.Int))).DivBy(_dafny.IntOfInt64(2)))
}
func (_static *CompanionStruct_Default___) RobotMention(words _dafny.Sequence) bool {
	return ((((_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("vacuum"))) || (_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("robot")))) || (_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("hoover")))) && (_dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((words).Cardinality())), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_forall_var_0).(_dafny.Int)
		return !(((_0_i).Sign() != -1) && ((_0_i).Cmp(_dafny.IntOfUint32((words).Cardinality())) < 0)) || ((!_dafny.Companion_Sequence_.Equal((words).Select((_0_i).Uint32()).(_dafny.Sequence), _dafny.UnicodeSeqOfUtf8Bytes("no"))) || (((((_0_i).Plus(_dafny.IntOfInt64(2))).Cmp(_dafny.IntOfUint32((words).Cardinality())) < 0) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("go"), _dafny.UnicodeSeqOfUtf8Bytes("mop"))).Contains((words).Select(((_0_i).Plus(_dafny.One)).Uint32()).(_dafny.Sequence)))) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("zone"), _dafny.UnicodeSeqOfUtf8Bytes("zones"))).Contains((words).Select(((_0_i).Plus(_dafny.IntOfInt64(2))).Uint32()).(_dafny.Sequence)))))
	}))) && (_dafny.Quantifier((words).UniqueElements(), true, func(_forall_var_1 _dafny.Sequence) bool {
		var _1_w _dafny.Sequence
		_1_w = interface{}(_forall_var_1).(_dafny.Sequence)
		return !(_dafny.Companion_Sequence_.Contains(words, _1_w)) || (!(_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("not"), _dafny.UnicodeSeqOfUtf8Bytes("don"), _dafny.UnicodeSeqOfUtf8Bytes("dont"), _dafny.UnicodeSeqOfUtf8Bytes("never"), _dafny.UnicodeSeqOfUtf8Bytes("without"), _dafny.UnicodeSeqOfUtf8Bytes("except"), _dafny.UnicodeSeqOfUtf8Bytes("unless"), _dafny.UnicodeSeqOfUtf8Bytes("if"), _dafny.UnicodeSeqOfUtf8Bytes("cancel"), _dafny.UnicodeSeqOfUtf8Bytes("confirm"))).Contains(_1_w))
	}))
}
func (_static *CompanionStruct_Default___) NamedRobot(words _dafny.Sequence, alias _dafny.Sequence) bool {
	return (((_dafny.IntOfUint32((alias).Cardinality())).Cmp(_dafny.One) == 0) && (_dafny.Companion_Sequence_.Contains(words, (alias).Select(0).(_dafny.Sequence)))) && ((_dafny.IntOfUint32(((alias).Select(0).(_dafny.Sequence)).Cardinality())).Cmp(_dafny.IntOfInt64(3)) >= 0)
}
func (_static *CompanionStruct_Default___) MatchedShortcut(words _dafny.Sequence, title _dafny.Sequence) bool {
	return ((_dafny.IntOfUint32((title).Cardinality())).Cmp(_dafny.IntOfInt64(2)) >= 0) && ((((_dafny.Companion_Sequence_.Equal(words, title)) || (_dafny.Companion_Sequence_.Equal(words, _dafny.Companion_Sequence_.Concatenate(title, _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("please")))))) || (_dafny.Companion_Sequence_.Equal(words, _dafny.Companion_Sequence_.Concatenate(_dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("please")), title)))) || (_dafny.Companion_Sequence_.Equal(words, _dafny.Companion_Sequence_.Concatenate(_dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("run")), title))))
}
func (_static *CompanionStruct_Default___) RoomRequest(words _dafny.Sequence, room _dafny.Sequence) bool {
	return (((_dafny.IntOfUint32((room).Cardinality())).Sign() == 1) && ((_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("clean"))) || (_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("mop"))))) && (_dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, ((_dafny.IntOfUint32((words).Cardinality())).Minus(_dafny.IntOfUint32((room).Cardinality()))).Plus(_dafny.One)), false, func(_exists_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_exists_var_0).(_dafny.Int)
		return (((_0_i).Sign() != -1) && ((_0_i).Cmp((_dafny.IntOfUint32((words).Cardinality())).Minus(_dafny.IntOfUint32((room).Cardinality()))) <= 0)) && (_dafny.Companion_Sequence_.Equal((words).Subsequence((_0_i).Uint32(), ((_0_i).Plus(_dafny.IntOfUint32((room).Cardinality()))).Uint32()), room))
	}))
}
func (_static *CompanionStruct_Default___) RobotRoute(words _dafny.Sequence, alias _dafny.Sequence, room bool, shortcut bool) _dafny.Sequence {
	if Companion_Default___.RobotMention(words) {
		return _dafny.UnicodeSeqOfUtf8Bytes("explicit")
	} else if !(Companion_Default___.RobotMention(_dafny.Companion_Sequence_.Concatenate(words, _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("robot"))))) {
		return _dafny.UnicodeSeqOfUtf8Bytes("")
	} else if Companion_Default___.NamedRobot(words, alias) {
		return _dafny.UnicodeSeqOfUtf8Bytes("named")
	} else if (room) || (shortcut) {
		return _dafny.UnicodeSeqOfUtf8Bytes("target")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("")
	}
}
func (_static *CompanionStruct_Default___) AllowedImplicitRobot(tool _dafny.Sequence, action _dafny.Sequence) bool {
	return ((_dafny.Companion_Sequence_.Equal(tool, _dafny.UnicodeSeqOfUtf8Bytes("vacuum_control"))) && (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("clean_rooms")))) || ((_dafny.Companion_Sequence_.Equal(tool, _dafny.UnicodeSeqOfUtf8Bytes("vacuum_shortcut"))) && (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("start"))))
}
func (_static *CompanionStruct_Default___) RobotBattery(words _dafny.Sequence) bool {
	return ((Companion_Default___.RobotMention(words)) && (_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("battery")))) && (_dafny.Quantifier((words).UniqueElements(), true, func(_forall_var_0 _dafny.Sequence) bool {
		var _0_w _dafny.Sequence
		_0_w = interface{}(_forall_var_0).(_dafny.Sequence)
		return !(_dafny.Companion_Sequence_.Contains(words, _0_w)) || ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("vacuum"), _dafny.UnicodeSeqOfUtf8Bytes("robot"), _dafny.UnicodeSeqOfUtf8Bytes("hoover"), _dafny.UnicodeSeqOfUtf8Bytes("battery"), _dafny.UnicodeSeqOfUtf8Bytes("how"), _dafny.UnicodeSeqOfUtf8Bytes("much"), _dafny.UnicodeSeqOfUtf8Bytes("does"), _dafny.UnicodeSeqOfUtf8Bytes("the"), _dafny.UnicodeSeqOfUtf8Bytes("have"), _dafny.UnicodeSeqOfUtf8Bytes("left"), _dafny.UnicodeSeqOfUtf8Bytes("remaining"), _dafny.UnicodeSeqOfUtf8Bytes("check"), _dafny.UnicodeSeqOfUtf8Bytes("level"), _dafny.UnicodeSeqOfUtf8Bytes("what"), _dafny.UnicodeSeqOfUtf8Bytes("is"), _dafny.UnicodeSeqOfUtf8Bytes("s"), _dafny.UnicodeSeqOfUtf8Bytes("on"), _dafny.UnicodeSeqOfUtf8Bytes("please"), _dafny.UnicodeSeqOfUtf8Bytes("charge"), _dafny.UnicodeSeqOfUtf8Bytes("percentage"), _dafny.UnicodeSeqOfUtf8Bytes("my"), _dafny.UnicodeSeqOfUtf8Bytes("our"), _dafny.UnicodeSeqOfUtf8Bytes("of"))).Contains(_0_w))
	}))
}
func (_static *CompanionStruct_Default___) RobotQuery(tool _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("vacuum_status"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_details"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_map"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_maps"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_rooms"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_history"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_options"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_buttons"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_room_options"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_map_elements"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_shortcuts"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_obstacles"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_obstacle_photo"))).Contains(tool)
}
func (_static *CompanionStruct_Default___) RobotChange(tool _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("vacuum_settings"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_drive"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_shortcut"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_set_option"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_press"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_manage_map"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_manage_rooms"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_set_room_option"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_edit_map"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_patrol"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum_ignore_obstacle"))).Contains(tool)
}
func (_static *CompanionStruct_Default___) RobotSimple(action _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("pause"), _dafny.UnicodeSeqOfUtf8Bytes("stop"), _dafny.UnicodeSeqOfUtf8Bytes("dock"), _dafny.UnicodeSeqOfUtf8Bytes("locate"), _dafny.UnicodeSeqOfUtf8Bytes("clean_rooms"), _dafny.UnicodeSeqOfUtf8Bytes("start"))).Contains(action)
}
func (_static *CompanionStruct_Default___) RobotPermission(enabled bool, words _dafny.Sequence, tool _dafny.Sequence, action _dafny.Sequence) _dafny.Sequence {
	if (!(enabled)) || (!(Companion_Default___.RobotMention(words))) {
		return _dafny.UnicodeSeqOfUtf8Bytes("deny")
	} else if Companion_Default___.RobotQuery(tool) {
		return _dafny.UnicodeSeqOfUtf8Bytes("read")
	} else if (_dafny.Companion_Sequence_.Equal(tool, _dafny.UnicodeSeqOfUtf8Bytes("vacuum_control"))) && (Companion_Default___.RobotSimple(action)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("send")
	} else if (Companion_Default___.RobotChange(tool)) || ((_dafny.Companion_Sequence_.Equal(tool, _dafny.UnicodeSeqOfUtf8Bytes("vacuum_control"))) && (Companion_Default___.VacuumAction(action))) {
		return _dafny.UnicodeSeqOfUtf8Bytes("confirm")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("deny")
	}
}
func (_static *CompanionStruct_Default___) RobotConfirm(words _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Equal(words, _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("confirm"), _dafny.UnicodeSeqOfUtf8Bytes("vacuum")))) || (_dafny.Companion_Sequence_.Equal(words, _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("confirm"), _dafny.UnicodeSeqOfUtf8Bytes("robot"))))
}
func (_static *CompanionStruct_Default___) RobotPending(valid bool, sameScope bool, sameRevision bool, ageMs _dafny.Int) bool {
	return (((valid) && (sameScope)) && (sameRevision)) && (((ageMs).Sign() != -1) && ((ageMs).Cmp(_dafny.IntOfInt64(30000)) < 0))
}
func (_static *CompanionStruct_Default___) VoiceVacuumWords(words _dafny.Sequence, verbs _dafny.Set) bool {
	return (((_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("vacuum"))) || (_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("robot")))) || (_dafny.Companion_Sequence_.Contains(words, _dafny.UnicodeSeqOfUtf8Bytes("hoover")))) && (_dafny.Quantifier((words).UniqueElements(), true, func(_forall_var_0 _dafny.Sequence) bool {
		var _0_w _dafny.Sequence
		_0_w = interface{}(_forall_var_0).(_dafny.Sequence)
		return !(_dafny.Companion_Sequence_.Contains(words, _0_w)) || (((verbs).Contains(_0_w)) || ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("vacuum"), _dafny.UnicodeSeqOfUtf8Bytes("robot"), _dafny.UnicodeSeqOfUtf8Bytes("hoover"), _dafny.UnicodeSeqOfUtf8Bytes("the"), _dafny.UnicodeSeqOfUtf8Bytes("our"), _dafny.UnicodeSeqOfUtf8Bytes("my"), _dafny.UnicodeSeqOfUtf8Bytes("please"), _dafny.UnicodeSeqOfUtf8Bytes("can"), _dafny.UnicodeSeqOfUtf8Bytes("could"), _dafny.UnicodeSeqOfUtf8Bytes("would"), _dafny.UnicodeSeqOfUtf8Bytes("you"), _dafny.UnicodeSeqOfUtf8Bytes("now"), _dafny.UnicodeSeqOfUtf8Bytes("to"), _dafny.UnicodeSeqOfUtf8Bytes("get"), _dafny.UnicodeSeqOfUtf8Bytes("go"), _dafny.UnicodeSeqOfUtf8Bytes("ahead"), _dafny.UnicodeSeqOfUtf8Bytes("and"), _dafny.UnicodeSeqOfUtf8Bytes("hey"), _dafny.UnicodeSeqOfUtf8Bytes("for"), _dafny.UnicodeSeqOfUtf8Bytes("me"), _dafny.UnicodeSeqOfUtf8Bytes("your"), _dafny.UnicodeSeqOfUtf8Bytes("its"), _dafny.UnicodeSeqOfUtf8Bytes("a"), _dafny.UnicodeSeqOfUtf8Bytes("it"))).Contains(_0_w)))
	}))
}
func (_static *CompanionStruct_Default___) VoiceClean(words _dafny.Sequence) bool {
	return (Companion_Default___.VoiceVacuumWords(words, _dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("start"), _dafny.UnicodeSeqOfUtf8Bytes("resume"), _dafny.UnicodeSeqOfUtf8Bytes("clean"), _dafny.UnicodeSeqOfUtf8Bytes("cleaning"), _dafny.UnicodeSeqOfUtf8Bytes("run"), _dafny.UnicodeSeqOfUtf8Bytes("begin"), _dafny.UnicodeSeqOfUtf8Bytes("whole"), _dafny.UnicodeSeqOfUtf8Bytes("house"), _dafny.UnicodeSeqOfUtf8Bytes("home"), _dafny.UnicodeSeqOfUtf8Bytes("floor"), _dafny.UnicodeSeqOfUtf8Bytes("everywhere"), _dafny.UnicodeSeqOfUtf8Bytes("floors"), _dafny.UnicodeSeqOfUtf8Bytes("sweep"), _dafny.UnicodeSeqOfUtf8Bytes("vacuuming")))) && (_dafny.Quantifier((words).UniqueElements(), false, func(_exists_var_0 _dafny.Sequence) bool {
		var _0_w _dafny.Sequence
		_0_w = interface{}(_exists_var_0).(_dafny.Sequence)
		return (_dafny.Companion_Sequence_.Contains(words, _0_w)) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("start"), _dafny.UnicodeSeqOfUtf8Bytes("resume"), _dafny.UnicodeSeqOfUtf8Bytes("clean"), _dafny.UnicodeSeqOfUtf8Bytes("cleaning"), _dafny.UnicodeSeqOfUtf8Bytes("run"), _dafny.UnicodeSeqOfUtf8Bytes("begin"), _dafny.UnicodeSeqOfUtf8Bytes("sweep"), _dafny.UnicodeSeqOfUtf8Bytes("vacuuming"))).Contains(_0_w))
	}))
}
func (_static *CompanionStruct_Default___) VoiceDock(words _dafny.Sequence) bool {
	return (Companion_Default___.VoiceVacuumWords(words, _dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("dock"), _dafny.UnicodeSeqOfUtf8Bytes("send"), _dafny.UnicodeSeqOfUtf8Bytes("return"), _dafny.UnicodeSeqOfUtf8Bytes("back"), _dafny.UnicodeSeqOfUtf8Bytes("home"), _dafny.UnicodeSeqOfUtf8Bytes("charger"), _dafny.UnicodeSeqOfUtf8Bytes("charge"), _dafny.UnicodeSeqOfUtf8Bytes("base"), _dafny.UnicodeSeqOfUtf8Bytes("station"), _dafny.UnicodeSeqOfUtf8Bytes("charging")))) && (_dafny.Quantifier((words).UniqueElements(), false, func(_exists_var_0 _dafny.Sequence) bool {
		var _0_w _dafny.Sequence
		_0_w = interface{}(_exists_var_0).(_dafny.Sequence)
		return (_dafny.Companion_Sequence_.Contains(words, _0_w)) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("dock"), _dafny.UnicodeSeqOfUtf8Bytes("back"), _dafny.UnicodeSeqOfUtf8Bytes("home"), _dafny.UnicodeSeqOfUtf8Bytes("return"), _dafny.UnicodeSeqOfUtf8Bytes("charger"), _dafny.UnicodeSeqOfUtf8Bytes("base"), _dafny.UnicodeSeqOfUtf8Bytes("charge"))).Contains(_0_w))
	}))
}
func (_static *CompanionStruct_Default___) VoiceVacuum(allowed bool, action _dafny.Sequence, name _dafny.Sequence, minutes _dafny.Int, words _dafny.Sequence) _dafny.Sequence {
	if ((!(allowed)) || (!_dafny.Companion_Sequence_.Equal(name, _dafny.UnicodeSeqOfUtf8Bytes("")))) || ((minutes).Sign() != 0) {
		return _dafny.UnicodeSeqOfUtf8Bytes("")
	} else if (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("vacuum_start"))) && (Companion_Default___.VoiceClean(words)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("start")
	} else if (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("vacuum_dock"))) && (Companion_Default___.VoiceDock(words)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("dock")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("")
	}
}
func (_static *CompanionStruct_Default___) TermAt(text _dafny.Sequence, term _dafny.Sequence, start _dafny.Int) bool {
	return _dafny.Companion_Sequence_.Equal((text).Subsequence((start).Uint32(), ((start).Plus(_dafny.IntOfUint32((term).Cardinality()))).Uint32()), term)
}
func (_static *CompanionStruct_Default___) ContainsFrom(text _dafny.Sequence, term _dafny.Sequence, start _dafny.Int) bool {
	goto TAIL_CALL_START
TAIL_CALL_START:
	if (_dafny.IntOfUint32((term).Cardinality())).Cmp((_dafny.IntOfUint32((text).Cardinality())).Minus(start)) > 0 {
		return false
	} else if Companion_Default___.TermAt(text, term, start) {
		return true
	} else if (start).Cmp(_dafny.IntOfUint32((text).Cardinality())) == 0 {
		return false
	} else {
		var _in0 _dafny.Sequence = text
		_ = _in0
		var _in1 _dafny.Sequence = term
		_ = _in1
		var _in2 _dafny.Int = (start).Plus(_dafny.One)
		_ = _in2
		text = _in0
		term = _in1
		start = _in2
		goto TAIL_CALL_START
	}
}
func (_static *CompanionStruct_Default___) MatchesTerms(text _dafny.Sequence, terms _dafny.Sequence) bool {
	if (_dafny.IntOfUint32((terms).Cardinality())).Sign() == 0 {
		return true
	} else {
		return (Companion_Default___.ContainsFrom(text, (terms).Select(0).(_dafny.Sequence), _dafny.Zero)) && (Companion_Default___.MatchesTerms(text, (terms).Drop(1)))
	}
}
func (_static *CompanionStruct_Default___) Before(a _dafny.Tuple, b _dafny.Tuple) bool {
	return (((*(a).IndexInt(1)).(_dafny.Int)).Cmp((*(b).IndexInt(1)).(_dafny.Int)) > 0) || ((((*(a).IndexInt(1)).(_dafny.Int)).Cmp((*(b).IndexInt(1)).(_dafny.Int)) == 0) && (((*(a).IndexInt(0)).(_dafny.Int)).Cmp((*(b).IndexInt(0)).(_dafny.Int)) <= 0))
}
func (_static *CompanionStruct_Default___) Ordered(items _dafny.Sequence) bool {
	return ((_dafny.IntOfUint32((items).Cardinality())).Cmp(_dafny.One) <= 0) || ((Companion_Default___.Ordered((items).Drop(1))) && (_dafny.Quantifier(((items).Drop(1)).UniqueElements(), true, func(_forall_var_0 _dafny.Tuple) bool {
		var _0_item _dafny.Tuple
		_0_item = interface{}(_forall_var_0).(_dafny.Tuple)
		return !(_dafny.Companion_Sequence_.Contains((items).Drop(1), _0_item)) || (Companion_Default___.Before((items).Select(0).(_dafny.Tuple), _0_item))
	})))
}
func (_static *CompanionStruct_Default___) Insert(item _dafny.Tuple, items _dafny.Sequence) _dafny.Sequence {
	if (_dafny.IntOfUint32((items).Cardinality())).Sign() == 0 {
		return _dafny.SeqOf(item)
	} else if Companion_Default___.Before(item, (items).Select(0).(_dafny.Tuple)) {
		return _dafny.Companion_Sequence_.Concatenate(_dafny.SeqOf(item), items)
	} else {
		var _0_tail _dafny.Sequence = Companion_Default___.Insert(item, (items).Drop(1))
		_ = _0_tail
		return _dafny.Companion_Sequence_.Concatenate(_dafny.SeqOf((items).Select(0).(_dafny.Tuple)), _0_tail)
	}
}
func (_static *CompanionStruct_Default___) Sort(items _dafny.Sequence) _dafny.Sequence {
	if (_dafny.IntOfUint32((items).Cardinality())).Sign() == 0 {
		return _dafny.SeqOf()
	} else {
		return Companion_Default___.Insert((items).Select(0).(_dafny.Tuple), Companion_Default___.Sort((items).Drop(1)))
	}
}
func (_static *CompanionStruct_Default___) UniqueIDs(items _dafny.Sequence) bool {
	return (_dafny.Quantifier((items).UniqueElements(), true, func(_forall_var_0 _dafny.Tuple) bool {
		var _0_x _dafny.Tuple
		_0_x = interface{}(_forall_var_0).(_dafny.Tuple)
		return !(_dafny.Companion_Sequence_.Contains(items, _0_x)) || (((_dafny.MultiSetFromSeq(items)).Multiplicity(_0_x)).Cmp(_dafny.One) == 0)
	})) && (_dafny.Quantifier((items).UniqueElements(), true, func(_forall_var_1 _dafny.Tuple) bool {
		var _1_a _dafny.Tuple
		_1_a = interface{}(_forall_var_1).(_dafny.Tuple)
		return _dafny.Quantifier((items).UniqueElements(), true, func(_forall_var_2 _dafny.Tuple) bool {
			var _2_b _dafny.Tuple
			_2_b = interface{}(_forall_var_2).(_dafny.Tuple)
			return !((_dafny.Companion_Sequence_.Contains(items, _1_a)) && (_dafny.Companion_Sequence_.Contains(items, _2_b))) || (!(((*(_1_a).IndexInt(0)).(_dafny.Int)).Cmp((*(_2_b).IndexInt(0)).(_dafny.Int)) == 0) || ((_1_a).Equals(_2_b)))
		})
	}))
}
func (_static *CompanionStruct_Default___) SortTop(items _dafny.Sequence, limit _dafny.Int) _dafny.Sequence {
	var _0_sorted _dafny.Sequence = Companion_Default___.Sort(items)
	_ = _0_sorted
	var _1_count _dafny.Int = (func() _dafny.Int {
		if (limit).Cmp(_dafny.IntOfUint32((items).Cardinality())) < 0 {
			return limit
		}
		return _dafny.IntOfUint32((items).Cardinality())
	})()
	_ = _1_count
	return (_0_sorted).Take((_1_count).Uint32())
}
func (_static *CompanionStruct_Default___) ValidRelative(path _dafny.Sequence) bool {
	return ((((_dafny.IntOfUint32((path).Cardinality())).Sign() == 1) && (((path).Select(0).(_dafny.CodePoint)) != (_dafny.CodePoint('/')) /* dircomp */)) && (_dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((path).Cardinality())), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_forall_var_0).(_dafny.Int)
		return !(((_0_i).Sign() != -1) && ((_0_i).Cmp(_dafny.IntOfUint32((path).Cardinality())) < 0)) || ((((path).Select((_0_i).Uint32()).(_dafny.CodePoint)) != (_dafny.CodePoint('\\')) /* dircomp */) && (((path).Select((_0_i).Uint32()).(_dafny.CodePoint)) != (_dafny.CodePoint('\u0000')) /* dircomp */))
	}))) && (Companion_Default___.ValidSegments(path))
}
func (_static *CompanionStruct_Default___) ValidSegments(path _dafny.Sequence) bool {
	if !_dafny.Companion_Sequence_.Contains(path, _dafny.CodePoint('/')) {
		return ((!_dafny.Companion_Sequence_.Equal(path, _dafny.UnicodeSeqOfUtf8Bytes(""))) && (!_dafny.Companion_Sequence_.Equal(path, _dafny.UnicodeSeqOfUtf8Bytes(".")))) && (!_dafny.Companion_Sequence_.Equal(path, _dafny.UnicodeSeqOfUtf8Bytes("..")))
	} else {
		var _0_i _dafny.Int = Companion_Default___.FirstSlash(path)
		_ = _0_i
		return (((!_dafny.Companion_Sequence_.Equal((path).Take((_0_i).Uint32()), _dafny.UnicodeSeqOfUtf8Bytes(""))) && (!_dafny.Companion_Sequence_.Equal((path).Take((_0_i).Uint32()), _dafny.UnicodeSeqOfUtf8Bytes(".")))) && (!_dafny.Companion_Sequence_.Equal((path).Take((_0_i).Uint32()), _dafny.UnicodeSeqOfUtf8Bytes("..")))) && (Companion_Default___.ValidSegments((path).Drop(((_0_i).Plus(_dafny.One)).Uint32())))
	}
}
func (_static *CompanionStruct_Default___) FirstSlash(path _dafny.Sequence) _dafny.Int {
	var _0___accumulator _dafny.Int = _dafny.Zero
	_ = _0___accumulator
	goto TAIL_CALL_START
TAIL_CALL_START:
	if ((path).Select(0).(_dafny.CodePoint)) == (_dafny.CodePoint('/')) {
		return (_dafny.Zero).Plus(_0___accumulator)
	} else {
		_0___accumulator = (_0___accumulator).Plus(_dafny.One)
		var _in0 _dafny.Sequence = (path).Drop(1)
		_ = _in0
		path = _in0
		goto TAIL_CALL_START
	}
}
func (_static *CompanionStruct_Default___) ClampLimit(requested _dafny.Int, maximum _dafny.Int) _dafny.Int {
	if (requested).Cmp(_dafny.One) < 0 {
		return _dafny.One
	} else if (requested).Cmp(maximum) > 0 {
		return maximum
	} else {
		return requested
	}
}
func (_static *CompanionStruct_Default___) ShowInline(mediaType _dafny.Sequence) bool {
	return (Companion_Default___.InlineTypes()).Contains(mediaType)
}
func (_static *CompanionStruct_Default___) LinkActive(now _dafny.Int, expires _dafny.Int) bool {
	return (now).Cmp(expires) < 0
}
func (_static *CompanionStruct_Default___) LoginAttemptAllowed(failures _dafny.Int) bool {
	return ((failures).Sign() != -1) && ((failures).Cmp(_dafny.IntOfInt64(5)) < 0)
}
func (_static *CompanionStruct_Default___) ValidPhotoPage(offset _dafny.Int, limit _dafny.Int) bool {
	return (((offset).Sign() != -1) && ((offset).Cmp(_dafny.IntOfInt64(100000)) <= 0)) && (((_dafny.One).Cmp(limit) <= 0) && ((limit).Cmp(_dafny.IntOfInt64(100)) <= 0))
}
func (_static *CompanionStruct_Default___) ValidPhotoPerson(id _dafny.Int) bool {
	return ((_dafny.One).Cmp(id) <= 0) && ((id).Cmp(_dafny.IntOfInt64(2147483647)) <= 0)
}
func (_static *CompanionStruct_Default___) PhotoDenyPath(path _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Equal(path, _dafny.UnicodeSeqOfUtf8Bytes("Photos"))) || (((_dafny.IntOfUint32((path).Cardinality())).Cmp(_dafny.IntOfUint32((_dafny.UnicodeSeqOfUtf8Bytes("Photos/")).Cardinality())) >= 0) && (_dafny.Companion_Sequence_.Equal((path).Take((_dafny.IntOfUint32((_dafny.UnicodeSeqOfUtf8Bytes("Photos/")).Cardinality())).Uint32()), _dafny.UnicodeSeqOfUtf8Bytes("Photos/"))))
}
func (_static *CompanionStruct_Default___) SynologyPhotosAllowed(configured bool, allow _dafny.Sequence, deny _dafny.Sequence) bool {
	return ((configured) && (_dafny.Companion_Sequence_.Contains(allow, _dafny.UnicodeSeqOfUtf8Bytes("Photos")))) && (_dafny.Quantifier((deny).UniqueElements(), true, func(_forall_var_0 _dafny.Sequence) bool {
		var _0_path _dafny.Sequence
		_0_path = interface{}(_forall_var_0).(_dafny.Sequence)
		return !(_dafny.Companion_Sequence_.Contains(deny, _0_path)) || (!(Companion_Default___.PhotoDenyPath(_0_path)))
	}))
}
func (_static *CompanionStruct_Default___) OAuthRefreshExpiry(now _dafny.Int, expires _dafny.Int, count _dafny.Int, scheme _dafny.Sequence, host _dafny.Sequence) _dafny.Int {
	if ((((expires).Cmp(now) > 0) && ((count).Cmp(_dafny.One) == 0)) && (_dafny.Companion_Sequence_.Equal(scheme, _dafny.UnicodeSeqOfUtf8Bytes("http")))) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("127.0.0.1"), _dafny.UnicodeSeqOfUtf8Bytes("::1"))).Contains(host)) {
		return (now).Plus(Companion_Default___.OAuthWeek())
	} else {
		return expires
	}
}
func (_static *CompanionStruct_Default___) ValidOAuthRegistration(redirectCount _dafny.Int, publicAuth bool, grantsOK bool, responseOK bool, scopeOK bool, redirectsOK bool) bool {
	return (((((((_dafny.One).Cmp(redirectCount) <= 0) && ((redirectCount).Cmp(_dafny.IntOfInt64(4)) <= 0)) && (publicAuth)) && (grantsOK)) && (responseOK)) && (scopeOK)) && (redirectsOK)
}
func (_static *CompanionStruct_Default___) CanRegisterOAuthClient(existing _dafny.Int, capacity _dafny.Int) bool {
	return (((existing).Sign() != -1) && (((_dafny.One).Cmp(capacity) <= 0) && ((capacity).Cmp(_dafny.IntOfInt64(128)) <= 0))) && ((existing).Cmp(capacity) < 0)
}
func (_static *CompanionStruct_Default___) FailedLoginCount(failures _dafny.Int) _dafny.Int {
	return (failures).Plus(_dafny.One)
}
func (_static *CompanionStruct_Default___) RankScore(lexicalRank _dafny.Int, semanticRank _dafny.Int) _dafny.Int {
	return ((func() _dafny.Int {
		if (lexicalRank).Sign() == 0 {
			return _dafny.Zero
		}
		return (_dafny.IntOfInt64(1000000)).DivBy((_dafny.IntOfInt64(60)).Plus(lexicalRank))
	})()).Plus((func() _dafny.Int {
		if (semanticRank).Sign() == 0 {
			return _dafny.Zero
		}
		return (_dafny.IntOfInt64(1000000)).DivBy((_dafny.IntOfInt64(60)).Plus(semanticRank))
	})())
}
func (_static *CompanionStruct_Default___) ShouldReplace(oldHash _dafny.Sequence, newHash _dafny.Sequence) bool {
	return !_dafny.Companion_Sequence_.Equal(oldHash, newHash)
}
func (_static *CompanionStruct_Default___) IndexedFingerprint(hash _dafny.Sequence, clip bool) _dafny.Sequence {
	if clip {
		return _dafny.Companion_Sequence_.Concatenate(hash, Companion_Default___.ClipFlavour())
	} else {
		return hash
	}
}
func (_static *CompanionStruct_Default___) HasClipFlavour(fingerprint _dafny.Sequence) bool {
	return ((_dafny.IntOfUint32((fingerprint).Cardinality())).Cmp(_dafny.IntOfUint32((Companion_Default___.ClipFlavour()).Cardinality())) >= 0) && (_dafny.Companion_Sequence_.Equal((fingerprint).Drop(((_dafny.IntOfUint32((fingerprint).Cardinality())).Minus(_dafny.IntOfUint32((Companion_Default___.ClipFlavour()).Cardinality()))).Uint32()), Companion_Default___.ClipFlavour()))
}
func (_static *CompanionStruct_Default___) ContentHash(fingerprint _dafny.Sequence) _dafny.Sequence {
	if Companion_Default___.HasClipFlavour(fingerprint) {
		return (fingerprint).Take(((_dafny.IntOfUint32((fingerprint).Cardinality())).Minus(_dafny.IntOfUint32((Companion_Default___.ClipFlavour()).Cardinality()))).Uint32())
	} else {
		return fingerprint
	}
}
func (_static *CompanionStruct_Default___) CanSkipUnchanged(storedStamp _dafny.Sequence, currentStamp _dafny.Sequence, storedFingerprint _dafny.Sequence, clip bool) bool {
	return ((!_dafny.Companion_Sequence_.Equal(storedStamp, _dafny.UnicodeSeqOfUtf8Bytes(""))) && (_dafny.Companion_Sequence_.Equal(storedStamp, currentStamp))) && (_dafny.Companion_Sequence_.Equal(Companion_Default___.IndexedFingerprint(Companion_Default___.ContentHash(storedFingerprint), clip), storedFingerprint))
}
func (_static *CompanionStruct_Default___) Chunk(text _dafny.Sequence, size _dafny.Int, overlap _dafny.Int) _dafny.Sequence {
	var _0___accumulator _dafny.Sequence = _dafny.SeqOf()
	_ = _0___accumulator
	goto TAIL_CALL_START
TAIL_CALL_START:
	if (_dafny.IntOfUint32((text).Cardinality())).Sign() == 0 {
		return _dafny.Companion_Sequence_.Concatenate(_0___accumulator, _dafny.SeqOf())
	} else if (_dafny.IntOfUint32((text).Cardinality())).Cmp(size) <= 0 {
		return _dafny.Companion_Sequence_.Concatenate(_0___accumulator, _dafny.SeqOf(text))
	} else {
		_0___accumulator = _dafny.Companion_Sequence_.Concatenate(_0___accumulator, _dafny.SeqOf((text).Take((size).Uint32())))
		var _in0 _dafny.Sequence = (text).Drop(((size).Minus(overlap)).Uint32())
		_ = _in0
		var _in1 _dafny.Int = size
		_ = _in1
		var _in2 _dafny.Int = overlap
		_ = _in2
		text = _in0
		size = _in1
		overlap = _in2
		goto TAIL_CALL_START
	}
}
func (_static *CompanionStruct_Default___) ScopeChar(c _dafny.CodePoint) bool {
	return (((((_dafny.CodePoint('a')) <= (c)) && ((c) <= (_dafny.CodePoint('z')))) || (((_dafny.CodePoint('0')) <= (c)) && ((c) <= (_dafny.CodePoint('9'))))) || ((c) == (_dafny.CodePoint('-')))) || ((c) == (_dafny.CodePoint('_')))
}
func (_static *CompanionStruct_Default___) ValidScope(s _dafny.Sequence) bool {
	return ((((((_dafny.IntOfUint32((s).Cardinality())).Sign() == 1) && ((_dafny.IntOfUint32((s).Cardinality())).Cmp(_dafny.IntOfInt64(128)) <= 0)) && (((s).Select(0).(_dafny.CodePoint)) != (_dafny.CodePoint('/')) /* dircomp */)) && (((s).Select(((_dafny.IntOfUint32((s).Cardinality())).Minus(_dafny.One)).Uint32()).(_dafny.CodePoint)) != (_dafny.CodePoint('/')) /* dircomp */)) && (_dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((s).Cardinality())), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_forall_var_0).(_dafny.Int)
		return !(((_0_i).Sign() != -1) && ((_0_i).Cmp(_dafny.IntOfUint32((s).Cardinality())) < 0)) || ((Companion_Default___.ScopeChar((s).Select((_0_i).Uint32()).(_dafny.CodePoint))) || (((s).Select((_0_i).Uint32()).(_dafny.CodePoint)) == (_dafny.CodePoint('/'))))
	}))) && (_dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, (_dafny.IntOfUint32((s).Cardinality())).Minus(_dafny.One)), true, func(_forall_var_1 _dafny.Int) bool {
		var _1_i _dafny.Int
		_1_i = interface{}(_forall_var_1).(_dafny.Int)
		return !(((_1_i).Sign() != -1) && ((_1_i).Cmp((_dafny.IntOfUint32((s).Cardinality())).Minus(_dafny.One)) < 0)) || (!((((s).Select((_1_i).Uint32()).(_dafny.CodePoint)) == (_dafny.CodePoint('/'))) && (((s).Select(((_1_i).Plus(_dafny.One)).Uint32()).(_dafny.CodePoint)) == (_dafny.CodePoint('/')))))
	}))
}
func (_static *CompanionStruct_Default___) ScopeWithin(scope _dafny.Sequence, root _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Equal(scope, root)) || ((((_dafny.IntOfUint32((root).Cardinality())).Cmp(_dafny.IntOfUint32((scope).Cardinality())) < 0) && (_dafny.Companion_Sequence_.Equal((scope).Take((_dafny.IntOfUint32((root).Cardinality())).Uint32()), root))) && (((scope).Select((_dafny.IntOfUint32((root).Cardinality())).Uint32()).(_dafny.CodePoint)) == (_dafny.CodePoint('/'))))
}
func (_static *CompanionStruct_Default___) ScopeVisible(scope _dafny.Sequence, roots _dafny.Sequence) bool {
	return _dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((roots).Cardinality())), false, func(_exists_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_exists_var_0).(_dafny.Int)
		return (((_0_i).Sign() != -1) && ((_0_i).Cmp(_dafny.IntOfUint32((roots).Cardinality())) < 0)) && (Companion_Default___.ScopeWithin(scope, (roots).Select((_0_i).Uint32()).(_dafny.Sequence)))
	})
}
func (_static *CompanionStruct_Default___) ValidMemoryStatus(status _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("candidate"), _dafny.UnicodeSeqOfUtf8Bytes("accepted"), _dafny.UnicodeSeqOfUtf8Bytes("disputed"), _dafny.UnicodeSeqOfUtf8Bytes("rejected"), _dafny.UnicodeSeqOfUtf8Bytes("superseded"), _dafny.UnicodeSeqOfUtf8Bytes("retracted"))).Contains(status)
}
func (_static *CompanionStruct_Default___) IsCurrentMemory(status _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("accepted"))
}
func (_static *CompanionStruct_Default___) TerminalMemory(status _dafny.Sequence) bool {
	return ((_dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("rejected"))) || (_dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("superseded")))) || (_dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("retracted")))
}
func (_static *CompanionStruct_Default___) ValidMemoryTransition(from _dafny.Sequence, to _dafny.Sequence) bool {
	return (((_dafny.Companion_Sequence_.Equal(from, _dafny.UnicodeSeqOfUtf8Bytes("candidate"))) && (((_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("accepted"))) || (_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("rejected")))) || (_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("disputed"))))) || ((_dafny.Companion_Sequence_.Equal(from, _dafny.UnicodeSeqOfUtf8Bytes("accepted"))) && (((_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("superseded"))) || (_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("retracted")))) || (_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("disputed")))))) || ((_dafny.Companion_Sequence_.Equal(from, _dafny.UnicodeSeqOfUtf8Bytes("disputed"))) && (((_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("accepted"))) || (_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("rejected")))) || (_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("retracted")))))
}
func (_static *CompanionStruct_Default___) AssistantMayTransition(from _dafny.Sequence, to _dafny.Sequence) bool {
	return (Companion_Default___.ValidMemoryTransition(from, to)) && (_dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("disputed")))
}
func (_static *CompanionStruct_Default___) ExternalClassificationAllowed(configured bool, userAttested bool, scope _dafny.Sequence, external _dafny.Sequence) bool {
	return ((configured) && (!(userAttested))) && (Companion_Default___.ScopeVisible(scope, external))
}
func (_static *CompanionStruct_Default___) ValidMemoryCategory(c _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("fact"), _dafny.UnicodeSeqOfUtf8Bytes("preference"), _dafny.UnicodeSeqOfUtf8Bytes("decision"), _dafny.UnicodeSeqOfUtf8Bytes("constraint"), _dafny.UnicodeSeqOfUtf8Bytes("lesson"))).Contains(c)
}
func (_static *CompanionStruct_Default___) ProposesMemory(eventType _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.Equal(eventType, _dafny.UnicodeSeqOfUtf8Bytes("memory"))
}
func (_static *CompanionStruct_Default___) MemorySaveOutcome(eventType _dafny.Sequence, created bool) _dafny.Sequence {
	if !(created) {
		return _dafny.UnicodeSeqOfUtf8Bytes("already_saved")
	} else if Companion_Default___.ProposesMemory(eventType) {
		return _dafny.UnicodeSeqOfUtf8Bytes("memory_suggestion")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("journal_only")
	}
}
func (_static *CompanionStruct_Default___) DefaultMemoryCategory(eventType _dafny.Sequence) _dafny.Sequence {
	if _dafny.Companion_Sequence_.Equal(eventType, _dafny.UnicodeSeqOfUtf8Bytes("decision")) {
		return _dafny.UnicodeSeqOfUtf8Bytes("decision")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("fact")
	}
}
func (_static *CompanionStruct_Default___) ValidEventType(t _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("observation"), _dafny.UnicodeSeqOfUtf8Bytes("discussion"), _dafny.UnicodeSeqOfUtf8Bytes("exploration"), _dafny.UnicodeSeqOfUtf8Bytes("decision"), _dafny.UnicodeSeqOfUtf8Bytes("action"), _dafny.UnicodeSeqOfUtf8Bytes("result"), _dafny.UnicodeSeqOfUtf8Bytes("correction"), _dafny.UnicodeSeqOfUtf8Bytes("checkpoint"), _dafny.UnicodeSeqOfUtf8Bytes("manual_note"), _dafny.UnicodeSeqOfUtf8Bytes("memory"))).Contains(t)
}
func (_static *CompanionStruct_Default___) ValidEventStatus(s _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("proposed"), _dafny.UnicodeSeqOfUtf8Bytes("confirmed"), _dafny.UnicodeSeqOfUtf8Bytes("unverified"), _dafny.UnicodeSeqOfUtf8Bytes("superseded"))).Contains(s)
}
func (_static *CompanionStruct_Default___) AssistantMayAppendType(t _dafny.Sequence) bool {
	return (Companion_Default___.ValidEventType(t)) && (!_dafny.Companion_Sequence_.Equal(t, _dafny.UnicodeSeqOfUtf8Bytes("checkpoint")))
}
func (_static *CompanionStruct_Default___) MaySupersede(newActorIsUser bool, oldStatus _dafny.Sequence) bool {
	return (newActorIsUser) || (!_dafny.Companion_Sequence_.Equal(oldStatus, _dafny.UnicodeSeqOfUtf8Bytes("confirmed")))
}
func (_static *CompanionStruct_Default___) SocketMethodAllowed(name _dafny.Sequence) bool {
	return (!_dafny.Companion_Sequence_.Equal(name, _dafny.UnicodeSeqOfUtf8Bytes("ForgetEvent"))) && (!_dafny.Companion_Sequence_.Equal(name, _dafny.UnicodeSeqOfUtf8Bytes("ForgetMemory")))
}
func (_static *CompanionStruct_Default___) CorrectionMayCarryStatement(to _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.Equal(to, _dafny.UnicodeSeqOfUtf8Bytes("superseded"))
}
func (_static *CompanionStruct_Default___) ScopeWideContextCategory(category _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Equal(category, _dafny.UnicodeSeqOfUtf8Bytes("preference"))) || (_dafny.Companion_Sequence_.Equal(category, _dafny.UnicodeSeqOfUtf8Bytes("constraint")))
}
func (_static *CompanionStruct_Default___) DefaultEventStatus(actorIsUser bool, eventType _dafny.Sequence) _dafny.Sequence {
	if actorIsUser {
		return _dafny.UnicodeSeqOfUtf8Bytes("confirmed")
	} else if _dafny.Companion_Sequence_.Equal(eventType, _dafny.UnicodeSeqOfUtf8Bytes("exploration")) {
		return _dafny.UnicodeSeqOfUtf8Bytes("proposed")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("unverified")
	}
}
func (_static *CompanionStruct_Default___) EventStatusAllowed(actorIsUser bool, status _dafny.Sequence) bool {
	return (Companion_Default___.ValidEventStatus(status)) && ((actorIsUser) || (!_dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("confirmed"))))
}
func (_static *CompanionStruct_Default___) IsUnconfirmedMemory(status _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("candidate"))) || (_dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("disputed")))
}
func (_static *CompanionStruct_Default___) ContextBudget(requested _dafny.Int) _dafny.Int {
	if (requested).Sign() != 1 {
		return _dafny.IntOfInt64(1500)
	} else if (requested).Cmp(_dafny.IntOfInt64(200)) < 0 {
		return _dafny.IntOfInt64(200)
	} else if (requested).Cmp(_dafny.IntOfInt64(8000)) > 0 {
		return _dafny.IntOfInt64(8000)
	} else {
		return requested
	}
}
func (_static *CompanionStruct_Default___) OrphanedAfterForget(evidence _dafny.Sequence, forgotten _dafny.Sequence) bool {
	return ((_dafny.IntOfUint32((evidence).Cardinality())).Sign() == 1) && (_dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((evidence).Cardinality())), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_forall_var_0).(_dafny.Int)
		return !(((_0_i).Sign() != -1) && ((_0_i).Cmp(_dafny.IntOfUint32((evidence).Cardinality())) < 0)) || (_dafny.Companion_Sequence_.Equal((evidence).Select((_0_i).Uint32()).(_dafny.Sequence), forgotten))
	}))
}
func (_static *CompanionStruct_Default___) CheckpointWrite(current _dafny.Int, expected _dafny.Int) _dafny.Tuple {
	if (expected).Cmp(current) == 0 {
		return _dafny.TupleOf(true, (current).Plus(_dafny.One))
	} else {
		return _dafny.TupleOf(false, current)
	}
}
func (_static *CompanionStruct_Default___) SumCosts(costs _dafny.Sequence, idx _dafny.Sequence) _dafny.Int {
	var _0___accumulator _dafny.Int = _dafny.Zero
	_ = _0___accumulator
	goto TAIL_CALL_START
TAIL_CALL_START:
	if (_dafny.IntOfUint32((idx).Cardinality())).Sign() == 0 {
		return (_dafny.Zero).Plus(_0___accumulator)
	} else {
		_0___accumulator = (_0___accumulator).Plus((costs).Select(((idx).Select(0).(_dafny.Int)).Uint32()).(_dafny.Int))
		var _in0 _dafny.Sequence = costs
		_ = _in0
		var _in1 _dafny.Sequence = (idx).Drop(1)
		_ = _in1
		costs = _in0
		idx = _in1
		goto TAIL_CALL_START
	}
}
func (_static *CompanionStruct_Default___) TotalFrom(costs _dafny.Sequence, start _dafny.Int) _dafny.Int {
	var _0___accumulator _dafny.Int = _dafny.Zero
	_ = _0___accumulator
	goto TAIL_CALL_START
TAIL_CALL_START:
	if (start).Cmp(_dafny.IntOfUint32((costs).Cardinality())) == 0 {
		return (_dafny.Zero).Plus(_0___accumulator)
	} else {
		_0___accumulator = (_0___accumulator).Plus((costs).Select((start).Uint32()).(_dafny.Int))
		var _in0 _dafny.Sequence = costs
		_ = _in0
		var _in1 _dafny.Int = (start).Plus(_dafny.One)
		_ = _in1
		costs = _in0
		start = _in1
		goto TAIL_CALL_START
	}
}
func (_static *CompanionStruct_Default___) PackFrom(costs _dafny.Sequence, remaining _dafny.Int, start _dafny.Int) _dafny.Sequence {
	if (start).Cmp(_dafny.IntOfUint32((costs).Cardinality())) == 0 {
		return _dafny.SeqOf()
	} else if ((costs).Select((start).Uint32()).(_dafny.Int)).Cmp(remaining) <= 0 {
		var _0_rest _dafny.Sequence = Companion_Default___.PackFrom(costs, (remaining).Minus((costs).Select((start).Uint32()).(_dafny.Int)), (start).Plus(_dafny.One))
		_ = _0_rest
		return _dafny.Companion_Sequence_.Concatenate(_dafny.SeqOf(start), _0_rest)
	} else {
		return Companion_Default___.PackFrom(costs, remaining, (start).Plus(_dafny.One))
	}
}
func (_static *CompanionStruct_Default___) PackBudget(costs _dafny.Sequence, budget _dafny.Int) _dafny.Sequence {
	return Companion_Default___.PackFrom(costs, budget, _dafny.Zero)
}
func (_static *CompanionStruct_Default___) ValidThresholds(acceptAt _dafny.Int, rejectAt _dafny.Int) bool {
	return (((rejectAt).Sign() != -1) && ((rejectAt).Cmp(acceptAt) < 0)) && ((acceptAt).Cmp(_dafny.IntOfInt64(1000)) <= 0)
}
func (_static *CompanionStruct_Default___) RouteCandidate(p _dafny.Int, acceptAt _dafny.Int, rejectAt _dafny.Int) _dafny.Sequence {
	if ((!(Companion_Default___.ValidThresholds(acceptAt, rejectAt))) || ((p).Sign() == -1)) || ((p).Cmp(_dafny.IntOfInt64(1000)) > 0) {
		return _dafny.UnicodeSeqOfUtf8Bytes("review")
	} else if (p).Cmp(acceptAt) >= 0 {
		return _dafny.UnicodeSeqOfUtf8Bytes("accept")
	} else if (p).Cmp(rejectAt) <= 0 {
		return _dafny.UnicodeSeqOfUtf8Bytes("reject")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("review")
	}
}
func (_static *CompanionStruct_Default___) InitialMemoryStatus(userAttested bool, p _dafny.Int, acceptAt _dafny.Int, rejectAt _dafny.Int) _dafny.Sequence {
	if userAttested {
		return _dafny.UnicodeSeqOfUtf8Bytes("accepted")
	} else {
		var _0_route _dafny.Sequence = Companion_Default___.RouteCandidate(p, acceptAt, rejectAt)
		_ = _0_route
		if _dafny.Companion_Sequence_.Equal(_0_route, _dafny.UnicodeSeqOfUtf8Bytes("accept")) {
			return _dafny.UnicodeSeqOfUtf8Bytes("accepted")
		} else if _dafny.Companion_Sequence_.Equal(_0_route, _dafny.UnicodeSeqOfUtf8Bytes("reject")) {
			return _dafny.UnicodeSeqOfUtf8Bytes("rejected")
		} else {
			return _dafny.UnicodeSeqOfUtf8Bytes("candidate")
		}
	}
}
func (_static *CompanionStruct_Default___) PasskeyRequired(mode _dafny.Sequence, registered _dafny.Int) bool {
	return !((_dafny.Companion_Sequence_.Equal(mode, _dafny.UnicodeSeqOfUtf8Bytes("off"))) || ((_dafny.Companion_Sequence_.Equal(mode, _dafny.UnicodeSeqOfUtf8Bytes("enroll"))) && ((registered).Sign() != 1)))
}
func (_static *CompanionStruct_Default___) DefaultPasskeyMode(issuerHostIsIP bool) _dafny.Sequence {
	if issuerHostIsIP {
		return _dafny.UnicodeSeqOfUtf8Bytes("off")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("enroll")
	}
}
func (_static *CompanionStruct_Default___) ValidPasskeyMode(mode _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("off"), _dafny.UnicodeSeqOfUtf8Bytes("enroll"), _dafny.UnicodeSeqOfUtf8Bytes("required"))).Contains(mode)
}
func (_static *CompanionStruct_Default___) PasskeyStep(mode _dafny.Sequence, registered _dafny.Int) _dafny.Sequence {
	if !(Companion_Default___.PasskeyRequired(mode, registered)) {
		if _dafny.Companion_Sequence_.Equal(mode, _dafny.UnicodeSeqOfUtf8Bytes("enroll")) {
			return _dafny.UnicodeSeqOfUtf8Bytes("enroll_optional")
		} else {
			return _dafny.UnicodeSeqOfUtf8Bytes("complete")
		}
	} else if (registered).Sign() != 1 {
		return _dafny.UnicodeSeqOfUtf8Bytes("enroll_required")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("assert")
	}
}
func (_static *CompanionStruct_Default___) PasskeyRemovalAllowed(mode _dafny.Sequence, registered _dafny.Int) bool {
	return ((registered).Cmp(_dafny.One) >= 0) && (!((_dafny.Companion_Sequence_.Equal(mode, _dafny.UnicodeSeqOfUtf8Bytes("required"))) && ((registered).Cmp(_dafny.One) <= 0)))
}
func (_static *CompanionStruct_Default___) PasskeyStepInvited(mode _dafny.Sequence, registered _dafny.Int, invited bool) _dafny.Sequence {
	if (invited) && (_dafny.Companion_Sequence_.Equal(Companion_Default___.PasskeyStep(mode, registered), _dafny.UnicodeSeqOfUtf8Bytes("assert"))) {
		return _dafny.UnicodeSeqOfUtf8Bytes("enroll_required")
	} else {
		return Companion_Default___.PasskeyStep(mode, registered)
	}
}
func (_static *CompanionStruct_Default___) PasskeyInviteUsable(used bool, now _dafny.Int, expires _dafny.Int) bool {
	return (!(used)) && ((now).Cmp(expires) < 0)
}
func (_static *CompanionStruct_Default___) ValidPasskeyInviteMinutes(minutes _dafny.Int) bool {
	return ((_dafny.One).Cmp(minutes) <= 0) && ((minutes).Cmp(_dafny.IntOfInt64(60)) <= 0)
}
func (_static *CompanionStruct_Default___) CanRegisterPasskey(registered _dafny.Int, capacity _dafny.Int) bool {
	return (((registered).Sign() != -1) && (((_dafny.One).Cmp(capacity) <= 0) && ((capacity).Cmp(_dafny.IntOfInt64(32)) <= 0))) && ((registered).Cmp(capacity) < 0)
}
func (_static *CompanionStruct_Default___) PasskeySignCountValid(stored _dafny.Int, received _dafny.Int) bool {
	return (((stored).Sign() != -1) && ((received).Sign() != -1)) && ((((stored).Sign() == 0) && ((received).Sign() == 0)) || ((received).Cmp(stored) > 0))
}
func (_static *CompanionStruct_Default___) ValidBackupRetention(keep _dafny.Int) bool {
	return ((_dafny.One).Cmp(keep) <= 0) && ((keep).Cmp(_dafny.IntOfInt64(90)) <= 0)
}
func (_static *CompanionStruct_Default___) KeepBackup(rankNewestFirst _dafny.Int, keep _dafny.Int) bool {
	return (Companion_Default___.ValidBackupRetention(keep)) && (((rankNewestFirst).Sign() != -1) && ((rankNewestFirst).Cmp(keep) < 0))
}
func (_static *CompanionStruct_Default___) EditorAllowed(login _dafny.Sequence, owner _dafny.Sequence) bool {
	return (!_dafny.Companion_Sequence_.Equal(owner, _dafny.UnicodeSeqOfUtf8Bytes(""))) && (_dafny.Companion_Sequence_.Equal(login, owner))
}
func (_static *CompanionStruct_Default___) VacuumAction(action _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.Contains(Companion_Default___.VacuumActions(), action)
}
func (_static *CompanionStruct_Default___) VacuumNeedsRooms(action _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("clean_rooms"))
}
func (_static *CompanionStruct_Default___) VacuumNeedsMap(action _dafny.Sequence) bool {
	return ((_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("clean_zones"))) || (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("clean_spot")))) || (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("go_to")))
}
func (_static *CompanionStruct_Default___) VacuumPointAction(action _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("clean_spot"))) || (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("go_to")))
}
func (_static *CompanionStruct_Default___) DistinctInts(xs _dafny.Sequence) bool {
	return _dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((xs).Cardinality())), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_forall_var_0).(_dafny.Int)
		return _dafny.Quantifier(_dafny.IntegerRange((_0_i).Plus(_dafny.One), _dafny.IntOfUint32((xs).Cardinality())), true, func(_forall_var_1 _dafny.Int) bool {
			var _1_j _dafny.Int
			_1_j = interface{}(_forall_var_1).(_dafny.Int)
			return !((((_0_i).Sign() != -1) && ((_0_i).Cmp(_1_j) < 0)) && ((_1_j).Cmp(_dafny.IntOfUint32((xs).Cardinality())) < 0)) || (((xs).Select((_0_i).Uint32()).(_dafny.Int)).Cmp((xs).Select((_1_j).Uint32()).(_dafny.Int)) != 0)
		})
	})
}
func (_static *CompanionStruct_Default___) ValidPassesAndSuction(repeats _dafny.Int, suction _dafny.Int) bool {
	return (((_dafny.One).Cmp(repeats) <= 0) && ((repeats).Cmp(_dafny.IntOfInt64(3)) <= 0)) && (((_dafny.IntOfInt64(-1)).Cmp(suction) <= 0) && ((suction).Cmp(_dafny.IntOfInt64(3)) <= 0))
}
func (_static *CompanionStruct_Default___) ValidVacuumCommand(action _dafny.Sequence, rooms _dafny.Sequence, known _dafny.Sequence, repeats _dafny.Int, suction _dafny.Int) bool {
	if Companion_Default___.VacuumNeedsRooms(action) {
		return (((((_dafny.One).Cmp(_dafny.IntOfUint32((rooms).Cardinality())) <= 0) && ((_dafny.IntOfUint32((rooms).Cardinality())).Cmp(Companion_Default___.MaxVacuumRooms()) <= 0)) && (Companion_Default___.DistinctInts(rooms))) && (_dafny.Quantifier((rooms).UniqueElements(), true, func(_forall_var_0 _dafny.Int) bool {
			var _0_r _dafny.Int
			_0_r = interface{}(_forall_var_0).(_dafny.Int)
			return !(_dafny.Companion_Sequence_.Contains(rooms, _0_r)) || (_dafny.Companion_Sequence_.Contains(known, _0_r))
		}))) && (Companion_Default___.ValidPassesAndSuction(repeats, suction))
	} else {
		return (((_dafny.Companion_Sequence_.Contains(Companion_Default___.VacuumSimpleActions(), action)) && ((_dafny.IntOfUint32((rooms).Cardinality())).Sign() == 0)) && ((repeats).Sign() == 0)) && ((suction).Cmp(_dafny.IntOfInt64(-1)) == 0)
	}
}
func (_static *CompanionStruct_Default___) VacuumTargetsMatch(action _dafny.Sequence, rooms _dafny.Int, zones _dafny.Int, point bool) bool {
	return (((!(_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("clean_zones"))) || (((rooms).Sign() == 0) && (!(point)))) && (!(Companion_Default___.VacuumPointAction(action)) || ((((rooms).Sign() == 0) && ((zones).Sign() == 0)) && (point)))) && (!(!_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("clean_zones"))) || ((zones).Sign() == 0))) && (!(!(Companion_Default___.VacuumPointAction(action))) || (!(point)))
}
func (_static *CompanionStruct_Default___) ZoneInside(zone _dafny.Tuple, bounds _dafny.Tuple) bool {
	return (((((((*(bounds).IndexInt(0)).(_dafny.Int)).Cmp((*(zone).IndexInt(0)).(_dafny.Int)) <= 0) && ((((*(zone).IndexInt(0)).(_dafny.Int)).Plus(Companion_Default___.MinVacuumZoneSide())).Cmp((*(zone).IndexInt(2)).(_dafny.Int)) <= 0)) && (((*(zone).IndexInt(2)).(_dafny.Int)).Cmp((*(bounds).IndexInt(2)).(_dafny.Int)) <= 0)) && (((*(bounds).IndexInt(1)).(_dafny.Int)).Cmp((*(zone).IndexInt(1)).(_dafny.Int)) <= 0)) && ((((*(zone).IndexInt(1)).(_dafny.Int)).Plus(Companion_Default___.MinVacuumZoneSide())).Cmp((*(zone).IndexInt(3)).(_dafny.Int)) <= 0)) && (((*(zone).IndexInt(3)).(_dafny.Int)).Cmp((*(bounds).IndexInt(3)).(_dafny.Int)) <= 0)
}
func (_static *CompanionStruct_Default___) ValidVacuumZones(zones _dafny.Sequence, bounds _dafny.Tuple, repeats _dafny.Int, suction _dafny.Int) bool {
	return ((((_dafny.One).Cmp(_dafny.IntOfUint32((zones).Cardinality())) <= 0) && ((_dafny.IntOfUint32((zones).Cardinality())).Cmp(Companion_Default___.MaxVacuumZones()) <= 0)) && (_dafny.Quantifier((zones).UniqueElements(), true, func(_forall_var_0 _dafny.Tuple) bool {
		var _0_z _dafny.Tuple
		_0_z = interface{}(_forall_var_0).(_dafny.Tuple)
		return !(_dafny.Companion_Sequence_.Contains(zones, _0_z)) || (Companion_Default___.ZoneInside(_0_z, bounds))
	}))) && (Companion_Default___.ValidPassesAndSuction(repeats, suction))
}
func (_static *CompanionStruct_Default___) ValidVacuumSpot(x _dafny.Int, y _dafny.Int, bounds _dafny.Tuple, repeats _dafny.Int, suction _dafny.Int) bool {
	return (((((*(bounds).IndexInt(0)).(_dafny.Int)).Cmp(x) <= 0) && ((x).Cmp((*(bounds).IndexInt(2)).(_dafny.Int)) <= 0)) && ((((*(bounds).IndexInt(1)).(_dafny.Int)).Cmp(y) <= 0) && ((y).Cmp((*(bounds).IndexInt(3)).(_dafny.Int)) <= 0))) && (Companion_Default___.ValidPassesAndSuction(repeats, suction))
}
func (_static *CompanionStruct_Default___) ValidVacuumGoTo(x _dafny.Int, y _dafny.Int, bounds _dafny.Tuple, repeats _dafny.Int, suction _dafny.Int) bool {
	return ((((((*(bounds).IndexInt(0)).(_dafny.Int)).Cmp(x) <= 0) && ((x).Cmp((*(bounds).IndexInt(2)).(_dafny.Int)) <= 0)) && ((((*(bounds).IndexInt(1)).(_dafny.Int)).Cmp(y) <= 0) && ((y).Cmp((*(bounds).IndexInt(3)).(_dafny.Int)) <= 0))) && ((repeats).Sign() == 0)) && ((suction).Cmp(_dafny.IntOfInt64(-1)) == 0)
}
func (_static *CompanionStruct_Default___) ValidVacuumMove(rotation _dafny.Int, velocity _dafny.Int) bool {
	return ((((_dafny.IntOfInt64(-360)).Cmp(rotation) <= 0) && ((rotation).Cmp(_dafny.IntOfInt64(360)) <= 0)) && (((_dafny.IntOfInt64(-600)).Cmp(velocity) <= 0) && ((velocity).Cmp(_dafny.IntOfInt64(600)) <= 0))) && (((rotation).Sign() != 0) || ((velocity).Sign() != 0))
}
func (_static *CompanionStruct_Default___) ValidVacuumObstacle(index _dafny.Int, known _dafny.Sequence) bool {
	return ((index).Sign() == 1) && (_dafny.Companion_Sequence_.Contains(known, index))
}
func (_static *CompanionStruct_Default___) OptionAccepts(o _dafny.Tuple, value _dafny.Int) bool {
	if (_dafny.IntOfUint32(((*(o).IndexInt(4)).(_dafny.Sequence)).Cardinality())).Sign() == 1 {
		return _dafny.Companion_Sequence_.Contains((*(o).IndexInt(4)).(_dafny.Sequence), value)
	} else {
		return ((((*(o).IndexInt(3)).(_dafny.Int)).Sign() == 1) && ((((*(o).IndexInt(1)).(_dafny.Int)).Cmp(value) <= 0) && ((value).Cmp((*(o).IndexInt(2)).(_dafny.Int)) <= 0))) && ((((value).Minus((*(o).IndexInt(1)).(_dafny.Int))).Modulo((*(o).IndexInt(3)).(_dafny.Int))).Sign() == 0)
	}
}
func (_static *CompanionStruct_Default___) ValidVacuumOption(name _dafny.Sequence, value _dafny.Int, options _dafny.Sequence) bool {
	return _dafny.Quantifier((options).UniqueElements(), false, func(_exists_var_0 _dafny.Tuple) bool {
		var _0_o _dafny.Tuple
		_0_o = interface{}(_exists_var_0).(_dafny.Tuple)
		return (_dafny.Companion_Sequence_.Contains(options, _0_o)) && ((_dafny.Companion_Sequence_.Equal((*(_0_o).IndexInt(0)).(_dafny.Sequence), name)) && (Companion_Default___.OptionAccepts(_0_o, value)))
	})
}
func (_static *CompanionStruct_Default___) ValidVacuumButton(name _dafny.Sequence, known _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.Contains(known, name)
}
func (_static *CompanionStruct_Default___) ValidVacuumMapAction(action _dafny.Sequence, mapId _dafny.Int, known _dafny.Sequence, nameLength _dafny.Int, backup _dafny.Int, backups _dafny.Int) bool {
	if _dafny.Companion_Sequence_.Contains(_dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("request"), _dafny.UnicodeSeqOfUtf8Bytes("save_temporary"), _dafny.UnicodeSeqOfUtf8Bytes("discard_temporary")), action) {
		return (((mapId).Sign() == 0) && ((nameLength).Sign() == 0)) && ((backup).Sign() == 0)
	} else if _dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("rename")) {
		return ((_dafny.Companion_Sequence_.Contains(known, mapId)) && (((_dafny.One).Cmp(nameLength) <= 0) && ((nameLength).Cmp(_dafny.IntOfInt64(32)) <= 0))) && ((backup).Sign() == 0)
	} else if _dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("restore")) {
		return ((_dafny.Companion_Sequence_.Contains(known, mapId)) && ((nameLength).Sign() == 0)) && (((_dafny.One).Cmp(backup) <= 0) && ((backup).Cmp(backups) <= 0))
	} else if _dafny.Companion_Sequence_.Contains(_dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("select"), _dafny.UnicodeSeqOfUtf8Bytes("delete"), _dafny.UnicodeSeqOfUtf8Bytes("backup"), _dafny.UnicodeSeqOfUtf8Bytes("replace_temporary")), action) {
		return ((_dafny.Companion_Sequence_.Contains(known, mapId)) && ((nameLength).Sign() == 0)) && ((backup).Sign() == 0)
	} else {
		return false
	}
}
func (_static *CompanionStruct_Default___) DistinctKnown(rooms _dafny.Sequence, known _dafny.Sequence) bool {
	return (Companion_Default___.DistinctInts(rooms)) && (_dafny.Quantifier((rooms).UniqueElements(), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_r _dafny.Int
		_0_r = interface{}(_forall_var_0).(_dafny.Int)
		return !(_dafny.Companion_Sequence_.Contains(rooms, _0_r)) || (_dafny.Companion_Sequence_.Contains(known, _0_r))
	}))
}
func (_static *CompanionStruct_Default___) ValidVacuumRoomAction(action _dafny.Sequence, rooms _dafny.Sequence, known _dafny.Sequence, nameLength _dafny.Int, roomType _dafny.Int, types _dafny.Sequence, hasLine bool) bool {
	return ((Companion_Default___.DistinctKnown(rooms, known)) && ((hasLine) == (_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("split"))))) && (func() bool {
		var _source0 _dafny.Sequence = action
		_ = _source0
		{
			if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("rename")) {
				return (((_dafny.IntOfUint32((rooms).Cardinality())).Cmp(_dafny.One) == 0) && (((_dafny.One).Cmp(nameLength) <= 0) && ((nameLength).Cmp(_dafny.IntOfInt64(32)) <= 0))) && ((roomType).Sign() == 0)
			}
		}
		{
			if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("set_type")) {
				return (((_dafny.IntOfUint32((rooms).Cardinality())).Cmp(_dafny.One) == 0) && ((nameLength).Sign() == 0)) && (_dafny.Companion_Sequence_.Contains(types, roomType))
			}
		}
		{
			if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("merge")) {
				return (((_dafny.IntOfUint32((rooms).Cardinality())).Cmp(_dafny.IntOfInt64(2)) == 0) && ((nameLength).Sign() == 0)) && ((roomType).Sign() == 0)
			}
		}
		{
			if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("split")) {
				return (((_dafny.IntOfUint32((rooms).Cardinality())).Cmp(_dafny.One) == 0) && ((nameLength).Sign() == 0)) && ((roomType).Sign() == 0)
			}
		}
		{
			if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("order")) {
				return ((((_dafny.IntOfUint32((rooms).Cardinality())).Sign() == 0) || ((_dafny.IntOfUint32((rooms).Cardinality())).Cmp(_dafny.IntOfUint32((known).Cardinality())) == 0)) && ((nameLength).Sign() == 0)) && ((roomType).Sign() == 0)
			}
		}
		{
			if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("hide")) {
				return ((nameLength).Sign() == 0) && ((roomType).Sign() == 0)
			}
		}
		{
			return false
		}
	}())
}
func (_static *CompanionStruct_Default___) ValidVacuumLine(line _dafny.Tuple, bounds _dafny.Tuple) bool {
	return (((((((*(bounds).IndexInt(0)).(_dafny.Int)).Cmp((*(line).IndexInt(0)).(_dafny.Int)) <= 0) && (((*(line).IndexInt(0)).(_dafny.Int)).Cmp((*(bounds).IndexInt(2)).(_dafny.Int)) <= 0)) && ((((*(bounds).IndexInt(0)).(_dafny.Int)).Cmp((*(line).IndexInt(2)).(_dafny.Int)) <= 0) && (((*(line).IndexInt(2)).(_dafny.Int)).Cmp((*(bounds).IndexInt(2)).(_dafny.Int)) <= 0))) && ((((*(bounds).IndexInt(1)).(_dafny.Int)).Cmp((*(line).IndexInt(1)).(_dafny.Int)) <= 0) && (((*(line).IndexInt(1)).(_dafny.Int)).Cmp((*(bounds).IndexInt(3)).(_dafny.Int)) <= 0))) && ((((*(bounds).IndexInt(1)).(_dafny.Int)).Cmp((*(line).IndexInt(3)).(_dafny.Int)) <= 0) && (((*(line).IndexInt(3)).(_dafny.Int)).Cmp((*(bounds).IndexInt(3)).(_dafny.Int)) <= 0))) && ((((*(line).IndexInt(0)).(_dafny.Int)).Cmp((*(line).IndexInt(2)).(_dafny.Int)) != 0) || (((*(line).IndexInt(1)).(_dafny.Int)).Cmp((*(line).IndexInt(3)).(_dafny.Int)) != 0))
}
func (_static *CompanionStruct_Default___) ValidVacuumRoomOption(room _dafny.Int, known _dafny.Sequence, name _dafny.Sequence, value _dafny.Int, options _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Contains(known, room)) && (Companion_Default___.ValidVacuumOption(name, value, options))
}
func (_static *CompanionStruct_Default___) ItemInside(item _dafny.Tuple, bounds _dafny.Tuple) bool {
	return ((((((*(bounds).IndexInt(0)).(_dafny.Int)).Cmp((*(item).IndexInt(0)).(_dafny.Int)) <= 0) && (((*(item).IndexInt(0)).(_dafny.Int)).Cmp((*(bounds).IndexInt(2)).(_dafny.Int)) <= 0)) && ((((*(bounds).IndexInt(0)).(_dafny.Int)).Cmp((*(item).IndexInt(2)).(_dafny.Int)) <= 0) && (((*(item).IndexInt(2)).(_dafny.Int)).Cmp((*(bounds).IndexInt(2)).(_dafny.Int)) <= 0))) && ((((*(bounds).IndexInt(1)).(_dafny.Int)).Cmp((*(item).IndexInt(1)).(_dafny.Int)) <= 0) && (((*(item).IndexInt(1)).(_dafny.Int)).Cmp((*(bounds).IndexInt(3)).(_dafny.Int)) <= 0))) && ((((*(bounds).IndexInt(1)).(_dafny.Int)).Cmp((*(item).IndexInt(3)).(_dafny.Int)) <= 0) && (((*(item).IndexInt(3)).(_dafny.Int)).Cmp((*(bounds).IndexInt(3)).(_dafny.Int)) <= 0))
}
func (_static *CompanionStruct_Default___) ItemShape(element _dafny.Sequence, item _dafny.Tuple) bool {
	if _dafny.Companion_Sequence_.Contains(Companion_Default___.MapRectElements(), element) {
		return (((*(item).IndexInt(0)).(_dafny.Int)).Cmp((*(item).IndexInt(2)).(_dafny.Int)) < 0) && (((*(item).IndexInt(1)).(_dafny.Int)).Cmp((*(item).IndexInt(3)).(_dafny.Int)) < 0)
	} else if _dafny.Companion_Sequence_.Contains(Companion_Default___.MapLineElements(), element) {
		return (((*(item).IndexInt(0)).(_dafny.Int)).Cmp((*(item).IndexInt(2)).(_dafny.Int)) != 0) || (((*(item).IndexInt(1)).(_dafny.Int)).Cmp((*(item).IndexInt(3)).(_dafny.Int)) != 0)
	} else {
		return (((*(item).IndexInt(0)).(_dafny.Int)).Cmp((*(item).IndexInt(2)).(_dafny.Int)) == 0) && (((*(item).IndexInt(1)).(_dafny.Int)).Cmp((*(item).IndexInt(3)).(_dafny.Int)) == 0)
	}
}
func (_static *CompanionStruct_Default___) ValidVacuumMapEdit(element _dafny.Sequence, items _dafny.Sequence, bounds _dafny.Tuple) bool {
	return (((_dafny.Companion_Sequence_.Contains(_dafny.Companion_Sequence_.Concatenate(_dafny.Companion_Sequence_.Concatenate(Companion_Default___.MapRectElements(), Companion_Default___.MapLineElements()), Companion_Default___.MapPointElements()), element)) && ((_dafny.IntOfUint32((items).Cardinality())).Cmp(_dafny.IntOfInt64(30)) <= 0)) && (!(_dafny.Companion_Sequence_.Equal(element, _dafny.UnicodeSeqOfUtf8Bytes("router_position"))) || ((_dafny.IntOfUint32((items).Cardinality())).Cmp(_dafny.One) == 0))) && (_dafny.Quantifier((items).UniqueElements(), true, func(_forall_var_0 _dafny.Tuple) bool {
		var _0_item _dafny.Tuple
		_0_item = interface{}(_forall_var_0).(_dafny.Tuple)
		return !(_dafny.Companion_Sequence_.Contains(items, _0_item)) || ((Companion_Default___.ItemInside(_0_item, bounds)) && (Companion_Default___.ItemShape(element, _0_item)))
	}))
}
func (_static *CompanionStruct_Default___) ValidVacuumPath(points _dafny.Sequence, bounds _dafny.Tuple) bool {
	return (((_dafny.One).Cmp(_dafny.IntOfUint32((points).Cardinality())) <= 0) && ((_dafny.IntOfUint32((points).Cardinality())).Cmp(_dafny.IntOfInt64(20)) <= 0)) && (_dafny.Quantifier((points).UniqueElements(), true, func(_forall_var_0 _dafny.Tuple) bool {
		var _0_p _dafny.Tuple
		_0_p = interface{}(_forall_var_0).(_dafny.Tuple)
		return !(_dafny.Companion_Sequence_.Contains(points, _0_p)) || (((((*(bounds).IndexInt(0)).(_dafny.Int)).Cmp((*(_0_p).IndexInt(0)).(_dafny.Int)) <= 0) && (((*(_0_p).IndexInt(0)).(_dafny.Int)).Cmp((*(bounds).IndexInt(2)).(_dafny.Int)) <= 0)) && ((((*(bounds).IndexInt(1)).(_dafny.Int)).Cmp((*(_0_p).IndexInt(1)).(_dafny.Int)) <= 0) && (((*(_0_p).IndexInt(1)).(_dafny.Int)).Cmp((*(bounds).IndexInt(3)).(_dafny.Int)) <= 0)))
	}))
}
func (_static *CompanionStruct_Default___) VacuumJobFinished(previous _dafny.Sequence, current _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Contains(Companion_Default___.VacuumWorkingStates(), previous)) && (_dafny.Companion_Sequence_.Contains(Companion_Default___.VacuumDoneStates(), current))
}
func (_static *CompanionStruct_Default___) VacuumNewError(previous _dafny.Sequence, current _dafny.Sequence) bool {
	return (_dafny.Companion_Sequence_.Equal(previous, _dafny.UnicodeSeqOfUtf8Bytes(""))) && (!_dafny.Companion_Sequence_.Equal(current, _dafny.UnicodeSeqOfUtf8Bytes("")))
}
func (_static *CompanionStruct_Default___) VacuumPartWorn(previous _dafny.Int, current _dafny.Int, threshold _dafny.Int) bool {
	return ((previous).Cmp(threshold) >= 0) && ((current).Cmp(threshold) < 0)
}
func (_static *CompanionStruct_Default___) ValidVacuumShortcut(action _dafny.Sequence, id _dafny.Int, known _dafny.Sequence, nameLength _dafny.Int) bool {
	return ((_dafny.Companion_Sequence_.Contains(_dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("start"), _dafny.UnicodeSeqOfUtf8Bytes("rename"), _dafny.UnicodeSeqOfUtf8Bytes("delete")), action)) && (_dafny.Companion_Sequence_.Contains(known, id))) && ((func() bool {
		if _dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("rename")) {
			return ((_dafny.One).Cmp(nameLength) <= 0) && ((nameLength).Cmp(_dafny.IntOfInt64(32)) <= 0)
		}
		return (nameLength).Sign() == 0
	})())
}
func (_static *CompanionStruct_Default___) VacuumSettingRange(name _dafny.Sequence) SettingRange {
	var _source0 _dafny.Sequence = name
	_ = _source0
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("cleaning_mode")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(3), false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("suction")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(3), false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("mop_wetness")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(2), false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("volume")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(100), false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("dnd")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.One, false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("dnd_start")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(1439), false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("dnd_end")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(1439), false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("child_lock")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.One, false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("carpet_avoidance")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.One, false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("carpet_recognition")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.One, false)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("room_mode")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(3), true)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("room_suction")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(3), true)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("room_wetness")) {
			return Companion_SettingRange_.Create_Range_(_dafny.Zero, _dafny.IntOfInt64(2), true)
		}
	}
	{
		if (_source0).Equals(_dafny.UnicodeSeqOfUtf8Bytes("room_passes")) {
			return Companion_SettingRange_.Create_Range_(_dafny.One, _dafny.IntOfInt64(3), true)
		}
	}
	{
		return Companion_SettingRange_.Create_NoSetting_()
	}
}
func (_static *CompanionStruct_Default___) VacuumSettingNeedsRoom(name _dafny.Sequence) bool {
	return ((Companion_Default___.VacuumSettingRange(name)).Is_Range()) && ((Companion_Default___.VacuumSettingRange(name)).Dtor_perRoom())
}
func (_static *CompanionStruct_Default___) ValidVacuumSetting(name _dafny.Sequence, value _dafny.Int, room _dafny.Int, known _dafny.Sequence) bool {
	var _source0 SettingRange = Companion_Default___.VacuumSettingRange(name)
	_ = _source0
	{
		if _source0.Is_NoSetting() {
			return false
		}
	}
	{
		var _0_lo _dafny.Int = _source0.Get_().(SettingRange_Range).Lo
		_ = _0_lo
		var _1_hi _dafny.Int = _source0.Get_().(SettingRange_Range).Hi
		_ = _1_hi
		var _2_perRoom bool = _source0.Get_().(SettingRange_Range).PerRoom
		_ = _2_perRoom
		return (((_0_lo).Cmp(value) <= 0) && ((value).Cmp(_1_hi) <= 0)) && ((func() bool {
			if _2_perRoom {
				return ((room).Sign() == 1) && (_dafny.Companion_Sequence_.Contains(known, room))
			}
			return (room).Sign() == 0
		})())
	}
}
func (_static *CompanionStruct_Default___) ValidVacuumHistoryLimit(limit _dafny.Int) bool {
	return ((_dafny.One).Cmp(limit) <= 0) && ((limit).Cmp(_dafny.IntOfInt64(20)) <= 0)
}
func (_static *CompanionStruct_Default___) HunchRate(s _dafny.Int, f _dafny.Int, ds _dafny.Int, df _dafny.Int) _dafny.Tuple {
	if ((((((s).Sign() != -1) && ((f).Sign() != -1)) && ((ds).Sign() != -1)) && ((df).Sign() != -1)) && (((ds).Plus(df)).Sign() == 1)) && (((((s).Plus(f)).Plus(ds)).Plus(df)).Cmp(_dafny.IntOfInt64(1000000000000)) <= 0) {
		return _dafny.TupleOf(((s).Plus(ds)).Plus(_dafny.One), ((f).Plus(df)).Plus(_dafny.One), true)
	} else {
		return _dafny.TupleOf(_dafny.Zero, _dafny.Zero, false)
	}
}
func (_static *CompanionStruct_Default___) HunchRetry(s _dafny.Int, f _dafny.Int, ds _dafny.Int, df _dafny.Int, source _dafny.Sequence, original _dafny.Sequence) bool {
	return (((s).Cmp(ds) == 0) && ((f).Cmp(df) == 0)) && (_dafny.Companion_Sequence_.Equal(source, original))
}
func (_static *CompanionStruct_Default___) HunchInput(used _dafny.Int, latest _dafny.Int, stale bool) bool {
	return ((!(stale)) && ((used).Cmp(latest) == 0)) && ((used).Sign() == 1)
}
func (_static *CompanionStruct_Default___) HunchKind(kind _dafny.Sequence, op _dafny.Sequence) bool {
	return ((_dafny.Companion_Sequence_.Equal(op, _dafny.UnicodeSeqOfUtf8Bytes("save"))) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes(""), _dafny.UnicodeSeqOfUtf8Bytes("component"))).Contains(kind))) || ((_dafny.Companion_Sequence_.Equal(op, _dafny.UnicodeSeqOfUtf8Bytes("observe"))) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes(""), _dafny.UnicodeSeqOfUtf8Bytes("rate"))).Contains(kind)))
}
func (_static *CompanionStruct_Default___) HunchActive(status _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("active"))
}
func (_static *CompanionStruct_Default___) HunchOpen(status _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.Equal(status, _dafny.UnicodeSeqOfUtf8Bytes("open"))
}
func (_static *CompanionStruct_Default___) HunchWorth(net _dafny.Int) bool {
	return (net).Sign() == 1
}
func (_static *CompanionStruct_Default___) HunchBounds(lo _dafny.Int, mid _dafny.Int, hi _dafny.Int) bool {
	return ((((lo).Sign() != -1) && ((lo).Cmp(mid) <= 0)) && ((mid).Cmp(hi) <= 0)) && ((hi).Cmp(_dafny.IntOfInt64(10000)) <= 0)
}
func (_static *CompanionStruct_Default___) HunchRisk(y _dafny.Int, n _dafny.Int, lo _dafny.Int, mid _dafny.Int, hi _dafny.Int, worst bool) _dafny.Int {
	var _0_q _dafny.Int = (func() _dafny.Int {
		if !(worst) {
			return mid
		}
		return (func() _dafny.Int {
			if (y).Cmp(n) > 0 {
				return hi
			}
			return lo
		})()
	})()
	_ = _0_q
	return ((n).Times(_dafny.IntOfInt64(10000))).Plus((_0_q).Times((y).Minus(n)))
}
func (_static *CompanionStruct_Default___) HunchBest(values _dafny.Sequence) _dafny.Int {
	var best _dafny.Int = _dafny.Zero
	_ = best
	if (_dafny.IntOfUint32((values).Cardinality())).Sign() == 0 {
		best = _dafny.IntOfInt64(-1)
		return best
	}
	best = _dafny.Zero
	var _0_i _dafny.Int
	_ = _0_i
	_0_i = _dafny.One
	for (_0_i).Cmp(_dafny.IntOfUint32((values).Cardinality())) < 0 {
		if ((values).Select((_0_i).Uint32()).(_dafny.Int)).Cmp((values).Select((best).Uint32()).(_dafny.Int)) < 0 {
			best = _0_i
		}
		_0_i = (_0_i).Plus(_dafny.One)
	}
	return best
}
func (_static *CompanionStruct_Default___) CanPrepareUpgrade(browserAvailable bool, oauth bool, bearer bool) bool {
	return (browserAvailable) && ((oauth) || (bearer))
}
func (_static *CompanionStruct_Default___) HunchBatchSize(n _dafny.Int) bool {
	return ((_dafny.One).Cmp(n) <= 0) && ((n).Cmp(_dafny.IntOfInt64(12)) <= 0)
}
func (_static *CompanionStruct_Default___) HunchBatchOp(op _dafny.Sequence) bool {
	return (_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("save"), _dafny.UnicodeSeqOfUtf8Bytes("observe"))).Contains(op)
}
func (_static *CompanionStruct_Default___) HunchSocketOp(op _dafny.Sequence) bool {
	return (Companion_Default___.HunchBatchOp(op)) || ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("batch"), _dafny.UnicodeSeqOfUtf8Bytes("search"), _dafny.UnicodeSeqOfUtf8Bytes("recall"), _dafny.UnicodeSeqOfUtf8Bytes("history"), _dafny.UnicodeSeqOfUtf8Bytes("investigate"), _dafny.UnicodeSeqOfUtf8Bytes("delete_preview"), _dafny.UnicodeSeqOfUtf8Bytes("delete_stage"))).Contains(op))
}
func (_static *CompanionStruct_Default___) HunchReviewSpace(n _dafny.Int) bool {
	return ((n).Sign() != -1) && ((n).Cmp(_dafny.IntOfInt64(128)) < 0)
}
func (_static *CompanionStruct_Default___) HunchReviewActive(now _dafny.Int, expires _dafny.Int) bool {
	return (now).Cmp(expires) < 0
}
func (_static *CompanionStruct_Default___) HunchCanApply(op _dafny.Sequence, reviewed bool, target _dafny.Sequence, typed _dafny.Sequence) bool {
	return ((_dafny.Companion_Sequence_.Equal(op, _dafny.UnicodeSeqOfUtf8Bytes("delete_apply"))) && (reviewed)) && (Companion_Default___.HunchConfirm(target, typed))
}
func (_static *CompanionStruct_Default___) HunchDeleteSelector(key _dafny.Sequence, prefix _dafny.Sequence) bool {
	return ((!_dafny.Companion_Sequence_.Equal(key, _dafny.UnicodeSeqOfUtf8Bytes(""))) && (_dafny.Companion_Sequence_.Equal(prefix, _dafny.UnicodeSeqOfUtf8Bytes("")))) || (((_dafny.Companion_Sequence_.Equal(key, _dafny.UnicodeSeqOfUtf8Bytes(""))) && ((_dafny.IntOfUint32((prefix).Cardinality())).Cmp(_dafny.One) > 0)) && (((prefix).Select(((_dafny.IntOfUint32((prefix).Cardinality())).Minus(_dafny.One)).Uint32()).(_dafny.CodePoint)) == (_dafny.CodePoint('/'))))
}
func (_static *CompanionStruct_Default___) HunchDeleteSize(keys _dafny.Int, links _dafny.Int) bool {
	return (((keys).Sign() == 1) && ((keys).Cmp(_dafny.IntOfInt64(50)) <= 0)) && (((links).Sign() != -1) && ((links).Cmp(_dafny.IntOfInt64(200)) <= 0))
}
func (_static *CompanionStruct_Default___) HunchDeleteReady(expected _dafny.Sequence, actual _dafny.Sequence, blockers _dafny.Int) bool {
	return ((!_dafny.Companion_Sequence_.Equal(expected, _dafny.UnicodeSeqOfUtf8Bytes(""))) && (_dafny.Companion_Sequence_.Equal(expected, actual))) && ((blockers).Sign() == 0)
}
func (_static *CompanionStruct_Default___) HunchDeleteExternal(child _dafny.Sequence, key _dafny.Sequence, prefix _dafny.Sequence) bool {
	return (!_dafny.Companion_Sequence_.Equal(child, key)) && (!((!_dafny.Companion_Sequence_.Equal(prefix, _dafny.UnicodeSeqOfUtf8Bytes(""))) && (_dafny.Companion_Sequence_.IsPrefixOf(prefix, child))))
}
func (_static *CompanionStruct_Default___) HunchScratch(key _dafny.Sequence) bool {
	return _dafny.Companion_Sequence_.IsPrefixOf(_dafny.UnicodeSeqOfUtf8Bytes("scratch/"), key)
}
func (_static *CompanionStruct_Default___) HunchLink(childTemporary bool, parentTemporary bool) bool {
	return (!(childTemporary)) && (!(parentTemporary))
}
func (_static *CompanionStruct_Default___) HunchConfirm(key _dafny.Sequence, typed _dafny.Sequence) bool {
	return (!_dafny.Companion_Sequence_.Equal(key, _dafny.UnicodeSeqOfUtf8Bytes(""))) && (_dafny.Companion_Sequence_.Equal(key, typed))
}
func (_static *CompanionStruct_Default___) HunchEphemeral(key _dafny.Sequence, version _dafny.Int, flagged bool) bool {
	return (Companion_Default___.HunchScratch(key)) && (((version).Sign() == 0) || (flagged))
}
func (_static *CompanionStruct_Default___) HunchExpiryMS(updated _dafny.Int) _dafny.Int {
	return (updated).Plus(_dafny.IntOfInt64(86400000))
}
func (_static *CompanionStruct_Default___) HunchExpired(key _dafny.Sequence, age _dafny.Int) bool {
	return (Companion_Default___.HunchScratch(key)) && ((age).Cmp(Companion_Default___.HunchExpiryMS(_dafny.Zero)) >= 0)
}
func (_static *CompanionStruct_Default___) HunchVerified(op _dafny.Sequence, requested bool) bool {
	return (_dafny.Companion_Sequence_.Equal(op, _dafny.UnicodeSeqOfUtf8Bytes("edit"))) && (requested)
}
func (_static *CompanionStruct_Default___) HunchOrigin(verified bool, rate bool, derived bool) _dafny.Sequence {
	if verified {
		return _dafny.UnicodeSeqOfUtf8Bytes("verified")
	} else if rate {
		return _dafny.UnicodeSeqOfUtf8Bytes("observed")
	} else if derived {
		return _dafny.UnicodeSeqOfUtf8Bytes("derived")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("assumed")
	}
}
func (_static *CompanionStruct_Default___) HunchDelete(expected _dafny.Int, current _dafny.Int, children _dafny.Int) bool {
	return (((expected).Cmp(current) == 0) && ((current).Sign() == 1)) && ((children).Sign() == 0)
}
func (_static *CompanionStruct_Default___) HunchExampleAction(action _dafny.Sequence, loss _dafny.Int, perfect _dafny.Int, yes _dafny.Sequence, no _dafny.Sequence) bool {
	return ((((_dafny.Companion_Sequence_.Equal(action, _dafny.UnicodeSeqOfUtf8Bytes("local triage"))) && ((loss).Cmp(_dafny.IntOfInt64(11000)) == 0)) && ((perfect).Cmp(_dafny.IntOfInt64(10000)) == 0)) && (_dafny.Companion_Sequence_.Equal(yes, action))) && (_dafny.Companion_Sequence_.Equal(no, action))
}
func (_static *CompanionStruct_Default___) HunchSelfTest(name _dafny.Sequence, vc _dafny.Int, vr _dafny.Int, cc _dafny.Int, cr _dafny.Int, vb _dafny.Int, cb _dafny.Int) bool {
	return ((((((_dafny.Companion_Sequence_.Equal(name, _dafny.UnicodeSeqOfUtf8Bytes("Vendor probe fails"))) && ((vc).Cmp(_dafny.IntOfInt64(6740)) == 0)) && ((vr).Cmp(_dafny.IntOfInt64(4225)) == 0)) && ((cc).Cmp(_dafny.IntOfInt64(-1000)) == 0)) && ((cr).Cmp(_dafny.IntOfInt64(-1000)) == 0)) && ((cb).Cmp(_dafny.IntOfInt64(780)) == 0)) && ((vb).Cmp(_dafny.IntOfInt64(346)) == 0)
}
func (_static *CompanionStruct_Default___) ValidRoutineWrite(expected _dafny.Int, current _dafny.Int, choice _dafny.Sequence) bool {
	return (((expected).Sign() != -1) && (((current).Sign() != -1) && ((current).Cmp(_dafny.IntOfInt64(9223372036854775807)) < 0))) && ((_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("start"), _dafny.UnicodeSeqOfUtf8Bytes("replace"), _dafny.UnicodeSeqOfUtf8Bytes("queue"))).Contains(choice))
}
func (_static *CompanionStruct_Default___) RoutineWrite(expected _dafny.Int, current _dafny.Int, running bool, choice _dafny.Sequence, replay bool, identical bool) _dafny.Sequence {
	if replay {
		if identical {
			return _dafny.UnicodeSeqOfUtf8Bytes("replay")
		} else {
			return _dafny.UnicodeSeqOfUtf8Bytes("reused")
		}
	} else if !(Companion_Default___.ValidRoutineWrite(expected, current, choice)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("invalid")
	} else if (expected).Cmp(current) != 0 {
		return _dafny.UnicodeSeqOfUtf8Bytes("stale")
	} else if (running) && (_dafny.Companion_Sequence_.Equal(choice, _dafny.UnicodeSeqOfUtf8Bytes("start"))) {
		return _dafny.UnicodeSeqOfUtf8Bytes("conflict")
	} else if (!(running)) && (!_dafny.Companion_Sequence_.Equal(choice, _dafny.UnicodeSeqOfUtf8Bytes("start"))) {
		return _dafny.UnicodeSeqOfUtf8Bytes("invalid")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("applied")
	}
}
func (_static *CompanionStruct_Default___) RoutineAdjustWrite(expected _dafny.Int, current _dafny.Int, running bool, scheduled bool, choice _dafny.Sequence, replay bool, identical bool) _dafny.Sequence {
	if replay {
		if identical {
			return _dafny.UnicodeSeqOfUtf8Bytes("replay")
		} else {
			return _dafny.UnicodeSeqOfUtf8Bytes("reused")
		}
	} else if ((((expected).Sign() == -1) || ((current).Sign() == -1)) || ((current).Cmp(_dafny.IntOfInt64(9223372036854775807)) >= 0)) || (!(_dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("extend"), _dafny.UnicodeSeqOfUtf8Bytes("cancel"))).Contains(choice)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("invalid")
	} else if (expected).Cmp(current) != 0 {
		return _dafny.UnicodeSeqOfUtf8Bytes("stale")
	} else if (!(running)) || (scheduled) {
		return _dafny.UnicodeSeqOfUtf8Bytes("invalid")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("applied")
	}
}
func (_static *CompanionStruct_Default___) RoutineAdjustPlan(nameEmpty bool, deadline _dafny.Int, currentDeadline _dafny.Int) bool {
	return ((nameEmpty) && ((deadline).Sign() == 0)) && ((currentDeadline).Sign() == 0)
}
func (_static *CompanionStruct_Default___) RoutineScanBound(now _dafny.Int, end _dafny.Int) bool {
	return ((now).Cmp(end) <= 0) && ((end).Cmp((now).Plus((_dafny.IntOfInt64(65)).Times(_dafny.IntOfInt64(86400000)))) <= 0)
}
func (_static *CompanionStruct_Default___) RoutineScheduleBlocks(now _dafny.Int, end _dafny.Int, start _dafny.Int, finish _dafny.Int, ignoreCurrent bool) bool {
	return (((now).Cmp(finish) < 0) && ((start).Cmp(end) < 0)) && (!((ignoreCurrent) && (((start).Cmp(now) <= 0) && ((now).Cmp(finish) < 0))))
}
func (_static *CompanionStruct_Default___) RoutineEnd(start _dafny.Int, duration _dafny.Int, deadline _dafny.Int) _dafny.Int {
	if (start).Sign() == -1 {
		return _dafny.Zero
	} else if ((deadline).Sign() == 0) && (((duration).Sign() == 1) && ((duration).Cmp((_dafny.IntOfInt64(9223372036854775807)).Minus(start)) <= 0)) {
		return (start).Plus(duration)
	} else if ((duration).Sign() == 0) && (((start).Cmp(deadline) < 0) && ((deadline).Cmp(_dafny.IntOfInt64(9223372036854775807)) <= 0)) {
		return deadline
	} else {
		return _dafny.Zero
	}
}
func (_static *CompanionStruct_Default___) RoutineMinutes(minutes _dafny.Int) bool {
	return ((minutes).Sign() == 1) && ((minutes).Cmp(_dafny.IntOfInt64(1441)) < 0)
}
func (_static *CompanionStruct_Default___) RoutineQueueFits(count _dafny.Int) bool {
	return ((count).Sign() != -1) && ((count).Cmp(_dafny.IntOfInt64(65)) < 0)
}
func (_static *CompanionStruct_Default___) PlanRevision(expected _dafny.Int, current _dafny.Int) bool {
	return ((expected).Cmp(current) == 0) && (((current).Sign() != -1) && ((current).Cmp(_dafny.IntOfInt64(9223372036854775807)) < 0))
}
func (_static *CompanionStruct_Default___) RoutineDay(weekday _dafny.Int, mask _dafny.Int, holiday bool, skipHolidays bool) bool {
	var _0_bits _dafny.Sequence = _dafny.SeqOf(_dafny.One, _dafny.IntOfInt64(2), _dafny.IntOfInt64(4), _dafny.IntOfInt64(8), _dafny.IntOfInt64(16), _dafny.IntOfInt64(32), _dafny.IntOfInt64(64))
	_ = _0_bits
	return ((((!(skipHolidays)) || (!(holiday))) && (((weekday).Sign() != -1) && ((weekday).Cmp(_dafny.IntOfUint32((_0_bits).Cardinality())) < 0))) && (((mask).Sign() == 1) && ((mask).Cmp(_dafny.IntOfInt64(128)) < 0))) && ((((mask).DivBy((_0_bits).Select((weekday).Uint32()).(_dafny.Int))).Modulo(_dafny.IntOfInt64(2))).Cmp(_dafny.One) == 0)
}
func (_static *CompanionStruct_Default___) SchoolRoutineDay(weekday _dafny.Int, mask _dafny.Int, holiday bool, skipHolidays bool, schoolBreak bool, skipSchool bool) bool {
	return ((!(skipSchool)) || (!(schoolBreak))) && (Companion_Default___.RoutineDay(weekday, mask, holiday, skipHolidays))
}
func (_static *CompanionStruct_Default___) PrepTotal(steps _dafny.Sequence) _dafny.Int {
	var _0___accumulator _dafny.Int = _dafny.Zero
	_ = _0___accumulator
	goto TAIL_CALL_START
TAIL_CALL_START:
	if (_dafny.IntOfUint32((steps).Cardinality())).Sign() == 0 {
		return (_dafny.Zero).Plus(_0___accumulator)
	} else {
		_0___accumulator = (_0___accumulator).Plus((steps).Select(0).(_dafny.Int))
		var _in0 _dafny.Sequence = (steps).Drop(1)
		_ = _in0
		steps = _in0
		goto TAIL_CALL_START
	}
}
func (_static *CompanionStruct_Default___) PrepFits(endMinute _dafny.Int, steps _dafny.Sequence) bool {
	return (((Companion_Default___.RoutineMinutes(endMinute)) && (((_dafny.One).Cmp(_dafny.IntOfUint32((steps).Cardinality())) <= 0) && ((_dafny.IntOfUint32((steps).Cardinality())).Cmp(_dafny.IntOfInt64(12)) <= 0))) && (_dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((steps).Cardinality())), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_forall_var_0).(_dafny.Int)
		return !(((_0_i).Sign() != -1) && ((_0_i).Cmp(_dafny.IntOfUint32((steps).Cardinality())) < 0)) || (((steps).Select((_0_i).Uint32()).(_dafny.Int)).Sign() == 1)
	}))) && ((Companion_Default___.PrepTotal(steps)).Cmp(endMinute) <= 0)
}
func (_static *CompanionStruct_Default___) ValidPrepStarts(starts _dafny.Sequence, steps _dafny.Sequence, endMinute _dafny.Int) bool {
	return _dafny.Quantifier(_dafny.IntegerRange(_dafny.Zero, _dafny.IntOfUint32((steps).Cardinality())), true, func(_forall_var_0 _dafny.Int) bool {
		var _0_i _dafny.Int
		_0_i = interface{}(_forall_var_0).(_dafny.Int)
		return !(((_0_i).Sign() != -1) && ((_0_i).Cmp(_dafny.IntOfUint32((steps).Cardinality())) < 0)) || (((((starts).Select((_0_i).Uint32()).(_dafny.Int)).Sign() != -1) && (((starts).Select((_0_i).Uint32()).(_dafny.Int)).Cmp(endMinute) < 0)) && ((((starts).Select((_0_i).Uint32()).(_dafny.Int)).Plus((steps).Select((_0_i).Uint32()).(_dafny.Int))).Cmp((func() _dafny.Int {
			if ((_0_i).Plus(_dafny.One)).Cmp(_dafny.IntOfUint32((steps).Cardinality())) == 0 {
				return endMinute
			}
			return (starts).Select(((_0_i).Plus(_dafny.One)).Uint32()).(_dafny.Int)
		})()) == 0))
	})
}
func (_static *CompanionStruct_Default___) PrepareRoutine(endMinute _dafny.Int, steps _dafny.Sequence) (bool, _dafny.Sequence) {
	var ok bool = false
	_ = ok
	var starts _dafny.Sequence = _dafny.EmptySeq
	_ = starts
	ok = Companion_Default___.PrepFits(endMinute, steps)
	if !(ok) {
		starts = _dafny.SeqOf()
	} else {
		var _0_first _dafny.Int
		_ = _0_first
		_0_first = (endMinute).Minus(Companion_Default___.PrepTotal(steps))
		if (_dafny.IntOfUint32((steps).Cardinality())).Cmp(_dafny.One) == 0 {
			starts = _dafny.SeqOf(_0_first)
		} else {
			var _1_tail _dafny.Sequence
			_ = _1_tail
			_1_tail = (steps).Drop(1)
			var _2_valid bool
			_ = _2_valid
			var _3_later _dafny.Sequence
			_ = _3_later
			var _out0 bool
			_ = _out0
			var _out1 _dafny.Sequence
			_ = _out1
			_out0, _out1 = Companion_Default___.PrepareRoutine(endMinute, _1_tail)
			_2_valid = _out0
			_3_later = _out1
			starts = _dafny.Companion_Sequence_.Concatenate(_dafny.SeqOf(_0_first), _3_later)
		}
	}
	return ok, starts
}
func (_static *CompanionStruct_Default___) DisplayMinutes(steps _dafny.Sequence) _dafny.Sequence {
	return _dafny.SeqCreate((_dafny.IntOfUint32((steps).Cardinality())).Uint32(), func(coer0 func(_dafny.Int) _dafny.Int) func(_dafny.Int) interface{} {
		return func(arg0 _dafny.Int) interface{} {
			return coer0(arg0)
		}
	}((func(_0_steps _dafny.Sequence) func(_dafny.Int) _dafny.Int {
		return func(_1_i _dafny.Int) _dafny.Int {
			return (func() _dafny.Int {
				if ((_0_steps).Select((_1_i).Uint32()).(_dafny.Int)).Sign() == 0 {
					return Companion_Default___.CueMinutes()
				}
				return (_0_steps).Select((_1_i).Uint32()).(_dafny.Int)
			})()
		}
	})(steps)))
}
func (_static *CompanionStruct_Default___) TimedPrefix(steps _dafny.Sequence) _dafny.Int {
	goto TAIL_CALL_START
TAIL_CALL_START:
	if ((_dafny.IntOfUint32((steps).Cardinality())).Sign() == 0) || (((steps).Select(((_dafny.IntOfUint32((steps).Cardinality())).Minus(_dafny.One)).Uint32()).(_dafny.Int)).Sign() != 0) {
		return _dafny.IntOfUint32((steps).Cardinality())
	} else {
		var _in0 _dafny.Sequence = (steps).Take(((_dafny.IntOfUint32((steps).Cardinality())).Minus(_dafny.One)).Uint32())
		_ = _in0
		steps = _in0
		goto TAIL_CALL_START
	}
}
func (_static *CompanionStruct_Default___) ValidDisplayTemplate(steps _dafny.Sequence) bool {
	return Companion_Default___.PrepFits(_dafny.IntOfInt64(1440), Companion_Default___.DisplayMinutes(steps))
}
func (_static *CompanionStruct_Default___) DisplayEnd(endMinute _dafny.Int, steps _dafny.Sequence) _dafny.Int {
	return (endMinute).Plus((Companion_Default___.CueMinutes()).Times((_dafny.IntOfUint32((steps).Cardinality())).Minus(Companion_Default___.TimedPrefix(steps))))
}
func (_static *CompanionStruct_Default___) PrepareDisplayRoutine(endMinute _dafny.Int, steps _dafny.Sequence) (bool, _dafny.Sequence, _dafny.Sequence) {
	var ok bool = false
	_ = ok
	var starts _dafny.Sequence = _dafny.EmptySeq
	_ = starts
	var ends _dafny.Sequence = _dafny.EmptySeq
	_ = ends
	if !(((endMinute).Sign() != -1) && ((endMinute).Cmp(_dafny.IntOfInt64(1440)) <= 0)) {
		var _rhs0 bool = false
		_ = _rhs0
		var _rhs1 _dafny.Sequence = _dafny.SeqOf()
		_ = _rhs1
		var _rhs2 _dafny.Sequence = _dafny.SeqOf()
		_ = _rhs2
		ok = _rhs0
		starts = _rhs1
		ends = _rhs2
		return ok, starts, ends
	}
	var _0_lengths _dafny.Sequence
	_ = _0_lengths
	_0_lengths = Companion_Default___.DisplayMinutes(steps)
	var _1_finish _dafny.Int
	_ = _1_finish
	_1_finish = Companion_Default___.DisplayEnd(endMinute, steps)
	var _out0 bool
	_ = _out0
	var _out1 _dafny.Sequence
	_ = _out1
	_out0, _out1 = Companion_Default___.PrepareRoutine(_1_finish, _0_lengths)
	ok = _out0
	starts = _out1
	if !(ok) {
		var _rhs3 bool = false
		_ = _rhs3
		var _rhs4 _dafny.Sequence = _dafny.SeqOf()
		_ = _rhs4
		var _rhs5 _dafny.Sequence = _dafny.SeqOf()
		_ = _rhs5
		ok = _rhs3
		starts = _rhs4
		ends = _rhs5
		return ok, starts, ends
	}
	var _2_boundaries _dafny.Sequence
	_ = _2_boundaries
	_2_boundaries = _dafny.Companion_Sequence_.Concatenate(starts, _dafny.SeqOf(_1_finish))
	ends = (_2_boundaries).Drop(1)
	return ok, starts, ends
}
func (_static *CompanionStruct_Default___) PlanActivation(current bool, scheduled bool, same bool) _dafny.Sequence {
	if !(current) {
		return _dafny.UnicodeSeqOfUtf8Bytes("apply")
	} else if !(scheduled) {
		return _dafny.UnicodeSeqOfUtf8Bytes("manual")
	} else if !(same) {
		return _dafny.UnicodeSeqOfUtf8Bytes("active")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("apply")
	}
}
func (_static *CompanionStruct_Default___) HongKongMidnight(instant _dafny.Int) bool {
	return (((instant).Plus(Companion_Default___.HongKongOffsetMs())).Modulo(Companion_Default___.CalendarDayMs())).Sign() == 0
}
func (_static *CompanionStruct_Default___) CalendarInterval(start _dafny.Int, end _dafny.Int) bool {
	return ((((start).Sign() != -1) && ((start).Cmp(end) < 0)) && (((start).Modulo(Companion_Default___.CalendarMinuteMs())).Sign() == 0)) && (((end).Modulo(Companion_Default___.CalendarMinuteMs())).Sign() == 0)
}
func (_static *CompanionStruct_Default___) CalendarCandidate(start _dafny.Int, end _dafny.Int, now _dafny.Int, until _dafny.Int, allDay bool) bool {
	return (((((Companion_Default___.CalendarInterval(start, end)) && (((now).Sign() != -1) && ((now).Cmp(until) < 0))) && ((start).Cmp(until) < 0)) && ((now).Cmp(end) < 0)) && (((end).Minus(start)).Cmp((_dafny.IntOfInt64(31)).Times(Companion_Default___.CalendarDayMs())) <= 0)) && ((!(allDay)) || ((Companion_Default___.HongKongMidnight(start)) && (Companion_Default___.HongKongMidnight(end))))
}
func (_static *CompanionStruct_Default___) IntersectsDay(start _dafny.Int, end _dafny.Int, day _dafny.Int) bool {
	return ((((Companion_Default___.CalendarInterval(start, end)) && ((day).Sign() != -1)) && (((day).Modulo(Companion_Default___.CalendarMinuteMs())).Sign() == 0)) && ((start).Cmp((day).Plus(Companion_Default___.CalendarDayMs())) < 0)) && ((day).Cmp(end) < 0)
}
func (_static *CompanionStruct_Default___) CalendarSlice(start _dafny.Int, end _dafny.Int, day _dafny.Int) (_dafny.Int, _dafny.Int) {
	var from _dafny.Int = _dafny.Zero
	_ = from
	var to _dafny.Int = _dafny.Zero
	_ = to
	if !(Companion_Default___.IntersectsDay(start, end, day)) {
		var _rhs0 _dafny.Int = _dafny.Zero
		_ = _rhs0
		var _rhs1 _dafny.Int = _dafny.Zero
		_ = _rhs1
		from = _rhs0
		to = _rhs1
	} else {
		if (start).Cmp(day) <= 0 {
			from = _dafny.Zero
		} else {
			from = ((start).Minus(day)).DivBy(Companion_Default___.CalendarMinuteMs())
		}
		if (end).Cmp((day).Plus(Companion_Default___.CalendarDayMs())) >= 0 {
			to = _dafny.IntOfInt64(1440)
		} else {
			to = ((end).Minus(day)).DivBy(Companion_Default___.CalendarMinuteMs())
		}
	}
	return from, to
}
func (_static *CompanionStruct_Default___) CalendarTracked(follow bool, end _dafny.Int, now _dafny.Int) bool {
	return (follow) && ((now).Cmp(end) < 0)
}
func (_static *CompanionStruct_Default___) CalendarUpdate(follow bool, live bool, found bool, cancelled bool, sameKind bool, sameTimes bool, eligible bool) _dafny.Sequence {
	if (!(follow)) || (!(live)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("keep")
	} else if !(found) {
		return _dafny.UnicodeSeqOfUtf8Bytes("review")
	} else if cancelled {
		return _dafny.UnicodeSeqOfUtf8Bytes("remove")
	} else if (!(sameKind)) || (!(eligible)) {
		return _dafny.UnicodeSeqOfUtf8Bytes("review")
	} else if sameTimes {
		return _dafny.UnicodeSeqOfUtf8Bytes("keep")
	} else {
		return _dafny.UnicodeSeqOfUtf8Bytes("move")
	}
}
func (_static *CompanionStruct_Default___) VacuumSimpleActions() _dafny.Sequence {
	return _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("start"), _dafny.UnicodeSeqOfUtf8Bytes("pause"), _dafny.UnicodeSeqOfUtf8Bytes("stop"), _dafny.UnicodeSeqOfUtf8Bytes("dock"), _dafny.UnicodeSeqOfUtf8Bytes("locate"), _dafny.UnicodeSeqOfUtf8Bytes("empty_dustbin"), _dafny.UnicodeSeqOfUtf8Bytes("wash_mops"), _dafny.UnicodeSeqOfUtf8Bytes("dry_mops"), _dafny.UnicodeSeqOfUtf8Bytes("stop_drying"))
}
func (_static *CompanionStruct_Default___) VacuumActions() _dafny.Sequence {
	return _dafny.Companion_Sequence_.Concatenate(Companion_Default___.VacuumSimpleActions(), _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("clean_rooms"), _dafny.UnicodeSeqOfUtf8Bytes("clean_zones"), _dafny.UnicodeSeqOfUtf8Bytes("clean_spot"), _dafny.UnicodeSeqOfUtf8Bytes("go_to")))
}
func (_static *CompanionStruct_Default___) InlineTypes() _dafny.Set {
	return _dafny.SetOf(_dafny.UnicodeSeqOfUtf8Bytes("application/pdf"), _dafny.UnicodeSeqOfUtf8Bytes("image/jpeg"), _dafny.UnicodeSeqOfUtf8Bytes("image/png"), _dafny.UnicodeSeqOfUtf8Bytes("image/gif"), _dafny.UnicodeSeqOfUtf8Bytes("image/webp"), _dafny.UnicodeSeqOfUtf8Bytes("text/plain"))
}
func (_static *CompanionStruct_Default___) OAuthWeek() _dafny.Int {
	return (((_dafny.IntOfInt64(7)).Times(_dafny.IntOfInt64(24))).Times(_dafny.IntOfInt64(60))).Times(_dafny.IntOfInt64(60))
}
func (_static *CompanionStruct_Default___) ClipFlavour() _dafny.Sequence {
	return _dafny.UnicodeSeqOfUtf8Bytes(";clip")
}
func (_static *CompanionStruct_Default___) MaxVacuumRooms() _dafny.Int {
	return _dafny.IntOfInt64(32)
}
func (_static *CompanionStruct_Default___) MinVacuumZoneSide() _dafny.Int {
	return _dafny.IntOfInt64(300)
}
func (_static *CompanionStruct_Default___) MaxVacuumZones() _dafny.Int {
	return _dafny.IntOfInt64(5)
}
func (_static *CompanionStruct_Default___) MapRectElements() _dafny.Sequence {
	return _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("no_go_zones"), _dafny.UnicodeSeqOfUtf8Bytes("no_mop_zones"), _dafny.UnicodeSeqOfUtf8Bytes("ramps"), _dafny.UnicodeSeqOfUtf8Bytes("low_lying_areas"), _dafny.UnicodeSeqOfUtf8Bytes("carpets"))
}
func (_static *CompanionStruct_Default___) MapLineElements() _dafny.Sequence {
	return _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("virtual_walls"), _dafny.UnicodeSeqOfUtf8Bytes("virtual_thresholds"), _dafny.UnicodeSeqOfUtf8Bytes("passable_thresholds"), _dafny.UnicodeSeqOfUtf8Bytes("impassable_thresholds"), _dafny.UnicodeSeqOfUtf8Bytes("curtains"))
}
func (_static *CompanionStruct_Default___) MapPointElements() _dafny.Sequence {
	return _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("predefined_points"), _dafny.UnicodeSeqOfUtf8Bytes("router_position"))
}
func (_static *CompanionStruct_Default___) VacuumWorkingStates() _dafny.Sequence {
	return _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("sweeping"), _dafny.UnicodeSeqOfUtf8Bytes("mopping"), _dafny.UnicodeSeqOfUtf8Bytes("sweeping_and_mopping"), _dafny.UnicodeSeqOfUtf8Bytes("returning"), _dafny.UnicodeSeqOfUtf8Bytes("washing"), _dafny.UnicodeSeqOfUtf8Bytes("returning_to_wash"), _dafny.UnicodeSeqOfUtf8Bytes("second_cleaning"), _dafny.UnicodeSeqOfUtf8Bytes("spot_cleaning"), _dafny.UnicodeSeqOfUtf8Bytes("extra_cleaning"), _dafny.UnicodeSeqOfUtf8Bytes("heading_to_extra_cleaning"), _dafny.UnicodeSeqOfUtf8Bytes("shortcut"), _dafny.UnicodeSeqOfUtf8Bytes("initial_deep_cleaning"))
}
func (_static *CompanionStruct_Default___) VacuumDoneStates() _dafny.Sequence {
	return _dafny.SeqOf(_dafny.UnicodeSeqOfUtf8Bytes("charging"), _dafny.UnicodeSeqOfUtf8Bytes("charging_completed"), _dafny.UnicodeSeqOfUtf8Bytes("idle"), _dafny.UnicodeSeqOfUtf8Bytes("drying"), _dafny.UnicodeSeqOfUtf8Bytes("sleeping"))
}
func (_static *CompanionStruct_Default___) CueMinutes() _dafny.Int {
	return _dafny.IntOfInt64(5)
}
func (_static *CompanionStruct_Default___) CalendarMinuteMs() _dafny.Int {
	return _dafny.IntOfInt64(60000)
}
func (_static *CompanionStruct_Default___) CalendarDayMs() _dafny.Int {
	return (_dafny.IntOfInt64(1440)).Times(Companion_Default___.CalendarMinuteMs())
}
func (_static *CompanionStruct_Default___) HongKongOffsetMs() _dafny.Int {
	return ((_dafny.IntOfInt64(8)).Times(_dafny.IntOfInt64(60))).Times(Companion_Default___.CalendarMinuteMs())
}

// End of class Default__

// Definition of datatype SettingRange
type SettingRange struct {
	Data_SettingRange_
}

func (_this SettingRange) Get_() Data_SettingRange_ {
	return _this.Data_SettingRange_
}

type Data_SettingRange_ interface {
	isSettingRange()
}

type CompanionStruct_SettingRange_ struct {
}

var Companion_SettingRange_ = CompanionStruct_SettingRange_{}

type SettingRange_NoSetting struct {
}

func (SettingRange_NoSetting) isSettingRange() {}

func (CompanionStruct_SettingRange_) Create_NoSetting_() SettingRange {
	return SettingRange{SettingRange_NoSetting{}}
}

func (_this SettingRange) Is_NoSetting() bool {
	_, ok := _this.Get_().(SettingRange_NoSetting)
	return ok
}

type SettingRange_Range struct {
	Lo      _dafny.Int
	Hi      _dafny.Int
	PerRoom bool
}

func (SettingRange_Range) isSettingRange() {}

func (CompanionStruct_SettingRange_) Create_Range_(Lo _dafny.Int, Hi _dafny.Int, PerRoom bool) SettingRange {
	return SettingRange{SettingRange_Range{Lo, Hi, PerRoom}}
}

func (_this SettingRange) Is_Range() bool {
	_, ok := _this.Get_().(SettingRange_Range)
	return ok
}

func (CompanionStruct_SettingRange_) Default() SettingRange {
	return Companion_SettingRange_.Create_NoSetting_()
}

func (_this SettingRange) Dtor_lo() _dafny.Int {
	return _this.Get_().(SettingRange_Range).Lo
}

func (_this SettingRange) Dtor_hi() _dafny.Int {
	return _this.Get_().(SettingRange_Range).Hi
}

func (_this SettingRange) Dtor_perRoom() bool {
	return _this.Get_().(SettingRange_Range).PerRoom
}

func (_this SettingRange) String() string {
	switch data := _this.Get_().(type) {
	case nil:
		return "null"
	case SettingRange_NoSetting:
		{
			return "Core.SettingRange.NoSetting"
		}
	case SettingRange_Range:
		{
			return "Core.SettingRange.Range" + "(" + _dafny.String(data.Lo) + ", " + _dafny.String(data.Hi) + ", " + _dafny.String(data.PerRoom) + ")"
		}
	default:
		{
			return "<unexpected>"
		}
	}
}

func (_this SettingRange) Equals(other SettingRange) bool {
	switch data1 := _this.Get_().(type) {
	case SettingRange_NoSetting:
		{
			_, ok := other.Get_().(SettingRange_NoSetting)
			return ok
		}
	case SettingRange_Range:
		{
			data2, ok := other.Get_().(SettingRange_Range)
			return ok && data1.Lo.Cmp(data2.Lo) == 0 && data1.Hi.Cmp(data2.Hi) == 0 && data1.PerRoom == data2.PerRoom
		}
	default:
		{
			return false // unexpected
		}
	}
}

func (_this SettingRange) EqualsGeneric(other interface{}) bool {
	typed, ok := other.(SettingRange)
	return ok && _this.Equals(typed)
}

func Type_SettingRange_() _dafny.TypeDescriptor {
	return type_SettingRange_{}
}

type type_SettingRange_ struct {
}

func (_this type_SettingRange_) Default() interface{} {
	return Companion_SettingRange_.Default()
}

func (_this type_SettingRange_) String() string {
	return "Core.SettingRange"
}
func (_this SettingRange) ParentTraits_() []*_dafny.TraitID {
	return [](*_dafny.TraitID){}
}

var _ _dafny.TraitOffspring = SettingRange{}

// End of datatype SettingRange
