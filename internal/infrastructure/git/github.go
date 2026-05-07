package git

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type GitHubAdapter struct{}

func NewGitHubAdapter() *GitHubAdapter { return &GitHubAdapter{} }

func (a *GitHubAdapter) Name() string { return "github" }

func (a *GitHubAdapter) VerifyWebhook(payload []byte, headers map[string]string, secret string) bool {
	if secret == "" {
		return true
	}
	sig := headers["X-Hub-Signature-256"]
	if sig == "" {
		sig = headers["x-hub-signature-256"]
	}
	expected := "sha256=" + hmacSHA256Hex(string(payload), secret)
	return sig == expected
}

func (a *GitHubAdapter) ParseWebhook(payload []byte, headers map[string]string) (*WebhookEvent, error) {
	event := headers["X-GitHub-Event"]
	if event == "" {
		event = headers["x-github-event"]
	}

	switch event {
	case "push":
		return a.parsePush(payload)
	case "pull_request":
		return a.parsePR(payload)
	default:
		return nil, fmt.Errorf("unsupported github event: %s", event)
	}
}

type githubPushPayload struct {
	Ref        string `json:"ref"`
	Before     string `json:"before"`
	After      string `json:"after"`
	Repository struct {
		FullName string `json:"full_name"`
		CloneURL string `json:"clone_url"`
		Name     string `json:"name"`
		Owner    struct {
			Login string `json:"login"`
		} `json:"owner"`
	} `json:"repository"`
	Pusher struct {
		Name  string `json:"name"`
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

func (a *GitHubAdapter) parsePush(payload []byte) (*WebhookEvent, error) {
	var p githubPushPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	branch := strings.TrimPrefix(p.Ref, "refs/heads/")
	event := &WebhookEvent{
		Platform:    "github",
		EventType:   EventPush,
		RepoURL:     p.Repository.CloneURL,
		Namespace:   p.Repository.Owner.Login,
		RepoName:    p.Repository.Name,
		Branch:      branch,
		CommitSHA:   p.After,
		BeforeSHA:   p.Before,
		Author:      p.Pusher.Name,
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

type githubPRPayload struct {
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
		} `json:"user"`
	} `json:"pull_request"`
	Repository struct {
		Name  string `json:"name"`
		Owner struct {
			Login string `json:"login"`
		} `json:"owner"`
		CloneURL string `json:"clone_url"`
	} `json:"repository"`
}

func (a *GitHubAdapter) parsePR(payload []byte) (*WebhookEvent, error) {
	var p githubPRPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	if p.Action != "opened" && p.Action != "synchronize" && p.Action != "reopened" {
		return nil, fmt.Errorf("skip pr action: %s", p.Action)
	}
	action := "open"
	if p.Action == "synchronize" {
		action = "update"
	} else if p.Action == "reopened" {
		action = "reopen"
	}
	return &WebhookEvent{
		Platform:  "github",
		EventType: EventMergeRequest,
		RepoURL:   p.Repository.CloneURL,
		Namespace: p.Repository.Owner.Login,
		RepoName:  p.Repository.Name,
		Branch:    p.PullRequest.Head.Ref,
		CommitSHA: p.PullRequest.Head.SHA,
		MRID:      fmt.Sprintf("%d", p.Number),
		MRTitle:   p.PullRequest.Title,
		MRAction:  action,
		Author:    p.PullRequest.User.Login,
	}, nil
}

func (a *GitHubAdapter) GetDiff(ctx context.Context, baseURL, token, namespace, repo, ref string) ([]FileDiff, error) {
	apiBase := "https://api.github.com"
	if baseURL != "" && baseURL != "https://github.com" {
		apiBase = strings.TrimRight(baseURL, "/") + "/api/v3"
	}
	url := fmt.Sprintf("%s/repos/%s/%s/commits/%s", apiBase, namespace, repo, ref)

	req, _ := newGitHubRequest(ctx, url, token)
	req.Header.Set("Accept", "application/vnd.github.v3.diff")

	body, err := doRequest(req)
	if err != nil {
		return nil, err
	}
	return parseDiffText(string(body)), nil
}

func (a *GitHubAdapter) PostComment(ctx context.Context, baseURL, token, namespace, repo, ref, body string) error {
	apiBase := "https://api.github.com"
	if baseURL != "" && baseURL != "https://github.com" {
		apiBase = strings.TrimRight(baseURL, "/") + "/api/v3"
	}
	url := fmt.Sprintf("%s/repos/%s/%s/commits/%s/comments", apiBase, namespace, repo, ref)
	payload := map[string]string{"body": body}
	b, _ := json.Marshal(payload)
	return gitAPIPost(ctx, url, token, b)
}

func (a *GitHubAdapter) GetFileTree(ctx context.Context, baseURL, token, namespace, repo, branch string) ([]string, error) {
	apiBase := "https://api.github.com"
	if baseURL != "" && baseURL != "https://github.com" {
		apiBase = strings.TrimRight(baseURL, "/") + "/api/v3"
	}
	url := fmt.Sprintf("%s/repos/%s/%s/git/trees/%s?recursive=1", apiBase, namespace, repo, branch)
	body, err := gitAPIGet(ctx, url, token)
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
