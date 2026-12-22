package models

// Repo is a tracked GitHub repository.
type Repo struct {
	FullName      string `json:"fullName"`
	Owner         string `json:"owner"`
	Name          string `json:"name"`
	DefaultBranch string `json:"defaultBranch"`
	ColorTag      string `json:"colorTag"`
	Enabled       bool   `json:"enabled"`
	LastSyncedAt  string `json:"lastSyncedAt"`
	OpenPRs       int    `json:"openPrs"`
	OpenIssues    int    `json:"openIssues"`
}

// Activity is a single recordable GitHub event (commit, PR, issue, review).
type Activity struct {
	ID           string `json:"id"`
	RepoFullName string `json:"repoFullName"`
	ActivityType string `json:"activityType"`
	OccurredAt   string `json:"occurredAt"`
	ActivityDate string `json:"activityDate"`
	Title        string `json:"title"`
	Summary      string `json:"summary"`
	RefID        string `json:"refId"`
	Additions    int    `json:"additions"`
	Deletions    int    `json:"deletions"`
	URL          string `json:"url"`
}

// TrackedItem is a snapshot of a pull request or issue.
type TrackedItem struct {
	ID             string   `json:"id"`
	RepoFullName   string   `json:"repoFullName"`
	ItemType       string   `json:"itemType"`
	Number         int      `json:"number"`
	Title          string   `json:"title"`
	State          string   `json:"state"`
	IsDraft        bool     `json:"isDraft"`
	Author         string   `json:"author"`
	ReviewDecision string   `json:"reviewDecision"`
	CiStatus       string   `json:"ciStatus"`
	Labels         []string `json:"labels"`
	Additions      int      `json:"additions"`
	Deletions      int      `json:"deletions"`
	SectionTitles  []string `json:"sectionTitles"`
	URL            string   `json:"url"`
	CreatedAt      string   `json:"createdAt"`
	UpdatedAt      string   `json:"updatedAt"`
	ProjectStatus  []string `json:"projectStatus,omitempty"`
}

// ProjectItem is a card inside a GitHub Projects v2 project.
type ProjectItem struct {
	ID            string `json:"id"`
	ProjectID     string `json:"projectId"`
	ProjectTitle  string `json:"projectTitle"`
	RepoFullName  string `json:"repoFullName"`
	ContentType   string `json:"contentType"`
	ContentNumber int    `json:"contentNumber"`
	Title         string `json:"title"`
	StatusName    string `json:"statusName"`
	Priority      string `json:"priority"`
	Iteration     string `json:"iteration"`
	URL           string `json:"url"`
	UpdatedAt     string `json:"updatedAt"`
}

const (
	ContributorRoleAdmin     = "admin"
	ContributorRoleCommitter = "committer"
)

// Contributor is one ranked contributor entry (per repo or aggregated).
type Contributor struct {
	Key            string            `json:"key"`
	Rank           int               `json:"rank"`
	Login          string            `json:"login"`
	Name           string            `json:"name"`
	AvatarURL      string            `json:"avatarUrl"`
	ProfileURL     string            `json:"profileUrl"`
	Contributions  int               `json:"contributions"`
	IsAnonymous    bool              `json:"isAnonymous"`
	Role           string            `json:"role,omitempty"`
	RepoFullName   string            `json:"repoFullName,omitempty"`
	RepoBreakdowns []ContributorRepo `json:"repoBreakdowns,omitempty"`
}

// ContributorRepo is one repository's contribution slice for a contributor.
type ContributorRepo struct {
	RepoFullName  string `json:"repoFullName"`
	Contributions int    `json:"contributions"`
}

// ContributorRepoRanking is one repository's independent contributor ranking.
type ContributorRepoRanking struct {
	RepoFullName       string        `json:"repoFullName"`
	TotalContributors  int           `json:"totalContributors"`
	TotalContributions int           `json:"totalContributions"`
	SyncedAt           string        `json:"syncedAt"`
	ViewerRank         int           `json:"viewerRank"`
	Items              []Contributor `json:"items"`
}

// ContributorRanking is the payload for the contributor ranking view.
type ContributorRanking struct {
	Scope              string                   `json:"scope"`
	TotalContributors  int                      `json:"totalContributors"`
	TotalContributions int                      `json:"totalContributions"`
	SyncedAt           string                   `json:"syncedAt"`
	Viewer             string                   `json:"viewer"`
	ViewerRank         int                      `json:"viewerRank"`
	Items              []Contributor            `json:"items"`
	Groups             []ContributorRepoRanking `json:"groups,omitempty"`
}

