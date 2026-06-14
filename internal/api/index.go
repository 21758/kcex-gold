package api

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>PAXG 多交易所价格</title>
  <style>
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100vh;
      padding: 32px 16px;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      background: #0f172a;
      color: #e2e8f0;
    }
    h1 {
      text-align: center;
      font-size: 24px;
      font-weight: 600;
      margin: 0 0 8px;
    }
    .subtitle {
      text-align: center;
      color: #64748b;
      font-size: 14px;
      margin-bottom: 28px;
    }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
      gap: 20px;
      max-width: 1100px;
      margin: 0 auto 20px;
    }
    .card {
      padding: 28px 24px;
      border-radius: 16px;
      background: #1e293b;
      box-shadow: 0 20px 50px rgba(0,0,0,.35);
      text-align: center;
      border-top: 4px solid var(--accent);
    }
    .card.mexc { --accent: #38bdf8; }
    .card.binance { --accent: #f0b90b; }
    .card.gate { --accent: #17e6a0; }
    .card.okx { --accent: #ffffff; }
    .exchange { color: #94a3b8; font-size: 14px; margin-bottom: 6px; }
    .name { font-size: 22px; font-weight: 700; margin-bottom: 4px; }
    .symbol { font-size: 13px; color: #64748b; margin-bottom: 20px; word-break: break-all; }
    .price {
      font-size: 40px;
      font-weight: 700;
      color: var(--accent);
      line-height: 1.1;
      word-break: break-all;
    }
    .unit { font-size: 16px; color: #94a3b8; margin-top: 8px; }
    .meta {
      margin-top: 16px;
      font-size: 12px;
      color: #64748b;
      min-height: 18px;
    }
    .error { color: #f87171; font-size: 13px; }
    .ok { color: #4ade80; }
    .footer {
      text-align: center;
      color: #64748b;
      font-size: 13px;
      line-height: 1.6;
    }
  </style>
</head>
<body>
  <h1>PAXG 现货价格</h1>
  <div class="subtitle">MEXC · Binance · Gate.io · OKX · 后台极限刷新 · 页面每 1 秒更新</div>
  <div class="grid">
    <div class="card mexc">
      <div class="exchange">Exchange</div>
      <div class="name">MEXC</div>
      <div class="symbol" id="symbol-mexc">GOLD(PAXG)USDT</div>
      <div class="price" id="price-mexc">--</div>
      <div class="unit">USDT</div>
      <div class="meta" id="meta-mexc">加载中...</div>
    </div>
    <div class="card binance">
      <div class="exchange">Exchange</div>
      <div class="name">Binance</div>
      <div class="symbol" id="symbol-binance">PAXGUSDT</div>
      <div class="price" id="price-binance">--</div>
      <div class="unit">USDT</div>
      <div class="meta" id="meta-binance">加载中...</div>
    </div>
    <div class="card gate">
      <div class="exchange">Exchange</div>
      <div class="name">Gate.io</div>
      <div class="symbol" id="symbol-gate">PAXG_USDT</div>
      <div class="price" id="price-gate">--</div>
      <div class="unit">USDT</div>
      <div class="meta" id="meta-gate">加载中...</div>
    </div>
    <div class="card okx">
      <div class="exchange">Exchange</div>
      <div class="name">OKX</div>
      <div class="symbol" id="symbol-okx">PAXG-USDT</div>
      <div class="price" id="price-okx">--</div>
      <div class="unit">USDT</div>
      <div class="meta" id="meta-okx">加载中...</div>
    </div>
  </div>
  <div class="footer" id="footer">正在获取数据...</div>
  <script>
    function fmtTime(v) {
      if (!v) return '--';
      const d = new Date(v);
      return isNaN(d.getTime()) ? '--' : d.toLocaleTimeString();
    }

    function renderQuote(q) {
      const ex = q.exchange;
      const priceEl = document.getElementById('price-' + ex);
      const metaEl = document.getElementById('meta-' + ex);
      const symbolEl = document.getElementById('symbol-' + ex);
      symbolEl.textContent = q.symbol || '--';
      if (q.error) {
        priceEl.textContent = '--';
        metaEl.innerHTML = '<span class="error">' + q.error + '</span>';
        return;
      }
      priceEl.textContent = q.price || '--';
      const latency = (q.latencyMs != null && q.latencyMs >= 0) ? (q.latencyMs + 'ms') : '--';
      metaEl.innerHTML = '<span class="ok">正常</span> · ' + latency + ' · ' + fmtTime(q.updatedAt);
    }

    async function loadPrices() {
      const footer = document.getElementById('footer');
      const t0 = performance.now();
      try {
        const res = await fetch('/api/v1/prices', { cache: 'no-store' });
        const data = await res.json();
        if (!res.ok || data.error) {
          throw new Error(data.error || ('HTTP ' + res.status));
        }
        (data.quotes || []).forEach(renderQuote);
        const uiMs = Math.round(performance.now() - t0);
        footer.innerHTML = '页面刷新: 每 1 秒 · 后台: ' + (data.pollMode || 'continuous') +
          ' · 快照 ' + fmtTime(data.updatedAt) + ' · 接口响应 ' + uiMs + 'ms';
      } catch (err) {
        footer.innerHTML = '<span class="error">获取失败: ' + err.message + '</span>';
      }
    }

    loadPrices();
    setInterval(loadPrices, 1000);
  </script>
</body>
</html>`
