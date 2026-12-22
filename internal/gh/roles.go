/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *    http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package gh

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"gh-dash-desktop/internal/config"
	"gh-dash-desktop/internal/models"
)

const (
	asfPeopleURL       = "https://whimsy.apache.org/public/public_ldap_people.json"
	asfProjectsURL     = "https://whimsy.apache.org/public/public_ldap_projects.json"
	asfCacheTTL        = 6 * time.Hour
	emailLookupWorkers = 6
)

var (
	githubProfileRegex   = regexp.MustCompile(`github\.com/([A-Za-z0-9-]+)`)
	linkedinProfileRegex = regexp.MustCompile(`linkedin\.com/in/([A-Za-z0-9_-]+)`)
)

type asfPerson struct {
	Name string   `json:"name"`
	URLs []string `json:"urls"`
}

type asfProject struct {
	Members []string `json:"members"`
	Owners  []string `json:"owners"`
}

type asfDirectoryData struct {
	people   map[string]asfPerson
	projects map[string]asfProject
}

var asfCache struct {
	mu        sync.Mutex
	fetchedAt time.Time
	data      *asfDirectoryData
}

func resetASFCache() {
	asfCache.mu.Lock()
	asfCache.fetchedAt = time.Time{}
	asfCache.data = nil
	asfCache.mu.Unlock()
}

func (c *Client) fetchASFData(ctx context.Context, now time.Time) (*asfDirectoryData, error) {
	asfCache.mu.Lock()
	if asfCache.data != nil && now.Sub(asfCache.fetchedAt) < asfCacheTTL {
		data := asfCache.data
		asfCache.mu.Unlock()
		return data, nil
	}
	asfCache.mu.Unlock()

	data, err := c.downloadASFData(ctx)
	if err != nil {
		asfCache.mu.Lock()
		stale := asfCache.data
		asfCache.mu.Unlock()
		if stale != nil {
			return stale, err
		}
		return nil, err
	}
	asfCache.mu.Lock()
	asfCache.data = data
	asfCache.fetchedAt = now
	asfCache.mu.Unlock()
	return data, nil
}

func (c *Client) downloadASFData(ctx context.Context) (*asfDirectoryData, error) {
	var rawPeople struct {
		People map[string]asfPerson `json:"people"`
	}
	if err := c.httpGetJSON(ctx, asfPeopleURL, &rawPeople); err != nil {
		return nil, fmt.Errorf("fetch ASF people: %w", err)
	}
	var rawProjects struct {
		Projects map[string]asfProject `json:"projects"`
	}
	if err := c.httpGetJSON(ctx, asfProjectsURL, &rawProjects); err != nil {
		return nil, fmt.Errorf("fetch ASF projects: %w", err)
	}

	data := &asfDirectoryData{
		people:   make(map[string]asfPerson, len(rawPeople.People)),
		projects: make(map[string]asfProject, len(rawProjects.Projects)),
	}
	for uid, person := range rawPeople.People {
		data.people[strings.ToLower(strings.TrimSpace(uid))] = person
	}
	for name, project := range rawProjects.Projects {
		data.projects[strings.ToLower(strings.TrimSpace(name))] = project
	}
	return data, nil
}

func (c *Client) httpGetJSON(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "gh-dash-desktop")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return err
	}
	return nil
}

// roleDirectory is a per-project ASF roster index used to label contributors.
type roleDirectory struct {
	owners      map[string]bool
	members     map[string]bool
	nameIndex   map[string][]string
	concatIndex map[string][]string
	loginIndex  map[string][]string
}

func buildRoleDirectory(project string, data *asfDirectoryData) *roleDirectory {
	if data == nil {
		return nil
	}
	project = strings.ToLower(strings.TrimSpace(project))
	proj, ok := data.projects[project]
	if !ok {
		return nil
	}
	d := &roleDirectory{
		owners:      map[string]bool{},
		members:     map[string]bool{},
		nameIndex:   map[string][]string{},
		concatIndex: map[string][]string{},
		loginIndex:  map[string][]string{},
	}
	for _, raw := range proj.Owners {
		uid := strings.ToLower(strings.TrimSpace(raw))
		if uid != "" {
			d.owners[uid] = true
			d.members[uid] = true
		}
	}
	for _, raw := range proj.Members {
		uid := strings.ToLower(strings.TrimSpace(raw))
		if uid != "" {
			d.members[uid] = true
		}
	}
	for uid := range d.members {
		person, ok := data.people[uid]
		if !ok {
			continue
		}
		tokens := normalizeTokens(person.Name)
		if len(tokens) >= 2 {
			d.nameIndex[tokenSortKey(tokens)] = appendUnique(d.nameIndex[tokenSortKey(tokens)], uid)
			if len(tokens) <= 3 {
				for _, concat := range concatPermutations(tokens) {
					if len(concat) >= 6 {
						d.concatIndex[concat] = appendUnique(d.concatIndex[concat], uid)
					}
				}
			}
		}
		for _, rawURL := range person.URLs {
			for _, login := range extractProfileLogins(rawURL) {
				d.loginIndex[login] = appendUnique(d.loginIndex[login], uid)
			}
		}
	}
	return d
}

