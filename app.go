package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"gh-dash-desktop/internal/auth"
	"gh-dash-desktop/internal/config"
	"gh-dash-desktop/internal/gh"
	"gh-dash-desktop/internal/models"
	"gh-dash-desktop/internal/store"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx     context.Context
	store   *store.Store
	cfg     *config.Config
	mu      sync.Mutex
	syncing bool

	lastSummary         *models.SyncSummary
	projectScopeMissing bool
	viewerLogin         string
}

// NewApp creates a new App application struct
func NewApp() *App {
	cfg := config.Load()
	st, err := store.Open(store.DefaultDBPath())
	if err != nil {
		panic(fmt.Sprintf("open tracker db: %v", err))
	}
	return &App{store: st, cfg: cfg}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	_ = a.store.EnsureRepos(a.cfg.Repos)
	go a.autoSyncLoop()
}

func (a *App) shutdown(ctx context.Context) {
	_ = a.store.Close()
}

func (a *App) emit(event string, payload any) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, event, payload)
	}
}

func (a *App) autoSyncLoop() {
	interval := a.cfg.RefetchIntervalMinutes
	if interval <= 0 {
		interval = config.DefaultRefetchIntervalMinutes
	}
	if a.store.LastSyncedAt() == "" {
		a.startSyncIfIdle()
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			a.startSyncIfIdle()
		}
	}
}

func (a *App) startSyncIfIdle() {
	a.mu.Lock()
	if a.syncing {
		a.mu.Unlock()
		return
	}
	a.syncing = true
	a.mu.Unlock()
	go a.runSync()
}

func (a *App) runSync() {
	defer func() {
		a.mu.Lock()
		a.syncing = false
		a.mu.Unlock()
	}()
	tok, err := auth.Token()
	if err != nil {
		a.emit("sync:progress", models.SyncProgress{Phase: "error", Message: "获取 gh token 失败", Done: true, Error: err.Error()})
		a.emit("sync:done", map[string]any{"error": err.Error()})
		return
	}
	client := gh.NewClient(tok)
	syncer := gh.NewSyncer(client, a.store, a.cfg, func(p models.SyncProgress) {
		a.emit("sync:progress", p)
	})
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	summary, err := syncer.Sync(ctx)
	if err != nil {
		a.emit("sync:progress", models.SyncProgress{Phase: "error", Message: "同步失败", Done: true, Error: err.Error()})
		a.emit("sync:done", map[string]any{"error": err.Error(), "summary": summary})
		return
	}
	a.mu.Lock()
	a.lastSummary = &summary
	a.projectScopeMissing = summary.ProjectScopeMissing
	a.mu.Unlock()
	a.emit("sync:done", summary)
}

func toModelSections(in []config.Section) []models.Section {
	out := make([]models.Section, 0, len(in))
	for _, s := range in {
		out = append(out, models.Section{Title: s.Title, Filters: s.Filters})
	}
	return out
}

// GetBootstrap returns initial state for the UI.
func (a *App) GetBootstrap() models.Bootstrap {
	authSt := auth.LoadStatus()
	repos, err := a.store.ListRepos()
	if err != nil {
		repos = []models.Repo{}
	}
	a.mu.Lock()
	missing := a.projectScopeMissing || (authSt.ScopesKnown && !authSt.HasProjectScope)
	if authSt.Account != "" {
		a.viewerLogin = authSt.Account
	}
	a.mu.Unlock()
	return models.Bootstrap{
		Repos:                  repos,
		PrSections:             toModelSections(a.cfg.PrSections),
		IssuesSections:         toModelSections(a.cfg.IssuesSections),
		RefetchIntervalMinutes: a.cfg.RefetchIntervalMinutes,
		Auth: models.AuthInfo{
			Authenticated: authSt.Authenticated, Account: authSt.Account,
			Scopes: authSt.Scopes, ScopesKnown: authSt.ScopesKnown,
			HasProjectScope: authSt.HasProjectScope, Error: authSt.Error,
		},
		ConfigPath:          a.cfg.SourcePath,
		ConfigFound:         a.cfg.Found,
		LastSyncedAt:        a.store.LastSyncedAt(),
		ProjectScopeMissing: missing,
		DBPath:              a.store.Path(),
	}
}

// ListRepos returns tracked repositories.
func (a *App) ListRepos() []models.Repo {
	repos, err := a.store.ListRepos()
	if err != nil {
		return []models.Repo{}
	}
	return repos
}

// AddRepo adds (or re-enables) a tracked repository.
func (a *App) AddRepo(fullName string) (models.Repo, error) {
	full := strings.TrimSpace(fullName)
	full = strings.TrimPrefix(full, "https://github.com/")
	full = strings.TrimSuffix(full, "/")
	owner, name, ok := config.SplitRepo(full)
	if !ok {
		return models.Repo{}, fmt.Errorf("仓库格式应为 owner/name，例如 apache/seatunnel")
	}
	repo, err := a.store.AddRepo(owner + "/" + name)
	if err != nil {
		return models.Repo{}, err
	}
	a.emit("repos:changed", nil)
	return repo, nil
}

