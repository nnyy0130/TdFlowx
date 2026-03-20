# TDX API 服务器

这是一个基于通达信(TDX)协议的实时行情 API 服务器，完全兼容 TickFlow SDK 的接口规范。

## 项目结构

```
gushiAPI/
├── main.go                 # 主程序入口
├── go.mod                  # Go 模块文件
├── api/                    # API 接口实现
│   ├── quotes.go          # 实时行情接口
│   ├── klines.go          # K线数据接口
│   ├── instruments.go     # 标的信息接口
│   ├── exchanges.go       # 交易所信息接口
│   ├── universes.go       # 标的池接口
│   └── types.go           # 类型定义和工具函数
├── service/               # 服务层
│   └── tdx.go            # TDX 客户端管理
├── tdx/                   # TDX 协议包（原项目）
└── tickflow/              # TickFlow Python SDK（原项目）
```

## 功能特性

- ✅ 实时行情接口 (`/v1/quotes`)
- ✅ K线数据接口 (`/v1/klines`, `/v1/klines/intraday`)
- ✅ 标的信息接口 (`/v1/instruments`)
- ✅ 交易所信息接口 (`/v1/exchanges`)
- ✅ 标的池接口 (`/v1/universes`)
- ✅ API Key 认证机制
- ✅ 完全兼容 TickFlow SDK

## 快速开始

### 1. 编译项目

```bash
go build -o tdx-api-server.exe .
```

### 2. 配置 API Key（可选）

设置环境变量 `TDX_API_KEYS` 来配置有效的 API Key：

```powershell
$env:TDX_API_KEYS="your-key-1,your-key-2"
```

如果不设置，默认使用演示 Key `demo-key`。

### 3. 运行服务器

```bash
.\tdx-api-server.exe
```

服务器默认运行在 `http://localhost:8080`

## 使用 TickFlow SDK 连接

### 使用免费服务（原接口）

```python
from tickflow import TickFlow

# 使用原免费服务
tf = TickFlow.free()
```

### 使用本地 TDX API 服务器

```python
from tickflow import TickFlow

# 使用本地 TDX API 服务器
tf = TickFlow(
    api_key="demo-key",
    base_url="http://localhost:8080"
)
```

### 获取实时行情

```python
# 获取单只或多只股票的实时行情
quotes = tf.quotes.get(symbols=["600000.SH", "000001.SZ"])
for q in quotes:
    print(f"{q['symbol']}: {q['last_price']}")
```

### 获取 K 线数据

```python
# 获取日 K 线
klines = tf.klines.get("600000.SH", period="1d", count=100)

# 获取日内分钟 K 线
intraday = tf.klines.intraday("600000.SH", period="1m")
```

## API 接口文档

### 认证

所有 API 请求需要通过以下任一方式提供 API Key：

- HTTP Header: `x-api-key: your-api-key`
- URL 参数: `?api_key=your-api-key`

### 接口列表

| 接口 | 方法 | 说明 |
|------|------|------|
| `/` | GET | 服务器信息 |
| `/v1/health` | GET | 健康检查 |
| `/v1/quotes` | GET/POST | 实时行情 |
| `/v1/klines` | GET | K线数据 |
| `/v1/klines/intraday` | GET | 日内分钟K线 |
| `/v1/instruments` | GET/POST | 标的信息 |
| `/v1/exchanges` | GET | 交易所列表 |
| `/v1/universes` | GET | 标的池列表 |

## 注意事项

1. **标的代码格式**: 使用 `代码.市场` 格式，例如 `600000.SH`, `000001.SZ`
2. **市场后缀**: SH=上海, SZ=深圳, BJ=北京
3. **K线周期**: 支持 1m, 5m, 15m, 30m, 60m, 1d, 1w, 1M, 1Q, 1Y

## 下一步

- 添加更多接口的完整实现
- 增加数据缓存机制
- 添加日志和监控
- 实现批量查询优化
