package analyzer

import (
	"errors"
	"math"
)

const (
	VariantNumber = 15
	VariantTitle  = "Криптовалютні свічки"
	Unit          = "USD"
	Version       = "0.3.0-lab3"
)

var (
	ErrEmptyCandles  = errors.New("candles slice is empty")
	ErrInvalidCandle = errors.New("candle contains invalid OHLC values")
)

type Candle struct {
	Open  float64
	High  float64
	Low   float64
	Close float64
}

type Summary struct {
	Count           int
	MinLow          float64
	MaxHigh         float64
	AvgClose        float64
	BullishCount    int
	BearishCount    int
	DojiCount       int
	DuplicateCloses []float64
}

func ValidateCandle(c Candle) error {
	if c.Low <= 0 || c.High <= 0 || c.Open <= 0 || c.Close <= 0 {
		return ErrInvalidCandle
	}
	if c.Low > c.High {
		return ErrInvalidCandle
	}
	if c.Open < c.Low || c.Open > c.High || c.Close < c.Low || c.Close > c.High {
		return ErrInvalidCandle
	}
	return nil
}

func Analyze(candles []Candle) (Summary, error) {
	if len(candles) == 0 {
		return Summary{}, ErrEmptyCandles
	}

	var sum Summary
	sum.Count = len(candles)
	sum.MinLow = math.Inf(1)
	sum.MaxHigh = math.Inf(-1)

	seenClose := make(map[float64]int, len(candles))
	var closeTotal float64

	for _, c := range candles {
		if err := ValidateCandle(c); err != nil {
			return Summary{}, err
		}
		if c.Low < sum.MinLow {
			sum.MinLow = c.Low
		}
		if c.High > sum.MaxHigh {
			sum.MaxHigh = c.High
		}
		closeTotal += c.Close

		switch {
		case c.Close > c.Open:
			sum.BullishCount++
		case c.Close < c.Open:
			sum.BearishCount++
		default:
			sum.DojiCount++
		}

		seenClose[c.Close]++
	}

	sum.AvgClose = closeTotal / float64(len(candles))
	for price, count := range seenClose {
		if count > 1 {
			sum.DuplicateCloses = append(sum.DuplicateCloses, price)
		}
	}

	return sum, nil
}
