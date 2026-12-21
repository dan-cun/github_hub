package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefaultConfigPath is used when GH_DASH_CONFIG is not set.
const DefaultConfigPath = `D:\APP\gh-dash\config.yml`

const DefaultRefetchIntervalMinutes = 5

var repoFilterRegex = regexp.MustCompile(`repo:([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)`)

// Section mirrors a prSections / issuesSections entry from gh-dash config.
type Section struct {
	Title   string `yaml:"title" json:"title"`
	Filters string `yaml:"filters" json:"filters"`
}

// Defaults mirrors the subset of gh-dash defaults we care about.
type Defaults struct {
	RefetchIntervalMinutes int `yaml:"refetchIntervalMinutes" json:"refetchIntervalMinutes"`
	PrsLimit               int `yaml:"prsLimit" json:"prsLimit"`
	IssuesLimit            int `yaml:"issuesLimit" json:"issuesLimit"`
}

// File is the raw YAML structure of a gh-dash config.
type File struct {
	PrSections     []Section `yaml:"prSections"`
	IssuesSections []Section `yaml:"issuesSections"`
	Defaults       Defaults  `yaml:"defaults"`
}

// Config is the resolved application configuration.
type Config struct {
	SourcePath             string    `json:"sourcePath"`
	Found                  bool      `json:"found"`
	PrSections             []Section `json:"prSections"`
	IssuesSections         []Section `json:"issuesSections"`
	Repos                  []string  `json:"repos"`
	RefetchIntervalMinutes int       `json:"refetchIntervalMinutes"`
}

// ResolvePath returns GH_DASH_CONFIG if set, otherwise DefaultConfigPath.
func ResolvePath() string {
	if p := strings.TrimSpace(os.Getenv("GH_DASH_CONFIG")); p != "" {
		return p
	}
	return DefaultConfigPath
}

// Load resolves and reads the config file. A missing file is not an error:
// it yields an empty config with defaults so the app still starts.
func Load() *Config {
	return LoadFromPath(ResolvePath())
}

// LoadFromPath reads and parses a config file from an explicit path.
func LoadFromPath(path string) *Config {
	data, err := os.ReadFile(path)
	if err != nil {
		return emptyConfig(path)
	}
	cfg, err := Parse(data, path)
	if err != nil {
		c := emptyConfig(path)
		c.Found = true
		return c
	}
	c := cfg
	c.SourcePath = path
	c.Found = true
	return c
}

func emptyConfig(path string) *Config {
	return &Config{
		SourcePath:             path,
		Found:                  false,
		PrSections:             []Section{},
		IssuesSections:         []Section{},
		Repos:                  []string{},
		RefetchIntervalMinutes: DefaultRefetchIntervalMinutes,
	}
}

// Parse parses raw YAML bytes into a Config.
func Parse(data []byte, sourcePath string) (*Config, error) {
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse gh-dash config: %w", err)
	}
	c := &Config{
		SourcePath:             sourcePath,
		Found:                  true,
		PrSections:             nonNilSections(f.PrSections),
		IssuesSections:         nonNilSections(f.IssuesSections),
		Repos:                  ExtractRepos(f.PrSections, f.IssuesSections),
		RefetchIntervalMinutes: f.Defaults.RefetchIntervalMinutes,
	}
	if c.RefetchIntervalMinutes <= 0 {
		c.RefetchIntervalMinutes = DefaultRefetchIntervalMinutes
	}
	return c, nil
}

func nonNilSections(in []Section) []Section {
	if in == nil {
		return []Section{}
	}
	return in
}

// ExtractRepos collects unique repo:owner/name qualifiers from section filters,
// preserving first-seen order and case-insensitive dedupe.
func ExtractRepos(sections ...[]Section) []string {
	seen := map[string]bool{}
	repos := []string{}
	for _, list := range sections {
		for _, s := range list {
			for _, m := range repoFilterRegex.FindAllStringSubmatch(s.Filters, -1) {
				full := strings.TrimSpace(m[1])
				key := strings.ToLower(full)
				if full == "" || seen[key] {
					continue
				}
				seen[key] = true
				repos = append(repos, full)
			}
		}
	}
	return repos
}

// SplitRepo splits owner/name into its two parts.
func SplitRepo(fullName string) (owner, name string, ok bool) {
	parts := strings.Split(strings.TrimSpace(fullName), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}
