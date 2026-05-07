package im

import "context"

// NotifyMessage IM 推送消息
type NotifyMessage struct {
	Title    string
	Content  string
	Score    int
	Author   string
	RepoURL  string
	CommitSHA string
	AtMobiles []string // 需要@的手机号（钉钉）
	AtUserIDs []string // 需要@的用户ID（飞书/企微）
}

// Notifier IM 适配器接口
type Notifier interface {
	Name() string
	Send(ctx context.Context, webhookURL, secret string, msg NotifyMessage) error
}
