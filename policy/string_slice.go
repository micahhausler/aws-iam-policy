package policy

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

const (
	ErrorInvalidStringOrSlice = "field neither slice of string or string"
	ErrorInvalidStringSlice   = "field not slice of string"
)

// NewStringOrSlice creates a new StringOrSlice. If singular is true and
// there is only one element, the structure will be marshaled as a string
// instead of a slice.
func NewStringOrSlice(singular bool, values ...string) *StringOrSlice {
	return &StringOrSlice{
		values:   slices.Clone(values),
		singular: singular,
	}
}

// StringOrSlice is a type that can hold a string or a slice of strings.
// When unmarshalling JSON, it will preserve whether the original value was
// a single string or a slice of strings.
type StringOrSlice struct {
	values   []string
	singular bool
}

// Add appends values to the StringOrSlice.
func (s *StringOrSlice) Add(value ...string) {
	s.values = append(s.values, value...)
	if len(s.values) != 1 {
		s.singular = false
	}
}

func (s *StringOrSlice) UnmarshalJSON(data []byte) error {
	var tmp interface{}
	err := json.Unmarshal(data, &tmp)
	if err != nil {
		return err
	}
	return s.set(tmp)
}

// set replaces s with a decoded JSON value.
func (s *StringOrSlice) set(tmp any) error {
	slice, ok := tmp.([]interface{})
	if ok {
		values := []string{}
		for _, item := range slice {
			if _, ok := item.(string); !ok {
				return errors.New(ErrorInvalidStringSlice)
			}
			values = append(values, item.(string))
		}
		*s = StringOrSlice{values: values}
		return nil
	}
	theString, ok := tmp.(string)
	if ok {
		*s = StringOrSlice{values: []string{theString}, singular: true}
		return nil
	}
	return errors.New(ErrorInvalidStringOrSlice)
}

func (s *StringOrSlice) MarshalJSON() ([]byte, error) {
	buf := bytes.Buffer{}
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)

	if s.singular && len(s.values) == 1 {
		err := enc.Encode(s.values[0])
		return []byte(strings.TrimSpace(buf.String())), err
	}
	values := s.values
	if values == nil {
		values = []string{}
	}
	err := enc.Encode(values)
	return []byte(strings.TrimSpace(buf.String())), err
}

// Values returns the values of the StringOrSlice.
func (s *StringOrSlice) Values() []string {
	if s == nil {
		return nil
	}
	return s.values
}

// IsSingular returns true if the StringOrSlice is a singular value and has zero
// or one value.
func (s *StringOrSlice) IsSingular() bool {
	return s != nil && s.singular && len(s.values) <= 1
}

// Equal returns true if the StringOrSlice is equal to the given StringOrSlice.
func (s *StringOrSlice) Equal(other *StringOrSlice) bool {
	if s == nil && other == nil {
		return true
	}
	if s == nil {
		return len(other.values) == 0
	}
	if other == nil {
		return len(s.values) == 0
	}
	return slicesEqualSorted(s.values, other.values)
}

func slicesEqualSorted[T cmp.Ordered](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}

	// Create copies to avoid mutating original data
	aCopy := slices.Clone(a)
	bCopy := slices.Clone(b)

	slices.Sort(aCopy)
	slices.Sort(bCopy)

	return slices.Equal(aCopy, bCopy)
}