func (d *roleDirectory) matchUID(login, displayName string) string {
	login = strings.ToLower(strings.TrimSpace(login))
	if d == nil || login == "" {
		return ""
	}
	if d.owners[login] || d.members[login] {
		return login
	}
	if uid := uniqueUID(d.loginIndex[login]); uid != "" {
		return uid
	}
	if uid := d.matchName(displayName); uid != "" {
		return uid
	}
	if uid := d.matchName(login); uid != "" {
		return uid
	}
	if uid := d.matchLoginPrefix(login, true); uid != "" {
		return uid
	}
	return d.matchLoginPrefix(login, false)
}

func (d *roleDirectory) matchName(raw string) string {
	tokens := normalizeTokens(raw)
	if len(tokens) == 0 {
		return ""
	}
	if len(tokens) >= 2 {
		if uid := uniqueUID(d.nameIndex[tokenSortKey(tokens)]); uid != "" {
			return uid
		}
		if len(tokens) <= 3 {
			for _, concat := range concatPermutations(tokens) {
				if len(concat) < 6 {
					continue
				}
				if uid := uniqueUID(d.concatIndex[concat]); uid != "" {
					return uid
				}
			}
		}
		return ""
	}
	token := tokens[0]
	if len(token) >= 6 {
		return uniqueUID(d.concatIndex[token])
	}
	return ""
}

func (d *roleDirectory) matchLoginPrefix(login string, requireSeparator bool) string {
	matched := ""
	for uid := range d.members {
		if requireSeparator {
			if len(uid) >= 5 && (strings.HasPrefix(login, uid+"-") || strings.HasPrefix(login, uid+"_")) {
				if matched != "" && matched != uid {
					return ""
				}
				matched = uid
			}
			continue
		}
		if len(uid) >= 6 && strings.HasPrefix(login, uid) && len(login)-len(uid) <= 3 {
			if matched != "" && matched != uid {
				return ""
			}
			matched = uid
		}
	}
	return matched
}

func (d *roleDirectory) roleForUID(uid string) string {
	if d == nil {
		return ""
	}
	uid = strings.ToLower(strings.TrimSpace(uid))
	if uid == "" {
		return ""
	}
	if d.owners[uid] {
		return models.ContributorRoleAdmin
	}
	if d.members[uid] {
		return models.ContributorRoleCommitter
	}
	return ""
}

func normalizeTokens(raw string) []string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return nil
	}
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Fields(b.String())
}

func tokenSortKey(tokens []string) string {
	cp := append([]string(nil), tokens...)
	sort.Strings(cp)
	return strings.Join(cp, " ")
}

func concatPermutations(tokens []string) []string {
	if len(tokens) <= 1 {
		return []string{strings.Join(tokens, "")}
	}
	out := make([]string, 0, 6)
	var walk func(prefix string, rest []string)
	walk = func(prefix string, rest []string) {
		if len(rest) == 0 {
			out = append(out, prefix)
			return
		}
		for i := range rest {
			next := make([]string, 0, len(rest)-1)
			next = append(next, rest[:i]...)
			next = append(next, rest[i+1:]...)
			walk(prefix+rest[i], next)
		}
	}
	walk("", tokens)
	return out
}

func appendUnique(list []string, value string) []string {
	for _, existing := range list {
		if existing == value {
			return list
		}
	}
	return append(list, value)
}

func uniqueUID(uids []string) string {
	if len(uids) == 1 {
		return uids[0]
	}
	return ""
}

func extractProfileLogins(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	out := []string{}
	for _, re := range []*regexp.Regexp{githubProfileRegex, linkedinProfileRegex} {
		for _, m := range re.FindAllStringSubmatch(raw, -1) {
			if len(m) > 1 {
				login := strings.ToLower(strings.TrimSpace(m[1]))
				if login != "" {
					out = appendUnique(out, login)
				}
			}
		}
	}
	return out
}

