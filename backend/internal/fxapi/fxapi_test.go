package fxapi

import (
	"errors"
	"testing"
)

func TestHandle(t *testing.T) {
	tests := []struct {
		name string
		op   string
		body string
		want string
	}{
		{
			// 123.45 USD × 150.255 = 18548.979... → 四捨五入で 18549
			name: "convert",
			op:   "convert",
			body: `{"currency":"USD","amount":"12345","rate":"150.255","rounding":"half_up"}`,
			want: `{"converted":"18549","currency":"JPY"}`,
		},
		{
			// 1.00 USD × 100.5 = 100.5 → 銀行丸めで 100
			name: "convert half_even",
			op:   "convert",
			body: `{"currency":"USD","amount":"100","rate":"100.5","rounding":"half_even"}`,
			want: `{"converted":"100","currency":"JPY"}`,
		},
		{
			// 100 USD の債権：取引時 150 円 → 決済時 155 円。円安で 500 円の差益
			name: "settle asset",
			op:   "settle",
			body: `{"currency":"USD","amount":"10000","bookRate":"150","settleRate":"155","side":"asset","rounding":"half_up"}`,
			want: `{"booked":"15000","settled":"15500","gainLoss":"500","currency":"JPY"}`,
		},
		{
			// 同じ動きでも債務なら 500 円の差損
			name: "settle liability",
			op:   "settle",
			body: `{"currency":"USD","amount":"10000","bookRate":"150","settleRate":"155","side":"liability","rounding":"half_up"}`,
			want: `{"booked":"15000","settled":"15500","gainLoss":"-500","currency":"JPY"}`,
		},
		{
			// 100 EUR の預金（帳簿 16000 円）を期末 158 円で評価し直す → 200 円の差損
			name: "revalue",
			op:   "revalue",
			body: `{"currency":"EUR","amount":"10000","bookedBase":"16000","closingRate":"158","side":"asset","rounding":"down"}`,
			want: `{"revalued":"15800","gainLoss":"-200","currency":"JPY"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Handle(tt.op, []byte(tt.body))
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestHandleBadRequest(t *testing.T) {
	tests := []struct {
		name string
		op   string
		body string
	}{
		{"unknown op", "book", `{}`},
		{"broken json", "convert", `{`},
		{"rounding is required", "convert", `{"currency":"USD","amount":"1","rate":"150"}`},
		{"amount must be a string", "convert", `{"currency":"USD","amount":1,"rate":"150","rounding":"down"}`},
		{"amount must be an integer", "convert", `{"currency":"USD","amount":"1.5","rate":"150","rounding":"down"}`},
		{"unknown currency", "convert", `{"currency":"GBP","amount":"1","rate":"150","rounding":"down"}`},
		{"rate must be positive", "convert", `{"currency":"USD","amount":"1","rate":"0","rounding":"down"}`},
		{"side is required", "settle", `{"currency":"USD","amount":"1","bookRate":"150","settleRate":"151","rounding":"down"}`},
		{"bookedBase must be an integer", "revalue", `{"currency":"USD","amount":"1","bookedBase":"x","closingRate":"150","side":"asset","rounding":"down"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Handle(tt.op, []byte(tt.body))
			if !errors.Is(err, ErrBadRequest) {
				t.Errorf("got %v, want ErrBadRequest", err)
			}
		})
	}
}
