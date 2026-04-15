# curlmgr 产品需求文档（PRD + 技术方案）

## 1. 产品定位

### 1.1 核心定位

curlmgr（Curl Manager）是一个面向 CLI 工具场景的轻量级包管理器，目标是：

> 让通过 URL / curl / GitHub Release 获取的软件，具备包管理器级别的可管理性。

### 1.2 目标用户

**核心用户**
- DevOps / 后端开发
- CLI 工具重度用户
- Linux / macOS 用户
- 依赖 GitHub Release 分发工具的用户

**次要用户**
- 内部工具分发团队
- CI/CD 环境维护者
- 不希望使用 root 权限的用户

### 1.3 产品边界（不做什么）

- 不替代 apt / brew 等系统包管理器
- 不做系统级依赖管理
- 不处理 GUI 应用
- 不支持复杂编译安装流程（如 make install）

---

## 2. 核心问题与方案

| 问题 | 解决方案 |
|---|---|
| 安装混乱 | 统一目录结构 + 本地安装元数据 |
| 无法更新 | 版本管理 + update 机制 |
| 无法卸载 | 安装记录 + 文件追踪 |
| 来源不透明 | manifest + 安装日志 |
| curl\|bash 风险 | 默认禁脚本；显式脚本模式需 checksum、allow-domain 与确认 |

---

## 3. 版本规划与范围

## 3.1 V0.1（MVP）

**目标：跑通最小可用主链路**

必须完成：
- `install`（支持 URL + GitHub repo）
- `list`
- `info`
- `uninstall`
- `update <name>`
- 统一目录结构
- symlink 管理（`current` 与 `bin`）
- 本地存储（JSON）
- 基础安全（默认禁止脚本、来源展示、原子安装；显式脚本模式受限执行）

## 3.2 V0.2

- manifest registry
- `search`
- `doctor`
- `checksum` 强制策略（配置化）
- `update --all`
- `--dry-run`

## 3.3 V0.3

- 多版本管理（`install name@version` / `use`）
- `rollback`
- `export` / `import`
- 下载断点续传（可选）

---

## 4. 功能需求（详细）

## 4.1 install

### 4.1.1 命令

```bash
cm install <name>
cm install <owner/repo>
cm install <url>
```

示例：

```bash
cm install jq
cm install sharkdp/bat
cm install https://example.com/tool.tar.gz
```

### 4.1.2 输入解析规则

- `<name>`：按 `本地 manifest -> registry` 顺序解析
- `<owner/repo>`：按 GitHub Release 解析
- `<url>`：按直链下载处理
- 无法识别输入时，返回明确错误（包含建议用法）

### 4.1.3 安装流程

1. 解析输入
2. 获取/生成 manifest
3. 解析平台（OS/arch）
4. 下载到 cache
5. 校验（checksum 可用则执行）
6. 解包（若需要）
7. 提取二进制
8. 安装到版本目录 `apps/<name>/<version>/`
9. 切换 `apps/<name>/current` symlink
10. 创建/更新 `~/.curlmgr/bin/<name>` symlink
11. 写入安装记录与日志

### 4.1.4 验收标准

- 安装中断不影响现有可用版本
- 安装完成后可直接通过 `~/.curlmgr/bin` 执行
- 重复安装同版本行为可预期（跳过或覆盖，需明确提示）
- checksum 不匹配时安装失败且不切换 current

---

## 4.2 list / info

### 4.2.1 list

```bash
cm list
```

输出字段：
- `NAME`
- `VERSION`（current）
- `SOURCE`
- `STATUS`

### 4.2.2 info

```bash
cm info <name>
```

输出字段：
- Name
- Current Version
- Installed Versions
- Install Path
- Binary Path
- Source
- Installed At

### 4.2.3 验收标准

- 能区分 `installed / broken / missing` 等状态
- 断链或目录缺失时有明确诊断信息

---

## 4.3 update

### 4.3.1 命令

```bash
cm update <name>
# V0.2
cm update --all
```

### 4.3.2 更新逻辑

1. 检查最新版本
2. 比较当前版本
3. 下载并安装到新版本目录
4. 切换 current symlink
5. 记录更新日志

