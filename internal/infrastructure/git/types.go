package git

import "context"

// EventType 事件类型
type EventType string

const (
	EventPush         EventType = "push"
	EventMergeRequest EventType = "merge_request"
)

// WebhookEvent 统一的 Webhook 事件结构
type WebhookEvent struct {
	Platform    string    // gitlab | github | gitee | gitea
	EventType   EventType
	RepoURL     string
	Namespace   string
	RepoName    string
	Branch      string
	CommitSHA   string
	BeforeSHA   string
	MRID        string
	MRTitle     string
	MRAction    string // open | update | reopen
	Author      string
	AuthorEmail string
	Commits     []CommitInfo
}

// CommitInfo 提交信息
type CommitInfo struct {
	SHA     string
	Message string
	Author  string
	Email   string
}

// FileDiff 文件变更 diff
type FileDiff struct {
	FilePath  string
	OldPath   string
	Diff      string
	IsNew     bool
	IsDeleted bool
	IsRenamed bool
}

// Adapter Git 平台适配器接口
type Adapter interface {
	// Name 返回平台名称
	Name() string

	// VerifyWebhook 验证 Webhook 签名，返回 true 表示合法
	VerifyWebhook(payload []byte, headers map[string]string, secret string) bool

	// ParseWebhook 解析 Webhook payload 为统一事件结构
	ParseWebhook(payload []byte, headers map[string]string) (*WebhookEvent, error)

	// GetDiff 获取指定 commit 或 MR 的 diff
	GetDiff(ctx context.Context, baseURL, token, namespace, repo, ref string) ([]FileDiff, error)

	// PostComment 在 Commit 或 MR 上发布评论
	PostComment(ctx context.Context, baseURL, token, namespace, repo, ref, body string) error

	// GetFileTree 获取仓库文件树（用于深度审查）
	GetFileTree(ctx context.Context, baseURL, token, namespace, repo, branch string) ([]string, error)
}

// Registry 适配器注册表
type Registry struct {
	adapters map[string]Adapter
}

func NewRegistry() *Registry {
	r := &Registry{adapters: make(map[string]Adapter)}
	r.Register(NewGitLabAdapter())
	r.Register(NewGitHubAdapter())
	r.Register(NewGiteeAdapter())
	r.Register(NewGiteaAdapter())
	return r
}

func (r *Registry) Register(a Adapter) {
	r.adapters[a.Name()] = a
}

func (r *Registry) Get(platform string) (Adapter, bool) {
	a, ok := r.adapters[platform]
	return a, ok
}
