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
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gh-dash-desktop/internal/models"
)

func TestFetchContributorsPaginatesCompleteListAndRanks(t *testing.T) {
	pagesRequested := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.URL.Query().Get("anon"); got != "1" {
			t.Errorf("anon = %q", got)
		}
		if got := r.URL.Query().Get("per_page"); got != "100" {
			t.Errorf("per_page = %q", got)
		}
		page := r.URL.Query().Get("page")
		pagesRequested = append(pagesRequested, page)

		w.Header().Set("Content-Type", "application/json")
		switch page {
		case "1":
			rows := make([]map[string]any, 0, 100)
			for i := 0; i < 100; i++ {
				rows = append(rows, map[string]any{
					"login":         fmt.Sprintf("user%03d", i),
					"avatar_url":    fmt.Sprintf("https://avatars/%03d", i),
					"html_url":      fmt.Sprintf("https://github.com/user%03d", i),
					"contributions": 10,
				})
			}
			next := "http://" + r.Host + r.URL.Path + "?per_page=100&anon=1&page=2"
			w.Header().Set("Link", fmt.Sprintf(`<%s>; rel="next", <%s>; rel="last"`, next, next))
			_ = json.NewEncoder(w).Encode(rows)
		case "2":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"login": "alice", "name": "Alice", "avatar_url": "a.png", "html_url": "https://github.com/alice", "contributions": 50},
				{"login": "bob", "name": "", "contributions": 10},
				{"login": nil, "name": "", "email": "anon@example.com", "type": "Anonymous", "contributions": 5},
			})
		default:
			http.Error(w, "unexpected page", http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	client := NewClient("test-token")
	client.apiBase = srv.URL
	client.http = srv.Client()

	got, err := client.FetchContributors(context.Background(), "apache/seatunnel")
	if err != nil {
		t.Fatalf("FetchContributors: %v", err)
	}
	if len(pagesRequested) != 2 || pagesRequested[0] != "1" || pagesRequested[1] != "2" {
		t.Fatalf("pages requested = %v", pagesRequested)
	}
	if len(got) != 103 {
		t.Fatalf("len = %d, want 103", len(got))
	}
	if got[0].Login != "alice" || got[0].Rank != 1 || got[0].Contributions != 50 {
		t.Fatalf("first = %+v", got[0])
	}
	// Ties share rank 2; the next distinct count gets rank 103.
	if got[1].Rank != 2 || got[1].Contributions != 10 || got[100].Rank != 2 {
		t.Fatalf("tie ranks = %+v / %+v", got[1], got[100])
	}
	last := got[102]
	if !last.IsAnonymous || last.Rank != 103 || last.Name != "anon@example.com" || last.Contributions != 5 {
		t.Fatalf("anonymous = %+v", last)
	}
	for _, c := range got {
		if c.Login == "bob" {
			if c.ProfileURL != "https://github.com/bob" || c.AvatarURL != "https://github.com/bob.png?size=80" || c.Name != "bob" {
				t.Fatalf("bob fallbacks = %+v", c)
			}
		}
	}
}

func TestRoleDirectoryMatchingAndRoles(t *testing.T) {
	data := &asfDirectoryData{
		people: map[string]asfPerson{
			"corgy":       {Name: "Chao Wang"},
			"fanjia":      {Name: "Jia Fan"},
			"wanghailin":  {Name: "Hailin Wang", URLs: []string{"https://github.com/hailin0"}},
			"lidongdai":   {Name: "Lidong Dai", URLs: []string{"https://www.linkedin.com/in/davidzollo"}},
			"jarvis":      {Name: "Naijie Liu"},
			"songjian":    {Name: "Jian Song"},
			"ming":        {Name: "Simon"},
			"dup1":        {Name: "Same Name"},
			"dup2":        {Name: "Same Name"},
			"xuepengwang": {Name: "Xuepeng Wang"},
			"calvinkirs":  {Name: "Calvin Kirs"},
			"asdf":        {Name: "Benedict Jin"},
		},
		projects: map[string]asfProject{
			"seatunnel": {
				Owners:  []string{"corgy", "fanjia", "wanghailin", "lidongdai"},
				Members: []string{"jarvis", "songjian", "ming", "dup1", "dup2", "xuepengwang", "calvinkirs", "asdf"},
			},
		},
	}
	dir := buildRoleDirectory("Seatunnel", data)
	if dir == nil {
		t.Fatal("expected role directory")
	}
	cases := []struct {
		login, display, wantUID, wantRole string
	}{
		{"corgy", "", "corgy", models.ContributorRoleAdmin},
		{"hailin0", "", "wanghailin", models.ContributorRoleAdmin},
		{"davidzollo", "David Zollo", "lidongdai", models.ContributorRoleAdmin},
		{"Hisoka-X", "Jia Fan", "fanjia", models.ContributorRoleAdmin},
		{"liunaijie", "Jarvis", "jarvis", models.ContributorRoleCommitter},
		{"corgy-w", ":-)", "corgy", models.ContributorRoleAdmin},
		{"songjianet", "songjianet", "songjian", models.ContributorRoleCommitter},
		{"calvin", "Calvin Kirs", "calvinkirs", models.ContributorRoleCommitter},
		{"someone", "Same Name", "", ""},
		{"x", "Calvin", "", ""},
		{"someone", "Unknown Person", "", ""},
	}
	for _, tc := range cases {
		uid := dir.matchUID(tc.login, tc.display)
		role := dir.roleForUID(uid)
		if uid != tc.wantUID || role != tc.wantRole {
			t.Errorf("matchUID(%q, %q) = (%q, %q), want (%q, %q)", tc.login, tc.display, uid, role, tc.wantUID, tc.wantRole)
		}
	}
	if got := dir.roleForUID("not-a-member"); got != "" {
		t.Errorf("non-roster role = %q", got)
	}
	if got := apacheUIDFromEmail("Jarvis@Apache.org"); got != "jarvis" {
		t.Errorf("apacheUIDFromEmail = %q", got)
	}
	if got := apacheUIDFromEmail("someone@example.com"); got != "" {
		t.Errorf("non-apache email uid = %q", got)
	}
	if !identityFresh(time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), time.Now()) {
		t.Error("recent identity should be fresh")
	}
	if identityFresh(time.Now().Add(-8*24*time.Hour).UTC().Format(time.RFC3339), time.Now()) {
		t.Error("expired identity should not be fresh")
	}
}

func TestFetchCommitAuthorEmailsCollectsSuccessesOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("author") {
		case "alice":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"commit": map[string]any{"author": map[string]any{"email": "alice@apache.org"}}},
			})
		case "bob":
			_ = json.NewEncoder(w).Encode([]map[string]any{})
		default:
			http.Error(w, `{"message":"rate limit"}`, http.StatusForbidden)
		}
	}))
	defer srv.Close()

	client := NewClient("test-token")
	client.apiBase = srv.URL
	client.http = srv.Client()

	got := client.FetchCommitAuthorEmails(context.Background(), "apache/seatunnel", []string{"alice", "bob", "carol"})
	if res := got["alice"]; !res.OK || res.Email != "alice@apache.org" {
		t.Fatalf("alice = %+v", res)
	}
	if res := got["bob"]; !res.OK || res.Email != "" {
		t.Fatalf("bob = %+v", res)
	}
	if _, ok := got["carol"]; ok {
		t.Fatalf("failed lookup should be omitted: %+v", got)
	}
}
