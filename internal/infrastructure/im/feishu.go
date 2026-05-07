package im

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/ai-codereview/pro/pkg/utils"
)

// FeishuNotifier sends messages via Feishu (Lark) custom bot webhook.
type FeishuNotifier struct{}

func NewFeishuNotifier() *FeishuNotifier { return &FeishuNotifier{} }

func (n *FeishuNotifier) Name() string { return "feishu" }

func (n *FeishuNotifier) Send(ctx context.Context, webhookURL, secret string, msg NotifyMessage) error {
	content := buildFeishuContent(msg)

	var payload map[string]interface{}

	if secret != "" {
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		sign := utils.HMACSHA256(ts+"\n"+secret, secret)
		payload = map[string]interface{}{
			"timestamp": ts,
			"sign":      sign,
			"msg_type":  "interactive",
			"card": map[string]interface{}{
				"elements": []map[string]interface{}{
					{
						"tag":     "markdown",
						"content": content,
					},
				},
				"header": map[string]interface{}{
					"title": map[string]string{
						"content": msg.Title,
						"tag":     "plain_text",
					},
					"template": feishuColorTemplate(msg.Score),
				},
			},
		}
	} else {
		payload = map[string]interface{}{
			"msg_type": "interactive",
			"card": map[string]interface{}{
				"elements": []map[string]interface{}{
					{
						"tag":     "markdown",
						"content": content,
					},
				},
				"header": map[string]interface{}{
					"title": map[string]string{
						"content": msg.Title,
						"tag":     "plain_text",
					},
					"template": feishuColorTemplate(msg.Score),
				},
			},
		}
	}

	return sendPost(ctx, webhookURL, "", payload)
}

func buildFeishuContent(msg NotifyMessage) string {
	content := fmt.Sprintf("**Score: %d/100**\n\n", msg.Score)
	content += fmt.Sprintf("**Author:** %s\n\n", msg.Author)
	content += fmt.Sprintf("**Commit:** `%s`\n\n", shortSHA(msg.CommitSHA))
	content += msg.Content

	for _, uid := range msg.AtUserIDs {
		content += fmt.Sprintf("\n<at user_id=\"%s\"></at>", uid)
	}
	return content
}

func feishuColorTemplate(score int) string {
	if score >= 80 {
		return "green"
	} else if score >= 60 {
		return "yellow"
	}
	return "red"
}
