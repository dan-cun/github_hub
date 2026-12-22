package gh

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gh-dash-desktop/internal/config"
	"gh-dash-desktop/internal/models"
	"gh-dash-desktop/internal/store"
)

// ProgressFunc receives sync progress updates (forwarded to Wails events).
type ProgressFunc func(models.SyncProgress)

// Syncer orchestrates GraphQL v4 sync into SQLite.
type Syncer struct {
	client   *Client
	store    *store.Store
	cfg      *config.Config
	progress ProgressFunc
	now      func() time.Time
}

// NewSyncer creates a Syncer.
func NewSyncer(client *Client, st *store.Store, cfg *config.Config, progress ProgressFunc) *Syncer {
	if progress == nil {
		progress = func(models.SyncProgress) {}
	}
	return &Syncer{client: client, store: st, cfg: cfg, progress: progress, now: time.Now}
}

func (s *Syncer) emit(p models.SyncProgress) { s.progress(p) }

type itemAccum struct {
	item     models.TrackedItem
	sections map[string]bool
}

// Sync runs a full or incremental sync depending on stored cursors.
func (s *Syncer) Sync(ctx context.Context) (models.SyncSummary, error) {
	start := s.now()
	nowStr := start.UTC().Format(time.RFC3339)
	summary := models.SyncSummary{Warnings: []string{}, SyncedAt: nowStr}

	s.emit(models.SyncProgress{Phase: "init", Message: "读取 GitHub 账号信息..."})
	var vr viewerResp
	if err := s.client.Do(ctx, viewerQuery, nil, &vr); err != nil {
		return summary, fmt.Errorf("query viewer: %w", err)
	}
	viewerID, viewerLogin := vr.Viewer.ID, vr.Viewer.Login

	repos, err := s.store.ListRepos()
	if err != nil {
		return summary, err
	}
	enabled := make([]models.Repo, 0, len(repos))
	enabledNames := make([]string, 0, len(repos))
	for _, r := range repos {
		if r.Enabled {
			enabled = append(enabled, r)
			enabledNames = append(enabledNames, r.FullName)
		}
	}
	summary.Repos = len(enabled)

	yearStartLocal := time.Date(start.Year(), 1, 1, 0, 0, 0, 0, time.Local)
	yearStartUTC := yearStartLocal.UTC()

	sinceFor := func(scope string) time.Time {
		st, err := s.store.GetSyncState(scope)
		if err == nil && st.LastSyncedAt != "" {
			if t, err := time.Parse(time.RFC3339, st.LastSyncedAt); err == nil {
				t = t.Add(-10 * time.Minute)
				if t.Before(yearStartUTC) {
					return yearStartUTC
				}
				return t
			}
		}
		return yearStartUTC
	}
	cutoffFor := func(scope string) time.Time {
		since := sinceFor(scope)
		if since.Before(yearStartUTC) {
			return yearStartUTC
		}
		return since
	}
	markSuccess := func(scope string) {
		_ = s.store.SetSyncState(models.SyncState{ScopeKey: scope, LastSyncedAt: nowStr, Status: "success"})
	}
	markError := func(scope string, err error) {
		prev, _ := s.store.GetSyncState(scope)
		_ = s.store.SetSyncState(models.SyncState{ScopeKey: scope, LastSyncedAt: prev.LastSyncedAt,
			LastCursor: prev.LastCursor, Status: "error", ErrorMessage: err.Error()})
	}

	// Probe Projects v2 scope; missing scope must not block other syncs.
	projectScopeOK := true
	var probe projectsResp
	if err := s.client.Do(ctx, `query { viewer { projectsV2(first: 1) { nodes { id } } } }`, nil, &probe); err != nil {
		projectScopeOK = false
		summary.ProjectScopeMissing = true
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.IsScopeError() {
			summary.Warnings = append(summary.Warnings, "缺少 read:project 权限，已跳过 Projects v2 同步。可执行 gh auth refresh -s read:project 后重试。")
		} else {
			summary.Warnings = append(summary.Warnings, "Projects v2 无法使用: "+err.Error())
		}
	}

	if len(enabledNames) == 0 {
		summary.Warnings = append(summary.Warnings, "没有启用的追踪仓库，请在仓库管理中启用或新增仓库。")
		s.finish(&summary, start)
		return summary, nil
	}

	// 1. Default-branch commits authored by viewer.
	s.emit(models.SyncProgress{Phase: "commits", Message: "同步默认分支提交...", Current: 0, Total: len(enabled)})
	for i, repo := range enabled {
		if ctx.Err() != nil {
			return summary, ctx.Err()
		}
		scope := "commits:" + repo.FullName
		acts, branch, err := s.syncRepoCommits(ctx, repo, viewerID, sinceFor(scope), yearStartUTC)
		if err != nil {
			markError(scope, err)
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("%s 默认分支提交同步失败: %v", repo.FullName, err))
			if isRateLimit(err) {
				break
			}
			continue
		}
		if err := s.store.UpsertActivities(acts); err != nil {
			markError(scope, err)
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("%s 提交入库失败: %v", repo.FullName, err))
			continue
		}
		_ = s.store.SetRepoMeta(repo.FullName, branch, nowStr)
		markSuccess(scope)
		summary.Commits += len(acts)
		s.emit(models.SyncProgress{Phase: "commits", Message: fmt.Sprintf("已同步 %s 提交", repo.FullName),
			Current: i + 1, Total: len(enabled)})
	}

	accums := map[string]*itemAccum{}
	getAccum := func(it models.TrackedItem) *itemAccum {
		if a, ok := accums[it.ID]; ok {
			a.item = it
			return a
		}
		a := &itemAccum{item: it, sections: map[string]bool{}}
		accums[it.ID] = a
		return a
	}

	// 2. PRs authored by viewer (all states) + their branch commits.
	s.emit(models.SyncProgress{Phase: "prs", Message: "同步我的 PR 及分支提交..."})
	prScope := "prs:mine"
	prActs, prItems, err := s.syncMyPRs(ctx, viewerLogin, enabledNames, sinceFor(prScope), cutoffFor(prScope), projectScopeOK, getAccum)
	if err != nil {
		markError(prScope, err)
		summary.Warnings = append(summary.Warnings, "PR 同步失败: "+err.Error())
	} else {
		if err := s.store.UpsertActivities(prActs); err != nil {
			summary.Warnings = append(summary.Warnings, "PR 活动入库失败: "+err.Error())
		} else {
			summary.Commits += countCommits(prActs)
			summary.PRs += len(prItems)
			markSuccess(prScope)
		}
	}

	// 3. Issues authored by viewer (all states).
	s.emit(models.SyncProgress{Phase: "issues", Message: "同步我的 Issue..."})
	issueScope := "issues:mine"
	issueActs, issueItems, err := s.syncMyIssues(ctx, enabledNames, sinceFor(issueScope), cutoffFor(issueScope), getAccum)
	if err != nil {
		markError(issueScope, err)
		summary.Warnings = append(summary.Warnings, "Issue 同步失败: "+err.Error())
	} else {
		if err := s.store.UpsertActivities(issueActs); err != nil {
			summary.Warnings = append(summary.Warnings, "Issue 活动入库失败: "+err.Error())
		} else {
			summary.Issues += len(issueItems)
			markSuccess(issueScope)
		}
	}

	// 4. Reviews authored by viewer.
	s.emit(models.SyncProgress{Phase: "reviews", Message: "同步我的评审记录..."})
	reviewScope := "reviews:mine"
	reviewActs, err := s.syncMyReviews(ctx, viewerLogin, enabledNames, sinceFor(reviewScope), cutoffFor(reviewScope))
	if err != nil {
		markError(reviewScope, err)
		summary.Warnings = append(summary.Warnings, "Review 同步失败: "+err.Error())
	} else {
		if err := s.store.UpsertActivities(reviewActs); err != nil {
			summary.Warnings = append(summary.Warnings, "Review 活动入库失败: "+err.Error())
		} else {
			summary.Reviews += len(reviewActs)
			markSuccess(reviewScope)
		}
	}

	// 5. Section queries (config.yml prSections / issuesSections).
	if err := s.store.ClearSectionTitles(enabledNames); err != nil {
		summary.Warnings = append(summary.Warnings, "清理分区归属失败: "+err.Error())
	}
	sectionLimit := 50
	for i, sec := range s.cfg.PrSections {
		if ctx.Err() != nil {
			return summary, ctx.Err()
		}
		q := buildSearchQuery(sec.Filters, enabledNames, true)
		var resp prSearchResp
		if err := s.client.Do(ctx, fmt.Sprintf(sectionPRQueryTemplate, projectItemsFragmentIf(projectScopeOK)), map[string]any{"q": q, "first": sectionLimit}, &resp); err != nil {
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("PR 分区 %q 同步失败: %v", sec.Title, err))
			if isRateLimit(err) {
				break
			}
			continue
		}
		for _, pr := range resp.Search.Nodes {
			it := prToTrackedItem(pr)
			if it.ID == "" {
				continue
			}
			a := getAccum(it)
			a.sections[sec.Title] = true
			if projectScopeOK {
				_ = s.store.UpsertProjectItems(projectItemsFromPR(pr))
			}
		}
		s.emit(models.SyncProgress{Phase: "sections", Message: fmt.Sprintf("已同步 PR 分区 %s", sec.Title),
			Current: i + 1, Total: len(s.cfg.PrSections) + len(s.cfg.IssuesSections)})
	}
	for i, sec := range s.cfg.IssuesSections {
		if ctx.Err() != nil {
			return summary, ctx.Err()
		}
		q := buildSearchQuery(sec.Filters, enabledNames, false)
		var resp issueSearchResp
		if err := s.client.Do(ctx, fmt.Sprintf(sectionIssueQueryTemplate, projectItemsFragmentIf(projectScopeOK)), map[string]any{"q": q, "first": sectionLimit}, &resp); err != nil {
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("Issue 分区 %q 同步失败: %v", sec.Title, err))
			if isRateLimit(err) {
				break
			}
			continue
		}
		for _, iss := range resp.Search.Nodes {
			it := issueToTrackedItem(iss)
			if it.ID == "" {
				continue
			}
			a := getAccum(it)
			a.sections[sec.Title] = true
			if projectScopeOK {
				_ = s.store.UpsertProjectItems(projectItemsFromIssue(iss))
			}
		}
		s.emit(models.SyncProgress{Phase: "sections", Message: fmt.Sprintf("已同步 Issue 分区 %s", sec.Title),
			Current: len(s.cfg.PrSections) + i + 1, Total: len(s.cfg.PrSections) + len(s.cfg.IssuesSections)})
	}

	// Persist accumulated tracked items with merged section titles.
	batch := make([]models.TrackedItem, 0, len(accums))
	for _, a := range accums {
		titles := make([]string, 0, len(a.sections))
		for t := range a.sections {
			titles = append(titles, t)
		}
		a.item.SectionTitles = titles
		batch = append(batch, a.item)
	}
	if err := s.store.UpsertTrackedItems(batch); err != nil {
		summary.Warnings = append(summary.Warnings, "任务快照入库失败: "+err.Error())
	}

	// 6. Projects v2 (viewer projects + items).
	if projectScopeOK {
		s.emit(models.SyncProgress{Phase: "projects", Message: "同步 Projects v2 任务进度..."})
		nProj, nItems, err := s.syncProjects(ctx)
		if err != nil {
			markError("projects", err)
			var apiErr *APIError
			if errors.As(err, &apiErr) && apiErr.IsScopeError() {
				summary.ProjectScopeMissing = true
			}
			summary.Warnings = append(summary.Warnings, "Projects v2 同步失败: "+err.Error())
		} else {
			summary.Projects = nProj
			summary.ProjectItems = nItems
			markSuccess("projects")
		}
	}

	// 7. Full contributor rankings via REST API pagination.
	s.emit(models.SyncProgress{Phase: "contributors", Message: "同步贡献者排名...", Current: 0, Total: len(enabled)})
	var asfData *asfDirectoryData
	for _, repo := range enabled {
		if !strings.EqualFold(repo.Owner, "apache") {
			continue
		}
		data, err := s.client.fetchASFData(ctx, s.now())
		if err != nil {
			if data == nil {
				summary.Warnings = append(summary.Warnings, "角色信息同步失败，本次跳过身份标注: "+err.Error())
			} else {
				asfData = data
				summary.Warnings = append(summary.Warnings, "角色信息更新失败，已使用缓存: "+err.Error())
			}
		} else {
			asfData = data
		}
		break
	}
	for i, repo := range enabled {
		if ctx.Err() != nil {
			return summary, ctx.Err()
		}
		scope := "contributors:" + repo.FullName
		rows, err := s.client.FetchContributors(ctx, repo.FullName)
		if err != nil {
			markError(scope, err)
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("%s 贡献者同步失败: %v", repo.FullName, err))
			if isRateLimit(err) {
				break
			}
			continue
		}
		records := s.buildContributorRecords(ctx, repo, rows, asfData, nowStr)
		if err := s.store.ReplaceContributors(repo.FullName, records, nowStr); err != nil {
			markError(scope, err)
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("%s 贡献者入库失败: %v", repo.FullName, err))
			continue
		}
		markSuccess(scope)
		summary.Contributors += len(records)
		s.emit(models.SyncProgress{Phase: "contributors", Message: fmt.Sprintf("已同步 %s 贡献者 %d 人", repo.FullName, len(records)),
			Current: i + 1, Total: len(enabled)})
	}

	s.finish(&summary, start)
	return summary, nil
}

