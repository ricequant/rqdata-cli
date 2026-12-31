# Changelog

## [1.0.9] - 2026-12-31

- 支持将 API Key 保存到系统 Keyring。设置 `RQDATAH_USE_APIKEY=1` 后，运行 `rqdata auth login` 可隐藏输入密钥，也可用 `rqdata auth login --apikey KEY` 直接传入。
- API Key 模式下，查询优先读取 `RQDATAH_APIKEY`，未设置时使用当前服务的 Keyring 密钥。显式设置为空仍会报错。
- `auth login`、`auth status` 和 `auth logout` 支持 `--base-url`。登出按当前认证模式清除指定服务的本地凭证，无需输入密钥。
- 已保存的凭证和 token 缓存按服务地址隔离。旧版未绑定地址的凭证只用于默认服务 `https://rqdata.ricequant.com`，自定义服务需单独配置。

## [1.0.8] - 2026-12-18

- 将客户端筛选参数 `--fields` 更名为 `--select`，支持内置命令和 `call`。payload 中的 `fields` 原样传给服务端。
- 改用流式输出，降低大查询的内存占用。空结果在 JSON 下返回 `[]`，NDJSON 不输出空行，CSV 保留表头和列顺序。传输中断时返回非零退出码。
- 修复 HTTP 400 重复打印错误和帮助信息、空 payload 引发崩溃、日期时间丢失时分秒等问题。
- 启用 `RQDATAH_USE_APIKEY=1` 时必须提供非空的 `RQDATAH_APIKEY`，缺失时直接报错。Token 缓存按服务地址和账号校验，旧缓存首次使用时需重新认证。
- 认证和数据请求不再跟随 HTTP 重定向，请使用最终服务地址。交互输入 license 时隐藏回显。

## [1.0.7] - 2026-12-11

- 服务地址环境变量由 `RQDATA_BASE_URL` 更名为 `RQDATAH_BASE_URL`，请同步更新已有配置。
- 新增 API key 认证：设置 `RQDATAH_USE_APIKEY=1` 且 `RQDATAH_APIKEY` 非空时，数据请求使用 `apikey` 请求头，跳过 token 认证与刷新。
- 简化客户端认证与请求流程；未启用 API key 时保留原有 token 认证和一次 401 重试。

## [1.0.6] - 2026-12-10

- 新增 `rqdata call <method>`，通过 HTTP 接口调用任意 RQData API，参数直接透传，默认输出 NDJSON。
- 所有数据请求使用 `m` 字段指定 API 名称，支持 API 参数中包含 `method`。
- 支持通过 `RQDATA_BASE_URL` 配置服务根地址。
- 统一 Go、npm 和 Python wheel 的构建入口与平台配置，避免复用旧二进制。
- 完善发布文档，GitHub Release 自动发布五个平台的 Go 二进制。

## [1.0.0] - 2026-03-27

### 首次发布

**核心特性**
- Go 实现的高性能 CLI 工具
- 支持 68 个金融数据 API 命令
- NDJSON/JSON/CSV 多格式输出
- 系统 Keyring 集成，安全存储凭证
- 自动 Token 管理和刷新
- Schema 自动生成，含中文参数描述

**数据覆盖**
- 指数数据（8 个命令）
- A股数据（23 个命令）
- 港股数据（8 个命令）
- 交易日历（5 个命令）
- 基金数据（9 个命令）
- 期货数据（8 个命令）
- 期权数据（7 个命令）
- 宏观数据（6 个命令）

**技术亮点**
- 单文件可执行，静态编译
- 跨平台支持（Linux/macOS/Windows）
- 类型安全的参数验证
- AI Agent 友好的 NDJSON 输出

**文档**
- 完整的快速上手指南
- 68 个命令的详细参考文档
- Go 构建指南

