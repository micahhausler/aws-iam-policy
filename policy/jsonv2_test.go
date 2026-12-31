package policy

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strconv"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func statementJSON(s string) string {
	return `{"Statement":[` + s + `],"Version":"2012-10-17"}`
}

// checkV2RoundTrip checks that indented JSON survives a strict v2 round trip.
func checkV2RoundTrip(t *testing.T, in []byte) {
	t.Helper()
	var p Policy
	if err := json.Unmarshal(in, &p, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(p, jsontext.WithIndent("  "), jsontext.EscapeForHTML(true))
	if err != nil {
		t.Fatal(err)
	}
	if want := bytes.TrimSpace(in); !bytes.Equal(want, out) {
		t.Fatalf("v2 round trip differed:\n%s", cmp.Diff(string(want), string(out)))
	}
}

func TestV2RoundTrip(t *testing.T) {
	cases := map[string]string{
		"singular statement": `{"Statement":{"Action":"s3:GetObject","Effect":"Allow","Resource":"*"}}`,
		"lists":              statementJSON(`{"Action":["s3:GetObject"],"Effect":"Allow","Resource":["a","b"]}`),
		"empty values":       statementJSON(`{"Action":[],"Effect":"Deny","Principal":{},"Resource":""}`),
		"empty Not values":   statementJSON(`{"Effect":"Deny","NotAction":[],"NotResource":"","NotPrincipal":{"AWS":[],"CanonicalUser":[],"Federated":[],"Service":[]}},{"Effect":"Deny","NotPrincipal":{}}`),
		"empty statements":   statementJSON(``),
		"global principal":   statementJSON(`{"Effect":"Deny","Principal":"*"}`),
		"principal":          statementJSON(`{"Effect":"Deny","Principal":{"AWS":["1","2"],"Service":"s"}}`),
		"conditions":         statementJSON(`{"Condition":{"A":{"a":"x","b":["x"],"c":true,"d":5,"e":["x",true,1.5],"f":[]},"B":{"a":[1,2]}},"Effect":"Deny"}`),
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			var p Policy
			if err := json.Unmarshal([]byte(in), &p); err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != in {
				t.Errorf("want %s, got %s", in, out)
			}
			var old Policy
			if err := jsonv1.Unmarshal([]byte(in), &old); err != nil {
				t.Fatal(err)
			}
			if !p.Equal(&old) {
				t.Error("v1 and v2 decoded different policies")
			}
		})
	}
}

func TestV2DecodeOptions(t *testing.T) {
	typo := statementJSON(`{"Effect":"Deny","Actoin":"s3:*"}`)
	lower := statementJSON(`{"Effect":"Deny","action":"s3:*"}`)
	principal := statementJSON(`{"Effect":"Deny","Principal":{"AWSX":"1"}}`)
	duplicate := statementJSON(`{"Effect":"Deny","Effect":"Allow"}`)
	badUTF8 := statementJSON("{\"Effect\":\"Deny\",\"Sid\":\"\xff\"}")
	numbers := statementJSON(`{"Condition":{"NumericLessThan":{"a":10,"b":[1,2.5]}},"Effect":"Deny"}`)
	rawNumbers := json.WithUnmarshalers(json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *any) error {
		if dec.PeekKind() == jsontext.KindNumber {
			*v = jsontext.Value(nil)
		}
		return errors.ErrUnsupported
	}))
	cases := []struct {
		name    string
		in      string
		opts    json.Options
		want    string
		wantErr error
		wantPtr jsontext.Pointer
	}{
		{name: "unknown member", in: typo, wantErr: json.ErrUnknownName, wantPtr: "/Statement/0/Actoin"},
		{name: "unknown member, v2 defaults", in: typo, opts: json.DefaultOptionsV2(), wantErr: json.ErrUnknownName, wantPtr: "/Statement/0/Actoin"},
		{name: "unknown member allowed", in: typo, opts: json.RejectUnknownMembers(false), want: statementJSON(`{"Effect":"Deny"}`)},
		{name: "unknown member, single statement", in: `{"Statement":{"Effect":"Deny","Actoin":"s3:*"}}`, wantErr: json.ErrUnknownName, wantPtr: "/Statement/Actoin"},
		{name: "number out of range", in: statementJSON(`{"Condition":{"A":{"b":1e400}}}`), wantErr: strconv.ErrRange, wantPtr: "/Statement/0/Condition/A/b"},
		{name: "raw numbers", in: numbers, opts: rawNumbers, want: numbers},
		{name: "unknown principal", in: principal, wantErr: json.ErrUnknownName, wantPtr: "/Statement/0/Principal/AWSX"},
		{name: "unknown principal allowed", in: principal, opts: json.RejectUnknownMembers(false), want: statementJSON(`{"Effect":"Deny","Principal":{}}`)},
		{name: "case", in: lower, wantErr: json.ErrUnknownName, wantPtr: "/Statement/0/action"},
		{name: "case ignored", in: lower, opts: json.MatchCaseInsensitiveNames(true), want: statementJSON(`{"Action":"s3:*","Effect":"Deny"}`)},
		{name: "duplicate", in: duplicate, wantErr: jsontext.ErrDuplicateName, wantPtr: "/Statement/0/Effect"},
		{name: "duplicate allowed", in: duplicate, opts: jsontext.AllowDuplicateNames(true), want: statementJSON(`{"Effect":"Allow"}`)},
		{name: "invalid UTF-8 allowed", in: badUTF8, opts: jsontext.AllowInvalidUTF8(true), want: statementJSON("{\"Effect\":\"Deny\",\"Sid\":\"\ufffd\"}")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var p Policy
			err := json.Unmarshal([]byte(tc.in), &p, tc.opts)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want error %v, got %v", tc.wantErr, err)
				}
				if ptr := errorPointer(err); ptr != tc.wantPtr {
					t.Errorf("want pointer %s, got %s", tc.wantPtr, ptr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != tc.want {
				t.Errorf("want %s, got %s", tc.want, out)
			}
		})
	}
}