const (
	identityCacheTTL       = 7 * 24 * time.Hour
	maxEmailLookupsPerRepo = 50
)

func (s *Syncer) buildContributorRecords(ctx context.Context, repo models.Repo, rows []models.Contributor, asfData *asfDirectoryData, nowStr string) []store.ContributorRecord {
	records := make([]store.ContributorRecord, 0, len(rows))
	if len(rows) == 0 {
		return records
	}
	var dir *roleDirectory
	if strings.EqualFold(repo.Owner, "apache") {
		dir = buildRoleDirectory(repo.Name, asfData)
	}
	if dir == nil {
		for _, r := range rows {
			records = append(records, contributorRecord(r))
		}
		return records
	}

	assigneeNames, _ := s.client.FetchAssignableUserNames(ctx, repo.FullName)
	cachedIdentities, _ := s.store.ListContributorIdentities(repo.FullName)
	now := s.now()
	resolvedUIDs := make([]string, len(rows))
	skipEmail := make([]bool, len(rows))
	emailLogins := []string{}
	emailLoginSet := map[string]bool{}
	unmatchedCount := 0

	for i, r := range rows {
		if r.IsAnonymous || strings.TrimSpace(r.Login) == "" {
			continue
		}
		login := strings.ToLower(strings.TrimSpace(r.Login))
		if strings.HasSuffix(login, "[bot]") {
			continue
		}
		display := assigneeNames[login]
		if display == "" {
			display = r.Name
		}
		if uid := dir.matchUID(login, display); uid != "" {
			resolvedUIDs[i] = uid
			continue
		}
		if cached, ok := cachedIdentities[login]; ok && identityFresh(cached.ResolvedAt, now) {
			resolvedUIDs[i] = cached.ApacheUID
			skipEmail[i] = true
			continue
		}
		unmatchedCount++
		_, isAssignee := assigneeNames[login]
		if !isAssignee && unmatchedCount > maxEmailLookupsPerRepo {
			continue
		}
		if !emailLoginSet[login] {
			emailLoginSet[login] = true
			emailLogins = append(emailLogins, login)
		}
	}

	if len(emailLogins) > 0 {
		emailResults := s.client.FetchCommitAuthorEmails(ctx, repo.FullName, emailLogins)
		identityUpdates := make([]store.ContributorIdentity, 0, len(emailResults))
		for i, r := range rows {
			if resolvedUIDs[i] != "" || skipEmail[i] || r.IsAnonymous || strings.TrimSpace(r.Login) == "" {
				continue
			}
			login := strings.ToLower(strings.TrimSpace(r.Login))
			if !emailLoginSet[login] {
				continue
			}
			res, ok := emailResults[login]
			if !ok {
				continue
			}
			uid := apacheUIDFromEmail(res.Email)
			resolvedUIDs[i] = uid
			identityUpdates = append(identityUpdates, store.ContributorIdentity{
				Login: login, ApacheUID: uid, ResolvedAt: nowStr,
			})
		}
		if err := s.store.UpsertContributorIdentities(repo.FullName, identityUpdates); err != nil {
			// Identity cache failure only costs extra lookups next sync.
		}
	}

	for i := range rows {
		rows[i].Role = dir.roleForUID(resolvedUIDs[i])
		records = append(records, contributorRecord(rows[i]))
	}
	return records
}

