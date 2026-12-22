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
	"sort"
	"strings"

	"gh-dash-desktop/internal/config"
	"gh-dash-desktop/internal/models"
)

const contributorsPerPage = 100

type apiContributor struct {
	Login         *string `json:"login"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	AvatarURL     string  `json:"avatar_url"`
	HTMLURL       string  `json:"html_url"`
	Contributions int     `json:"contributions"`
	Type          string  `json:"type"`
}

// FetchContributors pages through the GitHub REST contributors endpoint until the
// complete list is collected, then sorts and assigns competition ranks.
func (c *Client) FetchContributors(ctx context.Context, repoFullName string) ([]models.Contributor, error) {
	owner, name, ok := config.SplitRepo(repoFullName)
	if !ok {
		return nil, fmt.Errorf("invalid repo %q", repoFullName)
	}
	repoFullName = owner + "/" + name

	base := strings.TrimRight(c.apiBase, "/")
	if base == "" {
		base = defaultAPIBase
	}
	nextURL := fmt.Sprintf("%s/repos/%s/%s/contributors?per_page=%d&anon=1&page=1",
		base, owner, name, contributorsPerPage)

	byKey := map[string]*models.Contributor{}
	order := []string{}
	page := 0
	for nextURL != "" {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		page++
		if page > 1000 {
			return nil, fmt.Errorf("contributors pagination exceeded safety limit for %s", repoFullName)
		}
		body, link, status, err := c.getREST(ctx, nextURL)
		if err != nil {
			return nil, err
		}
		if status == http.StatusNoContent {
			break
		}
		var rows []apiContributor
		if err := json.Unmarshal(body, &rows); err != nil {
			return nil, fmt.Errorf("decode contributors for %s: %w", repoFullName, err)
		}
		if len(rows) == 0 {
			break
		}
		for idx, r := range rows {
			if r.Contributions <= 0 {
				continue
			}
			login := strings.TrimSpace(derefString(r.Login))
			name := strings.TrimSpace(r.Name)
			email := strings.TrimSpace(r.Email)
			key := contributorKey(login, email, name, page, idx)
			if existing, found := byKey[key]; found {
				existing.Contributions += r.Contributions
				if existing.Name == "" && name != "" {
					existing.Name = name
				}
				if existing.AvatarURL == "" && r.AvatarURL != "" {
					existing.AvatarURL = r.AvatarURL
				}
				continue
			}
			entry := &models.Contributor{
				Key:           key,
				Contributions: r.Contributions,
				RepoFullName:  repoFullName,
			}
			if login != "" {
				entry.Login = login
				entry.Name = name
				if entry.Name == "" {
					entry.Name = login
				}
				entry.AvatarURL = r.AvatarURL
				if entry.AvatarURL == "" {
					entry.AvatarURL = fmt.Sprintf("https://github.com/%s.png?size=80", login)
				}
				entry.ProfileURL = r.HTMLURL
				if entry.ProfileURL == "" {
					entry.ProfileURL = "https://github.com/" + login
				}
			} else {
				entry.IsAnonymous = true
				entry.Name = name
				if entry.Name == "" {
					entry.Name = email
				}
				if entry.Name == "" {
					entry.Name = "匿名贡献者"
				}
			}
			byKey[key] = entry
			order = append(order, key)
		}

		if next := nextLink(link); next != "" {
			nextURL = next
			continue
		}
		if len(rows) < contributorsPerPage {
			nextURL = ""
			continue
		}
		nextURL = fmt.Sprintf("%s/repos/%s/%s/contributors?per_page=%d&anon=1&page=%d",
			base, owner, name, contributorsPerPage, page+1)
	}

	out := make([]models.Contributor, 0, len(order))
	for _, key := range order {
		out = append(out, *byKey[key])
	}
	SortContributors(out)
	AssignRanks(out)
	return out, nil
}

func (c *Client) getREST(ctx context.Context, url string) ([]byte, string, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", 0, fmt.Errorf("build github rest request: %w", err)
	}
	req.Header.Set("Authorization", "bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "gh-dash-desktop")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", 0, fmt.Errorf("github rest request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, "", resp.StatusCode, fmt.Errorf("read github rest response: %w", err)
	}
	if resp.StatusCode >= 400 {
		msg := strings.TrimSpace(string(body))
		var parsed struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(body, &parsed) == nil && parsed.Message != "" {
			msg = parsed.Message
		}
		if resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0" {
			msg = "rate limit exceeded: " + msg
		}
		if msg == "" {
			msg = fmt.Sprintf("github rest error (status %d)", resp.StatusCode)
		}
		return nil, "", resp.StatusCode, &APIError{
			StatusCode: resp.StatusCode,
			Errors:     []GraphQLError{{Message: msg}},
		}
	}
	return body, resp.Header.Get("Link"), resp.StatusCode, nil
}

func contributorKey(login, email, name string, page, idx int) string {
	if login != "" {
		return "user:" + strings.ToLower(login)
	}
	if email != "" {
		return "anon:" + strings.ToLower(email)
	}
	if name != "" {
		return "anon:" + strings.ToLower(name)
	}
	return fmt.Sprintf("anon:unknown-%d-%d", page, idx)
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func nextLink(header string) string {
	if strings.TrimSpace(header) == "" {
		return ""
	}
	for _, part := range strings.Split(header, ",") {
		sections := strings.Split(part, ";")
		if len(sections) < 2 {
			continue
		}
		urlPart := strings.TrimSpace(sections[0])
		if !strings.HasPrefix(urlPart, "<") || !strings.HasSuffix(urlPart, ">") {
			continue
		}
		for _, param := range sections[1:] {
			p := strings.TrimSpace(param)
			if p == `rel="next"` || p == "rel=next" {
				return strings.TrimSuffix(strings.TrimPrefix(urlPart, "<"), ">")
			}
		}
	}
	return ""
}

// SortContributors orders contributors by contributions descending, then name.
func SortContributors(list []models.Contributor) {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Contributions != list[j].Contributions {
			return list[i].Contributions > list[j].Contributions
		}
		if list[i].IsAnonymous != list[j].IsAnonymous {
			return !list[i].IsAnonymous
		}
		li := strings.ToLower(list[i].Login)
		lj := strings.ToLower(list[j].Login)
		if li != lj {
			return li < lj
		}
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
}

// AssignRanks assigns standard competition ranks (ties share the best position).
func AssignRanks(list []models.Contributor) {
	for i := range list {
		if i > 0 && list[i].Contributions == list[i-1].Contributions {
			list[i].Rank = list[i-1].Rank
		} else {
			list[i].Rank = i + 1
		}
	}
}