func TestV2UnknownPrincipal(t *testing.T) {
	in := []byte(`{"AWSX":"1"}`)
	if err := json.Unmarshal(in, &Principal{}); !errors.Is(err, json.ErrUnknownName) {
		t.Errorf("want error %v, got %v", json.ErrUnknownName, err)
	}
}

func errorPointer(err error) jsontext.Pointer {
	if serr, ok := errors.AsType[*json.SemanticError](err); ok {
		return serr.JSONPointer
	}
	if serr, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		return serr.JSONPointer
	}
	return ""
}

func TestV2InvalidJSON(t *testing.T) {
	cases := []struct {
		in      string
		want    string // empty for a syntax error
		wantPtr jsontext.Pointer
	}{
		{`{"Statement":"x"}`, ErrorInvalidStatementOrSlice, "/Statement"},
		{statementJSON(`{"Action":[1]}`), ErrorInvalidStringSlice, "/Statement/0/Action"},
		{statementJSON(`{"Action":{}}`), ErrorInvalidStringOrSlice, "/Statement/0/Action"},
		{statementJSON(`{"Condition":{"A":{"b":[{}]}}}`), ErrorInvalidConditionValueSlice, "/Statement/0/Condition/A/b"},
		{statementJSON(`{"Condition":{"A":{"b":{}}}}`), ErrorInvalidConditionValue, "/Statement/0/Condition/A/b"},
		{`{"Statement":x}`, "", ""},
		{`{"Statement":[{"Action":"a`, "", ""},
		{`{"Statement":[{"Action":[`, "", ""},
		{`{"Statement":[{"Action":["a"`, "", ""},
		{`{"Statement":[{"Action":tru`, "", ""},
		{`{"Statement":[{"Action":1.`, "", ""},
		{`{"Statement":[{"Action":`, "", ""},
		{statementJSON("{\"Principal\":\"\xff\"}"), "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			var p Policy
			err := json.Unmarshal([]byte(tc.in), &p)
			if tc.want == "" {
				if _, ok := errors.AsType[*jsontext.SyntacticError](err); !ok {
					t.Fatalf("want a syntax error, got %v", err)
				}
				return
			}
			serr, ok := errors.AsType[*json.SemanticError](err)
			if !ok {
				t.Fatalf("want a semantic error, got %v", err)
			}
			if serr.Err == nil || serr.Err.Error() != tc.want || serr.JSONPointer != tc.wantPtr {
				t.Errorf("want %q at %s, got %v at %s", tc.want, tc.wantPtr, serr.Err, serr.JSONPointer)
			}
		})
	}
}

func TestV2DecodeReplaces(t *testing.T) {
	p := Policy{Statements: NewSingularStatementOrSlice(Statement{Sid: "old", Action: NewStringOrSlice(true, "old")})}
	in := `{"Statement":[{"Effect":"Deny"}]}`
	if err := json.Unmarshal([]byte(in), &p); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != in {
		t.Errorf("want %s, got %s", in, out)
	}
}

func TestV2MarshalDeterministic(t *testing.T) {
	values := map[string]*ConditionValue{}
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		values[k] = NewConditionValueBool(true, true)
	}
	statement := Statement{Condition: map[string]map[string]*ConditionValue{"Bool": values}}
	distinct := func(s *StatementOrSlice, opts ...json.Options) int {
		seen := map[string]bool{}
		for range 100 {
			out, err := json.Marshal(Policy{Statements: s}, opts...)
			if err != nil {
				t.Fatal(err)
			}
			seen[string(out)] = true
		}
		return len(seen)
	}
	for name, s := range map[string]*StatementOrSlice{
		"list":   NewStatementOrSlice(statement),
		"single": NewSingularStatementOrSlice(statement),
	} {
		if n := distinct(s); n != 1 {
			t.Errorf("%s: want 1 output by default, got %d", name, n)
		}
		if n := distinct(s, json.Deterministic(false)); n == 1 {
			t.Errorf("%s: want Deterministic(false) to reach conditions", name)
		}
	}
}

