# gh-dash-desktop

[English](README.md) | **简体中文** | [日本語](README.ja.md) | [한국어](README.ko.md)

一款原生桌面仪表盘，用于追踪你的 GitHub 活动、Pull Request、Issue、Projects v2 卡片以及仓库贡献者排名 —— 基于 [Wails v2](https://wails.io) 构建（Go 后端 + React/TypeScript 前端）。

`gh-dash-desktop` 复用 [gh-dash](https://github.com/dlvhdr/gh-dash) 的 `config.yml` 配置，通过 GitHub CLI（`gh`）完成认证，所有同步数据都保存在本地 SQLite 数据库中。除了使用你自己的 `gh` token 访问 GitHub API 之外，不会向任何地方上传数据。

---

## 目录

- [界面与功能](#界面与功能)
- [技术栈](#技术栈)
- [环境要求](#环境要求)
- [快速开始](#快速开始)
- [认证与 Token 权限](#认证与-token-权限)
- [配置文件](#配置文件)
- [管理追踪仓库](#管理追踪仓库)
- [同步机制](#同步机制)
- [贡献者排名与 ASF 身份](#贡献者排名与-asf-身份)
- [本地数据存储](#本地数据存储)
- [项目结构](#项目结构)
- [后端接口（Wails 绑定）](#后端接口wails-绑定)
- [构建与测试](#构建与测试)
- [常见问题](#常见问题)
- [本次更新内容](#本次更新内容)

---

## 界面与功能

### 侧边栏

- 「全部仓库（总览）」入口以及已启用的追踪仓库列表，每个仓库显示未关闭 PR / Issue 数量和颜色标签。
- 实时同步进度条、上次同步时间、**立即同步** 按钮以及 **仓库管理** 入口。

### 年度活动热力图

- GitHub 风格的年度贡献热力图，可按所选仓库（或全部启用仓库）查看。
- 三种维度：**全部**、**提交（Commits）**、**PR 与 Issue**。
- 悬停某一天显示当天活动数量和最后一次活动时间；点击某一天打开当日记录。

### 当日记录

- 按仓库分组展示所选日期的活动明细，包括首次/最后活动时间与总数量。
- 覆盖当前登录用户的提交、Pull Request、Issue 与评审（Review）。
- 提供最近活跃日期的快捷列表。

### 任务跟踪

- 展示当前用户创建的 PR 和 Issue，数据来源包括用户维度查询以及 `config.yml` 中 `prSections` / `issuesSections` 的搜索过滤条件。
- 显示状态、是否草稿、作者、评审结论、CI 状态、标签、增删行数以及条目所属的配置分区。
- 当 token 拥有 `read:project` 权限时，同步 GitHub **Projects v2** 卡片（项目名称、状态、优先级、迭代）。
- 支持一键在系统浏览器中打开条目，以及复制到剪贴板。

### 贡献者排名

- 每个仓库的**完整**贡献者列表，通过 GitHub REST contributors API 分页拉取（不受前 100 名截断限制），并包含匿名贡献者。
- 排名**按仓库独立计算**：选择「全部仓库」时，每个仓库分别展示各自的排名，贡献次数不会跨仓库合并。
- 按贡献次数降序排列，贡献次数相同者并列排名（标准竞争排名）。
- 每个仓库都会显示当前登录用户自己的排名（「我的排名 #N」）。
- 点击贡献者可打开其 GitHub 主页。

### Apache 身份标识（ASF）

- 对 `apache/*` 仓库的贡献者，会对照 Apache Whimsy 公开 LDAP 目录数据识别身份：
  - 项目 PMC 的 owner/member → **Admin** 徽标
  - 项目 member（Committer）→ **Committer** 徽标
  - 其他贡献者 → 正常显示，不显示徽标
- 身份解析综合多路信号：GitHub assignable users、个人资料/提交邮箱（`@apache.org`）、Whimsy 资料中的主页链接，以及姓名/登录名匹配规则。
- 身份结果按仓库缓存 7 天；ASF 目录数据缓存 6 小时。

### 仓库管理

- 新增仓库（支持 `owner/repo` 或完整 `https://github.com/owner/repo` 链接）。
- 启用 / 停用仓库，不删除历史数据。
- 移除仓库（历史记录仍保留在数据库中）。
- 通过界面添加的仓库保存在 SQLite 中，在下一次同步时生效。

---

## 技术栈

| 层次 | 技术 |
| --- | --- |
| 桌面外壳 | Wails v2.17.4 |
| 后端 | Go 1.26、`modernc.org/sqlite`（纯 Go SQLite）、`gopkg.in/yaml.v3` |
| 前端 | React 19、TypeScript 5、Vite 7、Tailwind CSS 4、lucide-react |
| 数据来源 | GitHub GraphQL API v4、GitHub REST API v3、Apache Whimsy 公开 LDAP JSON |
| 本地存储 | SQLite（WAL 模式） |
| 认证方式 | GitHub CLI（`gh auth status` / `gh auth token`） |

---

## 环境要求

- **操作系统**：主要面向 Windows 10/11（需要 WebView2 运行时）。Wails 同样支持 macOS 与 Linux，但默认配置路径面向 Windows。
- **Go**：1.26 及以上（`go.mod` 声明 `go 1.26.0`）。
- **Node.js**：18+（建议 20+）及 npm，用于构建前端。
- **Wails CLI**：v2.x
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
  确保 `$(go env GOPATH)/bin`（或 `%USERPROFILE%\go\bin`）已加入 `PATH`。
- **GitHub CLI**：已安装 `gh` 并完成登录。

---

## 快速开始

```bash
git clone https://github.com/dan-cun/github_hub.git
cd gh-dash-desktop

# 1. 安装前端依赖
cd frontend && npm install && cd ..

# 2. 开发模式运行（热重载）
wails dev

# 3. 构建生产可执行文件
cd frontend && npm run build && cd ..
wails build
# 输出：build/bin/gh-dash-desktop.exe（Windows）
```

首次启动时，程序会加载 `config.yml`（如果存在），把配置中的仓库写入本地数据库；如果此前从未同步过，会自动开始一次同步。

---

## 认证与 Token 权限

认证完全交由 GitHub CLI 处理。Go 后端通过 `gh auth token` 读取 token，**不会**将其发送到前端，也不会写入日志。

```bash
gh auth login
gh auth status
```

建议权限：

| Scope | 用途 |
| --- | --- |
| `repo`（仅公开仓库时可用 `public_repo`） | 读取仓库、PR、Issue、提交与贡献者 |
| `read:org` | 读取组织成员信息 |
| `read:project` | 同步 GitHub Projects v2 卡片（可选） |

如需补充 Projects v2 权限：

```bash
gh auth refresh -s read:project
```

缺少 `read:project` 时程序仍可正常使用：Projects v2 同步会被跳过，并在界面显示提示横幅。

---

## 配置文件

`gh-dash-desktop` 复用 `gh-dash` 的 YAML 配置。

- 默认路径：`D:\APP\gh-dash\config.yml`
- 可通过环境变量 `GH_DASH_CONFIG` 覆盖：

  ```powershell
  $env:GH_DASH_CONFIG = "C:\Users\me\.config\gh-dash\config.yml"
  ```

配置文件缺失或无法解析不会导致启动失败，程序会以空分区和默认设置启动。

### 示例

```yaml
prSections:
  - title: "My PRs"
    filters: "is:open author:@me"
  - title: "Needs My Review"
    filters: "is:open review-requested:@me"
  - title: "SeaTunnel"
    filters: "is:open repo:apache/seatunnel author:@me"

issuesSections:
  - title: "My Issues"
    filters: "is:open author:@me"
  - title: "DolphinScheduler"
    filters: "is:open repo:apache/dolphinscheduler author:@me"

defaults:
  refetchIntervalMinutes: 5
  prsLimit: 20
  issuesLimit: 20
```

### 字段说明

| 字段 | 说明 |
| --- | --- |
| `prSections[].title` | PR 分区标题 |
| `prSections[].filters` | 用于拉取追踪 PR 的 GitHub 搜索语句 |
| `issuesSections[].title` | Issue 分区标题 |
| `issuesSections[].filters` | 用于拉取追踪 Issue 的 GitHub 搜索语句 |
| `defaults.refetchIntervalMinutes` | 自动同步间隔（分钟，默认 `5`） |
| `defaults.prsLimit` / `issuesLimit` | 为兼容 gh-dash 保留；当前版本未强制生效 |

**仓库提取规则：** 配置中的 `prSections` 与 `issuesSections` 过滤条件里出现的所有 `repo:owner/name` 会被收集（去重、保留首次出现顺序），并在启动时注册为追踪仓库。

---

## 管理追踪仓库

有两种方式新增仓库：

### 1. 应用内「仓库管理」（推荐）

1. 点击侧边栏底部的 **仓库管理**。
2. 输入 `owner/repo` 或 `https://github.com/owner/repo`，按回车确认。
3. 仓库会写入本地 SQLite 数据库并立即启用。
4. 点击 **立即同步**，或等待下一次自动同步。

同一弹窗中可以切换仓库启用状态或移除仓库；移除仓库不会删除已有历史记录。

### 2. 修改 `config.yml`

在 `prSections` 或 `issuesSections` 中添加包含 `repo:owner/name` 的分区（参考[配置文件](#配置文件)），然后重启应用，启动时 `EnsureRepos` 会自动注册新仓库。

> 注意：通过界面新增的仓库只保存在 SQLite 中，不会自动回写到 `config.yml`。

---

## 同步机制

每次同步（`internal/gh/sync.go`）按以下阶段执行，并通过 Wails 事件推送进度：

1. **读取用户信息** —— 获取当前登录用户的 ID 与 login。
2. **默认分支提交** —— 拉取当前用户在各启用仓库默认分支上的提交（首次为当年全量，之后增量）。
3. **我的 PR** —— 拉取当前用户创建的 PR（所有状态）及其分支提交。
4. **我的 Issue** —— 拉取当前用户创建的 Issue（所有状态）。
5. **我的评审** —— 拉取当前用户的 Review 记录。
6. **分区查询** —— 执行 `prSections` / `issuesSections` 搜索过滤（每个分区最多 50 条），合并条目的分区归属。
7. **Projects v2** —— 同步当前用户的 Projects 与卡片（缺少权限时跳过）。
8. **贡献者** —— 通过 REST 分页拉取每个仓库的完整贡献者列表，进行身份解析与 ASF 身份标注。

关键行为：

- **增量同步**：各范围（scope）的游标保存在 `sync_state` 表中，每次同步会向前回退 10 分钟以避免边界遗漏；首次同步从当年 1 月 1 日开始。
- **自动调度**：启动时如果数据库中从未同步过会自动同步一次，之后按 `refetchIntervalMinutes`（默认 5 分钟）周期性同步。
- **速率限制**：单个阶段失败会记录为警告，不影响其他阶段；遇到速率限制时提前结束该阶段的剩余循环。
- **局部失败**：每个 scope 单独记录错误状态，不会丢失上一次成功的同步游标。

---

## 贡献者排名与 ASF 身份

### 排名规则

- 数据来自 `GET /repos/{owner}/{repo}/contributors?per_page=100&anon=1`，持续分页直到取完，因此排名是**完整**的，不会被截断在前 100 名。
- 每个仓库独立计算排名。总览视图按仓库分区展示，绝不会跨仓库累加贡献。
- 按贡献次数降序排列；次数相同者排名相同，后续名次顺延跳过（标准竞争排名，例如 1、2、2、4）。
- 没有 GitHub login 的匿名贡献者也会保留并展示其提交姓名/邮箱。

### ASF 身份判定

当追踪仓库的所有者为 `apache` 时，程序会下载：

- `https://whimsy.apache.org/public/public_ldap_people.json`
- `https://whimsy.apache.org/public/public_ldap_projects.json`

（项目名取自仓库名，例如 `seatunnel` → 项目 `seatunnel`。）

贡献者标识规则：

| 标识 | 条件 |
| --- | --- |
| `Admin` | 属于对应 PMC 的 owner/member |
| `Committer` | 属于项目 member（Committer），但不是 PMC owner |
| *（不显示）* | 无法确信匹配，或仓库不是 ASF 项目 |

身份匹配按以下顺序尝试：GitHub login / 显示名 / assignable-user 名称、个人资料与提交邮箱的 local part（`@apache.org` 地址）、Whimsy 资料链接（GitHub / LinkedIn）、归一化后的登录名前缀与 token 规则。存在歧义的匹配会刻意保持不标注。

为控制请求量，身份解析结果会在 `contributor_identities` 表中缓存 7 天（包括未匹配的负结果），且每个仓库每次同步最多执行 50 次邮箱查询。

---

## 本地数据存储

SQLite 数据库路径（基于 `os.UserConfigDir()`）：

| 系统 | 路径 |
| --- | --- |
| Windows | `%APPDATA%\gh-dash-desktop\tracker.db` |
| macOS | `~/Library/Application Support/gh-dash-desktop/tracker.db` |
| Linux | `~/.config/gh-dash-desktop/tracker.db` |

数据表：

| 表名 | 内容 |
| --- | --- |
| `tracked_repos` | 追踪仓库、颜色标签、启用状态与元数据 |
| `daily_activities` | 热力图与当日记录使用的提交 / PR / Issue / Review 活动 |
| `tracked_items` | 追踪的 PR 与 Issue 快照 |
| `project_items` | GitHub Projects v2 卡片 |
| `repo_contributors` | 各仓库贡献者排名记录（含身份标识） |
| `contributor_identities` | 带过期时间的身份解析缓存 |
| `sync_state` | 增量同步游标与各范围同步状态 |

如需清空本地数据，请关闭应用后删除 `tracker.db`（以及可能存在的 `tracker.db-wal` / `tracker.db-shm`）。

---

## 项目结构

```text
gh-dash-desktop/
├── main.go                     # Wails 应用启动与窗口选项
├── app.go                      # 暴露给前端的 Wails 方法（初始化、仓库、热力图、排名、同步）
├── wails.json                  # Wails 项目配置
├── internal/
│   ├── auth/                   # `gh` CLI 认证状态与 token 读取
│   ├── config/                 # gh-dash config.yml 解析与仓库提取
│   ├── gh/                     # GitHub 客户端、GraphQL 查询、同步器、
│   │                           # 贡献者排名与 ASF 身份解析
│   ├── models/                 # 共享 JSON 模型类型
│   └── store/                  # SQLite 存储、表结构迁移与查询
├── frontend/
│   ├── src/
│   │   ├── App.tsx             # 页面布局与数据编排
│   │   ├── api.ts              # Wails 绑定的类型化封装
│   │   ├── components/         # Sidebar、HeatmapCard、DailyRecordView、
│   │   │                       # TaskTrackView、ContributorRankView、
│   │   │                       # RepoManagerModal、ScopeBanner
│   │   └── utils.ts            # 日期/格式化工具与颜色常量
│   └── wailsjs/                # Wails 自动生成的绑定文件（请勿手动修改）
└── build/                      # Wails 构建资源（图标、清单、安装包脚本）
```

---

## 后端接口（Wails 绑定）

`app.go` 暴露给前端的方法：

| 方法 | 说明 |
| --- | --- |
| `GetBootstrap()` | 初始状态：仓库、分区、认证信息、配置路径、数据库路径 |
| `ListRepos()` | 追踪仓库列表 |
| `AddRepo(fullName)` | 新增或重新启用仓库 |
| `SetRepoEnabled(fullName, enabled)` | 启用 / 停用仓库 |
| `RemoveRepo(fullName)` | 从追踪列表移除仓库 |
| `SyncNow()` | 启动一次异步同步 |
| `GetSyncStatus()` | 当前同步状态与最近一次摘要 |
| `GetHeatmap(year, repo)` | 热力图所需的每日活动汇总 |
| `GetDailyRecord(date, repo)` | 某日按仓库分组的活动详情 |
| `GetRecentDates(repo, limit)` | 最近有活动的日期 |
| `GetTrackedItems(repo, itemType)` | PR 或 Issue 快照（`itemType` 为 `pr` / `issue`） |
| `GetProjectItems()` | Projects v2 卡片 |
| `GetContributorRanking(repo)` | 指定仓库的完整排名；`repo` 为空时返回各启用仓库的独立排名 |
| `OpenURL(url)` | 使用系统浏览器打开 `http(s)` 链接 |
| `CopyText(text)` | 复制文本到系统剪贴板 |

后端推送到前端的事件：`sync:progress`、`sync:done`、`repos:changed`。

---

## 构建与测试

```bash
# Go 单元测试
go test ./...

# 前端类型检查与生产构建
cd frontend && npm run build

# 完整桌面应用构建
wails build
```

构建产物：

- `build/bin/gh-dash-desktop.exe` —— 可直接运行的 Windows 可执行文件
- `build/bin/gh-dash-desktop-amd64-installer.exe` —— NSIS 安装包（如已生成）

---

## 常见问题

| 现象 | 原因 / 处理方式 |
| --- | --- |
| 「获取 gh token 失败」 | 未安装 `gh` 或尚未登录，执行 `gh auth login`。 |
| Projects 区域为空 / 显示权限提示横幅 | token 缺少 `read:project`，执行 `gh auth refresh -s read:project` 后重新同步。 |
| 贡献者没有 Admin/Committer 徽标 | 仓库不是 ASF 项目、贡献者不在 Whimsy LDAP 中，或身份无法确信匹配。 |
| 同步提示速率限制 | 触发 GitHub API 速率限制，等待配额重置后点击「立即同步」。 |
| 修改 `config.yml` 后不生效 | 配置在启动时加载，请重启应用。 |
| 界面新增的仓库不在配置文件里 | 界面新增只写入 SQLite；如需同步到配置文件，请自行添加 section。 |

---

## 本次更新内容

- **界面简体中文** —— 所有界面文案由繁体转换为简体中文（`lang="zh-CN"`）。
- **贡献者排名按仓库独立展示** —— 选中单个仓库时只显示该仓库的排名；总览页按仓库分别展示独立排名，不再跨仓库合并。
- **ASF 身份徽标** —— 基于 Apache Whimsy 公开 LDAP 数据，为贡献者标注 `Admin` / `Committer`，综合 GitHub 身份、个人主页链接与提交邮箱等信号并进行 TTL 缓存。
- **我的排名** —— 每个仓库排名中展示当前登录用户自己的名次。
- **多语言文档** —— 提供英语、简体中文、日语、韩语四个版本的详细 README。
