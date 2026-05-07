package git

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type GitLabAdapter struct{}

func NewGitLabAdapter() *GitLabAdapter { return &GitLabAdapter{} }

func (a *GitLabAdapter) Name() string { return "gitlab" }

func (a *GitLabAdapter) VerifyWebhook(payload []byte, headers map[string]string, secret string) bool {
	if secret == "" {
		return true
	}
	token := headers["X-Gitlab-Token"]
	if token == "" {
		token = headers["x-gitlab-token"]
	}
	return token == secret
}

func (a *GitLabAdapter) ParseWebhook(payload []byte, headers map[string]string) (*WebhookEvent, error) {
	eventType := headers["X-Gitlab-Event"]
	if eventType == "" {
		eventType = headers["x-gitlab-event"]
	}

	switch eventType {
	case "Push Hook", "Tag Push Hook":
		return a.parsePush(payload)
	case "Merge Request Hook":
		return a.parseMR(payload)
	default:
		return nil, fmt.Errorf("unsupported gitlab event: %s", eventType)
	}
}

type gitlabPushPayload struct {
	ObjectKind     string `json:"object_kind"`
	Ref            string `json:"ref"`
	Before         string `json:"before"`
	After          string `json:"after"`
	UserName       string `json:"user_name"`
	UserEmail      string `json:"user_email"`
	Project        struct {
		PathWithNamespace string `json:"path_with_namespace"`
		HTTPURLToRepo     string `json:"http_url_to_repo"`
		Namespace         string `json:"namespace"`
		Name              string `json:"name"`
	} `json:"project"`
	Commits []struct {
		ID      string `json:"id"`
		Message string `json:"message"`
		Author  struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
	} `json:"commits"`
}

func (a *GitLabAdapter) parsePush(payload []byte) (*WebhookEvent, error) {
	var p gitlabPushPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	branch := strings.TrimPrefix(p.Ref, "refs/heads/")
	event := &WebhookEvent{
		Platform:    "gitlab",
		EventType:   EventPush,
		RepoURL:     p.Project.HTTPURLToRepo,
		Namespace:   p.Project.Namespace,
		RepoName:    p.Project.Name,
		Branch:      branch,
		CommitSHA:   p.After,
		BeforeSHA:   p.Before,
		Author:      p.UserName,
		AuthorEmail: p.UserEmail,
	}
	for _, c := range p.Commits {
		event.Commits = append(event.Commits, CommitInfo{
			SHA:     c.ID,
			Message: c.Message,
			Author:  c.Author.Name,
			Email:   c.Author.Email,
		})
	}
	// use latest commit author if available
	if len(p.Commits) > 0 {
		last := p.Commits[len(p.Commits)-1]
		if event.Author == "" {
			event.Author = last.Author.Name
		}
		if event.AuthorEmail == "" {
			event.AuthorEmail = last.Author.Email
		}
	}
	return event, nil
}

type gitlabMRPayload struct {
	ObjectKind       string `json:"object_kind"`
	User             struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"user"`
	Project          struct {
		PathWithNamespace string `json:"path_with_namespace"`
		HTTPURLToRepo     string `json:"http_url_to_repo"`
		Namespace         string `json:"namespace"`
		Name              string `json:"name"`
	} `json:"project"`
	ObjectAttributes struct {
		IID          int    `json:"iid"`
		Title        string `json:"title"`
		State        string `json:"state"`
		Action       string `json:"action"`
		LastCommit   struct {
			ID string `json:"id"`
		} `json:"last_commit"`
		SourceBranch string `json:"source_branch"`
	} `json:"object_attributes"`
}

func (a *GitLabAdapter) parseMR(payload []byte) (*WebhookEvent, error) {
	var p gitlabMRPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	action := p.ObjectAttributes.Action
	if action != "open" && action != "update" && action != "reopen" {
		return nil, fmt.Errorf("skip mr action: %s", action)
	}
	return &WebhookEvent{
		Platform:    "gitlab",
		EventType:   EventMergeRequest,
		RepoURL:     p.Project.HTTPURLToRepo,
		Namespace:   p.Project.Namespace,
		RepoName:    p.Project.Name,
		Branch:      p.ObjectAttributes.SourceBranch,
		CommitSHA:   p.ObjectAttributes.LastCommit.ID,
		MRID:        fmt.Sprintf("%d", p.ObjectAttributes.IID),
		MRTitle:     p.ObjectAttributes.Title,
		MRAction:    action,
		Author:      p.User.Name,
		AuthorEmail: p.User.Email,
	}, nil
}

func (a *GitLabAdapter) GetDiff(ctx context.Context, baseURL, token, namespace, repo, ref string) ([]FileDiff, error) {
	url := fmt.Sprintf("%s/api/v4/projects/%s%%2F%s/repository/commits/%s/diff",
		strings.TrimRight(baseURL, "/"), namespace, repo, ref)
	body, err := gitAPIGet(ctx, url, token)
	if err != nil {
		return nil, err
	}

	var items []struct {
		OldPath     string `json:"old_path"`
		NewPath     string `json:"new_path"`
		Diff        string `json:"diff"`
		NewFile     bool   `json:"new_file"`
		DeletedFile bool   `json:"deleted_file"`
		RenamedFile bool   `json:"renamed_file"`
	}
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, err
	}

	diffs := make([]FileDiff, len(items))
	for i, item := range items {
		diffs[i] = FileDiff{
			FilePath:  item.NewPath,
			OldPath:   item.OldPath,
			Diff:      item.Diff,
			IsNew:     item.NewFile,
			IsDeleted: item.DeletedFile,
			IsRenamed: item.RenamedFile,
		}
	}
	return diffs, nil
}

func (a *GitLabAdapter) PostComment(ctx context.Context, baseURL, token, namespace, repo, ref, body string) error {
	url := fmt.Sprintf("%s/api/v4/projects/%s%%2F%s/repository/commits/%s/comments",
		strings.TrimRight(baseURL, "/"), namespace, repo, ref)
	payload := map[string]string{"note": body}
	b, _ := json.Marshal(payload)
	return gitAPIPost(ctx, url, token, b)
}

func (a *GitLabAdapter) GetFileTree(ctx context.Context, baseURL, token, namespace, repo, branch string) ([]string, error) {
	url := fmt.Sprintf("%s/api/v4/projects/%s%%2F%s/repository/tree?recursive=true&ref=%s&per_page=100",
		strings.TrimRight(baseURL, "/"), namespace, repo, branch)
	body, err := gitAPIGet(ctx, url, token)
	if err != nil {
		return nil, err
	}
	var items []struct {
		Path string `json:"path"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, err
	}
	var paths []string
	for _, item := range items {
		if item.Type == "blob" {
			paths = append(paths, item.Path)
		}
	}
	return paths, nil
}

// gitAPIGet 通用 GET 请求
func gitAPIGet(ctx context.Context, url, token string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("PRIVATE-TOKEN", token)
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("git API error: %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// gitAPIPost 通用 POST 请求
func gitAPIPost(ctx context.Context, url, token string, payload []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url,
		strings.NewReader(string(payload)))
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("PRIVATE-TOKEN", token)
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("git API post error: %s", resp.Status)
	}
	return nil
}

// hmacSHA256Hex is a helper for GitHub/Gitee HMAC verification
func hmacSHA256Hex(data, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
