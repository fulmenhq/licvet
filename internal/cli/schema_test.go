package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

const reportSchemaPath = "../../schemas/licvet/v1/report.schema.json"

func compileReportSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	path, err := filepath.Abs(reportSchemaPath)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := jsonschema.Compile(path)
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	return sch
}

func decodeJSON(t *testing.T, s string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, s)
	}
	return v
}

// TestJSONReportMatchesSchema validates real --json output, covering a pass, a
// failed check, an unreadable path and an explicit --min (empty floors).
func TestJSONReportMatchesSchema(t *testing.T) {
	sch := compileReportSchema(t)
	dir := t.TempDir()
	put(t, dir, "LICENSE-MIT", text(t, "MIT"))
	put(t, dir, "LICENSE-APACHE", text(t, "MIT"))
	put(t, dir, "LICENSE-CC0", text(t, "CC0-1.0"))
	missing := filepath.Join(dir, "absent", "LICENSE")

	cases := map[string][]string{
		"mixed":        {"--json", filepath.Join(dir, "LICENSE*")},
		"read error":   {"--json", missing},
		"explicit min": {"--json", "--min", "90", filepath.Join(dir, "LICENSE-MIT")},
		"min-for":      {"--json", "--min-for", "MIT=100", filepath.Join(dir, "LICENSE-MIT")},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			_, out, _ := run(args...)
			if err := sch.Validate(decodeJSON(t, out)); err != nil {
				t.Fatalf("output does not match schema: %v\n%s", err, out)
			}
		})
	}
}

// TestReportSchemaRejectsDrift checks the schema is strict: a changed header, a
// missing field and an unknown field are all rejected.
func TestReportSchemaRejectsDrift(t *testing.T) {
	sch := compileReportSchema(t)
	dir := t.TempDir()
	put(t, dir, "LICENSE-MIT", text(t, "MIT"))
	_, out, _ := run("--json", filepath.Join(dir, "LICENSE-MIT"))

	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	file := doc["files"].([]any)[0].(map[string]any)

	mutations := map[string]func(){
		"wrong schema id":   func() { doc["schema"] = "licvet/v2" },
		"missing top field": func() { delete(doc, "ok") },
		"unknown top field": func() { doc["extra"] = true },
		"missing file field": func() {
			delete(file, "reason")
		},
		"unknown file field": func() { file["extra"] = 1 },
		"bad status":         func() { file["status"] = "skipped" },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			if err := json.Unmarshal([]byte(out), &doc); err != nil {
				t.Fatal(err)
			}
			file = doc["files"].([]any)[0].(map[string]any)
			mutate()
			b, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if err := sch.Validate(decodeJSON(t, string(b))); err == nil {
				t.Fatal("schema accepted a drifted document")
			}
		})
	}
}