const assignableUsersQuery = `query($owner: String!, $name: String!, $cursor: String) {
  repository(owner: $owner, name: $name) {
    assignableUsers(first: 100, after: $cursor) {
      pageInfo { hasNextPage endCursor }
      nodes { login name }
    }
  }
}`

// FetchAssignableUserNames returns login -> display name for users assignable in a repo.
func (c *Client) FetchAssignableUserNames(ctx context.Context, repoFullName string) (map[string]string, error) {
	owner, name, ok := config.SplitRepo(repoFullName)
	if !ok {
		return map[string]string{}, fmt.Errorf("invalid repo %q", repoFullName)
	}
	out := map[string]string{}
	cursor := ""
	for page := 0; page < 20; page++ {
		vars := map[string]any{"owner": owner, "name": name, "cursor": nil}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		var resp struct {
			Repository struct {
				AssignableUsers struct {
					PageInfo struct {
						HasNextPage bool   `json:"hasNextPage"`
						EndCursor   string `json:"endCursor"`
					} `json:"pageInfo"`
					Nodes []struct {
						Login string `json:"login"`
						Name  string `json:"name"`
					} `json:"nodes"`
				} `json:"assignableUsers"`
			} `json:"repository"`
		}
		if err := c.Do(ctx, assignableUsersQuery, vars, &resp); err != nil {
			return out, err
		}
		for _, node := range resp.Repository.AssignableUsers.Nodes {
			login := strings.ToLower(strings.TrimSpace(node.Login))
			if login != "" {
				out[login] = strings.TrimSpace(node.Name)
			}
		}
		if !resp.Repository.AssignableUsers.PageInfo.HasNextPage || resp.Repository.AssignableUsers.PageInfo.EndCursor == "" {
			break
		}
		cursor = resp.Repository.AssignableUsers.PageInfo.EndCursor
	}
	return out, nil
}

type emailLookup struct {
	Email string
	OK    bool
}

// FetchCommitAuthorEmails looks up the latest commit author email per login.
// Failed lookups are marked OK=false so callers do not cache them as negatives.
func (c *Client) FetchCommitAuthorEmails(ctx context.Context, repoFullName string, logins []string) map[string]emailLookup {
	results := map[string]emailLookup{}
	if len(logins) == 0 {
		return results
	}
	jobs := make(chan string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	workers := emailLookupWorkers
	if len(logins) < workers {
		workers = len(logins)
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for login := range jobs {
				if ctx.Err() != nil {
					return
				}
				email, err := c.fetchCommitAuthorEmail(ctx, repoFullName, login)
				if err != nil {
					continue
				}
				mu.Lock()
				results[login] = emailLookup{Email: email, OK: true}
				mu.Unlock()
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, login := range logins {
			select {
			case <-ctx.Done():
				return
			case jobs <- login:
			}
		}
	}()
	wg.Wait()
	return results
}

func (c *Client) fetchCommitAuthorEmail(ctx context.Context, repoFullName, login string) (string, error) {
	owner, name, ok := config.SplitRepo(repoFullName)
	if !ok {
		return "", fmt.Errorf("invalid repo %q", repoFullName)
	}
	base := strings.TrimRight(c.apiBase, "/")
	if base == "" {
		base = defaultAPIBase
	}
	endpoint := fmt.Sprintf("%s/repos/%s/%s/commits?author=%s&per_page=1",
		base, owner, name, url.QueryEscape(login))
	body, _, status, err := c.getREST(ctx, endpoint)
	if err != nil {
		return "", err
	}
	if status == http.StatusNoContent || len(body) == 0 {
		return "", nil
	}
	var rows []struct {
		Commit struct {
			Author struct {
				Email string `json:"email"`
			} `json:"author"`
		} `json:"commit"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return "", fmt.Errorf("decode commits for %s: %w", repoFullName, err)
	}
	if len(rows) == 0 {
		return "", nil
	}
	return strings.TrimSpace(rows[0].Commit.Author.Email), nil
}

func apacheUIDFromEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	const suffix = "@apache.org"
	if !strings.HasSuffix(email, suffix) {
		return ""
	}
	uid := strings.TrimSuffix(email, suffix)
	if uid == "" || strings.ContainsAny(uid, " \t\r\n") {
		return ""
	}
	return uid
}
