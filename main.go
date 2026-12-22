package main

import (
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/cryptocandles"
)

const (
	variantNumber = 15
	variantTitle  = "Криптовалютні свічки"
	unit          = "USD"
	minCount      = 5
	maxCount      = 100
	minPrice      = 10000.0
	maxPrice      = 150000.0
	lowMax        = 39999.99
	midMax        = 69999.99
	highMax       = 99999.99
)

func main() {
	fmt.Printf("Варіант %d: %s\n", variantNumber, variantTitle)

	var count int
	for {
		fmt.Printf("Введіть кількість спостережень (%d-%d): ", minCount, maxCount)
		_, err := fmt.Scan(&count)
		if err == io.EOF {
			fmt.Println("Введення перервано.")
			return
		}
		if err != nil {
			var bad string
			fmt.Scanln(&bad)
			fmt.Println("Помилка формату: введіть ціле число.")
			continue
		}
		if count <= 0 {
			fmt.Printf("Помилка: кількість має бути додатною (отримано %d).\n", count)
			continue
		}
		if count < minCount || count > maxCount {
			fmt.Printf("Помилка: кількість має бути в межах %d-%d.\n", minCount, maxCount)
			continue
		}
		break
	}

	var pair string
	for {
		fmt.Print("Введіть торгову пару (наприклад, BTC-USD): ")
		_, err := fmt.Scan(&pair)
		if err == io.EOF {
			fmt.Println("Введення перервано.")
			return
		}
		pair = strings.TrimSpace(pair)
		if err != nil || pair == "" {
			var bad string
			fmt.Scanln(&bad)
			fmt.Println("Помилка: торгова пара не може бути порожньою.")
			continue
		}
		break
	}

	values, err := cryptocandles.Generate(count, pair)
	if err != nil {
		fmt.Printf("Помилка генератора: %v\n", err)
		return
	}
	if len(values) == 0 || len(values) != count {
		fmt.Printf("Помилка даних: очікувалося %d значень, отримано %d.\n", count, len(values))
		return
	}
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < minPrice || v > maxPrice {
			fmt.Printf("Помилка даних: значення №%d (%.2f %s) поза діапазоном %.2f-%.2f %s.\n",
				i+1, v, unit, minPrice, maxPrice, unit)
			return
		}
	}

	sum := 0.0
	minVal := values[0]
	maxVal := values[0]
	catNames := []string{"низька", "середня", "висока", "дуже висока"}
	catLabels := []string{
		"низька (10000.00-39999.99 USD)",
		"середня (40000.00-69999.99 USD)",
		"висока (70000.00-99999.99 USD)",
		"дуже висока (100000.00-150000.00 USD)",
	}
	counts := make(map[string]int, len(catNames))

	for _, v := range values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		switch {
		case v <= lowMax:
			counts["низька"]++
		case v <= midMax:
			counts["середня"]++
		case v <= highMax:
			counts["висока"]++
		default:
			counts["дуже висока"]++
		}
	}
	avg := sum / float64(len(values))

	freq := make(map[float64]int, len(values))
	order := make([]float64, 0, len(values))
	for _, v := range values {
		if freq[v] == 0 {
			order = append(order, v)
		}
		freq[v]++
	}
	repeatedMap := make([]float64, 0)
	for _, v := range order {
		if freq[v] > 1 {
			repeatedMap = append(repeatedMap, v)
		}
	}

	repeatedPairs := make([]float64, 0)
	seen := make(map[float64]bool)
	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				if !seen[values[i]] {
					seen[values[i]] = true
					repeatedPairs = append(repeatedPairs, values[i])
				}
				break
			}
		}
	}

	fmt.Println("\n=== РЕЗУЛЬТАТИ АНАЛІЗУ ===")
	fmt.Printf("Пара: %s | Кількість спостережень: %d\n", pair, len(values))
	fmt.Printf("Сума: %.2f %s | Мін: %.2f %s | Макс: %.2f %s | Середнє: %.2f %s\n",
		sum, unit, minVal, unit, maxVal, unit, avg, unit)
	rises, falls, equal := 0, 0, 0
	maxDiff := 0.0
	for i := 1; i < len(values); i++ {
		diff := values[i] - values[i-1]
		if diff > 0 {
			rises++
		} else if diff < 0 {
			falls++
		} else {
			equal++
		}
		if math.Abs(diff) > maxDiff {
			maxDiff = math.Abs(diff)
		}
	}
	fmt.Printf("\nЗростань: %d | Спадань: %d | Однакових: %d | Макс. зміна:  %.2f %s\n",
		rises, falls, equal, maxDiff, unit)

	fmt.Println("\nРозподіл за категоріями:")
	for i := range catNames {
		n := counts[catNames[i]]
		pct := float64(n) * 100.0 / float64(len(values))
		fmt.Printf("  - %s: %d (%.1f%%)\n", catLabels[i], n, pct)
	}

	fmt.Println("\nПовторювані значення (O(n), через map):")
	if len(repeatedMap) == 0 {
		fmt.Println("  Немає")
	} else {
		for _, v := range repeatedMap {
			fmt.Printf("  - %.2f %s (кількість: %d)\n", v, unit, freq[v])
		}
	}

	fmt.Println("\nПовторювані значення (O(n^2), попарне порівняння):")
	if len(repeatedPairs) == 0 {
		fmt.Println("  Немає")
	} else {
		for _, v := range repeatedPairs {
			fmt.Printf("  - %.2f %s\n", v, unit)
		}
	}
}
