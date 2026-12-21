package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const sampleYAML = `
prSections:
  - title: "My PRs"
    filters: "is:open author:@me"
  - title: "Needs My Review"
    filters: "is:open review-requested:@me"
  - title: "SeaTunnel"
    filters: "is:open repo:apache/seatunnel author:@me"
  - title: "ShenYu"
    filters: "is:open repo:apache/shenyu author:@me"
issuesSections:
  - title: "My Issues"
    filters: "is:open author:@me"
  - title: "DolphinScheduler"
    filters: "is:open repo:apache/dolphinscheduler author:@me"
  - title: "SeaTunnel again"
    filters: "is:open repo:apache/seatunnel author:@me"
  - title: "HertzBeat"
    filters: "is:open repo:apache/hertzbeat author:@me"
  - title: "SkyWalking"
    filters: "is:open repo:apache/skywalking author:@me"
defaults:
  refetchIntervalMinutes: 5
  prsLimit: 20
`

func TestParseExtractsReposAndSections(t *testing.T) {
	cfg, err := Parse([]byte(sampleYAML), "x.yml")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	wantRepos := []string{
		"apache/seatunnel", "apache/shenyu", "apache/dolphinscheduler",
		"apache/hertzbeat", "apache/skywalking",
	}
	if !reflect.DeepEqual(cfg.Repos, wantRepos) {
		t.Fatalf("repos = %v, want %v", cfg.Repos, wantRepos)
	}
	if len(cfg.PrSections) != 4 || len(cfg.IssuesSections) != 5 {
		t.Fatalf("sections: prs=%d issues=%d", len(cfg.PrSections), len(cfg.IssuesSections))
	}
	if cfg.PrSections[2].Title != "SeaTunnel" || cfg.PrSections[2].Filters != "is:open repo:apache/seatunnel author:@me" {
		t.Fatalf("unexpected section: %+v", cfg.PrSections[2])
	}
	if cfg.RefetchIntervalMinutes != 5 {
		t.Fatalf("refetch = %d, want 5", cfg.RefetchIntervalMinutes)
	}
}

func TestParseDefaultsRefetchInterval(t *testing.T) {
	cfg, err := Parse([]byte("prSections: []\n"), "x.yml")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cfg.RefetchIntervalMinutes != DefaultRefetchIntervalMinutes {
		t.Fatalf("refetch = %d, want %d", cfg.RefetchIntervalMinutes, DefaultRefetchIntervalMinutes)
	}
	if cfg.Repos == nil || len(cfg.Repos) != 0 {
		t.Fatalf("repos should be empty non-nil slice, got %#v", cfg.Repos)
	}
}

func TestLoadFromPathMissingFile(t *testing.T) {
	cfg := LoadFromPath(filepath.Join(t.TempDir(), "missing.yml"))
	if cfg.Found {
		t.Fatal("Found should be false for missing file")
	}
	if cfg.RefetchIntervalMinutes != DefaultRefetchIntervalMinutes {
		t.Fatalf("refetch = %d", cfg.RefetchIntervalMinutes)
	}
}

func TestLoadFromPathReadsFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(p, []byte(sampleYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := LoadFromPath(p)
	if !cfg.Found || cfg.SourcePath != p {
		t.Fatalf("Found=%v SourcePath=%q", cfg.Found, cfg.SourcePath)
	}
	if len(cfg.Repos) != 5 {
		t.Fatalf("repos = %v", cfg.Repos)
	}
}

func TestResolvePathPrefersEnv(t *testing.T) {
	t.Setenv("GH_DASH_CONFIG", `D:\custom\config.yml`)
	if got := ResolvePath(); got != `D:\custom\config.yml` {
		t.Fatalf("ResolvePath = %q", got)
	}
	t.Setenv("GH_DASH_CONFIG", "")
	if got := ResolvePath(); got != DefaultConfigPath {
		t.Fatalf("ResolvePath fallback = %q", got)
	}
}

func TestSplitRepo(t *testing.T) {
	o, n, ok := SplitRepo("apache/seatunnel")
	if !ok || o != "apache" || n != "seatunnel" {
		t.Fatalf("SplitRepo = %q %q %v", o, n, ok)
	}
	if _, _, ok := SplitRepo("invalid"); ok {
		t.Fatal("invalid repo should fail")
	}
}
