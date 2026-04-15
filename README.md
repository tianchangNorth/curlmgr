# curlmgr

curlmgr（Curl Manager）是一个轻量级 CLI 包管理器，用来把通过 URL、GitHub Release 或本地 manifest 下载的命令行工具纳入可管理流程。

它解决的是这类问题：工具散落在各处、不知道来自哪里、无法可靠更新、卸载时不知道该删什么、`curl | bash` 风险不可控。

curlmgr 的目标不是替代 Homebrew、apt、dnf 或 pacman，而是给“直接下载来的 CLI 工具”补上包管理器该有的最小能力：

- 统一安装目录
- 统一 `bin` 软链接
- 本地状态记录
- 更新与卸载
- 来源可追踪
- checksum 校验
- 默认不执行远端脚本
- 显式受限的脚本安装模式

详细产品规划见 [prd.md](prd.md)。

## 当前状态

当前版本：`V0.1`，MVP 阶段。

已实现命令：

| 命令 | 说明 |
|---|---|
| `cm install <name|owner/repo|url>` | 安装本地 manifest、GitHub Release 或 URL 工具 |
| `cm list` | 列出已安装包 |
| `cm info <name>` | 查看包详情 |
| `cm update <name>` | 更新指定包 |
| `cm uninstall <name> [--purge]` | 卸载指定包 |

当前重点是跑通主链路，不包含 registry 搜索、多版本切换、rollback、export/import 等 V0.2/V0.3 功能。

## 适用场景

curlmgr 适合管理这类工具：

- GitHub Release 发布的单文件 CLI
- GitHub Release 发布的 `.tar.gz`、`.tgz`、`.zip` 归档
- 内部系统通过 URL 分发的 CLI 二进制
- 需要保存在用户目录、不希望使用 root 权限安装的工具
- 需要用 manifest 固定来源、版本、checksum 和二进制路径的工具

不适合管理：

- 需要系统依赖解析的软件包
- 需要复杂编译流程的软件
- GUI 应用
- 系统服务
- 需要真正沙箱隔离的安装脚本

## 环境要求

- Go 1.22+
- macOS 或 Linux
- `~/.curlmgr/bin` 建议加入 `PATH`

支持平台识别：

| 系统 | 架构 |
|---|---|
| `darwin` | `amd64`、`arm64` |
| `linux` | `amd64`、`arm64` |

## 安装 curlmgr

推荐从 GitHub Releases 下载预编译包。发布包命名格式：

```text
curlmgr_<version>_<os>_<arch>.tar.gz
```

例如：

```text
curlmgr_0.1.0_darwin_arm64.tar.gz
curlmgr_0.1.0_darwin_amd64.tar.gz
curlmgr_0.1.0_linux_arm64.tar.gz
curlmgr_0.1.0_linux_amd64.tar.gz
checksums.txt
```

每个压缩包内包含：

```text
cm
README.md
LICENSE
```

### 使用安装脚本

更推荐先下载脚本再执行，方便你先审阅内容：

```bash
curl -fsSLO https://raw.githubusercontent.com/tianchangNorth/curlmgr/main/install.sh
sh install.sh
```

默认会安装 latest release 到：

```text
~/.local/bin/cm
```

指定版本：

```bash
CURLMGR_VERSION=v0.1.0 sh install.sh
```

指定安装目录：

```bash
CURLMGR_INSTALL_DIR="$HOME/bin" sh install.sh
```

安装脚本会下载对应平台的 release 包和 `checksums.txt`，校验 sha256 后再安装 `cm`。

### 手动安装

以 macOS arm64 为例：

```bash
version="0.1.0"
asset="curlmgr_${version}_darwin_arm64.tar.gz"

curl -fsSLO "https://github.com/tianchangNorth/curlmgr/releases/download/v${version}/${asset}"
curl -fsSLO "https://github.com/tianchangNorth/curlmgr/releases/download/v${version}/checksums.txt"
grep "  ${asset}$" checksums.txt
shasum -a 256 "${asset}"
tar -xzf "${asset}"
install -m 0755 "curlmgr_${version}_darwin_arm64/cm" "$HOME/.local/bin/cm"
```

Linux 用户可把 `darwin_arm64` 替换为 `linux_amd64` 或 `linux_arm64`，并使用 `sha256sum` 校验。

### 使用 go install

如果你已经有 Go 环境，也可以从源码安装：

```bash
go install github.com/tianchangNorth/curlmgr/cmd/cm@latest
```

这种方式适合开发者；普通用户更推荐使用 GitHub Releases 的预编译包。

