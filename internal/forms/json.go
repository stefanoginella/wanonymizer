package forms

import (
	"bytes"
	"encoding/json"
	"errors"
)

// errNotJSON is the error of a definition that is not the JSON that its
// reader reads. It is a fixed text: encoding/json's errors quote bytes of
// the value.
var errNotJSON = errors.New("form definition: not a JSON object")

// object decodes raw as a JSON object, its values left raw; nil when it
// is not one (PHP's json_encode writes an empty array as []).
func object(raw json.RawMessage) map[string]json.RawMessage {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	return m
}

// array decodes raw as a JSON array, its elements left raw; nil when it
// is not one.
func array(raw json.RawMessage) []json.RawMessage {
	var a []json.RawMessage
	if json.Unmarshal(raw, &a) != nil {
		return nil
	}
	return a
}

// text returns raw as a string: a JSON string, or a number as written
// (an ID such as 1 or "1"); false for any other value.
func text(raw json.RawMessage) (string, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return "", false
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return "", false
		}
		return s, true
	}
	var n json.Number
	if json.Unmarshal(raw, &n) != nil {
		return "", false
	}
	return n.String(), true
}

// orderedKeys returns the property names of a JSON object in the order of
// the text, each once; false when raw is not an object.
func orderedKeys(raw json.RawMessage) ([]string, bool) {
	if object(raw) == nil {
		return nil, false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	if _, err := d.Token(); err != nil {
		return nil, false
	}
	var keys []string
	seen := map[string]bool{}
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return nil, false
		}
		k, _ := t.(string)
		var skip json.RawMessage
		if d.Decode(&skip) != nil {
			return nil, false
		}
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	return keys, true
}
