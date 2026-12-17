# 构建与分发指南

正式发布步骤见 [发布流程](docs/RELEASING.md)，涵盖版本更新、GitHub Release、npm 和 PyPI。

## 前置要求
- Go 1.21+

## 构建入口与代码组织

- `npm run version:set -- 1.2.3` 同步主包与平台依赖版本，也支持 `1.2.3-rc.1`。
- `scripts/build/targets.json`：Go、npm 和 Python 共用的五个平台配置。
- `scripts/build/main.go`：统一管理 Go 编译参数、版本注入和二进制输出，只依赖 Go 标准库。
- `build.sh` / `scripts/build_all.sh`：本机和全平台构建的兼容入口，可从任意目录调用。
- `scripts/npm/`：生成、打包和发布 npm 平台包，不再维护 Go 编译逻辑。
- `scripts/python/`：读取共享配置并调度 wheel 构建；`setup.py` 负责 wheel 元数据、平台标签和二进制装入。

默认版本取自 `package.json`，Go 二进制可通过 `VERSION` 环境变量或 `--version` 覆盖。推送 `v<版本号>` tag 后，GitHub Release 工作流构建并上传五个平台的 Go 二进制，二进制版本取自去掉 `v` 前缀的 tag。npm 和 PyPI 保持手工发布，发布 tag 与 `package.json` 版本保持一致。npm 包和 wheel 的版本均取自 `package.json`，构建 npm 包时要求 `VERSION` 与其一致。

所有构建都禁用 CGO，统一启用 `-trimpath`、`-s -w` 并注入 `cmd.Version`。Go 缓存目录依次使用 `GOCACHE_DIR`、`GOCACHE`、项目内 `.cache/go-build`。

### 本机与跨平台构建

```bash
# 本机产物：./rqdata（Windows 为 rqdata.exe）
./build.sh
VERSION=dev ./build.sh

# 五个平台产物：dist/
./scripts/build_all.sh

# 直接调用统一入口，需在项目根目录执行
# 此处设置缓存也适用于 go run 编译构建工具本身
export GOCACHE="$PWD/.cache/go-build"
go run ./scripts/build --target linux-arm64
go run ./scripts/build --target darwin-arm64 --version dev --out /tmp/rqdata
```

`--target` 支持 `native`、`all` 和下方平台表中的 key。`native` 默认写入项目根目录，其他目标默认写入 `dist/`；`--out` 仅支持单个目标。构建不会清空整个 `dist/` 目录。

## npm 发布构建

如果通过 npm 分发，发布前执行：

```bash
npm run pack:all
```

该命令会构建 Linux x64、Linux arm64、macOS 和 Windows 预编译二进制，并生成 5 个平台包和 1 个主包的 npm tarball。

