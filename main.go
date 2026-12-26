package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/bobuvictoria08-star/crypto-candles-analyzer/analyzer"
	"github.com/bobuvictoria08-star/crypto-candles-analyzer/dataset"
	htmlreport "github.com/bobuvictoria08-star/crypto-candles-analyzer/report"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/cryptocandles"
)

const (
	variantNumber = 15
	variantTitle  = "Криптовалютні свічки"
	unit          = "USD"
)

type RepeatEntry struct {
	Price     float64 `json:"price"`
	Count     int     `json:"count"`
	Positions []int   `json:"positions"`
}

type RepeatsReport struct {
	Subject string        `json:"subject"`
	Unit    string        `json:"unit"`
	Repeats []RepeatEntry `json:"repeats"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "помилка: необхідно вказати підкоманду")
		printTopHelp(stderr, os.Args[0])
		return 2
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "export-repeats":
		return runExportRepeats(args[1:], stdout, stderr)
	case "help":
		return runHelp(args[1:], stdout, stderr)
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "помилка: підкоманда version не приймає аргументів")
			return 2
		}
		fmt.Fprintln(stdout, "crypto-candles-analyzer 1.0.0")
		return 0
	default:
		fmt.Fprintf(stderr, "помилка: невідома підкоманда %q\n", args[0])
		printTopHelp(stderr, os.Args[0])
		return 2
	}
}

func runHelp(args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 ||
		(len(args) == 1 && args[0] != "analyze" && args[0] != "export-repeats") {
		fmt.Fprintln(stderr, "помилка виклику: help приймає тільки analyze або export-repeats")
		return 2
	}

	if len(args) == 1 {
		if args[0] == "analyze" {
			printAnalyzeHelp(stdout, os.Args[0])
		} else {
			printExportRepeatsHelp(stdout, os.Args[0])
		}
	} else {
		printTopHelp(stdout, os.Args[0])
	}

	return 0
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "-help" || args[0] == "--help") {
		printAnalyzeHelp(stdout, os.Args[0])
		return 0
	}

	for _, arg := range args {
		if arg == "-h" || arg == "-help" || arg == "--help" {
			fmt.Fprintln(stderr, "помилка виклику: довідка -h не приймає інших аргументів")
			return 2
		}
	}

	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var mode string
	var count int
	var subject string
	var seed int64
	var input string
	var save string
	var reportPath string

	fs.StringVar(&mode, "mode", "online", "")
	fs.IntVar(&count, "count", 0, "")
	fs.StringVar(&subject, "subject", "", "")
	fs.Int64Var(&seed, "seed", 0, "")
	fs.StringVar(&input, "input", "dataset.json", "")
	fs.StringVar(&save, "save", "", "")
	fs.StringVar(&reportPath, "report", "", "")

	fs.Usage = func() {
		printAnalyzeHelp(stderr, os.Args[0])
	}

	flagNames := []string{
		"mode",
		"count",
		"subject",
		"seed",
		"input",
		"save",
		"report",
	}

	for _, name := range flagNames {
		if optionOccurrences(args, name) > 1 {
			fmt.Fprintf(
				stderr,
				"помилка виклику: прапорець --%s вказано більше одного разу\n",
				name,
			)
			return 2
		}
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printAnalyzeHelp(stdout, os.Args[0])
			return 0
		}

		fmt.Fprintf(stderr, "помилка виклику: %v\n", err)
		return 2
	}

	if fs.NArg() != 0 {
		fmt.Fprintf(
			stderr,
			"помилка виклику: зайві позиційні аргументи: %s\n",
			strings.Join(fs.Args(), " "),
		)
		return 2
	}

	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	if mode != "online" && mode != "offline" {
		fmt.Fprintf(stderr, "помилка виклику: невідомий режим %q\n", mode)
		return 2
	}

	if setFlags["save"] && save == "" {
		fmt.Fprintln(stderr, "помилка виклику: шлях --save не може бути порожнім")
		return 2
	}

	if setFlags["report"] && reportPath == "" {
		fmt.Fprintln(stderr, "помилка виклику: шлях --report не може бути порожнім")
		return 2
	}

	if setFlags["save"] && setFlags["report"] &&
		samePath(save, reportPath) {
		fmt.Fprintln(stderr, "помилка виклику: шляхи --save і --report не можуть збігатися")
		return 2
	}

	var data dataset.Dataset

	switch mode {
	case "online":
		if setFlags["input"] {
			fmt.Fprintln(stderr, "помилка виклику: прапорець --input доступний тільки в режимі offline")
			return 2
		}

		if !setFlags["count"] {
			fmt.Fprintln(stderr, "помилка виклику: у режимі online необхідно вказати --count")
			return 2
		}

		if !setFlags["subject"] {
			fmt.Fprintln(stderr, "помилка виклику: у режимі online необхідно вказати --subject")
			return 2
		}

		if count < analyzer.MinCount || count > analyzer.MaxCount {
			fmt.Fprintf(
				stderr,
				"помилка виклику: --count має бути в межах %d-%d\n",
				analyzer.MinCount,
				analyzer.MaxCount,
			)
			return 2
		}

		pair, err := analyzer.ParseTradingPair(subject)
		if err != nil {
			fmt.Fprintf(stderr, "помилка виклику: --subject: %v\n", err)
			return 2
		}

		subject = pair.String()

		var values []float64
		var generator string

		if setFlags["seed"] {
			values, err = cryptocandles.GenerateWithSeed(count, subject, seed)
			generator = dataset.GeneratorWithSeed
		} else {
			values, err = cryptocandles.Generate(count, subject)
			generator = dataset.GeneratorWithoutSeed
		}

		if err != nil {
			fmt.Fprintf(stderr, "помилка генератора: %v\n", err)
			return 1
		}

		data = dataset.Dataset{
			SchemaVersion: dataset.SchemaVersion,
			Variant:       dataset.VariantNumber,
			Subject:       subject,
			Unit:          dataset.Unit,
			Generator:     generator,
			GeneratedAt:   time.Now(),
			Values:        values,
		}

		if setFlags["seed"] {
			data.Seed = &seed
		}

		if err := data.Validate(); err != nil {
			fmt.Fprintf(stderr, "помилка перевірки даних: %v\n", err)
			return 1
		}

	case "offline":
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if setFlags[name] {
				fmt.Fprintf(
					stderr,
					"помилка виклику: прапорець --%s заборонений у режимі offline\n",
					name,
				)
				return 2
			}
		}

		if input == "" {
			fmt.Fprintln(stderr, "помилка виклику: шлях --input не може бути порожнім")
			return 2
		}

		if setFlags["report"] && samePath(input, reportPath) {
			fmt.Fprintln(stderr, "помилка виклику: шлях --report не може збігатися зі шляхом --input")
			return 2
		}

		loaded, err := dataset.Load(input)
		if err != nil {
			fmt.Fprintf(stderr, "помилка завантаження JSON: %v\n", err)
			return 1
		}

		data = loaded
	}

	series, err := analyzer.NewCandleSeries(data.Subject, data.Values)
	if err != nil {
		fmt.Fprintf(stderr, "помилка аналізу даних: %v\n", err)
		return 1
	}

	result, err := series.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "помилка аналізу даних: %v\n", err)
		return 1
	}

	var jsonData []byte
	if setFlags["save"] {
		jsonData, err = data.ToJSON()
		if err != nil {
			fmt.Fprintf(stderr, "помилка підготовки JSON: %v\n", err)
			return 1
		}
	}

	var htmlData []byte
	if setFlags["report"] {
		htmlData, err = htmlreport.Render(data, result, mode, time.Now())
		if err != nil {
			fmt.Fprintf(stderr, "помилка формування HTML-звіту: %v\n", err)
			return 1
		}
	}

	if setFlags["save"] {
		if err := writeNewFile(save, jsonData); err != nil {
			fmt.Fprintf(stderr, "помилка збереження JSON: %v\n", err)
			return 1
		}

		fmt.Fprintf(stdout, "JSON-файл збережено: %s\n", save)
	}

	if setFlags["report"] {
		if err := writeNewFile(reportPath, htmlData); err != nil {
			if setFlags["save"] {
				fmt.Fprintf(
					stderr,
					"помилка збереження HTML-звіту: %v; JSON-файл уже створено: %s\n",
					err,
					save,
				)
			} else {
				fmt.Fprintf(stderr, "помилка збереження HTML-звіту: %v\n", err)
			}
			return 1
		}

		fmt.Fprintf(stdout, "HTML-звіт збережено: %s\n", reportPath)
	}

	fmt.Fprintf(stdout, "\nРежим роботи: %s\n", mode)
	printAnalysis(stdout, data.Subject, result)

	return 0
}

func runExportRepeats(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "-help" || args[0] == "--help") {
		printExportRepeatsHelp(stdout, os.Args[0])
		return 0
	}

	for _, arg := range args {
		if arg == "-h" || arg == "-help" || arg == "--help" {
			fmt.Fprintln(stderr, "помилка виклику: довідка не приймає інших аргументів")
			return 2
		}
	}

	fs := flag.NewFlagSet("export-repeats", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var input string
	var output string

	fs.StringVar(&input, "input", "", "")
	fs.StringVar(&output, "output", "", "")

	for _, name := range []string{"input", "output"} {
		if optionOccurrences(args, name) > 1 {
			fmt.Fprintf(stderr, "помилка виклику: прапорець --%s вказано більше одного разу\n", name)
			return 2
		}
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printExportRepeatsHelp(stdout, os.Args[0])
			return 0
		}
		fmt.Fprintf(stderr, "помилка виклику: %v\n", err)
		return 2
	}

	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "помилка виклику: зайві аргументи: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}

	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	if !setFlags["input"] || !setFlags["output"] {
		fmt.Fprintln(stderr, "помилка виклику: потрібно вказати --input і --output")
		return 2
	}

	if input == "" || output == "" {
		fmt.Fprintln(stderr, "помилка виклику: шляхи до файлів не можуть бути порожніми")
		return 2
	}

	if samePath(input, output) {
		fmt.Fprintln(stderr, "помилка виклику: вхідний і вихідний файли не можуть збігатися")
		return 2
	}

	data, err := dataset.Load(input)
	if err != nil {
		fmt.Fprintf(stderr, "помилка читання вхідного файлу: %v\n", err)
		return 1
	}

	positionsByPrice := make(map[float64][]int)
	order := make([]float64, 0, len(data.Values))

	for i, price := range data.Values {
		if _, exists := positionsByPrice[price]; !exists {
			order = append(order, price)
		}
		positionsByPrice[price] = append(positionsByPrice[price], i+1)
	}

	repeats := make([]RepeatEntry, 0)

	for _, price := range order {
		positions := positionsByPrice[price]
		if len(positions) > 1 {
			repeats = append(repeats, RepeatEntry{
				Price:     price,
				Count:     len(positions),
				Positions: positions,
			})
		}
	}

	report := RepeatsReport{
		Subject: data.Subject,
		Unit:    data.Unit,
		Repeats: repeats,
	}

	content, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "помилка формування JSON: %v\n", err)
		return 1
	}

	content = append(content, '\n')

	if err := writeNewFile(output, content); err != nil {
		fmt.Fprintf(stderr, "помилка запису файлу: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "JSON-звіт повторів збережено: %s\n", output)
	return 0
}

func writeNewFile(path string, content []byte) error {
	if path == "" {
		return fmt.Errorf("шлях до файлу не може бути порожнім")
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("не вдалося створити файл %q: %w", path, err)
	}

	n, writeErr := file.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}

	closeErr := file.Close()

	if writeErr != nil || closeErr != nil {
		cause := errors.Join(writeErr, closeErr)
		removeErr := os.Remove(path)

		if removeErr != nil {
			return fmt.Errorf(
				"помилка запису файлу %q: %w; не вдалося видалити неповний файл: %v",
				path,
				cause,
				removeErr,
			)
		}

		return fmt.Errorf("помилка запису файлу %q: %w", path, cause)
	}

	return nil
}

func samePath(first, second string) bool {
	firstAbs, err1 := filepath.Abs(first)
	secondAbs, err2 := filepath.Abs(second)

	if err1 != nil || err2 != nil {
		return filepath.Clean(first) == filepath.Clean(second)
	}

	firstAbs = filepath.Clean(firstAbs)
	secondAbs = filepath.Clean(secondAbs)

	if runtime.GOOS == "windows" {
		return strings.EqualFold(firstAbs, secondAbs)
	}

	return firstAbs == secondAbs
}

func optionOccurrences(args []string, name string) int {
	count := 0

	for _, arg := range args {
		if arg == "-"+name || arg == "--"+name ||
			strings.HasPrefix(arg, "-"+name+"=") ||
			strings.HasPrefix(arg, "--"+name+"=") {
			count++
		}
	}

	return count
}

func printTopHelp(w io.Writer, program string) {
	fmt.Fprintf(w, "Назва програми: %s\n", filepath.Base(program))
	fmt.Fprintf(w, "Варіант %d: %s\n", variantNumber, variantTitle)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  analyze         Аналіз криптовалютних свічок")
	fmt.Fprintln(w, "  export-repeats  Експорт повторюваних цін")
	fmt.Fprintln(w, "  help            Показати довідку")
	fmt.Fprintln(w, "  version         Показати версію")
}

func printAnalyzeHelp(w io.Writer, program string) {
	fmt.Fprintf(w, "Назва програми: %s\n", filepath.Base(program))
	fmt.Fprintf(w, "Варіант %d: %s\n", variantNumber, variantTitle)

	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  Online:")
	fmt.Fprintln(w, "    analyze --mode online --count <5-100> --subject <пара> [--seed <int64>] [--save <шлях>] [--report <шлях>]")
	fmt.Fprintln(w, "  Offline:")
	fmt.Fprintln(w, "    analyze --mode offline [--input <шлях>] [--report <шлях>]")
	fmt.Fprintln(w)

	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --mode     Режим роботи: online (за замовчуванням) або offline")
	fmt.Fprintln(w, "  --count    Кількість спостережень (5-100, тільки online)")
	fmt.Fprintln(w, "  --subject  Торгова пара (тільки online)")
	fmt.Fprintln(w, "  --seed     Початкове значення генератора (тільки online)")
	fmt.Fprintln(w, "  --save     Шлях для збереження JSON (тільки online)")
	fmt.Fprintln(w, "  --input    Шлях до JSON-файлу (тільки offline, за замовчуванням dataset.json)")
	fmt.Fprintln(w, "  --report   Шлях для збереження HTML-звіту (online та offline)")
}

func printExportRepeatsHelp(w io.Writer, program string) {
	fmt.Fprintf(w, "Назва програми: %s\n", filepath.Base(program))
	fmt.Fprintf(w, "Варіант %d: %s\n", variantNumber, variantTitle)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  export-repeats --input <dataset.json> --output <repeats.json>")
	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --input   Шлях до вхідного JSON-файлу")
	fmt.Fprintln(w, "  --output  Шлях до вихідного JSON-звіту")
}

func printAnalysis(w io.Writer, subject string, result analyzer.CandleAnalysis) {
	fmt.Fprintln(w, "=== РЕЗУЛЬТАТИ АНАЛІЗУ ===")
	fmt.Fprintf(w, "Пара: %s | Кількість спостережень: %d\n",
		subject, result.Statistics.Count)

	fmt.Fprintf(
		w,
		"Сума: %.2f %s | Мін: %.2f %s | Макс: %.2f %s | Середнє: %.2f %s\n",
		result.Statistics.Sum,
		unit,
		result.Statistics.Min,
		unit,
		result.Statistics.Max,
		unit,
		result.Statistics.Avg,
		unit,
	)

	fmt.Fprintf(
		w,
		"\nЗростань: %d | Спадань: %d | Однакових: %d | Макс. зміна: %.2f %s\n",
		result.Rises,
		result.Falls,
		result.Equal,
		result.MaxChange,
		unit,
	)

	fmt.Fprintln(w, "\nРозподіл за категоріями:")

	labels := map[string]string{
		"низька":      "низька (10000.00-39999.99 USD)",
		"середня":     "середня (40000.00-69999.99 USD)",
		"висока":      "висока (70000.00-99999.99 USD)",
		"дуже висока": "дуже висока (100000.00-150000.00 USD)",
	}

	for _, category := range result.Categories {
		fmt.Fprintf(
			w,
			"  - %s: %d (%.1f%%)\n",
			labels[category.Name],
			category.Count,
			category.Pct,
		)
	}

	fmt.Fprintln(w, "\nПовторювані значення:")

	if len(result.Repeated) == 0 {
		fmt.Fprintln(w, "  Немає")
	} else {
		for _, item := range result.Repeated {
			fmt.Fprintf(
				w,
				"  - %.2f %s (кількість: %d)\n",
				item.Value,
				unit,
				item.Count,
			)
		}
	}
}
