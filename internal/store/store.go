package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gh-dash-desktop/internal/models"

	_ "modernc.org/sqlite"
)

var repoTags = []string{"#6366F1", "#0EA5E9", "#10B981", "#F59E0B", "#EF4444", "#8B5CF6", "#EC4899", "#14B8A6"}

// Store wraps the SQLite database.
type Store struct {
	db   *sql.DB
	path string
}

// DefaultDBPath returns %APPDATA%\gh-dash-desktop\tracker.db.
func DefaultDBPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.Getenv("APPDATA")
	}
	return filepath.Join(dir, "gh-dash-desktop", "tracker.db")
}

// Open opens (or creates) the SQLite database and applies the schema.
func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultDBPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	dsn := path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, path: path}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Path returns the database file path.
func (s *Store) Path() string { return s.path }

// Close closes the database.
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS tracked_repos (
			full_name TEXT PRIMARY KEY,
			owner TEXT NOT NULL,
			name TEXT NOT NULL,
			default_branch TEXT NOT NULL DEFAULT '',
			color_tag TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			last_synced_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS daily_activities (
			id TEXT PRIMARY KEY,
			repo_full_name TEXT NOT NULL,
			activity_type TEXT NOT NULL,
			occurred_at TEXT NOT NULL,
			activity_date TEXT NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			summary TEXT NOT NULL DEFAULT '',
			ref_id TEXT NOT NULL DEFAULT '',
			additions INTEGER NOT NULL DEFAULT 0,
			deletions INTEGER NOT NULL DEFAULT 0,
			url TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_daily_activities_repo ON daily_activities(repo_full_name)`,
		`CREATE INDEX IF NOT EXISTS idx_daily_activities_date ON daily_activities(activity_date)`,
		`CREATE INDEX IF NOT EXISTS idx_daily_activities_repo_date ON daily_activities(repo_full_name, activity_date)`,
		`CREATE TABLE IF NOT EXISTS tracked_items (
			id TEXT PRIMARY KEY,
			repo_full_name TEXT NOT NULL,
			item_type TEXT NOT NULL,
			number INTEGER NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			state TEXT NOT NULL DEFAULT '',
			is_draft INTEGER NOT NULL DEFAULT 0,
			author TEXT NOT NULL DEFAULT '',
			review_decision TEXT NOT NULL DEFAULT '',
			ci_status TEXT NOT NULL DEFAULT 'NONE',
			labels_json TEXT NOT NULL DEFAULT '[]',
			additions INTEGER NOT NULL DEFAULT 0,
			deletions INTEGER NOT NULL DEFAULT 0,
			section_titles_json TEXT NOT NULL DEFAULT '[]',
			url TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tracked_items_repo ON tracked_items(repo_full_name)`,
		`CREATE INDEX IF NOT EXISTS idx_tracked_items_type ON tracked_items(item_type, state)`,
		`CREATE TABLE IF NOT EXISTS project_items (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL,
			project_title TEXT NOT NULL DEFAULT '',
			repo_full_name TEXT NOT NULL DEFAULT '',
			content_type TEXT NOT NULL DEFAULT 'Issue',
			content_number INTEGER NOT NULL DEFAULT 0,
			title TEXT NOT NULL DEFAULT '',
			status_name TEXT NOT NULL DEFAULT '',
			priority TEXT NOT NULL DEFAULT '',
			iteration TEXT NOT NULL DEFAULT '',
			url TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_project_items_project ON project_items(project_id)`,
		`CREATE TABLE IF NOT EXISTS repo_contributors (
			repo_full_name TEXT NOT NULL,
			contributor_key TEXT NOT NULL,
			login TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			avatar_url TEXT NOT NULL DEFAULT '',
			profile_url TEXT NOT NULL DEFAULT '',
			contributions INTEGER NOT NULL DEFAULT 0,
			is_anonymous INTEGER NOT NULL DEFAULT 0,
			role TEXT NOT NULL DEFAULT '',
			synced_at TEXT NOT NULL DEFAULT '',
			PRIMARY KEY (repo_full_name, contributor_key)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_repo_contributors_rank ON repo_contributors(repo_full_name, contributions DESC)`,
		`CREATE TABLE IF NOT EXISTS contributor_identities (
			repo_full_name TEXT NOT NULL,
			login TEXT NOT NULL,
			apache_uid TEXT NOT NULL DEFAULT '',
			resolved_at TEXT NOT NULL DEFAULT '',
			PRIMARY KEY (repo_full_name, login)
		)`,
		`CREATE TABLE IF NOT EXISTS sync_state (
			scope_key TEXT PRIMARY KEY,
			last_synced_at TEXT NOT NULL DEFAULT '',
			last_cursor TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'idle',
			error_message TEXT NOT NULL DEFAULT ''
		)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	if err := s.ensureColumn("repo_contributors", "role", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

func (s *Store) ensureColumn(table, column, definition string) error {
	rows, err := s.db.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notNull, &dflt, &pk); err != nil {
			return err
		}
		if strings.EqualFold(name, column) {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = s.db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, column, definition))
	return err
}

// EnsureRepos inserts repos that do not exist yet, assigning color tags.
func (s *Store) EnsureRepos(repos []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM tracked_repos`).Scan(&count); err != nil {
		return err
	}
	for _, full := range repos {
		owner, name, ok := splitRepo(full)
		if !ok {
			continue
		}
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM tracked_repos WHERE full_name = ?`, full).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		tag := repoTags[count%len(repoTags)]
		count++
		if _, err := tx.Exec(`INSERT INTO tracked_repos (full_name, owner, name, color_tag, enabled) VALUES (?,?,?,?,1)`,
			full, owner, name, tag); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// AddRepo inserts a repository if absent. Returns the stored Repo.
func (s *Store) AddRepo(fullName string) (models.Repo, error) {
	owner, name, ok := splitRepo(fullName)
	if !ok {
		return models.Repo{}, fmt.Errorf("invalid repo %q, expected owner/name", fullName)
	}
	full := owner + "/" + name
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM tracked_repos`).Scan(&count); err != nil {
		return models.Repo{}, err
	}
	_, err := s.db.Exec(`INSERT INTO tracked_repos (full_name, owner, name, color_tag, enabled)
		VALUES (?,?,?,?,1)
		ON CONFLICT(full_name) DO UPDATE SET enabled = 1`,
		full, owner, name, repoTags[count%len(repoTags)])
	if err != nil {
		return models.Repo{}, err
	}
	repos, err := s.ListRepos()
	if err != nil {
		return models.Repo{}, err
	}
	for _, r := range repos {
		if strings.EqualFold(r.FullName, full) {
			return r, nil
		}
	}
	return models.Repo{FullName: full, Owner: owner, Name: name, Enabled: true}, nil
}

// SetRepoEnabled toggles a repository.
func (s *Store) SetRepoEnabled(fullName string, enabled bool) error {
	v := 0
	if enabled {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE tracked_repos SET enabled = ? WHERE full_name = ?`, v, fullName)
	return err
}

// RemoveRepo deletes a repository and its cached contributors from the tracked list.
func (s *Store) RemoveRepo(fullName string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM repo_contributors WHERE repo_full_name = ?`, fullName); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM contributor_identities WHERE repo_full_name = ?`, fullName); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM tracked_repos WHERE full_name = ?`, fullName); err != nil {
		return err
	}
	return tx.Commit()
}

// SetRepoMeta updates branch / sync timestamp metadata for a repository.
func (s *Store) SetRepoMeta(fullName, defaultBranch, lastSyncedAt string) error {
	if defaultBranch != "" && lastSyncedAt != "" {
		_, err := s.db.Exec(`UPDATE tracked_repos SET default_branch = ?, last_synced_at = ? WHERE full_name = ?`,
			defaultBranch, lastSyncedAt, fullName)
		return err
	}
	if defaultBranch != "" {
		_, err := s.db.Exec(`UPDATE tracked_repos SET default_branch = ? WHERE full_name = ?`, defaultBranch, fullName)
		return err
	}
	if lastSyncedAt != "" {
		_, err := s.db.Exec(`UPDATE tracked_repos SET last_synced_at = ? WHERE full_name = ?`, lastSyncedAt, fullName)
		return err
	}
	return nil
}

// ListRepos returns all tracked repositories with open PR/issue counts.
func (s *Store) ListRepos() ([]models.Repo, error) {
	rows, err := s.db.Query(`
		SELECT r.full_name, r.owner, r.name, r.default_branch, r.color_tag, r.enabled, r.last_synced_at,
			(SELECT COUNT(*) FROM tracked_items t WHERE t.repo_full_name = r.full_name AND t.item_type = 'pr' AND t.state = 'OPEN'),
			(SELECT COUNT(*) FROM tracked_items t WHERE t.repo_full_name = r.full_name AND t.item_type = 'issue' AND t.state = 'OPEN')
		FROM tracked_repos r ORDER BY r.full_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	repos := []models.Repo{}
	for rows.Next() {
		var r models.Repo
		var enabled int
		if err := rows.Scan(&r.FullName, &r.Owner, &r.Name, &r.DefaultBranch, &r.ColorTag, &enabled, &r.LastSyncedAt, &r.OpenPRs, &r.OpenIssues); err != nil {
			return nil, err
		}
		r.Enabled = enabled != 0
		repos = append(repos, r)
	}
	return repos, rows.Err()
}

// EnabledRepos returns full names of enabled tracked repositories.
func (s *Store) EnabledRepos() ([]string, error) {
	repos, err := s.ListRepos()
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, r := range repos {
		if r.Enabled {
			out = append(out, r.FullName)
		}
	}
	return out, nil
}

// UpsertActivities idempotently stores a batch of activities.
func (s *Store) UpsertActivities(items []models.Activity) error {
	if len(items) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO daily_activities
		(id, repo_full_name, activity_type, occurred_at, activity_date, title, summary, ref_id, additions, deletions, url)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			repo_full_name=excluded.repo_full_name, activity_type=excluded.activity_type,
			occurred_at=excluded.occurred_at, activity_date=excluded.activity_date,
			title=excluded.title, summary=excluded.summary, ref_id=excluded.ref_id,
			additions=excluded.additions, deletions=excluded.deletions, url=excluded.url`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, a := range items {
		if _, err := stmt.Exec(a.ID, a.RepoFullName, a.ActivityType, a.OccurredAt, a.ActivityDate,
			a.Title, a.Summary, a.RefID, a.Additions, a.Deletions, a.URL); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UpsertTrackedItems idempotently stores PR/issue snapshots.
func (s *Store) UpsertTrackedItems(items []models.TrackedItem) error {
	if len(items) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO tracked_items
		(id, repo_full_name, item_type, number, title, state, is_draft, author, review_decision, ci_status,
		 labels_json, additions, deletions, section_titles_json, url, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			repo_full_name=excluded.repo_full_name, item_type=excluded.item_type, number=excluded.number,
			title=excluded.title, state=excluded.state, is_draft=excluded.is_draft, author=excluded.author,
			review_decision=excluded.review_decision, ci_status=excluded.ci_status,
			labels_json=excluded.labels_json, additions=excluded.additions, deletions=excluded.deletions,
			section_titles_json=excluded.section_titles_json, url=excluded.url,
			created_at=excluded.created_at, updated_at=excluded.updated_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, it := range items {
		labels, _ := json.Marshal(nonNil(it.Labels))
		sections, _ := json.Marshal(nonNil(it.SectionTitles))
		draft := 0
		if it.IsDraft {
			draft = 1
		}
		if _, err := stmt.Exec(it.ID, it.RepoFullName, it.ItemType, it.Number, it.Title, it.State, draft,
			it.Author, it.ReviewDecision, it.CiStatus, string(labels), it.Additions, it.Deletions,
			string(sections), it.URL, it.CreatedAt, it.UpdatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UpsertProjectItems idempotently stores Projects v2 cards.
func (s *Store) UpsertProjectItems(items []models.ProjectItem) error {
	if len(items) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO project_items
		(id, project_id, project_title, repo_full_name, content_type, content_number, title,
		 status_name, priority, iteration, url, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			project_id=excluded.project_id, project_title=excluded.project_title,
			repo_full_name=excluded.repo_full_name, content_type=excluded.content_type,
			content_number=excluded.content_number, title=excluded.title,
			status_name=excluded.status_name, priority=excluded.priority,
			iteration=excluded.iteration, url=excluded.url, updated_at=excluded.updated_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, p := range items {
		if _, err := stmt.Exec(p.ID, p.ProjectID, p.ProjectTitle, p.RepoFullName, p.ContentType, p.ContentNumber,
			p.Title, p.StatusName, p.Priority, p.Iteration, p.URL, p.UpdatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteProjectItemsForProject removes cards of a project before re-inserting.
func (s *Store) DeleteProjectItemsForProject(projectID string) error {
	_, err := s.db.Exec(`DELETE FROM project_items WHERE project_id = ?`, projectID)
	return err
}

// ClearSectionTitles resets section membership for the given repositories.
func (s *Store) ClearSectionTitles(repoFullNames []string) error {
	if len(repoFullNames) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`UPDATE tracked_items SET section_titles_json = '[]' WHERE repo_full_name = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, r := range repoFullNames {
		if _, err := stmt.Exec(r); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetSyncState reads a sync cursor; missing rows yield status "idle".
func (s *Store) GetSyncState(scopeKey string) (models.SyncState, error) {
	st := models.SyncState{ScopeKey: scopeKey, Status: "idle"}
	err := s.db.QueryRow(`SELECT last_synced_at, last_cursor, status, error_message FROM sync_state WHERE scope_key = ?`, scopeKey).
		Scan(&st.LastSyncedAt, &st.LastCursor, &st.Status, &st.ErrorMessage)
	if err == sql.ErrNoRows {
		return st, nil
	}
	return st, err
}

// SetSyncState upserts a sync cursor row.
func (s *Store) SetSyncState(st models.SyncState) error {
	if st.Status == "" {
		st.Status = "idle"
	}
	_, err := s.db.Exec(`INSERT INTO sync_state (scope_key, last_synced_at, last_cursor, status, error_message)
		VALUES (?,?,?,?,?)
		ON CONFLICT(scope_key) DO UPDATE SET
			last_synced_at=excluded.last_synced_at, last_cursor=excluded.last_cursor,
			status=excluded.status, error_message=excluded.error_message`,
		st.ScopeKey, st.LastSyncedAt, st.LastCursor, st.Status, st.ErrorMessage)
	return err
}

// LastSyncedAt returns the most recent successful sync timestamp.
func (s *Store) LastSyncedAt() string {
	var ts sql.NullString
	_ = s.db.QueryRow(`SELECT MAX(last_synced_at) FROM sync_state WHERE status = 'success'`).Scan(&ts)
	if ts.Valid {
		return ts.String
	}
	return ""
}

// DailyTotals returns per-date counts (with latest occurred_at) for a year and optional repo.
func (s *Store) DailyTotals(year int, repo string) (map[string]DayTotal, error) {
	from := fmt.Sprintf("%04d-01-01", year)
	to := fmt.Sprintf("%04d-12-31", year)
	rows, err := s.db.Query(`
		SELECT activity_date, COUNT(*),
			COALESCE(SUM(CASE WHEN activity_type = 'commit' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN activity_type = 'commit' THEN 0 ELSE 1 END), 0),
			MAX(occurred_at)
		FROM daily_activities
		WHERE activity_date >= ? AND activity_date <= ? AND (? = '' OR repo_full_name = ?)
		GROUP BY activity_date ORDER BY activity_date`, from, to, repo, repo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]DayTotal{}
	for rows.Next() {
		var d DayTotal
		if err := rows.Scan(&d.Date, &d.Count, &d.Commits, &d.PrIssue, &d.LastOccurredAt); err != nil {
			return nil, err
		}
		out[d.Date] = d
	}
	return out, rows.Err()
}

// DayTotal is an internal aggregate used to build the heatmap.
type DayTotal struct {
	Date           string
	Count          int
	Commits        int
	PrIssue        int
	LastOccurredAt string
}

// ListActivitiesByDate returns activities for a local date, optionally filtered by repo.
func (s *Store) ListActivitiesByDate(date, repo string) ([]models.Activity, error) {
	rows, err := s.db.Query(`SELECT id, repo_full_name, activity_type, occurred_at, activity_date,
		title, summary, ref_id, additions, deletions, url
		FROM daily_activities
		WHERE activity_date = ? AND (? = '' OR repo_full_name = ?)
		ORDER BY repo_full_name ASC, occurred_at ASC`, date, repo, repo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Activity{}
	for rows.Next() {
		var a models.Activity
		if err := rows.Scan(&a.ID, &a.RepoFullName, &a.ActivityType, &a.OccurredAt, &a.ActivityDate,
			&a.Title, &a.Summary, &a.RefID, &a.Additions, &a.Deletions, &a.URL); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// RecentDates returns the latest active dates with counts, optionally filtered by repo.
func (s *Store) RecentDates(repo string, limit int) ([]models.DateCount, error) {
	if limit <= 0 {
		limit = 14
	}
	rows, err := s.db.Query(`SELECT activity_date, COUNT(*) FROM daily_activities
		WHERE (? = '' OR repo_full_name = ?)
		GROUP BY activity_date ORDER BY activity_date DESC LIMIT ?`, repo, repo, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.DateCount{}
	for rows.Next() {
		var dc models.DateCount
		if err := rows.Scan(&dc.Date, &dc.Count); err != nil {
			return nil, err
		}
		out = append(out, dc)
	}
	return out, rows.Err()
}

// ListTrackedItems returns PR/issue snapshots with project status names attached.
func (s *Store) ListTrackedItems(repo, itemType string) ([]models.TrackedItem, error) {
	rows, err := s.db.Query(`SELECT id, repo_full_name, item_type, number, title, state, is_draft, author,
		review_decision, ci_status, labels_json, additions, deletions, section_titles_json, url, created_at, updated_at
		FROM tracked_items
		WHERE (? = '' OR repo_full_name = ?) AND (? = '' OR item_type = ?)
		ORDER BY updated_at DESC`, repo, repo, itemType, itemType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.TrackedItem{}
	for rows.Next() {
		var it models.TrackedItem
		var draft int
		var labelsJSON, sectionsJSON string
		if err := rows.Scan(&it.ID, &it.RepoFullName, &it.ItemType, &it.Number, &it.Title, &it.State, &draft,
			&it.Author, &it.ReviewDecision, &it.CiStatus, &labelsJSON, &it.Additions, &it.Deletions,
			&sectionsJSON, &it.URL, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		it.IsDraft = draft != 0
		_ = json.Unmarshal([]byte(labelsJSON), &it.Labels)
		_ = json.Unmarshal([]byte(sectionsJSON), &it.SectionTitles)
		it.Labels = nonNil(it.Labels)
		it.SectionTitles = nonNil(it.SectionTitles)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	projects, err := s.ListProjectItems()
	if err != nil {
		return nil, err
	}
	byKey := map[string][]string{}
	for _, p := range projects {
		if p.RepoFullName == "" || p.ContentNumber == 0 || p.StatusName == "" {
			continue
		}
		key := strings.ToLower(p.RepoFullName) + "#" + fmt.Sprint(p.ContentNumber)
		byKey[key] = append(byKey[key], p.ProjectTitle+": "+p.StatusName)
	}
	for i := range items {
		key := strings.ToLower(items[i].RepoFullName) + "#" + fmt.Sprint(items[i].Number)
		items[i].ProjectStatus = byKey[key]
	}
	return items, nil
}

// ListProjectItems returns all stored Projects v2 cards.
func (s *Store) ListProjectItems() ([]models.ProjectItem, error) {
	rows, err := s.db.Query(`SELECT id, project_id, project_title, repo_full_name, content_type, content_number,
		title, status_name, priority, iteration, url, updated_at
		FROM project_items ORDER BY project_title ASC, status_name ASC, updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.ProjectItem{}
	for rows.Next() {
		var p models.ProjectItem
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.ProjectTitle, &p.RepoFullName, &p.ContentType, &p.ContentNumber,
			&p.Title, &p.StatusName, &p.Priority, &p.Iteration, &p.URL, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// LatestActivityTime returns the newest activity timestamp for repo (or all when repo == "").
func (s *Store) LatestActivityTime(repo string) string {
	var ts sql.NullString
	_ = s.db.QueryRow(`SELECT MAX(occurred_at) FROM daily_activities WHERE (? = '' OR repo_full_name = ?)`, repo, repo).Scan(&ts)
	if ts.Valid {
		return ts.String
	}
	return ""
}

// ContributorRecord is a raw contributor row stored for a repository.
type ContributorRecord struct {
	RepoFullName  string
	Key           string
	Login         string
	Name          string
	AvatarURL     string
	ProfileURL    string
	Contributions int
	IsAnonymous   bool
	Role          string
}

// ContributorIdentity caches a login-to-ASF-uid resolution for one repository.
type ContributorIdentity struct {
	Login      string
	ApacheUID  string
	ResolvedAt string
}

// ReplaceContributors atomically replaces the complete contributor list of a repo.
func (s *Store) ReplaceContributors(repoFullName string, rows []ContributorRecord, syncedAt string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM repo_contributors WHERE repo_full_name = ?`, repoFullName); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO repo_contributors
		(repo_full_name, contributor_key, login, name, avatar_url, profile_url, contributions, is_anonymous, role, synced_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, r := range rows {
		anon := 0
		if r.IsAnonymous {
			anon = 1
		}
		if _, err := stmt.Exec(repoFullName, r.Key, r.Login, r.Name, r.AvatarURL, r.ProfileURL,
			r.Contributions, anon, r.Role, syncedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListContributorRecords returns stored contributor rows. An empty repo aggregates
// across all enabled repositories; otherwise it returns that repository only.
func (s *Store) ListContributorRecords(repo string) ([]ContributorRecord, error) {
	rows, err := s.db.Query(`SELECT c.repo_full_name, c.contributor_key, c.login, c.name, c.avatar_url,
		c.profile_url, c.contributions, c.is_anonymous, c.role
		FROM repo_contributors c
		JOIN tracked_repos r ON r.full_name = c.repo_full_name
		WHERE (? = '' AND r.enabled = 1) OR (? <> '' AND c.repo_full_name = ?)
		ORDER BY c.repo_full_name ASC, c.contributions DESC, c.login ASC`, repo, repo, repo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ContributorRecord{}
	for rows.Next() {
		var r ContributorRecord
		var anon int
		if err := rows.Scan(&r.RepoFullName, &r.Key, &r.Login, &r.Name, &r.AvatarURL, &r.ProfileURL,
			&r.Contributions, &anon, &r.Role); err != nil {
			return nil, err
		}
		r.IsAnonymous = anon != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListContributorIdentities returns cached login resolutions for a repository keyed by lowercased login.
func (s *Store) ListContributorIdentities(repoFullName string) (map[string]ContributorIdentity, error) {
	rows, err := s.db.Query(`SELECT login, apache_uid, resolved_at
		FROM contributor_identities WHERE repo_full_name = ?`, repoFullName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]ContributorIdentity{}
	for rows.Next() {
		var r ContributorIdentity
		if err := rows.Scan(&r.Login, &r.ApacheUID, &r.ResolvedAt); err != nil {
			return nil, err
		}
		r.Login = strings.ToLower(r.Login)
		out[r.Login] = r
	}
	return out, rows.Err()
}

// UpsertContributorIdentities stores login resolutions for a repository.
func (s *Store) UpsertContributorIdentities(repoFullName string, rows []ContributorIdentity) error {
	if len(rows) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO contributor_identities (repo_full_name, login, apache_uid, resolved_at)
		VALUES (?,?,?,?)
		ON CONFLICT(repo_full_name, login) DO UPDATE SET
			apache_uid=excluded.apache_uid, resolved_at=excluded.resolved_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, r := range rows {
		if _, err := stmt.Exec(repoFullName, strings.ToLower(r.Login), r.ApacheUID, r.ResolvedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ContributorsSyncedAt returns the newest contributor sync time for a repo (or enabled repos).
func (s *Store) ContributorsSyncedAt(repo string) string {
	var ts sql.NullString
	_ = s.db.QueryRow(`SELECT MAX(c.synced_at)
		FROM repo_contributors c
		JOIN tracked_repos r ON r.full_name = c.repo_full_name
		WHERE (? = '' AND r.enabled = 1) OR (? <> '' AND c.repo_full_name = ?)`, repo, repo, repo).Scan(&ts)
	if ts.Valid {
		return ts.String
	}
	return ""
}

func splitRepo(fullName string) (owner, name string, ok bool) {
	parts := strings.Split(strings.TrimSpace(fullName), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func nonNil(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// LocalDate converts an RFC3339 timestamp to a YYYY-MM-DD date in local time.
func LocalDate(ts time.Time) string {
	return ts.In(time.Local).Format("2006-01-02")
}
