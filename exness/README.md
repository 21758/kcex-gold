# Exness MT5 接入（方案 A）

本目录包含 **Python MT5 Bridge** 与 **Go HTTP 客户端**，供主项目 `mecx` 读取 Exness 实时价并转发合约下单。

## 架构

```text
MetaTrader 5（本机，已登录 Exness）
        ↓
exness/bridge  (:8090)
        ↓ HTTP
mecx Go 服务   (:8080)
        ↓
浏览器 Dashboard
```

## 快速开始

### 1. 安装并登录 MT5

- 安装 **MetaQuotes 通用 MT5** 或 Exness 版均可
- 登录：`Exness-MT5Real4` / 你的账号 / 交易密码
- 在 Market Watch 添加 `XAUUSDm`（或你在 `.env` 里配置的品种）

### 2. 配置环境变量

```powershell
copy exness\.env.example exness\.env
# 编辑 exness\.env，填写 MT5_PASSWORD 等
```

根目录 `.env` 也需包含（或从 `exness\.env.example` 复制相关项）：

```env
EXNESS_BRIDGE_URL=http://127.0.0.1:8090
EXNESS_SYMBOL=XAUUSDm
TRADING_ENABLED=false
TRADING_API_KEY=
MAX_ORDER_VOLUME=1.0
```

### 3. 启动 Bridge

```powershell
cd d:\mecx\exness
.\start-bridge.ps1
```

验证：

```powershell
curl http://127.0.0.1:8090/health
curl http://127.0.0.1:8090/tick/XAUUSDm
```

### 4. 启动 mecx

```powershell
cd d:\mecx
go run ./cmd/server
```

打开 http://127.0.0.1:8080 — 应看到第 5 张 **Exness** 价格卡片与图表曲线。

### 5. 启用下单（Demo 先测）

1. `.env` 设置 `TRADING_ENABLED=true`
2. 可选：设置 `TRADING_API_KEY` 与 bridge 的 `BRIDGE_API_KEY` 相同
3. 重启 bridge 与 mecx
4. 页面底部 **Exness 合约交易** 面板可市价下单 / 平仓

## API（Bridge）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/tick/{symbol}` | 实时 tick |
| GET | `/account` | 账户（需 API Key，若已配置） |
| GET | `/positions` | 持仓 |
| POST | `/order` | 市价单 `{ "symbol","type","volume","sl","tp" }` |
| POST | `/close` | `{ "ticket" }` |

## API（mecx 转发）

| 方法 | 路径 |
|------|------|
| GET | `/api/v1/exness/account` |
| GET | `/api/v1/exness/positions` |
| POST | `/api/v1/exness/order` |
| POST | `/api/v1/exness/close` |

## 目录

```text
exness/
  bridge/           Python FastAPI（兼容 akivajp/mt5-bridge 端点风格）
  client.go         Go HTTP 客户端
  types.go
  start-bridge.ps1
  .env.example
```

## 安全提示

- 默认 `TRADING_ENABLED=false`
- 密码仅放在 `exness/.env`，勿提交 Git
- 真实账户请先用 Demo 验证下单/平仓
- 当前余额为 0 时无法真实成交
