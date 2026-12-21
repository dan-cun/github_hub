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
