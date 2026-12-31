package policy

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
)

var (
	_ json.MarshalerTo     = (*StatementOrSlice)(nil)
	_ json.UnmarshalerFrom = (*StatementOrSlice)(nil)
	_ json.MarshalerTo     = (*Principal)(nil)
	_ json.UnmarshalerFrom = (*Principal)(nil)
	_ json.MarshalerTo     = (*StringOrSlice)(nil)
	_ json.UnmarshalerFrom = (*StringOrSlice)(nil)
	_ json.MarshalerTo     = (*ConditionValue)(nil)
	_ json.UnmarshalerFrom = (*ConditionValue)(nil)
)

// isV1 reports whether the caller uses encoding/json v1 semantics.
func isV1(opts json.Options) bool {
	v, _ := json.GetOption(opts, jsonv1.ReportErrorsWithLegacySemantics)
	return v
}

// withDefault returns set(true) unless the caller chose a value.
func withDefault(opts json.Options, set func(bool) json.Options) json.Options {
	if _, ok := json.GetOption(opts, set); ok {
		return nil
	}
	return set(true)
}

// decodeValue reads a string, bool, float64, or list, and returns nil for other values.
func decodeValue(dec *jsontext.Decoder) (any, error) {
	switch dec.PeekKind() {
	case jsontext.KindString, jsontext.KindTrue, jsontext.KindFalse, jsontext.KindNumber, jsontext.KindBeginArray:
	default:
		return nil, dec.SkipValue()
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}
	switch tok.Kind() {
	case jsontext.KindString:
		return tok.String(), nil
	case jsontext.KindTrue, jsontext.KindFalse:
		return tok.Bool(), nil
	case jsontext.KindNumber:
		return tok.Float()
	}
	values := []any{}
	for dec.PeekKind() != jsontext.KindEndArray {
		v, err := decodeValue(dec)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	_, err = dec.ReadToken()
	return values, err
}

// UnmarshalJSONFrom rejects unknown fields unless the caller sets RejectUnknownMembers.
func (s *StatementOrSlice) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if isV1(dec.Options()) {
		return errors.ErrUnsupported
	}
	strict := withDefault(dec.Options(), json.RejectUnknownMembers)
	switch dec.PeekKind() {
	case jsontext.KindBeginArray:
		values := []Statement{}
		if err := json.UnmarshalDecode(dec, &values, strict); err != nil {
			return err
		}
		*s = StatementOrSlice{values: values}
		return nil
	case jsontext.KindBeginObject:
		var value Statement
		if err := json.UnmarshalDecode(dec, &value, strict); err != nil {
			return err
		}
		*s = StatementOrSlice{values: []Statement{value}, singular: true}
		return nil
	}
	if err := dec.SkipValue(); err != nil {
		return err
	}
	return errors.New(ErrorInvalidStatementOrSlice)
}

// MarshalJSONTo sorts condition keys unless the caller sets Deterministic.
func (s *StatementOrSlice) MarshalJSONTo(enc *jsontext.Encoder) error {
	if isV1(enc.Options()) {
		return errors.ErrUnsupported
	}
	sorted := withDefault(enc.Options(), json.Deterministic)
	if s.singular && len(s.values) == 1 {
		return json.MarshalEncode(enc, &s.values[0], sorted)
	}
	values := s.values
	if values == nil {
		values = []Statement{}
	}
	return json.MarshalEncode(enc, values, sorted)
}

// UnmarshalJSONFrom rejects unknown fields unless the caller sets RejectUnknownMembers.
func (p *Principal) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if isV1(dec.Options()) {
		return errors.ErrUnsupported
	}
	if dec.PeekKind() == jsontext.KindString {
		var str string
		if err := json.UnmarshalDecode(dec, &str); err != nil {
			return err
		}
		*p = Principal{str: str}
		return nil
	}
	value := &principal{}
	if err := json.UnmarshalDecode(dec, value, withDefault(dec.Options(), json.RejectUnknownMembers)); err != nil {
		return err
	}
	*p = Principal{principal: value}
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
func (p *Principal) MarshalJSONTo(enc *jsontext.Encoder) error {
	if isV1(enc.Options()) {
		return errors.ErrUnsupported
	}
	if p.str != "" {
		return json.MarshalEncode(enc, p.str)
	}
	return json.MarshalEncode(enc, p.principal)
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (s *StringOrSlice) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if isV1(dec.Options()) {
		return errors.ErrUnsupported
	}
	v, err := decodeValue(dec)
	if err != nil {
		return err
	}
	return s.set(v)
}

// MarshalJSONTo implements [json.MarshalerTo].
func (s *StringOrSlice) MarshalJSONTo(enc *jsontext.Encoder) error {
	if isV1(enc.Options()) {
		return errors.ErrUnsupported
	}
	if s.singular && len(s.values) == 1 {
		return json.MarshalEncode(enc, s.values[0])
	}
	values := s.values
	if values == nil {
		values = []string{}
	}
	return json.MarshalEncode(enc, values)
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (c *ConditionValue) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if isV1(dec.Options()) {
		return errors.ErrUnsupported
	}
	v, err := decodeValue(dec)
	if err != nil {
		return err
	}
	return c.set(v)
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c *ConditionValue) MarshalJSONTo(enc *jsontext.Encoder) error {
	if isV1(enc.Options()) {
		return errors.ErrUnsupported
	}
	return json.MarshalEncode(enc, c.value())
}
