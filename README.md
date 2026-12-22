# gh-dash-desktop

**English** | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | [한국어](README.ko.md)

A native desktop dashboard for tracking your GitHub activity, pull requests, issues, Projects v2 cards, and repository contributor rankings — built with [Wails v2](https://wails.io) (Go backend + React/TypeScript frontend).

`gh-dash-desktop` reads the same `config.yml` used by [gh-dash](https://github.com/dlvhdr/gh-dash), authenticates through the GitHub CLI (`gh`), and keeps all synced data in a local SQLite database. Nothing is uploaded anywhere except GitHub API requests made with your own `gh` token.

---

## Table of Contents

- [Screens & Features](#screens--features)
- [Tech Stack](#tech-stack)
- [Requirements](#requirements)
- [Getting Started](#getting-started)
- [Authentication & Token Scopes](#authentication--token-scopes)
- [Configuration](#configuration)
- [Managing Tracked Repositories](#managing-tracked-repositories)
- [How Syncing Works](#how-syncing-works)
- [Contributor Ranking & ASF Roles](#contributor-ranking--asf-roles)
- [Local Data Storage](#local-data-storage)
- [Project Structure](#project-structure)
- [Backend API (Wails Bindings)](#backend-api-wails-bindings)
- [Building & Testing](#building--testing)
- [Troubleshooting](#troubleshooting)
- [Changelog (This Update)](#changelog-this-update)

---

## Screens & Features

### Sidebar

- **All repositories (overview)** entry plus a list of enabled tracked repositories, each with its open PR / open Issue counts and a color tag.
- Live sync progress bar, last-synced timestamp, **Sync Now** button, and **Repository Manager** entry.

### Annual Activity Heatmap

- GitHub-style contribution heatmap for the selected year, scoped to the selected repository (or all enabled repositories).
- Three dimensions: **All**, **Commits**, and **PR & Issues**.
- Hovering a day cell shows the activity count and the time of the last activity; clicking a day opens its daily record.

### Daily Record

- Activity details for a selected date, grouped by repository with first/last times and total counts.
- Covers commits, pull requests, issues, and reviews authored by the authenticated user.
- Quick list of recent active dates.

### Task Tracking

- Pull requests and issues authored by the viewer, populated both from viewer queries and from the `prSections` / `issuesSections` search filters in `config.yml`.
- Displays state, draft flag, author, review decision, CI status, labels, additions/deletions, and which configured sections an item belongs to.
- GitHub **Projects v2** items (project title, status, priority, iteration) are synced when the token has the `read:project` scope.
- One-click opening of any item in the system browser and copy-to-clipboard helpers.

### Contributor Ranking

- **Complete** contributor list per repository, paginated through the GitHub REST contributors API (no top-100 truncation), including anonymous contributors.
- Rankings are **independent per repository** — when "All repositories" is selected, each repository is shown as its own ranking; contributions are never merged across repositories.
- Deterministic ordering by contribution count, with tied contributors sharing the same rank (competition ranking).
- Shows the authenticated viewer's own rank ("My rank #N") for each repository.
- Clicking a contributor opens their GitHub profile.

### Apache Role Badges (ASF)

- Contributors of `apache/*` repositories are checked against public Apache Whimsy LDAP directory data:
  - PMC owners/members of the project → **Admin** badge
  - Project members (committers) → **Committer** badge
  - Everyone else → displayed as a normal contributor without a badge
- Identity resolution combines multiple signals: GitHub assignable-user names, profile/commit e-mail (`@apache.org`), Whimsy profile URLs, and name/login matching heuristics.
- Results are cached for 7 days per repository; the ASF directory itself is cached for 6 hours.

### Repository Management

- Add a repository (`owner/repo` or a full `https://github.com/owner/repo` URL).
- Enable / disable a repository without deleting its history.
- Remove a repository (historical rows stay in the database).
- Added repositories are persisted in SQLite and picked up on the next sync.

---

## Tech Stack

| Layer | Technology |
| --- | --- |
| Desktop shell | Wails v2.17.4 |
| Backend | Go 1.26, `modernc.org/sqlite` (pure-Go SQLite), `gopkg.in/yaml.v3` |
| Frontend | React 19, TypeScript 5, Vite 7, Tailwind CSS 4, lucide-react |
| Data source | GitHub GraphQL API v4, GitHub REST API v3, Apache Whimsy public LDAP JSON |
| Local storage | SQLite (WAL mode) |
| Authentication | GitHub CLI (`gh auth status` / `gh auth token`) |

---

## Requirements

- **OS**: Windows 10/11 is the primary target (WebView2 runtime is required on Windows). Wails also supports macOS and Linux, though the default config path is Windows-oriented.
- **Go**: 1.26 or newer (`go.mod` declares `go 1.26.0`).
- **Node.js**: 18+ (20+ recommended) with npm, for building the frontend.
- **Wails CLI**: v2.x
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
  Make sure `$(go env GOPATH)/bin` (or `%USERPROFILE%\go\bin`) is on your `PATH`.
- **GitHub CLI**: `gh` installed and logged in.

---

## Getting Started

```bash
git clone https://github.com/dan-cun/github_hub.git
cd gh-dash-desktop

# 1. Install frontend dependencies
cd frontend && npm install && cd ..

# 2. Run in development mode (hot reload)
wails dev

# 3. Build a production executable
cd frontend && npm run build && cd ..
wails build
# Output: build/bin/gh-dash-desktop.exe (Windows)
```

On first launch, the app loads `config.yml` (if present), ensures all configured repositories exist in the local database, and starts a sync automatically if no previous sync has been recorded.

---

## Authentication & Token Scopes

Authentication is delegated to the GitHub CLI. The token is read via `gh auth token` inside the Go backend and is **never** sent to the frontend or logged.

```bash
gh auth login
gh auth status
```

Recommended scopes:

| Scope | Purpose |
| --- | --- |
| `repo` (or `public_repo` for public-only usage) | Read repositories, PRs, issues, commits, and contributors |
| `read:org` | Read organization membership information |
| `read:project` | Sync GitHub Projects v2 cards (optional) |

To grant the optional Projects v2 scope:

```bash
gh auth refresh -s read:project
```

If `read:project` is missing, the app still works: Projects v2 sync is skipped and a warning banner is shown.

---

## Configuration

`gh-dash-desktop` reuses the `gh-dash` YAML configuration.

- Default path: `D:\APP\gh-dash\config.yml`
- Override with the `GH_DASH_CONFIG` environment variable:

  ```powershell
  $env:GH_DASH_CONFIG = "C:\Users\me\.config\gh-dash\config.yml"
  ```

A missing or unreadable file is not fatal — the app starts with empty sections and default settings.

### Example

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

### Fields

| Field | Description |
| --- | --- |
| `prSections[].title` | Section label shown for pull requests |
| `prSections[].filters` | GitHub search query used to populate tracked PRs |
| `issuesSections[].title` | Section label shown for issues |
| `issuesSections[].filters` | GitHub search query used to populate tracked issues |
| `defaults.refetchIntervalMinutes` | Auto-sync interval in minutes (default `5`) |
| `defaults.prsLimit` / `issuesLimit` | Accepted for gh-dash compatibility; currently not enforced |

**Repository extraction:** every `repo:owner/name` qualifier found in `prSections` and `issuesSections` filters is collected (deduplicated, preserving first-seen order) and registered as a tracked repository at startup.

---

## Managing Tracked Repositories

There are two ways to add repositories:

### 1. In-app Repository Manager (recommended)

1. Click **仓库管理 (Repository Manager)** at the bottom of the sidebar.
2. Enter `owner/repo` or `https://github.com/owner/repo` and press Enter.
3. The repository is stored in the local SQLite database and enabled immediately.
4. Click **立即同步 (Sync Now)** or wait for the next auto-sync.

The same dialog lets you toggle a repository on/off or remove it. Removing a repository keeps its historical rows in the database.

### 2. Edit `config.yml`

Add a section whose `filters` contain `repo:owner/name` (see [Configuration](#configuration)), then restart the app. The new repository is registered by `EnsureRepos` during startup.

> Note: repositories added in the UI live only in SQLite; they are not written back to `config.yml`.

---

## How Syncing Works

A sync run (`internal/gh/sync.go`) executes these phases and reports progress through Wails events:

1. **Viewer lookup** — resolves the authenticated user's ID and login.
2. **Default-branch commits** — commits authored by the viewer in each enabled repository for the current year (incremental after the first run).
3. **My PRs** — pull requests authored by the viewer (all states) and their branch commits.
4. **My Issues** — issues authored by the viewer (all states).
5. **My Reviews** — reviews authored by the viewer.
6. **Section queries** — runs the `prSections` / `issuesSections` search filters (up to 50 results per section) and merges section titles onto tracked items.
7. **Projects v2** — syncs viewer projects and cards (skipped if scope is missing).
8. **Contributors** — full paginated REST contributor list per repository, identity resolution, and ASF role annotation.

Key behaviors:

- **Incremental sync**: per-scope cursors are stored in `sync_state`; each run rewinds 10 minutes to avoid boundary gaps. The very first run collects from January 1 of the current year.
- **Automatic schedule**: a sync starts on launch if the database has never been synced, then repeats every `refetchIntervalMinutes` (default 5).
- **Rate limits**: individual phase failures are recorded as warnings and do not abort other phases; rate-limit errors stop the remaining loops for that phase.
- **Partial failures**: each scope records its own last error in `sync_state` without losing the previous successful cursor.

---

## Contributor Ranking & ASF Roles

### Ranking rules

- Data comes from `GET /repos/{owner}/{repo}/contributors?per_page=100&anon=1`, paged until exhausted, so the ranking is complete rather than truncated at 100.
- Each repository's ranking is computed independently. The overview view shows one section per enabled repository — contributions are never summed across repositories.
- Sorting is by contribution count descending; contributors with equal counts share the same rank, and the next rank skips accordingly (standard competition ranking, e.g. 1, 2, 2, 4).
- Anonymous contributors (no GitHub login) are kept and displayed with their commit name/e-mail.

### ASF role detection

For repositories owned by `apache`, the app downloads:

- `https://whimsy.apache.org/public/public_ldap_people.json`
- `https://whimsy.apache.org/public/public_ldap_projects.json`

(from the repository owner name, e.g. `seatunnel` → project `seatunnel`).

A contributor is labeled:

| Label | Condition |
| --- | --- |
| `Admin` | Listed as an owner/member of the corresponding PMC |
| `Committer` | Listed as a member (committer) of the project but not a PMC owner |
| *(none)* | No confident match, or the repository is not an ASF project |

Identity matching tries, in order: GitHub login / display name / assignable-user name, profile and commit e-mail local parts (for `@apache.org` addresses), Whimsy profile URLs (GitHub / LinkedIn), and normalized login-prefix / token heuristics. Ambiguous matches are intentionally left unlabeled.

To keep request volume low, identity lookups are cached in `contributor_identities` for 7 days (including negative results) and capped at 50 e-mail lookups per repository per sync.

---

## Local Data Storage

SQLite database path (from `os.UserConfigDir()`):

| OS | Path |
| --- | --- |
| Windows | `%APPDATA%\gh-dash-desktop\tracker.db` |
| macOS | `~/Library/Application Support/gh-dash-desktop/tracker.db` |
| Linux | `~/.config/gh-dash-desktop/tracker.db` |

Tables:

| Table | Contents |
| --- | --- |
| `tracked_repos` | Tracked repositories, color tags, enabled flag, metadata |
| `daily_activities` | Commit / PR / Issue / Review activity used by heatmap & daily record |
| `tracked_items` | Snapshots of tracked PRs and issues |
| `project_items` | GitHub Projects v2 cards |
| `repo_contributors` | Per-repository contributor ranking rows (including roles) |
| `contributor_identities` | Cached identity-resolution results with TTL |
| `sync_state` | Incremental sync cursors and per-scope sync status |

To reset all local data, close the app and delete `tracker.db` (plus `tracker.db-wal` / `tracker.db-shm` if present).

---

## Project Structure

```text
gh-dash-desktop/
├── main.go                     # Wails app bootstrap and window options
├── app.go                      # Wails-bound methods (bootstrap, repos, heatmap, ranking, sync)
├── wails.json                  # Wails project configuration
├── internal/
│   ├── auth/                   # `gh` CLI authentication status & token
│   ├── config/                 # gh-dash config.yml parsing and repo extraction
│   ├── gh/                     # GitHub client, GraphQL queries, syncer,
│   │                           # contributor ranking, ASF role resolution
│   ├── models/                 # Shared JSON model types
│   └── store/                  # SQLite store, schema migration, queries
├── frontend/
│   ├── src/
│   │   ├── App.tsx             # Main layout and data orchestration
│   │   ├── api.ts              # Typed wrapper around Wails bindings
│   │   ├── components/         # Sidebar, HeatmapCard, DailyRecordView,
│   │   │                       # TaskTrackView, ContributorRankView,
│   │   │                       # RepoManagerModal, ScopeBanner
│   │   └── utils.ts            # Date/format helpers and color constants
│   └── wailsjs/                # Auto-generated Wails bindings (do not edit by hand)
└── build/                      # Wails build assets (icons, manifests, installers)
```

---

## Backend API (Wails Bindings)

Methods exposed to the frontend by `app.go`:

| Method | Description |
| --- | --- |
| `GetBootstrap()` | Initial state: repos, sections, auth info, config path, DB path |
| `ListRepos()` | Tracked repositories |
| `AddRepo(fullName)` | Add or re-enable a repository |
| `SetRepoEnabled(fullName, enabled)` | Enable / disable a repository |
| `RemoveRepo(fullName)` | Remove a repository from tracking |
| `SyncNow()` | Start an asynchronous sync |
| `GetSyncStatus()` | Current sync state and last summary |
| `GetHeatmap(year, repo)` | Daily activity totals for the heatmap |
| `GetDailyRecord(date, repo)` | Activity details for a date, grouped by repository |
| `GetRecentDates(repo, limit)` | Recent dates with activity |
| `GetTrackedItems(repo, itemType)` | PR or issue snapshots (`type` = `pr` / `issue`) |
| `GetProjectItems()` | Projects v2 cards |
| `GetContributorRanking(repo)` | Complete per-repo ranking, or independent rankings per enabled repo when `repo` is empty |
| `OpenURL(url)` | Open an `http(s)` link in the system browser |
| `CopyText(text)` | Copy text to the system clipboard |

Frontend events pushed from Go: `sync:progress`, `sync:done`, `repos:changed`.

---

## Building & Testing

```bash
# Go unit tests
go test ./...

# Frontend type-check and production build
cd frontend && npm run build

# Full desktop build
wails build
```

Output artifacts:

- `build/bin/gh-dash-desktop.exe` — runnable Windows binary
- `build/bin/gh-dash-desktop-amd64-installer.exe` — NSIS installer (if generated)

---

## Troubleshooting

| Symptom | Cause / Fix |
| --- | --- |
| "获取 gh token 失败" (failed to get gh token) | `gh` is not installed or not logged in. Run `gh auth login`. |
| Projects section empty / scope banner shown | Token is missing `read:project`. Run `gh auth refresh -s read:project`, then sync again. |
| Contributor role badges missing | Repository is not an ASF project, the contributor is not listed in Whimsy LDAP, or identity could not be matched confidently. |
| Sync warnings about rate limits | GitHub API rate limit hit. Wait for the reset window, then click **Sync Now**. |
| Changes to `config.yml` not reflected | Config is loaded at startup; restart the app. |
| Repository added in UI missing from config file | UI additions only persist in SQLite; add a section to `config.yml` if you also want it there. |

---

## Changelog (This Update)

- **Simplified Chinese UI** — all interface strings converted from Traditional to Simplified Chinese (`lang="zh-CN"`).
- **Per-repository contributor rankings** — selecting a repository shows only that repository's ranking; the overview shows one independent ranking per enabled repository instead of a cross-repository aggregate.
- **ASF role badges** — contributors are labeled with `Admin` / `Committer` badges based on Apache Whimsy LDAP directory data, resolved through GitHub identity, profile links, and commit e-mail signals with TTL caching.
- **Viewer rank** — each repository ranking shows the authenticated user's own rank.
- **Multilingual documentation** — detailed READMEs in English, Simplified Chinese, Japanese, and Korean.