func contributorRecord(r models.Contributor) store.ContributorRecord {
	return store.ContributorRecord{
		Key: r.Key, Login: r.Login, Name: r.Name, AvatarURL: r.AvatarURL,
		ProfileURL: r.ProfileURL, Contributions: r.Contributions, IsAnonymous: r.IsAnonymous,
		Role: r.Role,
	}
}

func identityFresh(resolvedAt string, now time.Time) bool {
	if strings.TrimSpace(resolvedAt) == "" {
		return false
	}
	t, err := time.Parse(time.RFC3339, resolvedAt)
	if err != nil {
		return false
	}
	age := now.Sub(t)
	return age >= 0 && age < identityCacheTTL
}

func (s *Syncer) finish(summary *models.SyncSummary, start time.Time) {
	summary.DurationMs = time.Since(start).Milliseconds()
	_ = s.store.SetSyncState(models.SyncState{ScopeKey: "sync:meta", LastSyncedAt: summary.SyncedAt, Status: "success"})
	s.emit(models.SyncProgress{Phase: "done", Message: "同步完成", Done: true, Current: 1, Total: 1})
}

func (s *Syncer) syncRepoCommits(ctx context.Context, repo models.Repo, viewerID string, since, yearStartUTC time.Time) ([]models.Activity, string, error) {
	owner, name, ok := config.SplitRepo(repo.FullName)
	if !ok {
		return nil, "", fmt.Errorf("invalid repo %q", repo.FullName)
	}
	out := []models.Activity{}
	branch := repo.DefaultBranch
	cursor := ""
	for page := 0; page < 20; page++ {
		vars := map[string]any{
			"owner": owner, "name": name, "authorId": viewerID,
			"since": since.UTC().Format(time.RFC3339), "cursor": nil,
		}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		var resp repoCommitsResp
		if err := s.client.Do(ctx, repoCommitsQuery, vars, &resp); err != nil {
			return out, branch, err
		}
		ref := resp.Repository.DefaultBranchRef
		if ref == nil || ref.Target == nil {
			break
		}
		if ref.Name != "" {
			branch = ref.Name
		}
		for _, c := range ref.Target.History.Nodes {
			occurred, ok := parseTS(c.CommittedDate)
			if !ok || occurred.Before(yearStartUTC) {
				continue
			}
			act := commitActivity(repo.FullName, c)
			if act.ID != "" {
				out = append(out, act)
			}
		}
		if !ref.Target.History.PageInfo.HasNextPage || ref.Target.History.PageInfo.EndCursor == "" {
			break
		}
		cursor = ref.Target.History.PageInfo.EndCursor
	}
	return out, branch, nil
}

