package im

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/ai-codereview/pro/pkg/utils"
)

// DingTalkNotifier sends messages via DingTalk custom robot webhook.
type DingTalkNotifier struct{}

func NewDingTalkNotifier() *DingTalkNotifier { return &DingTalkNotifier{} }

func (n *DingTalkNotifier) Name() string { return "dingtalk" }

func (n *DingTalkNotifier) Send(ctx context.Context, webhookURL, secret string, msg NotifyMessage) error {
	// Build signed URL if secret is provided
	url := webhookURL
	if secret != "" {
		ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
		sign := utils.HMACSHA256(ts+"\n"+secret, secret)
		url = fmt.Sprintf("%s&timestamp=%s&sign=%s", webhookURL, ts, sign)
	}

	atList := msg.AtMobiles
	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": msg.Title,
			"text":  buildDingTalkMarkdown(msg),
		},
		"at": map[string]interface{}{
			"atMobiles": atList,
			"isAtAll":   false,
		},
	}

	return sendPost(ctx, url, "", payload)
}

func buildDingTalkMarkdown(msg NotifyMessage) string {
	scoreEmoji := "🔴"
	if msg.Score >= 80 {
		scoreEmoji = "🟢"
	} else if msg.Score >= 60 {
		scoreEmoji = "🟡"
	}

	text := fmt.Sprintf("## %s\n\n", msg.Title)
	text += fmt.Sprintf("%s **Score: %d/100**\n\n", scoreEmoji, msg.Score)
	text += fmt.Sprintf("**Author:** %s\n\n", msg.Author)
	text += fmt.Sprintf("**Commit:** `%s`\n\n", shortSHA(msg.CommitSHA))
	text += msg.Content

	for _, mobile := range msg.AtMobiles {
		text += fmt.Sprintf("\n@%s", mobile)
	}
	return text
}

// WeComNotifier sends messages via WeCom (企业微信) group robot.
type WeComNotifier struct{}

func NewWeComNotifier() *WeComNotifier { return &WeComNotifier{} }

func (n *WeComNotifier) Name() string { return "wecom" }

func (n *WeComNotifier) Send(ctx context.Context, webhookURL, secret string, msg NotifyMessage) error {
	content := buildWeComContent(msg)
	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": content,
		},
	}
	return sendPost(ctx, webhookURL, "", payload)
}

func buildWeComContent(msg NotifyMessage) string {
	scoreEmoji := "<font color=\"warning\">🟡</font>"
	if msg.Score >= 80 {
		scoreEmoji = "<font color=\"info\">🟢</font>"
	} else if msg.Score < 60 {
		scoreEmoji = "<font color=\"warning\">🔴</font>"
	}

	content := fmt.Sprintf("## %s\n", msg.Title)
	content += fmt.Sprintf("> %s Score: **%d/100**\n", scoreEmoji, msg.Score)
	content += fmt.Sprintf("> Author: **%s**\n", msg.Author)
	content += fmt.Sprintf("> Commit: `%s`\n", shortSHA(msg.CommitSHA))
	content += msg.Content

	for _, uid := range msg.AtUserIDs {
		content += fmt.Sprintf("\n<@%s>", uid)
	}
	return content
}

func sendPost(ctx context.Context, url, token string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return fmt.Errorf("IM API error %d: %s", resp.StatusCode, string(respBody))
	}

	// Check for DingTalk/WeCom error code in response body
	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err == nil {
		if errCode, ok := result["errcode"]; ok {
			if code, ok := errCode.(float64); ok && code != 0 {
				return fmt.Errorf("IM error code %v: %v", errCode, result["errmsg"])
			}
		}
	}
	return nil
}

func shortSHA(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}
