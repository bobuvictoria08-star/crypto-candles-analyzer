package analyzer

import "testing"

func TestParseTradingPair(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    TradingPair
		wantErr bool
	}{
		{name: "valid", input: "BTC-USD", want: TradingPair{Base: "BTC", Quote: "USD"}},
		{name: "trimmed", input: "  BTC-USD  ", want: TradingPair{Base: "BTC", Quote: "USD"}},
		{name: "letters and digits", input: "A1-USD2", want: TradingPair{Base: "A1", Quote: "USD2"}},
		{name: "minimum lengths", input: "AB-CD", want: TradingPair{Base: "AB", Quote: "CD"}},
		{name: "maximum lengths", input: "ABCDEFGHIJ-ZYXWVUT987", want: TradingPair{Base: "ABCDEFGHIJ", Quote: "ZYXWVUT987"}},
		{name: "missing separator", input: "BTCUSD", wantErr: true},
		{name: "too many separators", input: "BTC-US-D", wantErr: true},
		{name: "short base", input: "B-USD", wantErr: true},
		{name: "short quote", input: "BTC-U", wantErr: true},
		{name: "long base", input: "ABCDEFGHIJK-USD", wantErr: true},
		{name: "long quote", input: "BTC-ABCDEFGHIJK", wantErr: true},
		{name: "lowercase base", input: "btc-USD", wantErr: true},
		{name: "lowercase quote", input: "BTC-usd", wantErr: true},
		{name: "base starts with digit", input: "1BTC-USD", wantErr: true},
		{name: "quote starts with digit", input: "BTC-1USD", wantErr: true},
		{name: "invalid character", input: "BTC_U-SD", wantErr: true},
		{name: "same symbols", input: "BTC-BTC", wantErr: true},
		{name: "spaces inside symbols", input: "BT C-USD", wantErr: true},
		{name: "spaces around separator", input: "BTC - USD", wantErr: true},
		{name: "non latin letters", input: "БТС-USD", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTradingPair(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseTradingPair(%q): expected error, got pair %v", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseTradingPair(%q): expected no error, got %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseTradingPair(%q): expected %+v, got %+v", tt.input, tt.want, got)
			}
			if got.String() != tt.want.String() {
				t.Errorf("TradingPair.String(): expected %q, got %q", tt.want.String(), got.String())
			}
		})
	}
}