func (s *Syncer) syncMyPRs(ctx context.Context, viewerLogin string, repos []string, since, cutoff time.Time, projectScopeOK bool, getAccum func(models.TrackedItem) *itemAccum) ([]models.Activity, []models.TrackedItem, error) {
	q := buildSearchQuery("is:pr author:@me", repos, true) + " updated:>=" + searchDate(since)
	acts := []models.Activity{}
	items := []models.TrackedItem{}
	cursor := ""
	for page := 0; page < 10; page++ {
		vars := map[string]any{"q": q, "first": 50, "cursor": nil}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		var resp prSearchResp
		if err := s.client.Do(ctx, myPRsQuery, vars, &resp); err != nil {
			return acts, items, err
		}
		for _, pr := range resp.Search.Nodes {
			it := prToTrackedItem(pr)
			if it.ID == "" {
				continue
			}
			items = append(items, it)
			if getAccum != nil {
				getAccum(it)
			}
			repo := it.RepoFullName
			if createdAt, ok := parseTS(pr.CreatedAt); ok && !createdAt.Before(cutoff) {
				acts = append(acts, prEventActivity(pr, repo, "pr_opened", createdAt))
			}
			if mergedAt, ok := parseTS(pr.MergedAt); ok && !mergedAt.Before(cutoff) {
				acts = append(acts, prEventActivity(pr, repo, "pr_merged", mergedAt))
			}
			if pr.State == "OPEN" || pr.State == "MERGED" {
				for _, cn := range pr.Commits.Nodes {
					occurred, ok := parseTS(cn.Commit.CommittedDate)
					if !ok || occurred.Before(cutoff) {
						continue
					}
					act := commitActivity(repo, commitNode{
						OID: cn.Commit.OID, CommittedDate: cn.Commit.CommittedDate,
						MessageHeadline: cn.Commit.MessageHeadline, MessageBody: cn.Commit.MessageBody,
						URL: cn.Commit.URL, Additions: cn.Commit.Additions, Deletions: cn.Commit.Deletions,
					})
					if act.ID != "" {
						acts = append(acts, act)
					}
				}
			}
		}
		if !resp.Search.PageInfo.HasNextPage || resp.Search.PageInfo.EndCursor == "" {
			break
		}
		cursor = resp.Search.PageInfo.EndCursor
	}
	_ = viewerLogin
	return acts, items, nil
}

