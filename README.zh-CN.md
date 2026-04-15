# curlmgr

[English](README.md) | **简体中文**

curlmgr（Curl Manager）是一个轻量级 CLI 包管理器，用来把通过 URL、GitHub Release、本地 manifest 或显式安装脚本分发的命令行工具纳入可管理流程。

它处理的是“手动下载二进制”和“完整系统包管理器”之间的空白地带。curlmgr 为这些下载来的 CLI 工具提供统一安装目录、本地元数据、更新、卸载、来源展示、checksum 校验，以及比无追踪 `curl | bash` 更克制的脚本安装方式。

curlmgr 不打算替代 Homebrew、apt、dnf、pacman 或其他系统包管理器。它专注于用户态的独立 CLI 工具管理。

## 当前状态

当前版本：`V0.1`，MVP 阶段。

已实现命令：

| 命令 | 说明 |
|---|---|
| `cm install <name|owner/repo|url>` | 从本地 manifest、GitHub Release 或 URL 安装 |
| `cm list` | 列出已安装包 |
| `cm info <name>` | 查看包详情 |
| `cm update <name>` | 更新指定包 |
| `cm uninstall <name> [--purge]` | 卸载指定包 |

当前重点是跑通 install/update/uninstall 主链路。registry 搜索、多版本切换、rollback、export/import 等功能会在后续版本中推进。

## 适用场景

curlmgr 适合管理：

- 通过 GitHub Release 发布的单文件 CLI。
- `.tar.gz`、`.tgz`、`.zip` 格式的 CLI 归档。
- 通过直接下载 URL 分发的内部工具。
- 不希望使用 root 权限的用户态安装。
- 需要用 manifest 固定来源、版本、checksum 和二进制路径的工具。

不适合管理：

- 需要系统依赖解析的软件包。
- 复杂源码编译流程。
- GUI 应用。
- 系统服务。
- 需要真正沙箱隔离或特权系统修改的安装脚本。

## 环境要求

- 从源码构建需要 Go 1.22+。
- macOS 或 Linux。
- 建议把 `~/.curlmgr/bin` 加入 `PATH`。

支持的平台识别：

| 系统 | 架构 |
|---|---|
| `darwin` | `amd64`、`arm64` |
| `linux` | `amd64`、`arm64` |

## 安装 curlmgr

推荐从 GitHub Releases 下载预编译包。

发布包命名格式：

```text
curlmgr_<version>_<os>_<arch>.tar.gz
```

示例：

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
README.zh-CN.md
LICENSE
```

### 使用安装脚本

更推荐先下载脚本并审阅内容，再执行：

```bash
curl -fsSLO https://raw.githubusercontent.com/tianchangNorth/curlmgr/main/install.sh
sh install.sh
```

默认安装 latest release 到：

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

安装脚本会下载匹配当前平台的 release 包和 `checksums.txt`，校验 sha256 后安装 `cm`。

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

这种方式适合开发者；普通用户更推荐使用预编译包。

## 从源码构建

```bash
go mod tidy
go test ./...
go build -o cm ./cmd/cm
```

如果默认 Go cache 受限，可以使用临时 cache：

```bash
GOCACHE=/tmp/curlmgr-gocache go test ./...
GOCACHE=/tmp/curlmgr-gocache go build -o cm ./cmd/cm
```

## PATH 配置

curlmgr 会把安装后的工具链接到：

```text
~/.curlmgr/bin/
```

请把它加入 shell PATH。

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
| `--run-script` | 显式执行下载来的安装脚本 |
| `--allow-domain <domain>` | 脚本来源允许域名，可重复传入 |
| `--script-shell <shell>` | 脚本执行 shell，默认 `bash` |
| `--yes` | 跳过脚本执行前的交互确认 |

安装直链二进制：

```bash
cm install https://example.com/mytool
```

安装归档：

```bash
cm install https://example.com/mytool-darwin-arm64.tar.gz
```

带 checksum 安装：

```bash
cm install https://example.com/mytool --checksum 0123456789abcdef...
```

重复安装相同版本时，如果版本目录和 bin 链接都有效，curlmgr 会跳过重复安装：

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
- 脚本元数据
- 追踪 artifact 数量

### update

```bash
cm update <name>
```

更新逻辑：

- GitHub Release 来源会查询 latest release 并比较版本。
- URL 来源会重新下载，并使用时间戳作为版本。
- 脚本来源会复用已保存的脚本 URL、checksum、allow-list 和 shell。

`V0.1` 只支持单包更新。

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

脚本模式安装的包会根据记录清理 `created` artifact。curlmgr 不会删除 `modified` artifact，以避免误删脚本运行前已经存在的文件。

## Manifest

本地 manifest 存放在：

```text
~/.curlmgr/manifests/<name>.yaml
```

通过名称安装：

```bash
cm install jq
```

会读取：

```text
~/.curlmgr/manifests/jq.yaml
```

### URL Manifest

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

### GitHub Release Manifest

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

### Manifest 字段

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

`asset.pattern` 支持 glob：

```yaml
asset:
  pattern: "*linux-amd64*.tar.gz"