// SetRepoEnabled toggles a tracked repository.
func (a *App) SetRepoEnabled(fullName string, enabled bool) error {
	if err := a.store.SetRepoEnabled(fullName, enabled); err != nil {
		return err
	}
	a.emit("repos:changed", nil)
	return nil
}

// RemoveRepo removes a tracked repository.
func (a *App) RemoveRepo(fullName string) error {
	if err := a.store.RemoveRepo(fullName); err != nil {
		return err
	}
	a.emit("repos:changed", nil)
	return nil
}

// SyncNow starts an async sync; progress is pushed via Wails events.
func (a *App) SyncNow() error {
	a.mu.Lock()
	if a.syncing {
		a.mu.Unlock()
		return fmt.Errorf("同步正在进行中")
	}
	a.syncing = true
	a.mu.Unlock()
	go a.runSync()
	return nil
}

// GetSyncStatus returns current sync state.
func (a *App) GetSyncStatus() models.SyncStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	return models.SyncStatus{
		Syncing:                a.syncing,
		LastSyncedAt:           a.store.LastSyncedAt(),
		ProjectScopeMissing:    a.projectScopeMissing,
		RefetchIntervalMinutes: a.cfg.RefetchIntervalMinutes,
		LastSummary:            a.lastSummary,
	}
}

// GetHeatmap returns daily activity counts for the annual heatmap.
func (a *App) GetHeatmap(year int, repo string) models.HeatmapData {
	if year <= 0 {
		year = time.Now().Year()
	}
	data := models.HeatmapData{Year: year, Days: []models.HeatmapDay{}}
	totals, err := a.store.DailyTotals(year, repo)
	if err != nil {
		return data
	}
	for date, t := range totals {
		last := ""
		if ts, err := time.Parse(time.RFC3339, t.LastOccurredAt); err == nil {
			last = ts.In(time.Local).Format("15:04")
		}
		data.Days = append(data.Days, models.HeatmapDay{
			Date: date, Count: t.Count, Commits: t.Commits, PrIssue: t.PrIssue,
			Level: heatLevel(t.Count), LastTime: last,
		})
		data.Total += t.Count
	}
	data.ActiveDays = len(data.Days)
	sort.Slice(data.Days, func(i, j int) bool { return data.Days[i].Date < data.Days[j].Date })
	return data
}

func heatLevel(count int) int {
	switch {
	case count <= 0:
		return 0
	case count == 1:
		return 1
	case count <= 3:
		return 2
	case count <= 6:
		return 3
	default:
		return 4
	}
}

// GetDailyRecord returns the grouped activity details for a date.
func (a *App) GetDailyRecord(date, repo string) models.DailyRecord {
	rec := models.DailyRecord{Date: date, Groups: []models.DailyGroup{}}
	acts, err := a.store.ListActivitiesByDate(date, repo)
	if err != nil {
		return rec
	}
	rec.TotalCount = len(acts)
	byRepo := map[string][]models.Activity{}
	for _, act := range acts {
		byRepo[act.RepoFullName] = append(byRepo[act.RepoFullName], act)
	}
	repos := make([]string, 0, len(byRepo))
	for r := range byRepo {
		repos = append(repos, r)
	}
	sort.Strings(repos)
	for _, r := range repos {
		list := byRepo[r]
		first, last := "", ""
		if t, ok := parseLocalTime(list[0].OccurredAt); ok {
			first = t.Format("15:04")
		}
		if t, ok := parseLocalTime(list[len(list)-1].OccurredAt); ok {
			last = t.Format("15:04")
		}
		rec.Groups = append(rec.Groups, models.DailyGroup{
			RepoFullName: r, Count: len(list), FirstTime: first, LastTime: last, Activities: list,
		})
	}
	return rec
}

func parseLocalTime(ts string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return time.Time{}, false
	}
	return t.In(time.Local), true
}

// GetRecentDates returns recent dates that have activity.
func (a *App) GetRecentDates(repo string, limit int) []models.DateCount {
	dates, err := a.store.RecentDates(repo, limit)
	if err != nil {
		return []models.DateCount{}
	}
	return dates
}

// GetTrackedItems returns PR or issue snapshots.
func (a *App) GetTrackedItems(repo, itemType string) []models.TrackedItem {
	items, err := a.store.ListTrackedItems(repo, itemType)
	if err != nil {
		return []models.TrackedItem{}
	}
	return items
}

// GetProjectItems returns Projects v2 cards.
func (a *App) GetProjectItems() []models.ProjectItem {
	items, err := a.store.ListProjectItems()
	if err != nil {
		return []models.ProjectItem{}
	}
	return items
}