## 构建

```bash
go mod tidy
go test ./...
go build -o cm ./cmd/cm
```

如果你的 Go cache 因沙箱或权限受限无法写入，可以临时指定 cache：

```bash
GOCACHE=/tmp/curlmgr-gocache go test ./...
GOCACHE=/tmp/curlmgr-gocache go build -o cm ./cmd/cm
```

## PATH 配置

curlmgr 会把可执行入口链接到：

```text
~/.curlmgr/bin/
```

建议把它加入 shell 配置。

zsh：

```bash
echo 'export PATH="$HOME/.curlmgr/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

bash：

```bash
echo 'export PATH="$HOME/.curlmgr/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

## 快速开始

查看帮助：

```bash
./cm --help
```

通过 GitHub Release 安装：

```bash
./cm install jqlang/jq
```

查看已安装列表：

```bash
./cm list
```

查看包详情：

```bash
./cm info jq
```

更新：

```bash
./cm update jq
```

卸载：

```bash
./cm uninstall jq
```

连缓存和本地 manifest 一起清理：

```bash
./cm uninstall jq --purge
```

## 命令说明

### install

```bash
cm install <name|owner/repo|url> [flags]
```

输入解析规则：

| 输入形式 | 示例 | 解析方式 |
|---|---|---|
| `<name>` | `jq` | 读取 `~/.curlmgr/manifests/jq.yaml` |
| `<owner/repo>` | `jqlang/jq` | 查询 GitHub latest release |
| `<url>` | `https://example.com/tool.tar.gz` | 直接下载 |

常用参数：

| 参数 | 说明 |
|---|---|
| `--checksum <sha256>` | 指定下载文件的 sha256 |
| `--run-script` | 显式执行远端脚本安装模式 |
| `--allow-domain <domain>` | 脚本模式允许的来源域名，可多次传入 |
| `--script-shell <shell>` | 脚本执行 shell，默认 `bash` |
| `--yes` | 跳过脚本执行前的交互确认 |

直链二进制安装：

```bash
cm install https://example.com/mytool
```

直链归档安装：

```bash
cm install https://example.com/mytool-darwin-arm64.tar.gz
```

带 checksum：

```bash
cm install https://example.com/mytool --checksum 0123456789abcdef...
```

重复安装相同版本时，如果版本目录和 bin 链接都仍然有效，curlmgr 会跳过重复安装并提示：

```text
Already installed <name>@<version>
```

### list

```bash
cm list
```

输出字段：

| 字段 | 说明 |
|---|---|
| `NAME` | 包名 |
| `VERSION` | 当前版本 |
| `SOURCE` | 来源 repo、URL 或 source type |
| `STATUS` | 安装状态 |

常见状态：

| 状态 | 说明 |
|---|---|
| `installed` | 版本目录和 bin 链接存在 |
| `broken` | 版本目录存在，但 bin 链接缺失或不可用 |
| `missing` | 当前版本目录缺失 |
| `installed(managed-script)` | 通过受管脚本模式安装 |

### info

```bash
cm info <name>
```

输出内容包括：

- 包名
- 当前版本
- 已安装版本列表
- 安装路径
- bin 路径
- 来源
- 安装时间
- 安装类型
- 脚本安装元数据
- 追踪 artifact 数量

### update

```bash
cm update <name>
```

更新逻辑：

- GitHub Release 来源会查询 latest release，并和当前版本比较。
- URL 来源会重新下载安装，版本使用时间戳。
- 脚本来源会复用保存的脚本 URL、checksum、allow-domain 和 shell。

当前 `V0.1` 只支持单包更新，不支持 `update --all`。

### uninstall

```bash
cm uninstall <name>
cm uninstall <name> --purge
```

默认卸载会删除：

- `~/.curlmgr/apps/<name>/`
- `~/.curlmgr/bin/<name>`
- 本地状态记录

`--purge` 额外删除：

- `~/.curlmgr/cache/<name>/`
- `~/.curlmgr/manifests/<name>.yaml`

脚本模式安装的包会根据记录清理 `created` artifact。对于 `modified` artifact，curlmgr 不会删除原文件，避免误删用户已有内容。

## Manifest

本地 manifest 存放在：

```text
~/.curlmgr/manifests/<name>.yaml
```

通过 manifest 安装：

```bash
cm install jq
```

会读取：

```text
~/.curlmgr/manifests/jq.yaml
```

### URL manifest 示例

```yaml
name: mytool
version: 1.0.0

source:
  type: url
  url: https://example.com/releases/mytool-darwin-arm64.tar.gz

install:
  binary_path: bin/mytool

checksum:
  sha256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
```