func (s *Syncer) syncMyIssues(ctx context.Context, repos []string, since, cutoff time.Time, getAccum func(models.TrackedItem) *itemAccum) ([]models.Activity, []models.TrackedItem, error) {
	q := buildSearchQuery("is:issue author:@me", repos, false) + " updated:>=" + searchDate(since)
	acts := []models.Activity{}
	items := []models.TrackedItem{}
	cursor := ""
	for page := 0; page < 10; page++ {
		vars := map[string]any{"q": q, "first": 50, "cursor": nil}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		var resp issueSearchResp
		if err := s.client.Do(ctx, myIssuesQuery, vars, &resp); err != nil {
			return acts, items, err
		}
		for _, iss := range resp.Search.Nodes {
			it := issueToTrackedItem(iss)
			if it.ID == "" {
				continue
			}
			items = append(items, it)
			if getAccum != nil {
				getAccum(it)
			}
			repo := it.RepoFullName
			if createdAt, ok := parseTS(iss.CreatedAt); ok && !createdAt.Before(cutoff) {
				acts = append(acts, issueEventActivity(iss, repo, "issue_opened", createdAt))
			}
			if closedAt, ok := parseTS(iss.ClosedAt); ok && !closedAt.Before(cutoff) {
				acts = append(acts, issueEventActivity(iss, repo, "issue_closed", closedAt))
			}
		}
		if !resp.Search.PageInfo.HasNextPage || resp.Search.PageInfo.EndCursor == "" {
			break
		}
		cursor = resp.Search.PageInfo.EndCursor
	}
	return acts, items, nil
}