```

如果不是 glob，也会按大小写不敏感的包含匹配处理。

## 安装流程

一次普通安装大致会执行：

1. 解析输入。
2. 读取 manifest 或 GitHub Release 元数据。
3. 根据当前平台选择 asset。
4. 下载到 `~/.curlmgr/cache/<name>/<version>/`。
5. 如果配置了 checksum，则校验 sha256。
6. 必要时解压归档。
7. 根据 manifest 或启发式规则选择二进制。
8. 写入 `~/.curlmgr/apps/<name>/<version>/`。
9. 切换 `~/.curlmgr/apps/<name>/current`。
10. 创建或更新 `~/.curlmgr/bin/<name>`。
11. 写入 `packages.json` 和 `operations.json`。

提交阶段会尽量保持旧版本可用。相同完整版本的重复安装会被跳过。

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
| `bin/` | 用户 PATH 软链接 |
| `cache/` | 下载缓存 |
| `logs/` | 预留日志目录 |
| `state/` | 本地 JSON 状态 |
| `manifests/` | 本地 manifest |
| `registry/` | 预留 registry 目录 |

## 安全模型

curlmgr 会降低随手下载 CLI 的混乱和风险，但不提供系统级沙箱。

### 默认行为

- 默认不执行远端脚本。
- 不支持隐式 `curl | bash`。
- checksum 可选，但强烈建议 URL 和 manifest 安装都配置 checksum。
- 解压 `.zip`、`.tar.gz`、`.tgz` 时会阻止路径穿越。
- 安装目录限制在 `~/.curlmgr` 下。
- GitHub Release asset 会过滤常见 sidecar 文件，例如 `.sha256`、`.sig`、`.asc`。
- 下载默认使用 10 分钟超时和 512 MB 大小上限。

### 脚本模式

脚本模式必须显式开启：

```bash
cm install https://example.com/install.sh \
  --run-script \
  --checksum 0123456789abcdef... \
  --allow-domain example.com
```

未传 `--yes` 时，curlmgr 会展示来源、shell 和 sha256，然后要求确认。

跳过确认：

```bash
cm install https://example.com/install.sh \
  --run-script \
  --checksum 0123456789abcdef... \
  --allow-domain example.com \
  --yes
```

脚本执行环境：

| 环境变量 | 含义 |
|---|---|
| `HOME` | staging 目录下的临时 home |
| `PATH` | `~/.curlmgr/bin:/usr/bin:/bin` |
| `CURLMGR_ROOT` | curlmgr 根目录 |
| `CURLMGR_APP_DIR` | 当前 staging 目录 |
| `PREFIX` | 当前 staging 目录 |

注意：

- 脚本模式不是容器、VM 或 seccomp 沙箱。
- 脚本仍然以当前用户权限运行。
- curlmgr 会记录 `~/.curlmgr` 内新增和修改的文件。
- 卸载时只删除脚本创建的 artifact。
- 只建议对可信来源使用脚本模式，并固定 checksum。

## 更新策略

GitHub Release 来源：

- 查询 `https://api.github.com/repos/<owner>/<repo>/releases/latest`。
- 使用去掉前缀 `v` 的 `tag_name` 作为版本。
- 版本一致时提示已是最新。
- 有更新时复用安装流程。

URL 来源：

- 重新下载 URL。
- 使用时间戳作为版本。
- 适合内部工具或固定 URL 分发场景。

脚本来源：

- 复用保存的脚本 URL、checksum、allow-list 和 shell。
- 更新时使用非交互模式。

## 常见问题

### `cm install jq` 找不到 manifest

纯名称会通过本地 manifest 解析。请创建：

```text
~/.curlmgr/manifests/jq.yaml
```

或者直接从 GitHub repo 安装：

```bash
cm install jqlang/jq
```

### 无法选择 GitHub asset

可能原因：

- release 有多个 asset，但命名不包含当前 `os/arch`。
- 匹配到的是 checksum 或签名文件。
- 需要使用 manifest 的 `asset.pattern` 显式指定。

示例：

```yaml
asset:
  pattern: "*darwin-arm64*.tar.gz"
```

### 安装后找不到命令

检查 `~/.curlmgr/bin` 是否在 `PATH`：

```bash
echo "$PATH"
```

检查链接：

```bash
ls -l ~/.curlmgr/bin
```

查看包状态：

```bash
cm list
cm info <name>
```

### checksum mismatch

curlmgr 校验的是下载文件本身。请确认：

- checksum 是否完整。
- URL 是否仍指向同一个文件。
- GitHub Release asset 是否发生变化。
- 是否误用了归档内文件的 checksum。

### 脚本模式被拒绝

脚本模式要求：

- 输入必须是 URL。
- 必须传 `--run-script`。
- 必须传 `--checksum`。
- 至少传一个 `--allow-domain`。
- URL host 必须匹配允许域名或其子域名。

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

临时 Go cache：

```bash
GOCACHE=/tmp/curlmgr-gocache go test ./...
GOCACHE=/tmp/curlmgr-gocache go vet ./...
GOCACHE=/tmp/curlmgr-gocache go build -o /tmp/curlmgr-cm ./cmd/cm
```

覆盖率：

```bash
GOCACHE=/tmp/curlmgr-gocache go test -cover ./...
```

模块结构：

| 模块 | 说明 |
|---|---|
| `cmd/cm` | CLI 入口 |
| `internal/cli` | Cobra 命令、输出和退出码 |
| `internal/core` | install/list/info/update/uninstall 编排 |
| `internal/source` | 输入解析和 manifest 加载 |
| `internal/download` | GitHub Release 查询和下载 |
| `internal/archive` | zip、tar.gz 解包和二进制查找 |
| `internal/fsx` | 路径、目录和软链接 |
| `internal/security` | checksum 校验 |
| `internal/state` | JSON 状态存储 |
| `internal/logging` | 操作记录 |
| `internal/model` | 状态模型 |
| `internal/platform` | 平台识别 |

## 路线图

V0.2：

- manifest registry
- `search`
- `doctor`
- 可配置 checksum 策略
- `update --all`
- `--dry-run`

V0.3：

- 多版本管理
- `use`
- `rollback`
- `export` / `import`
- 断点续传

## 许可

curlmgr 使用 MIT License，详见 [LICENSE](LICENSE)。
