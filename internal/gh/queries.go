package gh

import "strings"

type pageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type authorNode struct {
	Login string `json:"login"`
}

type repositoryNode struct {
	NameWithOwner string `json:"nameWithOwner"`
}

type labelNodes struct {
	Nodes []struct {
		Name string `json:"name"`
	} `json:"nodes"`
}

type statusRollup struct {
	State string `json:"state"`
}

type gqlFieldValue struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	Field *struct {
		Name string `json:"name"`
	} `json:"field"`
}

type projectItemsConn struct {
	Nodes []struct {
		ID      string `json:"id"`
		Project struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"project"`
		FieldValues struct {
			Nodes []gqlFieldValue `json:"nodes"`
		} `json:"fieldValues"`
	} `json:"nodes"`
}

const viewerQuery = `query { viewer { id login } }`

type viewerResp struct {
	Viewer struct {
		ID    string `json:"id"`
		Login string `json:"login"`
	} `json:"viewer"`
}

const repoCommitsQuery = `query($owner: String!, $name: String!, $authorId: ID!, $since: GitTimestamp!, $cursor: String) {
  repository(owner: $owner, name: $name) {
    defaultBranchRef {
      name
      target {
        ... on Commit {
          history(first: 100, after: $cursor, author: {id: $authorId}, since: $since) {
            pageInfo { hasNextPage endCursor }
            nodes {
              oid
              committedDate
              messageHeadline
              messageBody
              url
              additions
              deletions
              associatedPullRequests(first: 5) { nodes { number title url } }
            }
          }
        }
      }
    }
  }
}`

type commitNode struct {
	OID             string `json:"oid"`
	CommittedDate   string `json:"committedDate"`
	MessageHeadline string `json:"messageHeadline"`
	MessageBody     string `json:"messageBody"`
	URL             string `json:"url"`
	Additions       int    `json:"additions"`
	Deletions       int    `json:"deletions"`
	AssociatedPRs   struct {
		Nodes []struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
			URL    string `json:"url"`
		} `json:"nodes"`
	} `json:"associatedPullRequests"`
}

type repoCommitsResp struct {
	Repository struct {
		DefaultBranchRef *struct {
			Name   string `json:"name"`
			Target *struct {
				History struct {
					PageInfo pageInfo     `json:"pageInfo"`
					Nodes    []commitNode `json:"nodes"`
				} `json:"history"`
			} `json:"target"`
		} `json:"defaultBranchRef"`
	} `json:"repository"`
}

type gqlCommit struct {
	OID               string        `json:"oid"`
	CommittedDate     string        `json:"committedDate"`
	MessageHeadline   string        `json:"messageHeadline"`
	MessageBody       string        `json:"messageBody"`
	URL               string        `json:"url"`
	Additions         int           `json:"additions"`
	Deletions         int           `json:"deletions"`
	StatusCheckRollup *statusRollup `json:"statusCheckRollup"`
}

type gqlPR struct {
	ID             string         `json:"id"`
	Number         int            `json:"number"`
	Title          string         `json:"title"`
	URL            string         `json:"url"`
	State          string         `json:"state"`
	IsDraft        bool           `json:"isDraft"`
	CreatedAt      string         `json:"createdAt"`
	UpdatedAt      string         `json:"updatedAt"`
	MergedAt       string         `json:"mergedAt"`
	Additions      int            `json:"additions"`
	Deletions      int            `json:"deletions"`
	ReviewDecision string         `json:"reviewDecision"`
	Author         *authorNode    `json:"author"`
	Repository     repositoryNode `json:"repository"`
	Labels         labelNodes     `json:"labels"`
	Commits        struct {
		Nodes []struct {
			Commit gqlCommit `json:"commit"`
		} `json:"nodes"`
	} `json:"commits"`
	ProjectItems projectItemsConn `json:"projectItems"`
}

type gqlIssue struct {
	ID           string         `json:"id"`
	Number       int            `json:"number"`
	Title        string         `json:"title"`
	URL          string         `json:"url"`
	State        string         `json:"state"`
	CreatedAt    string         `json:"createdAt"`
	UpdatedAt    string         `json:"updatedAt"`
	ClosedAt     string         `json:"closedAt"`
	Author       *authorNode    `json:"author"`
	Repository   repositoryNode `json:"repository"`
	Labels       labelNodes     `json:"labels"`
	ProjectItems projectItemsConn `json:"projectItems"`
}

type prSearchResp struct {
	Search struct {
		IssueCount int       `json:"issueCount"`
		PageInfo   pageInfo  `json:"pageInfo"`
		Nodes      []gqlPR   `json:"nodes"`
	} `json:"search"`
}

type issueSearchResp struct {
	Search struct {
		IssueCount int        `json:"issueCount"`
		PageInfo   pageInfo   `json:"pageInfo"`
		Nodes      []gqlIssue `json:"nodes"`
	} `json:"search"`
}

type reviewPR struct {
	Number       int            `json:"number"`
	Title        string         `json:"title"`
	URL          string         `json:"url"`
	UpdatedAt    string         `json:"updatedAt"`
	Repository   repositoryNode `json:"repository"`
	Reviews      struct {
		Nodes []struct {
			ID          string      `json:"id"`
			State       string      `json:"state"`
			SubmittedAt string      `json:"submittedAt"`
			Author      *authorNode `json:"author"`
		} `json:"nodes"`
	} `json:"reviews"`
}

type reviewSearchResp struct {
	Search struct {
		IssueCount int        `json:"issueCount"`
		PageInfo   pageInfo   `json:"pageInfo"`
		Nodes      []reviewPR `json:"nodes"`
	} `json:"search"`
}

const projectItemsFragment = `projectItems(first: 10) {
  nodes {
    id
    project { id title }
    fieldValues(first: 20) {
      nodes {
        ... on ProjectV2ItemFieldSingleSelectValue { name field { ... on ProjectV2SingleSelectField { name } } }
        ... on ProjectV2ItemFieldIterationValue { title field { ... on ProjectV2IterationField { name } } }
      }
    }
  }
}`

const sectionPRQueryTemplate = `query($q: String!, $first: Int!) {
  search(query: $q, type: ISSUE, first: $first) {
    nodes {
      ... on PullRequest {
        id number title url state isDraft createdAt updatedAt mergedAt
        additions deletions reviewDecision
        author { login }
        repository { nameWithOwner }
        labels(first: 10) { nodes { name } }
        commits(last: 1) { nodes { commit { statusCheckRollup { state } } } }
        %s
      }
    }
  }
}`

const sectionIssueQueryTemplate = `query($q: String!, $first: Int!) {
  search(query: $q, type: ISSUE, first: $first) {
    nodes {
      ... on Issue {
        id number title url state createdAt updatedAt closedAt
        author { login }
        repository { nameWithOwner }
        labels(first: 10) { nodes { name } }
        %s
      }
    }
  }
}`

const myPRsQuery = `query($q: String!, $first: Int!, $cursor: String) {
  search(query: $q, type: ISSUE, first: $first, after: $cursor) {
    issueCount
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on PullRequest {
        id number title url state isDraft createdAt updatedAt mergedAt
        additions deletions reviewDecision
        author { login }
        repository { nameWithOwner }
        labels(first: 10) { nodes { name } }
        commits(first: 100) {
          nodes {
            commit {
              oid committedDate messageHeadline messageBody url additions deletions
              statusCheckRollup { state }
            }
          }
        }
      }
    }
  }
}`

const myIssuesQuery = `query($q: String!, $first: Int!, $cursor: String) {
  search(query: $q, type: ISSUE, first: $first, after: $cursor) {
    issueCount
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on Issue {
        id number title url state createdAt updatedAt closedAt
        author { login }
        repository { nameWithOwner }
        labels(first: 10) { nodes { name } }
      }
    }
  }
}`

const myReviewsQuery = `query($q: String!, $first: Int!, $cursor: String) {
  search(query: $q, type: ISSUE, first: $first, after: $cursor) {
    issueCount
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on PullRequest {
        number title url updatedAt
        repository { nameWithOwner }
        reviews(first: 50) {
          nodes { id state submittedAt author { login } }
        }
      }
    }
  }
}`

const projectsV2Query = `query($first: Int!, $cursor: String) {
  viewer {
    projectsV2(first: $first, after: $cursor) {
      pageInfo { hasNextPage endCursor }
      nodes {
        id
        title
        items(first: 100) {
          pageInfo { hasNextPage endCursor }
          nodes {
            id
            content {
              __typename
              ... on Issue { number title url updatedAt repository { nameWithOwner } }
              ... on PullRequest { number title url updatedAt repository { nameWithOwner } }
              ... on DraftIssue { title updatedAt }
            }
            fieldValues(first: 20) {
              nodes {
                ... on ProjectV2ItemFieldSingleSelectValue { name field { ... on ProjectV2SingleSelectField { name } } }
                ... on ProjectV2ItemFieldIterationValue { title field { ... on ProjectV2IterationField { name } } }
              }
            }
          }
        }
      }
    }
  }
}`

type gqlProjectItem struct {
	ID      string `json:"id"`
	Content *struct {
		Typename   string          `json:"__typename"`
		Number     int             `json:"number"`
		Title      string          `json:"title"`
		URL        string          `json:"url"`
		UpdatedAt  string          `json:"updatedAt"`
		Repository *repositoryNode `json:"repository"`
	} `json:"content"`
	FieldValues struct {
		Nodes []gqlFieldValue `json:"nodes"`
	} `json:"fieldValues"`
}

type gqlProject struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Items struct {
		PageInfo pageInfo         `json:"pageInfo"`
		Nodes    []gqlProjectItem `json:"nodes"`
	} `json:"items"`
}

type projectsResp struct {
	Viewer struct {
		ProjectsV2 struct {
			PageInfo pageInfo     `json:"pageInfo"`
			Nodes    []gqlProject `json:"nodes"`
		} `json:"projectsV2"`
	} `json:"viewer"`
}

// mapCIStatus normalizes GraphQL StatusState values to the app's CI status enum.
func mapCIStatus(state string) string {
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "SUCCESS":
		return "SUCCESS"
	case "FAILURE", "ERROR":
		return "FAILURE"
	case "PENDING", "EXPECTED":
		return "PENDING"
	default:
		return "NONE"
	}
}

// extractProjectFields pulls Status / Priority / Iteration values from fieldValues.
func extractProjectFields(fvs []gqlFieldValue) (status, priority, iteration string) {
	for _, fv := range fvs {
		if fv.Field == nil {
			continue
		}
		switch strings.ToLower(fv.Field.Name) {
		case "status":
			status = fv.Name
		case "priority":
			priority = fv.Name
		}
		if fv.Title != "" {
			iteration = fv.Title
		}
	}
	return status, priority, iteration
}
