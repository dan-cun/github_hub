# gh-dash-desktop

[English](README.md) | [简体中文](README.zh-CN.md) | **日本語** | [한국어](README.ko.md)

GitHub のアクティビティ、Pull Request、Issue、Projects v2 カード、リポジトリのコントリビューターランキングを追跡するネイティブデスクトップダッシュボードです。[Wails v2](https://wails.io)（Go バックエンド + React/TypeScript フロントエンド）で構築されています。

`gh-dash-desktop` は [gh-dash](https://github.com/dlvhdr/gh-dash) の `config.yml` をそのまま利用し、GitHub CLI（`gh`）で認証を行い、同期したすべてのデータをローカルの SQLite データベースに保存します。あなた自身の `gh` トークンによる GitHub API リクエスト以外、どこにもデータをアップロードしません。

---

## 目次

- [画面と機能](#画面と機能)
- [技術スタック](#技術スタック)
- [動作環境](#動作環境)
- [はじめに](#はじめに)
- [認証とトークンスコープ](#認証とトークンスコープ)
- [設定ファイル](#設定ファイル)
- [追跡リポジトリの管理](#追跡リポジトリの管理)
- [同期の仕組み](#同期の仕組み)
- [コントリビューターランキングと ASF ロール](#コントリビューターランキングと-asf-ロール)
- [ローカルデータの保存場所](#ローカルデータの保存場所)
- [プロジェクト構成](#プロジェクト構成)
- [バックエンド API（Wails バインディング）](#バックエンド-apiwails-バインディング)
- [ビルドとテスト](#ビルドとテスト)
- [トラブルシューティング](#トラブルシューティング)
- [今回の更新内容](#今回の更新内容)

---

## 画面と機能

### サイドバー

- 「すべてのリポジトリ（概要）」エントリと、有効な追跡リポジトリの一覧（それぞれの未クローズ PR / Issue 数とカラータグを表示）。
- リアルタイムの同期プログレスバー、最終同期時刻、**今すぐ同期** ボタン、**リポジトリ管理** エントリ。

### 年間アクティビティヒートマップ

- GitHub 風の年間コントリビューションヒートマップ。選択中のリポジトリ（または全有効リポジトリ）単位で表示。
- 3 つのディメンション：**すべて**、**コミット**、**PR と Issue**。
- 日付セルにホバーするとアクティビティ件数と最終アクティビティ時刻を表示し、クリックで当日の記録を開きます。

### 当日の記録

- 選択した日付のアクティビティ詳細をリポジトリ別にグループ化し、最初/最後の時刻と合計件数を表示。
- ログインユーザーによるコミット、Pull Request、Issue、レビューを対象とします。
- 最近アクティビティがあった日付のクイックリスト付き。

### タスク追跡

- ログインユーザーが作成した PR と Issue を表示。ユーザー単位のクエリに加え、`config.yml` の `prSections` / `issuesSections` の検索フィルターも使用します。
- 状態、ドラフトかどうか、作成者、レビュー判定、CI ステータス、ラベル、追加/削除行数、所属セクションを表示。
- トークンに `read:project` スコープがある場合、GitHub **Projects v2** のカード（プロジェクト名、ステータス、優先度、イテレーション）も同期します。
- システムブラウザでワンクリックで開く機能とクリップボードへのコピー機能。

### コントリビューターランキング

- GitHub REST contributors API をページングして取得する、リポジトリごとの**完全な**コントリビューター一覧（上位 100 名での打ち切りなし、匿名コントリビューターも含む）。
- ランキングは**リポジトリごとに独立**して計算されます。「すべてのリポジトリ」を選択した場合も、リポジトリごとに個別のランキングを表示し、コントリビューションをリポジトリ間で合算しません。
- コントリビューション数降順で並べ、同数は同順位（標準競争ランキング）。
- 各リポジトリでログインユーザー自身の順位（「マイランキング #N」）を表示。
- コントリビューターをクリックすると GitHub プロフィールを開きます。

### Apache ロールバッジ（ASF）

- `apache/*` リポジトリのコントリビューターは、Apache Whimsy の公開 LDAP ディレクトリデータと照合されます：
  - プロジェクト PMC の owner/member → **Admin** バッジ
  - プロジェクトの member（Committer）→ **Committer** バッジ
  - それ以外 → バッジなしの通常コントリビューターとして表示
- 身元解決は複数のシグナルを組み合わせます：GitHub assignable users、プロフィール/コミットメール（`@apache.org`）、Whimsy プロフィールの URL、名前・ログイン名の正規化ヒューリスティック。
- 結果はリポジトリごとに 7 日間キャッシュされ、ASF ディレクトリ自体は 6 時間キャッシュされます。

### リポジトリ管理

- リポジトリの追加（`owner/repo` または `https://github.com/owner/repo` の完全 URL）。
- 履歴を保持したままリポジトリを有効 / 無効化。
- リポジトリの削除（データベースの履歴行は保持されます）。
- UI から追加したリポジトリは SQLite に保存され、次回の同期から有効になります。

---

## 技術スタック

| レイヤー | 技術 |
| --- | --- |
| デスクトップシェル | Wails v2.17.4 |
| バックエンド | Go 1.26、`modernc.org/sqlite`（純 Go SQLite）、`gopkg.in/yaml.v3` |
| フロントエンド | React 19、TypeScript 5、Vite 7、Tailwind CSS 4、lucide-react |
| データソース | GitHub GraphQL API v4、GitHub REST API v3、Apache Whimsy 公開 LDAP JSON |
| ローカルストレージ | SQLite（WAL モード） |
| 認証 | GitHub CLI（`gh auth status` / `gh auth token`） |

---

## 動作環境

- **OS**：主に Windows 10/11 を対象（Windows では WebView2 ランタイムが必要）。Wails は macOS と Linux にも対応しますが、デフォルトの設定パスは Windows 向けです。
- **Go**：1.26 以上（`go.mod` は `go 1.26.0` を宣言）。
- **Node.js**：18 以上（20 以上推奨）と npm（フロントエンドのビルド用）。
- **Wails CLI**：v2.x
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
  `$(go env GOPATH)/bin`（または `%USERPROFILE%\go\bin`）を `PATH` に追加してください。
- **GitHub CLI**：`gh` をインストールし、ログイン済みであること。

---

## はじめに

```bash
git clone https://github.com/dan-cun/github_hub.git
cd gh-dash-desktop

# 1. フロントエンドの依存関係をインストール
cd frontend && npm install && cd ..

# 2. 開発モードで実行（ホットリロード）
wails dev

# 3. 本番用実行ファイルをビルド
cd frontend && npm run build && cd ..
wails build
# 出力：build/bin/gh-dash-desktop.exe（Windows）
```

初回起動時、`config.yml`（存在する場合）を読み込み、設定内のリポジトリをローカルデータベースに登録します。これまでに同期履歴がない場合は、自動的に同期を開始します。

---

## 認証とトークンスコープ

認証は GitHub CLI に委譲されます。トークンは Go バックエンド内で `gh auth token` から読み取られ、フロントエンドへ送信されたりログに出力されたりすることは**ありません**。

```bash
gh auth login
gh auth status
```

推奨スコープ：

| スコープ | 用途 |
| --- | --- |
| `repo`（公開リポジトリのみなら `public_repo`） | リポジトリ、PR、Issue、コミット、コントリビューターの読み取り |
| `read:org` | 組織のメンバー情報の読み取り |
| `read:project` | GitHub Projects v2 カードの同期（任意） |

Projects v2 を有効にする場合：

```bash
gh auth refresh -s read:project
```

`read:project` がなくてもアプリは動作します。Projects v2 の同期がスキップされ、警告バナーが表示されます。

---

## 設定ファイル

`gh-dash-desktop` は `gh-dash` の YAML 設定を再利用します。

- デフォルトパス：`D:\APP\gh-dash\config.yml`
- 環境変数 `GH_DASH_CONFIG` で上書き可能：

  ```powershell
  $env:GH_DASH_CONFIG = "C:\Users\me\.config\gh-dash\config.yml"
  ```

設定ファイルが存在しない・読み取れない場合でも起動は失敗せず、空のセクションとデフォルト設定で起動します。

### 例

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

### フィールド

| フィールド | 説明 |
| --- | --- |
| `prSections[].title` | PR セクションのラベル |
| `prSections[].filters` | 追跡 PR を取得する GitHub 検索クエリ |
| `issuesSections[].title` | Issue セクションのラベル |
| `issuesSections[].filters` | 追跡 Issue を取得する GitHub 検索クエリ |
| `defaults.refetchIntervalMinutes` | 自動同期間隔（分、デフォルト `5`） |
| `defaults.prsLimit` / `issuesLimit` | gh-dash 互換のため受け付け。現在は未適用 |

**リポジトリ抽出：** `prSections` と `issuesSections` のフィルター内にある `repo:owner/name` 修飾子をすべて収集し（重複排除、初出順を保持）、起動時に追跡リポジトリとして登録します。

---

## 追跡リポジトリの管理

追加方法は 2 つあります。

### 1. アプリ内「リポジトリ管理」（推奨）

1. サイドバー下部の **仓库管理（リポジトリ管理）** をクリックします。
2. `owner/repo` または `https://github.com/owner/repo` を入力して Enter。
3. リポジトリはローカル SQLite に保存され、即座に有効になります。
4. **今すぐ同期** をクリックするか、次回の自動同期を待ちます。

同じダイアログで有効/無効の切り替えや削除が可能です。削除しても過去の履歴行はデータベースに残ります。

### 2. `config.yml` を編集

`filters` に `repo:owner/name` を含むセクションを追加し（[設定ファイル](#設定ファイル)参照）、アプリを再起動します。起動時に `EnsureRepos` が新しいリポジトリを登録します。

> 注意：UI から追加したリポジトリは SQLite にのみ保存され、`config.yml` へは書き戻されません。

---

## 同期の仕組み

1 回の同期（`internal/gh/sync.go`）は以下のフェーズを順に実行し、Wails イベントで進捗を通知します：

1. **ユーザー情報取得** — ログインユーザーの ID と login を解決。
2. **デフォルトブランチのコミット** — 有効な各リポジトリのデフォルトブランチ上の自身のコミット（初回は当年全量、以降は増分）。
3. **自分の PR** — 自身が作成した PR（全状態）とそのブランチのコミット。
4. **自分の Issue** — 自身が作成した Issue（全状態）。
5. **自分のレビュー** — 自身が作成したレビュー。
6. **セクションクエリ** — `prSections` / `issuesSections` の検索フィルターを実行（各セクション最大 50 件）し、セクション所属を統合。
7. **Projects v2** — 自身のプロジェクトとカードを同期（スコープ不足時はスキップ）。
8. **コントリビューター** — REST API のページングで各リポジトリの完全なコントリビューター一覧を取得し、身元解決と ASF ロール注釈を実行。

主な挙動：

- **増分同期**：スコープごとのカーソルを `sync_state` に保存し、境界漏れを避けるため毎回 10 分巻き戻して取得。初回は当年 1 月 1 日から取得します。
- **自動スケジュール**：起動時に未同期であれば 1 回実行し、その後は `refetchIntervalMinutes`（デフォルト 5 分）ごとに実行。
- **レート制限**：各フェーズの失敗は警告として記録され、他フェーズには影響しません。レート制限に達した場合はそのフェーズの残りループを中断します。
- **部分失敗**：スコープごとにエラー状態を記録し、直前の成功カーソルは失いません。

---

## コントリビューターランキングと ASF ロール

### ランキング規則

- `GET /repos/{owner}/{repo}/contributors?per_page=100&anon=1` から最後までページングするため、ランキングは**完全**で、上位 100 名で打ち切られません。
- 各リポジトリのランキングは独立して計算されます。概要ビューではリポジトリごとに独立したランキングを表示し、リポジトリ間で合算しません。
- コントリビューション数降順、同数は同順位で次の順位をスキップ（例：1、2、2、4）。
- GitHub login を持たない匿名コントリビューターもコミット名/メールとともに保持・表示します。

### ASF ロール判定

リポジトリの所有者が `apache` の場合、以下をダウンロードします：

- `https://whimsy.apache.org/public/public_ldap_people.json`
- `https://whimsy.apache.org/public/public_ldap_projects.json`

（プロジェクト名はリポジトリ名から取得。例：`seatunnel` → プロジェクト `seatunnel`。）

| ラベル | 条件 |
| --- | --- |
| `Admin` | 対応する PMC の owner/member |
| `Committer` | プロジェクトの member（Committer）だが PMC owner ではない |
| *（なし）* | 確信を持って一致できない、または ASF プロジェクトではない |

身元照合は次の順で試行します：GitHub login / 表示名 / assignable-user 名、プロフィールおよびコミットメールのローカルパート（`@apache.org`）、Whimsy プロフィール URL（GitHub / LinkedIn）、正規化した login プレフィックスとトークン規則。曖昧な一致は意図的に未注釈のままにします。

リクエスト量を抑えるため、身元解決の結果は `contributor_identities` に 7 日間キャッシュされ（不一致の負の結果も含む）、1 リポジトリ・1 同期あたりのメール照会は最大 50 回に制限されます。

---

## ローカルデータの保存場所

SQLite データベースのパス（`os.UserConfigDir()` ベース）：

| OS | パス |
| --- | --- |
| Windows | `%APPDATA%\gh-dash-desktop\tracker.db` |
| macOS | `~/Library/Application Support/gh-dash-desktop/tracker.db` |
| Linux | `~/.config/gh-dash-desktop/tracker.db` |

テーブル：

| テーブル | 内容 |
| --- | --- |
| `tracked_repos` | 追跡リポジトリ、カラータグ、有効フラグ、メタデータ |
| `daily_activities` | ヒートマップと当日記録用のコミット / PR / Issue / レビュー活動 |
| `tracked_items` | 追跡 PR と Issue のスナップショット |
| `project_items` | GitHub Projects v2 カード |
| `repo_contributors` | リポジトリ別コントリビューターランキング行（ロール含む） |
| `contributor_identities` | TTL 付きの身元解決キャッシュ |
| `sync_state` | 増分同期カーソルとスコープ別の同期状態 |

ローカルデータをリセットする場合は、アプリを終了して `tracker.db`（存在すれば `tracker.db-wal` / `tracker.db-shm` も）を削除してください。

---

## プロジェクト構成

```text
gh-dash-desktop/
├── main.go                     # Wails アプリの起動とウィンドウオプション
├── app.go                      # Wails にバインドされるメソッド（初期化、リポジトリ、ヒートマップ、ランキング、同期）
├── wails.json                  # Wails プロジェクト設定
├── internal/
│   ├── auth/                   # `gh` CLI の認証状態とトークン取得
│   ├── config/                 # gh-dash config.yml の解析とリポジトリ抽出
│   ├── gh/                     # GitHub クライアント、GraphQL クエリ、同期器、
│   │                           # コントリビューターランキング、ASF ロール解決
│   ├── models/                 # 共有 JSON モデル型
│   └── store/                  # SQLite ストア、スキーママイグレーション、クエリ
├── frontend/
│   ├── src/
│   │   ├── App.tsx             # メインレイアウトとデータ制御
│   │   ├── api.ts              # Wails バインディングの型付きラッパー
│   │   ├── components/         # Sidebar、HeatmapCard、DailyRecordView、
│   │   │                       # TaskTrackView、ContributorRankView、
│   │   │                       # RepoManagerModal、ScopeBanner
│   │   └── utils.ts            # 日付/整形ユーティリティとカラー定数
│   └── wailsjs/                # Wails 自動生成バインディング（手動編集禁止）
└── build/                      # Wails ビルド資産（アイコン、マニフェスト、インストーラ）
```

---

## バックエンド API（Wails バインディング）

`app.go` がフロントエンドに公開するメソッド：

| メソッド | 説明 |
| --- | --- |
| `GetBootstrap()` | 初期状態：リポジトリ、セクション、認証情報、設定パス、DB パス |
| `ListRepos()` | 追跡リポジトリ一覧 |
| `AddRepo(fullName)` | リポジトリの追加または再有効化 |
| `SetRepoEnabled(fullName, enabled)` | リポジトリの有効 / 無効化 |
| `RemoveRepo(fullName)` | 追跡対象からリポジトリを削除 |
| `SyncNow()` | 非同期同期を開始 |
| `GetSyncStatus()` | 現在の同期状態と直近のサマリー |
| `GetHeatmap(year, repo)` | ヒートマップ用の日別アクティビティ集計 |
| `GetDailyRecord(date, repo)` | 指定日のリポジトリ別アクティビティ詳細 |
| `GetRecentDates(repo, limit)` | 最近アクティビティがあった日付 |
| `GetTrackedItems(repo, itemType)` | PR または Issue のスナップショット（`itemType` は `pr` / `issue`） |
| `GetProjectItems()` | Projects v2 カード |
| `GetContributorRanking(repo)` | 指定リポジトリの完全ランキング。`repo` が空なら有効な各リポジトリの独立ランキング |
| `OpenURL(url)` | `http(s)` リンクをシステムブラウザで開く |
| `CopyText(text)` | テキストをクリップボードにコピー |

Go からフロントエンドへ送られるイベント：`sync:progress`、`sync:done`、`repos:changed`。

---

## ビルドとテスト

```bash
# Go 単体テスト
go test ./...

# フロントエンドの型チェックと本番ビルド
cd frontend && npm run build

# デスクトップアプリのフルビルド
wails build
```

成果物：

- `build/bin/gh-dash-desktop.exe` — 実行可能な Windows バイナリ
- `build/bin/gh-dash-desktop-amd64-installer.exe` — NSIS インストーラ（生成された場合）

---

## トラブルシューティング

| 症状 | 原因 / 対処 |
| --- | --- |
| 「获取 gh token 失败」（トークン取得失敗） | `gh` が未インストールまたは未ログインです。`gh auth login` を実行してください。 |
| Projects が空 / スコープ警告バナーが表示される | トークンに `read:project` がありません。`gh auth refresh -s read:project` を実行し、再同期してください。 |
| コントリビューターのロールバッジが表示されない | ASF プロジェクトではない、Whimsy LDAP に未登録、または確信を持って一致できない場合です。 |
| レート制限の警告が出る | GitHub API のレート制限に達しました。リセット後に **今すぐ同期** をクリックしてください。 |
| `config.yml` の変更が反映されない | 設定は起動時に読み込まれます。アプリを再起動してください。 |
| UI で追加したリポジトリが設定ファイルにない | UI からの追加は SQLite にのみ保存されます。設定ファイルにも必要ならセクションを追加してください。 |

---

## 今回の更新内容

- **UI の簡体字中国語化** — すべてのインターフェース文言を繁体字から簡体字中国語に変換（`lang="zh-CN"`）。
- **リポジトリ別の独立コントリビューターランキング** — 単一リポジトリ選択時はそのリポジトリのランキングのみを表示。概要表示では有効な各リポジトリの独立ランキングを表示し、リポジトリ間の合算を廃止。
- **ASF ロールバッジ** — Apache Whimsy 公開 LDAP データに基づき、`Admin` / `Committer` バッジを表示。GitHub 身元、プロフィールリンク、コミットメールなどの信号を組み合わせ、TTL キャッシュを利用。
- **マイランキング** — 各リポジトリランキングでログインユーザー自身の順位を表示。
- **多言語ドキュメント** — 英語、簡体字中国語、日本語、韓国語の詳細 README を提供。
