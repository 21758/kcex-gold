package api

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>PAXG · MT5 黄金价格</title>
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
    .card.mexc { --accent: #38bdf8; }
    .card.binance { --accent: #f0b90b; }
    .card.gate { --accent: #17e6a0; }
    .card.okx { --accent: #ffffff; }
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
    .ex-checks label.ex-mexc { --accent: #38bdf8; }
    .ex-checks label.ex-binance { --accent: #f0b90b; }
    .ex-checks label.ex-gate { --accent: #17e6a0; }
    .ex-checks label.ex-okx { --accent: #e2e8f0; }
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
  </style>
</head>
<body>
  <h1>PAXG 现货 · MT5 现货黄金</h1>
  <div class="subtitle">MEXC · Binance · Gate.io · OKX · KCEX · MT5 XAU/USD · 页面每 1 秒更新</div>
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
        <label class="ex-mexc"><input type="checkbox" class="ex-toggle" value="mexc" checked> MEXC</label>
        <label class="ex-binance"><input type="checkbox" class="ex-toggle" value="binance" checked> Binance</label>
        <label class="ex-gate"><input type="checkbox" class="ex-toggle" value="gate" checked> Gate.io</label>
        <label class="ex-okx"><input type="checkbox" class="ex-toggle" value="okx" checked> OKX</label>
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

  <script>
    const COLORS = { mexc: '#38bdf8', binance: '#f0b90b', gate: '#17e6a0', okx: '#e2e8f0', kcex: '#c084fc', mt5: '#f97316' };

    const BUCKET_SEC = {
      '1s': 1, '5s': 5, '10s': 10, '20s': 20, '30s': 30,
      '1m': 60, '3m': 180, '5m': 300, '10m': 600, '15m': 900,
      '30m': 1800, '1h': 3600, '3h': 10800, '24h': 86400, 'all': 60
    };

    function currentBucketSec() {
      const interval = document.getElementById('interval').value;
      return BUCKET_SEC[interval] || 60;
    }

    function currentBucketTime() {
      const bucketSec = currentBucketSec();
      const nowSec = Math.floor(Date.now() / 1000);
      return Math.floor(nowSec / bucketSec) * bucketSec;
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

    document.getElementById('chart-reset').addEventListener('click', fitChartView);
    document.getElementById('chart-live').addEventListener('click', scrollToLive);
    document.getElementById('interval').addEventListener('change', onRangeSettingChange);
    document.querySelectorAll('.ex-toggle').forEach(el =>
      el.addEventListener('change', onRangeSettingChange));

    buildChart();
    updateViewHint();
    loadPrices();
    loadHistory();
    setInterval(loadPrices, 1000);
    setInterval(loadHistory, 5000);
  </script>
</body>
</html>`
