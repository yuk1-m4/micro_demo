// fx.wasm を読み込み、各フォームの入力を fxCall(op, json) に渡して結果を表示する。
// 値はすべて文字列のまま渡す（数値にすると精度が落ちるため。Linear WORK-15）。

const roundings = [['half_up', '四捨五入'], ['half_even', '銀行丸め'], ['down', '切り捨て']];
const sides = [['asset', '資産（債権・預金）'], ['liability', '負債（債務）']];

function fillSelect(select, options) {
  for (const [value, label] of options) {
    select.append(new Option(label, value));
  }
}

for (const s of document.querySelectorAll('select[name=rounding]')) fillSelect(s, roundings);
for (const s of document.querySelectorAll('select[name=side]')) fillSelect(s, sides);

const status = document.getElementById('status');

async function start() {
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch('fx.wasm'), go.importObject);
  go.run(instance); // main は終わらないので await しない
  status.textContent = 'fx.wasm を読み込みました';
  status.className = 'ready';
  for (const b of document.querySelectorAll('button')) b.disabled = false;
}

for (const form of document.querySelectorAll('form[data-op]')) {
  form.addEventListener('submit', (e) => {
    e.preventDefault();
    const req = Object.fromEntries(new FormData(form)); // 値は文字列のまま
    const out = form.querySelector('pre');
    const res = fxCall(form.dataset.op, JSON.stringify(req));
    if (res.ok) {
      out.className = '';
      out.textContent = JSON.stringify(JSON.parse(res.body), null, 2);
    } else {
      out.className = 'error';
      out.textContent = res.error;
    }
  });
}

start().catch((err) => {
  status.textContent = `fx.wasm を読み込めませんでした：${err}`;
});
