# gh-dash-desktop

[English](README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | **한국어**

GitHub 활동, Pull Request, Issue, Projects v2 카드, 저장소 기여자 순위를 추적하는 네이티브 데스크톱 대시보드입니다. [Wails v2](https://wails.io)(Go 백엔드 + React/TypeScript 프런트엔드)로 구축되었습니다.

`gh-dash-desktop`은 [gh-dash](https://github.com/dlvhdr/gh-dash)의 `config.yml`을 그대로 사용하고, GitHub CLI(`gh`)를 통해 인증하며, 동기화된 모든 데이터를 로컬 SQLite 데이터베이스에 저장합니다. 사용자 본인의 `gh` 토큰으로 GitHub API에 요청하는 것 외에는 어디에도 데이터를 업로드하지 않습니다.

---

## 목차

- [화면과 기능](#화면과-기능)
- [기술 스택](#기술-스택)
- [요구 사항](#요구-사항)
- [시작하기](#시작하기)
- [인증 및 토큰 스코프](#인증-및-토큰-스코프)
- [설정 파일](#설정-파일)
- [추적 저장소 관리](#추적-저장소-관리)
- [동기화 동작 방식](#동기화-동작-방식)
- [기여자 순위와 ASF 역할](#기여자-순위와-asf-역할)
- [로컬 데이터 저장소](#로컬-데이터-저장소)
- [프로젝트 구조](#프로젝트-구조)
- [백엔드 API（Wails 바인딩）](#백엔드-apiwails-바인딩)
- [빌드 및 테스트](#빌드-및-테스트)
- [문제 해결](#문제-해결)
- [이번 업데이트 내용](#이번-업데이트-내용)

---

## 화면과 기능

### 사이드바

- 「모든 저장소(개요)」 항목과 활성화된 추적 저장소 목록(각 저장소의 열린 PR / Issue 수와 색상 태그 표시).
- 실시간 동기화 진행률 표시줄, 마지막 동기화 시각, **지금 동기화** 버튼, **저장소 관리** 항목.

### 연간 활동 히트맵

- GitHub 스타일의 연간 기여 히트맵으로, 선택한 저장소(또는 모든 활성 저장소) 기준으로 표시.
- 세 가지 차원: **전체**, **커밋**, **PR 및 Issue**.
- 날짜 셀에 마우스를 올리면 활동 수와 마지막 활동 시각을 표시하고, 클릭하면 해당 날짜의 기록을 엽니다.

### 일일 기록

- 선택한 날짜의 활동 상세를 저장소별로 그룹화하여 첫/마지막 시각과 총 개수를 표시.
- 로그인한 사용자의 커밋, Pull Request, Issue, 리뷰를 포함합니다.
- 최근 활동이 있는 날짜의 빠른 목록 제공.

### 작업 추적

- 로그인한 사용자가 작성한 PR과 Issue를 표시하며, 사용자 기준 쿼리와 `config.yml`의 `prSections` / `issuesSections` 검색 필터를 함께 사용합니다.
- 상태, 초안 여부, 작성자, 리뷰 결정, CI 상태, 라벨, 추가/삭제 라인 수, 소속 섹션 표시.
- 토큰에 `read:project` 스코프가 있으면 GitHub **Projects v2** 카드(프로젝트 이름, 상태, 우선순위, 이터레이션)도 동기화합니다.
- 시스템 브라우저에서 원클릭 열기, 클립보드 복사 기능 제공.

### 기여자 순위

- GitHub REST contributors API를 페이지 단위로 끝까지 가져오는 저장소별 **전체** 기여자 목록(상위 100명 절단 없음, 익명 기여자 포함).
- 순위는 **저장소별로 독립적으로** 계산됩니다. 「모든 저장소」를 선택해도 저장소마다 별도의 순위를 표시하며, 기여 수를 저장소 간에 합산하지 않습니다.
- 기여 수 내림차순 정렬, 동점자는 동일 순위(표준 경쟁 순위).
- 각 저장소에서 로그인한 사용자의 순위(「내 순위 #N」) 표시.
- 기여자를 클릭하면 GitHub 프로필을 엽니다.

### Apache 역할 배지(ASF)

- `apache/*` 저장소의 기여자는 Apache Whimsy 공개 LDAP 디렉터리 데이터와 대조됩니다:
  - 프로젝트 PMC의 owner/member → **Admin** 배지
  - 프로젝트 member(Committer) → **Committer** 배지
  - 그 외 → 배지 없이 일반 기여자로 표시
- 신원 판별은 여러 신호를 결합합니다: GitHub assignable users, 프로필/커밋 이메일(`@apache.org`), Whimsy 프로필 URL, 이름/로그인 정규화 휴리스틱.
- 판별 결과는 저장소별로 7일간 캐시되며, ASF 디렉터리 자체는 6시간 캐시됩니다.

### 저장소 관리

- 저장소 추가(`owner/repo` 또는 `https://github.com/owner/repo` 전체 URL).
- 기록을 유지한 채 저장소 활성화 / 비활성화.
- 저장소 제거(데이터베이스의 과거 기록은 유지됨).
- UI에서 추가한 저장소는 SQLite에 저장되며 다음 동기화부터 적용됩니다.

---

## 기술 스택

| 계층 | 기술 |
| --- | --- |
| 데스크톱 셸 | Wails v2.17.4 |
| 백엔드 | Go 1.26, `modernc.org/sqlite`(순수 Go SQLite), `gopkg.in/yaml.v3` |
| 프런트엔드 | React 19, TypeScript 5, Vite 7, Tailwind CSS 4, lucide-react |
| 데이터 소스 | GitHub GraphQL API v4, GitHub REST API v3, Apache Whimsy 공개 LDAP JSON |
| 로컬 저장소 | SQLite(WAL 모드) |
| 인증 | GitHub CLI(`gh auth status` / `gh auth token`) |

---

## 요구 사항

- **OS**: 주 대상은 Windows 10/11(Windows에서 WebView2 런타임 필요). Wails는 macOS와 Linux도 지원하지만 기본 설정 경로는 Windows 기준입니다.
- **Go**: 1.26 이상(`go.mod`에 `go 1.26.0` 선언).
- **Node.js**: 18 이상(20 이상 권장) 및 npm(프런트엔드 빌드용).
- **Wails CLI**: v2.x
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
  `$(go env GOPATH)/bin`(또는 `%USERPROFILE%\go\bin`)을 `PATH`에 추가하세요.
- **GitHub CLI**: `gh` 설치 및 로그인 완료.

---

## 시작하기

```bash
git clone https://github.com/dan-cun/github_hub.git
cd gh-dash-desktop

# 1. 프런트엔드 의존성 설치
cd frontend && npm install && cd ..

# 2. 개발 모드 실행(핫 리로드)
wails dev

# 3. 프로덕션 실행 파일 빌드
cd frontend && npm run build && cd ..
wails build
# 출력: build/bin/gh-dash-desktop.exe(Windows)
```

첫 실행 시 `config.yml`(있는 경우)을 읽어 설정된 저장소를 로컬 데이터베이스에 등록하고, 이전 동기화 기록이 없으면 자동으로 동기화를 시작합니다.

---

## 인증 및 토큰 스코프

인증은 GitHub CLI에 위임됩니다. 토큰은 Go 백엔드에서 `gh auth token`으로 읽으며, 프런트엔드로 전송되거나 로그에 기록되지 **않습니다**.

```bash
gh auth login
gh auth status
```

권장 스코프:

| 스코프 | 용도 |
| --- | --- |
| `repo`(공개 저장소만 사용 시 `public_repo`) | 저장소, PR, Issue, 커밋, 기여자 읽기 |
| `read:org` | 조직 멤버 정보 읽기 |
| `read:project` | GitHub Projects v2 카드 동기화(선택) |

Projects v2 스코프를 추가하려면:

```bash
gh auth refresh -s read:project
```

`read:project`가 없어도 앱은 정상 동작합니다. Projects v2 동기화를 건너뛰고 경고 배너를 표시합니다.

---

## 설정 파일

`gh-dash-desktop`은 `gh-dash`의 YAML 설정을 재사용합니다.

- 기본 경로: `D:\APP\gh-dash\config.yml`
- 환경 변수 `GH_DASH_CONFIG`로 재정의 가능:

  ```powershell
  $env:GH_DASH_CONFIG = "C:\Users\me\.config\gh-dash\config.yml"
  ```

설정 파일이 없거나 읽을 수 없어도 치명적이지 않습니다. 빈 섹션과 기본 설정으로 앱이 시작됩니다.

### 예시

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

### 필드

| 필드 | 설명 |
| --- | --- |
| `prSections[].title` | PR 섹션 제목 |
| `prSections[].filters` | 추적 PR을 가져오는 GitHub 검색 쿼리 |
| `issuesSections[].title` | Issue 섹션 제목 |
| `issuesSections[].filters` | 추적 Issue를 가져오는 GitHub 검색 쿼리 |
| `defaults.refetchIntervalMinutes` | 자동 동기화 간격(분, 기본값 `5`) |
| `defaults.prsLimit` / `issuesLimit` | gh-dash 호환용으로 수용, 현재는 미적용 |

**저장소 추출:** `prSections`와 `issuesSections` 필터에서 모든 `repo:owner/name` 한정자를 수집(중복 제거, 처음 나타난 순서 유지)하고 시작 시 추적 저장소로 등록합니다.

---

## 추적 저장소 관리

저장소를 추가하는 방법은 두 가지입니다.

### 1. 앱 내 저장소 관리(권장)

1. 사이드바 하단의 **仓库管理(저장소 관리)** 를 클릭합니다.
2. `owner/repo` 또는 `https://github.com/owner/repo`를 입력하고 Enter를 누릅니다.
3. 저장소가 로컬 SQLite에 저장되고 즉시 활성화됩니다.
4. **지금 동기화**를 클릭하거나 다음 자동 동기화를 기다립니다.

같은 대화상자에서 저장소 활성화/비활성화 또는 제거가 가능합니다. 저장소를 제거해도 과거 기록은 데이터베이스에 유지됩니다.

### 2. `config.yml` 편집

`filters`에 `repo:owner/name`이 포함된 섹션을 추가한 뒤([설정 파일](#설정-파일) 참조) 앱을 재시작합니다. 시작 시 `EnsureRepos`가 새 저장소를 등록합니다.

> 참고: UI에서 추가한 저장소는 SQLite에만 저장되며 `config.yml`에 자동으로 기록되지 않습니다.

---

## 동기화 동작 방식

한 번의 동기화(`internal/gh/sync.go`)는 아래 단계를 실행하고 Wails 이벤트로 진행 상황을 알립니다:

1. **사용자 조회** — 로그인한 사용자의 ID와 login 확인.
2. **기본 브랜치 커밋** — 각 활성 저장소의 기본 브랜치에서 사용자의 커밋(첫 실행은 해당 연도 전체, 이후 증분).
3. **내 PR** — 사용자가 작성한 PR(모든 상태)과 해당 브랜치 커밋.
4. **내 Issue** — 사용자가 작성한 Issue(모든 상태).
5. **내 리뷰** — 사용자가 작성한 리뷰.
6. **섹션 쿼리** — `prSections` / `issuesSections` 검색 필터 실행(섹션당 최대 50건) 후 섹션 소속 병합.
7. **Projects v2** — 사용자의 프로젝트와 카드 동기화(스코프 부족 시 건너뜀).
8. **기여자** — REST API 페이지네이션으로 각 저장소의 전체 기여자 목록을 가져와 신원 판별 및 ASF 역할 주석 수행.

주요 동작:

- **증분 동기화**: 스코프별 커서를 `sync_state`에 저장하며, 경계 누락을 막기 위해 매번 10분 되감아 조회합니다. 첫 실행은 해당 연도 1월 1일부터 시작합니다.
- **자동 스케줄**: 시작 시 동기화 이력이 없으면 한 번 실행하고, 이후 `refetchIntervalMinutes`(기본 5분)마다 실행합니다.
- **속도 제한**: 개별 단계 실패는 경고로 기록되며 다른 단계를 중단하지 않습니다. 속도 제한에 걸리면 해당 단계의 남은 루프를 중단합니다.
- **부분 실패**: 스코프별로 오류 상태를 기록하며, 이전의 성공한 커서는 잃지 않습니다.

---

## 기여자 순위와 ASF 역할

### 순위 규칙

- `GET /repos/{owner}/{repo}/contributors?per_page=100&anon=1`을 끝까지 페이지네이션하므로 순위는 **전체**이며 상위 100명에서 잘리지 않습니다.
- 각 저장소의 순위는 독립적으로 계산됩니다. 개요 화면은 활성화된 저장소마다 별도의 순위 섹션을 표시하며 저장소 간 기여 수를 합산하지 않습니다.
- 기여 수 내림차순, 동점자는 같은 순위를 공유하고 다음 순위는 건너뜁니다(예: 1, 2, 2, 4).
- GitHub login이 없는 익명 기여자도 커밋 이름/이메일과 함께 유지 및 표시합니다.

### ASF 역할 판별

저장소 소유자가 `apache`인 경우 다음을 다운로드합니다:

- `https://whimsy.apache.org/public/public_ldap_people.json`
- `https://whimsy.apache.org/public/public_ldap_projects.json`

(프로젝트 이름은 저장소 이름에서 가져옵니다. 예: `seatunnel` → 프로젝트 `seatunnel`.)

| 라벨 | 조건 |
| --- | --- |
| `Admin` | 해당 PMC의 owner/member |
| `Committer` | 프로젝트 member(Committer)이지만 PMC owner는 아님 |
| *(없음)* | 확실하게 일치하지 않거나 ASF 프로젝트가 아님 |

신원 매칭은 다음 순서로 시도합니다: GitHub login / 표시 이름 / assignable-user 이름, 프로필 및 커밋 이메일의 local part(`@apache.org`), Whimsy 프로필 URL(GitHub / LinkedIn), 정규화된 login 접두사 및 토큰 휴리스틱. 모호한 일치는 의도적으로 표시하지 않습니다.

요청량을 줄이기 위해 신원 판별 결과는 `contributor_identities`에 7일간 캐시되며(불일치 부정 결과 포함), 저장소당 동기화당 최대 50회 이메일 조회로 제한됩니다.

---

## 로컬 데이터 저장소

SQLite 데이터베이스 경로(`os.UserConfigDir()` 기준):

| OS | 경로 |
| --- | --- |
| Windows | `%APPDATA%\gh-dash-desktop\tracker.db` |
| macOS | `~/Library/Application Support/gh-dash-desktop/tracker.db` |
| Linux | `~/.config/gh-dash-desktop/tracker.db` |

테이블:

| 테이블 | 내용 |
| --- | --- |
| `tracked_repos` | 추적 저장소, 색상 태그, 활성 플래그, 메타데이터 |
| `daily_activities` | 히트맵·일일 기록용 커밋 / PR / Issue / 리뷰 활동 |
| `tracked_items` | 추적 PR 및 Issue 스냅샷 |
| `project_items` | GitHub Projects v2 카드 |
| `repo_contributors` | 저장소별 기여자 순위 행(역할 포함) |
| `contributor_identities` | TTL이 있는 신원 판별 캐시 |
| `sync_state` | 증분 동기화 커서와 스코프별 동기화 상태 |

로컬 데이터를 초기화하려면 앱을 종료한 뒤 `tracker.db`(및 존재하는 경우 `tracker.db-wal` / `tracker.db-shm`)를 삭제하세요.

---

## 프로젝트 구조

```text
gh-dash-desktop/
├── main.go                     # Wails 앱 부트스트랩 및 창 옵션
├── app.go                      # 프런트엔드에 바인딩된 Wails 메서드(초기화, 저장소, 히트맵, 순위, 동기화)
├── wails.json                  # Wails 프로젝트 설정
├── internal/
│   ├── auth/                   # `gh` CLI 인증 상태 및 토큰 읽기
│   ├── config/                 # gh-dash config.yml 파싱 및 저장소 추출
│   ├── gh/                     # GitHub 클라이언트, GraphQL 쿼리, 동기화기,
│   │                           # 기여자 순위, ASF 역할 판별
│   ├── models/                 # 공용 JSON 모델 타입
│   └── store/                  # SQLite 저장소, 스키마 마이그레이션, 쿼리
├── frontend/
│   ├── src/
│   │   ├── App.tsx             # 메인 레이아웃 및 데이터 조율
│   │   ├── api.ts              # Wails 바인딩의 타입 지정 래퍼
│   │   ├── components/         # Sidebar, HeatmapCard, DailyRecordView,
│   │   │                       # TaskTrackView, ContributorRankView,
│   │   │                       # RepoManagerModal, ScopeBanner
│   │   └── utils.ts            # 날짜/포맷 유틸리티 및 색상 상수
│   └── wailsjs/                # Wails 자동 생성 바인딩(수동 편집 금지)
└── build/                      # Wails 빌드 자산(아이콘, 매니페스트, 설치 프로그램)
```

---

## 백엔드 API(Wails 바인딩)

`app.go`가 프런트엔드에 노출하는 메서드:

| 메서드 | 설명 |
| --- | --- |
| `GetBootstrap()` | 초기 상태: 저장소, 섹션, 인증 정보, 설정 경로, DB 경로 |
| `ListRepos()` | 추적 저장소 목록 |
| `AddRepo(fullName)` | 저장소 추가 또는 재활성화 |
| `SetRepoEnabled(fullName, enabled)` | 저장소 활성화 / 비활성화 |
| `RemoveRepo(fullName)` | 추적 목록에서 저장소 제거 |
| `SyncNow()` | 비동기 동기화 시작 |
| `GetSyncStatus()` | 현재 동기화 상태와 최근 요약 |
| `GetHeatmap(year, repo)` | 히트맵용 일별 활동 집계 |
| `GetDailyRecord(date, repo)` | 특정 날짜의 저장소별 활동 상세 |
| `GetRecentDates(repo, limit)` | 최근 활동이 있는 날짜 |
| `GetTrackedItems(repo, itemType)` | PR 또는 Issue 스냅샷(`itemType`은 `pr` / `issue`) |
| `GetProjectItems()` | Projects v2 카드 |
| `GetContributorRanking(repo)` | 지정 저장소의 전체 순위. `repo`가 비어 있으면 활성 저장소별 독립 순위 |
| `OpenURL(url)` | `http(s)` 링크를 시스템 브라우저로 열기 |
| `CopyText(text)` | 텍스트를 클립보드에 복사 |

Go에서 프런트엔드로 푸시되는 이벤트: `sync:progress`, `sync:done`, `repos:changed`.

---

## 빌드 및 테스트

```bash
# Go 단위 테스트
go test ./...

# 프런트엔드 타입 체크 및 프로덕션 빌드
cd frontend && npm run build

# 데스크톱 앱 전체 빌드
wails build
```

빌드 산출물:

- `build/bin/gh-dash-desktop.exe` — 실행 가능한 Windows 바이너리
- `build/bin/gh-dash-desktop-amd64-installer.exe` — NSIS 설치 프로그램(생성 시)

---

## 문제 해결

| 증상 | 원인 / 해결 |
| --- | --- |
| 「获取 gh token 失败」(토큰 가져오기 실패) | `gh`가 설치되지 않았거나 로그인하지 않았습니다. `gh auth login`을 실행하세요. |
| Projects 비어 있음 / 스코프 경고 배너 표시 | 토큰에 `read:project`가 없습니다. `gh auth refresh -s read:project` 후 다시 동기화하세요. |
| 기여자 역할 배지 없음 | ASF 프로젝트가 아니거나 Whimsy LDAP에 등록되지 않았거나 확실하게 일치하지 않는 경우입니다. |
| 속도 제한 경고 발생 | GitHub API 속도 제한에 도달했습니다. 초기화 후 **지금 동기화**를 클릭하세요. |
| `config.yml` 변경 사항 미반영 | 설정은 시작 시 로드됩니다. 앱을 재시작하세요. |
| UI에서 추가한 저장소가 설정 파일에 없음 | UI 추가는 SQLite에만 저장됩니다. 설정 파일에도 필요하면 섹션을 추가하세요. |

---

## 이번 업데이트 내용

- **UI 중국어 간체화** — 모든 인터페이스 문구를 번체에서 간체 중국어로 변환(`lang="zh-CN"`).
- **저장소별 독립 기여자 순위** — 단일 저장소 선택 시 해당 저장소의 순위만 표시. 개요에서는 활성 저장소별 독립 순위를 표시하고 저장소 간 합산 제거.
- **ASF 역할 배지** — Apache Whimsy 공개 LDAP 데이터를 기반으로 `Admin` / `Committer` 배지 표시. GitHub 신원, 프로필 링크, 커밋 이메일 등의 신호를 결합하고 TTL 캐시 적용.
- **내 순위** — 각 저장소 순위에서 로그인한 사용자의 순위 표시.
- **다국어 문서** — 영어, 중국어 간체, 일본어, 한국어 상세 README 제공.
