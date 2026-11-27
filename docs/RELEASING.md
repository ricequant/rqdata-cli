# 发布流程

本文以正式版本 `1.0.6` 为例。所有命令在项目根目录执行；将示例版本替换为本次实际版本。

## 发布渠道

| 渠道 | 产物 | 触发方式 |
| --- | --- | --- |
| GitHub Release | 五个平台的独立二进制 | 推送 `v*` tag，触发 Go 二进制发布工作流 |
| npm | `@ricequant2026/rqdata-cli` 主包和五个平台包 | 本地执行 `npm run publish:all` |
| PyPI | `rqdata-cli` 的五个平台 wheel | 本地执行 `python3 -m twine upload` |

三个渠道使用同一份发布提交和版本。GitHub Release 由 tag 触发，工作流仅构建和上传 Go 二进制；npm 和 PyPI 由维护者手工发布。

## 1. 准备环境

- Go 1.21+、Node.js 18+ 和 npm。
- Python 3.8+；推荐使用虚拟环境安装 Python 构建和上传工具。
- GitHub 仓库的推送、打 tag 和创建 Release 权限。
- npm 账号具有 `@ricequant2026` 下主包及五个平台包的发布权限。
- PyPI 账号具有 `rqdata-cli` 的上传权限，并已准备 API token。

```bash
python3 -m venv .venv
source .venv/bin/activate
python3 -m pip install --upgrade build 'setuptools>=65.6' 'wheel>=0.37' twine

npm login
npm whoami
```

