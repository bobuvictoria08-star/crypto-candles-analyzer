package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/bobuvictoria08-star/crypto-candles-analyzer/analyzer"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "analyze":
		fs := flag.NewFlagSet("analyze", flag.ExitOnError)
		symbol := fs.String("symbol", "BTCUSDT", "торгова пара")
		limit := fs.Int("limit", 5, "кількість свічок для аналізу")
		format := fs.String("format", "text", "формат виводу (text|json)")
		_ = fs.Parse(os.Args[2:])

		candles := []analyzer.Candle{
			{Open: 100, High: 110, Low: 98, Close: 105},
			{Open: 105, High: 112, Low: 102, Close: 105},
			{Open: 105, High: 108, Low: 99, Close: 101},
		}
		if *limit > 0 && *limit < len(candles) {
			candles = candles[:*limit]
		}

		summary, err := analyzer.Analyze(candles)
		if err != nil {
			fmt.Fprintf(os.Stderr, "помилка аналізу: %v\n", err)
			os.Exit(1)
		}

		if *format == "json" {
			fmt.Printf(`{"symbol":%q,"count":%d,"min_low":%.2f,"max_high":%.2f,"avg_close":%.2f}`+"\n",
				*symbol, summary.Count, summary.MinLow, summary.MaxHigh, summary.AvgClose)
			return
		}

		fmt.Printf("Варіант %d (%s) | %s | свічок: %d | min: %.2f | max: %.2f | avg close: %.2f\n",
			analyzer.VariantNumber, analyzer.VariantTitle, *symbol,
			summary.Count, summary.MinLow, summary.MaxHigh, summary.AvgClose)

	case "version":
		fmt.Printf("crypto-candles-analyzer %s\n", analyzer.Version)

	case "help", "-h", "--help":
		printHelp()

	default:
		fmt.Fprintf(os.Stderr, "невідома підкоманда: %s\n\n", os.Args[1])
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println(`Використання:
  crypto-candles-analyzer <команда> [прапорці]

Команди:
  analyze   Запустити аналіз свічок (--symbol BTCUSDT --limit 5 --format text|json)
  version   Показати версію CLI
  help      Показати цю довідку`)
}
