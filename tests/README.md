# 测试

## Go 测试

在仓库根目录运行。测试使用模拟 HTTP 响应和本地测试服务器，无需 RQData 账号。

```bash
go test ./...
go test -race ./...
go vet ./...
```

单独验证 HTTP 400 的退出码、请求次数和错误输出可运行 `go test . -run TestCLIHTTP400`。认证和请求重试用例位于 `internal/auth` 和 `internal/client`，输出格式和列筛选用例位于 `internal/converter` 和 `cmd`。

## 在线集成测试

集成测试会请求真实服务。先构建 CLI，使用已安装 `rqdatac` 的 Python 环境，并确保 CLI 和 Python SDK 均有数据访问权限。

```bash
./build.sh
python3 tests/integration/runner.py --help
python3 tests/integration/runner.py --suite index
python3 tests/integration/runner.py --priority P0
python3 tests/integration/runner.py
```

配置了 `RQDATAC_CONF` 或 `RQDATAC2_CONF` 时，执行器调用 `rqdatac.init()`。否则使用 `RQDATA_USERNAME` 和 `RQDATA_PASSWORD`，缺少其中任一项时读取 `~/.rqdata/credentials`。CLI 的 HTTP API Key 不提供 Python SDK 凭证。

用例保存在 [cases.json](integration/cases.json)。每条用例使用 `cmd` 和 `payload` 执行 CLI，检查 JSON 数组行数达到 `validate.min_rows`，再与 `python` 中的 rqdatac 调用结果比较行数。测试不逐列比较数值。`python` 只支持单次公共方法调用，参数须为字面量。

添加用例前可用 `./rqdata stock cn list --schema` 等命令核对参数。使用唯一的用例 ID，按需设置 P0、P1 或 P2 优先级。没有匹配用例或任何用例失败时，执行器返回非零退出码。