func (s *Syncer) syncMyReviews(ctx context.Context, viewerLogin string, repos []string, since, cutoff time.Time) ([]models.Activity, error) {
	q := buildSearchQuery("is:pr reviewed-by:@me", repos, true) + " updated:>=" + searchDate(since)
	acts := []models.Activity{}
	cursor := ""
	for page := 0; page < 10; page++ {
		vars := map[string]any{"q": q, "first": 50, "cursor": nil}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		var resp reviewSearchResp
		if err := s.client.Do(ctx, myReviewsQuery, vars, &resp); err != nil {
			return acts, err
		}
		for _, pr := range resp.Search.Nodes {
			repo := pr.Repository.NameWithOwner
			if repo == "" || pr.Number == 0 {
				continue
			}
			for _, rv := range pr.Reviews.Nodes {
				if rv.Author == nil || !strings.EqualFold(rv.Author.Login, viewerLogin) {
					continue
				}
				submitted, ok := parseTS(rv.SubmittedAt)
				if !ok || submitted.Before(cutoff) {
					continue
				}
				acts = append(acts, models.Activity{
					ID:           fmt.Sprintf("review:%s#%d:%s", strings.ToLower(repo), pr.Number, rv.SubmittedAt),
					RepoFullName: repo,
					ActivityType: "review",
					OccurredAt:   submitted.UTC().Format(time.RFC3339),
					ActivityDate: localDate(submitted),
					Title:        pr.Title,
					Summary:      "Review " + rv.State,
					RefID:        fmt.Sprintf("#%d", pr.Number),
					URL:          pr.URL,
				})
			}
		}
		if !resp.Search.PageInfo.HasNextPage || resp.Search.PageInfo.EndCursor == "" {
			break
		}
		cursor = resp.Search.PageInfo.EndCursor
	}
	return acts, nil
}

