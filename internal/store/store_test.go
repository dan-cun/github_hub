package store

import (
	"path/filepath"
	"testing"

	"gh-dash-desktop/internal/models"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "tracker.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestReposLifecycle(t *testing.T) {
	s := newTestStore(t)
	if err := s.EnsureRepos([]string{"apache/seatunnel", "apache/shenyu"}); err != nil {
		t.Fatal(err)
	}
	// EnsureRepos is idempotent and preserves enabled flag.
	if err := s.SetRepoEnabled("apache/shenyu", false); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureRepos([]string{"apache/seatunnel", "apache/shenyu"}); err != nil {
		t.Fatal(err)
	}
	repos, err := s.ListRepos()
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 {
		t.Fatalf("repos = %+v", repos)
	}
	if repos[0].FullName != "apache/seatunnel" || !repos[0].Enabled || repos[0].Owner != "apache" || repos[0].Name != "seatunnel" {
		t.Fatalf("unexpected repo: %+v", repos[0])
	}
	if repos[1].FullName != "apache/shenyu" || repos[1].Enabled {
		t.Fatalf("enabled flag should be preserved: %+v", repos[1])
	}
	enabled, _ := s.EnabledRepos()
	if len(enabled) != 1 || enabled[0] != "apache/seatunnel" {
		t.Fatalf("enabled = %v", enabled)
	}

	added, err := s.AddRepo("apache/skywalking")
	if err != nil || added.FullName != "apache/skywalking" {
		t.Fatalf("AddRepo = %+v, %v", added, err)
	}
	if _, err := s.AddRepo("bad"); err == nil {
		t.Fatal("invalid repo should error")
	}
	if err := s.SetRepoMeta("apache/seatunnel", "dev", "2026-12-21T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	repos, _ = s.ListRepos()
	if repos[0].DefaultBranch != "dev" || repos[0].LastSyncedAt == "" {
		t.Fatalf("meta not updated: %+v", repos[0])
	}
	if err := s.RemoveRepo("apache/skywalking"); err != nil {
		t.Fatal(err)
	}
	repos, _ = s.ListRepos()
	if len(repos) != 2 {
		t.Fatalf("after remove: %+v", repos)
	}
}

func TestActivitiesIdempotentAndHeatmapQueries(t *testing.T) {
	s := newTestStore(t)
	acts := []models.Activity{
		{ID: "commit:aaa", RepoFullName: "apache/seatunnel", ActivityType: "commit", OccurredAt: "2026-12-20T06:20:00Z",
			ActivityDate: "2026-12-20", Title: "fix a", RefID: "aaa", Additions: 10, Deletions: 2, URL: "u1"},
		{ID: "commit:bbb", RepoFullName: "apache/seatunnel", ActivityType: "commit", OccurredAt: "2026-12-20T09:05:00Z",
			ActivityDate: "2026-12-20", Title: "fix b", RefID: "bbb", Additions: 5, Deletions: 1, URL: "u2"},
		{ID: "pr:apache/shenyu#12:opened", RepoFullName: "apache/shenyu", ActivityType: "pr_opened",
			OccurredAt: "2026-12-20T10:00:00Z", ActivityDate: "2026-12-20", Title: "PR title", RefID: "#12", URL: "u3"},
		{ID: "commit:ccc", RepoFullName: "apache/shenyu", ActivityType: "commit", OccurredAt: "2025-06-01T01:00:00Z",
			ActivityDate: "2025-06-01", Title: "old", RefID: "ccc"},
	}
	if err := s.UpsertActivities(acts); err != nil {
		t.Fatal(err)
	}
	// Re-upsert same id updates instead of duplicating.
	acts[0].Title = "fix a (amended)"
	if err := s.UpsertActivities(acts[:1]); err != nil {
		t.Fatal(err)
	}

	all, err := s.DailyTotals(2026, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all["2026-12-20"].Count != 3 {
		t.Fatalf("all totals = %+v", all)
	}
	seatunnel, _ := s.DailyTotals(2026, "apache/seatunnel")
	if seatunnel["2026-12-20"].Count != 2 {
		t.Fatalf("seatunnel totals = %+v", seatunnel)
	}
	if seatunnel["2026-12-20"].LastOccurredAt != "2026-12-20T09:05:00Z" {
		t.Fatalf("last occurred = %q", seatunnel["2026-12-20"].LastOccurredAt)
	}

	day, err := s.ListActivitiesByDate("2026-12-20", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(day) != 3 {
		t.Fatalf("day activities = %d", len(day))
	}
	if day[0].RepoFullName != "apache/seatunnel" || day[0].Title != "fix a (amended)" {
		t.Fatalf("unexpected first activity: %+v", day[0])
	}
	// Ordered by repo then occurred_at.
	if day[1].ID != "commit:bbb" || day[2].RepoFullName != "apache/shenyu" {
		t.Fatalf("unexpected order: %+v", day)
	}

	daySeatunnel, _ := s.ListActivitiesByDate("2026-12-20", "apache/seatunnel")
	if len(daySeatunnel) != 2 {
		t.Fatalf("repo day activities = %d", len(daySeatunnel))
	}

	recent, err := s.RecentDates("", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 2 || recent[0].Date != "2026-12-20" || recent[0].Count != 3 || recent[1].Date != "2025-06-01" {
		t.Fatalf("recent = %+v", recent)
	}
	if got := s.LatestActivityTime(""); got != "2026-12-20T10:00:00Z" {
		t.Fatalf("latest = %q", got)
	}
}

func TestTrackedItemsAndProjectItems(t *testing.T) {
	s := newTestStore(t)
	items := []models.TrackedItem{
		{ID: "pr:apache/seatunnel#14134", RepoFullName: "apache/seatunnel", ItemType: "pr", Number: 14134,
			Title: "Dispose SXSSFWorkbook", State: "OPEN", Author: "dan-cun", ReviewDecision: "REVIEW_REQUIRED",
			CiStatus: "SUCCESS", Labels: []string{"bug"}, Additions: 20, Deletions: 5,
			SectionTitles: []string{"My PRs", "SeaTunnel"}, URL: "https://github.com/apache/seatunnel/pull/14134",
			CreatedAt: "2026-12-18T00:00:00Z", UpdatedAt: "2026-12-20T00:00:00Z"},
		{ID: "issue:apache/shenyu#99", RepoFullName: "apache/shenyu", ItemType: "issue", Number: 99,
			Title: "Bug", State: "OPEN", Author: "dan-cun", CiStatus: "NONE", Labels: []string{},
			SectionTitles: []string{"My Issues"}, URL: "u", CreatedAt: "c", UpdatedAt: "2026-12-19T00:00:00Z"},
	}
	if err := s.UpsertTrackedItems(items); err != nil {
		t.Fatal(err)
	}
	// Upsert again with changed state.
	items[0].State = "MERGED"
	if err := s.UpsertTrackedItems(items[:1]); err != nil {
		t.Fatal(err)
	}
	prs, err := s.ListTrackedItems("", "pr")
	if err != nil {
		t.Fatal(err)
	}
	if len(prs) != 1 || prs[0].State != "MERGED" || len(prs[0].Labels) != 1 || len(prs[0].SectionTitles) != 2 {
		t.Fatalf("prs = %+v", prs)
	}
	issues, _ := s.ListTrackedItems("apache/shenyu", "issue")
	if len(issues) != 1 || issues[0].Number != 99 {
		t.Fatalf("issues = %+v", issues)
	}

	projects := []models.ProjectItem{
		{ID: "PVTI_1", ProjectID: "PVT_1", ProjectTitle: "OSS Board", RepoFullName: "apache/seatunnel",
			ContentType: "PullRequest", ContentNumber: 14134, Title: "Dispose", StatusName: "In Review",
			Priority: "High", Iteration: "2026-W51", URL: "purl", UpdatedAt: "2026-12-20T00:00:00Z"},
	}
	if err := s.UpsertProjectItems(projects); err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertProjectItems(projects); err != nil {
		t.Fatal(err)
	}
	ps, _ := s.ListProjectItems()
	if len(ps) != 1 || ps[0].StatusName != "In Review" {
		t.Fatalf("projects = %+v", ps)
	}
	// Project status is joined onto tracked items.
	prs, _ = s.ListTrackedItems("apache/seatunnel", "pr")
	if len(prs[0].ProjectStatus) != 1 || prs[0].ProjectStatus[0] != "OSS Board: In Review" {
		t.Fatalf("project status join = %+v", prs[0].ProjectStatus)
	}
	if err := s.DeleteProjectItemsForProject("PVT_1"); err != nil {
		t.Fatal(err)
	}
	ps, _ = s.ListProjectItems()
	if len(ps) != 0 {
		t.Fatalf("projects after delete = %+v", ps)
	}
}

func TestContributorsReplaceAndAggregate(t *testing.T) {
	s := newTestStore(t)
	if err := s.EnsureRepos([]string{"apache/seatunnel", "apache/shenyu"}); err != nil {
		t.Fatal(err)
	}
	seatunnelRows := []ContributorRecord{
		{Key: "user:alice", Login: "alice", Name: "Alice", AvatarURL: "a.png", ProfileURL: "https://github.com/alice", Contributions: 10, Role: models.ContributorRoleAdmin},
		{Key: "anon:anon@example.com", Name: "anon@example.com", Contributions: 2, IsAnonymous: true},
	}
	if err := s.ReplaceContributors("apache/seatunnel", seatunnelRows, "2026-12-21T01:00:00Z"); err != nil {
		t.Fatal(err)
	}
	// Replacing removes stale rows from the previous snapshot.
	seatunnelRows[0].Contributions = 12
	if err := s.ReplaceContributors("apache/seatunnel", seatunnelRows[:1], "2026-12-21T02:00:00Z"); err != nil {
		t.Fatal(err)
	}
	shenyuRows := []ContributorRecord{
		{Key: "user:alice", Login: "alice", Name: "Alice", Contributions: 5},
		{Key: "user:bob", Login: "bob", Name: "Bob", Contributions: 7},
	}
	if err := s.ReplaceContributors("apache/shenyu", shenyuRows, "2026-12-21T01:00:00Z"); err != nil {
		t.Fatal(err)
	}

	all, err := s.ListContributorRecords("")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("aggregated records = %+v", all)
	}
	single, _ := s.ListContributorRecords("apache/seatunnel")
	if len(single) != 1 || single[0].Login != "alice" || single[0].Contributions != 12 || single[0].Role != models.ContributorRoleAdmin {
		t.Fatalf("seatunnel records = %+v", single)
	}
	if err := s.UpsertContributorIdentities("apache/seatunnel", []ContributorIdentity{
		{Login: "Alice", ApacheUID: "alice", ResolvedAt: "2026-12-21T02:00:00Z"},
		{Login: "bob", ApacheUID: "", ResolvedAt: "2026-12-21T02:00:00Z"},
	}); err != nil {
		t.Fatal(err)
	}
	identities, err := s.ListContributorIdentities("apache/seatunnel")
	if err != nil {
		t.Fatal(err)
	}
	if identities["alice"].ApacheUID != "alice" || identities["bob"].ResolvedAt == "" {
		t.Fatalf("identities = %+v", identities)
	}
	if got := s.ContributorsSyncedAt("apache/seatunnel"); got != "2026-12-21T02:00:00Z" {
		t.Fatalf("synced at = %q", got)
	}
	if got := s.ContributorsSyncedAt(""); got != "2026-12-21T02:00:00Z" {
		t.Fatalf("aggregate synced at = %q", got)
	}

	// Disabled repos are excluded from the aggregate view.
	if err := s.SetRepoEnabled("apache/shenyu", false); err != nil {
		t.Fatal(err)
	}
	all, _ = s.ListContributorRecords("")
	if len(all) != 1 || all[0].RepoFullName != "apache/seatunnel" {
		t.Fatalf("aggregate after disable = %+v", all)
	}

	// Removing a repo clears its cached contributors and identities.
	if err := s.RemoveRepo("apache/seatunnel"); err != nil {
		t.Fatal(err)
	}
	all, _ = s.ListContributorRecords("")
	if len(all) != 0 {
		t.Fatalf("records after remove = %+v", all)
	}
	identities, _ = s.ListContributorIdentities("apache/seatunnel")
	if len(identities) != 0 {
		t.Fatalf("identities after remove = %+v", identities)
	}
}

func TestSyncState(t *testing.T) {
	s := newTestStore(t)
	st, err := s.GetSyncState("commits:apache/seatunnel")
	if err != nil || st.Status != "idle" {
		t.Fatalf("initial state = %+v, %v", st, err)
	}
	if err := s.SetSyncState(models.SyncState{ScopeKey: "commits:apache/seatunnel", LastSyncedAt: "2026-12-21T01:00:00Z",
		LastCursor: "abc", Status: "success"}); err != nil {
		t.Fatal(err)
	}
	st, _ = s.GetSyncState("commits:apache/seatunnel")
	if st.Status != "success" || st.LastCursor != "abc" {
		t.Fatalf("state = %+v", st)
	}
	if got := s.LastSyncedAt(); got != "2026-12-21T01:00:00Z" {
		t.Fatalf("LastSyncedAt = %q", got)
	}
	if err := s.SetSyncState(models.SyncState{ScopeKey: "projects", Status: "error", ErrorMessage: "missing scope"}); err != nil {
		t.Fatal(err)
	}
	if got := s.LastSyncedAt(); got != "2026-12-21T01:00:00Z" {
		t.Fatalf("error rows should not affect LastSyncedAt: %q", got)
	}
}