### 4.3.3 验收标准

- 无更新时明确提示
- 更新失败不破坏当前可用版本
- `--all` 模式下单包失败不影响其他包

---

## 4.4 uninstall

### 4.4.1 命令

```bash
cm uninstall <name>
cm uninstall <name> --purge
```

### 4.4.2 卸载行为

| 操作 | 默认 | --purge |
|---|---|---|
| 删除版本目录 | 是 | 是 |
| 删除 bin 链接 | 是 | 是 |
| 删除 manifest 缓存 | 是 | 是 |
| 删除包级配置/缓存 | 否 | 是 |

### 4.4.3 验收标准

- 卸载后 `list` 状态正确
- 仅操作 `~/.curlmgr` 管理范围，不误删系统文件

---

## 4.5 V0.2+ / V0.3 功能

- `cm doctor`：检查 PATH、symlink、manifest 与文件一致性
- `cm search <keyword>`：在 registry 检索
- `cm install <name>@<version>`：安装指定版本
- `cm use <name> <version>`：切换当前版本
- `cm rollback <name> <version>`：回退
- `cm export > lock.yaml` / `cm import lock.yaml`：环境迁移

---

## 5. 系统架构

## 5.1 目录结构

```text
~/.curlmgr/
  apps/
    jq/
      1.6/
      1.7/
      current -> 1.7
  bin/
    jq -> ../apps/jq/current/jq
  manifests/
    jq.yaml
  registry/
  cache/
  logs/
  state/
    packages.json
    operations.json
```

## 5.2 核心模块

1. **CLI 层**
   - 命令解析
   - 参数与输出格式

2. **Core Engine**
   - 安装器（下载、校验、解压、落盘、原子切换）
   - 版本管理（current、use、rollback）
   - 卸载器（清理与状态更新）

3. **Manifest 解析器**
   - YAML/JSON 解析
   - OS/arch 变量替换
   - 版本与 asset 选择策略

4. **下载模块**
   - HTTP
   - GitHub API / Release
   -（V0.3 可选）断点续传

5. **存储模块**
   - JSON（MVP）
   - SQLite（后续可演进）

---

## 6. Manifest 设计

## 6.1 基础示例（binary）

```yaml
name: jq
version: "1.7"

source:
  type: github_release
  repo: jqlang/jq

asset:
  pattern: jq-{os}-{arch}

install:
  type: binary
  bin: jq

checksum:
  sha256: "<optional>"
```

## 6.2 压缩包示例（archive）

```yaml
name: fd
version: "10.2.0"

source:
  type: github_release
  repo: sharkdp/fd

asset:
  pattern: fd-v{version}-{arch}-unknown-linux-gnu.tar.gz

install:
  type: archive
  extract: true
  binary_path: fd-v{version}/fd
  bin: fd

checksum:
  sha256: "<optional>"
```

---

## 7. 安全设计（必须）

- 默认禁止执行远端脚本内容，不支持隐式 `curl | bash`
- 显式脚本模式必须要求 checksum、allow-domain，并在未传 `--yes` 时要求交互确认
- 脚本模式为受管安装流程，不是系统级沙箱；只追踪 `~/.curlmgr` 范围内的新增/变更文件
- 临时目录解压与文件校验
- 原子安装（完整后再切换 current）
- 默认无 root 权限
- 显示下载来源
- 支持 dry-run（V0.2）

---

## 8. 非功能需求（NFR）

- 平台：macOS / Linux（x86_64, arm64）
- 权限：默认无 root
- 可靠性：异常中断不破坏已安装可用版本
- 可观测性：安装/更新/卸载日志落盘
- 可维护性：模块化，支持后续替换存储层

---

## 9. 技术选型

推荐语言：Go

理由：
- 单二进制发布
- 跨平台能力强
- CLI 生态成熟
- 性能与部署成本优

依赖建议：
- CLI：cobra
- 配置：viper
- HTTP：标准库
- 解压：`archive/tar`、`archive/zip`（或等价库）

存储：
- MVP：JSON
- 后续：SQLite

---

