package routinecommand

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

var uuid = regexp.MustCompile("(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func decode(body io.Reader) (routine.Command, string, bool) {
	fields := readFields(body)
	version, _ := fields["version"].(json.Number)
	instance, _ := fields["instance"].(string)
	id, _ := fields["id"].(string)
	name, nameOK := fields["name"].(string)
	choice, _ := fields["choice"].(string)
	expected, revisionOK := integer(fields["expected"])
	deadline, deadlineOK := integer(fields["deadlineMs"])
	if len(fields) != 7 || version != "1" || instance == "" || !uuid.MatchString(id) || !nameOK || !revisionOK || !deadlineOK ||
		(choice != "start" && choice != "replace" && choice != "queue") {
		return routine.Command{}, "", false
	}
	return routine.Command{
		ID: id, Actor: "Tablet parent", Choice: choice, Expected: expected,
		Plan: routine.Plan{Name: name, Deadline: deadline},
	}, instance, true
}

// Read exactly one flat object. A regular struct decoder would silently
// accept duplicate keys and case-insensitive spellings of protocol fields.
func readFields(body io.Reader) map[string]json.Token {
	data, err := io.ReadAll(body)
	if err != nil || !utf8.Valid(data) {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if start, err := d.Token(); err != nil || start != json.Delim('{') {
		return nil
	}
	fields := make(map[string]json.Token)
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return nil
		}
		k, ok := key.(string)
		if _, duplicate := fields[k]; !ok || duplicate {
			return nil
		}
		value, err := d.Token()
		if err != nil {
			return nil
		}
		fields[k] = value
	}
	if end, err := d.Token(); err != nil || end != json.Delim('}') {
		return nil
	}
	if _, err := d.Token(); err != io.EOF {
		return nil
	}
	return fields
}

func integer(value json.Token) (int64, bool) {
	n, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	result, err := n.Int64()
	return result, err == nil
}

type VoiceRequest struct {
	Instance, CommandID, Text string
	Expected                  int64
}

func DecodeVoice(body io.Reader) (VoiceRequest, bool) {
	fields := readFields(body)
	instance, _ := fields["instance"].(string)
	id, _ := fields["commandId"].(string)
	text, _ := fields["text"].(string)
	rev, ok := integer(fields["expectedRevision"])
	if len(fields) != 4 || instance == "" || !uuid.MatchString(id) || !ok || rev < 0 || strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > 240 || strings.IndexFunc(text, unicode.IsControl) >= 0 {
		return VoiceRequest{}, false
	}
	return VoiceRequest{instance, strings.ToLower(id), strings.TrimSpace(text), rev}, true
}
