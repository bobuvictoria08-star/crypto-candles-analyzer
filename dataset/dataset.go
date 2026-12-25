package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"time"

	"github.com/bobuvictoria08-star/crypto-candles-analyzer/analyzer"
)

const (
	SchemaVersion = 1
	VariantNumber = 15
	Unit          = "USD"
	MaxFileSize   = 1 << 20 // 1 MiB

	GeneratorWithoutSeed = "cryptocandles.Generate"
	GeneratorWithSeed    = "cryptocandles.GenerateWithSeed"
)

type Dataset struct {
	SchemaVersion int       `json:"schema_version"`
	Variant       int       `json:"variant"`
	Subject       string    `json:"subject"`
	Unit          string    `json:"unit"`
	Generator     string    `json:"generator"`
	GeneratedAt   time.Time `json:"generated_at"`
	Seed          *int64    `json:"seed,omitempty"`
	Values        []float64 `json:"values"`
}

func (d Dataset) Validate() error {
	if d.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schema version: %d", d.SchemaVersion)
	}

	if d.Variant != VariantNumber {
		return fmt.Errorf("incorrect variant number: %d", d.Variant)
	}

	if d.Unit != Unit {
		return fmt.Errorf("incorrect unit: %q", d.Unit)
	}

	if d.GeneratedAt.IsZero() {
		return fmt.Errorf("generation time is missing")
	}

	switch d.Generator {
	case GeneratorWithoutSeed:
		if d.Seed != nil {
			return fmt.Errorf("seed must be absent when using Generate")
		}
	case GeneratorWithSeed:
		if d.Seed == nil {
			return fmt.Errorf("seed is required when using GenerateWithSeed")
		}
	default:
		return fmt.Errorf("unknown generator: %q", d.Generator)
	}

	series := analyzer.CandleSeries{
		Subject: d.Subject,
		Values:  d.Values,
	}

	if err := series.Validate(); err != nil {
		return fmt.Errorf("invalid dataset: %w", err)
	}

	for i, value := range d.Values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("value at position %d is not finite", i+1)
		}
	}

	return nil
}

func (d Dataset) ToJSON() ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, fmt.Errorf("cannot encode invalid dataset: %w", err)
	}

	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("cannot encode dataset to JSON: %w", err)
	}

	return append(data, '\n'), nil
}

func (d Dataset) Save(path string) error {
	if path == "" {
		return fmt.Errorf("output path cannot be empty")
	}

	data, err := d.ToJSON()
	if err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("cannot create JSON file %q: %w", path, err)
	}

	n, writeErr := file.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = io.ErrShortWrite
	}

	closeErr := file.Close()

	if writeErr != nil || closeErr != nil {
		cause := errors.Join(writeErr, closeErr)
		removeErr := os.Remove(path)

		if removeErr != nil {
			return fmt.Errorf(
				"cannot write JSON file %q: %w; cannot remove incomplete file: %v",
				path, cause, removeErr,
			)
		}

		return fmt.Errorf("cannot write JSON file %q: %w", path, cause)
	}

	return nil
}

func Load(path string) (Dataset, error) {
	if path == "" {
		return Dataset{}, fmt.Errorf("input path cannot be empty")
	}

	file, err := os.Open(path)
	if err != nil {
		return Dataset{}, fmt.Errorf("cannot open JSON file %q: %w", path, err)
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, MaxFileSize+1))
	if err != nil {
		return Dataset{}, fmt.Errorf("cannot read JSON file %q: %w", path, err)
	}

	if len(data) > MaxFileSize {
		return Dataset{}, fmt.Errorf(
			"JSON file exceeds the maximum size of %d bytes",
			MaxFileSize,
		)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return Dataset{}, fmt.Errorf("invalid JSON object: %w", err)
	}

	if fields == nil {
		return Dataset{}, fmt.Errorf("JSON root must be an object")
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
		value, exists := fields[field]
		if !exists {
			return Dataset{}, fmt.Errorf("required field %q is missing", field)
		}

		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return Dataset{}, fmt.Errorf("required field %q cannot be null", field)
		}
	}

	var timestamp string
	if err := json.Unmarshal(fields["generated_at"], &timestamp); err != nil {
		return Dataset{}, fmt.Errorf("generated_at must be an RFC3339 string: %w", err)
	}

	if _, err := time.Parse(time.RFC3339, timestamp); err != nil {
		return Dataset{}, fmt.Errorf("generated_at must follow RFC3339 format: %w", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var d Dataset
	if err := decoder.Decode(&d); err != nil {
		return Dataset{}, fmt.Errorf("cannot decode JSON file %q: %w", path, err)
	}

	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return Dataset{}, fmt.Errorf(
				"JSON file %q contains more than one document",
				path,
			)
		}

		return Dataset{}, fmt.Errorf(
			"unexpected content after JSON document in %q: %w",
			path,
			err,
		)
	}

	if err := d.Validate(); err != nil {
		return Dataset{}, fmt.Errorf("invalid dataset in %q: %w", path, err)
	}

	return d, nil
}