### GitHub Release manifest 示例

```yaml
name: fd
version: 10.2.0

source:
  type: github_release
  repo: sharkdp/fd

asset:
  pattern: "*darwin-arm64*.tar.gz"

install:
  binary_path: fd

checksum:
  sha256: "<optional>"
```

### 字段说明

| 字段 | 必填 | 说明 |
|---|---|---|
| `name` | 是 | 包名，也是默认 bin 链接名称 |
| `version` | 否 | 安装版本；为空时使用时间戳 |
| `source.type` | 是 | `url` 或 `github_release` |
| `source.url` | URL source 必填 | 下载 URL |
| `source.repo` | GitHub source 必填 | `owner/repo` |
| `asset.pattern` | 否 | GitHub Release asset 过滤模式 |
| `install.bin` | 否 | 期望的二进制文件名 |
| `install.binary_path` | 否 | 归档内的二进制相对路径 |
| `checksum.sha256` | 否 | 下载文件 sha256 |

`asset.pattern` 支持 glob，例如：

```yaml
asset:
  pattern: "*linux-amd64*.tar.gz"
```

如果不是 glob，也会按大小写不敏感的包含匹配处理。

## 安装流程

一次普通安装大致会执行：

1. 解析输入类型。
2. 读取 manifest 或 GitHub Release 信息。
3. 根据当前平台选择 asset。
4. 下载到 `~/.curlmgr/cache/<name>/<version>/`。
5. 如果提供 checksum，则校验 sha256。
6. 如果是归档，则解压到 staging 目录。
7. 根据 manifest 或启发式规则找到二进制。
8. 写入 `~/.curlmgr/apps/<name>/<version>/`。
9. 切换 `~/.curlmgr/apps/<name>/current`。
10. 创建或更新 `~/.curlmgr/bin/<name>`。
11. 写入 `packages.json` 和 `operations.json`。

安装提交阶段会尽量保持现有版本可用。重复安装同版本时，如果现有安装完整，会直接跳过。

## 本地数据目录

运行时根目录：

```text
~/.curlmgr/
```

目录结构：

```text
~/.curlmgr/
  apps/
    jq/
      1.7.1/
      current -> 1.7.1
  bin/
    jq -> ../apps/jq/current/jq
  cache/
    jq/
      1.7.1/
  logs/
  state/
    packages.json
    operations.json
  manifests/
    jq.yaml
  registry/
```

目录说明：

| 目录 | 说明 |
|---|---|
| `apps/` | 已安装版本目录 |
| `bin/` | 用户 PATH 入口软链接 |
| `cache/` | 下载缓存 |
| `logs/` | 预留日志目录 |
| `state/` | 本地状态 JSON |
| `manifests/` | 本地 manifest |
| `registry/` | V0.2 registry 预留目录 |

## 安全模型

curlmgr 的安全目标是降低“随手下载工具”的混乱和风险，不承诺提供系统级沙箱。

### 默认行为

- 默认不执行远端脚本。
- 不支持隐式 `curl | bash`。
- checksum 可选，但强烈建议为 URL 和 manifest 安装配置 checksum。
- 解压 `.zip`、`.tar.gz`、`.tgz` 时会阻止路径穿越。
- 安装目录限制在 `~/.curlmgr` 下。
- GitHub Release asset 会过滤常见 sidecar 文件，例如 `.sha256`、`.sig`、`.asc`。
- 下载默认使用 10 分钟超时和 512MB 大小上限。

### 脚本模式

脚本模式必须显式开启：

```bash
cm install https://example.com/install.sh \
  --run-script \
  --checksum 0123456789abcdef... \
  --allow-domain example.com
```

未传 `--yes` 时，执行前会展示：

- 脚本来源
- 使用的 shell
- sha256

然后要求确认。

跳过确认：

```bash
cm install https://example.com/install.sh \
  --run-script \
  --checksum 0123456789abcdef... \
  --allow-domain example.com \
  --yes
```

脚本执行时会设置：

| 环境变量 | 含义 |
|---|---|
| `HOME` | staging 目录下的临时 home |
| `PATH` | `~/.curlmgr/bin:/usr/bin:/bin` |
| `CURLMGR_ROOT` | curlmgr 根目录 |
| `CURLMGR_APP_DIR` | 当前安装 staging 目录 |
| `PREFIX` | 当前安装 staging 目录 |

注意：

