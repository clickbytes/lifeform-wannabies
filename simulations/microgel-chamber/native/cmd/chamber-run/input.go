package main

// Strict reading of batch requests, schedule files and number flags.
//
// encoding/json matches object keys without regard to case, keeps the last of
// a repeated key and reads null as "leave the field alone". The flag package
// reads integers in any base. An input check needs none of that, so objects
// are read member by member and numbers are read as decimal text here.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// unexpectedInput is the text app.py sends for a query key it does not know
// or that is given twice. The same conditions in a request start with it.
const unexpectedInput = "unexpected or repeated input"

// A value of the wrong JSON type is replaced by one that lies outside every
// valid range. The model package then rejects the field with its own message,
// at the place in its own order of checks where Python rejects it: the model
// inputs before the instrument settings, and ions before seed.
//
// Python checks the type of the model inputs and of the cadence, so those
// messages are the same on both sides. It does not check the type of the four
// float settings of the instrument. A string or null there ends in a TypeError
// that app.py does not turn into a message, and here it gets the range message
// of that setting.
//
// Deliberate difference: Python counts true as 1, so it accepts
// `"diameter_floor": true` and `"core_weight": true`. Both are rejected here,
// because a boolean is not a measurement.
const wrongInt = -1

var wrongFloat = math.Inf(-1)

type member struct {
	key   string
	value json.RawMessage
}

// checkJSON reports why the text is not exactly one JSON value.
func checkJSON(raw []byte) error {
	var value any
	return json.Unmarshal(raw, &value)
}

// members returns the members of a JSON object in the order written, with
// their names exactly as written, and rejects a repeated name. The text must
// already have passed checkJSON. what names the object in messages.
func members(raw []byte, what string) ([]member, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return nil, fmt.Errorf("%s must be a JSON object", what)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	var out []member
	seen := map[string]bool{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", what, err)
		}
		key, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("%s must be a JSON object", what)
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, fmt.Errorf("%s: %w", what, err)
		}
		if seen[key] {
			return nil, fmt.Errorf("%s: %s repeats %q", unexpectedInput, what, key)
		}
		seen[key] = true
		out = append(out, member{key, bytes.TrimSpace(value)})
	}
	return out, nil
}

// jsonFloat reads a JSON number. A number too large for a float is an
// infinity, as in Python. Booleans, strings, null, arrays and objects are not numbers.
func jsonFloat(raw json.RawMessage) (float64, bool) {
	if len(raw) == 0 || raw[0] != '-' && (raw[0] < '0' || raw[0] > '9') {
		return 0, false
	}
	value, err := strconv.ParseFloat(string(raw), 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return 0, false
	}
	return value, true
}

// jsonInt reads an integer literal: digits after an optional minus sign. That
// is what Python's json reads as an int, so 7.0 and 1e3 are not integers. A
// literal too large for an int is out of every range and counts as wrong.
func jsonInt(raw json.RawMessage) (int, bool) {
	digits := strings.TrimPrefix(string(raw), "-")
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return 0, false
	}
	value, err := strconv.ParseInt(string(raw), 10, strconv.IntSize)
	return int(value), err == nil
}

// overlay sets the fields of a flat struct that a JSON object names by their
// exact JSON names and leaves the others at their defaults. It returns the
// names whose value had the wrong type and now hold wrongInt or wrongFloat.
func overlay(group string, raw json.RawMessage, into any) ([]string, error) {
	items, err := members(raw, group)
	if err != nil {
		return nil, err
	}
	target := reflect.ValueOf(into).Elem()
	fields := map[string]reflect.Value{}
	for i := 0; i < target.NumField(); i++ {
		fields[target.Type().Field(i).Tag.Get("json")] = target.Field(i)
	}
	var wrong []string
	for _, item := range items {
		field, known := fields[item.key]
		if !known {
			return nil, fmt.Errorf("%s: %s has no key %q", unexpectedInput, group, item.key)
		}
		ok := false
		switch field.Kind() {
		case reflect.Float64:
			value, isNumber := jsonFloat(item.value)
			if ok = isNumber; !ok {
				value = wrongFloat
			}
			field.SetFloat(value)
		case reflect.Int:
			value, isInteger := jsonInt(item.value)
			if ok = isInteger; !ok {
				value = wrongInt
			}
			field.SetInt(int64(value))
		default:
			panic(fmt.Sprintf("%s.%s is neither a float nor an int", group, item.key))
		}
		if !ok {
			wrong = append(wrong, group+"."+item.key)
		}
	}
	return wrong, nil
}

// decimalInt is an integer flag read in base ten only, as int() reads the web
// query of app.py: 010 is ten, and 0x10 is an error. Unlike int(), it does not
// take digit separators or surrounding spaces.
type decimalInt struct{ into *int }

func (d decimalInt) String() string {
	if d.into == nil {
		return ""
	}
	return strconv.Itoa(*d.into)
}

func (d decimalInt) Set(text string) error {
	value, err := strconv.ParseInt(text, 10, strconv.IntSize)
	if errors.Is(err, strconv.ErrRange) {
		return errors.New("value out of range")
	}
	if err != nil {
		return errors.New("expected a decimal integer")
	}
	*d.into = int(value)
	return nil
}

// decimalFloat is a float flag read in base ten only. It takes nan and inf,
// which float() takes too and the model rejects with its own message.
type decimalFloat struct{ into *float64 }

func (d decimalFloat) String() string {
	if d.into == nil {
		return ""
	}
	return strconv.FormatFloat(*d.into, 'g', -1, 64)
}

func (d decimalFloat) Set(text string) error {
	value, err := strconv.ParseFloat(text, 64)
	if strings.ContainsAny(text, "xX_") || err != nil && !errors.Is(err, strconv.ErrRange) {
		return errors.New("expected a decimal number")
	}
	*d.into = value
	return nil
}
