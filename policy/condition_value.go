package policy

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
)

const (
	ErrorInvalidConditionValueSlice = "field not slice of string, bool or float64"
	ErrorInvalidConditionValue      = "field neither slice of string, bool, or float64 or string, bool or float64"
)

// NewConditionValueString creates a new ConditionValue. If singular is true and
// there is only one element, the structure will be marshaled as a string
// instead of a slice.
func NewConditionValueString(singular bool, values ...string) *ConditionValue {
	return &ConditionValue{
		strValues: slices.Clone(values),
		singular:  singular,
	}
}

// NewConditionValueBool creates a new ConditionValue. If singular is true and
// there is only one element, the structure will be marshaled as a bool
// instead of a slice.
func NewConditionValueBool(singular bool, values ...bool) *ConditionValue {
	return &ConditionValue{
		boolValues: slices.Clone(values),
		singular:   singular,
	}
}

// NewConditionValueFloat creates a new ConditionValue. If singular is true and
// there is only one element, the structure will be marshaled as an float64
// instead of a slice. Integers beyond 2^53 lose precision.
func NewConditionValueFloat(singular bool, values ...float64) *ConditionValue {
	return &ConditionValue{
		numValues: slices.Clone(values),
		singular:  singular,
	}
}

// ConditionValue is a type that can hold an individual or slice of string, bool or float64.
// When unarshalling JSON, it will preserve whether the original value was
// singular or a slice.
type ConditionValue struct {
	strValues  []string
	boolValues []bool
	numValues  []float64
	singular   bool
	// element types of a mixed-type slice, in order
	order []valueKind
}

type valueKind uint8

const (
	stringKind valueKind = iota
	boolKind
	floatKind
)

// Equal returns true if the ConditionValue is equal to the other ConditionValue.
func (c *ConditionValue) Equal(other *ConditionValue) bool {
	if c == nil || other == nil {
		return c == other
	}
	return slicesEqualSorted(c.strValues, other.strValues) &&
		slicesEqualSorted(boolsToInts(c.boolValues), boolsToInts(other.boolValues)) &&
		slicesEqualSorted(c.numValues, other.numValues)
}

// boolsToInts converts a bool slice to an int slice (false=0, true=1)
// so it can be passed to slicesEqualSorted.
func boolsToInts(b []bool) []int {
	out := make([]int, len(b))
	for i, v := range b {
		if v {
			out[i] = 1
		}
	}
	return out
}

// AddString adds a slice of strings to the ConditionValue. If the
// ConditionValue already has bools or floats, an error is returned.
func (c *ConditionValue) AddString(values ...string) error {
	if len(c.boolValues) > 0 {
		return errors.New("cannot add strings, ConditionValue has existing bools")
	} else if len(c.numValues) > 0 {
		return errors.New("cannot add strings, ConditionValue has existing floats")
	}
	c.strValues = append(c.strValues, values...)
	if len(c.strValues) > 1 {
		c.singular = false
	}
	return nil
}

// AddBool adds a slice of bools to the ConditionValue. If the
// ConditionValue already has strings or floats, an error is returned.
func (c *ConditionValue) AddBool(values ...bool) error {
	if len(c.strValues) > 0 {
		return errors.New("cannot add bools, ConditionValue has existing strings")
	} else if len(c.numValues) > 0 {
		return errors.New("cannot add bools, ConditionValue has existing floats")
	}
	c.boolValues = append(c.boolValues, values...)
	if len(c.boolValues) > 1 {
		c.singular = false
	}
	return nil
}

// AddFloat adds a slice of floats to the ConditionValue. If the
// ConditionValue already has strings or bools, an error is returned.
func (c *ConditionValue) AddFloat(values ...float64) error {
	if len(c.strValues) > 0 {
		return errors.New("cannot add floats, ConditionValue has existing strings")
	} else if len(c.boolValues) > 0 {
		return errors.New("cannot add floats, ConditionValue has existing bools")
	}
	c.numValues = append(c.numValues, values...)
	if len(c.numValues) > 1 {
		c.singular = false
	}
	return nil
}

func (c *ConditionValue) UnmarshalJSON(data []byte) error {
	var tmp interface{}
	err := json.Unmarshal(data, &tmp)
	if err != nil {
		return err
	}
	return c.set(tmp)
}

// set replaces c with a decoded JSON value.
func (c *ConditionValue) set(tmp any) error {
	theString, ok := tmp.(string)
	if ok {
		*c = ConditionValue{strValues: []string{theString}, singular: true}
		return nil
	}
	theBool, ok := tmp.(bool)
	if ok {
		*c = ConditionValue{boolValues: []bool{theBool}, singular: true}
		return nil
	}
	theFloat, ok := tmp.(float64)
	if ok {
		*c = ConditionValue{numValues: []float64{theFloat}, singular: true}
		return nil
	}

	slice, ok := tmp.([]interface{})
	if ok {
		strValues := []string{}
		boolValues := []bool{}
		numValues := []float64{}
		order := []valueKind{}
		for _, item := range slice {
			switch item := item.(type) {
			case string:
				strValues = append(strValues, item)
				order = append(order, stringKind)
			case bool:
				boolValues = append(boolValues, item)
				order = append(order, boolKind)
			case float64: // all numbers are float64
				numValues = append(numValues, item)
				order = append(order, floatKind)
			default:
				return errors.New(ErrorInvalidConditionValueSlice)
			}
		}
		// an empty slice leaves singular unset
		*c = ConditionValue{}
		c.strValues = strValues
		c.boolValues = boolValues
		c.numValues = numValues
		if len(strValues) != len(order) && len(boolValues) != len(order) && len(numValues) != len(order) {
			c.order = order
		}
		return nil
	}

	return errors.New(ErrorInvalidConditionValue)
}

func (c *ConditionValue) MarshalJSON() ([]byte, error) {
	buf := bytes.Buffer{}
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	err := enc.Encode(c.value())
	return bytes.TrimSpace(buf.Bytes()), err
}

// value returns the Go value that c marshals as.
func (c *ConditionValue) value() any {
	if c.singular {
		if len(c.strValues) == 1 {
			return c.strValues[0]
		}
		if len(c.boolValues) == 1 {
			return c.boolValues[0]
		}
		if len(c.numValues) == 1 {
			return c.numValues[0]
		}
	}
	if c.order != nil {
		return c.mixedValues()
	}
	if len(c.strValues) > 0 {
		return c.strValues
	}
	if len(c.boolValues) > 0 {
		return c.boolValues
	}
	if len(c.numValues) > 0 {
		return c.numValues
	}
	return []string{}
}

// mixedValues returns the values of a mixed-type slice in their original order.
func (c *ConditionValue) mixedValues() []any {
	strs, bools, nums := c.strValues, c.boolValues, c.numValues
	out := make([]any, 0, len(c.order))
	for _, kind := range c.order {
		switch kind {
		case stringKind:
			out, strs = append(out, strs[0]), strs[1:]
		case boolKind:
			out, bools = append(out, bools[0]), bools[1:]
		case floatKind:
			out, nums = append(out, nums[0]), nums[1:]
		}
	}
	return out
}

// Values returns the values of the ConditionValue.
func (c *ConditionValue) Values() ([]string, []bool, []float64) {
	if c == nil {
		return nil, nil, nil
	}
	return c.strValues, c.boolValues, c.numValues
}

// IsSingular returns true if the ConditionValue is a singular value and has
// zero or one elements.
func (c *ConditionValue) IsSingular() bool {
	return c != nil && c.singular && (len(c.strValues) <= 1) && (len(c.boolValues) <= 1) && (len(c.numValues) <= 1)
}