// SyncState is the incremental sync cursor for a scope.
type SyncState struct {
	ScopeKey     string `json:"scopeKey"`
	LastSyncedAt string `json:"lastSyncedAt"`
	LastCursor   string `json:"lastCursor"`
	Status       string `json:"status"`
	ErrorMessage string `json:"errorMessage"`
}

// HeatmapDay is a single day cell in the contribution heatmap.
type HeatmapDay struct {
	Date     string `json:"date"`
	Count    int    `json:"count"`
	Commits  int    `json:"commits"`
	PrIssue  int    `json:"prIssue"`
	Level    int    `json:"level"`
	LastTime string `json:"lastTime"`
}

// HeatmapData is the payload for the annual heatmap card.
type HeatmapData struct {
	Year       int          `json:"year"`
	Total      int          `json:"total"`
	ActiveDays int          `json:"activeDays"`
	Days       []HeatmapDay `json:"days"`
}

// DailyGroup groups a day's activities by repository.
type DailyGroup struct {
	RepoFullName string     `json:"repoFullName"`
	Count        int        `json:"count"`
	FirstTime    string     `json:"firstTime"`
	LastTime     string     `json:"lastTime"`
	Activities   []Activity `json:"activities"`
}

// DailyRecord is the detail view for a single date.
type DailyRecord struct {
	Date       string       `json:"date"`
	TotalCount int          `json:"totalCount"`
	Groups     []DailyGroup `json:"groups"`
}

// DateCount is a date with its activity count.
type DateCount struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// SyncProgress is pushed to the frontend via Wails events while syncing.
type SyncProgress struct {
	Phase   string `json:"phase"`
	Message string `json:"message"`
	Current int    `json:"current"`
	Total   int    `json:"total"`
	Done    bool   `json:"done"`
	Error   string `json:"error,omitempty"`
}

// Section is a section definition forwarded to the frontend.
type Section struct {
	Title   string `json:"title"`
	Filters string `json:"filters"`
}

// AuthInfo is the safe (token-free) auth status sent to the frontend.
type AuthInfo struct {
	Authenticated   bool     `json:"authenticated"`
	Account         string   `json:"account"`
	Scopes          []string `json:"scopes"`
	ScopesKnown     bool     `json:"scopesKnown"`
	HasProjectScope bool     `json:"hasProjectScope"`
	Error           string   `json:"error,omitempty"`
}

// Bootstrap is the initial payload loaded by the frontend.
type Bootstrap struct {
	Repos                  []Repo    `json:"repos"`
	PrSections             []Section `json:"prSections"`
	IssuesSections         []Section `json:"issuesSections"`
	RefetchIntervalMinutes int       `json:"refetchIntervalMinutes"`
	Auth                   AuthInfo  `json:"auth"`
	ConfigPath             string    `json:"configPath"`
	ConfigFound            bool      `json:"configFound"`
	LastSyncedAt           string    `json:"lastSyncedAt"`
	ProjectScopeMissing    bool      `json:"projectScopeMissing"`
	DBPath                 string    `json:"dbPath"`
}

// SyncStatus is returned by GetSyncStatus.
type SyncStatus struct {
	Syncing                bool         `json:"syncing"`
	LastSyncedAt           string       `json:"lastSyncedAt"`
	ProjectScopeMissing    bool         `json:"projectScopeMissing"`
	RefetchIntervalMinutes int          `json:"refetchIntervalMinutes"`
	LastSummary            *SyncSummary `json:"lastSummary,omitempty"`
}

// SyncSummary describes the outcome of one sync run.
type SyncSummary struct {
	Repos               int      `json:"repos"`
	Commits             int      `json:"commits"`
	PRs                 int      `json:"prs"`
	Issues              int      `json:"issues"`
	Reviews             int      `json:"reviews"`
	Projects            int      `json:"projects"`
	ProjectItems        int      `json:"projectItems"`
	Contributors        int      `json:"contributors"`
	DurationMs          int64    `json:"durationMs"`
	ProjectScopeMissing bool     `json:"projectScopeMissing"`
	Warnings            []string `json:"warnings"`
	SyncedAt            string   `json:"syncedAt"`
}
