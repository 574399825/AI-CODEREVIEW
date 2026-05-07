package git

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type GiteaAdapter struct{}

func NewGiteaAdapter() *GiteaAdapter { return &GiteaAdapter{} }

func (a *GiteaAdapter) Name() string { return "gitea" }

func (a *GiteaAdapter) VerifyWebhook(payload []byte, headers map[string]string, secret string) bool {
	if secret == "" {
		return true
	}
	sig := headers["X-Gitea-Signature"]
	if sig == "" {
		sig = headers["x-gitea-signature"]
	}
	expected := hmacSHA256Hex(string(payload), secret)
	return sig == expected
}

func (a *GiteaAdapter) ParseWebhook(payload []byte, headers map[string]string) (*WebhookEvent, error) {
	event := headers["X-Gitea-Event"]
	if event == "" {
		event = headers["x-gitea-event"]
	}
	switch event {
	case "push":
		return a.parsePush(payload)
	case "pull_request":
		return a.parsePR(payload)
	default:
		return nil, fmt.Errorf("unsupported gitea event: %s", event)
	}
}

type giteaPushPayload struct {
	Ref        string `json:"ref"`
	Before     string `json:"before"`
	After      string `json:"after"`
	Repository struct {
		Name  string `json:"name"`
		HTMLURL string `json:"html_url"`
		Owner struct {
			Login string `json:"login"`
			Email string `json:"email"`
		} `json:"owner"`
	} `json:"repository"`
	Pusher struct {
		Login string `json:"login"`
		Email string `json:"email"`
	} `json:"pusher"`
	Commits []struct {
		ID      string `json:"id"`
		Message string `json:"message"`
		Author  struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
	} `json:"commits"`
}

func (a *GiteaAdapter) parsePush(payload []byte) (*WebhookEvent, error) {
	var p giteaPushPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	branch := strings.TrimPrefix(p.Ref, "refs/heads/")
	event := &WebhookEvent{
		Platform:    "gitea",
		EventType:   EventPush,
		RepoURL:     p.Repository.HTMLURL,
		Namespace:   p.Repository.Owner.Login,
		RepoName:    p.Repository.Name,
		Branch:      branch,
		CommitSHA:   p.After,
		BeforeSHA:   p.Before,
		Author:      p.Pusher.Login,
		AuthorEmail: p.Pusher.Email,
	}
	for _, c := range p.Commits {
		event.Commits = append(event.Commits, CommitInfo{
			SHA:     c.ID,
			Message: c.Message,
			Author:  c.Author.Name,
			Email:   c.Author.Email,
		})
	}
	return event, nil
}

type giteaPRPayload struct {
	Action      string `json:"action"`
	Number      int    `json:"number"`
	PullRequest struct {
		Title string `json:"title"`
		Head  struct {
			SHA string `json:"sha"`
			Ref string `json:"ref"`
		} `json:"head"`
		User struct {
			Login string `json:"login"`
			Email string `json:"email"`
		} `json:"user"`
	} `json:"pull_request"`
	Repository struct {
		Name  string `json:"name"`
		HTMLURL string `json:"html_url"`
		Owner struct {
			Login string `json:"login"`
		} `json:"owner"`
	} `json:"repository"`
}

func (a *GiteaAdapter) parsePR(payload []byte) (*WebhookEvent, error) {
	var p giteaPRPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	if p.Action != "opened" && p.Action != "synchronize" && p.Action != "reopened" {
		return nil, fmt.Errorf("skip gitea pr action: %s", p.Action)
	}
	action := "open"
	if p.Action == "synchronize" {
		action = "update"
	} else if p.Action == "reopened" {
		action = "reopen"
	}
	return &WebhookEvent{
		Platform:    "gitea",
		EventType:   EventMergeRequest,
		RepoURL:     p.Repository.HTMLURL,
		Namespace:   p.Repository.Owner.Login,
		RepoName:    p.Repository.Name,
		Branch:      p.PullRequest.Head.Ref,
		CommitSHA:   p.PullRequest.Head.SHA,
		MRID:        fmt.Sprintf("%d", p.Number),
		MRTitle:     p.PullRequest.Title,
		MRAction:    action,
		Author:      p.PullRequest.User.Login,
		AuthorEmail: p.PullRequest.User.Email,
	}, nil
}

func (a *GiteaAdapter) GetDiff(ctx context.Context, baseURL, token, namespace, repo, ref string) ([]FileDiff, error) {
	url := fmt.Sprintf("%s/api/v1/repos/%s/%s/git/commits/%s",
		strings.TrimRight(baseURL, "/"), namespace, repo, ref)
	body, err := gitAPIGet(ctx, url, token)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Files []struct {
			Filename string `json:"filename"`
			Status   string `json:"status"`
			Patch    string `json:"patch"`
		} `json:"files"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	diffs := make([]FileDiff, len(resp.Files))
	for i, f := range resp.Files {
		diffs[i] = FileDiff{
			FilePath:  f.Filename,
			Diff:      f.Patch,
			IsNew:     f.Status == "added",
			IsDeleted: f.Status == "removed",
		}
	}
	return diffs, nil
}

func (a *GiteaAdapter) PostComment(ctx context.Context, baseURL, token, namespace, repo, ref, body string) error {
	url := fmt.Sprintf("%s/api/v1/repos/%s/%s/git/commits/%s/notes",
		strings.TrimRight(baseURL, "/"), namespace, repo, ref)
	payload := map[string]string{"body": body}
	b, _ := json.Marshal(payload)
	return gitAPIPost(ctx, url, token, b)
}

func (a *GiteaAdapter) GetFileTree(ctx context.Context, baseURL, token, namespace, repo, branch string) ([]string, error) {
	url := fmt.Sprintf("%s/api/v1/repos/%s/%s/git/trees/%s?recursive=true&token=%s",
		strings.TrimRight(baseURL, "/"), namespace, repo, branch, token)
	body, err := gitAPIGet(ctx, url, "")
	if err != nil {
		return nil, err
	}
	var resp struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	var paths []string
	for _, item := range resp.Tree {
		if item.Type == "blob" {
			paths = append(paths, item.Path)
		}
	}
	return paths, nil
}