版本同步、发布预演和正式上传见 [npm 发布流程](docs/RELEASING.md#5-发布-npm)。

## Python wheel 构建

Python wheel 采用“单一项目名 + 多平台 wheel”模式，每个 wheel 内置对应平台的 Go 二进制。wheel 平台标签由 `setup.py` 显式指定、与宿主环境无关，因此**可以在任意平台交叉构建**（不需要 Linux 机器，也不依赖 CGO）。

### 前置要求

- Go 1.21+：用于编译 wheel 内置的二进制
- Python 3.8+
- 构建前端，二选一：`python3 -m pip install build`（推荐）或 `python3 -m pip install wheel`

### 快速开始

```bash
# 构建宿主平台 wheel，产物写入 wheelhouse/
python3 scripts/python/build-wheels.py

# 构建指定平台 wheel，例如 Linux arm64
python3 scripts/python/build-wheels.py --target linux-arm64

# 构建全部 5 个平台 wheel
python3 scripts/python/build-wheels.py --target all
```

### 平台对照表

| `--target` | Go 目标 | 内置二进制 | wheel 标签 |
| --- | --- | --- | --- |
| `linux-x64` | `GOOS=linux GOARCH=amd64` | `rqdata` | `manylinux2014_x86_64` |
| `linux-arm64` | `GOOS=linux GOARCH=arm64` | `rqdata` | `manylinux2014_aarch64` |
| `darwin-x64` | `GOOS=darwin GOARCH=amd64` | `rqdata` | `macosx_10_15_x86_64` |
| `darwin-arm64` | `GOOS=darwin GOARCH=arm64` | `rqdata` | `macosx_11_0_arm64` |
| `win32-x64` | `GOOS=windows GOARCH=amd64` | `rqdata.exe` | `win_amd64` |

### 参数说明

| 参数 | 说明 |
| --- | --- |
| `--target <key\|all>` | 目标平台，默认自动识别宿主平台，`all` 表示全部平台 |
| `--out-dir <dir>` | 输出目录，默认 `wheelhouse/` |
| `--clean` | 构建前删除 `--out-dir` 整个目录（含目录中已有 wheel）；只构建单平台时慎用，会连带删掉其他平台的产物 |
| `--isolated` | 使用隔离构建环境，需要联网安装构建依赖；默认关闭 |

### 构建流程

1. `scripts/python/build-wheels.py` 设置 `RQDATA_PY_TARGET`，调用 `python3 -m build --wheel --no-isolation`；环境里没有 `build` 时回退到 `python3 setup.py bdist_wheel`。
2. `setup.py` 的 `build_py` 调用统一 Go 构建入口，按当前源码和 `package.json` 版本构建或验证目标二进制，再复制到 `rqdata_cli/bin/`，非 Windows 文件设置 `0o755`。
3. `setup.py` 的 `bdist_wheel.get_tag()` 强制返回 `py3-none-<平台标签>`，并设置 `Root-Is-Purelib: false`，wheel 标签不依赖宿主 Python/系统。

不经过封装脚本的等价命令：

```bash
RQDATA_PY_TARGET=linux-arm64 python3 -m build --wheel --no-isolation --outdir wheelhouse
```

### 二进制缓存

默认每次打包都调用 `go build`。全平台构建还会生成 `dist/build.json`，记录版本、源码摘要和五个二进制的 SHA-256。连续打包时可以显式复用同一批文件。

```bash
npm run pack:all
RQDATA_REUSE_BUILD=1 npm run publish:dry-run
RQDATA_REUSE_BUILD=1 python3 scripts/python/build-wheels.py --target all
```

复用时会核对版本、源码和目标文件摘要。校验失败会停止打包，取消该变量并重新执行全平台构建即可。切换 Go 工具链或编译环境后也应重新构建。该设置不影响 `native` 和带 `--out` 的单目标构建。

### 验证

检查每个 wheel 的平台标签与内置二进制：

```bash
python3 - <<'PY'
import glob, zipfile
for path in sorted(glob.glob("wheelhouse/*.whl")):
    with zipfile.ZipFile(path) as z:
        meta = next(n for n in z.namelist() if n.endswith(".dist-info/WHEEL"))
        tag = next(l for l in z.read(meta).decode().splitlines() if l.startswith("Tag: "))
        bins = [i for i in z.infolist() if "/bin/" in i.filename]
    print(path)
    print(f"  {tag}")
    for b in bins:
        print(f"  {b.filename} ({b.file_size} bytes)")
PY
```

每个 wheel 应只包含一个内置二进制（`rqdata` 或 Windows 的 `rqdata.exe`），标签应与[平台对照表](#平台对照表)一致。若出现多余条目，说明该 wheel 由旧构建流程产出，需重新构建后再发布。

在目标平台（或对应架构的容器）中安装验证：

```bash
pip install wheelhouse/rqdata_cli-1.0.5-py3-none-manylinux2014_aarch64.whl
rqdata --version
rqdata --help
```

### 发布

构建全部五个平台后，按 [PyPI 发布流程](docs/RELEASING.md#6-发布-pypi) 检查并上传。Python 分发仅提供 wheel。

## 验证单文件
```bash
# Linux/macOS
ldd rqdata  # 应显示 "not a dynamic executable"

# macOS
otool -L rqdata  # 应只显示系统库

# Windows
dumpbin /dependents rqdata.exe  # 应只显示系统 DLL
```

## 优势
- 真正的静态编译，无需任何外部依赖
- 单个可执行文件，跨平台分发
- 编译速度快，二进制体积小（~5-10MB）
- 原生支持并发和网络操作