func TestV2MarshalValues(t *testing.T) {
	cases := []struct {
		name string
		in   any
		opts json.Options
		want string
	}{
		{name: "non-addressable value", in: *NewStringOrSlice(true, "a"), want: `"a"`},
		{name: "map value", in: map[string]Principal{"p": *NewGlobalPrincipal()}, want: `{"p":"*"}`},
		{name: "zero statements", in: StatementOrSlice{}, opts: json.FormatNilSliceAsNull(true), want: `[]`},
		{name: "zero strings", in: StringOrSlice{}, opts: json.FormatNilSliceAsNull(true), want: `[]`},
		{name: "zero condition", in: ConditionValue{}, want: `[]`},
		{name: "zero principal", in: Principal{}, want: `null`},
		{name: "no HTML escaping", in: NewStringOrSlice(true, "<&>"), want: `"<&>"`},
		{name: "HTML escaping", in: NewStringOrSlice(true, "<&>"), opts: jsontext.EscapeForHTML(true), want: `"\u003c\u0026\u003e"`},
		{name: "quoted numbers", in: NewConditionValueFloat(false, 1, 2), opts: json.StringifyNumbers(true), want: `["1","2"]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := json.Marshal(tc.in, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != tc.want {
				t.Errorf("want %s, got %s", tc.want, out)
			}
		})
	}
}

var errCustom = errors.New("custom")

type (
	embedsStatements struct{ StatementOrSlice }
	embedsPrincipal  struct{ Principal }
	embedsStrings    struct{ StringOrSlice }
	embedsCondition  struct{ ConditionValue }
)

func (*embedsStatements) MarshalJSON() ([]byte, error) { return []byte(`"custom"`), nil }
func (*embedsPrincipal) MarshalJSON() ([]byte, error)  { return []byte(`"custom"`), nil }
func (*embedsStrings) MarshalJSON() ([]byte, error)    { return []byte(`"custom"`), nil }
func (*embedsCondition) MarshalJSON() ([]byte, error)  { return []byte(`"custom"`), nil }

func (*embedsStatements) UnmarshalJSON([]byte) error { return errCustom }
func (*embedsPrincipal) UnmarshalJSON([]byte) error  { return errCustom }
func (*embedsStrings) UnmarshalJSON([]byte) error    { return errCustom }
func (*embedsCondition) UnmarshalJSON([]byte) error  { return errCustom }

// v1 callers keep using the v1 methods.
func TestV1Unchanged(t *testing.T) {
	for _, in := range []string{
		statementJSON(`{"Effect":"Deny","Actoin":"s3:*"}`),
		statementJSON(`{"Effect":"Deny","Principal":{"AWSX":"1"}}`),
	} {
		want := (&StatementOrSlice{}).UnmarshalJSON([]byte(in[len(`{"Statement":`) : len(in)-len(`,"Version":"2012-10-17"}`)]))
		for name, err := range map[string]error{
			"v1":              jsonv1.Unmarshal([]byte(in), &Policy{}),
			"v2 with v1 opts": json.Unmarshal([]byte(in), &Policy{}, jsonv1.DefaultOptionsV1()),
		} {
			if err == nil || want == nil || err.Error() != want.Error() {
				t.Errorf("%s: want error %v, got %v", name, want, err)
			}
		}
	}

	var p Policy
	if err := jsonv1.Unmarshal([]byte(statementJSON(`{"Effect":"Deny","action":"s3:*"}`)), &p); err != nil {
		t.Fatal(err)
	}
	if got := p.Statements.Values()[0].Action.Values(); len(got) != 1 {
		t.Errorf("want a case-insensitive match, got %v", got)
	}

	for in, v := range map[string]any{
		`[]`:  &embedsStatements{},
		`{}`:  &embedsPrincipal{},
		`"a"`: &embedsStrings{},
		`1`:   &embedsCondition{},
	} {
		out, err := jsonv1.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != `"custom"` {
			t.Errorf("%T: want the embedding type's MarshalJSON, got %s", v, out)
		}
		if err := jsonv1.Unmarshal([]byte(in), v); !errors.Is(err, errCustom) {
			t.Errorf("%T: want the embedding type's UnmarshalJSON, got %v", v, err)
		}
	}
}

func TestUnsetFieldsOmitted(t *testing.T) {
	statement := Statement{Effect: EffectAllow}
	for _, in := range []any{statement, NewSingularStatementOrSlice(statement)} {
		for name, marshal := range map[string]func(any) ([]byte, error){
			"v1": jsonv1.Marshal,
			"v2": func(v any) ([]byte, error) { return json.Marshal(v) },
		} {
			out, err := marshal(in)
			if err != nil {
				t.Fatal(err)
			}
			if want := `{"Effect":"Allow"}`; string(out) != want {
				t.Errorf("%s: want %s, got %s", name, want, out)
			}
		}
	}
}
