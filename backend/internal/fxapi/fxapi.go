// Package fxapi は fx の関数を JSON で呼べるようにする層。
//
// 呼び出し元（WASM のテストページ、将来の Lambda やHTTPサーバー）に依存しない。
// 入出力の決まり（Linear WORK-15）：
//   - 金額とレートは文字列で受け取る。JSON の数値だと float64 や JS の 2^53 で精度が落ちるため
//   - 丸め方法は必須。既定値は持たない
//
// 基準通貨は JPY に固定する。
package fxapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/yuk1-m4/micro_demo/backend/internal/fx"
)

// Request は全操作で共通の入力。操作ごとに使う項目だけを埋める。
type Request struct {
	Currency    string `json:"currency"`    // 外貨（USD・EUR）
	Amount      string `json:"amount"`      // 外貨の金額（最小単位。USD ならセント）
	Rate        string `json:"rate"`        // convert：換算レート（1 外貨 = rate 円）
	BookRate    string `json:"bookRate"`    // settle：取引時レート
	SettleRate  string `json:"settleRate"`  // settle：決済時レート
	BookedBase  string `json:"bookedBase"`  // revalue：帳簿上の円換算額
	ClosingRate string `json:"closingRate"` // revalue：期末レート
	Side        string `json:"side"`        // settle・revalue：asset か liability
	Rounding    string `json:"rounding"`    // half_up・half_even・down
}

// Response は全操作で共通の出力。金額は文字列で返す。
type Response struct {
	Converted string `json:"converted,omitempty"` // convert
	Booked    string `json:"booked,omitempty"`    // settle
	Settled   string `json:"settled,omitempty"`   // settle
	Revalued  string `json:"revalued,omitempty"`  // revalue
	GainLoss  string `json:"gainLoss,omitempty"`  // settle・revalue：正が差益、負が差損
	Currency  string `json:"currency"`            // 結果の通貨（JPY）
}

var ErrBadRequest = errors.New("fxapi: bad request")

var currencies = map[string]fx.Currency{"USD": fx.USD, "EUR": fx.EUR}

var roundings = map[string]fx.RoundingMode{
	"half_up":   fx.RoundHalfUp,
	"half_even": fx.RoundHalfEven,
	"down":      fx.RoundDown,
}

var sides = map[string]fx.Side{"asset": fx.Asset, "liability": fx.Liability}

// Handle は操作名と JSON の入力を受け取り、JSON の出力を返す。
func Handle(op string, body []byte) ([]byte, error) {
	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadRequest, err)
	}
	var (
		res Response
		err error
	)
	switch op {
	case "convert":
		res, err = convert(req)
	case "settle":
		res, err = settle(req)
	case "revalue":
		res, err = revalue(req)
	default:
		return nil, fmt.Errorf("%w: unknown op %q", ErrBadRequest, op)
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(res)
}

func convert(req Request) (Response, error) {
	m, mode, err := common(req)
	if err != nil {
		return Response{}, err
	}
	r, err := rate(m.Currency, req.Rate)
	if err != nil {
		return Response{}, err
	}
	out, err := fx.Convert(m, r, mode)
	if err != nil {
		return Response{}, err
	}
	return Response{Converted: itoa(out.Amount), Currency: out.Currency.Code}, nil
}

func settle(req Request) (Response, error) {
	m, mode, err := common(req)
	if err != nil {
		return Response{}, err
	}
	side, err := lookup(sides, "side", req.Side)
	if err != nil {
		return Response{}, err
	}
	br, err := rate(m.Currency, req.BookRate)
	if err != nil {
		return Response{}, err
	}
	sr, err := rate(m.Currency, req.SettleRate)
	if err != nil {
		return Response{}, err
	}
	tx, err := fx.Book(m, br, mode)
	if err != nil {
		return Response{}, err
	}
	settled, gl, err := fx.Settle(tx, sr, side, mode)
	if err != nil {
		return Response{}, err
	}
	return Response{
		Booked:   itoa(tx.Booked.Amount),
		Settled:  itoa(settled.Amount),
		GainLoss: itoa(gl.Amount),
		Currency: fx.JPY.Code,
	}, nil
}

func revalue(req Request) (Response, error) {
	m, mode, err := common(req)
	if err != nil {
		return Response{}, err
	}
	side, err := lookup(sides, "side", req.Side)
	if err != nil {
		return Response{}, err
	}
	booked, err := parseInt("bookedBase", req.BookedBase)
	if err != nil {
		return Response{}, err
	}
	cr, err := rate(m.Currency, req.ClosingRate)
	if err != nil {
		return Response{}, err
	}
	revalued, gl, err := fx.Revalue(m, fx.Money{Amount: booked, Currency: fx.JPY}, cr, side, mode)
	if err != nil {
		return Response{}, err
	}
	return Response{Revalued: itoa(revalued.Amount), GainLoss: itoa(gl.Amount), Currency: fx.JPY.Code}, nil
}

// common は全操作に共通する外貨の金額と丸め方法を読む。
func common(req Request) (fx.Money, fx.RoundingMode, error) {
	cur, err := lookup(currencies, "currency", req.Currency)
	if err != nil {
		return fx.Money{}, 0, err
	}
	amount, err := parseInt("amount", req.Amount)
	if err != nil {
		return fx.Money{}, 0, err
	}
	mode, err := lookup(roundings, "rounding", req.Rounding)
	if err != nil {
		return fx.Money{}, 0, err
	}
	return fx.Money{Amount: amount, Currency: cur}, mode, nil
}

func rate(from fx.Currency, value string) (fx.Rate, error) {
	// テストページではレートの種類と基準日は使わないので、TTM・ゼロ値で固定する。
	r, err := fx.NewRate(from, fx.JPY, value, fx.TTM, time.Time{})
	if err != nil {
		return fx.Rate{}, fmt.Errorf("%w: %v", ErrBadRequest, err)
	}
	return r, nil
}

func lookup[T any](table map[string]T, name, key string) (T, error) {
	v, ok := table[key]
	if !ok {
		var zero T
		return zero, fmt.Errorf("%w: unknown %s %q", ErrBadRequest, name, key)
	}
	return v, nil
}

func parseInt(name, s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %s must be an integer string: %q", ErrBadRequest, name, s)
	}
	return n, nil
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
