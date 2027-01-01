package main

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/mattyv/nas-search-mcp/internal/vacuum"
)

type robotFields map[string]json.RawMessage

func decodeRobotOperation(body []byte) (string, robotFields, error) {
	envelope := robotObject(body)
	tool := envelope.text("tool")
	args := robotObject(envelope["args"])
	if len(envelope) != 2 || args == nil || tool == "" {
		return "", nil, vacuum.ErrInput
	}
	return tool, args, nil
}

// Require a single JSON object with unique keys. Argument values are scalars
// and numeric arrays; none of the typed vacuum inputs permit nested objects.
func robotObject(data []byte) robotFields {
	if !utf8.Valid(data) {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if start, err := decoder.Token(); err != nil || start != json.Delim('{') {
		return nil
	}
	fields := robotFields{}
	for decoder.More() {
		key, err := decoder.Token()
		name, ok := key.(string)
		if err != nil || !ok || fields[name] != nil {
			return nil
		}
		var value json.RawMessage
		if decoder.Decode(&value) != nil || string(value) == "null" {
			return nil
		}
		fields[name] = value
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') {
		return nil
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil
	}
	return fields
}

func (args robotFields) text(key string) string {
	var s string
	if json.Unmarshal(args[key], &s) != nil {
		return ""
	}
	return s
}

// Use the input struct's JSON tags as the wire schema. A struct unmarshal
// alone accepts case-insensitive fields and silently pads/truncates points.
func (args robotFields) decode(target any) bool {
	fields := reflect.ValueOf(target).Elem()
	consumed := 0
	for i := 0; i < fields.NumField(); i++ {
		key, option, _ := strings.Cut(fields.Type().Field(i).Tag.Get("json"), ",")
		raw, present := args[key]
		if !present {
			if option == "omitempty" {
				continue
			}
			return false
		}
		if !decodeRobotField(raw, fields.Field(i).Addr().Interface()) {
			return false
		}
		consumed++
	}
	return consumed == len(args)
}

// Round-trip each field independently so explicit false, zero and [] survive.
// Reject lossy conversions such as [12,null], [12] and [12,23,34] to [2]int.
func decodeRobotField(raw json.RawMessage, target any) bool {
	if json.Unmarshal(raw, target) != nil {
		return false
	}
	encoded, err := json.Marshal(target)
	if err != nil {
		return false
	}
	var before, after any
	return json.Unmarshal(raw, &before) == nil && json.Unmarshal(encoded, &after) == nil && reflect.DeepEqual(before, after)
}
