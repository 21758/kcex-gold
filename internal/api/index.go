package api

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>KCEX · MT5 黄金价格</title>
  <script src="https://cdn.jsdelivr.net/npm/lightweight-charts@4.2.2/dist/lightweight-charts.standalone.production.js"></script>
  <style>
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100vh;
      padding: 32px 16px 48px;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      background: #0f172a;
      color: #e2e8f0;
    }
    h1 { text-align: center; font-size: 24px; font-weight: 600; margin: 0 0 8px; }
    h2 { text-align: center; font-size: 18px; font-weight: 600; margin: 36px 0 16px; color: #cbd5e1; }
    .subtitle { text-align: center; color: #64748b; font-size: 14px; margin-bottom: 28px; }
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
    .card.kcex { --accent: #c084fc; }
    .card.mt5 { --accent: #f97316; }
    .exchange { color: #94a3b8; font-size: 14px; margin-bottom: 6px; }
    .name { font-size: 22px; font-weight: 700; margin-bottom: 4px; }
    .symbol { font-size: 13px; color: #64748b; margin-bottom: 20px; word-break: break-all; }
    .price { font-size: 40px; font-weight: 700; color: var(--accent); line-height: 1.1; word-break: break-all; }
    .unit { font-size: 16px; color: #94a3b8; margin-top: 8px; }
    .meta { margin-top: 16px; font-size: 12px; color: #64748b; min-height: 18px; }
    .error { color: #f87171; font-size: 13px; }
    .ok { color: #4ade80; }
    .footer { text-align: center; color: #64748b; font-size: 13px; line-height: 1.6; }
    .chart-panel {
      max-width: 1100px;
      margin: 0 auto;
      padding: 20px;
      border-radius: 16px;
      background: #1e293b;
      box-shadow: 0 20px 50px rgba(0,0,0,.35);
    }
    .controls {
      display: flex;
      flex-wrap: wrap;
      gap: 16px;
      align-items: center;
      justify-content: center;
      margin-bottom: 16px;
    }
    .controls label { font-size: 13px; color: #94a3b8; display: flex; align-items: center; gap: 6px; cursor: pointer; }
    .controls select {
      background: #0f172a;
      color: #e2e8f0;
      border: 1px solid #334155;
      border-radius: 8px;
      padding: 6px 10px;
      font-size: 13px;
      cursor: pointer;
    }
    .ex-checks { display: flex; flex-wrap: wrap; gap: 8px; justify-content: center; }
    .ex-checks label {
      padding: 6px 12px;
      border-radius: 999px;
      border: 1px solid #334155;
      background: #0f172a;
      transition: border-color .15s, background .15s;
      user-select: none;
    }
    .ex-checks label:has(input:checked) {
      border-color: var(--accent, #38bdf8);
      background: rgba(56, 189, 248, 0.08);
    }
    .ex-checks label.ex-kcex { --accent: #c084fc; }
    .ex-checks label.ex-mt5 { --accent: #f97316; }
    .ex-checks input { accent-color: var(--accent, #38bdf8); cursor: pointer; }
    .chart-wrap { position: relative; height: 440px; width: 100%; }
    .chart-toolbar {
      display: flex;
      flex-wrap: wrap;
      gap: 10px;
      align-items: center;
      justify-content: center;
      margin-top: 12px;
    }
    .chart-reset {
      background: #0f172a;
      color: #94a3b8;
      border: 1px solid #334155;
      border-radius: 8px;
      padding: 6px 14px;
      font-size: 13px;
      cursor: pointer;
      transition: color .15s, border-color .15s;
    }
    .chart-reset:hover {
      color: #e2e8f0;
      border-color: #475569;
    }
    .chart-hint {
      font-size: 12px;
      color: #64748b;
      text-align: center;
    }
    .chart-hint .mode-live { color: #4ade80; }
    .chart-hint .mode-inspect { color: #38bdf8; }
    .chart-meta {
      display: flex;
      flex-wrap: wrap;
      gap: 8px 16px;
      justify-content: center;
      font-size: 12px;
      color: #64748b;
      margin-top: 12px;
      min-height: 18px;
    }
    .chart-meta .tag {
      padding: 2px 8px;
      border-radius: 6px;
      background: #0f172a;
      border: 1px solid #334155;
    }
    .spread-panel { border-top: 3px solid #38bdf8; }
    .spread-label { font-size: 13px; color: #cbd5e1; font-weight: 600; }
    .spread-live-val {
      font-size: 20px;
      font-weight: 700;
      color: #38bdf8;
      font-variant-numeric: tabular-nums;
    }
    .spread-live-val.positive { color: #4ade80; }
    .spread-live-val.negative { color: #f87171; }
    .chart-type-switch {
      display: inline-flex;
      border: 1px solid #334155;
      border-radius: 6px;
      overflow: hidden;
      background: #0f172a;
    }
    .chart-type-btn {
      padding: 6px 16px;
      border: none;
      background: transparent;
      color: #64748b;
      font-size: 13px;
      cursor: pointer;
      transition: background .15s, color .15s;
    }
    .chart-type-btn:hover { color: #94a3b8; }
    .chart-type-btn.active {
      background: #334155;
      color: #e2e8f0;
    }
    .spread-chart-wrap { height: 360px; }
    .bb-toggle {
      padding: 6px 12px;
      border-radius: 999px;
      border: 1px solid #334155;
      background: #0f172a;
      font-size: 13px;
      color: #94a3b8;
      cursor: pointer;
      user-select: none;
      display: flex;
      align-items: center;
      gap: 6px;
      transition: border-color .15s, background .15s;
    }
    .bb-toggle:has(input:checked) {
      border-color: #94a3b8;
      background: rgba(148, 163, 184, 0.1);
      color: #e2e8f0;
    }
    .bb-toggle input { accent-color: #94a3b8; cursor: pointer; }
    .backtest-panel { border-top: 3px solid #a78bfa; }
    .bt-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
      gap: 10px 14px;
      margin-bottom: 14px;
    }
    .bt-grid label {
      font-size: 12px;
      color: #94a3b8;
      display: flex;
      flex-direction: column;
      gap: 4px;
    }
    .bt-grid input, .bt-grid select {
      background: #0f172a;
      color: #e2e8f0;
      border: 1px solid #334155;
      border-radius: 6px;
      padding: 5px 8px;
      font-size: 13px;
    }
    .bt-run {
      background: #4c1d95;
      color: #f3e8ff;
      border: 1px solid #7c3aed;
      border-radius: 8px;
      padding: 8px 20px;
      font-size: 14px;
      cursor: pointer;
      margin: 8px auto;
      display: block;
    }
    .bt-run:hover { background: #5b21b6; }
    .bt-run:disabled { opacity: 0.5; cursor: not-allowed; }
    .bt-summary {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      justify-content: center;
      margin: 12px 0;
    }
    .bt-summary .tag.positive { color: #4ade80; border-color: #166534; }
    .bt-summary .tag.negative { color: #f87171; border-color: #991b1b; }
    .bt-table-wrap { overflow-x: auto; max-height: 280px; overflow-y: auto; }
    .bt-table {
      width: 100%;
      border-collapse: collapse;
      font-size: 12px;
    }
    .bt-table th, .bt-table td {
      padding: 6px 8px;
      border-bottom: 1px solid #334155;
      text-align: right;
      white-space: nowrap;
    }
    .bt-table th { color: #94a3b8; font-weight: 600; position: sticky; top: 0; background: #1e293b; }
    .bt-table td:first-child, .bt-table th:first-child { text-align: left; }
    .bt-section-title { font-size: 13px; color: #cbd5e1; margin: 12px 0 8px; font-weight: 600; }
  </style>
</head>
<body>
  <h1>KCEX 现货 · MT5 现货黄金</h1>
  <div class="subtitle">KCEX PAXG · MT5 XAU/USD · 页面每 1 秒更新</div>
  <div class="grid">
    <div class="card kcex">
      <div class="exchange">Exchange</div>
      <div class="name">KCEX</div>
      <div class="symbol" id="symbol-kcex">PAXG_USDT</div>
      <div class="price" id="price-kcex">--</div>
      <div class="unit">USDT</div>
      <div class="meta" id="meta-kcex">加载中...</div>
    </div>
    <div class="card mt5">
      <div class="exchange">Broker</div>
      <div class="name">MT5</div>
      <div class="symbol" id="symbol-mt5">XAUUSDm</div>
      <div class="price" id="price-mt5">--</div>
      <div class="unit">USD / oz</div>
      <div class="meta" id="meta-mt5">加载中...</div>
    </div>
  </div>
  <div class="footer" id="footer">正在获取数据...</div>

  <h2>价格走势</h2>
  <div class="chart-panel">
    <div class="controls">
      <label>间隔
        <select id="interval">
          <option value="1s">1 秒</option>
          <option value="5s">5 秒</option>
          <option value="10s">10 秒</option>
          <option value="20s">20 秒</option>
          <option value="30s">30 秒</option>
          <option value="1m" selected>1 分钟</option>
          <option value="3m">3 分钟</option>
          <option value="5m">5 分钟</option>
          <option value="10m">10 分钟</option>
          <option value="15m">15 分钟</option>
          <option value="30m">30 分钟</option>
          <option value="1h">1 小时</option>
          <option value="3h">3 小时</option>
          <option value="24h">24 小时</option>
          <option value="all">开始到现在</option>
        </select>
      </label>
      <div class="ex-checks">
        <label class="ex-kcex"><input type="checkbox" class="ex-toggle" value="kcex" checked> KCEX</label>
        <label class="ex-mt5"><input type="checkbox" class="ex-toggle" value="mt5" checked> MT5</label>
      </div>
    </div>
    <div class="chart-wrap" id="chart-container"></div>
    <div class="chart-toolbar">
      <button type="button" class="chart-reset" id="chart-reset">重置视图</button>
      <button type="button" class="chart-reset" id="chart-live">回到最新</button>
      <div class="chart-hint" id="chart-hint">
        <span class="mode-live">● 跟随最新</span> · 滚轮缩放 · 拖拽平移 · 十字线查看价格
      </div>
    </div>
    <div class="chart-meta" id="chart-meta">加载历史数据...</div>
  </div>

  <h2>价差走势</h2>
  <div class="chart-panel spread-panel">
    <div class="controls">
      <label>间隔
        <select id="spread-interval">
          <option value="1s">1 秒</option>
          <option value="5s">5 秒</option>
          <option value="10s">10 秒</option>
          <option value="20s">20 秒</option>
          <option value="30s">30 秒</option>
          <option value="1m" selected>1 分钟</option>
          <option value="3m">3 分钟</option>
          <option value="5m">5 分钟</option>
          <option value="10m">10 分钟</option>
          <option value="15m">15 分钟</option>
          <option value="30m">30 分钟</option>
          <option value="1h">1 小时</option>
          <option value="3h">3 小时</option>
          <option value="24h">24 小时</option>
          <option value="all">开始到现在</option>
        </select>
      </label>
      <span class="spread-label">KCEX − MT5</span>
      <div class="chart-type-switch" id="spread-type-switch">
        <button type="button" class="chart-type-btn active" data-spread-type="line">折线</button>
        <button type="button" class="chart-type-btn" data-spread-type="candle">K线</button>
      </div>
      <label class="bb-toggle">
        <input type="checkbox" id="spread-bb-toggle" checked> 布林带
      </label>
      <span class="spread-live-val" id="spread-live">--</span>
    </div>
    <div class="chart-wrap spread-chart-wrap" id="spread-chart-container"></div>
    <div class="chart-toolbar">
      <button type="button" class="chart-reset" id="spread-reset">重置视图</button>
      <button type="button" class="chart-reset" id="spread-live-btn">回到最新</button>
      <div class="chart-hint" id="spread-hint">
        <span class="mode-live">● 跟随最新</span> · 滚轮缩放 · 拖拽平移 · 十字线查看价差
      </div>
    </div>
    <div class="chart-meta" id="spread-meta">加载价差数据...</div>
  </div>

  <h2>价差策略回测</h2>
  <div class="chart-panel backtest-panel">
    <div class="bt-section-title">数据与布林带</div>
    <div class="bt-grid">
      <label>回看窗口<select id="bt-lookback"><option value="1h">1 小时</option><option value="6h">6 小时</option><option value="24h" selected>24 小时</option><option value="7d">7 天</option><option value="all">全部</option></select></label>
      <label>桶间隔<select id="bt-interval"><option value="1s" selected>1 秒</option><option value="5s">5 秒</option><option value="10s">10 秒</option><option value="1m">1 分钟</option><option value="5m">5 分钟</option></select></label>
      <label>BB 周期<input type="number" id="bt-bbPeriod" value="20" min="5" max="200"></label>
      <label>BB 倍数<input type="number" id="bt-bbMult" value="2" min="0.5" max="5" step="0.1"></label>
    </div>
    <div class="bt-section-title">信号阈值</div>
    <div class="bt-grid">
      <label>做多入场 z≤<input type="number" id="bt-entryZLong" value="3.5" min="0.5" max="10" step="0.1"></label>
      <label>做空入场 z≥<input type="number" id="bt-entryZShort" value="6" min="0" max="15" step="0.1"></label>
      <label>出场 |z|<input type="number" id="bt-exitZ" value="0.3" min="0" max="3" step="0.1"></label>
      <label>止损 z<input type="number" id="bt-stopZ" value="5" min="1" max="15" step="0.1"></label>
      <label>方向<select id="bt-direction"><option value="long" selected>仅做多价差</option><option value="short">仅做空价差</option><option value="both">双向</option></select></label>
      <label>仓位(盎司)<input type="number" id="bt-positionOz" value="1" min="0.01" max="1000" step="0.01"></label>
      <label>冷却(分钟)<input type="number" id="bt-cooldownMin" value="10" min="0" max="1440"></label>
      <label>最小净利($)<input type="number" id="bt-minNetProfit" value="0" min="0" max="100" step="0.01"></label>
    </div>
    <div class="bt-section-title">成本 (USD / 盎司)</div>
    <div class="bt-grid">
      <label>KCEX 点差往返<input type="number" id="bt-kcexSpreadRt" value="0.01" min="0" max="10" step="0.01"></label>
      <label>MT5 点差往返<input type="number" id="bt-mt5SpreadRt" value="0.26" min="0" max="50" step="0.01"></label>
      <label>滑点缓冲<input type="number" id="bt-slippage" value="0.05" min="0" max="10" step="0.01"></label>
      <label>合约 Taker %<input type="number" id="bt-kcexFuturesTakerPct" value="0.01" min="0" max="1" step="0.001"></label>
      <label>MT5 佣金/手/边<input type="number" id="bt-mt5Commission" value="0" min="0" max="20" step="0.1"></label>
      <label>Swap 多/夜<input type="number" id="bt-swapLong" value="0.005" min="0" max="10" step="0.001"></label>
      <label>Swap 空/夜<input type="number" id="bt-swapShort" value="0" min="0" max="10" step="0.001"></label>
    </div>
    <button type="button" class="bt-run" id="bt-run">运行回测</button>
    <div class="bt-summary" id="bt-summary">点击「运行回测」使用历史价差数据模拟交易</div>
    <div class="bt-table-wrap" id="bt-table-wrap" style="display:none">
      <table class="bt-table">
        <thead><tr>
          <th>方向</th><th>入场</th><th>出场</th><th>入场z</th><th>毛利</th><th>成本</th><th>净利</th><th>原因</th>
        </tr></thead>
        <tbody id="bt-trades"></tbody>
      </table>
    </div>
  </div>

  <script>
    const COLORS = { kcex: '#c084fc', mt5: '#f97316' };

    const BUCKET_SEC = {
      '1s': 1, '5s': 5, '10s': 10, '20s': 20, '30s': 30,
      '1m': 60, '3m': 180, '5m': 300, '10m': 600, '15m': 900,
      '30m': 1800, '1h': 3600, '3h': 10800, '24h': 86400, 'all': 60
    };

    function bucketSecFor(selectId) {
      const interval = document.getElementById(selectId).value;
      return BUCKET_SEC[interval] || 60;
    }

    function bucketTimeFor(selectId) {
      const bucketSec = bucketSecFor(selectId);
      const nowSec = Math.floor(Date.now() / 1000);
      return Math.floor(nowSec / bucketSec) * bucketSec;
    }

    function currentBucketTime() {
      return bucketTimeFor('interval');
    }

    function spreadBucketTime() {
      return bucketTimeFor('spread-interval');
    }

    function fmtTime(v) {
      if (!v) return '--';
      const d = new Date(v);
      return isNaN(d.getTime()) ? '--' : d.toLocaleTimeString();
    }

    function fmtPrice(v, decimals) {
      if (v == null || isNaN(v)) return '--';
      return Number(v).toFixed(decimals);
    }

    function priceSpan(series) {
      const ys = [];
      (series || []).forEach(s => {
        (s.points || []).forEach(p => {
          if (p.price != null && !isNaN(p.price)) ys.push(Number(p.price));
        });
      });
      if (ys.length === 0) return null;
      const min = Math.min(...ys);
      const max = Math.max(...ys);
      return { min, max, span: max - min };
    }

    function pointsToSeriesData(points) {
      const out = [];
      for (const p of points || []) {
        if (p.price == null || isNaN(p.price)) continue;
        const t = Math.floor(new Date(p.t).getTime() / 1000);
        if (!t) continue;
        const value = Number(p.price);
        if (out.length > 0 && out[out.length - 1].time === t) {
          out[out.length - 1].value = value;
        } else if (out.length === 0 || t > out[out.length - 1].time) {
          out.push({ time: t, value: value });
        }
      }
      return out;
    }

    function candlesToSpreadData(candles) {
      const out = [];
      for (const c of candles || []) {
        const t = Math.floor(new Date(c.t).getTime() / 1000);
        if (!t) continue;
        out.push({
          time: t,
          open: Number(c.open),
          high: Number(c.high),
          low: Number(c.low),
          close: Number(c.close)
        });
      }
      return out;
    }

    function fmtSpread(v) {
      if (v == null || isNaN(v)) return '--';
      const n = Number(v);
      const s = (n >= 0 ? '+' : '') + n.toFixed(2);
      return s;
    }

    function setSpreadLiveDisplay(spread) {
      const el = document.getElementById('spread-live');
      if (!el) return;
      if (spread == null || isNaN(spread)) {
        el.textContent = '--';
        el.className = 'spread-live-val';
        return;
      }
      el.textContent = fmtSpread(spread);
      el.className = 'spread-live-val' + (spread > 0 ? ' positive' : spread < 0 ? ' negative' : '');
    }

    function renderQuote(q) {
      const ex = q.exchange;
      const priceEl = document.getElementById('price-' + ex);
      const metaEl = document.getElementById('meta-' + ex);
      const symbolEl = document.getElementById('symbol-' + ex);
      if (!priceEl || !metaEl || !symbolEl) return;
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
        if (!res.ok || data.error) throw new Error(data.error || ('HTTP ' + res.status));
        (data.quotes || []).forEach(renderQuote);
        updateChartFromQuotes(data.quotes || []);
        updateSpreadFromQuotes(data.quotes || []);
        const uiMs = Math.round(performance.now() - t0);
        footer.innerHTML = '页面刷新: 每 1 秒 · 后台: ' + (data.pollMode || 'continuous') +
          ' · 快照 ' + fmtTime(data.updatedAt) + ' · 接口响应 ' + uiMs + 'ms';
      } catch (err) {
        footer.innerHTML = '<span class="error">获取失败: ' + err.message + '</span>';
      }
    }

    function updateChartFromQuotes(quotes) {
      if (!lwChart) return;
      const bucketTime = currentBucketTime();
      let touched = false;
      (quotes || []).forEach(q => {
        if (!q.exchange || q.error || !q.price) return;
        const line = seriesMap[q.exchange];
        if (!line) return;
        const value = Number(q.price);
        if (isNaN(value)) return;
        line.update({ time: bucketTime, value: value });
        touched = true;
      });
      if (touched && followLive) {
        rangeSyncing = true;
        lwChart.timeScale().scrollToRealTime();
        rangeSyncing = false;
      }
    }

    function selectedExchanges() {
      return Array.from(document.querySelectorAll('.ex-toggle:checked')).map(el => el.value);
    }

    let lwChart = null;
    let seriesMap = {};
    let followLive = true;
    let lastFetchKey = '';
    let maxBarCount = 0;
    let rangeSyncing = false;
    let historyInFlight = false;

    function updateViewHint() {
      const hint = document.getElementById('chart-hint');
      if (followLive) {
        hint.innerHTML =
          '<span class="mode-live">● 跟随最新</span> · 滚轮缩放 · 拖拽平移 · 十字线查看价格';
      } else {
        hint.innerHTML =
          '<span class="mode-inspect">● 查看历史</span> · 滚轮缩放 · 拖拽平移 · 点「回到最新」恢复跟随';
      }
    }

    function checkFollowLive() {
      if (!lwChart || rangeSyncing) return;
      const range = lwChart.timeScale().getVisibleLogicalRange();
      if (!range || maxBarCount <= 0) return;
      followLive = range.to >= maxBarCount - 3;
      updateViewHint();
    }

    function buildChart() {
      const container = document.getElementById('chart-container');
      lwChart = LightweightCharts.createChart(container, {
        width: container.clientWidth,
        height: container.clientHeight,
        layout: {
          background: { type: 'solid', color: '#0f172a' },
          textColor: '#94a3b8',
          fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
          attributionLogo: false
        },
        grid: {
          vertLines: { color: 'rgba(51,65,85,0.6)' },
          horzLines: { color: 'rgba(51,65,85,0.6)' }
        },
        crosshair: {
          mode: LightweightCharts.CrosshairMode.Normal,
          vertLine: { color: '#64748b', labelBackgroundColor: '#334155' },
          horzLine: { color: '#64748b', labelBackgroundColor: '#334155' }
        },
        rightPriceScale: {
          borderColor: '#334155',
          scaleMargins: { top: 0.12, bottom: 0.08 },
          autoScale: true
        },
        timeScale: {
          borderColor: '#334155',
          timeVisible: true,
          secondsVisible: true,
          rightOffset: 4,
          fixLeftEdge: false,
          fixRightEdge: false
        },
        localization: {
          locale: 'zh-CN',
          priceFormatter: (p) => Number(p).toFixed(2)
        },
        handleScroll: {
          mouseWheel: true,
          pressedMouseMove: true,
          horzTouchDrag: true,
          vertTouchDrag: false
        },
        handleScale: {
          mouseWheel: true,
          pinch: true,
          axisPressedMouseMove: { time: true, price: true }
        }
      });

      lwChart.timeScale().subscribeVisibleLogicalRangeChange(() => {
        checkFollowLive();
      });

      const ro = new ResizeObserver(() => {
        if (!lwChart) return;
        lwChart.applyOptions({
          width: container.clientWidth,
          height: container.clientHeight
        });
      });
      ro.observe(container);
    }

    function removeAllSeries() {
      Object.keys(seriesMap).forEach(ex => {
        lwChart.removeSeries(seriesMap[ex]);
      });
      seriesMap = {};
    }

    function syncSeries(apiSeries) {
      const wanted = new Set((apiSeries || []).map(s => s.exchange));
      Object.keys(seriesMap).forEach(ex => {
        if (!wanted.has(ex)) {
          lwChart.removeSeries(seriesMap[ex]);
          delete seriesMap[ex];
        }
      });

      maxBarCount = 0;
      (apiSeries || []).forEach(s => {
        const data = pointsToSeriesData(s.points);
        maxBarCount = Math.max(maxBarCount, data.length);
        let line = seriesMap[s.exchange];
        if (!line) {
          line = lwChart.addLineSeries({
            color: COLORS[s.exchange] || '#94a3b8',
            lineWidth: 1,
            priceLineVisible: false,
            lastValueVisible: false,
            crosshairMarkerVisible: true,
            crosshairMarkerRadius: 4
          });
          seriesMap[s.exchange] = line;
        }
        line.setData(data);
      });
    }

    function fitChartView() {
      if (!lwChart) return;
      followLive = true;
      rangeSyncing = true;
      lwChart.timeScale().fitContent();
      lwChart.timeScale().scrollToRealTime();
      rangeSyncing = false;
      updateViewHint();
    }

    function scrollToLive() {
      if (!lwChart) return;
      followLive = true;
      rangeSyncing = true;
      lwChart.timeScale().scrollToRealTime();
      rangeSyncing = false;
      updateViewHint();
    }

    function onRangeSettingChange() {
      followLive = true;
      lastFetchKey = '';
      loadHistory();
    }

    function onSpreadRangeSettingChange() {
      spreadFollowLive = true;
      spreadLastFetchKey = '';
      loadSpreadHistory();
    }

    async function loadHistory() {
      if (historyInFlight) return;
      const meta = document.getElementById('chart-meta');
      const interval = document.getElementById('interval').value;
      const exchanges = selectedExchanges();
      if (exchanges.length === 0) {
        meta.innerHTML = '<span class="error">请至少选择一个交易所</span>';
        removeAllSeries();
        return;
      }
      historyInFlight = true;
      const t0 = performance.now();
      try {
        const url = '/api/v1/history?interval=' + encodeURIComponent(interval) +
          '&exchanges=' + encodeURIComponent(exchanges.join(','));
        const res = await fetch(url, { cache: 'no-store' });
        const data = await res.json();
        if (!res.ok || data.error) throw new Error(data.error || ('HTTP ' + res.status));

        const fetchKey = interval + '|' + exchanges.join(',');
        const rangeSettingsChanged = fetchKey !== lastFetchKey;
        lastFetchKey = fetchKey;

        const logicalBefore = (!followLive && !rangeSettingsChanged)
          ? lwChart.timeScale().getVisibleLogicalRange()
          : null;

        syncSeries(data.series || []);

        rangeSyncing = true;
        if (rangeSettingsChanged) {
          followLive = true;
          lwChart.timeScale().fitContent();
          lwChart.timeScale().scrollToRealTime();
        } else if (followLive) {
          lwChart.timeScale().scrollToRealTime();
        } else if (logicalBefore) {
          lwChart.timeScale().setVisibleLogicalRange(logicalBefore);
        }
        rangeSyncing = false;
        checkFollowLive();

        const uiMs = Math.round(performance.now() - t0);
        const pts = (data.series || []).reduce((n, s) => n + (s.points || []).length, 0);
        const span = priceSpan(data.series);
        const rangeTag = span
          ? '<span class="tag">价格 ' + fmtPrice(span.min, 2) + ' ~ ' +
            fmtPrice(span.max, 2) + ' (波动 ' + fmtPrice(span.span, 2) + ')</span>'
          : '';
        meta.innerHTML =
          '<span class="tag">间隔 ' + data.interval + '</span>' +
          '<span class="tag">' + fmtTime(data.from) + ' ~ ' + fmtTime(data.to) + '</span>' +
          '<span class="tag">' + pts + ' 点</span>' +
          rangeTag +
          '<span class="tag">响应 ' + uiMs + 'ms</span>';
      } catch (err) {
        meta.innerHTML = '<span class="error">历史数据失败: ' + err.message + '</span>';
      } finally {
        historyInFlight = false;
      }
    }

    let lwSpreadChart = null;
    let spreadLineSeries = null;
    let spreadCandleSeries = null;
    let spreadChartType = 'line';
    let spreadCache = { points: [], candles: [] };
    let spreadFollowLive = true;
    let spreadLastFetchKey = '';
    let spreadHistoryInFlight = false;
    const BB_PERIOD = 20;
    const BB_MULT = 2;
    let spreadBbEnabled = true;
    let spreadBbUpper = null;
    let spreadBbMiddle = null;
    let spreadBbLower = null;

    function computeBollinger(data, period, mult) {
      const upper = [];
      const middle = [];
      const lower = [];
      if (!data || data.length < period) {
        return { upper, middle, lower };
      }
      for (let i = period - 1; i < data.length; i++) {
        const window = data.slice(i - period + 1, i + 1);
        const sma = window.reduce((sum, p) => sum + p.value, 0) / period;
        let sumSq = 0;
        for (const p of window) sumSq += (p.value - sma) ** 2;
        const std = Math.sqrt(sumSq / period);
        const t = data[i].time;
        middle.push({ time: t, value: sma });
        upper.push({ time: t, value: sma + mult * std });
        lower.push({ time: t, value: sma - mult * std });
      }
      return { upper, middle, lower };
    }

    function spreadValuesForBB(liveSpread, liveTime) {
      let data;
      if (spreadChartType === 'candle' && spreadCache.candles && spreadCache.candles.length) {
        data = candlesToSpreadData(spreadCache.candles).map(c => ({ time: c.time, value: c.close }));
      } else {
        data = pointsToSeriesData(spreadCache.points || []);
      }
      if (liveSpread != null && !isNaN(liveSpread) && liveTime != null) {
        const last = data.length > 0 ? data[data.length - 1] : null;
        if (last && last.time === liveTime) {
          data = data.slice();
          data[data.length - 1] = { time: liveTime, value: liveSpread };
        } else if (!last || liveTime > last.time) {
          data = data.concat([{ time: liveTime, value: liveSpread }]);
        }
      }
      return data;
    }

    function removeSpreadBollinger() {
      if (spreadBbUpper && lwSpreadChart) {
        lwSpreadChart.removeSeries(spreadBbUpper);
        spreadBbUpper = null;
      }
      if (spreadBbMiddle && lwSpreadChart) {
        lwSpreadChart.removeSeries(spreadBbMiddle);
        spreadBbMiddle = null;
      }
      if (spreadBbLower && lwSpreadChart) {
        lwSpreadChart.removeSeries(spreadBbLower);
        spreadBbLower = null;
      }
    }

    function ensureSpreadBollingerSeries() {
      if (!lwSpreadChart) return;
      if (!spreadBbUpper) {
        spreadBbUpper = lwSpreadChart.addLineSeries({
          color: 'rgba(148,163,184,0.55)',
          lineWidth: 1,
          lineStyle: LightweightCharts.LineStyle.Dashed,
          priceLineVisible: false,
          lastValueVisible: false,
          crosshairMarkerVisible: false
        });
        spreadBbMiddle = lwSpreadChart.addLineSeries({
          color: 'rgba(148,163,184,0.85)',
          lineWidth: 1,
          priceLineVisible: false,
          lastValueVisible: false,
          crosshairMarkerVisible: false
        });
        spreadBbLower = lwSpreadChart.addLineSeries({
          color: 'rgba(148,163,184,0.55)',
          lineWidth: 1,
          lineStyle: LightweightCharts.LineStyle.Dashed,
          priceLineVisible: false,
          lastValueVisible: false,
          crosshairMarkerVisible: false
        });
      }
    }

    function syncSpreadBollinger(liveSpread, liveTime) {
      if (!spreadBbEnabled) {
        removeSpreadBollinger();
        return;
      }
      if (!lwSpreadChart) return;
      ensureSpreadBollingerSeries();
      const data = spreadValuesForBB(liveSpread, liveTime);
      const bands = computeBollinger(data, BB_PERIOD, BB_MULT);
      spreadBbUpper.setData(bands.upper);
      spreadBbMiddle.setData(bands.middle);
      spreadBbLower.setData(bands.lower);
    }

    function chartBaseOptions(container, height) {
      return {
        width: container.clientWidth,
        height: height || container.clientHeight,
        layout: {
          background: { type: 'solid', color: '#0f172a' },
          textColor: '#94a3b8',
          fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
          attributionLogo: false
        },
        grid: {
          vertLines: { color: 'rgba(51,65,85,0.6)' },
          horzLines: { color: 'rgba(51,65,85,0.6)' }
        },
        crosshair: {
          mode: LightweightCharts.CrosshairMode.Normal,
          vertLine: { color: '#64748b', labelBackgroundColor: '#334155' },
          horzLine: { color: '#64748b', labelBackgroundColor: '#334155' }
        },
        rightPriceScale: {
          borderColor: '#334155',
          scaleMargins: { top: 0.12, bottom: 0.08 },
          autoScale: true
        },
        timeScale: {
          borderColor: '#334155',
          timeVisible: true,
          secondsVisible: true,
          rightOffset: 4,
          fixLeftEdge: false,
          fixRightEdge: false
        },
        localization: {
          locale: 'zh-CN',
          priceFormatter: (p) => Number(p).toFixed(2)
        },
        handleScroll: {
          mouseWheel: true,
          pressedMouseMove: true,
          horzTouchDrag: true,
          vertTouchDrag: false
        },
        handleScale: {
          mouseWheel: true,
          pinch: true,
          axisPressedMouseMove: { time: true, price: true }
        }
      };
    }

    function removeSpreadSeries() {
      if (spreadLineSeries && lwSpreadChart) {
        lwSpreadChart.removeSeries(spreadLineSeries);
        spreadLineSeries = null;
      }
      if (spreadCandleSeries && lwSpreadChart) {
        lwSpreadChart.removeSeries(spreadCandleSeries);
        spreadCandleSeries = null;
      }
    }

    function ensureSpreadSeries() {
      if (!lwSpreadChart) return;
      removeSpreadBollinger();
      removeSpreadSeries();
      if (spreadBbEnabled) {
        syncSpreadBollinger();
      }
      if (spreadChartType === 'candle') {
        spreadCandleSeries = lwSpreadChart.addCandlestickSeries({
          upColor: '#26a69a',
          downColor: '#ef5350',
          borderVisible: false,
          wickUpColor: '#26a69a',
          wickDownColor: '#ef5350',
          priceLineVisible: false,
          lastValueVisible: true
        });
        spreadCandleSeries.setData(candlesToSpreadData(spreadCache.candles));
      } else {
        spreadLineSeries = lwSpreadChart.addLineSeries({
          color: '#38bdf8',
          lineWidth: 2,
          priceLineVisible: false,
          lastValueVisible: true,
          crosshairMarkerVisible: true,
          crosshairMarkerRadius: 4
        });
        spreadLineSeries.setData(pointsToSeriesData(spreadCache.points));
      }
    }

    function setSpreadChartType(type) {
      spreadChartType = type;
      document.querySelectorAll('[data-spread-type]').forEach(btn => {
        btn.classList.toggle('active', btn.dataset.spreadType === type);
      });
      ensureSpreadSeries();
      if (spreadFollowLive && lwSpreadChart) {
        lwSpreadChart.timeScale().fitContent();
        lwSpreadChart.timeScale().scrollToRealTime();
      }
    }

    function buildSpreadChart() {
      const container = document.getElementById('spread-chart-container');
      lwSpreadChart = LightweightCharts.createChart(container, chartBaseOptions(container));
      ensureSpreadSeries();
      const ro = new ResizeObserver(() => {
        if (!lwSpreadChart) return;
        lwSpreadChart.applyOptions({
          width: container.clientWidth,
          height: container.clientHeight
        });
      });
      ro.observe(container);
    }

    function updateSpreadFromQuotes(quotes) {
      const kcex = (quotes || []).find(q => q.exchange === 'kcex');
      const mt5 = (quotes || []).find(q => q.exchange === 'mt5');
      if (!kcex || !mt5 || kcex.error || mt5.error || !kcex.price || !mt5.price) return;
      const spread = Number(kcex.price) - Number(mt5.price);
      if (isNaN(spread)) return;
      setSpreadLiveDisplay(spread);
      if (!lwSpreadChart) return;
      const bucketTime = spreadBucketTime();
      if (spreadChartType === 'line' && spreadLineSeries) {
        spreadLineSeries.update({ time: bucketTime, value: spread });
      } else if (spreadChartType === 'candle' && spreadCandleSeries) {
        spreadCandleSeries.update({
          time: bucketTime,
          open: spread,
          high: spread,
          low: spread,
          close: spread
        });
      }
      syncSpreadBollinger(spread, bucketTime);
      if (spreadFollowLive) {
        lwSpreadChart.timeScale().scrollToRealTime();
      }
    }

    function fitSpreadView() {
      if (!lwSpreadChart) return;
      spreadFollowLive = true;
      lwSpreadChart.timeScale().fitContent();
      lwSpreadChart.timeScale().scrollToRealTime();
    }

    function scrollSpreadLive() {
      if (!lwSpreadChart) return;
      spreadFollowLive = true;
      lwSpreadChart.timeScale().scrollToRealTime();
    }

    async function loadSpreadHistory() {
      if (spreadHistoryInFlight) return;
      const meta = document.getElementById('spread-meta');
      const interval = document.getElementById('spread-interval').value;
      spreadHistoryInFlight = true;
      const t0 = performance.now();
      try {
        const url = '/api/v1/spread?interval=' + encodeURIComponent(interval);
        const res = await fetch(url, { cache: 'no-store' });
        const data = await res.json();
        if (!res.ok || data.error) throw new Error(data.error || ('HTTP ' + res.status));

        const fetchKey = interval;
        const rangeSettingsChanged = fetchKey !== spreadLastFetchKey;
        spreadLastFetchKey = fetchKey;

        spreadCache = {
          points: data.points || [],
          candles: data.candles || []
        };
        ensureSpreadSeries();

        if (rangeSettingsChanged || spreadFollowLive) {
          spreadFollowLive = true;
          lwSpreadChart.timeScale().fitContent();
          lwSpreadChart.timeScale().scrollToRealTime();
        }

        const uiMs = Math.round(performance.now() - t0);
        const pts = (data.points || []).length;
        const last = pts > 0 ? data.points[pts - 1].price : null;
        if (last != null) setSpreadLiveDisplay(last);
        const vals = (data.points || []).map(p => p.price).filter(v => v != null && !isNaN(v));
        const rangeTag = vals.length
          ? '<span class="tag">价差 ' + fmtSpread(Math.min(...vals)) + ' ~ ' + fmtSpread(Math.max(...vals)) + '</span>'
          : '';
        const bbData = spreadValuesForBB();
        const bbReady = bbData.length >= BB_PERIOD;
        const bbBandCount = bbReady ? bbData.length - BB_PERIOD + 1 : 0;
        const bbTag = spreadBbEnabled
          ? (bbReady
            ? '<span class="tag">布林带 ' + BB_PERIOD + '/' + BB_MULT + 'σ · ' + bbBandCount + ' 段</span>'
            : '<span class="tag" style="opacity:0.7">布林带待就绪 (' + bbData.length + '/' + BB_PERIOD + ')</span>')
          : '';
        meta.innerHTML =
          '<span class="tag">' + (data.label || 'KCEX − MT5') + '</span>' +
          '<span class="tag">间隔 ' + data.interval + '</span>' +
          '<span class="tag">' + fmtTime(data.from) + ' ~ ' + fmtTime(data.to) + '</span>' +
          '<span class="tag">' + pts + ' 点</span>' +
          rangeTag + bbTag +
          '<span class="tag">响应 ' + uiMs + 'ms</span>';
      } catch (err) {
        meta.innerHTML = '<span class="error">价差数据失败: ' + err.message + '</span>';
      } finally {
        spreadHistoryInFlight = false;
      }
    }

    document.getElementById('chart-reset').addEventListener('click', fitChartView);
    document.getElementById('chart-live').addEventListener('click', scrollToLive);
    document.getElementById('interval').addEventListener('change', onRangeSettingChange);
    document.getElementById('spread-interval').addEventListener('change', onSpreadRangeSettingChange);
    document.querySelectorAll('.ex-toggle').forEach(el =>
      el.addEventListener('change', onRangeSettingChange));

    document.querySelectorAll('[data-spread-type]').forEach(btn =>
      btn.addEventListener('click', () => setSpreadChartType(btn.dataset.spreadType)));
    document.getElementById('spread-reset').addEventListener('click', fitSpreadView);
    document.getElementById('spread-live-btn').addEventListener('click', scrollSpreadLive);
    document.getElementById('spread-bb-toggle').addEventListener('change', (e) => {
      spreadBbEnabled = e.target.checked;
      ensureSpreadSeries();
      if (spreadFollowLive && lwSpreadChart) {
        lwSpreadChart.timeScale().scrollToRealTime();
      }
    });

    function btVal(id) { return document.getElementById(id).value; }

    function fmtUsd(v) {
      if (v == null || isNaN(v)) return '--';
      const n = Number(v);
      return (n >= 0 ? '+' : '') + n.toFixed(2);
    }

    async function runBacktest() {
      const btn = document.getElementById('bt-run');
      const summary = document.getElementById('bt-summary');
      const tableWrap = document.getElementById('bt-table-wrap');
      const tbody = document.getElementById('bt-trades');
      btn.disabled = true;
      summary.innerHTML = '<span class="tag">回测运行中...</span>';
      const t0 = performance.now();
      try {
        const qs = new URLSearchParams({
          lookback: btVal('bt-lookback'),
          interval: btVal('bt-interval'),
          bbPeriod: btVal('bt-bbPeriod'),
          bbMult: btVal('bt-bbMult'),
          entryZLong: btVal('bt-entryZLong'),
          entryZShort: btVal('bt-entryZShort'),
          exitZ: btVal('bt-exitZ'),
          stopZ: btVal('bt-stopZ'),
          direction: btVal('bt-direction'),
          positionOz: btVal('bt-positionOz'),
          cooldownMin: btVal('bt-cooldownMin'),
          minNetProfit: btVal('bt-minNetProfit'),
          kcexSpreadRt: btVal('bt-kcexSpreadRt'),
          mt5SpreadRt: btVal('bt-mt5SpreadRt'),
          slippage: btVal('bt-slippage'),
          kcexFuturesTakerPct: btVal('bt-kcexFuturesTakerPct'),
          mt5Commission: btVal('bt-mt5Commission'),
          swapLong: btVal('bt-swapLong'),
          swapShort: btVal('bt-swapShort')
        });
        const res = await fetch('/api/v1/backtest?' + qs.toString(), { cache: 'no-store' });
        const data = await res.json();
        if (!res.ok || data.error) throw new Error(data.error || ('HTTP ' + res.status));

        const s = data.summary || {};
        const netClass = (s.totalNetUsd || 0) >= 0 ? 'positive' : 'negative';
        const uiMs = Math.round(performance.now() - t0);
        summary.innerHTML =
          '<span class="tag">' + data.points + ' 点 · ' + fmtTime(data.from) + ' ~ ' + fmtTime(data.to) + '</span>' +
          '<span class="tag">交易 ' + (s.totalTrades || 0) + ' 笔</span>' +
          '<span class="tag">胜率 ' + (s.winRate != null ? s.winRate.toFixed(1) : '0') + '%</span>' +
          '<span class="tag ' + netClass + '">总净利 ' + fmtUsd(s.totalNetUsd) + ' USD</span>' +
          '<span class="tag">均笔 ' + fmtUsd(s.avgNetUsd) + '</span>' +
          '<span class="tag">做多成本 ' + (data.costLongRtUsd != null ? data.costLongRtUsd.toFixed(2) : '--') + '/oz</span>' +
          '<span class="tag">做空成本 ' + (data.costShortRtUsd != null ? data.costShortRtUsd.toFixed(2) : '--') + '/oz</span>' +
          (s.spreadMin != null ? '<span class="tag">价差 ' + fmtSpread(s.spreadMin) + ' ~ ' + fmtSpread(s.spreadMax) + ' · σ ' + s.spreadStd.toFixed(3) + '</span>' : '') +
          '<span class="tag">跳过(冷却) ' + (s.skippedCooldown || 0) + '</span>' +
          '<span class="tag">响应 ' + uiMs + 'ms</span>';

        const trades = data.trades || [];
        if (trades.length === 0) {
          tableWrap.style.display = 'none';
          summary.innerHTML += '<span class="tag">无成交 — 尝试降低入场 z 或扩大回看窗口</span>';
        } else {
          tableWrap.style.display = 'block';
          tbody.innerHTML = trades.map(t => {
            const nc = t.netUsd >= 0 ? 'positive' : 'negative';
            return '<tr>' +
              '<td>' + (t.side === 'long_spread' ? '多价差' : '空价差') + '</td>' +
              '<td>' + fmtTime(t.entryTime) + '<br>' + fmtSpread(t.entrySpread) + '</td>' +
              '<td>' + fmtTime(t.exitTime) + '<br>' + fmtSpread(t.exitSpread) + '</td>' +
              '<td>' + (t.entryZ != null ? t.entryZ.toFixed(2) : '--') + '</td>' +
              '<td>' + fmtUsd(t.grossUsd) + '</td>' +
              '<td>' + (t.costUsd != null ? t.costUsd.toFixed(2) : '--') + '</td>' +
              '<td class="' + nc + '">' + fmtUsd(t.netUsd) + '</td>' +
              '<td>' + (t.exitReason || '') + '</td></tr>';
          }).join('');
        }
      } catch (err) {
        summary.innerHTML = '<span class="error">回测失败: ' + err.message + '</span>';
        tableWrap.style.display = 'none';
      } finally {
        btn.disabled = false;
      }
    }

    document.getElementById('bt-run').addEventListener('click', runBacktest);

    buildChart();
    buildSpreadChart();
    updateViewHint();
    loadPrices();
    loadHistory();
    loadSpreadHistory();
    setInterval(loadPrices, 1000);
    setInterval(loadHistory, 5000);
    setInterval(loadSpreadHistory, 5000);
  </script>
</body>
</html>`