Twine 上传时按提示使用 API token；认证方式参见 [Python Packaging 发布指南](https://packaging.python.org/en/latest/tutorials/packaging-projects/#uploading-the-distribution-archives)。

## 2. 更新版本与更新日志

先确认工作区中的改动均属于本次发布：

```bash
git status --short
export RELEASE_VERSION=1.0.6
unset VERSION
```

`package.json` 是包版本来源，需要同时更新 `version` 和五项 `optionalDependencies`。以下命令只修改该文件，不创建提交或 tag：

```bash
node <<'JS'
const fs = require('node:fs');
const pkg = JSON.parse(fs.readFileSync('package.json', 'utf8'));
const version = process.env.RELEASE_VERSION;
if (!/^\d+\.\d+\.\d+$/.test(version || '')) {
  throw new Error('RELEASE_VERSION must be a stable version such as 1.0.6');
}
pkg.version = version;
for (const name of Object.keys(pkg.optionalDependencies)) {
  if (name.startsWith('@ricequant2026/rqdata-cli-')) {
    pkg.optionalDependencies[name] = version;
  }
}
fs.writeFileSync('package.json', JSON.stringify(pkg, null, 2) + '\n');
JS
```

在 `CHANGELOG.md` 添加对应版本、发布日期和变更摘要。生成的 `npm/` 平台包由构建脚本更新，无需手动编辑；wheel 版本和内置二进制版本也由 `package.json` 派生。

## 3. 构建与发布前验证

```bash
export GOCACHE="$PWD/.cache/go-build"
go test ./...
./build.sh
./rqdata --version

# 构建全部平台包及 npm tarball
npm run pack:all
npm run link:platform
node bin/rqdata.js --version

# 检查六个 npm 包的发布内容；该命令会再次构建，但不会上传
npm run publish:dry-run

# 清理旧 wheel，构建本次全部五个平台
python3 scripts/python/build-wheels.py --target all --clean
python3 -m twine check wheelhouse/*.whl
```

核对以下结果：

- 本机二进制和 npm 启动器均输出本次版本。
- `dist/` 包含 [平台清单](../scripts/build/targets.json) 中的五个二进制。
- npm 主包版本、五个平台包版本和主包的五项平台依赖版本一致。平台 tarball 位于各自 `npm/rqdata-cli-<平台>/` 目录，主包 tarball 位于项目根目录。
- `wheelhouse/` 仅包含本次版本的五个 wheel。按 [wheel 验证步骤](../BUILD.md#验证) 检查平台标签、每包一个二进制，并在对应目标平台安装运行验证。本机测试只能验证本机架构。
- `twine check` 检查分发元数据和说明文档；它不验证内置二进制能否运行。

`publish:dry-run` 默认使用 `next` 标签；如需按正式标签预演，执行 `NPM_TAG=latest NPM_DRY_RUN=1 node scripts/npm/publish-all.js`。dry-run 仅预演，不保证账号拥有实际上传权限。npm 的 dry-run 行为见 [npm publish 文档](https://docs.npmjs.com/cli/v11/commands/npm-publish/#dry-run)。

将版本、更新日志和本次代码变更提交并合入发布分支；后续步骤均基于这个提交。当前发布脚本会重新构建，发布期间保持源码和 `package.json` 不变。

## 4. 发布 GitHub Release

在发布提交上确认工作区干净，核对 `package.json` 与 `RELEASE_VERSION` 一致，再打 tag：

```bash
git status --short
node -p 'require("./package.json").version'
printf '%s\n' "$RELEASE_VERSION"
git tag -a "v${RELEASE_VERSION}" -m "Release v${RELEASE_VERSION}"
git push origin "v${RELEASE_VERSION}"
```

推送后在 GitHub Actions 查看 **Release** 工作流（[配置文件](../.github/workflows/release.yml)）。它调用 `scripts/build_all.sh` 构建五个平台，并将以下二进制上传到对应 tag 的 GitHub Release：

- `rqdata-linux-amd64`
- `rqdata-linux-arm64`
- `rqdata-macos-amd64`
- `rqdata-macos-arm64`
- `rqdata-windows-amd64.exe`

二进制版本使用 tag 去掉 `v` 前缀后的值。工作流已声明创建 Release 所需的 `contents: write` 权限，且仅上传上面五个文件；npm 包和 Python wheel 按后续章节手工发布。

完成后核对 Release 附件，在页面补充 `CHANGELOG.md` 中本次版本的发行说明；下载本机平台的附件，赋予执行权限后运行 `--version` 和 `--help`，确认上传文件正确。编辑发行说明可参考 [GitHub Release 管理说明](https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository)。

## 5. 发布 npm

```bash
npm whoami
npm run publish:all
```

脚本先重新构建，再依次发布五个平台包，最后发布主包；所有包使用 `--access public --tag latest`。平台包全部上传成功后才会发布主包。

发布后检查主包版本、依赖和默认标签：

```bash
npm view "@ricequant2026/rqdata-cli@${RELEASE_VERSION}" version optionalDependencies
npm view @ricequant2026/rqdata-cli dist-tags
npx --yes --package="@ricequant2026/rqdata-cli@${RELEASE_VERSION}" rqdata --version
```

## 6. 发布 PyPI

只上传第 3 步验证过的五个 wheel：

```bash
python3 -m twine upload wheelhouse/*.whl
```

本项目采用 wheel 分发，正式发布时不上传 sdist，以便用户直接安装预编译二进制。上传完成后确认 PyPI 的本次版本包含五个平台文件。

在新的终端和临时虚拟环境中验证远端安装，避免使用源码目录或本地已安装包：

```bash
# 将版本替换为本次实际版本
python3 -m venv /tmp/rqdata-release-check-1.0.6
source /tmp/rqdata-release-check-1.0.6/bin/activate
python3 -m pip install --no-cache-dir 'rqdata-cli==1.0.6'
rqdata --version
rqdata --help
```

## 预发布测试

npm 预发布使用如 `1.0.6-rc.1` 的版本，同样手动更新主包和五项平台依赖版本；第 2 步的版本更新代码仅接受正式版本。然后运行：

```bash
npm run publish:dry-run
npm run publish:next
npx --yes --package=@ricequant2026/rqdata-cli@next rqdata --version
```

`publish:next` 会真实上传六个包，并更新各自的 `next` 标签。正式发布时更新为正式版本并重新执行正式流程。标签含义见 [npm publish 的 tag 说明](https://docs.npmjs.com/cli/v11/commands/npm-publish/#tag)。

Python 可先上传到 TestPyPI 验证上传链路：

```bash
python3 -m twine upload --repository testpypi wheelhouse/*.whl
```

TestPyPI 使用独立账号和 token；该命令不会上传到正式 PyPI，验证后仍需执行第 6 步。参见 [TestPyPI 指南](https://packaging.python.org/en/latest/guides/using-testpypi/)。

npm 或 TestPyPI 测试不需要推送 tag。如需同时发布 GitHub 预发布版本，推送如 `v1.0.6-rc.1` 的 tag；工作流会将包含 `-` 的 tag 标记为预发布版本。

## 发布中断与修复

- **GitHub Release 工作流失败**：修复权限或环境问题后，可在 Actions 中重新运行同一 tag 的失败任务，工作流会更新对应 Release 的附件。若需要修改代码，则提交修复并使用新版本、新 tag。
- **npm 部分平台包成功、后续失败**：脚本遇错即停，直接重跑会因已有版本而失败。保持原发布提交和版本，确认 registry 中已经成功的包，只补发失败或尚未上传的平台包，最后发布主包。例如缺少 Linux arm64 包时，在项目根目录执行 `npm publish ./npm/rqdata-cli-linux-arm64 --access public --tag latest`；其余平台齐全后执行 `npm publish --access public --tag latest`。预发布补发时使用 `--tag next`。npm 已发布的包名与版本组合不能再次使用，见 [npm 发布规则](https://docs.npmjs.com/cli/v11/commands/npm-publish/#description)。
- **PyPI 部分 wheel 成功**：核对已上传文件后，只上传缺失的 wheel，例如 `python3 -m twine upload wheelhouse/<缺失的完整文件名>.whl`。
- **已发布内容需要修复**：更新版本，重新构建并发布三个渠道；不要让同一个版本在不同渠道对应不同源码。
