package policy

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"
)

// withoutV2Methods makes v2 call the v1 methods.
var withoutV2Methods = json.JoinOptions(
	json.WithMarshalers(json.MarshalFunc((*StatementOrSlice).MarshalJSON)),
	json.WithUnmarshalers(json.UnmarshalFunc(func(b []byte, s *StatementOrSlice) error {
		return s.UnmarshalJSON(b)
	})),
)

func readManagedPolicies(b *testing.B) (docs [][]byte, size int64) {
	b.Helper()
	files, err := filepath.Glob(filepath.Join(fixtureDir, "*.json"))
	if err != nil {
		b.Fatal(err)
	}
	if len(files) == 0 {
		b.Skip("no fixtures; run make update-fixtures")
	}
	for _, file := range files {
		doc, err := os.ReadFile(file)
		if err != nil {
			b.Fatal(err)
		}
		docs = append(docs, doc)
		size += int64(len(doc))
	}
	return docs, size
}

// Each operation decodes every managed policy once.
func BenchmarkUnmarshalManagedPolicies(b *testing.B) {
	docs, size := readManagedPolicies(b)
	for _, bc := range []struct {
		name      string
		unmarshal func([]byte, *Policy) error
	}{
		{"v1", func(doc []byte, p *Policy) error { return jsonv1.Unmarshal(doc, p) }},
		{"v2 without methods", func(doc []byte, p *Policy) error { return json.Unmarshal(doc, p, withoutV2Methods) }},
		{"v2", func(doc []byte, p *Policy) error { return json.Unmarshal(doc, p) }},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(size)
			for b.Loop() {
				for _, doc := range docs {
					var p Policy
					if err := bc.unmarshal(doc, &p); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

// Each operation encodes every managed policy once.
func BenchmarkMarshalManagedPolicies(b *testing.B) {
	docs, _ := readManagedPolicies(b)
	policies := make([]Policy, len(docs))
	for i, doc := range docs {
		if err := json.Unmarshal(doc, &policies[i]); err != nil {
			b.Fatal(err)
		}
	}
	for _, bc := range []struct {
		name    string
		marshal func(*Policy) ([]byte, error)
	}{
		{"v1", func(p *Policy) ([]byte, error) { return jsonv1.Marshal(p) }},
		{"v2 without methods", func(p *Policy) ([]byte, error) { return json.Marshal(p, withoutV2Methods) }},
		{"v2", func(p *Policy) ([]byte, error) { return json.Marshal(p) }},
	} {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for i := range policies {
					if _, err := bc.marshal(&policies[i]); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