- 脚本模式不是容器、VM 或 seccomp 级沙箱。
- 脚本仍然运行在当前用户权限下。
- curlmgr 会记录 `~/.curlmgr` 范围内的新增和变更文件。
- 卸载时只自动删除脚本创建的 artifact，不删除已存在后被修改的文件。
- 建议只对可信来源使用脚本模式，并始终固定 checksum。

## 更新策略

GitHub Release 来源：

- 查询 `https://api.github.com/repos/<owner>/<repo>/releases/latest`
- 使用 `tag_name` 去掉前缀 `v` 作为版本
- 如果版本相同，提示已经最新
- 如果版本不同，复用安装流程

URL 来源：

- 重新下载 URL
- 使用时间戳作为版本
- 适合内部工具或固定 URL 分发场景

脚本来源：

- 复用首次安装保存的脚本 URL、checksum、allow-domain 和 shell
- 以 `--yes` 模式执行更新

## 常见问题

### `cm install jq` 提示找不到 manifest

`jq` 这种纯名称输入会读取本地 manifest。请创建：

```text
~/.curlmgr/manifests/jq.yaml
```

或者直接使用 GitHub repo：

```bash
cm install jqlang/jq
```

### GitHub asset 无法选择

可能原因：

- release 有多个平台资产，但命名不包含当前 `os/arch`
- asset 是 checksums 或签名文件
- 需要使用 manifest 的 `asset.pattern` 精确指定

建议写 manifest：

```yaml
asset:
  pattern: "*darwin-arm64*.tar.gz"
```

### 安装后命令找不到

确认 `~/.curlmgr/bin` 是否在 `PATH`：

```bash
echo "$PATH"
```

确认链接是否存在：

```bash
ls -l ~/.curlmgr/bin
```

查看包状态：

```bash
cm list
cm info <name>
```

### checksum mismatch

表示下载文件的实际 sha256 和指定值不同。请确认：

- checksum 是否复制完整
- 下载 URL 是否指向同一个文件
- release asset 是否发生变化
- 是否误把归档内文件 checksum 用到了归档本身

curlmgr 校验的是下载文件本身。

### 脚本模式被拒绝

脚本模式必须满足：

- 输入必须是 URL
- 必须传 `--run-script`
- 必须传 `--checksum`
- 必须至少传一个 `--allow-domain`
- URL host 必须匹配 allow-domain 或其子域名

示例：

```bash
cm install https://downloads.example.com/install.sh \
  --run-script \
  --checksum 0123456789abcdef... \
  --allow-domain example.com
```

## 开发

常用命令：

```bash
go test ./...
go vet ./...
go build -o cm ./cmd/cm
```

带临时 Go cache：

```bash
GOCACHE=/tmp/curlmgr-gocache go test ./...
GOCACHE=/tmp/curlmgr-gocache go vet ./...
GOCACHE=/tmp/curlmgr-gocache go build -o /tmp/curlmgr-cm ./cmd/cm
```

查看测试覆盖率：

```bash
GOCACHE=/tmp/curlmgr-gocache go test -cover ./...
```

发布新版本：

```bash
git tag v0.1.0
git push origin v0.1.0
```

推送 `v*` tag 后，GitHub Actions 会自动构建以下 release assets：

- `curlmgr_<version>_darwin_amd64.tar.gz`
- `curlmgr_<version>_darwin_arm64.tar.gz`
- `curlmgr_<version>_linux_amd64.tar.gz`
- `curlmgr_<version>_linux_arm64.tar.gz`
- `checksums.txt`

当前模块拆分：

| 模块 | 说明 |
|---|---|
| `cmd/cm` | CLI 入口 |
| `internal/cli` | Cobra 命令、输出、退出码 |
| `internal/core` | install/list/info/update/uninstall 编排 |
| `internal/source` | 输入解析和 manifest 加载 |
| `internal/download` | GitHub Release 查询和文件下载 |
| `internal/archive` | zip、tar.gz 解包和二进制查找 |
| `internal/fsx` | 路径、目录、软链接工具 |
| `internal/security` | checksum 校验 |
| `internal/state` | JSON 状态读写 |
| `internal/logging` | 操作记录 |
| `internal/model` | 状态模型 |
| `internal/platform` | 平台识别 |

## 路线图

V0.2 计划：

- manifest registry
- `search`
- `doctor`
- checksum 强制策略
- `update --all`
- `--dry-run`

V0.3 计划：

- 多版本管理
- `use`
- `rollback`
- `export` / `import`
- 下载断点续传

## 许可

本项目使用 MIT License，详见 [LICENSE](LICENSE)。
