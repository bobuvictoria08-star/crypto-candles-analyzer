package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bobuvictoria08-star/crypto-candles-analyzer/dataset"
)

func TestRunHelpAndVersion(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"help", []string{"help"}, "Підкоманди:"},
		{"analyze help", []string{"analyze", "--help"}, "Прапорці:"},
		{"version", []string{"version"}, "1.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(tt.args, &stdout, &stderr)

			if code != 0 {
				t.Fatalf("очікувався код 0, отримано %d: %s", code, stderr.String())
			}

			if !strings.Contains(stdout.String(), tt.want) {
				t.Errorf("вивід не містить %q", tt.want)
			}
		})
	}
}

func TestRunCLIValidation(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			"невідомий режим",
			[]string{"analyze", "--mode", "test", "--count", "5", "--subject", "BTC-USDT"},
			"невідомий режим",
		},
		{
			"заборонений count offline",
			[]string{"analyze", "--mode", "offline", "--count", "5"},
			"заборонений у режимі offline",
		},
		{
			"порожній шлях report",
			[]string{"analyze", "--mode", "online", "--count", "5", "--subject", "BTC-USDT", "--report="},
			"шлях --report не може бути порожнім",
		},
		{
			"зайві аргументи",
			[]string{"analyze", "--mode", "online", "--count", "5", "--subject", "BTC-USDT", "extra"},
			"зайві позиційні аргументи",
		},
		{
			"невідомий прапорець",
			[]string{"analyze", "--unknown"},
			"unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(tt.args, &stdout, &stderr)

			if code != 2 {
				t.Errorf("очікувався код 2, отримано %d", code)
			}

			if !strings.Contains(stderr.String(), tt.want) {
				t.Errorf("очікуване повідомлення %q, отримано: %s", tt.want, stderr.String())
			}
		})
	}
}

func TestRunOnlineSaveAndReport(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "data.json")
	htmlPath := filepath.Join(dir, "report.html")

	var stdout, stderr bytes.Buffer

	code := run([]string{
		"analyze",
		"--mode", "online",
		"--count", "5",
		"--subject", "BTC-USDT",
		"--seed", "0",
		"--save", jsonPath,
		"--report", htmlPath,
	}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("очікувався код 0, отримано %d: %s", code, stderr.String())
	}

	for _, path := range []string{jsonPath, htmlPath} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("файл %s не створено: %v", path, err)
		}
	}

	if !strings.Contains(stdout.String(), "JSON-файл збережено") {
		t.Error("у виводі немає повідомлення про збереження JSON")
	}

	if !strings.Contains(stdout.String(), "HTML-звіт збережено") {
		t.Error("у виводі немає повідомлення про збереження HTML")
	}
}

func TestRunOffline(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.json")

	seed := int64(0)

	data := dataset.Dataset{
		SchemaVersion: dataset.SchemaVersion,
		Variant:       dataset.VariantNumber,
		Subject:       "BTC-USDT",
		Unit:          dataset.Unit,
		Generator:     dataset.GeneratorWithSeed,
		GeneratedAt:   time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC),
		Seed:          &seed,
		Values:        []float64{28450.25, 52400.80, 52400.80, 85000, 126800.10},
	}

	if err := data.Save(inputPath); err != nil {
		t.Fatalf("не вдалося створити тестовий JSON: %v", err)
	}

	var stdout, stderr bytes.Buffer

	code := run([]string{
		"analyze",
		"--mode", "offline",
		"--input", inputPath,
	}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("очікувався код 0, отримано %d: %s", code, stderr.String())
	}

	if !strings.Contains(stdout.String(), "Режим роботи: offline") {
		t.Error("у виводі не підтверджено offline-режим")
	}

	if !strings.Contains(stdout.String(), "BTC-USDT") {
		t.Error("у виводі немає торгової пари")
	}
}

func TestWriteNewFileDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.txt")

	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}

	err := writeNewFile(path, []byte("new"))

	if err == nil {
		t.Fatal("очікувалася помилка перезапису")
	}

	content, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}

	if string(content) != "original" {
		t.Errorf("вміст файлу змінився: %s", content)
	}
}

func TestSamePath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")

	if !samePath(path, filepath.Join(dir, ".", "data.json")) {
		t.Error("однакові шляхи не розпізнано")
	}

	if samePath(path, filepath.Join(dir, "other.json")) {
		t.Error("різні шляхи помилково розпізнано як однакові")
	}
}
