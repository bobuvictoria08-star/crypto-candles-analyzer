package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/bobuvictoria08-star/crypto-candles-analyzer/analyzer"
	"github.com/bobuvictoria08-star/crypto-candles-analyzer/dataset"
)

func TestRender(t *testing.T) {
	seed := int64(0)

	d := dataset.Dataset{
		SchemaVersion: dataset.SchemaVersion,
		Variant:       dataset.VariantNumber,
		Subject:       "BTC-USDT",
		Unit:          dataset.Unit,
		Generator:     "online",
		GeneratedAt:   time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC),
		Seed:          &seed,
		Values:        []float64{10000, 25000, 50000, 75000, 100000},
	}

	series, err := analyzer.NewCandleSeries(d.Subject, d.Values)
	if err != nil {
		t.Fatalf("NewCandleSeries() error: %v", err)
	}

	analysis, err := series.Analyze()
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}

	reportTime := time.Date(2026, 12, 25, 11, 0, 0, 0, time.UTC)

	output, err := Render(d, analysis, "online", reportTime)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}

	html := string(output)

	required := []string{
		"<!DOCTYPE html>",
		"lang=\"uk\"",
		"BTC-USDT",
		"Звіт аналізу криптовалютних свічок",
		"2026-12-25T10:00:00Z",
		"2026-12-25T11:00:00Z",
		"10000",
		"25000",
		"50000",
		"75000",
		"100000",
		"низька",
		"середня",
		"висока",
		"дуже висока",
	}

	for _, item := range required {
		if !strings.Contains(html, item) {
			t.Errorf("HTML report does not contain %q", item)
		}
	}
}

func TestRenderEscapesUntrustedMetadata(t *testing.T) {
	d := dataset.Dataset{
		SchemaVersion: dataset.SchemaVersion,
		Variant:       dataset.VariantNumber,
		Subject:       "BTC-USDT",
		Unit:          dataset.Unit,
		Generator:     "online",
		GeneratedAt:   time.Now().UTC(),
		Values:        []float64{10000, 20000, 30000, 40000, 50000},
	}

	series, err := analyzer.NewCandleSeries(d.Subject, d.Values)
	if err != nil {
		t.Fatal(err)
	}

	analysis, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}

	// Перевіряємо HTML escaping на недовіреному значенні.
	d.Subject = "BTC-USDT"
	d.Generator = `<script>alert("test")</script>`

	output, err := Render(d, analysis, "online", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	html := string(output)

	if strings.Contains(html, `<script>alert("test")</script>`) {
		t.Fatal("unescaped script found in HTML")
	}

	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("escaped script was not found in HTML")
	}
}

func TestRenderWithoutSeed(t *testing.T) {
	d := dataset.Dataset{
		SchemaVersion: dataset.SchemaVersion,
		Variant:       dataset.VariantNumber,
		Subject:       "ETH-USDT",
		Unit:          dataset.Unit,
		Generator:     "online",
		GeneratedAt:   time.Now().UTC(),
		Seed:          nil,
		Values:        []float64{11000, 21000, 31000, 41000, 51000},
	}

	series, err := analyzer.NewCandleSeries(d.Subject, d.Values)
	if err != nil {
		t.Fatal(err)
	}

	analysis, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}

	output, err := Render(d, analysis, "online", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Contains(output, []byte("Не використовувався")) {
		t.Fatal("missing seed message")
	}
}

func TestReportDataJSONFields(t *testing.T) {
	data := ReportData{
		Subject: "BTC-USDT",
		Variant: 15,
		Unit:    "USD",
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(encoded) == 0 {
		t.Fatal("JSON encoding returned empty result")
	}
}

func TestRenderLongestValidSubject(t *testing.T) {
	subject := "ABCDEFGHIJ-BCDEFGHIJ2"

	values := []float64{10000, 20000, 30000, 40000, 50000}

	d := dataset.Dataset{
		SchemaVersion: dataset.SchemaVersion,
		Variant:       dataset.VariantNumber,
		Subject:       subject,
		Unit:          dataset.Unit,
		Generator:     "online",
		GeneratedAt:   time.Now().UTC(),
		Values:        values,
	}

	series, err := analyzer.NewCandleSeries(d.Subject, d.Values)
	if err != nil {
		t.Fatal(err)
	}

	analysis, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}

	output, err := Render(d, analysis, "online", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	html := string(output)

	if !strings.Contains(html, subject) {
		t.Fatal("longest valid subject was not found in HTML")
	}

	if !strings.Contains(html, "overflow-wrap: anywhere") {
		t.Fatal("CSS wrapping rule was not found")
	}
}

func TestRenderZeroCountCategories(t *testing.T) {
	d := dataset.Dataset{
		SchemaVersion: dataset.SchemaVersion,
		Variant:       dataset.VariantNumber,
		Subject:       "BTC-USDT",
		Unit:          dataset.Unit,
		Generator:     "online",
		GeneratedAt:   time.Now().UTC(),
		Values:        []float64{10000, 11000, 12000, 13000, 14000},
	}

	series, err := analyzer.NewCandleSeries(d.Subject, d.Values)
	if err != nil {
		t.Fatal(err)
	}

	analysis, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}

	output, err := Render(d, analysis, "online", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	html := string(output)

	for _, category := range analysis.Categories {
		if !strings.Contains(html, category.Name) {
			t.Errorf("category %q is missing from HTML", category.Name)
		}

		if category.Count == 0 && !strings.Contains(
			html,
			category.Name+"</td>",
		) {
			t.Errorf("zero-count category %q is not displayed", category.Name)
		}
	}
}

func TestRenderWithoutRepeatedValues(t *testing.T) {
	d := dataset.Dataset{
		SchemaVersion: dataset.SchemaVersion,
		Variant:       dataset.VariantNumber,
		Subject:       "BTC-USDT",
		Unit:          dataset.Unit,
		Generator:     "online",
		GeneratedAt:   time.Now().UTC(),
		Values:        []float64{11000, 22000, 33000, 44000, 55000},
	}

	series, err := analyzer.NewCandleSeries(d.Subject, d.Values)
	if err != nil {
		t.Fatal(err)
	}

	analysis, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}

	if len(analysis.Repeated) != 0 {
		t.Fatal("expected no repeated values")
	}

	output, err := Render(d, analysis, "online", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		string(output),
		"У наборі даних повторюваних значень немає.",
	) {
		t.Fatal("missing message about absence of repeated values")
	}
}