func (s *Syncer) syncProjects(ctx context.Context) (int, int, error) {
	cursor := ""
	projects := 0
	items := 0
	for page := 0; page < 10; page++ {
		vars := map[string]any{"first": 20, "cursor": nil}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		var resp projectsResp
		if err := s.client.Do(ctx, projectsV2Query, vars, &resp); err != nil {
			return projects, items, err
		}
		for _, p := range resp.Viewer.ProjectsV2.Nodes {
			projects++
			batch := make([]models.ProjectItem, 0, len(p.Items.Nodes))
			for _, it := range p.Items.Nodes {
				pi := models.ProjectItem{ID: it.ID, ProjectID: p.ID, ProjectTitle: p.Title}
				if it.Content != nil {
					pi.ContentType = it.Content.Typename
					pi.ContentNumber = it.Content.Number
					pi.Title = it.Content.Title
					pi.URL = it.Content.URL
					pi.UpdatedAt = it.Content.UpdatedAt
					if it.Content.Repository != nil {
						pi.RepoFullName = it.Content.Repository.NameWithOwner
					}
				}
				pi.StatusName, pi.Priority, pi.Iteration = extractProjectFields(it.FieldValues.Nodes)
				batch = append(batch, pi)
			}
			if err := s.store.DeleteProjectItemsForProject(p.ID); err != nil {
				return projects, items, err
			}
			if err := s.store.UpsertProjectItems(batch); err != nil {
				return projects, items, err
			}
			items += len(batch)
		}
		if !resp.Viewer.ProjectsV2.PageInfo.HasNextPage || resp.Viewer.ProjectsV2.PageInfo.EndCursor == "" {
			break
		}
		cursor = resp.Viewer.ProjectsV2.PageInfo.EndCursor
	}
	return projects, items, nil
}

func commitActivity(repoFullName string, c commitNode) models.Activity {
	occurred, err := time.Parse(time.RFC3339, c.CommittedDate)
	if err != nil || c.OID == "" {
		return models.Activity{}
	}
	title := strings.TrimSpace(c.MessageHeadline)
	if title == "" {
		title = firstLine(c.MessageBody)
	}
	ref := c.OID
	if len(ref) > 7 {
		ref = ref[:7]
	}
	return models.Activity{
		ID:           "commit:" + c.OID,
		RepoFullName: repoFullName,
		ActivityType: "commit",
		OccurredAt:   occurred.UTC().Format(time.RFC3339),
		ActivityDate: localDate(occurred),
		Title:        title,
		Summary:      truncate(c.MessageBody, 400),
		RefID:        ref,
		Additions:    c.Additions,
		Deletions:    c.Deletions,
		URL:          c.URL,
	}
}

func prEventActivity(pr gqlPR, repo, kind string, occurred time.Time) models.Activity {
	return models.Activity{
		ID:           fmt.Sprintf("pr:%s#%d:%s", strings.ToLower(repo), pr.Number, strings.TrimPrefix(kind, "pr_")),
		RepoFullName: repo,
		ActivityType: kind,
		OccurredAt:   occurred.UTC().Format(time.RFC3339),
		ActivityDate: localDate(occurred),
		Title:        pr.Title,
		Summary:      fmt.Sprintf("PR #%d %s", pr.Number, strings.TrimPrefix(kind, "pr_")),
		RefID:        fmt.Sprintf("#%d", pr.Number),
		Additions:    pr.Additions,
		Deletions:    pr.Deletions,
		URL:          pr.URL,
	}
}

func issueEventActivity(iss gqlIssue, repo, kind string, occurred time.Time) models.Activity {
	return models.Activity{
		ID:           fmt.Sprintf("issue:%s#%d:%s", strings.ToLower(repo), iss.Number, strings.TrimPrefix(kind, "issue_")),
		RepoFullName: repo,
		ActivityType: kind,
		OccurredAt:   occurred.UTC().Format(time.RFC3339),
		ActivityDate: localDate(occurred),
		Title:        iss.Title,
		Summary:      fmt.Sprintf("Issue #%d %s", iss.Number, strings.TrimPrefix(kind, "issue_")),
		RefID:        fmt.Sprintf("#%d", iss.Number),
		URL:          iss.URL,
	}
}

