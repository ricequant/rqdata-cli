# RQData CLI

> 面向投资研究与 AI Agent 的 RQData 命令行工具

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21%2B-blue.svg)](https://golang.org)
[![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey.svg)]()

RQData CLI 使用 Go 实现，提供单文件可执行程序，并通过统一的 `--payload` 输入和 `ndjson/json/csv` 输出封装 RQData 常用接口。当前仓库覆盖股票、指数、基金、期货、期权、宏观和交易日历 7 大数据域，内置 69 个数据命令，适合终端查询、脚本编排和 Agent 调用。

## 文档导航

- [快速上手](docs/QUICKSTART.md)
- [命令参考](docs/rqdata_cli_commands.md)
- [构建说明（Go / npm / Python wheel）](BUILD.md)
- [发布流程（GitHub / npm / PyPI）](docs/RELEASING.md)
- [迁移说明](MIGRATION.md)
- [更新日志](CHANGELOG.md)
- [测试说明](tests/README.md)

## 特性

- 单文件二进制，支持直接分发和脚本调用
- 统一命令接口：`rqdata <group> <command> --payload '{...}'`
- 默认输出 NDJSON，适合流式处理和 AI Agent 消费
- 支持 `--format json|csv` 切换输出格式
- 支持 `--schema` 查看单命令 schema，`rqdata schema list` 查看命令清单
- 自动处理认证、token 缓存和 token 失效重试
- 同时提供 Go 源码构建、npm 平台包分发和 Python wheel 分发

## 安装

### 通过 npm 安装

```bash
npm install -g @ricequant2026/rqdata-cli
rqdata --version
rqdata --help
```

说明：

- npm 包会通过 `bin/rqdata.js` 自动选择当前平台对应的二进制包
- 使用 npm 需要 Node.js 18+

### 通过 pip 安装

```bash
pip install --index-url https://pypi2.ricequant.com/simple/ rqdata-cli
rqdata --version
rqdata --help
```

说明：

- PyPI 分发采用平台相关 wheel，每个 wheel 内置当前平台对应的 Go 二进制
- 当前支持 Linux x64、Linux arm64、macOS x64、macOS arm64 和 Windows x64
- 使用 pip 需要 Python 3.8+

### 从源码构建

```bash
git clone https://github.com/ricequant/rqdata-cli.git
cd rqdata-cli
./build.sh
./rqdata --help
```

`build.sh` 会在当前平台生成 `./rqdata`，并使用本地 `.cache/go-build` 作为 Go 构建缓存目录。

### 直接交叉编译

```bash
export GOCACHE="$PWD/.cache/go-build"
go run ./scripts/build --target linux-x64
go run ./scripts/build --target linux-arm64
```

更多构建方式见 [BUILD.md](BUILD.md)。

### 构建 Python wheel

安装构建依赖（需要 Go 1.21+，用于编译 wheel 内置的二进制）：

```bash
python3 -m pip install build
```

构建指定平台 wheel：

```bash
python3 scripts/python/build-wheels.py --target linux-arm64
```

构建全部 5 个平台 wheel：

```bash
python3 scripts/python/build-wheels.py --target all
```

构建产物默认输出到 `wheelhouse/`。wheel 平台标签由 `setup.py` 显式指定，可在任意平台交叉构建；支持的 `--target` 取值、参数含义、验证与发布流程见 [BUILD.md](BUILD.md#python-wheel-构建)。

## 服务地址

默认连接 `https://rqdata.ricequant.com`。可通过环境变量指定服务根地址，认证和数据请求分别追加 `/auth`、`/api`：

```bash
export RQDATAH_BASE_URL="https://rqdata.example.com"
```

根地址末尾可带 `/`，未设置或为空时使用默认地址。支持 HTTP 和 HTTPS，推荐使用 HTTPS。HTTP 会明文传输凭证和数据。同一主机的 HTTP 和 HTTPS 地址分别保存凭证。请配置最终地址，认证和数据请求不会跟随重定向。原 `RQDATA_BASE_URL` 已更名为 `RQDATAH_BASE_URL`。

## 认证

推荐将 API Key 存入系统 Keyring。以下命令会提示输入密钥，终端不回显。

```bash
export RQDATAH_USE_APIKEY=1
unset RQDATAH_APIKEY
rqdata auth login
rqdata auth status
rqdata stock cn list --payload '{}' --select order_book_id,symbol
```

也可以直接传入密钥，并指定本次登录的服务地址。请将示例中的地址和密钥替换为实际值。命令行参数可能出现在 Shell 历史和进程列表中。

```bash
export RQDATAH_USE_APIKEY=1
unset RQDATAH_APIKEY
rqdata auth login --apikey YOUR_KEY --base-url https://rqdata.example.com
export RQDATAH_BASE_URL=https://rqdata.example.com
rqdata auth status
```

`auth login`、`auth status`、`auth logout` 均支持 `--base-url`，仅对本次操作生效。API Key、账号凭证和 token 缓存按服务地址隔离。**旧版保存的无地址凭证仅用于默认地址 `https://rqdata.ricequant.com`**。使用自定义服务时需要为该地址单独配置凭证。

`auth login --apikey KEY` 只保存密钥，不会开启 API Key 模式。保存时不联网验证，Keyring 不可用时会报错。要隐藏输入，请启用 API Key 模式并省略整个 `--apikey KEY` 选项。

运行 `rqdata auth logout` 时，CLI 根据当前认证模式清除本地凭证，无需输入密钥。登出不会修改环境变量。

- `RQDATAH_USE_APIKEY=1` 时，只删除当前服务在 Keyring 中的 API Key。可用 `rqdata auth logout --base-url https://rqdata.example.com` 指定服务。
- Token 模式下，只清除指定服务的本地账号凭证和 token 缓存。

只有 `auth login` 接受 `--apikey`。所有数据命令（含 `call`）统一使用当前认证配置。设置 `RQDATAH_USE_APIKEY=1` 后，CLI 先读取 `RQDATAH_APIKEY`，该变量未设置时再查找当前服务的 Keyring 密钥。环境变量为空或找不到密钥时请求失败，不回退到 token。

环境变量中的密钥和账号凭证随 `RQDATAH_BASE_URL` 生效，切换该变量时请同时检查凭证。如果临时用 `--base-url` 指定其他地址，CLI 不会将当前环境里的凭证带到该地址。

API key 模式下，所有数据请求（含 `call`）使用 `apikey` 请求头，跳过 token 缓存和账号认证。收到 HTTP 401 时直接报错，不重试。

`RQDATAH_USE_APIKEY` 不等于 `1` 时，CLI 使用 token 认证，按以下优先级加载凭证。

1. 环境变量: `RQDATAC_CONF` / `RQDATAC2_CONF`
2. 环境变量: `RQDATA_USERNAME` / `RQDATA_PASSWORD`
3. 系统 Keyring
4. `~/.rqdata/credentials`
5. 终端交互输入

如果您已经是 rqdata 的付费用户，您的系统环境中应该已经配置好了 `RQDATAC_CONF`, 无需更多设置。

使用交互式登录：

```bash
unset RQDATAH_USE_APIKEY
rqdata auth login
rqdata auth status
rqdata auth logout
```

默认地址的 token 缓存位于 `~/.rqdata/token.cache`。自定义地址的凭证文件和 token 缓存文件名会追加服务地址的哈希值。切换账号或已配置的 license 后会重新认证。旧版本未记录服务与账号的缓存会自动失效。交互输入 license 时终端不回显。

## 使用方式

所有数据命令都遵循同一套调用约定：

```bash
rqdata <group> <subgroup?> <command> --payload '{...}'
```

常用参数：

- `--payload`：JSON 字符串，请求参数必填
- `--format`：输出格式，默认 `ndjson`，可选 `json`、`csv`
- `--select`：在本地筛选输出列，例如 `--select order_book_id,symbol,listed_date`
- `--schema`：打印当前命令的 schema

对于支持 `fields` 的 API，可在 payload 中指定请求字段。CLI 将 `fields` 原样传给服务端。`--select` 仅筛选响应中的列，不改变请求。省略时输出全部列，指定的列在表头中不存在时会报错。

内置命令将 `YYYY-MM-DD` 日期转换为 `YYYYMMDD`，完整的 `YYYY-MM-DD HH:MM:SS` 保留时分秒。直接调用 `rqdata call` 时不做这些转换。

查看命令树：

```bash
rqdata --help
rqdata schema list
```

查看单个命令的参数定义：

```bash
rqdata stock cn price --schema
rqdata futures dominant-price --schema
```

### 直接调用任意 API

使用 HTTP 接口的方法名调用 API，无需预先注册 CLI 命令：

```bash
rqdata call get_trading_dates --payload '{"start_date":"20260101","end_date":"20260131"}'
```

`--payload` 为 JSON 对象，省略时使用 `{}`。API 名称通过位置参数指定，所有数据请求统一使用 HTTP JSON 字段 `m` 表示 API 名称，`method` 可作为普通 API 参数放在 payload 中。参数按原值发送，不做 API 参数校验、日期转换或默认值注入；参数是否有效由服务端判断。

例如 `rqdata call some_api --payload '{"method":"custom"}'` 发送的请求体为 `{"m":"some_api","method":"custom"}`，其中 `some_api` 替换为实际 API 名称。

默认 `--format ndjson`，将 CSV 响应转换为每行一个 JSON 对象；也可选择 `--format json` 或 `--format csv`。需要原样输出 HTTP 响应体时使用 `--format raw`，适用于非 CSV 响应。`call` 同样支持 `--select`，但不能与 `--format raw` 同时使用。支持上述 API key 或 token 认证，以及 `RQDATAH_BASE_URL` 配置；token 模式在 401 后刷新并重试一次。

## 命令覆盖

当前 `internal/configs/commands.json` 中定义了 66 个数据命令：

- `stock`：30 个命令，覆盖 A 股与港股基础信息、行情、财务、公告、股东、行业、北向资金等
- `index`：5 个命令，覆盖指数列表、行情、成分股与权重
- `fund`：7 个命令，覆盖基金净值、持仓、指标、经理与分红
- `futures`：5 个命令，覆盖合约列表、行情、主力合约与主力行情
- `options`：8 个命令，覆盖合约、行情、Greeks、指标与主力月份
- `macro`：8 个命令，覆盖准备金率、货币供应、CPI、PPI、GDP、PMI、利率和通用宏观查询
- `calendar`：3 个命令，覆盖交易日列表、前一交易日、后一交易日

完整参数说明见 [docs/rqdata_cli_commands.md](docs/rqdata_cli_commands.md)。

## 示例

### A 股行情

```bash
rqdata stock cn price --payload '{
  "order_book_ids": ["000001.XSHE", "600000.XSHG"],
  "start_date": "2024-01-01",
  "end_date": "2024-01-31",
  "fields": ["open", "high", "low", "close", "volume"]
}'
```

### 指数成分股

```bash
rqdata index constituents --payload '{
  "order_book_id": "000300.XSHG",
  "date": "2024-01-31"
}'
```

### 主力连续期货行情

```bash
rqdata futures dominant-price --payload '{
  "underlying_symbols": "IF",
  "start_date": "2024-01-01",
  "end_date": "2024-12-31",
  "fields": ["open", "close", "volume", "open_interest"]
}' --format json
```

### 基金指标

```bash
rqdata fund indicators --payload '{
  "order_book_ids": ["000001"],
  "start_date": "2024-01-01",
  "end_date": "2024-12-31"
}' --format json
```

### 宏观利率

```bash
rqdata macro interest-rate --payload '{
  "start_date": "2024-01-01",
  "end_date": "2024-12-31"
}'
```

### 交易日历

```bash
rqdata calendar trading-dates --payload '{
  "market": "cn",
  "start_date": "2024-01-01",
  "end_date": "2024-12-31"
}' --format json
```

## 输出格式

输出采用流式处理。空结果在 NDJSON 下不输出任何行，在 JSON 下输出 `[]`，CSV 保留服务端返回的表头。连接中断或写入失败时命令以非零状态退出，已经写出的数据可能不完整，脚本应检查退出码。

### NDJSON

默认输出格式，每行一个 JSON 对象，适合管道和流式处理：

```bash
rqdata stock cn price --payload '{...}'
```

### JSON

返回结构化 JSON：

```bash
rqdata stock cn price --payload '{...}' --format json
```

### CSV

默认保留服务端返回的 CSV 文本和列顺序。使用 `--select` 时按指定顺序输出 CSV 列。

```bash
rqdata stock cn list --payload '{}' --select order_book_id,symbol,listed_date --format csv
```

## 仓库内附内容

- `examples/`：研究与筛选示例脚本
- `docs/`：贡献说明、测试计划、命令参考
- `scripts/generate_cli_docs.py`：根据 `commands.json` / `schema.json` 生成命令文档
- `scripts/generate_schema_json.py`：从 rqdatac 环境生成 schema

## 开发

```bash
./build.sh
./rqdata --help
python3 scripts/generate_cli_docs.py
```

集成测试相关说明见 [tests/README.md](tests/README.md)。

## License

MIT
