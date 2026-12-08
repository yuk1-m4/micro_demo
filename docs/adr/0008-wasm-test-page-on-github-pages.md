# 0008. Lambda に置く前の動作確認は、fx を WebAssembly にして GitHub Pages で行う

- 日付: 2026-12-08
- 状態: 採用（暫定）
- 関連: Linear WORK-13、WORK-15

## 背景
為替の関数（fx）を画面から呼んで動作を確かめたいが、Lambda へのデプロイ（WORK-15）は SAM・IAM・認証の準備が要り、今すぐは時間が取れない。
GitHub Pages は静的なファイルしか配れないので、Go のサーバーは動かせない。

## 決定
fx を WebAssembly にビルドし、ブラウザの中で動かすテストページを GitHub Pages に置く。
ビルドと公開は GitHub Actions で行い、手元にビルドしたファイルは置かない。
JSON の入出力は `internal/fxapi` にまとめ、WebAssembly の入口（`cmd/wasm`）は受け渡しだけにする。

## 結果
- AWS を使わず、費用もかけずに、計算の動作を画面から確かめられる。
- HTTP・認証・Lambda での動作は確かめられない。それは WORK-15 で行う。
- `cmd/wasm` とテストページは Lambda に移ったら消す。`fxapi` は Lambda の入口からもそのまま使う。
- `fx.wasm` は約 4.8 MB あり、ページを開くたびに読み込む。テスト用なので許容する。