func prToTrackedItem(pr gqlPR) models.TrackedItem {
	repo := pr.Repository.NameWithOwner
	if repo == "" || pr.Number == 0 {
		return models.TrackedItem{}
	}
	author := ""
	if pr.Author != nil {
		author = pr.Author.Login
	}
	ci := "NONE"
	if n := len(pr.Commits.Nodes); n > 0 {
		if sc := pr.Commits.Nodes[n-1].Commit.StatusCheckRollup; sc != nil {
			ci = mapCIStatus(sc.State)
		}
	}
	return models.TrackedItem{
		ID:             fmt.Sprintf("pr:%s#%d", strings.ToLower(repo), pr.Number),
		RepoFullName:   repo,
		ItemType:       "pr",
		Number:         pr.Number,
		Title:          pr.Title,
		State:          pr.State,
		IsDraft:        pr.IsDraft,
		Author:         author,
		ReviewDecision: pr.ReviewDecision,
		CiStatus:       ci,
		Labels:         labelNames(pr.Labels),
		Additions:      pr.Additions,
		Deletions:      pr.Deletions,
		URL:            pr.URL,
		CreatedAt:      pr.CreatedAt,
		UpdatedAt:      pr.UpdatedAt,
	}
}

func issueToTrackedItem(iss gqlIssue) models.TrackedItem {
	repo := iss.Repository.NameWithOwner
	if repo == "" || iss.Number == 0 {
		return models.TrackedItem{}
	}
	author := ""
	if iss.Author != nil {
		author = iss.Author.Login
	}
	return models.TrackedItem{
		ID:           fmt.Sprintf("issue:%s#%d", strings.ToLower(repo), iss.Number),
		RepoFullName: repo,
		ItemType:     "issue",
		Number:       iss.Number,
		Title:        iss.Title,
		State:        iss.State,
		Author:       author,
		CiStatus:     "NONE",
		Labels:       labelNames(iss.Labels),
		URL:          iss.URL,
		CreatedAt:    iss.CreatedAt,
		UpdatedAt:    iss.UpdatedAt,
	}
}

func projectItemsFromPR(pr gqlPR) []models.ProjectItem {
	repo := pr.Repository.NameWithOwner
	if repo == "" {
		return nil
	}
	return projectItemsFromConn(pr.ProjectItems, "PullRequest", repo, pr.Number, pr.Title, pr.URL, pr.UpdatedAt)
}

func projectItemsFromIssue(iss gqlIssue) []models.ProjectItem {
	repo := iss.Repository.NameWithOwner
	if repo == "" {
		return nil
	}
	return projectItemsFromConn(iss.ProjectItems, "Issue", repo, iss.Number, iss.Title, iss.URL, iss.UpdatedAt)
}

func projectItemsFromConn(conn projectItemsConn, contentType, repo string, number int, title, url, updatedAt string) []models.ProjectItem {
	out := make([]models.ProjectItem, 0, len(conn.Nodes))
	for _, n := range conn.Nodes {
		status, priority, iteration := extractProjectFields(n.FieldValues.Nodes)
		out = append(out, models.ProjectItem{
			ID:            n.ID,
			ProjectID:     n.Project.ID,
			ProjectTitle:  n.Project.Title,
			RepoFullName:  repo,
			ContentType:   contentType,
			ContentNumber: number,
			Title:         title,
			StatusName:    status,
			Priority:      priority,
			Iteration:     iteration,
			URL:           url,
			UpdatedAt:     updatedAt,
		})
	}
	return out
}

func buildSearchQuery(filters string, repos []string, isPR bool) string {
	q := strings.TrimSpace(filters)
	if !strings.Contains(q, "repo:") {
		for _, r := range repos {
			q += " repo:" + r
		}
	}
	if isPR && !strings.Contains(q, "is:pr") {
		q += " is:pr"
	}
	if !isPR && !strings.Contains(q, "is:issue") {
		q += " is:issue"
	}
	return strings.TrimSpace(q)
}

func searchDate(t time.Time) string {
	return t.Add(-24 * time.Hour).UTC().Format("2006-01-02")
}

func localDate(t time.Time) string {
	return t.In(time.Local).Format("2006-01-02")
}

func parseTS(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func labelNames(l labelNodes) []string {
	out := make([]string, 0, len(l.Nodes))
	for _, n := range l.Nodes {
		if n.Name != "" {
			out = append(out, n.Name)
		}
	}
	return out
}

func projectItemsFragmentIf(enabled bool) string {
	if enabled {
		return projectItemsFragment
	}
	return ""
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

func countCommits(acts []models.Activity) int {
	n := 0
	for _, a := range acts {
		if a.ActivityType == "commit" {
			n++
		}
	}
	return n
}

func isRateLimit(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.IsRateLimit()
	}
	return false
}
