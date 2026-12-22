package analyzer

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

const (
	MinCount = 5
	MaxCount = 100
	MinPrice = 10000.0
	MaxPrice = 150000.0

	LowMax  = 39999.99
	MidMax  = 69999.99
	HighMax = 99999.99
)

var CategoryNames = []string{"низька", "середня", "висока", "дуже висока"}

type CandleSeries struct {
	Subject string
	Values  []float64
}

type Statistics struct {
	Count int
	Sum   float64
	Min   float64
	Max   float64
	Avg   float64
}

type CategoryCount struct {
	Name  string
	Count int
	Pct   float64
}

type ValueFrequency struct {
	Value float64
	Count int
}

type CandleAnalysis struct {
	Statistics  Statistics
	Categories  []CategoryCount
	Frequencies []ValueFrequency
	Repeated    []ValueFrequency
	Rises       int
	Falls       int
	Equal       int
	MaxChange   float64
}

func NewCandleSeries(subject string, values []float64) (*CandleSeries, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, errors.New("subject must not be empty")
	}
	pair, err := ParseTradingPair(subject)
	if err != nil {
		return nil, err
	}
	subject = pair.String()
	if utf8.RuneCountInString(subject) > 100 {
		return nil, errors.New("subject must not exceed 100 characters")
	}
	if len(values) < MinCount || len(values) > MaxCount {
		return nil, fmt.Errorf("value count must be between %d and %d: got %d", MinCount, MaxCount, len(values))
	}
	for i, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("value %d must be finite", i+1)
		}
		if value < MinPrice || value > MaxPrice {
			return nil, fmt.Errorf("value %d (%v) is outside range %.2f-%.2f", i+1, value, MinPrice, MaxPrice)
		}
	}

	return &CandleSeries{Subject: subject, Values: append([]float64(nil), values...)}, nil
}

func (s CandleSeries) Validate() error {
	pair, err := ParseTradingPair(s.Subject)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(pair.String()) > 100 {
		return errors.New("subject must not exceed 100 characters")
	}
	if len(s.Values) < MinCount || len(s.Values) > MaxCount {
		return fmt.Errorf("value count must be between %d and %d: got %d", MinCount, MaxCount, len(s.Values))
	}
	for i, value := range s.Values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("value %d must be finite", i+1)
		}
		if value < MinPrice || value > MaxPrice {
			return fmt.Errorf("value %d (%v) is outside range %.2f-%.2f", i+1, value, MinPrice, MaxPrice)
		}
	}
	return nil
}

func (s *CandleSeries) Analyze() (CandleAnalysis, error) {
	if s == nil {
		return CandleAnalysis{}, errors.New("candle series is nil")
	}
	if err := s.Validate(); err != nil {
		return CandleAnalysis{}, err
	}

	sum := 0.0
	minValue := s.Values[0]
	maxValue := s.Values[0]
	categoryCounts := make([]int, len(CategoryNames))
	frequency := make(map[float64]int, len(s.Values))
	frequencyOrder := make([]float64, 0, len(s.Values))

	for _, value := range s.Values {
		sum += value
		if value < minValue {
			minValue = value
		}
		if value > maxValue {
			maxValue = value
		}

		category := 3
		switch {
		case value <= LowMax:
			category = 0
		case value <= MidMax:
			category = 1
		case value <= HighMax:
			category = 2
		}
		categoryCounts[category]++

		if frequency[value] == 0 {
			frequencyOrder = append(frequencyOrder, value)
		}
		frequency[value]++
	}

	categories := make([]CategoryCount, len(CategoryNames))
	for i, name := range CategoryNames {
		categories[i] = CategoryCount{
			Name:  name,
			Count: categoryCounts[i],
			Pct:   float64(categoryCounts[i]) * 100 / float64(len(s.Values)),
		}
	}

	frequencies := make([]ValueFrequency, 0, len(frequencyOrder))
	repeated := make([]ValueFrequency, 0)
	for _, value := range frequencyOrder {
		item := ValueFrequency{Value: value, Count: frequency[value]}
		frequencies = append(frequencies, item)
		if item.Count > 1 {
			repeated = append(repeated, item)
		}
	}

	rises, falls, equal := 0, 0, 0
	maxChange := 0.0
	for i := 1; i < len(s.Values); i++ {
		change := s.Values[i] - s.Values[i-1]
		switch {
		case change > 0:
			rises++
		case change < 0:
			falls++
		default:
			equal++
		}
		if magnitude := math.Abs(change); magnitude > maxChange {
			maxChange = magnitude
		}
	}

	return CandleAnalysis{
		Statistics: Statistics{
			Count: len(s.Values),
			Sum:   sum,
			Min:   minValue,
			Max:   maxValue,
			Avg:   sum / float64(len(s.Values)),
		},
		Categories:  categories,
		Frequencies: frequencies,
		Repeated:    repeated,
		Rises:       rises,
		Falls:       falls,
		Equal:       equal,
		MaxChange:   maxChange,
	}, nil
}
