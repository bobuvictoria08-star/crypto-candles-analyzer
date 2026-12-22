package analyzer

import (
	"fmt"
	"strings"
)

type TradingPair struct {
	Base  string
	Quote string
}

func (p TradingPair) String() string {
	return p.Base + "-" + p.Quote
}

func ParseTradingPair(value string) (TradingPair, error) {
	value = strings.TrimSpace(value)
	parts := strings.Split(value, "-")
	if len(parts) != 2 {
		return TradingPair{}, fmt.Errorf("trading pair must have format BASE-QUOTE")
	}

	base := parts[0]
	quote := parts[1]
	if err := validateSymbol(base); err != nil {
		return TradingPair{}, fmt.Errorf("invalid base symbol %q: %w", base, err)
	}
	if err := validateSymbol(quote); err != nil {
		return TradingPair{}, fmt.Errorf("invalid quote symbol %q: %w", quote, err)
	}
	if base == quote {
		return TradingPair{}, fmt.Errorf("base and quote symbols must differ")
	}

	return TradingPair{Base: base, Quote: quote}, nil
}

func validateSymbol(symbol string) error {
	length := len(symbol)
	if length < 2 || length > 10 {
		return fmt.Errorf("symbol length must be between 2 and 10")
	}
	if symbol[0] < 'A' || symbol[0] > 'Z' {
		return fmt.Errorf("symbol must start with a Latin letter")
	}
	for i := 0; i < length; i++ {
		ch := symbol[i]
		if (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			continue
		}
		return fmt.Errorf("symbols may contain only uppercase Latin letters and digits")
	}
	return nil
}