## 10. 竞品差异与优势

| 工具 | 典型问题 |
|---|---|
| brew | 偏重 |
| apt | 需要 root |
| asdf | 偏语言运行时 |
| nix | 学习成本高 |

curlmgr 的优势：
- 专注 curl / Release 分发场景
- 极简
- 无 root
- 快速安装
- GitHub Release 原生支持

---

## 11. 待决策项（立项即确认）

1. `install <name>` 的 registry 来源与优先级
2. GitHub API 限流与 token 缺失时策略
3. prerelease 是否默认参与版本选择
4. 资产 pattern 冲突时选择规则
5. uninstall 默认作用范围（current / all versions）

---

## 12. 一句话总结

curlmgr = 把“野生下载的软件”变成可管理、可更新、可审计的软件资产。

---

## 13. V0.1 开发任务拆解（可直接执行）

说明：优先级 P0 > P1 > P2；建议按序推进，确保主链路先通。

| ID | 模块 | 任务 | 优先级 | 依赖 | 验收标准 |
|---|---|---|---|---|---|
| T01 | CLI | 初始化命令骨架（install/list/info/update/uninstall） | P0 | 无 | `cm --help` 可见全部子命令；参数错误返回统一退出码 |
| T02 | 平台识别 | 实现 OS/arch 识别与标准化映射 | P0 | T01 | 能正确识别 macOS/Linux + x86_64/arm64 |
| T03 | 存储 | 建立 state 存储（packages.json / operations.json）读写 | P0 | T01 | 首次运行自动初始化；读写失败有明确报错 |
| T04 | 下载器 | 实现 URL 下载到 cache（含覆盖策略） | P0 | T01 | 可下载二进制/压缩包到 cache；失败时不产生脏状态 |
| T05 | GitHub 源 | 支持 owner/repo 获取 latest release 与资产选择 | P0 | T01,T02 | 可从 GitHub Release 解析资产并下载 |
| T06 | 解包安装 | 实现 binary 与 archive 两种安装流程 | P0 | T02,T04 | 能正确提取目标二进制并写入版本目录 |
| T07 | 原子切换 | 实现 `apps/<name>/current` 与 `bin/<name>` symlink 切换 | P0 | T06 | 安装中断不破坏已有 current；成功后命令可执行 |
| T08 | install 命令 | 打通 install 端到端（URL + GitHub） | P0 | T03,T05,T06,T07 | `cm install <url/repo>` 成功安装并写入 state + log |
| T09 | list/info | 实现列表与详情查询 | P1 | T03,T08 | `cm list`/`cm info <name>` 输出字段符合 PRD |
| T10 | uninstall | 实现默认卸载与 `--purge` | P1 | T03,T07,T08 | 卸载后链接清理正确，不误删管理范围外文件 |
| T11 | update | 实现 `update <name>`（复用 install 流程） | P1 | T08 | 有更新可切换，无更新有提示，失败不破坏 current |
| T12 | 安全约束 | 默认禁脚本、展示来源、checksum 可选校验；脚本模式需显式开启 | P1 | T08 | checksum 不匹配必失败；脚本模式必须要求 checksum 与 allow-domain |
| T13 | 日志与错误码 | 统一日志格式、错误码和用户提示 | P2 | T08,T09,T10,T11 | 错误文案包含原因+建议；退出码统一 |
| T14 | 测试 | 增加单元与集成测试（安装/更新/卸载主链路） | P1 | T08,T10,T11 | 核心命令有可重复自动化测试并稳定通过 |

### 13.1 建议里程碑

- **M1（主链路打通）**：T01~T08
- **M2（可用性完善）**：T09~T12
- **M3（工程化收尾）**：T13~T14

### 13.2 最小发布门槛（V0.1 Exit Criteria）

满足以下条件才发布 V0.1：

1. URL 与 GitHub 两种安装源都可用
2. install / list / info / uninstall / update 均可执行
3. 安装过程具备原子切换，不破坏已安装可用版本
4. 基础安全约束生效（默认禁脚本、来源可见、checksum 校验路径可用；显式脚本模式受限执行）
5. 核心集成测试通过
