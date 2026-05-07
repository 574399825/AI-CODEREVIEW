package git

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type GiteeAdapter struct{}

func NewGiteeAdapter() *GiteeAdapter { return &GiteeAdapter{} }

func (a *GiteeAdapter) Name() string { return "gitee" }

func (a *GiteeAdapter) VerifyWebhook(payload []byte, headers map[string]string, secret string) bool {
	if secret == "" {
		return true
	}
	token := headers["X-Gitee-Token"]
	if token == "" {
		token = headers["x-gitee-token"]
	}
	return token == secret
}

func (a *GiteeAdapter) ParseWebhook(payload []byte, headers map[string]string) (*WebhookEvent, error) {
	event := headers["X-Gitee-Event"]
	if event == "" {
		event = headers["x-gitee-event"]
	}
	switch event {
	case "Push Hook":
		return a.parsePush(payload)
	case "Merge Request Hook":
		return a.parseMR(payload)
	default:
		return nil, fmt.Errorf("unsupported gitee event: %s", event)
	}
}

type giteePushPayload struct {
	Ref        string `json:"ref"`
	Before     string `json:"before"`
	After      string `json:"after"`
	UserName   string `json:"user_name"`
	Repository struct {
		Name      string `json:"name"`
		URL       string `json:"url"`
		Namespace string `json:"namespace"`
		FullName  string `json:"full_name"`
	} `json:"repository"`
	Commits []struct {
		ID      string `json:"id"`
		Message string `json:"message"`
		Author  struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
	} `json:"commits"`
}

func (a *GiteeAdapter) parsePush(payload []byte) (*WebhookEvent, error) {
	var p giteePushPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	branch := strings.TrimPrefix(p.Ref, "refs/heads/")
	event := &WebhookEvent{
		Platform:  "gitee",
		EventType: EventPush,
		RepoURL:   p.Repository.URL,
		Namespace: p.Repository.Namespace,
		RepoName:  p.Repository.Name,
		Branch:    branch,
		CommitSHA: p.After,
		BeforeSHA: p.Before,
		Author:    p.UserName,
	}
	for _, c := range p.Commits {
		event.Commits = append(event.Commits, CommitInfo{
			SHA:     c.ID,
			Message: c.Message,
			Author:  c.Author.Name,
			Email:   c.Author.Email,
		})
		if event.AuthorEmail == "" {
			event.AuthorEmail = c.Author.Email
		}
	}
	return event, nil
}

type giteeMRPayload struct {
	Action      string `json:"action"`
	PullRequest struct {
		Number     int    `json:"number"`
		Title      string `json:"title"`
		State      string `json:"state"`
		MergeCommitSHA string `json:"merge_commit_sha"`
		Head struct {
			SHA  string `json:"sha"`
			Ref  string `json:"ref"`
		} `json:"head"`
		User struct {
			Login string `json:"login"`
			Email string `json:"email"`
		} `json:"user"`
	} `json:"pull_request"`
	Repository struct {
		Name      string `json:"name"`
		URL       string `json:"url"`
		Namespace struct {
			Path string `json:"path"`
		} `json:"namespace"`
	} `json:"repository"`
}

func (a *GiteeAdapter) parseMR(payload []byte) (*WebhookEvent, error) {
	var p giteeMRPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	if p.Action != "open" && p.Action != "update" && p.Action != "reopen" {
		return nil, fmt.Errorf("skip gitee mr action: %s", p.Action)
	}
	return &WebhookEvent{
		Platform:    "gitee",
		EventType:   EventMergeRequest,
		RepoURL:     p.Repository.URL,
		Namespace:   p.Repository.Namespace.Path,
		RepoName:    p.Repository.Name,
		Branch:      p.PullRequest.Head.Ref,
		CommitSHA:   p.PullRequest.Head.SHA,
		MRID:        fmt.Sprintf("%d", p.PullRequest.Number),
		MRTitle:     p.PullRequest.Title,
		MRAction:    p.Action,
		Author:      p.PullRequest.User.Login,
		AuthorEmail: p.PullRequest.User.Email,
	}, nil
}

func (a *GiteeAdapter) GetDiff(ctx context.Context, baseURL, token, namespace, repo, ref string) ([]FileDiff, error) {
	url := fmt.Sprintf("https://gitee.com/api/v5/repos/%s/%s/commits/%s",
		namespace, repo, ref)
	body, err := gitAPIGetWithToken(ctx, url, token, "access_token")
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
			IsRenamed: f.Status == "renamed",
		}
	}
	return diffs, nil
}

func (a *GiteeAdapter) PostComment(ctx context.Context, baseURL, token, namespace, repo, ref, body string) error {
	url := fmt.Sprintf("https://gitee.com/api/v5/repos/%s/%s/commits/%s/comments",
		namespace, repo, ref)
	payload := map[string]string{"body": body, "access_token": token}
	b, _ := json.Marshal(payload)
	return gitAPIPost(ctx, url, "", b)
}

func (a *GiteeAdapter) GetFileTree(ctx context.Context, baseURL, token, namespace, repo, branch string) ([]string, error) {
	url := fmt.Sprintf("https://gitee.com/api/v5/repos/%s/%s/git/trees/%s?recursive=1&access_token=%s",
		namespace, repo, branch, token)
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
