package report

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"strconv"
	"time"

	"github.com/bobuvictoria08-star/crypto-candles-analyzer/analyzer"
	"github.com/bobuvictoria08-star/crypto-candles-analyzer/dataset"
)

//go:embed report.html
var templateFiles embed.FS

type ValueRow struct {
	Position int
	Value    float64
}

type CategoryRow struct {
	Name  string
	Range string
	Count int
	Pct   float64
}

type ReportData struct {
	Subject     string
	Variant     int
	Unit        string
	Mode        string
	Generator   string
	Seed        string
	GeneratedAt string
	ReportAt    string

	Statistics  analyzer.Statistics
	Values      []ValueRow
	Analysis    analyzer.CandleAnalysis
	Categories  []CategoryRow
	Frequencies []analyzer.ValueFrequency
	Repeated    []analyzer.ValueFrequency
}

func Render(
	d dataset.Dataset,
	analysis analyzer.CandleAnalysis,
	mode string,
	reportTime time.Time,
) ([]byte, error) {
	data := ReportData{
		Subject:     d.Subject,
		Variant:     d.Variant,
		Unit:        d.Unit,
		Mode:        mode,
		Generator:   d.Generator,
		GeneratedAt: d.GeneratedAt.Format(time.RFC3339),
		ReportAt:    reportTime.Format(time.RFC3339),
		Statistics:  analysis.Statistics,
		Analysis:    analysis,
		Frequencies: analysis.Frequencies,
		Repeated:    analysis.Repeated,
	}

	if d.Seed == nil {
		data.Seed = "Не використовувався"
	} else {
		data.Seed = strconv.FormatInt(*d.Seed, 10)
	}

	for i, value := range d.Values {
		data.Values = append(data.Values, ValueRow{
			Position: i + 1,
			Value:    value,
		})
	}

	ranges := map[string]string{
		"низька":      "10000.00–39999.99",
		"середня":     "40000.00–69999.99",
		"висока":      "70000.00–99999.99",
		"дуже висока": "100000.00–150000.00",
	}

	for _, category := range analysis.Categories {
		valueRange, ok := ranges[category.Name]
		if !ok {
			return nil, fmt.Errorf(
				"невідома категорія: %q",
				category.Name,
			)
		}

		data.Categories = append(data.Categories, CategoryRow{
			Name:  category.Name,
			Range: valueRange,
			Count: category.Count,
			Pct:   category.Pct,
		})
	}

	source, err := templateFiles.ReadFile("report.html")
	if err != nil {
		return nil, fmt.Errorf("не вдалося прочитати HTML-шаблон: %w", err)
	}

	// Видаляємо UTF-8 BOM, якщо він є.
	source = bytes.TrimPrefix(source, []byte{0xEF, 0xBB, 0xBF})

	tmpl, err := template.New("report.html").Parse(string(source))
	if err != nil {
		return nil, fmt.Errorf("помилка розбору HTML-шаблону: %w", err)
	}

	var output bytes.Buffer

	if err := tmpl.Execute(&output, data); err != nil {
		return nil, fmt.Errorf("помилка формування HTML-звіту: %w", err)
	}

	return output.Bytes(), nil
}
