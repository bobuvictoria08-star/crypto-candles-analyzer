package dataset

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func validDataset() Dataset {
	return Dataset{
		SchemaVersion: SchemaVersion,
		Variant:       VariantNumber,
		Subject:       "BTC-USD",
		Unit:          Unit,
		Generator:     GeneratorWithSeed,
		GeneratedAt:   time.Date(2026, 12, 24, 18, 30, 0, 0, time.FixedZone("UTC+2", 2*60*60)),
		Seed:          new(int64),
		Values:        []float64{42150.5, 42300, 41980.25, 42500.75, 42200},
	}
}

func writeTestFile(t *testing.T, content []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "dataset.json")

	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("cannot create test file: %v", err)
	}

	return path
}

func TestDatasetValidate(t *testing.T) {
	d := validDataset()

	if err := d.Validate(); err != nil {
		t.Fatalf("expected valid dataset, got error: %v", err)
	}
}

func TestDatasetValidateInvalidVersion(t *testing.T) {
	d := validDataset()
	d.SchemaVersion = 2

	if err := d.Validate(); err == nil {
		t.Fatal("expected error for unsupported schema version")
	}
}

func TestDatasetValidateInvalidVariant(t *testing.T) {
	d := validDataset()
	d.Variant = 10

	if err := d.Validate(); err == nil {
		t.Fatal("expected error for incorrect variant")
	}
}

func TestDatasetValidateInvalidGenerator(t *testing.T) {
	d := validDataset()
	d.Generator = "unknown"

	if err := d.Validate(); err == nil {
		t.Fatal("expected error for unknown generator")
	}
}

func TestDatasetValidateMissingSeed(t *testing.T) {
	d := validDataset()
	d.Seed = nil

	if err := d.Validate(); err == nil {
		t.Fatal("expected error when seed is missing")
	}
}

func TestDatasetValidateInvalidSubject(t *testing.T) {
	d := validDataset()
	d.Subject = "INVALID"

	if err := d.Validate(); err == nil {
		t.Fatal("expected error for invalid subject")
	}
}

func TestDatasetToJSON(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded Dataset
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if decoded.Subject != d.Subject {
		t.Errorf("subject mismatch: got %q, want %q", decoded.Subject, d.Subject)
	}

	if len(decoded.Values) != len(d.Values) {
		t.Fatalf("values length mismatch: got %d, want %d", len(decoded.Values), len(d.Values))
	}

	for i := range d.Values {
		if decoded.Values[i] != d.Values[i] {
			t.Errorf("value at position %d mismatch", i)
		}
	}
}

func TestDatasetToJSONZeroSeed(t *testing.T) {
	d := validDataset()
	zero := int64(0)
	d.Seed = &zero

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if string(decoded["seed"]) != "0" {
		t.Errorf("expected seed 0, got %s", decoded["seed"])
	}
}

func TestDatasetToJSONWithoutSeed(t *testing.T) {
	d := validDataset()
	d.Generator = GeneratorWithoutSeed
	d.Seed = nil

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if _, exists := decoded["seed"]; exists {
		t.Error("seed field must be omitted")
	}
}

func TestDatasetSave(t *testing.T) {
	d := validDataset()
	path := filepath.Join(t.TempDir(), "dataset.json")

	if err := d.Save(path); err != nil {
		t.Fatalf("unexpected save error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read saved file: %v", err)
	}

	var decoded Dataset
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid saved JSON: %v", err)
	}

	if decoded.Subject != d.Subject {
		t.Errorf("subject mismatch: got %q, want %q", decoded.Subject, d.Subject)
	}
}

func TestDatasetSaveDoesNotOverwrite(t *testing.T) {
	d := validDataset()
	path := filepath.Join(t.TempDir(), "existing.json")

	original := []byte("original content")

	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatalf("cannot create test file: %v", err)
	}

	if err := d.Save(path); err == nil {
		t.Fatal("expected error when file already exists")
	}

	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read existing file: %v", err)
	}

	if string(actual) != string(original) {
		t.Fatal("existing file content was changed")
	}
}

func TestDatasetSaveEmptyPath(t *testing.T) {
	d := validDataset()

	if err := d.Save(""); err == nil {
		t.Fatal("expected error for empty output path")
	}
}

