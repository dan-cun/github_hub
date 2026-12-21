package auth

import (
	"context"
	"errors"
	"testing"
)

const statusLoggedIn = `github.com
  ✓ Logged in to github.com account dan-cun (keyring)
  - Active account: true
  - Git operations protocol: https
  - Token: gho_************************************
  - Token scopes: 'gist', 'read:org', 'repo', 'workflow'
`

const statusWithProject = `github.com
  ✓ Logged in to github.com account dan-cun (keyring)
  - Active account: true
  - Token scopes: 'gist', 'project', 'read:org', 'read:project', 'repo', 'workflow'
`

const statusLoggedOut = `You are not logged into any GitHub hosts. To log in, run: gh auth login
`

func TestParseStatusLoggedInWithoutProjectScope(t *testing.T) {
	st := ParseStatus(statusLoggedIn)
	if !st.Authenticated || st.Account != "dan-cun" {
		t.Fatalf("unexpected status: %+v", st)
	}
	if !st.ScopesKnown {
		t.Fatal("ScopesKnown should be true")
	}
	if st.HasProjectScope {
		t.Fatal("HasProjectScope should be false")
	}
	if len(st.Scopes) != 4 {
		t.Fatalf("scopes = %v", st.Scopes)
	}
}

func TestParseStatusWithProjectScope(t *testing.T) {
	st := ParseStatus(statusWithProject)
	if !st.Authenticated || !st.HasProjectScope {
		t.Fatalf("unexpected status: %+v", st)
	}
}

func TestParseStatusLoggedOut(t *testing.T) {
	st := ParseStatus(statusLoggedOut)
	if st.Authenticated {
		t.Fatalf("should not be authenticated: %+v", st)
	}
}

func TestToken(t *testing.T) {
	tok, err := token(context.Background(), func(ctx context.Context, args ...string) ([]byte, error) {
		if len(args) != 2 || args[0] != "auth" || args[1] != "token" {
			t.Fatalf("unexpected args: %v", args)
		}
		return []byte("gho_testtoken\n"), nil
	})
	if err != nil || tok != "gho_testtoken" {
		t.Fatalf("token = %q, err = %v", tok, err)
	}
}

func TestTokenFailure(t *testing.T) {
	_, err := token(context.Background(), func(ctx context.Context, args ...string) ([]byte, error) {
		return []byte("not logged in"), errors.New("exit status 1")
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadStatusErrorFilled(t *testing.T) {
	st := loadStatus(context.Background(), func(ctx context.Context, args ...string) ([]byte, error) {
		return []byte(statusLoggedOut), errors.New("exit status 1")
	})
	if st.Authenticated {
		t.Fatal("should not be authenticated")
	}
	if st.Error == "" {
		t.Fatal("error message should be filled")
	}
}