// GetContributorRanking returns a repository's complete contributor ranking, or
// one independent ranking per enabled repository when repo is empty.
func (a *App) GetContributorRanking(repo string) models.ContributorRanking {
	repo = strings.TrimSpace(repo)
	viewer := a.currentViewerLogin()
	if repo != "" {
		records, err := a.store.ListContributorRecords(repo)
		if err != nil {
			return models.ContributorRanking{Scope: repo, Items: []models.Contributor{}, Viewer: viewer}
		}
		ranking := buildRepoContributorRanking(repo, records, viewer)
		ranking.SyncedAt = a.store.ContributorsSyncedAt(repo)
		return ranking
	}

	ranking := models.ContributorRanking{
		Scope:  "",
		Viewer: viewer,
		Items:  []models.Contributor{},
		Groups: []models.ContributorRepoRanking{},
	}
	repos, err := a.store.ListRepos()
	if err != nil {
		return ranking
	}
	for _, repoInfo := range repos {
		if !repoInfo.Enabled {
			continue
		}
		records, err := a.store.ListContributorRecords(repoInfo.FullName)
		if err != nil || len(records) == 0 {
			continue
		}
		group := buildRepoContributorRanking(repoInfo.FullName, records, viewer)
		group.SyncedAt = a.store.ContributorsSyncedAt(repoInfo.FullName)
		ranking.Groups = append(ranking.Groups, models.ContributorRepoRanking{
			RepoFullName:       repoInfo.FullName,
			TotalContributors:  group.TotalContributors,
			TotalContributions: group.TotalContributions,
			SyncedAt:           group.SyncedAt,
			ViewerRank:         group.ViewerRank,
			Items:              group.Items,
		})
		ranking.TotalContributors += group.TotalContributors
		ranking.TotalContributions += group.TotalContributions
	}
	ranking.SyncedAt = a.store.ContributorsSyncedAt("")
	return ranking
}

func (a *App) currentViewerLogin() string {
	a.mu.Lock()
	viewer := a.viewerLogin
	a.mu.Unlock()
	if viewer == "" {
		viewer = auth.LoadStatus().Account
	}
	return viewer
}

func buildRepoContributorRanking(repo string, records []store.ContributorRecord, viewer string) models.ContributorRanking {
	ranking := models.ContributorRanking{Scope: repo, Items: []models.Contributor{}, Viewer: viewer}
	byKey := map[string]*models.Contributor{}
	order := []string{}
	for _, rec := range records {
		key := rec.Key
		if key == "" {
			if rec.Login != "" {
				key = "user:" + strings.ToLower(rec.Login)
			} else {
				key = "anon:" + strings.ToLower(rec.Name)
			}
		}
		item, ok := byKey[key]
		if !ok {
			item = &models.Contributor{
				Key: key, Login: rec.Login, Name: rec.Name, AvatarURL: rec.AvatarURL,
				ProfileURL: rec.ProfileURL, IsAnonymous: rec.IsAnonymous, Role: rec.Role,
				RepoFullName: rec.RepoFullName,
			}
			byKey[key] = item
			order = append(order, key)
		} else {
			if item.Login == "" {
				item.Login = rec.Login
			}
			if item.Name == "" {
				item.Name = rec.Name
			}
			if item.AvatarURL == "" {
				item.AvatarURL = rec.AvatarURL
			}
			if item.ProfileURL == "" {
				item.ProfileURL = rec.ProfileURL
			}
			if item.Role == "" {
				item.Role = rec.Role
			}
		}
		item.Contributions += rec.Contributions
	}

	items := make([]models.Contributor, 0, len(order))
	for _, key := range order {
		items = append(items, *byKey[key])
	}
	gh.SortContributors(items)
	gh.AssignRanks(items)

	ranking.Items = items
	ranking.TotalContributors = len(items)
	for i := range items {
		ranking.TotalContributions += items[i].Contributions
		if viewer != "" && strings.EqualFold(items[i].Login, viewer) && ranking.ViewerRank == 0 {
			ranking.ViewerRank = items[i].Rank
		}
	}
	return ranking
}

// OpenURL opens a GitHub link in the system default browser.
func (a *App) OpenURL(url string) error {
	u := strings.TrimSpace(url)
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return fmt.Errorf("不支持的链接: %s", u)
	}
	if a.ctx == nil {
		return fmt.Errorf("应用程序尚未就绪")
	}
	runtime.BrowserOpenURL(a.ctx, u)
	return nil
}

// CopyText copies text to the system clipboard.
func (a *App) CopyText(text string) error {
	if a.ctx == nil {
		return fmt.Errorf("应用程序尚未就绪")
	}
	return runtime.ClipboardSetText(a.ctx, text)
}
