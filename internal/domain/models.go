package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// JSONStringSlice JSON 存储的字符串数组
type JSONStringSlice []string

func (j JSONStringSlice) Value() (driver.Value, error) {
	if j == nil {
		return "[]", nil
	}
	b, err := json.Marshal(j)
	return string(b), err
}

func (j *JSONStringSlice) Scan(value interface{}) error {
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, j)
}

// JSONMap JSON 存储的 map
type JSONMap map[string]interface{}

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	b, err := json.Marshal(j)
	return string(b), err
}

func (j *JSONMap) Scan(value interface{}) error {
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, j)
}

// JSONInt64Slice JSON 存储的 int64 数组
type JSONInt64Slice []int64

func (j JSONInt64Slice) Value() (driver.Value, error) {
	if j == nil {
		return "[]", nil
	}
	b, err := json.Marshal(j)
	return string(b), err
}

func (j *JSONInt64Slice) Scan(value interface{}) error {
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, j)
}

// APIPermission API 权限项
type APIPermission struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

type JSONAPIPermissions []APIPermission

func (j JSONAPIPermissions) Value() (driver.Value, error) {
	if j == nil {
		return "[]", nil
	}
	b, err := json.Marshal(j)
	return string(b), err
}

func (j *JSONAPIPermissions) Scan(value interface{}) error {
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, j)
}

// ─── Role ────────────────────────────────────────────────────────────────────

