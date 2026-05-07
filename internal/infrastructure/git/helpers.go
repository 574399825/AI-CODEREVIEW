package git

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// newGitHubRequest creates an HTTP request with GitHub token header.
func newGitHubRequest(ctx context.Context, url, token string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "token "+token)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	return req, nil
}

// doRequest executes an HTTP request and returns the response body.
func doRequest(req *http.Request) ([]byte, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// gitAPIGetWithToken performs a GET with a query-string token param (Gitee style).
func gitAPIGetWithToken(ctx context.Context, url, token, paramName string) ([]byte, error) {
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	if token != "" {
		url = url + sep + paramName + "=" + token
	}
	return gitAPIGet(ctx, url, "")
}

// parseDiffText converts a unified diff string into []FileDiff.
// Each "diff --git a/... b/..." block becomes one FileDiff entry.
func parseDiffText(diffText string) []FileDiff {
	var diffs []FileDiff
	var current *FileDiff
	var sb strings.Builder

	for _, line := range strings.Split(diffText, "\n") {
		if strings.HasPrefix(line, "diff --git ") {
			if current != nil {
				current.Diff = sb.String()
				diffs = append(diffs, *current)
			}
			current = &FileDiff{}
			sb.Reset()
			// parse "diff --git a/path b/path"
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				current.OldPath = strings.TrimPrefix(parts[2], "a/")
				current.FilePath = strings.TrimPrefix(parts[3], "b/")
			}
			sb.WriteString(line + "\n")
			continue
		}
		if current != nil {
			if strings.HasPrefix(line, "new file") {
				current.IsNew = true
			}
			if strings.HasPrefix(line, "deleted file") {
				current.IsDeleted = true
			}
			if strings.HasPrefix(line, "rename to") {
				current.IsRenamed = true
			}
			sb.WriteString(line + "\n")
		}
	}
	if current != nil {
		current.Diff = sb.String()
		diffs = append(diffs, *current)
	}
	return diffs
}
