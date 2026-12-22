package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/bobuvictoria08-star/crypto-candles-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/cryptocandles"
)

const (
	variantNumber = 15
	variantTitle  = "Криптовалютні свічки"
	unit          = "USD"
)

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
	case "help":
		return runHelp(args[1:], stdout, stderr)
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "помилка: підкоманда version не приймає аргументів")
			return 2
		}
		fmt.Fprintf(stdout, "crypto-candles-analyzer 1.0.0\n")
		return 0
	default:
		fmt.Fprintf(stderr, "помилка: невідома підкоманда %q\n", args[0])
		printTopHelp(stderr, os.Args[0])
		return 2
	}
}

func runHelp(args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 || (len(args) == 1 && args[0] != "analyze") {
		fmt.Fprintln(stderr, "помилка виклику: help приймає тільки необов'язковий аргумент analyze")
		return 2
	}
	if len(args) == 1 {
		printAnalyzeHelp(stdout, os.Args[0])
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

	var count int
	var subject string
	var seed int64
	fs.IntVar(&count, "count", 0, "")
	fs.StringVar(&subject, "subject", "", "")
	fs.Int64Var(&seed, "seed", 0, "")
	fs.Usage = func() {
		printAnalyzeHelp(stderr, os.Args[0])
	}

	for _, name := range []string{"count", "subject", "seed"} {
		if optionOccurrences(args, name) > 1 {
			fmt.Fprintf(stderr, "помилка виклику: прапорець --%s вказано більше одного разу\n", name)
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
		fmt.Fprintf(stderr, "помилка виклику: зайві позиційні аргументи: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}

	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})
	if !setFlags["count"] {
		fmt.Fprintln(stderr, "помилка виклику: обов'язковий прапорець --count")
		return 2
	}
	if !setFlags["subject"] {
		fmt.Fprintln(stderr, "помилка виклику: обов'язковий прапорець --subject")
		return 2
	}
	if count < analyzer.MinCount || count > analyzer.MaxCount {
		fmt.Fprintf(stderr, "помилка виклику: --count має бути в межах %d-%d\n", analyzer.MinCount, analyzer.MaxCount)
		return 2
	}

	subject = strings.TrimSpace(subject)
	if subject == "" {
		fmt.Fprintln(stderr, "помилка виклику: --subject не може бути порожнім")
		return 2
	}
	if runeCount(subject) > 100 {
		fmt.Fprintln(stderr, "помилка виклику: --subject не може перевищувати 100 символів")
		return 2
	}

	var (
		values []float64
		err    error
	)
	if setFlags["seed"] {
		values, err = cryptocandles.GenerateWithSeed(count, subject, seed)
	} else {
		values, err = cryptocandles.Generate(count, subject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "помилка генератора: %v\n", err)
		return 1
	}

	series, err := analyzer.NewCandleSeries(subject, values)
	if err != nil {
		fmt.Fprintf(stderr, "помилка аналізу даних: %v\n", err)
		return 1
	}
	result, err := series.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "помилка аналізу даних: %v\n", err)
		return 1
	}
	printAnalysis(stdout, subject, result)
	return 0
}

func optionOccurrences(args []string, name string) int {
	count := 0
	for _, arg := range args {
		if arg == "-"+name || arg == "--"+name ||
			strings.HasPrefix(arg, "-"+name+"=") || strings.HasPrefix(arg, "--"+name+"=") {
			count++
		}
	}
	return count
}

func runeCount(value string) int {
	return len([]rune(value))
}

func printTopHelp(w io.Writer, program string) {
	fmt.Fprintf(w, "Назва програми: %s\n", filepath.Base(program))
	fmt.Fprintf(w, "Варіант %d: %s\n", variantNumber, variantTitle)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  analyze  Аналіз криптовалютних свічок")
	fmt.Fprintln(w, "  help     Показати довідку")
	fmt.Fprintln(w, "  version  Показати версію")
}

func printAnalyzeHelp(w io.Writer, program string) {
	fmt.Fprintf(w, "Назва програми: %s\n", filepath.Base(program))
	fmt.Fprintf(w, "Варіант %d: %s\n", variantNumber, variantTitle)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  analyze --count <5-100> --subject <назва> [--seed <int64>]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --count    Кількість спостережень (обов'язково)")
	fmt.Fprintln(w, "  --subject  Торгова пара (обов'язково)")
	fmt.Fprintln(w, "  --seed     Початкове значення генератора (необов'язково)")
}

func printAnalysis(w io.Writer, subject string, result analyzer.CandleAnalysis) {
	fmt.Fprintln(w, "=== РЕЗУЛЬТАТИ АНАЛІЗУ ===")
	fmt.Fprintf(w, "Пара: %s | Кількість спостережень: %d\n", subject, result.Statistics.Count)
	fmt.Fprintf(w, "Сума: %.2f %s | Мін: %.2f %s | Макс: %.2f %s | Середнє: %.2f %s\n",
		result.Statistics.Sum, unit, result.Statistics.Min, unit, result.Statistics.Max, unit, result.Statistics.Avg, unit)
	fmt.Fprintf(w, "\nЗростань: %d | Спадань: %d | Однакових: %d | Макс. зміна: %.2f %s\n",
		result.Rises, result.Falls, result.Equal, result.MaxChange, unit)

	fmt.Fprintln(w, "\nРозподіл за категоріями:")
	labels := map[string]string{
		"низька":      "низька (10000.00-39999.99 USD)",
		"середня":     "середня (40000.00-69999.99 USD)",
		"висока":      "висока (70000.00-99999.99 USD)",
		"дуже висока": "дуже висока (100000.00-150000.00 USD)",
	}
	for _, category := range result.Categories {
		fmt.Fprintf(w, "  - %s: %d (%.1f%%)\n", labels[category.Name], category.Count, category.Pct)
	}

	fmt.Fprintln(w, "\nПовторювані значення:")
	if len(result.Repeated) == 0 {
		fmt.Fprintln(w, "  Немає")
	} else {
		for _, item := range result.Repeated {
			fmt.Fprintf(w, "  - %.2f %s (кількість: %d)\n", item.Value, unit, item.Count)
		}
	}
}
