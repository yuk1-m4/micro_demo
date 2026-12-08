//go:build js && wasm

// テストページ（GitHub Pages）から fx を呼ぶための WebAssembly の入口。
// 処理は fxapi に任せ、ここでは JS との受け渡しだけをする。
//
//	ビルド: GOOS=js GOARCH=wasm go build -o fx.wasm ./cmd/wasm
//	JS から: fxCall("convert", '{"currency":"USD",...}') → {ok: true, body: "..."} か {ok: false, error: "..."}
package main

import (
	"syscall/js"

	"github.com/yuk1-m4/micro_demo/backend/internal/fxapi"
)

func main() {
	js.Global().Set("fxCall", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 2 {
			return map[string]any{"ok": false, "error": "fxCall(op, json) takes 2 arguments"}
		}
		out, err := fxapi.Handle(args[0].String(), []byte(args[1].String()))
		if err != nil {
			return map[string]any{"ok": false, "error": err.Error()}
		}
		return map[string]any{"ok": true, "body": string(out)}
	}))
	select {} // JS から呼ばれ続けるよう、終わらせない
}