type Role struct {
	ID             uint64             `gorm:"primaryKey;autoIncrement" json:"id"`
	Name           string             `gorm:"size:64;uniqueIndex;not null" json:"name"`
	Description    string             `gorm:"size:255" json:"description"`
	MenuPermissions JSONStringSlice   `gorm:"type:json" json:"menu_permissions"`
	APIPermissions  JSONAPIPermissions `gorm:"type:json;column:api_permissions" json:"api_permissions"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	DeletedAt      gorm.DeletedAt     `gorm:"index" json:"-"`
}

// ─── User ────────────────────────────────────────────────────────────────────

type User struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string         `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Email        string         `gorm:"size:128;uniqueIndex;not null" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	RoleID       *uint64        `gorm:"index" json:"role_id"`
	Role         *Role          `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	IsActive     bool           `gorm:"default:true;not null" json:"is_active"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// ─── AIConfig ────────────────────────────────────────────────────────────────

type AIConfig struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string         `gorm:"size:128;not null" json:"name"`
	Provider    string         `gorm:"size:64;not null" json:"provider"`
	Model       string         `gorm:"size:128;not null" json:"model"`
	APIKey      string         `gorm:"size:512" json:"api_key,omitempty"`
	BaseURL     string         `gorm:"size:512" json:"base_url"`
	Temperature float64        `gorm:"type:decimal(3,2);default:0.70" json:"temperature"`
	MaxTokens   int            `gorm:"default:4096" json:"max_tokens"`
	IsDefault   bool           `gorm:"default:false;not null" json:"is_default"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// ─── ProjectTemplate ─────────────────────────────────────────────────────────

type ProjectTemplate struct {
	ID             uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	Name           string          `gorm:"size:128;not null" json:"name"`
	Description    string          `gorm:"size:512" json:"description"`
	FileExtensions JSONStringSlice `gorm:"type:json" json:"file_extensions"`
	BasePrompt     string          `gorm:"type:text" json:"base_prompt"`
	ReviewStyle    string          `gorm:"size:32;default:professional" json:"review_style"`
	ReviewRules    []ReviewRule    `gorm:"foreignKey:TemplateID" json:"review_rules,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"-"`
}

// ─── ReviewRule ──────────────────────────────────────────────────────────────

type ReviewRule struct {
	ID            uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	TemplateID    uint64         `gorm:"not null;index" json:"template_id"`
	Name          string         `gorm:"size:128;not null" json:"name"`
	PathPattern   string         `gorm:"size:512" json:"path_pattern"`
	FileExtension string         `gorm:"size:64" json:"file_extension"`
	InjectPrompt  string         `gorm:"type:text" json:"inject_prompt"`
	Priority      int            `gorm:"default:0;not null" json:"priority"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// ─── Project ─────────────────────────────────────────────────────────────────

type Project struct {
	ID            uint64           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name          string           `gorm:"size:128;not null" json:"name"`
	Platform      string           `gorm:"size:32;not null;index" json:"platform"`
	CloneURL      string           `gorm:"size:512;not null" json:"clone_url"`
	Namespace     string           `gorm:"size:256" json:"namespace"`
	RepoName      string           `gorm:"size:256" json:"repo_name"`
	Token         string           `gorm:"size:512" json:"token,omitempty"`
	WebhookSecret string           `gorm:"size:256" json:"webhook_secret,omitempty"`
	TemplateID    *uint64          `gorm:"index" json:"template_id"`
	AIConfigID    *uint64          `gorm:"index" json:"ai_config_id"`
	CustomPrompt  string           `gorm:"type:text" json:"custom_prompt"`
	Enabled       bool             `gorm:"default:true;not null" json:"enabled"`
	Template      *ProjectTemplate `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
	AIConfig      *AIConfig        `gorm:"foreignKey:AIConfigID" json:"ai_config,omitempty"`
	IMConfigs     []IMConfig       `gorm:"foreignKey:ProjectID" json:"im_configs,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
	DeletedAt     gorm.DeletedAt   `gorm:"index" json:"-"`
}

// ─── IMConfig ────────────────────────────────────────────────────────────────

type IMConfig struct {
	ID             uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID      uint64         `gorm:"not null;index" json:"project_id"`
	Type           string         `gorm:"size:32;not null" json:"type"`
	WebhookURL     string         `gorm:"size:512;not null" json:"webhook_url"`
	Secret         string         `gorm:"size:256" json:"secret,omitempty"`
	ScoreThreshold int            `gorm:"default:60" json:"score_threshold"`
	AtSubmitter    bool           `gorm:"default:false;not null" json:"at_submitter"`
	Enabled        bool           `gorm:"default:true;not null" json:"enabled"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// ─── ReviewRecord ─────────────────────────────────────────────────────────────

type ReviewRecord struct {
	ID          uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID   uint64          `gorm:"not null;index" json:"project_id"`
	EventType   string          `gorm:"size:32;not null;index" json:"event_type"`
	CommitSHA   string          `gorm:"size:64;index" json:"commit_sha"`
	MRID        string          `gorm:"size:64;column:mr_id" json:"mr_id"`
	Branch      string          `gorm:"size:256" json:"branch"`
	Author      string          `gorm:"size:128;index" json:"author"`
	AuthorEmail string          `gorm:"size:256" json:"author_email"`
	Score       int             `gorm:"default:0" json:"score"`
	Summary     string          `gorm:"type:text" json:"summary"`
	Status      string          `gorm:"size:32;default:pending;not null;index" json:"status"`
	ReviewType  string          `gorm:"size:32;default:normal;not null" json:"review_type"`
	AIProvider  string          `gorm:"size:64" json:"ai_provider"`
	AIModel     string          `gorm:"size:128" json:"ai_model"`
	TokensUsed  int             `gorm:"default:0" json:"tokens_used"`
	DurationMs  int             `gorm:"default:0" json:"duration_ms"`
	ErrorMsg    string          `gorm:"type:text" json:"error_msg"`
	Project     *Project        `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	Comments    []ReviewComment `gorm:"foreignKey:RecordID" json:"comments,omitempty"`
	CreatedAt   time.Time       `gorm:"index" json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	DeletedAt   gorm.DeletedAt  `gorm:"index" json:"-"`
}

// ─── ReviewComment ────────────────────────────────────────────────────────────

type ReviewComment struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	RecordID   uint64    `gorm:"not null;index" json:"record_id"`
	FilePath   string    `gorm:"size:512" json:"file_path"`
	LineNumber int       `gorm:"default:0" json:"line_number"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	Severity   string    `gorm:"size:32;default:info;index" json:"severity"`
	Category   string    `gorm:"size:64" json:"category"`
	CreatedAt  time.Time `json:"created_at"`
}

// ─── Log ─────────────────────────────────────────────────────────────────────

type Log struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Level     string    `gorm:"size:16;not null;index" json:"level"`
	Module    string    `gorm:"size:64;default:app;index" json:"module"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	Context   JSONMap   `gorm:"type:json" json:"context"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

// ─── ReportConfig ─────────────────────────────────────────────────────────────

type ReportConfig struct {
	ID         uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID  *uint64         `gorm:"index" json:"project_id"`
	Name       string          `gorm:"size:128;not null" json:"name"`
	ReportType string          `gorm:"size:32;default:daily;not null" json:"report_type"`
	CronExpr   string          `gorm:"size:128;not null" json:"cron_expr"`
	Recipients JSONStringSlice `gorm:"type:json" json:"recipients"`
	IsActive   bool            `gorm:"default:true;not null" json:"is_active"`
	LastRunAt  *time.Time      `json:"last_run_at"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
	DeletedAt  gorm.DeletedAt  `gorm:"index" json:"-"`
}

// ─── Sentinel ─────────────────────────────────────────────────────────────────

type Sentinel struct {
	ID            uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID     uint64         `gorm:"not null;index" json:"project_id"`
	Name          string         `gorm:"size:128;not null" json:"name"`
	Description   string         `gorm:"size:512" json:"description"`
	Metric        string         `gorm:"size:64;not null" json:"metric"`
	Operator      string         `gorm:"size:16;not null" json:"operator"`
	Threshold     float64        `gorm:"type:decimal(10,2);not null" json:"threshold"`
	TimeWindow    int            `gorm:"default:24;not null" json:"time_window"`
	FrequencyCron string         `gorm:"size:128;not null" json:"frequency_cron"`
	IMConfigIDs   JSONInt64Slice `gorm:"type:json;column:im_config_ids" json:"im_config_ids"`
	IsActive      bool           `gorm:"default:true;not null;index" json:"is_active"`
	LastTriggered *time.Time     `json:"last_triggered"`
	LastChecked   *time.Time     `json:"last_checked"`
	Project       *Project       `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// ─── ChangeEvent ──────────────────────────────────────────────────────────────

// ChangeEvent 记录 Webhook 收到的代码变更事件，不自动触发审查
type ChangeEvent struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID   uint64    `gorm:"not null;index" json:"project_id"`
	Platform    string    `gorm:"size:20;not null" json:"platform"`
	EventType   string    `gorm:"size:30;not null" json:"event_type"`
	CommitSHA   string    `gorm:"size:64;not null" json:"commit_sha"`
	Branch      string    `gorm:"size:255;not null;default:''" json:"branch"`
	MRID        string    `gorm:"size:64;not null;default:'';column:mr_id" json:"mr_id"`
	MRTitle     string    `gorm:"size:512;not null;default:''" json:"mr_title"`
	Author      string    `gorm:"size:128;not null;default:''" json:"author"`
	AuthorEmail string    `gorm:"size:256;not null;default:''" json:"author_email"`
	// pending | reviewed | ignored
	Status      string    `gorm:"size:20;not null;default:'pending';index" json:"status"`
	Project     *Project  `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AllModels 用于 AutoMigrate
func AllModels() []interface{} {
	return []interface{}{
		&Role{},
		&User{},
		&AIConfig{},
		&ProjectTemplate{},
		&ReviewRule{},
		&Project{},
		&IMConfig{},
		&ReviewRecord{},
		&ReviewComment{},
		&Log{},
		&ReportConfig{},
		&Sentinel{},
		&ChangeEvent{},
	}
}