func TestDatasetLoad(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("cannot encode dataset: %v", err)
	}

	path := writeTestFile(t, data)

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}

	if loaded.Subject != d.Subject {
		t.Errorf("subject mismatch: got %q, want %q", loaded.Subject, d.Subject)
	}

	if len(loaded.Values) != len(d.Values) {
		t.Fatalf("values length mismatch: got %d, want %d", len(loaded.Values), len(d.Values))
	}

	for i := range d.Values {
		if loaded.Values[i] != d.Values[i] {
			t.Errorf("value at position %d mismatch", i+1)
		}
	}

	if loaded.Seed == nil || *loaded.Seed != *d.Seed {
		t.Error("seed mismatch")
	}
}

func TestDatasetLoadAllowsTrailingWhitespace(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("cannot encode dataset: %v", err)
	}

	data = append(data, []byte(" \n\t")...)
	path := writeTestFile(t, data)

	if _, err := Load(path); err != nil {
		t.Fatalf("expected trailing whitespace to be accepted, got: %v", err)
	}
}

func TestDatasetLoadEmptyPath(t *testing.T) {
	if _, err := Load(""); err == nil {
		t.Fatal("expected error for empty input path")
	}
}

func TestDatasetLoadInvalidJSON(t *testing.T) {
	path := writeTestFile(t, []byte("{invalid json"))

	if _, err := Load(path); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestDatasetLoadUnknownField(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("cannot encode dataset: %v", err)
	}

	content := strings.TrimSpace(string(data))
	content = strings.TrimSuffix(content, "}")
	content += `,"unexpected_field":"value"}`

	path := writeTestFile(t, []byte(content))

	if _, err := Load(path); err == nil {
		t.Fatal("expected error for unknown JSON field")
	}
}

func TestDatasetLoadMultipleDocuments(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("cannot encode dataset: %v", err)
	}

	content := append(data, data...)
	path := writeTestFile(t, content)

	if _, err := Load(path); err == nil {
		t.Fatal("expected error for multiple JSON documents")
	}
}

func TestDatasetLoadOversizedFile(t *testing.T) {
	content := make([]byte, MaxFileSize+1)
	for i := range content {
		content[i] = ' '
	}

	path := writeTestFile(t, content)

	if _, err := Load(path); err == nil {
		t.Fatal("expected error for oversized file")
	}
}

func TestDatasetLoadInvalidMetadata(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("cannot encode dataset: %v", err)
	}

	content := strings.Replace(
		string(data),
		`"variant": 15`,
		`"variant": 10`,
		1,
	)

	path := writeTestFile(t, []byte(content))

	if _, err := Load(path); err == nil {
		t.Fatal("expected error for invalid dataset metadata")
	}
}

func TestDatasetLoadMissingRequiredFields(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("cannot encode dataset: %v", err)
	}

	requiredFields := []string{
		"schema_version",
		"variant",
		"subject",
		"unit",
		"generator",
		"generated_at",
		"values",
	}

	for _, field := range requiredFields {
		t.Run(field, func(t *testing.T) {
			var fields map[string]json.RawMessage

			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatalf("cannot decode test JSON: %v", err)
			}

			delete(fields, field)

			content, err := json.Marshal(fields)
			if err != nil {
				t.Fatalf("cannot encode test JSON: %v", err)
			}

			path := writeTestFile(t, content)

			if _, err := Load(path); err == nil {
				t.Errorf("expected error when field %q is missing", field)
			}
		})
	}
}

func TestDatasetLoadNullRequiredField(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("cannot encode dataset: %v", err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("cannot decode test JSON: %v", err)
	}

	fields["subject"] = json.RawMessage("null")

	content, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("cannot encode test JSON: %v", err)
	}

	path := writeTestFile(t, content)

	if _, err := Load(path); err == nil {
		t.Fatal("expected error when required field is null")
	}
}

func TestDatasetLoadInvalidTimestamp(t *testing.T) {
	d := validDataset()

	data, err := d.ToJSON()
	if err != nil {
		t.Fatalf("cannot encode dataset: %v", err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("cannot decode test JSON: %v", err)
	}

	fields["generated_at"] = json.RawMessage(`"2026-12-24 18:30:00"`)

	content, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("cannot encode test JSON: %v", err)
	}

	path := writeTestFile(t, content)

	if _, err := Load(path); err == nil {
		t.Fatal("expected error for timestamp without RFC3339 format")
	}
}
